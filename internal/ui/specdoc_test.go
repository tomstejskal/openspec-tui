package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tomstejskal/openspec-tui/internal/openspec"
)

// --- Colour spans --------------------------------------------------------------

func TestColorizeRestoresStyle(t *testing.T) {
	p := darkPalette
	red := fgSGR(p.red)
	in := "\x1b[1;38;5;252mA " + span(kMust, "SHALL") + " B\x1b[m plain " + span(kThen, "THEN")
	want := "\x1b[1;38;5;252mA " + red + "SHALL\x1b[m\x1b[1;38;5;252m B\x1b[m plain " + fgSGR(p.green) + "THEN\x1b[m"
	if got := colorize(in, p); got != want {
		t.Errorf("colorize =\n%q\nwant\n%q", got, want)
	}
	if got := colorize("no spans", p); got != "no spans" {
		t.Errorf("colorize changed plain text: %q", got)
	}
}

func TestColorizeThroughGlamour(t *testing.T) {
	r := newRenderer()
	path := filepath.Join(t.TempDir(), "spec.md")
	src := "## ADDED Requirements\n\n### Requirement: Export\nThe system SHALL export, but `SHALL` in code stays.\n\n#### Scenario: Step\n- **WHEN** the user exports\n- **THEN** a file is written\n"
	must(t, os.WriteFile(path, []byte(src), 0o644))
	out, err := r.render(path, 80, true, docOpts{kind: docSpec, fold: foldOpen})
	must(t, err)
	if strings.ContainsFunc(out, isSpanRune) {
		t.Errorf("sentinels left in %q", out)
	}
	p := darkPalette
	if !strings.Contains(out, fgSGR(p.red)+"SHALL") {
		t.Error("SHALL is not red")
	}
	if strings.Count(out, fgSGR(p.red)) != 1 {
		t.Errorf("SHALL coloured %d times, want once (inline code stays)", strings.Count(out, fgSGR(p.red)))
	}
	// WHEN keeps the bold of its strong run: a bold SGR comes right before the colour.
	i := strings.Index(out, fgSGR(p.blue)+"WHEN")
	if i < 0 {
		t.Fatal("WHEN is not blue")
	}
	before := out[:i]
	lastSGR := before[strings.LastIndex(before, "\x1b["):]
	if !strings.Contains(lastSGR, ";1m") && !strings.Contains(lastSGR, "[1;") && !strings.Contains(lastSGR, "[1m") {
		t.Errorf("WHEN lost its bold: preceded by %q", lastSGR)
	}
	if strings.Contains(out, fgSGR(p.orange)) {
		t.Error("ADDED in a heading is coloured")
	}
}

// --- Spec-shaped Markdown ------------------------------------------------------

const threeReqs = `# s

## Purpose
Things.

## Requirements

### Requirement: Alpha
Alpha SHALL hold.

#### Scenario: A one
- **WHEN** one
- **THEN** one

#### Scenario: A two
- **WHEN** two
- **THEN** two

### Requirement: Beta
Beta SHALL hold.

#### Scenario: B one
- **THEN** b1

#### Scenario: B two
- **THEN** b2

### Requirement: Gamma
Gamma SHALL hold.

#### Scenario: G one
- **THEN** g1

#### Scenario: G two
- **THEN** g2
`

func renderSpec(t *testing.T, src string, fold foldMode) []string {
	t.Helper()
	r := newRenderer()
	path := filepath.Join(t.TempDir(), "spec.md")
	must(t, os.WriteFile(path, []byte(src), 0o644))
	out, err := r.render(path, 80, true, docOpts{kind: docSpec, fold: fold})
	must(t, err)
	var lines []string
	for _, l := range strings.Split(plainText(out), "\n") {
		lines = append(lines, strings.TrimRight(l, " \u00a0"))
	}
	return lines
}

func lineWith(lines []string, s string) int {
	for i, l := range lines {
		if strings.Contains(l, s) {
			return i
		}
	}
	return -1
}

func TestOutlineFolding(t *testing.T) {
	lines := renderSpec(t, threeReqs, foldOutline)
	text := strings.Join(lines, "\n")
	for _, s := range []string{"▾ Alpha", "Alpha SHALL hold.", "▾ Beta", "Beta SHALL hold.", "▾ Gamma"} {
		if !strings.Contains(text, s) {
			t.Errorf("outline lacks %q:\n%s", s, text)
		}
	}
	for _, s := range []string{"A one", "A two", "B one", "B two", "G one", "G two"} {
		if lineWith(lines, "▸ "+s) < 0 {
			t.Errorf("scenario %q is not a folded line:\n%s", s, text)
		}
	}
	if strings.Contains(text, "WHEN one") || strings.Contains(text, "b1") {
		t.Errorf("folded scenario content shown:\n%s", text)
	}
	// One line per folded scenario: consecutive, no blank between.
	if a, b := lineWith(lines, "▸ A one"), lineWith(lines, "▸ A two"); b != a+1 {
		t.Errorf("folded scenarios on lines %d and %d, want adjacent:\n%s", a, b, text)
	}
	// The last scenario of Alpha does not swallow Beta.
	if lineWith(lines, "▾ Beta") < lineWith(lines, "▸ A two") {
		t.Error("Beta lost after Alpha's last scenario")
	}
}

func TestFoldModes(t *testing.T) {
	open := strings.Join(renderSpec(t, threeReqs, foldOpen), "\n")
	for _, s := range []string{"▾ A one", "WHEN one", "▾ G two", "g2"} {
		if !strings.Contains(open, s) {
			t.Errorf("all open lacks %q", s)
		}
	}
	lines := renderSpec(t, threeReqs, foldClosed)
	closed := strings.Join(lines, "\n")
	for _, s := range []string{"▸ Alpha", "▸ Beta", "▸ Gamma"} {
		if lineWith(lines, s) < 0 {
			t.Errorf("all folded lacks %q:\n%s", s, closed)
		}
	}
	for _, s := range []string{"SHALL hold", "A one", "▾"} {
		if strings.Contains(closed, s) {
			t.Errorf("all folded shows %q:\n%s", s, closed)
		}
	}
	if a, b := lineWith(lines, "▸ Alpha"), lineWith(lines, "▸ Gamma"); b != a+2 {
		t.Errorf("folded requirements on lines %d..%d, want three adjacent lines", a, b)
	}
}

func TestContentBeforeFirstRequirementStaysOpen(t *testing.T) {
	src := "## Purpose\n\n#### Scenario: Early\nEarly text.\n\n### Requirement: R\nR text.\n"
	text := strings.Join(renderSpec(t, src, foldOutline), "\n")
	if !strings.Contains(text, "Early text.") {
		t.Errorf("level-4 section before the first requirement folded:\n%s", text)
	}
}

func TestHeadingsAndLabels(t *testing.T) {
	src := "# Spec Delta\n\n## MODIFIED Requirements\n\n### Requirement: Single YAML manifest\nIt SHALL.\n\n### Plain heading\nText.\n"
	r := newRenderer()
	path := filepath.Join(t.TempDir(), "spec.md")
	must(t, os.WriteFile(path, []byte(src), 0o644))
	out, err := r.render(path, 80, true, docOpts{kind: docSpec, fold: foldOutline})
	must(t, err)
	text := plainText(out)
	if !strings.Contains(text, "Single YAML manifest") || strings.Contains(text, "Requirement:") {
		t.Errorf("keyword not elided:\n%s", text)
	}
	if !strings.Contains(text, "▾ Plain heading") {
		t.Errorf("a heading without the keyword changed:\n%s", text)
	}
	if !strings.Contains(text, "MODIFIED REQUIREMENTS") || strings.Contains(text, "##") {
		t.Errorf("level-2 heading is not a label:\n%s", text)
	}
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(plainText(l), "MODIFIED REQUIREMENTS") && !strings.Contains(l, "154;154;166") {
			t.Errorf("label is not muted: %q", l)
		}
	}
}

func TestDeclaredNotDetected(t *testing.T) {
	r := newRenderer()
	path := filepath.Join(t.TempDir(), "proposal.md")
	must(t, os.WriteFile(path, []byte("## Why\n\n### Requirement: X\n\n#### Scenario: Y\nText SHALL.\n"), 0o644))
	out, err := r.render(path, 80, true, docOpts{})
	must(t, err)
	text := plainText(out)
	if !strings.Contains(text, "Requirement: X") || strings.ContainsAny(text, "▸▾") || !strings.Contains(text, "Text SHALL.") {
		t.Errorf("a proposal was spec-rendered:\n%s", text)
	}
	if strings.Contains(out, fgSGR(darkPalette.red)) {
		t.Error("a proposal got keyword colours")
	}
}

func TestHighlightRules(t *testing.T) {
	cases := map[string]string{
		"- **WHEN** the user exports":               "- **" + span(kWhen, "WHEN") + "** the user exports",
		"The system SHALL export":                   "The system " + span(kMust, "SHALL") + " export",
		"When the server starts, it SHALL listen":   "When the server starts, it " + span(kMust, "SHALL") + " listen",
		"`SHALL` stays, MUST not":                   "`SHALL` stays, " + span(kMust, "MUST") + " not",
		"- **And** more, **When the** not":          "- **" + span(kAnd, "And") + "** more, **When the** not",
		"ADDED, MODIFIED, REMOVED, RENAMED, GIVEN":  span(kAdded, "ADDED") + ", " + span(kModified, "MODIFIED") + ", " + span(kRemoved, "REMOVED") + ", " + span(kRenamed, "RENAMED") + ", " + span(kWhen, "GIVEN"),
		"SHALL_NOT, WHENEVER, ``a `THEN` b``, THEN": "SHALL_NOT, WHENEVER, ``a `THEN` b``, " + span(kThen, "THEN"),
		"unclosed `THEN":                            "unclosed `" + span(kThen, "THEN"),
		"__Then__ fine":                             "__" + span(kThen, "Then") + "__ fine",
	}
	for in, want := range cases {
		if got := highlight(in); got != want {
			t.Errorf("highlight(%q) =\n%q\nwant\n%q", in, got, want)
		}
	}
}

func TestComparisonMarksRendered(t *testing.T) {
	root := filepath.Join(fixtureRoot(t), "openspec")
	delta := filepath.Join(root, "changes/add-export/specs/data-export/spec.md")
	base := filepath.Join(root, "specs/data-export/spec.md")
	r := newRenderer()
	out, err := r.render(delta, 100, true, docOpts{kind: docSpec, fold: foldOutline, base: base})
	must(t, err)
	text := plainText(out)
	for _, s := range []string{"CSV export  ● changed", "dropped Empty data", "refuses to archive", "Export  ● changed"} {
		if !strings.Contains(text, s) {
			t.Errorf("marks lack %q:\n%s", s, text)
		}
	}
	// Without a base, no marks.
	out, _ = r.render(delta, 100, true, docOpts{kind: docSpec, fold: foldOutline})
	if strings.Contains(plainText(out), "●") {
		t.Error("marks without a base")
	}
	// All folded: the dropped count rides on the folded requirement.
	out, _ = r.render(delta, 100, true, docOpts{kind: docSpec, fold: foldClosed, base: base})
	if !strings.Contains(plainText(out), "▸ CSV export  ● changed  ✗ 1 dropped") {
		t.Errorf("folded marks:\n%s", plainText(out))
	}
}

// --- Tasks ---------------------------------------------------------------------

func TestTaskMarkdown(t *testing.T) {
	src := "# Tasks\n\n## 1. Setup\n\n- [x] 1.1 a\n- [X] 1.2 b\n\n## 2. Core\n\n- [ X] a\n- [~] b\n- plain\n  - [ ] nested\n```\n- [x] fenced\n```\n\n## Notes\n\n- [x](https://example.com) a link\n"
	got := taskMarkdown(src)
	for _, s := range []string{
		"## 1. Setup  " + span(kCountDone, "2/2"),
		"## 2. Core  " + span(kCountOpen, "2/4"),
		"- [x] ~~1.1 a~~", "- [x] ~~1.2 b~~", "- [x] ~~a~~", "- [ ] b", "- plain", "  - [ ] nested", "- [x] fenced",
		"## Notes\n", `- \[x](https://example.com) a link`,
	} {
		if !strings.Contains(got, s) {
			t.Errorf("task markdown lacks %q:\n%s", s, got)
		}
	}

	r := newRenderer()
	path := filepath.Join(t.TempDir(), "tasks.md")
	must(t, os.WriteFile(path, []byte(src), 0o644))
	out, err := r.render(path, 80, true, docOpts{kind: docTasks})
	must(t, err)
	text := plainText(out)
	for _, s := range []string{"✓ 1.1 a", "✓ a", "○ b", "• plain", "○ nested", "1. Setup  2/2", "• [x](https://example.com) a link"} {
		if !strings.Contains(text, s) {
			t.Errorf("rendered tasks lack %q:\n%s", s, text)
		}
	}
	if !strings.Contains(out, fgSGR(darkPalette.green)+"✓") {
		t.Error("check mark is not green")
	}
	if !strings.Contains(out, "154;154;166;9m") && !strings.Contains(out, "9;38;2;154;154;166m") {
		t.Errorf("done text is not muted and crossed out")
	}
}

// --- Cache ---------------------------------------------------------------------

func TestRenderCacheVariants(t *testing.T) {
	root := filepath.Join(copyFixture(t), "openspec")
	delta := filepath.Join(root, "changes/add-export/specs/data-export/spec.md")
	base := filepath.Join(root, "specs/data-export/spec.md")
	r := newRenderer()
	outline := docOpts{kind: docSpec, fold: foldOutline, base: base}
	r.render(delta, 80, true, outline)
	r.render(delta, 80, true, docOpts{kind: docSpec, fold: foldOpen, base: base})
	if r.misses != 2 {
		t.Errorf("a fold change hit the cache (misses %d)", r.misses)
	}
	r.render(delta, 80, true, outline)
	if r.hits != 1 {
		t.Errorf("moving back missed the cache (hits %d)", r.hits)
	}
	// Plain documents ignore the fold mode.
	proposal := filepath.Join(root, "changes/add-export/proposal.md")
	r.render(proposal, 80, true, docOpts{fold: foldOutline})
	r.render(proposal, 80, true, docOpts{fold: foldClosed})
	if r.hits != 2 {
		t.Errorf("plain document re-rendered for a fold change (hits %d)", r.hits)
	}
	// Editing the main spec renders the compared delta again.
	must(t, os.WriteFile(base, []byte("## Requirements\n"), 0o644))
	out, _ := r.render(delta, 80, true, outline)
	if r.misses != 4 || !strings.Contains(plainText(out), "not in current spec") {
		t.Errorf("base change not picked up (misses %d)", r.misses)
	}
}

// plainText strips styling and reads no-break spaces as spaces.
func plainText(s string) string { return strings.ReplaceAll(plain(s), "\u00a0", " ") }

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

var _ = openspec.MarkNone
