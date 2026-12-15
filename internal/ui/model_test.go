package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/tomstejskal/openspec-tui/internal/openspec"
)

var fixedNow = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

func fixtureRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../../testdata/project")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// copyFixture copies the fixture project so a test may change it.
func copyFixture(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	if err := os.CopyFS(dst, os.DirFS(fixtureRoot(t))); err != nil {
		t.Fatal(err)
	}
	return dst
}

func newTestModel(t *testing.T, root string, w, h int) *Model {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	m, err := New(Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	m.now = func() time.Time { return fixedNow }
	m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return m
}

func press(s string) tea.KeyPressMsg {
	named := map[string]rune{
		"enter": tea.KeyEnter, "tab": tea.KeyTab, "esc": tea.KeyEscape,
		"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
		"pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown, "home": tea.KeyHome, "end": tea.KeyEnd,
	}
	if c, ok := named[s]; ok {
		return tea.KeyPressMsg{Code: c}
	}
	if s == "space" {
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	if rest, ok := strings.CutPrefix(s, "ctrl+"); ok {
		return tea.KeyPressMsg{Code: rune(rest[0]), Mod: tea.ModCtrl}
	}
	r := []rune(s)[0]
	return tea.KeyPressMsg{Code: r, Text: s}
}

func send(m *Model, keys ...string) tea.Cmd {
	var cmd tea.Cmd
	for _, k := range keys {
		_, cmd = m.Update(press(k))
	}
	return cmd
}

func typeText(m *Model, s string) {
	for _, r := range s {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func selectKey(t *testing.T, m *Model, key string) {
	t.Helper()
	for i, r := range m.list.rows {
		if r.key() == key {
			m.list.setCursor(i)
			m.afterMove()
			return
		}
	}
	t.Fatalf("row %q not in list", key)
}

func rowKeys(m *Model) []string {
	var out []string
	for _, r := range m.list.rows {
		out = append(out, r.key())
	}
	return out
}

func tabTitles(m *Model) []string {
	var out []string
	for _, tb := range m.tabs {
		out = append(out, tb.title)
	}
	return out
}

func plain(s string) string { return ansi.Strip(s) }

func checkFrame(t *testing.T, m *Model) string {
	t.Helper()
	out := m.render()
	lines := strings.Split(out, "\n")
	if len(lines) != m.height {
		t.Errorf("%dx%d frame has %d lines, want %d", m.width, m.height, len(lines), m.height)
	}
	for i, l := range lines {
		if w := lipgloss.Width(l); w > m.width {
			t.Errorf("%dx%d line %d is %d wide: %q", m.width, m.height, i, w, plain(l))
		}
	}
	return out
}

// --- 4.1 layout --------------------------------------------------------------

func TestLayout(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {160, 50}, {60, 15}} {
		m := newTestModel(t, fixtureRoot(t), size[0], size[1])
		out := plain(checkFrame(t, m))
		first := strings.SplitN(out, "\n", 2)[0]
		if !strings.Contains(first, "6 changes · 2 specs · 3 archived") || !strings.Contains(first, "OpenSpec") {
			t.Errorf("title line = %q", first)
		}
		if m.focus != paneList {
			t.Errorf("list should have focus at start")
		}
	}
}

// --- 4.2 sectioned list, row summaries ----------------------------------------

func TestSectionedList(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 120, 40)
	want := []string{
		"overview", "header:0", "change:add-export", "change:billing/add-vat", "change:mystery",
		"change:only-proposal", "change:refactor-only", "change:rfc-change",
		"header:1", "spec:data-export", "spec:identity/user-auth",
		"header:2", "header:3",
	}
	if got := rowKeys(m); !reflect.DeepEqual(got, want) {
		t.Fatalf("rows = %v\nwant %v", got, want)
	}
	if r, _ := m.list.selected(); r.key() != "overview" {
		t.Errorf("first selection = %s, want the overview", r.key())
	}
	out := plain(m.render())
	if !strings.Contains(out, "▸ Archive") || !strings.Contains(out, "▾ Changes") {
		t.Errorf("headers not rendered with fold arrows:\n%s", out)
	}

	selectKey(t, m, "header:2")
	send(m, "enter")
	got := rowKeys(m)
	if !reflect.DeepEqual(got[12:15], []string{"archive:2026-11-10-later", "archive:2026-11-03-add-localization", "archive:undated"}) {
		t.Errorf("expanded archive rows = %v", got[11:])
	}
	send(m, "space")
	if len(rowKeys(m)) != len(want) {
		t.Errorf("space did not fold the archive again")
	}
}

func TestRowSummaries(t *testing.T) {
	th := newTheme(true)
	c := &openspec.Change{ID: "done", Tasks: openspec.TaskProgress{Done: 11, Total: 11}}
	label, st := progressLabel(c, th)
	if label != "11/11" || st.Render("x") != th.green.Render("x") {
		t.Errorf("complete change label = %q in %v", label, st)
	}
	c.Tasks.Done = 3
	if _, st := progressLabel(c, th); st.Render("x") != th.yellow.Render("x") {
		t.Errorf("in-progress change should be yellow")
	}
	c.Tasks = openspec.TaskProgress{}
	if label, _ := progressLabel(c, th); label != "—" {
		t.Errorf("no-tasks label = %q", label)
	}

	m := newTestModel(t, fixtureRoot(t), 120, 40)
	out := plain(m.render())
	for _, s := range []string{"add-export", "3/8", "data-export", "2 req", "1/3"} {
		if !strings.Contains(out, s) {
			t.Errorf("list does not show %q", s)
		}
	}
	l := m.list
	row := l.renderRow(row{kind: rowChange, change: &openspec.Change{ID: "a-very-long-change-name-that-does-not-fit"}}, false, true, 24, th)
	if !strings.Contains(plain(row), "…") || lipgloss.Width(row) > 24 {
		t.Errorf("long row not cut with an ellipsis: %q", plain(row))
	}
}

// --- 4.3 detail pane -----------------------------------------------------------

func TestArtifactTabs(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 140, 40)
	selectKey(t, m, "change:add-export")
	want := []string{"Proposal", "Specs", "Design", "Tasks", "notes.mjs"}
	if got := tabTitles(m); !reflect.DeepEqual(got, want) {
		t.Errorf("add-export tabs = %v, want %v", got, want)
	}

	selectKey(t, m, "change:only-proposal")
	if got := tabTitles(m); !reflect.DeepEqual(got, []string{"Proposal", "Specs", "Design", "Tasks"}) {
		t.Errorf("only-proposal tabs = %v", got)
	}
	send(m, "4")
	doc := plain(m.vp.View())
	if !strings.Contains(doc, "Tasks is not written yet (blocked, needs specs, design)") {
		t.Errorf("missing artifact note, got:\n%s", doc)
	}
	bar := plain(tabBar(m.tabs, m.tabIdx, 100, m.theme))
	for _, s := range []string{"✓ Proposal", "○ Specs", "✗ Tasks"} {
		if !strings.Contains(bar, s) {
			t.Errorf("tab bar %q lacks %q", bar, s)
		}
	}

	selectKey(t, m, "change:rfc-change")
	if got := tabTitles(m); !reflect.DeepEqual(got, []string{"Rfc", "Plan"}) {
		t.Errorf("rfc-change tabs = %v (schema order)", got)
	}

	// Many tabs in a narrow bar scroll so the active one shows.
	selectKey(t, m, "change:add-export")
	narrow := plain(tabBar(m.tabs, 4, 30, m.theme))
	if !strings.Contains(narrow, "notes.mjs") || !strings.HasPrefix(narrow, "‹") || lipgloss.Width(narrow) > 30 {
		t.Errorf("narrow tab bar = %q", narrow)
	}
}

func TestDetailHeader(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 140, 40)
	selectKey(t, m, "change:add-export")
	h := plain(m.header)
	for _, s := range []string{"add-export", "in progress", "3/8 tasks", "Active for 13 days · since 2026-12-01", "schema spec-driven (built-in)", "Goal: Export in more formats"} {
		if !strings.Contains(h, s) {
			t.Errorf("change header lacks %q:\n%s", s, h)
		}
	}
	selectKey(t, m, "spec:data-export")
	h = plain(m.header)
	for _, s := range []string{"data-export", "2 requirements · 3 scenarios", "Lets users take their data", "Pending: add-export"} {
		if !strings.Contains(h, s) {
			t.Errorf("spec header lacks %q:\n%s", s, h)
		}
	}
	selectKey(t, m, "change:mystery")
	if h = plain(m.header); !strings.Contains(h, `⚠ schema "nope" not found`) {
		t.Errorf("mystery header lacks the warning:\n%s", h)
	}
}

// --- 4.4 rendering ---------------------------------------------------------------

func TestRenderCacheAndWrap(t *testing.T) {
	r := newRenderer()
	p := filepath.Join(fixtureRoot(t), "openspec", "specs", "data-export", "spec.md")
	if _, err := r.render(p, 60, true, docOpts{}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.render(p, 60, true, docOpts{}); err != nil {
		t.Fatal(err)
	}
	if r.hits != 1 || r.misses != 1 {
		t.Errorf("hits=%d misses=%d, want the second render cached", r.hits, r.misses)
	}
	out, _ := r.render(p, 40, true, docOpts{})
	if r.misses != 2 {
		t.Errorf("a new width must render again")
	}
	for _, l := range strings.Split(out, "\n") {
		if lipgloss.Width(l) > 40 {
			t.Errorf("line wider than 40: %q", plain(l))
		}
	}
	mjs := filepath.Join(fixtureRoot(t), "openspec", "changes", "add-export", "notes.mjs")
	code, _ := r.render(mjs, 60, false, docOpts{})
	if !strings.Contains(plain(code), `console.log("hello");`) {
		t.Errorf("code file not shown:\n%s", plain(code))
	}

	m := newTestModel(t, fixtureRoot(t), 160, 40)
	selectKey(t, m, "spec:data-export")
	m.Update(tea.WindowSizeMsg{Width: 70, Height: 40})
	checkFrame(t, m)
	for _, l := range strings.Split(m.vp.GetContent(), "\n") {
		if lipgloss.Width(l) > m.detailInnerW() {
			t.Errorf("after resize, line is %d wide (pane %d)", lipgloss.Width(l), m.detailInnerW())
		}
	}
}

// --- 4.5 keyboard and mouse -------------------------------------------------------

func TestKeyboardNavigation(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 140, 20)
	selectKey(t, m, "change:add-export")
	send(m, "j")
	if r, _ := m.list.selected(); r.key() != "change:billing/add-vat" {
		t.Errorf("j moved to %s", r.key())
	}
	send(m, "k", "G")
	if m.list.cursor != len(m.list.rows)-1 {
		t.Errorf("G did not go to the last row")
	}
	send(m, "g")
	if m.list.cursor != 0 {
		t.Errorf("g did not go to the first row")
	}

	// The Tasks tab is kept while moving between changes.
	selectKey(t, m, "change:add-export")
	send(m, "4")
	if m.tabs[m.tabIdx].title != "Tasks" {
		t.Fatalf("4 picked %q", m.tabs[m.tabIdx].title)
	}
	send(m, "j", "j", "j")
	if r, _ := m.list.selected(); r.key() != "change:only-proposal" || m.tabs[m.tabIdx].title != "Tasks" {
		t.Errorf("on %s the tab is %q, want Tasks", r.key(), m.tabs[m.tabIdx].title)
	}
	send(m, "h")
	if m.tabs[m.tabIdx].title != "Design" {
		t.Errorf("h moved to %q", m.tabs[m.tabIdx].title)
	}
	send(m, "l", "right")
	if m.tabs[m.tabIdx].title != "Tasks" {
		t.Errorf("l stops at the last tab, got %q", m.tabs[m.tabIdx].title)
	}

	// Focus moves with enter / tab / esc; in the detail pane j scrolls.
	selectKey(t, m, "spec:data-export")
	send(m, "enter")
	if m.focus != paneDetail {
		t.Fatalf("enter did not focus the detail pane")
	}
	before := m.list.cursor
	send(m, "j", "j")
	if m.vp.YOffset() != 2 || m.list.cursor != before {
		t.Errorf("j in detail: offset %d cursor %d", m.vp.YOffset(), m.list.cursor)
	}
	send(m, "esc")
	if m.focus != paneList {
		t.Errorf("esc did not return to the list")
	}
	send(m, "ctrl+d")
	if m.vp.YOffset() <= 2 {
		t.Errorf("ctrl+d from the list did not scroll the document")
	}
	send(m, "tab")
	if m.focus != paneDetail {
		t.Errorf("tab did not switch focus")
	}

	send(m, "?")
	if !m.help.ShowAll {
		t.Errorf("? did not open full help")
	}
	checkFrame(t, m)
	send(m, "?")

	if cmd := send(m, "q"); cmd == nil || !isQuit(cmd) {
		t.Errorf("q did not quit")
	}
}

func isQuit(cmd tea.Cmd) bool {
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestMouse(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 140, 20)
	selectKey(t, m, "spec:data-export")
	cursor := m.list.cursor
	m.Update(tea.MouseWheelMsg{X: m.listW + 10, Y: 10, Button: tea.MouseWheelDown})
	if m.vp.YOffset() != 3 || m.list.cursor != cursor {
		t.Errorf("wheel over document: offset %d, cursor %d→%d", m.vp.YOffset(), cursor, m.list.cursor)
	}
	m.Update(tea.MouseWheelMsg{X: 2, Y: 5, Button: tea.MouseWheelDown})
	if m.list.cursor != cursor+1 {
		t.Errorf("wheel over list did not move the list")
	}
	m.Update(tea.MouseClickMsg{X: 3, Y: listTop + 2, Button: tea.MouseLeft})
	if m.list.cursor != m.list.offset+2 {
		t.Errorf("click selected row %d, want %d", m.list.cursor, m.list.offset+2)
	}
}

// --- 4.6 filter ------------------------------------------------------------------

func TestFilter(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 120, 30)
	send(m, "/")
	if !m.filtering {
		t.Fatal("/ did not open the filter")
	}
	typeText(m, "EXPORT")
	want := []string{"header:0", "change:add-export", "header:1", "spec:data-export"}
	if got := rowKeys(m); !reflect.DeepEqual(got, want) {
		t.Errorf("filtered rows = %v, want %v", got, want)
	}
	checkFrame(t, m)
	send(m, "enter")
	if m.filtering || m.list.filter != "EXPORT" {
		t.Errorf("enter should keep the filter and leave the input")
	}
	send(m, "/")
	if m.filter.Value() != "EXPORT" {
		t.Errorf("reopening the filter should keep its text for editing, got %q", m.filter.Value())
	}
	send(m, "esc", "/")
	typeText(m, "later")
	if got := rowKeys(m); !reflect.DeepEqual(got, []string{"header:2", "archive:2026-11-10-later"}) {
		t.Errorf("a filter expands the folded archive: %v", got)
	}
	send(m, "esc")
	if m.filtering || m.list.filter != "" || len(m.list.rows) != 13 {
		t.Errorf("esc should clear the filter: filter=%q rows=%d", m.list.filter, len(m.list.rows))
	}
}

// --- 5.2 reload ------------------------------------------------------------------

func TestReloadKeepsPlace(t *testing.T) {
	root := copyFixture(t)
	m := newTestModel(t, root, 140, 16)
	selectKey(t, m, "change:add-export")
	send(m, "4", "tab", "j", "j")
	if m.vp.YOffset() != 2 {
		t.Fatalf("setup: offset %d", m.vp.YOffset())
	}

	tasks := filepath.Join(root, "openspec", "changes", "add-export", "tasks.md")
	data, _ := os.ReadFile(tasks)
	os.WriteFile(tasks, []byte(strings.Replace(string(data), "- [ ] 1.3 open", "- [x] 1.3 open", 1)), 0o644)
	m.Update(fsChangedMsg{})
	r, _ := m.list.selected()
	if r.key() != "change:add-export" || m.tabs[m.tabIdx].title != "Tasks" || m.vp.YOffset() != 2 {
		t.Errorf("after reload: row %s tab %q offset %d", r.key(), m.tabs[m.tabIdx].title, m.vp.YOffset())
	}
	if r.change.Tasks.Done != 4 || !strings.Contains(plain(m.header), "4/8 tasks") {
		t.Errorf("progress not refreshed: %+v", r.change.Tasks)
	}

	// The shown change is archived: the selection moves to a neighbour.
	src := filepath.Join(root, "openspec", "changes", "add-export")
	if err := os.Rename(src, filepath.Join(root, "openspec", "changes", "archive", "2026-12-14-add-export")); err != nil {
		t.Fatal(err)
	}
	m.Update(fsChangedMsg{})
	r, ok := m.list.selected()
	if !ok || r.kind == rowHeader || r.key() == "change:add-export" {
		t.Errorf("after archiving, selection = %v %s", ok, r.key())
	}
	checkFrame(t, m)

	// Manual reload with watching off.
	os.WriteFile(filepath.Join(root, "openspec", "changes", "new-one.md"), nil, 0o644)
	os.MkdirAll(filepath.Join(root, "openspec", "changes", "brand-new"), 0o755)
	os.WriteFile(filepath.Join(root, "openspec", "changes", "brand-new", "proposal.md"), []byte("# P\n"), 0o644)
	send(m, "esc", "r")
	if !strings.Contains(m.status, "reloaded") {
		t.Errorf("status after r = %q", m.status)
	}
	found := false
	for _, k := range rowKeys(m) {
		found = found || k == "change:brand-new"
	}
	if !found {
		t.Errorf("r did not pick up the new change: %v", rowKeys(m))
	}
}

// --- 5.3 editor ------------------------------------------------------------------

func TestOpenInEditor(t *testing.T) {
	root := copyFixture(t)
	m := newTestModel(t, root, 140, 30)
	var opened []string
	m.editorCmd = func(path string) *exec.Cmd {
		opened = append(opened, path)
		return exec.Command("true")
	}
	selectKey(t, m, "change:add-export")
	if cmd := send(m, "e"); cmd == nil {
		t.Fatal("e returned no command")
	}
	want := filepath.Join(root, "openspec", "changes", "add-export", "proposal.md")
	if !reflect.DeepEqual(opened, []string{want}) {
		t.Errorf("editor opened %v, want %s", opened, want)
	}

	// The editor saves; on return the browser shows the saved text.
	os.WriteFile(want, []byte("# Proposal\n\nEdited in the editor.\n"), 0o644)
	m.Update(editorDoneMsg{})
	if !strings.Contains(plain(m.vp.GetContent()), "Edited in the editor.") {
		t.Errorf("document not reloaded after the editor:\n%s", plain(m.vp.GetContent()))
	}

	selectKey(t, m, "change:only-proposal")
	send(m, "4")
	send(m, "e")
	if len(opened) != 1 || m.status != "no file to open" {
		t.Errorf("unwritten artifact: opened=%v status=%q", opened, m.status)
	}
}

func TestDefaultEditorCmd(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "code -w")
	if got := defaultEditorCmd("/x.md").Args; !reflect.DeepEqual(got, []string{"code", "-w", "/x.md"}) {
		t.Errorf("EDITOR args = %v", got)
	}
	t.Setenv("VISUAL", "hx")
	if got := defaultEditorCmd("/x.md").Args; !reflect.DeepEqual(got, []string{"hx", "/x.md"}) {
		t.Errorf("VISUAL args = %v", got)
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	if got := defaultEditorCmd("/x.md").Args; got[0] != "vi" {
		t.Errorf("fallback = %v", got)
	}
}
