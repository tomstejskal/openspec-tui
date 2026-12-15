// Package ui is the Bubble Tea browser over an OpenSpec workspace.
package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/tomstejskal/openspec-tui/internal/openspec"
)

// Options configure the browser.
type Options struct {
	Root  string // project directory holding openspec/
	Watch bool   // reload when files change
}

type pane int

const (
	paneList pane = iota
	paneDetail
)

type (
	editorDoneMsg  struct{ err error }
	statusClearMsg struct{ seq int }
)

// Model is the browser's Bubble Tea model.
type Model struct {
	opts  Options
	ws    *openspec.Workspace
	theme theme
	keys  keyMap
	help  help.Model
	rend  *renderer
	watch *watcher
	now   func() time.Time

	width, height int
	listW, bodyH  int
	ready         bool

	focus     pane
	list      listModel
	filter    textinput.Model
	filtering bool

	fold foldMode

	searching bool
	search    searchState

	tabs      []tab
	tabIdx    int
	tabKey    string
	header    string
	vp        viewport.Model
	shownPath string

	status    string
	statusSeq int

	editorCmd func(path string) *exec.Cmd
}

// New loads the workspace and builds the model.
func New(opts Options) (*Model, error) {
	ws, err := openspec.LoadRoot(opts.Root)
	if err != nil {
		return nil, err
	}
	m := &Model{
		opts:      opts,
		ws:        ws,
		theme:     newTheme(true),
		keys:      defaultKeys(),
		help:      help.New(),
		rend:      newRenderer(),
		now:       time.Now,
		list:      newList(),
		vp:        viewport.New(),
		editorCmd: defaultEditorCmd,
	}
	m.help.Styles = help.DefaultStyles(true)
	m.filter = textinput.New()
	m.filter.Prompt = "/"
	m.filter.Placeholder = "filter by name"
	m.vp.MouseWheelEnabled = false // the model routes the wheel itself
	m.list.rebuild(ws)
	m.list.setCursor(0) // the overview
	m.search = newSearchState()
	if opts.Watch {
		w, err := newWatcher(ws.Dir, 200*time.Millisecond)
		if err != nil {
			m.status = "watching disabled: " + err.Error()
		} else {
			m.watch = w
		}
	}
	m.syncDetail(false)
	return m, nil
}

// Close stops the file watcher.
func (m *Model) Close() {
	if m.watch != nil {
		m.watch.Close()
	}
}

// Run starts the browser and blocks until it quits.
func Run(opts Options) error {
	m, err := New(opts)
	if err != nil {
		return err
	}
	defer m.Close()
	_, err = tea.NewProgram(m).Run()
	return err
}

func (m *Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.RequestBackgroundColor}
	if m.watch != nil {
		cmds = append(cmds, waitForChange(m.watch.C))
	}
	return tea.Batch(cmds...)
}

// --- layout ----------------------------------------------------------------

func (m *Model) footerHeight() int {
	if m.help.ShowAll && !m.filtering && !m.searching {
		return lipgloss.Height(m.help.View(m.keys))
	}
	return 1
}

func (m *Model) layout() {
	if m.width == 0 || m.height == 0 {
		return
	}
	m.listW = min(max(m.width*32/100, 28), 52)
	if m.listW > m.width-20 {
		m.listW = max(m.width/2, 10)
	}
	m.bodyH = max(m.height-1-m.footerHeight(), 3)
	m.list.height = m.bodyH - 2
	m.list.clampOffset()
	m.help.SetWidth(m.width)
	m.filter.SetWidth(max(m.width-4, 10))
	m.search.input.SetWidth(max(m.width/2, 10))
}

func (m *Model) detailInnerW() int { return max(m.width-m.listW-2, 10) }

// syncDetail rebuilds tabs, header and document for the selected row.
// keepScroll keeps the scroll offset when the same document is still shown.
func (m *Model) syncDetail(keepScroll bool) {
	r, ok := m.list.selected()
	m.showRow(r, ok, keepScroll, m.tabKey)
}

// showRow fills the detail pane for r, on the tab with tabKey if it has one.
func (m *Model) showRow(r row, ok, keepScroll bool, tabKey string) {
	if !ok {
		m.tabs, m.header = nil, ""
	} else {
		m.tabs = tabsFor(r)
		m.header = header(r, m.detailInnerW(), m.now(), m.theme)
	}
	m.tabIdx = 0
	for i, t := range m.tabs {
		if t.key == tabKey {
			m.tabIdx = i
			break
		}
	}
	m.loadDoc(keepScroll)
}

func (m *Model) currentTab() *tab {
	if m.tabIdx >= 0 && m.tabIdx < len(m.tabs) {
		return &m.tabs[m.tabIdx]
	}
	return nil
}

// loadDoc sizes the viewport and fills it with the current tab's document.
func (m *Model) loadDoc(keepScroll bool) {
	w := m.detailInnerW()
	hh := 0
	if m.header != "" {
		hh = lipgloss.Height(m.header)
	}
	m.vp.SetWidth(w)
	m.vp.SetHeight(max(m.bodyH-2-hh-2, 1))

	prevOffset := m.vp.YOffset()
	t := m.currentTab()
	var content, path string
	switch {
	case m.width == 0:
		// Not sized yet: render once the window size is known.
	case t == nil && m.searching:
		content = ""
	case t == nil:
		content = "\n  " + m.theme.muted.Render("Select a change, spec or file.")
	case t.kind == tabOverview:
		content = overviewView(m.ws, w, m.now(), m.theme)
	case t.kind == tabHistory:
		content = historyView(t.spec, w, m.theme)
	case t.path == "":
		state := ""
		if t.artifact != nil {
			state = t.artifact.State.String()
			if len(t.artifact.Missing) > 0 {
				state += ", needs " + strings.Join(t.artifact.Missing, ", ")
			}
		}
		content = "\n  " + m.theme.muted.Render(fmt.Sprintf("%s is not written yet (%s).", t.title, state))
		if t.artifact != nil && t.artifact.Generates != "" {
			content += "\n  " + m.theme.faintText.Render("generates "+t.artifact.Generates)
		}
	case t.kind == tabSpecs:
		path = t.path
		content = m.specsView(t, w)
	default:
		path = t.path
		out, err := m.rend.render(t.path, w, m.theme.dark, docOpts{kind: t.doc, fold: m.fold})
		if err != nil {
			out = "\n  " + m.theme.red.Render(err.Error())
		}
		content = out
		if t.doc == docTasks && t.change != nil {
			content = tasksLine(t.change.Tasks, w, m.theme) + "\n" + content
		}
	}
	m.vp.SetContent(content)
	shown := path
	if t != nil {
		shown = t.key + "|" + path
	}
	if keepScroll && t != nil && shown == m.shownPath {
		m.vp.SetYOffset(prevOffset)
	} else {
		m.vp.GotoTop()
	}
	m.shownPath = shown
}

// specsView stacks a change's deltas, each under its topic header. Deltas
// of an active change are compared with the current main specs.
func (m *Model) specsView(t *tab, w int) string {
	c := t.change
	var parts []string
	if c.Archived {
		for _, d := range t.deltas {
			if d.Modified > 0 {
				parts = append(parts, " "+m.theme.muted.Render("Comparison marks are shown for active changes only."))
				break
			}
		}
	}
	for _, d := range t.deltas {
		opts := docOpts{kind: docSpec, fold: m.fold, untitled: true}
		if !c.Archived {
			opts.base = m.mainSpecPath(d.Capability)
		}
		out, err := m.rend.render(d.Path, w, m.theme.dark, opts)
		if err != nil {
			out = "  " + m.theme.red.Render(err.Error())
		}
		parts = append(parts, topicHeader(d, w, m.theme)+"\n"+out)
	}
	return "\n" + strings.Join(parts, "\n\n")
}

// mainSpecPath is the main spec of a capability, existing or not.
func (m *Model) mainSpecPath(capability string) string {
	for _, s := range m.ws.Specs {
		if s.ID == capability {
			return s.Path
		}
	}
	return filepath.Join(m.ws.Dir, "specs", filepath.FromSlash(capability), "spec.md")
}

// tasksLine heads a Tasks tab: a progress bar and "N / M completed".
func tasksLine(p openspec.TaskProgress, w int, t theme) string {
	if p.Total == 0 {
		return " " + t.muted.Render("No tasks yet.")
	}
	st := t.yellow
	if p.Done == p.Total {
		st = t.green
	}
	barW := min(30, max(w-24, 5))
	return " " + progressBar(p, barW, t) + " " + st.Render(fmt.Sprintf("%d / %d completed", p.Done, p.Total))
}

// --- update ----------------------------------------------------------------

func (m *Model) setStatus(s string) tea.Cmd {
	m.status = s
	m.statusSeq++
	seq := m.statusSeq
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg { return statusClearMsg{seq} })
}

func (m *Model) reload() error {
	ws, err := openspec.LoadRoot(m.opts.Root)
	if err != nil {
		return err
	}
	m.ws = ws
	m.list.rebuild(ws)
	if m.searching {
		cursor := m.search.cursor
		m.search.ix = openspec.NewSearchIndex(ws)
		m.runSearch()
		m.moveResult(cursor)
		return nil
	}
	m.syncDetail(true)
	return nil
}

func (m *Model) selectTab(i int) {
	if i < 0 || i >= len(m.tabs) || i == m.tabIdx {
		return
	}
	m.tabIdx = i
	m.tabKey = m.tabs[i].key
	m.loadDoc(false)
}

func (m *Model) afterMove() {
	m.syncDetail(false)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height, m.ready = msg.Width, msg.Height, true
		m.layout()
		m.syncDetail(true)
		return m, nil

	case tea.BackgroundColorMsg:
		dark := msg.IsDark()
		if dark != m.theme.dark {
			m.theme = newTheme(dark)
			m.help.Styles = help.DefaultStyles(dark)
			m.syncDetail(true)
		}
		return m, nil

	case fsChangedMsg:
		var cmd tea.Cmd
		if err := m.reload(); err != nil {
			cmd = m.setStatus("reload failed: " + err.Error())
		}
		if m.watch != nil {
			cmd = tea.Batch(cmd, waitForChange(m.watch.C))
		}
		return m, cmd

	case editorDoneMsg:
		if msg.err != nil {
			_ = m.reload()
			return m, m.setStatus("editor: " + msg.err.Error())
		}
		if err := m.reload(); err != nil {
			return m, m.setStatus("reload failed: " + err.Error())
		}
		return m, nil

	case statusClearMsg:
		if msg.seq == m.statusSeq {
			m.status = ""
		}
		return m, nil

	case tea.MouseWheelMsg:
		return m, m.handleWheel(msg.Mouse())

	case tea.MouseClickMsg:
		return m, m.handleClick(msg.Mouse())

	case tea.KeyPressMsg:
		return m, m.handleKey(msg)
	}
	return m, nil
}

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	if msg.String() == "ctrl+c" {
		return tea.Quit
	}
	if m.searching {
		return m.handleSearchKey(msg)
	}
	if m.filtering {
		switch msg.String() {
		case "esc":
			m.filtering = false
			m.filter.Blur()
			m.filter.SetValue("")
			m.applyFilter("")
			return nil
		case "enter":
			m.filtering = false
			m.filter.Blur()
			m.layout()
			return nil
		}
		var cmd tea.Cmd
		m.filter, cmd = m.filter.Update(msg)
		m.applyFilter(m.filter.Value())
		return cmd
	}

	k := m.keys
	switch {
	case key.Matches(msg, k.Quit):
		return tea.Quit
	case key.Matches(msg, k.Help):
		m.help.ShowAll = !m.help.ShowAll
		m.layout()
		m.syncDetail(true)
		return nil
	case key.Matches(msg, k.Filter):
		m.filtering = true
		m.focus = paneList
		m.filter.SetValue(m.list.filter)
		m.layout()
		return m.filter.Focus()
	case key.Matches(msg, k.Focus):
		if m.focus == paneList {
			m.focus = paneDetail
		} else {
			m.focus = paneList
		}
		return nil
	case key.Matches(msg, k.Back):
		if m.focus == paneDetail {
			m.focus = paneList
		} else if m.list.filter != "" {
			m.filter.SetValue("")
			m.applyFilter("")
		}
		return nil
	case key.Matches(msg, k.Reload):
		if err := m.reload(); err != nil {
			return m.setStatus("reload failed: " + err.Error())
		}
		return m.setStatus("reloaded " + m.now().Format("15:04:05"))
	case key.Matches(msg, k.Edit):
		return m.openEditor()
	case key.Matches(msg, k.Fold):
		m.fold = (m.fold + 1) % numFoldModes
		m.loadDoc(true)
		return m.setStatus(m.fold.describe())
	case key.Matches(msg, k.Search):
		return m.openSearch()
	case key.Matches(msg, k.PrevTab):
		m.selectTab(m.tabIdx - 1)
		return nil
	case key.Matches(msg, k.NextTab):
		m.selectTab(m.tabIdx + 1)
		return nil
	case key.Matches(msg, k.PickTab):
		m.selectTab(int(msg.String()[0] - '1'))
		return nil
	case key.Matches(msg, k.PageUp):
		m.vp.PageUp()
		return nil
	case key.Matches(msg, k.PageDown):
		m.vp.PageDown()
		return nil
	case key.Matches(msg, k.HalfUp):
		m.vp.HalfPageUp()
		return nil
	case key.Matches(msg, k.HalfDown):
		m.vp.HalfPageDown()
		return nil
	}

	if m.focus == paneDetail {
		switch {
		case key.Matches(msg, k.Up):
			m.vp.ScrollUp(1)
		case key.Matches(msg, k.Down):
			m.vp.ScrollDown(1)
		case key.Matches(msg, k.Top):
			m.vp.GotoTop()
		case key.Matches(msg, k.Bottom):
			m.vp.GotoBottom()
		}
		return nil
	}

	switch {
	case key.Matches(msg, k.Up):
		m.list.move(-1)
		m.afterMove()
	case key.Matches(msg, k.Down):
		m.list.move(1)
		m.afterMove()
	case key.Matches(msg, k.Top):
		m.list.setCursor(0)
		m.afterMove()
	case key.Matches(msg, k.Bottom):
		m.list.setCursor(len(m.list.rows) - 1)
		m.afterMove()
	case key.Matches(msg, k.Open):
		r, ok := m.list.selected()
		if !ok {
			return nil
		}
		if r.kind == rowHeader {
			if m.list.filter == "" {
				m.list.toggle(r.section)
				m.list.rebuild(m.ws)
				m.syncDetail(true)
			}
			return nil
		}
		m.focus = paneDetail
	}
	return nil
}

func (m *Model) applyFilter(s string) {
	m.list.filter = s
	m.list.rebuild(m.ws)
	if r, ok := m.list.selected(); (!ok || r.kind == rowHeader) && s != "" {
		m.list.firstItem()
	}
	m.layout()
	m.syncDetail(true)
}

// The list's first row is at screen line 2: the title line, then the border.
const listTop = 2

func (m *Model) handleWheel(mo tea.Mouse) tea.Cmd {
	delta := 0
	switch mo.Button {
	case tea.MouseWheelUp:
		delta = -1
	case tea.MouseWheelDown:
		delta = 1
	default:
		return nil
	}
	if mo.X < m.listW {
		if m.searching {
			m.moveResult(delta)
			return nil
		}
		m.list.move(delta)
		m.afterMove()
		return nil
	}
	if delta < 0 {
		m.vp.ScrollUp(3)
	} else {
		m.vp.ScrollDown(3)
	}
	return nil
}

func (m *Model) handleClick(mo tea.Mouse) tea.Cmd {
	if mo.Button != tea.MouseLeft {
		return nil
	}
	if mo.X >= m.listW {
		m.focus = paneDetail
		return nil
	}
	m.focus = paneList
	if m.searching {
		if mo.Y >= listTop && mo.Y < listTop+m.list.height {
			m.moveResult(m.search.offset + (mo.Y-listTop)/2 - m.search.cursor)
		}
		return nil
	}
	i := m.list.offset + mo.Y - listTop
	if mo.Y < listTop || mo.Y >= listTop+m.list.height || i >= len(m.list.rows) {
		return nil
	}
	if i == m.list.cursor {
		if r := m.list.rows[i]; r.kind == rowHeader && m.list.filter == "" {
			m.list.toggle(r.section)
			m.list.rebuild(m.ws)
			m.syncDetail(true)
		}
		return nil
	}
	m.list.setCursor(i)
	m.afterMove()
	return nil
}

func defaultEditorCmd(path string) *exec.Cmd {
	ed := os.Getenv("VISUAL")
	if ed == "" {
		ed = os.Getenv("EDITOR")
	}
	if ed == "" {
		ed = "vi"
	}
	parts := strings.Fields(ed)
	return exec.Command(parts[0], append(parts[1:], path)...)
}

func (m *Model) openEditor() tea.Cmd {
	t := m.currentTab()
	if t == nil || t.path == "" {
		return m.setStatus("no file to open")
	}
	return tea.ExecProcess(m.editorCmd(t.path), func(err error) tea.Msg { return editorDoneMsg{err} })
}

// --- view ------------------------------------------------------------------

func (m *Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.WindowTitle = "openspec-tui · " + filepath.Base(m.opts.Root)
	return v
}

func (m *Model) render() string {
	if !m.ready {
		return ""
	}
	t := m.theme
	title := m.titleLine()

	listInnerW := m.listW - 2
	listView := m.list.view(listInnerW, m.focus == paneList, t)
	if m.searching {
		listView = m.searchView(listInnerW)
	}
	left := t.pane(m.focus == paneList).Render(fit(listView, listInnerW, m.bodyH-2))

	dw := m.detailInnerW()
	var parts []string
	if m.header != "" {
		parts = append(parts, m.header)
	}
	parts = append(parts, tabBar(m.tabs, m.tabIdx, dw, t))
	parts = append(parts, t.faintText.Render(strings.Repeat("─", dw)))
	parts = append(parts, m.vp.View())
	right := t.pane(m.focus == paneDetail).Render(fit(strings.Join(parts, "\n"), dw, m.bodyH-2))

	body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	return lipgloss.JoinVertical(lipgloss.Left, title, body, m.footer())
}

func (m *Model) titleLine() string {
	t := m.theme
	root := tildePath(m.ws.Root)
	counts := plural(len(m.ws.Changes), "change") + " · " + plural(len(m.ws.Specs), "spec") +
		fmt.Sprintf(" · %d archived", len(m.ws.Archived))
	if m.watch != nil {
		counts += " · live"
	}
	right := t.titleMuted.Render(counts + " ")
	brand := t.title.Render(" OpenSpec")
	// The counts win over the path: a long path is cut from the left.
	room := m.width - lipgloss.Width(brand) - lipgloss.Width(right) - 4
	if room < 8 {
		return truncate(brand+"  "+right, m.width)
	}
	if w := lipgloss.Width(root); w > room {
		root = "…" + ansi.TruncateLeft(root, w-room+1, "")
	}
	left := brand + t.titleMuted.Render(" · "+root)
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	return left + strings.Repeat(" ", max(gap, 1)) + right
}

func (m *Model) footer() string {
	if m.searching {
		return m.searchFooter()
	}
	if m.filtering {
		return truncate(" "+m.filter.View(), m.width)
	}
	if m.status != "" {
		return truncate(" "+m.theme.status.Render(m.status), m.width)
	}
	h := m.help.View(m.keys)
	if m.list.filter != "" && !m.help.ShowAll {
		h = m.theme.yellow.Render("filter: "+m.list.filter) + m.theme.muted.Render(" (esc clears) · ") + h
	}
	if m.help.ShowAll {
		return h
	}
	return truncate(" "+h, m.width)
}

// tildePath writes a path under the home directory as ~/...
func tildePath(p string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, home+string(filepath.Separator)) {
		return "~" + p[len(home):]
	}
	return p
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}
