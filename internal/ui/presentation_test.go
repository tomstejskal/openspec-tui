package ui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tomstejskal/openspec-tui/internal/openspec"
)

// --- Overview --------------------------------------------------------------------

func day(s string) time.Time {
	d, _ := openspec.ParseDate(s)
	return d
}

func archivedChange(id, created, archived string) *openspec.Change {
	return &openspec.Change{ID: id, Archived: true, ArchivedOn: archived, Created: day(created), ArchivedAt: day(archived)}
}

func TestOverviewStatistics(t *testing.T) {
	now := day("2026-12-14")
	ws := &openspec.Workspace{}
	for i := range 7 {
		ws.Specs = append(ws.Specs, &openspec.Spec{ID: fmt.Sprint(i)})
		ws.Archived = append(ws.Archived, archivedChange(fmt.Sprint(i), "", fmt.Sprintf("2026-11-%02d", i+1)))
	}
	ws.Changes = []*openspec.Change{
		{ID: "a", Tasks: openspec.TaskProgress{Done: 40, Total: 50}},
		{ID: "b", Tasks: openspec.TaskProgress{Done: 10, Total: 10}},
	}
	ws.Archived[0].Tasks = openspec.TaskProgress{Done: 40, Total: 40}
	st := computeStats(ws, now)
	if st.specs != 7 || st.active != 2 || st.archived != 7 || st.tasks != "90%" {
		t.Errorf("stats = %+v", st)
	}
	out := plain(statBoxes(st, 120, newTheme(true)))
	for _, s := range []string{"specs", "active", "archived", "90%", "tasks done", "avg lifecycle", "stale"} {
		if !strings.Contains(out, s) {
			t.Errorf("boxes lack %q:\n%s", s, out)
		}
	}
	if strings.Count(out, "\n") != 3 {
		t.Errorf("six boxes at 120 columns should take one row:\n%s", out)
	}
	if narrow := plain(statBoxes(st, 50, newTheme(true))); strings.Count(narrow, "\n") != 7 {
		t.Errorf("at 50 columns the boxes should take two rows:\n%s", narrow)
	}

	ws.Changes[0].Tasks = openspec.TaskProgress{Done: 189, Total: 190}
	ws.Archived[0].Tasks = openspec.TaskProgress{}
	if st := computeStats(ws, now); st.tasks != "99%" {
		t.Errorf("199 of 200 = %s, want 99%%", st.tasks)
	}
	if st := computeStats(&openspec.Workspace{}, now); st.tasks != "—" || st.avgLifecycle != "—" {
		t.Errorf("empty project = %+v", st)
	}
}

func TestAverageLifecycle(t *testing.T) {
	now := day("2026-12-14")
	ws := &openspec.Workspace{Archived: []*openspec.Change{
		archivedChange("a", "2026-11-01", "2026-11-06"),
		archivedChange("b", "2026-11-01", "2026-11-11"),
		archivedChange("c", "2026-11-01", "2026-11-16"),
		archivedChange("undated", "", "2026-11-20"),
	}}
	if got := computeStats(ws, now).avgLifecycle; got != "10d" {
		t.Errorf("5, 10, 15 days = %s, want 10d", got)
	}
	ws.Archived = []*openspec.Change{
		archivedChange("a", "2026-11-01", "2026-11-01"),
		archivedChange("b", "2026-11-01", "2026-11-01"),
		archivedChange("c", "2026-11-01", "2026-11-02"),
	}
	if got := computeStats(ws, now).avgLifecycle; got != "<1d" {
		t.Errorf("0, 0, 1 days = %s, want <1d", got)
	}
}

func TestStaleChanges(t *testing.T) {
	now := day("2026-12-14")
	ago := func(n int) time.Time { return now.AddDate(0, 0, -n) }
	ws := &openspec.Workspace{Changes: []*openspec.Change{
		{ID: "a", Created: ago(40)}, {ID: "b", Created: ago(31)}, {ID: "c", Created: ago(30)}, {ID: "d"},
	}}
	if got := computeStats(ws, now).stale; got != 2 {
		t.Errorf("stale = %d, want 2", got)
	}
}

func TestOverviewLists(t *testing.T) {
	now := day("2026-12-14")
	ws := &openspec.Workspace{Changes: []*openspec.Change{
		{ID: "add-export", Created: day("2026-12-09"), Tasks: openspec.TaskProgress{Done: 3, Total: 8}},
	}}
	for i := 1; i <= 14; i++ {
		ws.Archived = append([]*openspec.Change{archivedChange(fmt.Sprintf("arch-%02d", i), "", fmt.Sprintf("2026-11-%02d", i))}, ws.Archived...)
	}
	out := plain(overviewView(ws, 100, now, newTheme(true)))
	line := ""
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "add-export") {
			line = l
		}
	}
	for _, s := range []string{"█", "3/8", "Dec 09 · 5d"} {
		if !strings.Contains(line, s) {
			t.Errorf("active line %q lacks %q", line, s)
		}
	}
	for i := 5; i <= 14; i++ {
		if !strings.Contains(out, fmt.Sprintf("arch-%02d", i)) {
			t.Errorf("recent archive lacks arch-%02d", i)
		}
	}
	for i := 1; i <= 4; i++ {
		if strings.Contains(out, fmt.Sprintf("arch-%02d", i)) {
			t.Errorf("recent archive lists the old arch-%02d", i)
		}
	}
	if strings.Index(out, "arch-14") > strings.Index(out, "arch-05") {
		t.Error("recent archive is not newest first")
	}
	if empty := plain(overviewView(&openspec.Workspace{}, 80, now, newTheme(true))); !strings.Contains(empty, "No active changes.") {
		t.Errorf("empty overview:\n%s", empty)
	}
}

func TestOpeningOnTheOverview(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 140, 40)
	if r, _ := m.list.selected(); r.kind != rowOverview {
		t.Fatalf("opened on %s", r.key())
	}
	frame := plain(m.render())
	for _, s := range []string{"◆ Overview", "tasks done", "Active changes", "Recently archived", "add-export", "later"} {
		if !strings.Contains(frame, s) {
			t.Errorf("overview frame lacks %q:\n%s", s, frame)
		}
	}
	checkFrame(t, m)
}

// --- Specs tab, header and tasks ---------------------------------------------------

func TestStackedSpecsTab(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 140, 60)
	selectKey(t, m, "change:add-export")
	send(m, "2")
	tb := m.currentTab()
	if tb.title != "Specs" || tb.kind != tabSpecs {
		t.Fatalf("tab 2 = %q", tb.title)
	}
	doc := plainText(m.vp.GetContent())
	a, b := strings.Index(doc, "◆ data-export"), strings.Index(doc, "◆ identity/user-auth")
	if a < 0 || b < a {
		t.Errorf("topic headers missing or out of order:\n%s", doc)
	}
	for _, s := range []string{"2 added · 1 modified · 1 renamed", "CSV export  ● changed", "dropped Empty data"} {
		if !strings.Contains(doc, s) {
			t.Errorf("Specs tab lacks %q:\n%s", s, doc)
		}
	}
	if !strings.Contains(plain(tabBar(m.tabs, m.tabIdx, 100, m.theme)), "✓ Specs") {
		t.Error("the Specs tab lost its artifact status")
	}

	selectKey(t, m, "header:2")
	send(m, "enter")
	selectKey(t, m, "archive:2026-11-10-later")
	send(m, "2")
	doc = plainText(m.vp.GetContent())
	if !strings.Contains(doc, "Comparison marks are shown for active changes only.") || strings.Contains(doc, "●") {
		t.Errorf("archived Specs tab:\n%s", doc)
	}
}

func TestLifecycleAndTasksLine(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 140, 40)
	selectKey(t, m, "header:2")
	send(m, "enter")
	selectKey(t, m, "archive:2026-11-03-add-localization")
	if h := plain(m.header); !strings.Contains(h, "Lifecycle <1 day · 2026-11-03 → 2026-11-03") {
		t.Errorf("archived header:\n%s", h)
	}
	selectKey(t, m, "archive:undated")
	if h := plain(m.header); strings.Contains(h, "Lifecycle") || strings.Contains(h, "Active for") {
		t.Errorf("undated header shows a lifecycle:\n%s", h)
	}

	c := &openspec.Change{Created: day("2026-12-09")}
	if got := lifecycleLine(c, day("2026-12-14").Add(15*time.Hour)); got != "Active for 5 days · since 2026-12-09" {
		t.Errorf("active lifecycle = %q", got)
	}

	selectKey(t, m, "change:add-export")
	send(m, "4")
	doc := plain(m.vp.GetContent())
	if first := strings.SplitN(doc, "\n", 2)[0]; !strings.Contains(first, "3 / 8 completed") || !strings.Contains(first, "█") {
		t.Errorf("Tasks tab opens with %q", first)
	}
	if !strings.Contains(doc, "○") || !strings.Contains(doc, "✓") {
		t.Errorf("Tasks tab without task marks:\n%s", doc)
	}
}

func TestSpecHistoryTab(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 140, 40)
	selectKey(t, m, "spec:data-export")
	if got := tabTitles(m); !reflect.DeepEqual(got, []string{"Spec", "notes.md", "History"}) {
		t.Fatalf("spec tabs = %v", got)
	}
	send(m, "3")
	doc := plain(m.vp.GetContent())
	var order []string
	for _, l := range strings.Split(doc, "\n") {
		if f := strings.Fields(l); len(f) >= 2 {
			order = append(order, f[0]+" "+f[1])
		}
	}
	want := []string{"add-export active", "later 2026-11-10", "add-localization 2026-11-03"}
	if !reflect.DeepEqual(order, want) {
		t.Errorf("history = %v, want %v\n%s", order, want, doc)
	}
	if !strings.Contains(doc, "1 modified") {
		t.Errorf("history lacks delta counts:\n%s", doc)
	}
	if got := plain(historyView(&openspec.Spec{ID: "x"}, 60, m.theme)); !strings.Contains(got, "No change has touched this spec yet.") {
		t.Errorf("untouched spec history = %q", got)
	}
}

// --- Fold key and search ------------------------------------------------------------

func TestCyclingTheFoldMode(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 140, 60)
	selectKey(t, m, "spec:data-export")
	doc := plainText(m.vp.GetContent())
	if !strings.Contains(doc, "▸ Export") || strings.Contains(doc, "a CSV file is written") {
		t.Fatalf("spec does not open in outline:\n%s", doc)
	}
	send(m, "z")
	if doc = plainText(m.vp.GetContent()); !strings.Contains(doc, "a CSV file is written") {
		t.Errorf("z did not open all:\n%s", doc)
	}
	if !strings.Contains(plain(m.footer()), "all open") {
		t.Errorf("footer = %q", plain(m.footer()))
	}
	send(m, "z")
	if doc = plainText(m.vp.GetContent()); !strings.Contains(doc, "▸ CSV export") || strings.Contains(doc, "SHALL export data as CSV") {
		t.Errorf("second z did not fold all:\n%s", doc)
	}
	if !strings.Contains(plain(m.footer()), "all folded") {
		t.Errorf("footer = %q", plain(m.footer()))
	}
	// The mode holds for delta specs too.
	selectKey(t, m, "change:add-export")
	send(m, "2")
	if doc = plainText(m.vp.GetContent()); !strings.Contains(doc, "▸ XML export") {
		t.Errorf("fold mode not applied to deltas:\n%s", doc)
	}
	send(m, "z")
	if m.fold != foldOutline {
		t.Errorf("third z = %v, want outline", m.fold)
	}
}

func TestSearchInTheBrowser(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 140, 40)
	selectKey(t, m, "spec:data-export")
	send(m, "ctrl+k")
	if !m.searching {
		t.Fatal("ctrl+k did not open the search")
	}
	checkFrame(t, m)
	typeText(m, "glossary")
	if len(m.search.results) != 1 || m.search.results[0].Name != "add-localization" {
		t.Fatalf("results = %+v", m.search.results)
	}
	frame := plain(m.render())
	if !strings.Contains(frame, "add-localization") || !strings.Contains(frame, "Review the glossary") || !strings.Contains(frame, "1 result") {
		t.Errorf("search frame:\n%s", frame)
	}
	send(m, "enter")
	if m.searching {
		t.Fatal("enter did not close the search")
	}
	r, _ := m.list.selected()
	if r.key() != "archive:2026-11-03-add-localization" || m.currentTab().title != "Tasks" || m.list.collapsed[secArchive] {
		t.Errorf("enter jumped to %s, tab %q", r.key(), m.currentTab().title)
	}

	// Esc restores the list as it was.
	selectKey(t, m, "spec:data-export")
	before := rowKeys(m)
	send(m, "ctrl+k")
	typeText(m, "export")
	if len(m.search.results) < 2 {
		t.Fatalf("export results = %d", len(m.search.results))
	}
	send(m, "down", "esc")
	if r, _ := m.list.selected(); m.searching || r.key() != "spec:data-export" || !reflect.DeepEqual(rowKeys(m), before) {
		t.Errorf("esc left %s, searching=%v", r.key(), m.searching)
	}
	if m.currentTab().title != "Spec" {
		t.Errorf("esc left tab %q", m.currentTab().title)
	}
}

func TestSearchOpensFilteredItem(t *testing.T) {
	m := newTestModel(t, fixtureRoot(t), 140, 40)
	send(m, "/")
	typeText(m, "rfc")
	send(m, "enter", "ctrl+k")
	typeText(m, "glossary")
	send(m, "enter")
	if r, _ := m.list.selected(); r.key() != "archive:2026-11-03-add-localization" || m.list.filter != "" {
		t.Errorf("jump through a filter: %s filter %q", r.key(), m.list.filter)
	}
}
