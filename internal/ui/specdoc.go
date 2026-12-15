package ui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/tomstejskal/openspec-tui/internal/openspec"
)

// foldMode is how spec-shaped documents fold, for all of them at once.
type foldMode int

const (
	foldOutline foldMode = iota // requirements open, scenarios folded
	foldOpen
	foldClosed // requirements folded too
	numFoldModes
)

func (f foldMode) String() string {
	switch f {
	case foldOpen:
		return "all open"
	case foldClosed:
		return "all folded"
	}
	return "outline"
}

func (f foldMode) describe() string {
	switch f {
	case foldOpen:
		return "specs: all open"
	case foldClosed:
		return "specs: all folded (requirements only)"
	}
	return "specs: outline (requirements open, scenarios folded)"
}

const nbsp = "\u00a0"

var (
	mdHeadingRe   = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*?))?[ \t]*$`)
	closingHashes = regexp.MustCompile(`(?:^|[ \t]+)#+$`)
	headingKwRe   = regexp.MustCompile(`(?i)^(?:requirement|scenario):[ \t]*`)
	upperKwRe     = regexp.MustCompile(`\b(WHEN|GIVEN|THEN|AND|MUST|SHALL|ADDED|MODIFIED|REMOVED|RENAMED)\b`)
	boldTitleKwRe = regexp.MustCompile(`(\*\*|__)(When|Given|Then|And)(\*\*|__)`)
	gfmTaskBoxRe  = regexp.MustCompile(`^(\s*(?:[-*+]|\d{1,9}[.)])\s+)\[[ xX]\]`)
)

type heading struct {
	level int
	text  string
}

func parseHeading(line string) (heading, bool) {
	m := mdHeadingRe.FindStringSubmatch(line)
	if m == nil {
		return heading{}, false
	}
	return heading{level: len(m[1]), text: strings.TrimSpace(closingHashes.ReplaceAllString(m[2], ""))}, true
}

// elide drops a leading "Requirement:" or "Scenario:" from heading text.
func elide(text string) string {
	if t := headingKwRe.ReplaceAllString(text, ""); t != "" {
		return t
	}
	return text
}

var keywordKinds = map[string]spanKind{
	"WHEN": kWhen, "GIVEN": kWhen, "THEN": kThen, "AND": kAnd, "MUST": kMust, "SHALL": kMust,
	"ADDED": kAdded, "MODIFIED": kModified, "REMOVED": kRemoved, "RENAMED": kRenamed,
	"When": kWhen, "Given": kWhen, "Then": kThen, "And": kAnd,
}

// splitCode splits a line into alternating text and inline-code parts;
// odd indexes are code. A backtick run with no closing run of the same
// length is literal text.
func splitCode(line string) []string {
	var parts []string
	start, i := 0, 0
	for i < len(line) {
		if line[i] != '`' {
			i++
			continue
		}
		n := 0
		for i+n < len(line) && line[i+n] == '`' {
			n++
		}
		closeAt := -1
		for j := i + n; j < len(line); {
			if line[j] != '`' {
				j++
				continue
			}
			m := 0
			for j+m < len(line) && line[j+m] == '`' {
				m++
			}
			if m == n {
				closeAt = j
				break
			}
			j += m
		}
		if closeAt < 0 {
			i += n
			continue
		}
		parts = append(parts, line[start:i], line[i:closeAt+n])
		start, i = closeAt+n, closeAt+n
	}
	return append(parts, line[start:])
}

// highlight wraps the BDD and normative keywords of a non-heading line in
// spans, leaving inline code alone.
func highlight(line string) string {
	parts := splitCode(line)
	for i := 0; i < len(parts); i += 2 {
		p := upperKwRe.ReplaceAllStringFunc(parts[i], func(w string) string { return span(keywordKinds[w], w) })
		p = boldTitleKwRe.ReplaceAllStringFunc(p, func(w string) string {
			m := boldTitleKwRe.FindStringSubmatch(w)
			if m[1] != m[3] {
				return w
			}
			return m[1] + span(keywordKinds[m[2]], m[2]) + m[3]
		})
		parts[i] = p
	}
	return strings.Join(parts, "")
}

func markBadge(k openspec.MarkKind) string {
	kinds := map[openspec.MarkKind]spanKind{
		openspec.MarkChanged: kMarkChanged, openspec.MarkSame: kMarkSame, openspec.MarkRenamedOnly: kMarkRenamed,
		openspec.MarkNotInSpec: kMarkMissing, openspec.MarkNew: kMarkNew,
	}
	sk, ok := kinds[k]
	if !ok {
		return ""
	}
	return "  " + span(sk, "●"+nbsp+strings.ReplaceAll(k.String(), " ", nbsp))
}

var foldedMarker = span(kMarker, "▸")

// specMarkdown typesets a spec-shaped document: folded sections become one
// line each, headings lose their format keyword and gain a fold marker and
// any comparison marks, and keywords outside headings, fences and inline
// code are wrapped in colour spans. untitled drops a leading level-1 title. Line numbers match cmp's because both
// read the source after NormalizeSource.
func specMarkdown(src string, fold foldMode, cmp *openspec.Comparison, untitled bool) string {
	lines, masked := openspec.MaskedLines(openspec.NormalizeSource(src))
	heads := make([]*heading, len(lines))
	for i, l := range lines {
		if !masked[i] {
			if h, ok := parseHeading(l); ok {
				heads[i] = &h
			}
		}
	}
	sectionEnd := func(i int) int {
		for j := i + 1; j < len(lines); j++ {
			if heads[j] != nil && heads[j].level <= heads[i].level {
				return j
			}
		}
		return len(lines)
	}
	mark := func(i int) string {
		if cmp == nil {
			return ""
		}
		return markBadge(cmp.Marks[i])
	}
	var dropped []string

	var out []string
	blank := func() {
		if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
			out = append(out, "")
		}
	}
	seenRequirement := false
	start := 0
	if untitled {
		for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
			start++
		}
		if start < len(lines) && heads[start] != nil && heads[start].level == 1 {
			start++
		} else {
			start = 0
		}
	}
	for i := start; i < len(lines); {
		h := heads[i]
		switch {
		case masked[i]:
			out = append(out, lines[i])
			i++
			continue
		case h == nil:
			out = append(out, highlight(lines[i]))
			i++
			continue
		}
		name := elide(h.text)
		if cmp != nil {
			dropped = cmp.Dropped[i]
		}
		if h.level == 3 {
			seenRequirement = true
		}
		foldable := h.level == 3 || h.level == 4 && seenRequirement
		folded := foldable && (h.level == 4 && fold != foldOpen || h.level == 3 && fold == foldClosed)
		switch {
		case folded:
			item := foldedMarker + " " + name
			if h.level == 3 {
				item = foldedMarker + " **" + name + "**"
			} else {
				item = nbsp + nbsp + item
			}
			item += mark(i)
			if len(dropped) > 0 {
				item += "  " + span(kDropped, fmt.Sprintf("✗%s%d%sdropped", nbsp, len(dropped), nbsp))
			}
			blank()
			out = append(out, item, "")
			i = sectionEnd(i)
		case foldable:
			out = append(out, strings.Repeat("#", h.level)+" "+span(kMarker, "▾")+" "+name+mark(i))
			if len(dropped) > 0 {
				names := make([]string, len(dropped))
				for k, d := range dropped {
					names[k] = "**" + d + "**"
				}
				out = append(out, "", span(kDropped, "✗"+nbsp+"dropped")+" "+strings.Join(names, ", ")+
					" — OpenSpec refuses to archive a modification that drops scenarios.", "")
			}
			i++
		default:
			out = append(out, strings.Repeat("#", h.level)+" "+name)
			i++
		}
	}
	return strings.Join(out, "\n")
}

// joinFolded removes the blank lines glamour puts between consecutive
// folded sections, so an outline takes one line per section.
func joinFolded(rendered string) string {
	if !strings.Contains(rendered, foldedMarker) {
		return rendered
	}
	lines := strings.Split(rendered, "\n")
	out := lines[:0]
	paraStart, prevFolded := true, false
	for i, l := range lines {
		if strings.TrimSpace(ansi.Strip(l)) == "" {
			if prevFolded && i+1 < len(lines) && strings.Contains(lines[i+1], foldedMarker) {
				continue
			}
			paraStart = true
			out = append(out, l)
			continue
		}
		if paraStart {
			prevFolded = strings.Contains(l, foldedMarker)
			paraStart = false
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// taskMarkdown rewrites the lines OpenSpec counts as tasks into GFM task
// items, done ones crossed out, and appends each "##" group's count to its
// heading. Lines in code fences count but are shown as written.
func taskMarkdown(src string) string {
	lines, masked := openspec.MaskedLines(openspec.NormalizeSource(src))
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l
		if masked[i] {
			continue
		}
		if h, ok := parseHeading(l); ok {
			if h.level != 2 {
				continue
			}
			var done, total int
			for j := i + 1; j < len(lines); j++ {
				if !masked[j] {
					if h2, ok := parseHeading(lines[j]); ok && h2.level <= 2 {
						break
					}
				}
				if isTask, d := openspec.ParseTaskLine(lines[j]); isTask {
					total++
					if d {
						done++
					}
				}
			}
			if total > 0 {
				k := kCountOpen
				if done == total {
					k = kCountDone
				}
				out[i] = "## " + h.text + "  " + span(k, fmt.Sprintf("%d/%d", done, total))
			}
			continue
		}
		indent, done, text, ok := openspec.SplitTaskLine(l)
		if !ok {
			// A box GFM would draw but OpenSpec does not count, such as
			// "- [x](url)", shows as the text it is.
			if m := gfmTaskBoxRe.FindStringSubmatchIndex(l); m != nil {
				out[i] = l[:m[3]] + `\` + l[m[3]:]
			}
			continue
		}
		switch {
		case done && text != "":
			out[i] = indent + "- [x] ~~" + text + "~~"
		case done:
			out[i] = indent + "- [x]"
		default:
			out[i] = indent + "- [ ] " + text
		}
	}
	return strings.Join(out, "\n")
}
