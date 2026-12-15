package ui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/tomstejskal/openspec-tui/internal/openspec"
)

// searchState is the full-text search that replaces the list while open.
type searchState struct {
	input       textinput.Model
	ix          *openspec.SearchIndex // built when the search opens, dropped on close
	results     []openspec.SearchResult
	cursor      int
	offset      int
	savedTabKey string
}

func newSearchState() searchState {
	in := textinput.New()
	in.Prompt = "search: "
	in.Placeholder = "text in specs and changes"
	return searchState{input: in}
}

func (m *Model) openSearch() tea.Cmd {
	m.searching = true
	m.focus = paneList
	m.search.ix = openspec.NewSearchIndex(m.ws)
	m.search.input.SetValue("")
	m.search.results, m.search.cursor, m.search.offset = nil, 0, 0
	m.search.savedTabKey = m.tabKey
	m.layout()
	m.preview()
	return m.search.input.Focus()
}

func (m *Model) closeSearch() {
	m.searching = false
	m.search.input.Blur()
	m.search.ix, m.search.results = nil, nil
	m.layout()
}

func (m *Model) runSearch() {
	m.search.results = m.search.ix.Search(m.search.input.Value())
	m.search.cursor, m.search.offset = 0, 0
	m.preview()
}

func (m *Model) handleSearchKey(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		m.closeSearch()
		m.tabKey = m.search.savedTabKey
		m.syncDetail(false)
		return nil
	case "enter":
		if m.search.cursor < len(m.search.results) {
			res := m.search.results[m.search.cursor]
			m.closeSearch()
			m.jumpTo(res)
		}
		return nil
	case "up", "ctrl+p":
		m.moveResult(-1)
		return nil
	case "down", "ctrl+n":
		m.moveResult(1)
		return nil
	case "pgup":
		m.vp.PageUp()
		return nil
	case "pgdown":
		m.vp.PageDown()
		return nil
	}
	before := m.search.input.Value()
	var cmd tea.Cmd
	m.search.input, cmd = m.search.input.Update(msg)
	if m.search.input.Value() != before {
		m.runSearch()
	}
	return cmd
}

// resultRows is how many results fit in the list pane, two lines each.
func (m *Model) resultRows() int { return max(m.list.height/2, 1) }

func (m *Model) moveResult(delta int) {
	n := len(m.search.results)
	if n == 0 {
		return
	}
	s := &m.search
	s.cursor = min(max(s.cursor+delta, 0), n-1)
	if s.cursor < s.offset {
		s.offset = s.cursor
	}
	if s.cursor >= s.offset+m.resultRows() {
		s.offset = s.cursor - m.resultRows() + 1
	}
	m.preview()
}

// resultRow is the list row a result points at.
func resultRow(res openspec.SearchResult) row {
	switch res.Kind {
	case openspec.ResultSpec:
		return row{kind: rowSpec, section: secSpecs, spec: res.Spec}
	case openspec.ResultArchived:
		return row{kind: rowChange, section: secArchive, change: res.Change}
	}
	return row{kind: rowChange, section: secChanges, change: res.Change}
}

// tabKeyFor is the key of the tab showing file, or "".
func tabKeyFor(tabs []tab, file string) string {
	for _, t := range tabs {
		if t.path == file && file != "" {
			return t.key
		}
	}
	return ""
}

// preview shows the selected result's item on the tab of its document.
func (m *Model) preview() {
	if m.search.cursor >= len(m.search.results) {
		m.showRow(row{}, false, false, "")
		return
	}
	res := m.search.results[m.search.cursor]
	r := resultRow(res)
	m.showRow(r, true, false, tabKeyFor(tabsFor(r), res.File))
}

// jumpTo selects a result's item in the list, opening its section and
// clearing a filter that hides it, and shows the tab of its document.
func (m *Model) jumpTo(res openspec.SearchResult) {
	r := resultRow(res)
	if m.list.filter != "" {
		m.filter.SetValue("")
		m.list.filter = ""
	}
	m.list.collapsed[r.section] = false
	m.list.rebuild(m.ws)
	for i, lr := range m.list.rows {
		if lr.key() == r.key() {
			m.list.setCursor(i)
			break
		}
	}
	if k := tabKeyFor(tabsFor(r), res.File); k != "" {
		m.tabKey = k
	}
	m.focus = paneDetail
	m.layout()
	m.syncDetail(false)
}

// searchView renders the results in the list pane.
func (m *Model) searchView(width int) string {
	t := m.theme
	s := m.search
	if strings.TrimSpace(s.input.Value()) == "" {
		return t.muted.Render(" Type to search the text\n of specs and changes.")
	}
	if len(s.results) == 0 {
		return t.muted.Render(" No matches.")
	}
	var lines []string
	end := min(s.offset+m.resultRows(), len(s.results))
	for i := s.offset; i < end; i++ {
		res := s.results[i]
		kind := res.Kind.String()
		name := truncate(res.Name, width-lipgloss.Width(kind)-3)
		first := " " + padRight(name, width-lipgloss.Width(kind)-2) + kind
		snip := " " + snippetLine(res, width-2, t)
		if i == s.cursor {
			lines = append(lines, t.rowSelected.Render(padRight(truncate(first, width), width)))
		} else {
			lines = append(lines, truncate(" "+t.bold.Render(padRight(name, width-lipgloss.Width(kind)-2))+t.muted.Render(kind), width))
		}
		lines = append(lines, truncate(snip, width))
	}
	return strings.Join(lines, "\n")
}

// snippetLine shows a result's snippet from shortly before the match, the
// match highlighted.
func snippetLine(res openspec.SearchResult, width int, t theme) string {
	r := []rune(res.Snippet)
	if res.MatchLen == 0 || res.MatchAt+res.MatchLen > len(r) {
		return t.muted.Render(truncate(res.Snippet, width))
	}
	start := max(res.MatchAt-8, 0)
	pre := string(r[start:res.MatchAt])
	if start > 0 {
		pre = "…" + pre
	}
	hit := lipgloss.NewStyle().Bold(true).Foreground(t.cYellow)
	out := t.muted.Render(pre) + hit.Render(string(r[res.MatchAt:res.MatchAt+res.MatchLen])) +
		t.muted.Render(string(r[res.MatchAt+res.MatchLen:]))
	return truncate(out, width)
}

func (m *Model) searchFooter() string {
	right := ""
	if strings.TrimSpace(m.search.input.Value()) != "" {
		right = m.theme.muted.Render(plural(len(m.search.results), "result") + " · enter opens · esc closes ")
	}
	left := truncate(" "+m.search.input.View(), max(m.width-lipgloss.Width(right)-1, 10))
	gap := max(m.width-lipgloss.Width(left)-lipgloss.Width(right), 1)
	return truncate(left+strings.Repeat(" ", gap)+right, m.width)
}
