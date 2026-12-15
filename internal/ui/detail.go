package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/tomstejskal/openspec-tui/internal/openspec"
)

type tabKind int

const (
	tabFile     tabKind = iota
	tabSpecs            // a change's delta specs, stacked
	tabHistory          // the changes that touched a spec
	tabOverview         // the project overview
)

// tab is one document of the selected item.
type tab struct {
	kind     tabKind
	title    string
	key      string // kept across selections: "artifact:tasks", "spec", "history", ...
	path     string // "" when the artifact has no file yet; a Specs tab's first delta
	doc      docKind
	artifact *openspec.Artifact
	deltas   []*openspec.Delta
	change   *openspec.Change
	spec     *openspec.Spec
}

func artifactTitle(id string) string {
	if id == "" {
		return id
	}
	return strings.ToUpper(id[:1]) + id[1:]
}

// tabsFor lists the documents of a row in display order.
func tabsFor(r row) []tab {
	switch r.kind {
	case rowOverview:
		return []tab{{kind: tabOverview, title: "Overview", key: "overview"}}
	case rowChange:
		return changeTabs(r.change)
	case rowSpec:
		tabs := []tab{{title: "Spec", key: "spec", path: r.spec.Path, doc: docSpec, spec: r.spec}}
		for _, f := range r.spec.Extra {
			tabs = append(tabs, tab{title: filepath.Base(f), key: "file:" + filepath.Base(f), path: f})
		}
		return append(tabs, tab{kind: tabHistory, title: "History", key: "history", spec: r.spec})
	case rowFile:
		return []tab{{title: filepath.Base(r.file), key: "file:" + filepath.Base(r.file), path: r.file}}
	}
	return nil
}

func changeTabs(c *openspec.Change) []tab {
	var tabs []tab
	deltaByPath := map[string]*openspec.Delta{}
	for _, d := range c.Deltas {
		deltaByPath[d.Path] = d
	}
	tracked := map[string]bool{}
	for _, f := range c.TaskFiles {
		tracked[f] = true
	}
	fileTab := func(f string, a *openspec.Artifact) tab {
		rel, _ := filepath.Rel(c.Dir, f)
		return tab{title: filepath.ToSlash(rel), key: "file:" + rel, path: f, artifact: a, change: c}
	}
	shown := map[string]bool{}
	for _, a := range c.Artifacts {
		if a.IsGlob() && len(a.Files) > 0 {
			var deltas []*openspec.Delta
			var others []string
			for _, f := range a.Files {
				if d, ok := deltaByPath[f]; ok {
					deltas = append(deltas, d)
					shown[f] = true
				} else {
					others = append(others, f)
				}
			}
			if len(deltas) > 0 {
				tabs = append(tabs, tab{kind: tabSpecs, title: "Specs", key: "artifact:" + a.ID, path: deltas[0].Path,
					artifact: a, deltas: deltas, change: c})
			}
			for _, f := range others {
				tabs = append(tabs, fileTab(f, a))
			}
			continue
		}
		t := tab{title: artifactTitle(a.ID), key: "artifact:" + a.ID, artifact: a, change: c}
		if len(a.Files) > 0 {
			t.path = a.Files[0]
			if tracked[t.path] {
				t.doc = docTasks
			}
		}
		tabs = append(tabs, t)
	}
	for _, f := range c.Extra {
		t := fileTab(f, nil)
		if tracked[f] {
			t.doc = docTasks
		}
		tabs = append(tabs, t)
	}
	var orphans []*openspec.Delta
	for _, d := range c.Deltas {
		if !shown[d.Path] {
			orphans = append(orphans, d)
		}
	}
	if len(orphans) > 0 {
		tabs = append(tabs, tab{kind: tabSpecs, title: "Specs", key: "specs", path: orphans[0].Path, deltas: orphans, change: c})
	}
	return tabs
}

func stateIcon(s openspec.ArtifactState, t theme) (string, lipgloss.Style) {
	switch s {
	case openspec.Done:
		return "✓", t.green
	case openspec.Ready:
		return "○", t.yellow
	case openspec.Skipped:
		return "–", t.muted
	default:
		return "✗", t.red
	}
}

// tabBar renders the tabs on one line, scrolled so the active tab shows.
func tabBar(tabs []tab, active, width int, t theme) string {
	if len(tabs) == 0 {
		return ""
	}
	labels := make([]string, len(tabs))
	widths := make([]int, len(tabs))
	for i, tb := range tabs {
		labels[i] = renderTab(tb, i == active, t)
		widths[i] = lipgloss.Width(labels[i])
	}
	sep := t.faintText.Render("│")
	start := 0
	for {
		w := 0
		for i := start; i <= active; i++ {
			w += widths[i] + 1
		}
		if w+2 <= width || start >= active {
			break
		}
		start++
	}
	var b strings.Builder
	used := 0
	if start > 0 {
		b.WriteString(t.muted.Render("‹"))
		used++
	}
	for i := start; i < len(tabs); i++ {
		need := widths[i] + 1
		if used+need > width-1 && i > active {
			b.WriteString(t.muted.Render("›"))
			break
		}
		if i > start {
			b.WriteString(sep)
			used++
		}
		b.WriteString(labels[i])
		used += widths[i]
	}
	return truncate(b.String(), width)
}

func renderTab(tb tab, active bool, t theme) string {
	label := " " + tb.title + " "
	base := t.muted
	if active {
		base = lipgloss.NewStyle().Bold(true).Foreground(t.cText).Background(t.cSelBg)
	}
	if tb.artifact == nil {
		return base.Render(label)
	}
	icon, st := stateIcon(tb.artifact.State, t)
	if active {
		st = st.Background(t.cSelBg).Bold(true)
	}
	return st.Render(" "+icon) + base.Render(label)
}

// header renders the block above the tabs for a row.
func header(r row, width int, now time.Time, t theme) string {
	var lines []string
	wrap := lipgloss.NewStyle().Width(width)
	switch r.kind {
	case rowChange:
		c := r.change
		title := t.bold.Render(c.ID)
		label, st := progressLabel(c, t)
		badge := st.Render(c.Status().String())
		if c.Status() == openspec.Complete {
			badge = t.green.Render("✓ complete")
		}
		if c.Archived {
			badge = t.muted.Render("archived " + c.ArchivedOn)
		}
		lines = append(lines, truncate(title+"  "+badge, width))
		if c.Tasks.Total > 0 {
			barW := min(30, max(width-20, 5))
			lines = append(lines, progressBar(c.Tasks, barW, t)+" "+st.Render(label)+t.muted.Render(" tasks"))
		}
		if l := lifecycleLine(c, now); l != "" {
			lines = append(lines, truncate(l, width))
		}
		var meta []string
		meta = append(meta, "modified "+relTime(c.Modified, now))
		schema := c.SchemaName
		if c.Schema != nil {
			schema += " (" + c.Schema.Source + ")"
		}
		meta = append(meta, "schema "+schema)
		if c.Meta.SkipSpecs {
			meta = append(meta, "skip_specs")
		}
		lines = append(lines, wrap.Render(t.muted.Render(strings.Join(meta, " · "))))
		if c.Meta.Goal != "" {
			lines = append(lines, wrap.Render(t.muted.Render("Goal: ")+c.Meta.Goal))
		}
		for _, w := range c.Warnings {
			lines = append(lines, wrap.Render(t.red.Render("⚠ "+w)))
		}
	case rowSpec:
		s := r.spec
		lines = append(lines, truncate(t.bold.Render(s.ID), width))
		lines = append(lines, truncate(t.muted.Render(fmt.Sprintf("%d requirements · %d scenarios · modified %s",
			s.Requirements, s.Scenarios, relTime(s.Modified, now))), width))
		if s.Purpose != "" {
			p := wrap.Render(s.Purpose)
			pl := strings.Split(p, "\n")
			if len(pl) > 3 {
				pl = pl[:3]
				pl[2] = truncate(strings.TrimRight(pl[2], " ")+" …", width)
			}
			lines = append(lines, pl...)
		}
		if len(s.Pending) > 0 {
			lines = append(lines, wrap.Render(t.yellow.Render("Pending: "+strings.Join(s.Pending, ", "))))
		}
	case rowFile:
		lines = append(lines, truncate(t.bold.Render(filepath.Base(r.file)), width))
		lines = append(lines, truncate(t.muted.Render(r.file), width))
	case rowOverview:
		lines = append(lines, truncate(t.bold.Render("Overview"), width))
		lines = append(lines, truncate(t.muted.Render(tildePath(r.root)), width))
	case rowHeader:
		lines = append(lines, t.sectionHeader.Render(sectionTitles[r.section]))
		lines = append(lines, t.muted.Render(fmt.Sprintf("%d items · enter to fold", r.count)))
	}
	return strings.Join(lines, "\n")
}

func progressBar(p openspec.TaskProgress, width int, t theme) string {
	filled := 0
	if p.Total > 0 {
		filled = p.Done * width / p.Total
	}
	st := t.yellow
	if p.Done == p.Total {
		st = t.green
	}
	return st.Render(strings.Repeat("█", filled)) + t.faintText.Render(strings.Repeat("░", width-filled))
}

// deltaCounts names a delta's non-zero operation counts, coloured.
func deltaCounts(d *openspec.Delta, t theme) string {
	var parts []string
	add := func(n int, word string, st lipgloss.Style) {
		if n > 0 {
			parts = append(parts, st.Render(fmt.Sprintf("%d %s", n, word)))
		}
	}
	add(d.Added, "added", t.green)
	add(d.Modified, "modified", t.blue)
	add(d.Removed, "removed", t.red)
	add(d.Renamed, "renamed", t.pink)
	if len(parts) == 0 {
		return t.muted.Render("no requirement changes")
	}
	return strings.Join(parts, t.muted.Render(" · "))
}

// dayCount reads a lifecycle: "<1 day", "1 day", "N days".
func dayCount(n int) string {
	switch n {
	case 0:
		return "<1 day"
	case 1:
		return "1 day"
	}
	return fmt.Sprintf("%d days", n)
}

// shortDays is a lifecycle in a column: "<1d", "Nd".
func shortDays(n int) string {
	if n == 0 {
		return "<1d"
	}
	return fmt.Sprintf("%dd", n)
}

// lifecycleLine is "Active for N days · since <date>" or "Lifecycle N days ·
// <created> → <archived>", or "" without the dates.
func lifecycleLine(c *openspec.Change, now time.Time) string {
	days, ok := c.LifecycleDays(now)
	if !ok {
		return ""
	}
	created := c.Created.Format("2006-01-02")
	if c.Archived {
		return "Lifecycle " + dayCount(days) + " · " + created + " → " + c.ArchivedAt.Format("2006-01-02")
	}
	return "Active for " + dayCount(days) + " · since " + created
}

func relTime(ts, now time.Time) string {
	if ts.IsZero() {
		return "—"
	}
	d := now.Sub(ts)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 14*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return ts.Format("2006-01-02")
	}
}
