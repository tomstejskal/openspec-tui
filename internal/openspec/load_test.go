package openspec

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const fixture = "../../testdata/project"

func loadFixture(t *testing.T) *Workspace {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir()) // keep the user's own schemas out
	ws, err := Load(fixture)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return ws
}

func change(t *testing.T, ws *Workspace, id string) *Change {
	t.Helper()
	for _, c := range ws.Changes {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("change %q not found", id)
	return nil
}

func spec(t *testing.T, ws *Workspace, id string) *Spec {
	t.Helper()
	for _, s := range ws.Specs {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("spec %q not found", id)
	return nil
}

func ids[T any](items []T, id func(T) string) []string {
	out := []string{}
	for _, it := range items {
		out = append(out, id(it))
	}
	return out
}

func mkfile(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// --- Root resolution -------------------------------------------------------

func TestFindRoot(t *testing.T) {
	tmp := t.TempDir()
	app := filepath.Join(tmp, "work", "app")
	if err := os.MkdirAll(filepath.Join(app, "openspec", "changes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(app, "src", "ui"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, start := range []string{
		filepath.Join(app, "src", "ui"), // started inside a project
		filepath.Join(app, "openspec"),  // started on the openspec folder
		app,
	} {
		got, err := FindRoot(start)
		if err != nil || got != app {
			t.Errorf("FindRoot(%s) = %q, %v; want %q", start, got, err, app)
		}
	}

	// An openspec/ folder with none of specs/, changes/, config does not qualify.
	bare := filepath.Join(tmp, "bare")
	if err := os.MkdirAll(filepath.Join(bare, "openspec", "other"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := FindRoot(bare); err == nil || !strings.Contains(err.Error(), "no OpenSpec root found from "+bare) {
		t.Errorf("FindRoot(bare) error = %v; want it to name the start path", err)
	}

	// config.yaml alone qualifies.
	cfgOnly := filepath.Join(tmp, "cfg")
	mkfile(t, filepath.Join(cfgOnly, "openspec", "config.yaml"), "schema: spec-driven\n")
	if got, err := FindRoot(cfgOnly); err != nil || got != cfgOnly {
		t.Errorf("FindRoot(cfgOnly) = %q, %v", got, err)
	}
}

// --- Fixture smoke test ----------------------------------------------------

func TestLoadFixture(t *testing.T) {
	ws := loadFixture(t)
	abs, _ := filepath.Abs(fixture)
	if ws.Root != abs {
		t.Errorf("Root = %q, want %q", ws.Root, abs)
	}
	if ws.Config.Schema != "spec-driven" || !strings.Contains(ws.Config.Context, "Fixture") {
		t.Errorf("Config = %+v", ws.Config)
	}
}

// --- Main specs ------------------------------------------------------------

func TestSpecsDiscovery(t *testing.T) {
	ws := loadFixture(t)
	got := ids(ws.Specs, func(s *Spec) string { return s.ID })
	want := []string{"data-export", "identity/user-auth"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("specs = %v, want %v (hidden dirs and root spec.md must be skipped)", got, want)
	}
}

// --- Active changes, namespaces, archive -----------------------------------

func TestChangesAndNamespaces(t *testing.T) {
	ws := loadFixture(t)
	got := ids(ws.Changes, func(c *Change) string { return c.ID })
	want := []string{"add-export", "billing/add-vat", "mystery", "only-proposal", "refactor-only", "rfc-change"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("changes = %v, want %v", got, want)
	}
}

func TestArchived(t *testing.T) {
	ws := loadFixture(t)
	var got []string
	for _, c := range ws.Archived {
		got = append(got, c.ArchivedOn+"|"+c.ID)
		if !c.Archived {
			t.Errorf("%s not marked archived", c.ID)
		}
	}
	want := []string{"2026-11-10|later", "2026-11-03|add-localization", "|undated"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("archived = %v, want %v", got, want)
	}
}

// --- Schemas ---------------------------------------------------------------

func TestSchemaResolution(t *testing.T) {
	ws := loadFixture(t)

	rfc := change(t, ws, "rfc-change")
	if rfc.Schema == nil || rfc.Schema.Source != "project" {
		t.Fatalf("rfc-change schema = %+v, want the project-local rfc schema", rfc.Schema)
	}
	if got := ids(rfc.Artifacts, func(a *Artifact) string { return a.ID }); !reflect.DeepEqual(got, []string{"rfc", "plan"}) {
		t.Errorf("rfc artifacts = %v", got)
	}

	plain := change(t, ws, "only-proposal") // no .openspec.yaml: config.yaml's schema
	if plain.SchemaName != "spec-driven" || plain.Schema == nil || plain.Schema.Source != "built-in" {
		t.Errorf("only-proposal schema = %q %+v", plain.SchemaName, plain.Schema)
	}

	m := change(t, ws, "mystery")
	if m.Schema != nil || len(m.Warnings) == 0 || !strings.Contains(m.Warnings[0], `"nope"`) {
		t.Errorf("mystery: schema=%v warnings=%v; want a warning naming the schema", m.Schema, m.Warnings)
	}
	if len(m.Extra) != 1 || filepath.Base(m.Extra[0]) != "proposal.md" {
		t.Errorf("mystery extra = %v; its Markdown must still be shown", m.Extra)
	}
}

func TestSchemaFromUserDir(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	mkfile(t, filepath.Join(data, "openspec", "schemas", "mine", "schema.yaml"),
		"name: mine\nartifacts:\n  - id: note\n    generates: note.md\n")
	root := t.TempDir()
	mkfile(t, filepath.Join(root, "openspec", "changes", "c", ".openspec.yaml"), "schema: mine\n")
	ws, err := LoadRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	c := ws.Changes[0]
	if c.Schema == nil || c.Schema.Source != "user" || c.Artifacts[0].ID != "note" || c.Artifacts[0].State != Ready {
		t.Errorf("schema = %+v artifacts = %+v", c.Schema, c.Artifacts)
	}
}

// --- Artifact status -------------------------------------------------------

func states(c *Change) map[string]ArtifactState {
	m := map[string]ArtifactState{}
	for _, a := range c.Artifacts {
		m[a.ID] = a.State
	}
	return m
}

func TestArtifactStatus(t *testing.T) {
	ws := loadFixture(t)

	got := states(change(t, ws, "only-proposal"))
	want := map[string]ArtifactState{"proposal": Done, "specs": Ready, "design": Ready, "tasks": Blocked}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("only-proposal = %v, want %v", got, want)
	}

	got = states(change(t, ws, "refactor-only"))
	want = map[string]ArtifactState{"proposal": Done, "specs": Skipped, "design": Done, "tasks": Ready}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("refactor-only = %v, want %v", got, want)
	}

	ae := change(t, ws, "add-export")
	for _, a := range ae.Artifacts {
		if a.State != Done {
			t.Errorf("add-export %s = %v, want done", a.ID, a.State)
		}
		if a.ID == "specs" && len(a.Files) != 2 {
			t.Errorf("specs/**/*.md matched %v", a.Files)
		}
	}
	if len(ae.Extra) != 1 || filepath.Base(ae.Extra[0]) != "notes.mjs" {
		t.Errorf("add-export extra = %v, want notes.mjs", ae.Extra)
	}
}

func TestMatchGlob(t *testing.T) {
	cases := []struct {
		pat, name string
		want      bool
	}{
		{"specs/**/*.md", "specs/a/spec.md", true},
		{"specs/**/*.md", "specs/a/b/spec.md", true},
		{"specs/**/*.md", "specs/spec.md", true},
		{"specs/**/*.md", "specs/a/spec.txt", false},
		{"specs/**/*.md", "other/a/spec.md", false},
		{"specs/**/*.md", "specs/.hidden/spec.md", false},
		{"*.md", "proposal.md", true},
		{"*.md", "a/proposal.md", false},
		{"**", "a/b/c", true},
	}
	for _, c := range cases {
		if got := matchGlob(c.pat, c.name); got != c.want {
			t.Errorf("matchGlob(%q, %q) = %v, want %v", c.pat, c.name, got, c.want)
		}
	}
}

// --- Task progress ---------------------------------------------------------

func TestTaskLine(t *testing.T) {
	cases := []struct {
		line         string
		isTask, done bool
	}{
		{"- [x] a", true, true},
		{"- [X] a", true, true},
		{"- [ X] b", true, true},
		{"- [ x ] b", true, true},
		{"  - [ ] c", true, false},
		{"- [~] d", true, false},
		{"- [-] d", true, false},
		{"- [] e", true, false},
		{"* [x] f", true, true},
		{"+ [x] f", true, true},
		{"1. [x] g", true, true},
		{"12) [ ] g", true, false},
		{"-[x] tight", true, true},
		{"- [x](https://x) link", false, false},
		{"- [](x) link", false, false},
		{"- [ ](x) blank box before link", true, false},
		{"- plain", false, false},
		{"[x] no bullet", false, false},
		{"- [xx] two letters", false, false},
	}
	for _, c := range cases {
		isTask, done := parseTaskLine(c.line)
		if isTask != c.isTask || done != c.done {
			t.Errorf("parseTaskLine(%q) = %v,%v want %v,%v", c.line, isTask, done, c.isTask, c.done)
		}
	}
	p := countTasks("- [x] a\n- [ X] b\n- [ ] c\n- [~] d\n- plain\n")
	if p != (TaskProgress{Done: 2, Total: 4}) {
		t.Errorf("mixed markers = %+v, want 2 of 4", p)
	}
}

func TestTaskProgressAndStatus(t *testing.T) {
	ws := loadFixture(t)
	if got := change(t, ws, "add-export").Tasks; got != (TaskProgress{Done: 3, Total: 8}) {
		t.Errorf("add-export tasks = %+v, want 3 of 8", got)
	}
	rfc := change(t, ws, "rfc-change") // apply.tracks: plan.md
	if rfc.Tasks != (TaskProgress{Done: 1, Total: 3}) || filepath.Base(rfc.TaskFiles[0]) != "plan.md" {
		t.Errorf("rfc-change tasks = %+v from %v", rfc.Tasks, rfc.TaskFiles)
	}
	for _, c := range []struct {
		p    TaskProgress
		want ChangeStatus
	}{{TaskProgress{0, 0}, NoTasks}, {TaskProgress{3, 5}, InProgress}, {TaskProgress{5, 5}, Complete}} {
		if got := c.p.Status(); got != c.want {
			t.Errorf("%+v.Status() = %v, want %v", c.p, got, c.want)
		}
	}
}

// --- Delta and spec summaries ----------------------------------------------

func TestDeltaSummaries(t *testing.T) {
	ws := loadFixture(t)
	ae := change(t, ws, "add-export")
	got := map[string][4]int{}
	for _, d := range ae.Deltas {
		got[d.Capability] = [4]int{d.Added, d.Modified, d.Removed, d.Renamed}
	}
	want := map[string][4]int{
		"data-export":        {2, 1, 0, 1},
		"identity/user-auth": {0, 0, 1, 0},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("deltas = %v, want %v", got, want)
	}
	a, m, r, n := parseDelta("## added requirements\n### Requirement: x\n## Removed Requirements ##\n- `### Requirement: y`\n## Notes\n### Requirement: z\n")
	if [4]int{a, m, r, n} != [4]int{1, 0, 1, 0} {
		t.Errorf("case-insensitive/closed headings = %v", [4]int{a, m, r, n})
	}
}

func TestSpecSummaries(t *testing.T) {
	ws := loadFixture(t)
	de := spec(t, ws, "data-export")
	if de.Requirements != 2 || de.Scenarios != 3 {
		t.Errorf("data-export = %d req %d scen, want 2 and 3 (fenced headings ignored)", de.Requirements, de.Scenarios)
	}
	if de.Purpose != "Lets users take their data out of the product in a portable format." {
		t.Errorf("purpose = %q", de.Purpose)
	}
	if !reflect.DeepEqual(de.Pending, []string{"add-export"}) {
		t.Errorf("pending = %v", de.Pending)
	}
	if len(de.Extra) != 1 || filepath.Base(de.Extra[0]) != "notes.md" {
		t.Errorf("extra = %v", de.Extra)
	}
	ua := spec(t, ws, "identity/user-auth")
	if ua.Requirements != 1 || ua.Scenarios != 1 || ua.Purpose != "Signs users in." {
		t.Errorf("user-auth = %+v (front matter must be skipped)", ua)
	}
}

func TestProjectFiles(t *testing.T) {
	ws := loadFixture(t)
	got := ids(ws.Files, filepath.Base)
	if !reflect.DeepEqual(got, []string{"config.yaml", "project.md"}) {
		t.Errorf("project files = %v", got)
	}
	root := t.TempDir()
	for _, n := range []string{"project.md", "AGENTS.md", ".gitkeep"} {
		mkfile(t, filepath.Join(root, "openspec", n), "x")
	}
	mkfile(t, filepath.Join(root, "openspec", "specs", ".gitkeep"), "")
	ws2, err := LoadRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(ws2.Files, filepath.Base); !reflect.DeepEqual(got, []string{"AGENTS.md", "project.md"}) {
		t.Errorf("legacy project files = %v", got)
	}
}

// --- Modification time -----------------------------------------------------

func TestModificationTime(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "openspec", "changes", "c")
	mkfile(t, filepath.Join(dir, "proposal.md"), "# P\n")
	mkfile(t, filepath.Join(dir, "specs", "a", "spec.md"), "# S\n")
	mkfile(t, filepath.Join(dir, "tasks.md"), "- [ ] t\n")
	old := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	newest := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	for _, f := range []string{"proposal.md", "specs/a/spec.md"} {
		_ = os.Chtimes(filepath.Join(dir, f), old, old)
	}
	_ = os.Chtimes(filepath.Join(dir, "tasks.md"), newest, newest)
	ws, err := LoadRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := ws.Changes[0].Modified; !got.Equal(newest) {
		t.Errorf("Modified = %v, want %v", got, newest)
	}
}

func TestNamespaceIsNotAChange(t *testing.T) {
	root := t.TempDir()
	mkfile(t, filepath.Join(root, "openspec", "changes", "billing", "add-vat", "proposal.md"), "# P\n")
	if err := os.MkdirAll(filepath.Join(root, "openspec", "changes", "empty", "nothing"), 0o755); err != nil {
		t.Fatal(err)
	}
	ws, err := LoadRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(ws.Changes, func(c *Change) string { return c.ID }); !reflect.DeepEqual(got, []string{"billing/add-vat"}) {
		t.Errorf("changes = %v", got)
	}
}
