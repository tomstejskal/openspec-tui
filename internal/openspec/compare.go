package openspec

import (
	"regexp"
	"strings"
)

// MarkKind is a comparison mark on a delta heading.
type MarkKind int

const (
	MarkNone MarkKind = iota
	MarkChanged
	MarkSame
	MarkRenamedOnly
	MarkNotInSpec
	MarkNew
)

func (k MarkKind) String() string {
	switch k {
	case MarkChanged:
		return "changed"
	case MarkSame:
		return "same as current spec"
	case MarkRenamedOnly:
		return "renamed only"
	case MarkNotInSpec:
		return "not in current spec"
	case MarkNew:
		return "new"
	}
	return ""
}

// Comparison holds the marks for one delta, keyed by 0-based line numbers
// of the delta's own header lines.
type Comparison struct {
	Marks    map[int]MarkKind
	Dropped  map[int][]string // requirement header line → dropped scenario names
	Modified int              // requirements under MODIFIED
}

type scenarioBlock struct {
	name string
	line int
	text string
}

type requirementBlock struct {
	name      string
	line      int
	statement string
	scenarios []scenarioBlock
}

var (
	reqHeaderRe   = regexp.MustCompile(`(?i)^###\s*Requirement:\s*(.+?)\s*$`)
	level2Re      = regexp.MustCompile(`^##\s`)
	level4Re      = regexp.MustCompile(`^####\s+(.*?)\s*$`)
	closingHashRe = regexp.MustCompile(`\s+#+\s*$|^#+\s*$`)
	scenarioKwRe  = regexp.MustCompile(`(?i)^Scenario:\s*`)
	renamedToRe   = regexp.MustCompile("(?i)^\\s*[-*+]?\\s*TO:\\s*`?###\\s*Requirement:\\s*(.+?)`?\\s*$")
)

// NormalizeSource drops a leading byte order mark and turns CRLF and CR
// line endings into LF, as OpenSpec does before reading requirements.
func NormalizeSource(s string) string {
	s = strings.TrimPrefix(s, "\ufeff")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func headerName(s string) string {
	return strings.TrimSpace(closingHashRe.ReplaceAllString(strings.TrimSpace(s), ""))
}

// comparable drops trailing whitespace on each line and blank lines.
func comparable(lines []string) string {
	var out []string
	for _, l := range lines {
		l = strings.TrimRight(l, " \t")
		if l != "" {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// parseRequirements reads requirement blocks from lines[from:to] as
// OpenSpec does: a requirement runs to the next requirement or "## " header,
// any "#### " header inside it is a scenario.
func parseRequirements(lines []string, masked []bool, from, to int) []requirementBlock {
	var reqs []requirementBlock
	i := from
	for i < to {
		m := reqHeaderRe.FindStringSubmatch(lines[i])
		if masked[i] || m == nil {
			i++
			continue
		}
		r := requirementBlock{name: headerName(m[1]), line: i}
		j := i + 1
		var stmt []string
		var cur *scenarioBlock
		var curText []string
		flush := func() {
			if cur != nil {
				cur.text = comparable(curText)
				r.scenarios = append(r.scenarios, *cur)
				cur, curText = nil, nil
			}
		}
		for ; j < to; j++ {
			if !masked[j] && (reqHeaderRe.MatchString(lines[j]) || level2Re.MatchString(lines[j])) {
				break
			}
			if !masked[j] {
				if sm := level4Re.FindStringSubmatch(lines[j]); sm != nil {
					flush()
					name := scenarioKwRe.ReplaceAllString(headerName(sm[1]), "")
					cur = &scenarioBlock{name: strings.TrimSpace(name), line: j}
					continue
				}
			}
			if cur != nil {
				curText = append(curText, lines[j])
			} else {
				stmt = append(stmt, lines[j])
			}
		}
		flush()
		r.statement = comparable(stmt)
		reqs = append(reqs, r)
		i = j
	}
	return reqs
}

// sectionRanges returns the [from, to) line ranges of every "## <title>"
// section whose title matches, case-insensitively.
func sectionRanges(lines []string, masked []bool, title string) [][2]int {
	var out [][2]int
	start := -1
	for i, l := range lines {
		if masked[i] || !level2Re.MatchString(l) {
			continue
		}
		if start >= 0 {
			out = append(out, [2]int{start, i})
			start = -1
		}
		if m := sectionRe.FindStringSubmatch(l); m != nil && strings.EqualFold(strings.Join(strings.Fields(m[1]), " "), title) {
			start = i + 1
		}
	}
	if start >= 0 {
		out = append(out, [2]int{start, len(lines)})
	}
	return out
}

// CompareDelta compares the MODIFIED requirements of a delta with the
// "## Requirements" section of the current main spec.
func CompareDelta(delta, base string) Comparison {
	cmp := Comparison{Marks: map[int]MarkKind{}, Dropped: map[int][]string{}}
	dl, dm := MaskedLines(NormalizeSource(delta))
	bl, bm := MaskedLines(NormalizeSource(base))

	baseReqs := map[string]requirementBlock{}
	for _, r := range sectionRanges(bl, bm, "Requirements") {
		for _, req := range parseRequirements(bl, bm, r[0], r[1]) {
			if _, dup := baseReqs[req.name]; !dup {
				baseReqs[req.name] = req
			}
		}
	}

	renamedFrom := map[string]string{} // new name → old name
	for _, r := range sectionRanges(dl, dm, "RENAMED Requirements") {
		from := ""
		for i := r[0]; i < r[1]; i++ {
			if dm[i] {
				continue
			}
			if m := renamedFromRe.FindStringSubmatch(dl[i]); m != nil {
				from = headerName(m[1])
			} else if m := renamedToRe.FindStringSubmatch(dl[i]); m != nil && from != "" {
				renamedFrom[headerName(m[1])] = from
				from = ""
			}
		}
	}

	for _, r := range sectionRanges(dl, dm, "MODIFIED Requirements") {
		for _, req := range parseRequirements(dl, dm, r[0], r[1]) {
			cmp.Modified++
			baseName, renamed := req.name, false
			if old, ok := renamedFrom[req.name]; ok {
				if _, hasOld := baseReqs[old]; hasOld {
					baseName, renamed = old, true
				}
			}
			b, ok := baseReqs[baseName]
			if !ok {
				cmp.Marks[req.line] = MarkNotInSpec
				continue
			}
			compareRequirement(&cmp, req, b, renamed)
		}
	}
	return cmp
}

func compareRequirement(cmp *Comparison, req, base requirementBlock, renamed bool) {
	// Pair same-named scenarios k-th to k-th.
	baseByName := map[string][]scenarioBlock{}
	for _, s := range base.scenarios {
		baseByName[s.name] = append(baseByName[s.name], s)
	}
	used := map[string]int{}
	allEqual := len(req.scenarios) == len(base.scenarios)
	for i, s := range req.scenarios {
		k := used[s.name]
		used[s.name]++
		cands := baseByName[s.name]
		if k >= len(cands) {
			cmp.Marks[s.line] = MarkNew
			allEqual = false
			continue
		}
		if cands[k].text != s.text {
			cmp.Marks[s.line] = MarkChanged
			allEqual = false
		}
		if allEqual && i < len(base.scenarios) && base.scenarios[i].name != s.name {
			allEqual = false // same scenarios, different order
		}
	}
	seen := map[string]int{}
	for _, s := range base.scenarios {
		seen[s.name]++
		if seen[s.name] > used[s.name] {
			cmp.Dropped[req.line] = append(cmp.Dropped[req.line], s.name)
			allEqual = false
		}
	}
	switch {
	case req.statement != base.statement:
		cmp.Marks[req.line] = MarkChanged
	case allEqual && renamed:
		cmp.Marks[req.line] = MarkRenamedOnly
	case allEqual:
		cmp.Marks[req.line] = MarkSame
	}
}
