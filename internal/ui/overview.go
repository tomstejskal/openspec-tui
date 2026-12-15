package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/tomstejskal/openspec-tui/internal/openspec"
)

// staleAfterDays is how old an active change may get before it is stale.
const staleAfterDays = 30

// recentArchived is how many archived changes the overview lists.
const recentArchived = 10

type overviewStats struct {
	specs, active, archived int
	tasks                   string // "90%" or "—"
	avgLifecycle            string // "10d", "<1d" or "—"
	stale                   int
}

func computeStats(ws *openspec.Workspace, now time.Time) overviewStats {
	st := overviewStats{specs: len(ws.Specs), active: len(ws.Changes), archived: len(ws.Archived), tasks: "—", avgLifecycle: "—"}
	var done, total int
	for _, cs := range [][]*openspec.Change{ws.Changes, ws.Archived} {
		for _, c := range cs {
			done += c.Tasks.Done
			total += c.Tasks.Total
		}
	}
	if total > 0 {
		st.tasks = fmt.Sprintf("%d%%", done*100/total) // rounded down: 100% only when all done
	}
	var sum, n int
	for _, c := range ws.Archived {
		if d, ok := c.LifecycleDays(now); ok {
			sum += d
			n++
		}
	}
	if n > 0 {
		mean := float64(sum) / float64(n)
		switch {
		case mean > 0 && mean < 1:
			st.avgLifecycle = "<1d"
		default:
			st.avgLifecycle = fmt.Sprintf("%dd", int(math.Round(mean)))
		}
	}
	for _, c := range ws.Changes {
		if isStale(c, now) {
			st.stale++
		}
	}
	return st
}

func isStale(c *openspec.Change, now time.Time) bool {
	d, ok := c.LifecycleDays(now)
	return ok && !c.Archived && d > staleAfterDays
}

// statBoxes lays the six statistics out in boxes, as many per row as fit.
func statBoxes(st overviewStats, width int, t theme) string {
	items := []struct{ label, value string }{
		{"specs", fmt.Sprint(st.specs)},
		{"active", fmt.Sprint(st.active)},
		{"archived", fmt.Sprint(st.archived)},
		{"tasks done", st.tasks},
		{"avg lifecycle", st.avgLifecycle},
		{"stale", fmt.Sprint(st.stale)},
	}
	perRow := 6
	for perRow > 1 && width/perRow < 15 {
		perRow = map[int]int{6: 3, 3: 2, 2: 1}[perRow]
	}
	boxW := width / perRow
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(t.cFaint).
		Width(boxW).Align(lipgloss.Center)
	value := lipgloss.NewStyle().Bold(true).Foreground(t.cAccent)
	var rows []string
	for i := 0; i < len(items); i += perRow {
		var cells []string
		for _, it := range items[i:min(i+perRow, len(items))] {
			cells = append(cells, box.Render(value.Render(it.value)+"\n"+t.muted.Render(truncate(it.label, boxW-2))))
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cells...))
	}
	return strings.Join(rows, "\n")
}

// overviewView renders the project overview for a pane width columns wide.
func overviewView(ws *openspec.Workspace, width int, now time.Time, t theme) string {
	width = max(width-2, 20)
	st := computeStats(ws, now)
	var b []string
	b = append(b, "", statBoxes(st, width, t), "")

	b = append(b, t.sectionHeader.Render(" Active changes"))
	if len(ws.Changes) == 0 {
		b = append(b, t.muted.Render(" No active changes."))
	}
	nameW := 0
	for _, c := range ws.Changes {
		nameW = max(nameW, lipgloss.Width(c.ID))
	}
	const barW = 12
	nameW = min(nameW, max(width-barW-24, 10))
	for _, c := range ws.Changes {
		line := " " + padRight(truncate(c.ID, nameW), nameW) + "  "
		if c.Tasks.Total > 0 {
			label, ls := progressLabel(c, t)
			line += progressBar(c.Tasks, barW, t) + " " + ls.Render(padRight(label, 7))
		} else {
			line += t.faintText.Render(strings.Repeat("░", barW)) + " " + t.muted.Render(padRight("—", 7))
		}
		if d, ok := c.LifecycleDays(now); ok {
			line += t.muted.Render(fmt.Sprintf(" %s · %dd", c.Created.Format("Jan 02"), d))
		}
		if isStale(c, now) {
			line += " " + t.yellow.Render("stale")
		}
		b = append(b, truncate(line, width+2))
	}

	b = append(b, "", t.sectionHeader.Render(" Recently archived"))
	if len(ws.Archived) == 0 {
		b = append(b, t.muted.Render(" Nothing archived yet."))
	}
	recent := ws.Archived[:min(len(ws.Archived), recentArchived)]
	archW := 0
	for _, c := range recent {
		archW = max(archW, lipgloss.Width(c.ID))
	}
	archW = min(archW, max(width-20, 10))
	for _, c := range recent {
		date := c.ArchivedOn
		if date == "" {
			date = "—"
		}
		line := " " + t.muted.Render(padRight(date, 10)) + "  " + padRight(truncate(c.ID, archW), archW)
		if d, ok := c.LifecycleDays(now); ok {
			line += "  " + t.muted.Render(shortDays(d))
		}
		b = append(b, truncate(line, width+2))
	}
	return strings.Join(b, "\n")
}

// historyView lists the changes that carry a delta for a spec: active ones,
// then archived ones newest first.
func historyView(s *openspec.Spec, width int, t theme) string {
	type entry struct {
		c    *openspec.Change
		when string
		st   lipgloss.Style
	}
	var es []entry
	for _, c := range s.PendingBy {
		es = append(es, entry{c, "active", t.yellow})
	}
	for _, c := range s.History {
		when := c.ArchivedOn
		if when == "" {
			when = "archived"
		}
		es = append(es, entry{c, when, t.muted})
	}
	if len(es) == 0 {
		return "\n " + t.muted.Render("No change has touched this spec yet.")
	}
	nameW := 0
	for _, e := range es {
		nameW = max(nameW, lipgloss.Width(e.c.ID))
	}
	nameW = min(nameW, max(width/3, 12))
	b := []string{""}
	for _, e := range es {
		line := " " + t.bold.Render(padRight(truncate(e.c.ID, nameW), nameW)) + "  " + e.st.Render(padRight(e.when, 10)) + "  "
		if d := e.c.DeltaFor(s.ID); d != nil {
			line += deltaCounts(d, t)
		}
		b = append(b, truncate(line, width))
	}
	return strings.Join(b, "\n")
}

// topicHeader heads one delta in a change's Specs tab.
func topicHeader(d *openspec.Delta, width int, t theme) string {
	name := lipgloss.NewStyle().Bold(true).Foreground(t.cAccent).Render("◆ " + d.Capability)
	line := truncate(" "+name+"   "+deltaCounts(d, t), width)
	return line + "\n" + t.faintText.Render(" "+strings.Repeat("━", max(width-2, 1)))
}
