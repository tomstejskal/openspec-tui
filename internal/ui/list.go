package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/tomstejskal/openspec-tui/internal/openspec"
)

type section int

const (
	secChanges section = iota
	secSpecs
	secArchive
	secProject
	numSections
)

var sectionTitles = [numSections]string{"Changes", "Specs", "Archive", "Project"}

type rowKind int

const (
	rowHeader rowKind = iota
	rowOverview
	rowChange
	rowSpec
	rowFile
)

type row struct {
	kind    rowKind
	section section
	change  *openspec.Change
	spec    *openspec.Spec
	file    string
	root    string // the project directory, for the overview row
	count   int    // items in a header's section, after filtering
}

// id is the name shown and matched by the filter.
func (r row) id() string {
	switch r.kind {
	case rowChange:
		return r.change.ID
	case rowSpec:
		return r.spec.ID
	case rowFile:
		return filepath.Base(r.file)
	case rowOverview:
		return "Overview"
	default:
		return sectionTitles[r.section]
	}
}

// key identifies a row across reloads.
func (r row) key() string {
	switch r.kind {
	case rowChange:
		if r.change.Archived {
			return "archive:" + filepath.Base(r.change.Dir)
		}
		return "change:" + r.change.ID
	case rowSpec:
		return "spec:" + r.spec.ID
	case rowFile:
		return "file:" + r.file
	case rowOverview:
		return "overview"
	default:
		return fmt.Sprintf("header:%d", r.section)
	}
}

type listModel struct {
	rows      []row
	cursor    int
	offset    int
	height    int
	collapsed map[section]bool
	filter    string
}

func newList() listModel {
	return listModel{collapsed: map[section]bool{secArchive: true, secProject: true}}
}

func (l *listModel) selected() (row, bool) {
	if l.cursor < 0 || l.cursor >= len(l.rows) {
		return row{}, false
	}
	return l.rows[l.cursor], true
}

// rebuild recomputes the rows from ws, keeping the cursor on the row with
// the same key, else at the same index clamped to the list.
func (l *listModel) rebuild(ws *openspec.Workspace) {
	prevKey := ""
	if r, ok := l.selected(); ok {
		prevKey = r.key()
	}
	prevIdx := l.cursor

	filter := strings.ToLower(l.filter)
	match := func(id string) bool { return filter == "" || strings.Contains(strings.ToLower(id), filter) }

	var items [numSections][]row
	for _, c := range ws.Changes {
		if match(c.ID) {
			items[secChanges] = append(items[secChanges], row{kind: rowChange, section: secChanges, change: c})
		}
	}
	for _, s := range ws.Specs {
		if match(s.ID) {
			items[secSpecs] = append(items[secSpecs], row{kind: rowSpec, section: secSpecs, spec: s})
		}
	}
	for _, c := range ws.Archived {
		if match(c.ID) {
			items[secArchive] = append(items[secArchive], row{kind: rowChange, section: secArchive, change: c})
		}
	}
	for _, f := range ws.Files {
		if match(filepath.Base(f)) {
			items[secProject] = append(items[secProject], row{kind: rowFile, section: secProject, file: f})
		}
	}

	l.rows = l.rows[:0]
	if filter == "" {
		l.rows = append(l.rows, row{kind: rowOverview, root: ws.Root})
	}
	for s := secChanges; s < numSections; s++ {
		n := len(items[s])
		if filter != "" && n == 0 {
			continue
		}
		if s == secProject && n == 0 {
			continue
		}
		l.rows = append(l.rows, row{kind: rowHeader, section: s, count: n})
		if filter != "" || !l.collapsed[s] {
			l.rows = append(l.rows, items[s]...)
		}
	}

	l.cursor = -1
	for i, r := range l.rows {
		if r.key() == prevKey {
			l.cursor = i
			break
		}
	}
	if l.cursor < 0 {
		l.cursor = min(max(prevIdx, 0), len(l.rows)-1)
		// Prefer an item over a header when the old row is gone.
		if r, ok := l.selected(); ok && r.kind == rowHeader && prevKey != "" && !strings.HasPrefix(prevKey, "header:") {
			if l.cursor > 0 && l.rows[l.cursor-1].kind != rowHeader {
				l.cursor--
			} else if l.cursor+1 < len(l.rows) && l.rows[l.cursor+1].kind != rowHeader {
				l.cursor++
			}
		}
	}
	l.clampOffset()
}

// firstItem moves the cursor to the first change, spec or file, if any.
func (l *listModel) firstItem() {
	for i, r := range l.rows {
		if r.kind != rowHeader && r.kind != rowOverview {
			l.cursor = i
			l.clampOffset()
			return
		}
	}
}

func (l *listModel) move(delta int) {
	if len(l.rows) == 0 {
		return
	}
	l.cursor = min(max(l.cursor+delta, 0), len(l.rows)-1)
	l.clampOffset()
}

func (l *listModel) setCursor(i int) {
	if i >= 0 && i < len(l.rows) {
		l.cursor = i
		l.clampOffset()
	}
}

func (l *listModel) toggle(s section) {
	l.collapsed[s] = !l.collapsed[s]
}

func (l *listModel) clampOffset() {
	if l.height <= 0 {
		return
	}
	if l.cursor < l.offset {
		l.offset = l.cursor
	}
	if l.cursor >= l.offset+l.height {
		l.offset = l.cursor - l.height + 1
	}
	l.offset = min(max(l.offset, 0), max(len(l.rows)-l.height, 0))
}

// view renders the visible rows, width columns wide.
func (l *listModel) view(width int, focused bool, t theme) string {
	var b strings.Builder
	end := min(l.offset+l.height, len(l.rows))
	for i := l.offset; i < end; i++ {
		if i > l.offset {
			b.WriteByte('\n')
		}
		b.WriteString(l.renderRow(l.rows[i], i == l.cursor, focused, width, t))
	}
	if len(l.rows) == 0 {
		b.WriteString(t.muted.Render(" nothing matches"))
	}
	return b.String()
}

func (l *listModel) renderRow(r row, selected, focused bool, width int, t theme) string {
	var left, right string
	var rightStyle lipgloss.Style
	switch r.kind {
	case rowHeader:
		arrow := "▾"
		if l.collapsed[r.section] && l.filter == "" {
			arrow = "▸"
		}
		left = fmt.Sprintf("%s %s", arrow, sectionTitles[r.section])
		right = fmt.Sprint(r.count)
		rightStyle = t.muted
	case rowChange:
		left = "  " + r.change.ID
		if r.change.Archived {
			right = r.change.ArchivedOn
			rightStyle = t.muted
		} else {
			right, rightStyle = progressLabel(r.change, t)
		}
	case rowSpec:
		left = "  " + r.spec.ID
		right = fmt.Sprintf("%d req", r.spec.Requirements)
		rightStyle = t.muted
	case rowFile:
		left = "  " + filepath.Base(r.file)
	case rowOverview:
		left = "◆ Overview"
	}

	rw := lipgloss.Width(right)
	gap := 1
	if rw == 0 {
		gap = 0
	}
	left = truncate(left, width-rw-gap-1)
	pad := max(width-lipgloss.Width(left)-rw-1, gap)
	plain := " " + left + strings.Repeat(" ", pad) + right
	plain = truncate(plain, width)

	if selected {
		st := t.rowBlurred
		if focused {
			st = t.rowSelected
		}
		return st.Render(padRight(plain, width))
	}
	leftStyled := " " + left
	if r.kind == rowHeader || r.kind == rowOverview {
		leftStyled = " " + t.sectionHeader.Render(left)
	}
	return truncate(leftStyled+strings.Repeat(" ", pad)+rightStyle.Render(right), width)
}

func progressLabel(c *openspec.Change, t theme) (string, lipgloss.Style) {
	switch c.Status() {
	case openspec.Complete:
		return fmt.Sprintf("%d/%d", c.Tasks.Done, c.Tasks.Total), t.green
	case openspec.InProgress:
		return fmt.Sprintf("%d/%d", c.Tasks.Done, c.Tasks.Total), t.yellow
	default:
		return "—", t.muted
	}
}
