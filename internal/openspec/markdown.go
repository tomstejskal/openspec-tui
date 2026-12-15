package openspec

import (
	"regexp"
	"strings"
)

// mdLine is one line of a Markdown file, marked when it lies inside a code
// fence or a leading YAML front matter block, where headings do not count.
type mdLine struct {
	text   string
	masked bool
}

func scanMarkdown(src string) []mdLine {
	raw := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	out := make([]mdLine, len(raw))
	i := 0
	if len(raw) > 0 && strings.TrimSpace(raw[0]) == "---" {
		for j := 1; j < len(raw); j++ {
			if t := strings.TrimSpace(raw[j]); t == "---" || t == "..." {
				for k := 0; k <= j; k++ {
					out[k] = mdLine{raw[k], true}
				}
				i = j + 1
				break
			}
		}
	}
	var fenceChar byte
	fenceLen := 0
	for ; i < len(raw); i++ {
		line := raw[i]
		ch, n := fenceMarker(line)
		switch {
		case fenceLen == 0 && n > 0:
			fenceChar, fenceLen = ch, n
			out[i] = mdLine{line, true}
		case fenceLen > 0:
			if n >= fenceLen && ch == fenceChar && strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), string(ch))) == "" {
				fenceLen = 0
			}
			out[i] = mdLine{line, true}
		default:
			out[i] = mdLine{line, false}
		}
	}
	return out
}

// fenceMarker returns the fence character and run length when line opens or
// closes a code fence (up to three spaces of indent, then ``` or ~~~).
func fenceMarker(line string) (byte, int) {
	indent := 0
	for indent < len(line) && line[indent] == ' ' {
		indent++
	}
	if indent > 3 || indent >= len(line) {
		return 0, 0
	}
	ch := line[indent]
	if ch != '`' && ch != '~' {
		return 0, 0
	}
	n := 0
	for indent+n < len(line) && line[indent+n] == ch {
		n++
	}
	if n < 3 {
		return 0, 0
	}
	return ch, n
}

var (
	sectionRe     = regexp.MustCompile(`^##\s+(.+?)\s*#*\s*$`)
	requirementRe = regexp.MustCompile(`(?i)^###\s*Requirement:\s*(.+?)\s*$`)
	scenarioRe    = regexp.MustCompile(`(?i)^####\s*Scenario:\s*(.+?)\s*$`)
	removedBullet = regexp.MustCompile("(?i)^\\s*[-*+]\\s*`?###\\s*Requirement:\\s*(.+?)`?\\s*$")
	renamedFromRe = regexp.MustCompile("(?i)^\\s*[-*+]?\\s*FROM:\\s*`?###\\s*Requirement:\\s*(.+?)`?\\s*$")
	headingRe     = regexp.MustCompile(`^#{1,2}\s`)
	commentRe     = regexp.MustCompile(`(?s)<!--.*?-->`)
)

// parseDelta counts requirements per delta section (parsers/requirement-blocks.ts).
func parseDelta(src string) (added, modified, removed, renamed int) {
	section := ""
	for _, l := range scanMarkdown(src) {
		if l.masked {
			continue
		}
		if m := sectionRe.FindStringSubmatch(l.text); m != nil {
			switch strings.ToLower(strings.Join(strings.Fields(m[1]), " ")) {
			case "added requirements":
				section = "added"
			case "modified requirements":
				section = "modified"
			case "removed requirements":
				section = "removed"
			case "renamed requirements":
				section = "renamed"
			default:
				section = ""
			}
			continue
		}
		switch section {
		case "added":
			if requirementRe.MatchString(l.text) {
				added++
			}
		case "modified":
			if requirementRe.MatchString(l.text) {
				modified++
			}
		case "removed":
			if requirementRe.MatchString(l.text) || removedBullet.MatchString(l.text) {
				removed++
			}
		case "renamed":
			if renamedFromRe.MatchString(l.text) {
				renamed++
			}
		}
	}
	return
}

// parseSpec counts requirements and scenarios and extracts the purpose.
func parseSpec(src string) (requirements, scenarios int, purpose string) {
	inPurpose := false
	var buf []string
	for _, l := range scanMarkdown(src) {
		if l.masked {
			continue
		}
		switch {
		case requirementRe.MatchString(l.text):
			requirements++
		case scenarioRe.MatchString(l.text):
			scenarios++
		}
		if m := sectionRe.FindStringSubmatch(l.text); m != nil {
			inPurpose = strings.EqualFold(strings.TrimSpace(m[1]), "purpose")
			continue
		}
		if headingRe.MatchString(l.text) {
			inPurpose = false
			continue
		}
		if inPurpose {
			buf = append(buf, l.text)
		}
	}
	purpose = commentRe.ReplaceAllString(strings.Join(buf, "\n"), "")
	purpose = strings.Join(strings.Fields(purpose), " ")
	return
}

// taskLine matches the start of an OpenSpec task (utils/task-progress.ts):
//
//	^\s*(?:[-*+]|\d{1,9}[.)])\s*\[(?:\s*([^\]\s]?)\s*\](?![([])|\s+\])\s*(.*)
//
// RE2 has no lookahead, so the two alternatives are separate expressions and
// the lookahead is checked by hand.
var (
	taskBoxRe   = regexp.MustCompile(`^\s*(?:[-*+]|\d{1,9}[.)])\s*\[\s*([^\]\s]?)\s*\]`)
	taskBlankRe = regexp.MustCompile(`^\s*(?:[-*+]|\d{1,9}[.)])\s*\[\s+\]`)
)

// parseTaskLine reports whether line is a task and whether it is done.
func parseTaskLine(line string) (isTask, done bool) {
	if m := taskBoxRe.FindStringSubmatchIndex(line); m != nil {
		end := m[1]
		if end >= len(line) || (line[end] != '(' && line[end] != '[') {
			return true, strings.EqualFold(line[m[2]:m[3]], "x")
		}
	}
	if taskBlankRe.MatchString(line) {
		return true, false
	}
	return false, false
}

// countTasks counts tasks in src; as in the CLI, fenced lines count too.
func countTasks(src string) TaskProgress {
	var p TaskProgress
	for _, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		if ok, done := parseTaskLine(line); ok {
			p.Total++
			if done {
				p.Done++
			}
		}
	}
	return p
}

// MaskedLines splits src into lines (after normalising line endings) and
// reports for each whether it lies in a code fence or leading front matter,
// where Markdown headings do not count.
func MaskedLines(src string) (lines []string, masked []bool) {
	ls := scanMarkdown(src)
	lines = make([]string, len(ls))
	masked = make([]bool, len(ls))
	for i, l := range ls {
		lines[i], masked[i] = l.text, l.masked
	}
	return lines, masked
}

// taskSplitRe captures the indent and box of a task line.
var taskSplitRe = regexp.MustCompile(`^(\s*)(?:[-*+]|\d{1,9}[.)])\s*\[[^\]]*\]`)

// SplitTaskLine splits a line OpenSpec counts as a task into its indent, its
// done state and the text after the box. ok is false for any other line.
func SplitTaskLine(line string) (indent string, done bool, text string, ok bool) {
	isTask, done := parseTaskLine(line)
	if !isTask {
		return "", false, "", false
	}
	m := taskSplitRe.FindStringSubmatchIndex(line)
	if m == nil {
		return "", false, "", false
	}
	return line[m[2]:m[3]], done, strings.TrimSpace(line[m[1]:]), true
}

// ParseTaskLine reports whether line is a task and whether it is done, by
// OpenSpec's task-progress rule.
func ParseTaskLine(line string) (isTask, done bool) { return parseTaskLine(line) }
