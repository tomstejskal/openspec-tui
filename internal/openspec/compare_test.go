package openspec

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

// --- Lifecycle and history -------------------------------------------------

func TestLifecycleDates(t *testing.T) {
	ws := loadFixture(t)
	today := time.Date(2026, 12, 14, 15, 30, 0, 0, time.Local)

	later := archived(t, ws, "later")
	if got := later.Created.Format("2006-01-02"); got != "2026-11-01" {
		t.Errorf("later created = %s", got)
	}
	if got := later.ArchivedAt.Format("2006-01-02"); got != "2026-11-10" {
		t.Errorf("later archived = %s", got)
	}
	if d, ok := later.LifecycleDays(today); !ok || d != 9 {
		t.Errorf("later lifecycle = %d %v, want 9", d, ok)
	}
	if d, ok := archived(t, ws, "add-localization").LifecycleDays(today); !ok || d != 0 {
		t.Errorf("same-day lifecycle = %d %v, want 0", d, ok)
	}
	if _, ok := archived(t, ws, "undated").LifecycleDays(today); ok {
		t.Error("undated archive has a lifecycle")
	}

	active := change(t, ws, "add-export") // created 2026-12-01
	if d, ok := active.LifecycleDays(today); !ok || d != 13 {
		t.Errorf("active lifecycle = %d %v, want 13", d, ok)
	}
	if _, ok := change(t, ws, "only-proposal").LifecycleDays(today); ok {
		t.Error("change without created date has a lifecycle")
	}
}

func TestMalformedCreatedDate(t *testing.T) {
	dir := t.TempDir()
	must(t, os.MkdirAll(dir+"/openspec/changes/x", 0o755))
	must(t, os.WriteFile(dir+"/openspec/changes/x/.openspec.yaml", []byte("created: soon\n"), 0o644))
	must(t, os.WriteFile(dir+"/openspec/changes/x/proposal.md", []byte("# x\n"), 0o644))
	ws, err := LoadRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := ws.Changes[0]
	if !c.Created.IsZero() {
		t.Errorf("created = %v, want zero", c.Created)
	}
	if _, ok := c.LifecycleDays(time.Now()); ok {
		t.Error("malformed date gives a lifecycle")
	}
	for _, s := range []string{"2026-1-03", "2026-13-01", "20261103", ""} {
		if _, ok := ParseDate(s); ok {
			t.Errorf("ParseDate(%q) accepted", s)
		}
	}
}

func TestSpecHistory(t *testing.T) {
	ws := loadFixture(t)
	var spec *Spec
	for _, s := range ws.Specs {
		if s.ID == "data-export" {
			spec = s
		}
	}
	var got []string
	for _, c := range spec.History {
		got = append(got, c.DirName())
	}
	want := []string{"2026-11-10-later", "2026-11-03-add-localization"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("history = %v, want %v", got, want)
	}
	if len(spec.PendingBy) != 1 || spec.PendingBy[0].ID != "add-export" {
		t.Errorf("pending = %v", spec.Pending)
	}
}

// --- Requirement comparison --------------------------------------------------

const baseSpec = `# s

## Purpose
P.

## Requirements

### Requirement: Export
The system SHALL export.

#### Scenario: A
- **WHEN** a
- **THEN** a

#### Scenario: B
- **WHEN** b
- **THEN** b

### Requirement: JSON export
The system SHALL write JSON.

#### Scenario: J
- **THEN** json
`

// marks renders a comparison as "line text => mark" for readable failures.
func marks(delta string, c Comparison) []string {
	lines := strings.Split(delta, "\n")
	var out []string
	for i, l := range lines {
		if k, ok := c.Marks[i]; ok {
			out = append(out, strings.TrimLeft(l, "# ")+" => "+k.String())
		}
		if d, ok := c.Dropped[i]; ok {
			out = append(out, strings.TrimLeft(l, "# ")+" dropped "+strings.Join(d, ","))
		}
	}
	return out
}

func TestCompareDelta(t *testing.T) {
	cases := []struct {
		name, delta string
		want        []string
	}{
		{"unchanged copy", `## MODIFIED Requirements

### Requirement: Export
The system SHALL export.

#### Scenario: A
- **WHEN** a
- **THEN** a


#### Scenario: B
- **WHEN** b
- **THEN** b
`, []string{"Requirement: Export => same as current spec"}},
		{"changed scenario", `## MODIFIED Requirements

### Requirement: Export
The system SHALL export.

#### Scenario: A
- **WHEN** a
- **THEN** a, but louder

#### Scenario: B
- **WHEN** b
- **THEN** b
`, []string{"Scenario: A => changed"}},
		{"changed statement, new and dropped scenario", `## MODIFIED Requirements

### Requirement: Export
The system SHALL export quickly.

#### Scenario: A
- **WHEN** a
- **THEN** a

#### Scenario: C
- **THEN** c
`, []string{"Requirement: Export => changed", "Requirement: Export dropped B", "Scenario: C => new"}},
		{"not in current spec", `## MODIFIED Requirements

### Requirement: Import
The system SHALL import.

#### Scenario: I
- **THEN** i
`, []string{"Requirement: Import => not in current spec"}},
		{"renamed and modified", "## MODIFIED Requirements\n\n### Requirement: JSON document export\nThe system SHALL write JSON.\n\n#### Scenario: J\n- **THEN** json, pretty\n\n## RENAMED Requirements\n\n- FROM: `### Requirement: JSON export`\n- TO: `### Requirement: JSON document export`\n",
			[]string{"Scenario: J => changed"}},
		{"renamed only", "## RENAMED Requirements\n\n- FROM: `### Requirement: JSON export`\n- TO: `### Requirement: JSON document export`\n\n## MODIFIED Requirements\n\n### Requirement: JSON document export\nThe system SHALL write JSON.\n\n#### Scenario: J\n- **THEN** json\n",
			[]string{"Requirement: JSON document export => renamed only"}},
		{"non-scenario level-4 heading counts as a scenario", `## MODIFIED Requirements

### Requirement: Export
The system SHALL export.

#### Scenario: A
- **WHEN** a
- **THEN** a

#### Notes
Some notes.

#### Scenario: B
- **WHEN** b
- **THEN** b
`, []string{"Notes => new"}},
		{"fenced headers are not requirements", "## MODIFIED Requirements\n\n```\n### Requirement: Fake\n```\n", nil},
		{"added requirements are not compared", "## ADDED Requirements\n\n### Requirement: Export\nNew text.\n", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := marks(tc.delta, CompareDelta(tc.delta, baseSpec))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("marks = %q\nwant    %q", got, tc.want)
			}
		})
	}
}

func TestCompareNormalisesSource(t *testing.T) {
	delta := "\ufeff## MODIFIED Requirements\r\n\r\n### Requirement: Export\r\nThe system SHALL export.\r\n\r\n#### Scenario: A\r\n- **WHEN** a\r\n- **THEN** a\r\n\r\n#### Scenario: B\r\n- **WHEN** b\r\n- **THEN** b\r\n"
	c := CompareDelta(delta, baseSpec)
	if c.Marks[2] != MarkSame || c.Modified != 1 {
		t.Errorf("marks = %v, modified = %d", c.Marks, c.Modified)
	}
}

func TestCompareOnlyRequirementsSection(t *testing.T) {
	base := "## Purpose\n\n### Requirement: Export\nOutside.\n\n## Requirements\n\n### Requirement: Other\nX.\n"
	delta := "## MODIFIED Requirements\n\n### Requirement: Export\nOutside.\n"
	if got := CompareDelta(delta, base).Marks[2]; got != MarkNotInSpec {
		t.Errorf("mark = %v, want not in current spec", got)
	}
}

func TestCompareFixture(t *testing.T) {
	ws := loadFixture(t)
	c := change(t, ws, "add-export")
	d := c.DeltaFor("data-export")
	delta, _ := os.ReadFile(d.Path)
	base, _ := os.ReadFile(ws.Specs[0].Path)
	got := marks(string(delta), CompareDelta(string(delta), string(base)))
	want := []string{"Requirement: CSV export => changed", "Requirement: CSV export dropped Empty data", "Scenario: Export => changed"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("marks = %q\nwant    %q", got, want)
	}
}

// --- Search ------------------------------------------------------------------

func TestSearchDocumentsAndMatching(t *testing.T) {
	ws := loadFixture(t)
	ix := NewSearchIndex(ws)

	if got := ix.Search("   "); got != nil {
		t.Errorf("blank query = %v", got)
	}

	// "data export" matches the spec id data-export, humanised.
	res := ix.Search("data export")
	if len(res) == 0 || res[0].Kind != ResultSpec || res[0].Name != "data-export" {
		t.Fatalf("data export → %+v", res)
	}

	// Text only in a delta spec is not searched: "YAML file is written"
	// appears only in add-export's delta.
	for _, r := range ix.Search("a YAML file is written") {
		t.Errorf("delta text found in %s %s", r.Name, r.File)
	}

	// Case-insensitive substring, not fuzzy.
	if got := ix.Search("CSV FILE"); len(got) == 0 {
		t.Error("case-insensitive match failed")
	}
	if got := ix.Search("csvfile"); len(got) != 0 {
		t.Errorf("fuzzy match: %v", got)
	}
}

func TestSearchOneResultPerItemAndOrder(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		must(t, os.MkdirAll(dir+"/"+rel[:strings.LastIndex(rel, "/")], 0o755))
		must(t, os.WriteFile(dir+"/"+rel, []byte(body), 0o644))
	}
	write("openspec/specs/b/spec.md", "# b\n\n## Purpose\nzebra here\n")
	write("openspec/changes/a/proposal.md", "# a\n\nzebra in the proposal\n")
	write("openspec/changes/a/tasks.md", "- [ ] zebra task\n")
	write("openspec/changes/a/.notes.md", "zebra hidden\n")
	write("openspec/changes/archive/2026-11-01-x/proposal.md", "zebra old\n")
	write("openspec/changes/archive/2026-12-01-y/design.md", "a zebra\n")
	ws, err := LoadRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range NewSearchIndex(ws).Search("Zebra") {
		got = append(got, r.Kind.String()+":"+r.Name+":"+r.File[strings.LastIndex(r.File, "/")+1:])
	}
	want := []string{"spec:b:spec.md", "change:a:proposal.md", "archived:y:design.md", "archived:x:proposal.md"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("results = %v\nwant      %v", got, want)
	}
}

func TestSearchSnippet(t *testing.T) {
	text := []rune(strings.Repeat("x", 50) + " the  quick\n\nbrown fox " + strings.Repeat("y", 100))
	q := "quick\n\nbrown"
	at := strings.Index(string(text), q)
	s, m := snippet(text, at, len([]rune(q)))
	if !strings.HasPrefix(s, "…") || !strings.HasSuffix(s, "…") {
		t.Errorf("snippet %q lacks ellipses", s)
	}
	if got := string([]rune(s)[m : m+len([]rune(q))]); got != "quick  brown" {
		t.Errorf("match in snippet = %q", got)
	}
	if strings.Contains(s, "\n") || strings.Contains(s, "the  quick") {
		t.Errorf("snippet %q keeps newlines or a whitespace run", s)
	}
}

func archived(t *testing.T, ws *Workspace, id string) *Change {
	t.Helper()
	for _, c := range ws.Archived {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("no archived change %q", id)
	return nil
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
