package openspec

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

var archiveDateRe = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})-(.+)$`)

// maxNamespaceDepth bounds the search for changes nested in namespace folders.
const maxNamespaceDepth = 4

// Load reads the OpenSpec root found from start (see FindRoot).
func Load(start string) (*Workspace, error) {
	root, err := FindRoot(start)
	if err != nil {
		return nil, err
	}
	return LoadRoot(root)
}

// LoadRoot reads the project whose openspec/ directory is in root.
func LoadRoot(root string) (*Workspace, error) {
	ws := &Workspace{Root: root, Dir: filepath.Join(root, "openspec")}
	if !isDir(ws.Dir) {
		return nil, fmt.Errorf("no openspec directory in %s", root)
	}
	ws.Config = readConfig(ws)
	ws.Files = projectFiles(ws.Dir)
	resolver := newSchemaResolver(ws.Dir)

	changesDir := filepath.Join(ws.Dir, "changes")
	for _, c := range findChanges(changesDir, "", 0) {
		ws.Changes = append(ws.Changes, loadChange(ws, resolver, c.dir, c.id, false))
	}
	sort.Slice(ws.Changes, func(i, j int) bool { return ws.Changes[i].ID < ws.Changes[j].ID })

	for _, e := range readDirSorted(filepath.Join(changesDir, "archive")) {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		c := loadChange(ws, resolver, filepath.Join(changesDir, "archive", e.Name()), e.Name(), true)
		if m := archiveDateRe.FindStringSubmatch(e.Name()); m != nil {
			c.ArchivedOn, c.ID = m[1], m[2]
			c.ArchivedAt, _ = ParseDate(m[1])
		}
		ws.Archived = append(ws.Archived, c)
	}
	sort.SliceStable(ws.Archived, func(i, j int) bool {
		a, b := ws.Archived[i], ws.Archived[j]
		if a.ArchivedOn != b.ArchivedOn {
			return a.ArchivedOn > b.ArchivedOn
		}
		return a.ID < b.ID
	})

	ws.Specs = loadSpecs(filepath.Join(ws.Dir, "specs"))
	pending := map[string][]*Change{}
	for _, c := range ws.Changes {
		for _, d := range c.Deltas {
			pending[d.Capability] = append(pending[d.Capability], c)
		}
	}
	history := map[string][]*Change{}
	for _, c := range ws.Archived { // already newest first
		for _, d := range c.Deltas {
			history[d.Capability] = append(history[d.Capability], c)
		}
	}
	for _, s := range ws.Specs {
		s.PendingBy = pending[s.ID]
		for _, c := range s.PendingBy {
			s.Pending = append(s.Pending, c.ID)
		}
		s.History = history[s.ID]
	}
	for _, c := range append(append([]*Change{}, ws.Changes...), ws.Archived...) {
		for _, w := range c.Warnings {
			ws.Warnings = append(ws.Warnings, c.ID+": "+w)
		}
	}
	return ws, nil
}

func readConfig(ws *Workspace) Config {
	var cfg Config
	for _, name := range []string{"config.yaml", "config.yml"} {
		p := filepath.Join(ws.Dir, name)
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		cfg.Path = p
		var raw map[string]any
		if err := yaml.Unmarshal(data, &raw); err != nil {
			ws.Warnings = append(ws.Warnings, fmt.Sprintf("%s: %v", name, err))
			return cfg
		}
		cfg.Schema = str(raw["schema"])
		cfg.Context = str(raw["context"])
		switch s := raw["store"].(type) {
		case string:
			cfg.Store = s
		case map[string]any:
			cfg.Store = str(s["id"])
		}
		return cfg
	}
	return cfg
}

func projectFiles(dir string) []string {
	var out []string
	for _, e := range readDirSorted(dir) {
		if e.Type().IsRegular() && !strings.HasPrefix(e.Name(), ".") {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

type foundChange struct{ dir, id string }

// findChanges lists change directories under dir, descending into namespace
// folders (directories that are not changes but contain changes).
func findChanges(dir, prefix string, depth int) []foundChange {
	var out []foundChange
	for _, e := range readDirSorted(dir) {
		name := e.Name()
		if !e.IsDir() || strings.HasPrefix(name, ".") || (depth == 0 && name == "archive") {
			continue
		}
		p := filepath.Join(dir, name)
		if isChangeDir(p) {
			out = append(out, foundChange{p, prefix + name})
		} else if depth < maxNamespaceDepth {
			out = append(out, findChanges(p, prefix+name+"/", depth+1)...)
		}
	}
	return out
}

func isChangeDir(dir string) bool {
	if isFile(filepath.Join(dir, ".openspec.yaml")) || isDir(filepath.Join(dir, "specs")) {
		return true
	}
	for _, e := range readDirSorted(dir) {
		if e.Type().IsRegular() && strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			return true
		}
	}
	return false
}

func readMeta(dir string) (ChangeMeta, error) {
	var m ChangeMeta
	data, err := os.ReadFile(filepath.Join(dir, ".openspec.yaml"))
	if err != nil {
		if os.IsNotExist(err) {
			return m, nil
		}
		return m, err
	}
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return m, fmt.Errorf(".openspec.yaml: %w", err)
	}
	m.Schema = str(raw["schema"])
	m.Preset = str(raw["preset"])
	m.Created = str(raw["created"])
	m.Goal = str(raw["goal"])
	m.SkipSpecs = raw["skip_specs"] == true
	m.RetireCapabilities = raw["retire_capabilities"] == true
	return m, nil
}

func loadChange(ws *Workspace, r *schemaResolver, dir, id string, archived bool) *Change {
	c := &Change{ID: id, Dir: dir, Archived: archived}
	meta, err := readMeta(dir)
	if err != nil {
		c.Warnings = append(c.Warnings, err.Error())
	}
	c.Meta = meta
	c.Created, _ = ParseDate(meta.Created)

	files, newest := walkFiles(dir)
	c.Modified = newest
	if c.Modified.IsZero() {
		if fi, err := os.Stat(dir); err == nil {
			c.Modified = fi.ModTime()
		}
	}

	c.SchemaName = firstNonEmpty(meta.Schema, ws.Config.Schema, DefaultSchema)
	if meta.Schema == "" && meta.Preset != "" && ws.Config.Schema == "" {
		c.Warnings = append(c.Warnings, fmt.Sprintf("preset %q is not resolved; using %s", meta.Preset, DefaultSchema))
	}
	schema, err := r.resolve(c.SchemaName)
	if err != nil {
		c.Warnings = append(c.Warnings, err.Error())
	}
	c.Schema = schema

	claimed := map[string]bool{}
	if schema != nil {
		for _, sa := range schema.Artifacts {
			a := &Artifact{ID: sa.ID, Generates: sa.Generates, Description: sa.Description, Requires: sa.Requires}
			a.Files = matchOutputs(dir, sa.Generates, files)
			for _, f := range a.Files {
				claimed[f] = true
			}
			if meta.SkipSpecs && strings.HasPrefix(sa.Generates, "specs/") {
				a.State = Skipped
			} else if len(a.Files) > 0 {
				a.State = Done
			}
			c.Artifacts = append(c.Artifacts, a)
		}
		resolveStates(c.Artifacts)
		if t := schema.TrackedArtifact(); t != nil {
			c.TaskFiles = matchOutputs(dir, t.Generates, files)
		}
	}
	if len(c.TaskFiles) == 0 && isFile(filepath.Join(dir, "tasks.md")) {
		c.TaskFiles = []string{filepath.Join(dir, "tasks.md")}
	}
	for _, f := range c.TaskFiles {
		if data, err := os.ReadFile(f); err == nil {
			p := countTasks(string(data))
			c.Tasks.Done += p.Done
			c.Tasks.Total += p.Total
		}
	}

	for _, rel := range files {
		abs := filepath.Join(dir, filepath.FromSlash(rel))
		if strings.HasPrefix(rel, "specs/") && strings.HasSuffix(rel, ".md") {
			c.Deltas = append(c.Deltas, loadDelta(abs, rel))
			claimed[abs] = true
			continue
		}
		if !claimed[abs] {
			c.Extra = append(c.Extra, abs)
		}
	}
	return c
}

// resolveStates marks each artifact that is not done as ready or blocked.
func resolveStates(arts []*Artifact) {
	byID := map[string]*Artifact{}
	for _, a := range arts {
		byID[a.ID] = a
	}
	for _, a := range arts {
		if a.State.Satisfied() {
			continue
		}
		a.Missing = nil
		for _, req := range a.Requires {
			if dep, ok := byID[req]; !ok || !dep.State.Satisfied() {
				a.Missing = append(a.Missing, req)
			}
		}
		if len(a.Missing) == 0 {
			a.State = Ready
		} else {
			a.State = Blocked
		}
	}
}

// matchOutputs returns the files of a change matching an artifact's
// generates path or glob. A plain path must name a regular file.
func matchOutputs(dir, generates string, files []string) []string {
	if generates == "" {
		return nil
	}
	if !hasGlobMeta(generates) {
		p := filepath.Join(dir, filepath.FromSlash(generates))
		if isFile(p) {
			return []string{p}
		}
		return nil
	}
	var out []string
	for _, rel := range files {
		if matchGlob(generates, rel) {
			out = append(out, filepath.Join(dir, filepath.FromSlash(rel)))
		}
	}
	return out
}

// walkFiles lists the files under dir as sorted slash paths, skipping files
// and directories whose names start with a dot, and returns the newest
// modification time of any file, dot files included.
func walkFiles(dir string) ([]string, time.Time) {
	var files []string
	var newest time.Time
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if p == dir {
			return nil
		}
		hidden := strings.HasPrefix(d.Name(), ".")
		if d.IsDir() {
			if hidden {
				return filepath.SkipDir
			}
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().After(newest) {
			newest = info.ModTime()
		}
		if !hidden && (d.Type().IsRegular() || d.Type()&fs.ModeSymlink != 0 && isFile(p)) {
			rel, _ := filepath.Rel(dir, p)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(files)
	return files, newest
}

func loadDelta(abs, rel string) *Delta {
	capability := strings.TrimPrefix(rel, "specs/")
	if path.Base(capability) == "spec.md" {
		capability = strings.TrimSuffix(capability, "/spec.md")
	} else {
		capability = strings.TrimSuffix(capability, ".md")
	}
	d := &Delta{Capability: capability, Path: abs}
	if data, err := os.ReadFile(abs); err == nil {
		d.Added, d.Modified, d.Removed, d.Renamed = parseDelta(string(data))
	}
	return d
}

// loadSpecs discovers main specs (utils/spec-discovery.ts): every spec.md in
// a subdirectory of specs/, id = relative directory path joined with "/".
func loadSpecs(specsDir string) []*Spec {
	var specs []*Spec
	_ = filepath.WalkDir(specsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != specsDir && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() != "spec.md" || filepath.Dir(p) == specsDir {
			return nil
		}
		rel, _ := filepath.Rel(specsDir, filepath.Dir(p))
		s := &Spec{ID: filepath.ToSlash(rel), Path: p}
		if data, err := os.ReadFile(p); err == nil {
			s.Requirements, s.Scenarios, s.Purpose = parseSpec(string(data))
		}
		if info, err := os.Stat(p); err == nil {
			s.Modified = info.ModTime()
		}
		for _, e := range readDirSorted(filepath.Dir(p)) {
			n := e.Name()
			if e.Type().IsRegular() && n != "spec.md" && !strings.HasPrefix(n, ".") && strings.HasSuffix(strings.ToLower(n), ".md") {
				s.Extra = append(s.Extra, filepath.Join(filepath.Dir(p), n))
			}
		}
		specs = append(specs, s)
		return nil
	})
	sort.Slice(specs, func(i, j int) bool { return specs[i].ID < specs[j].ID })
	return specs
}

func readDirSorted(dir string) []os.DirEntry {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	return entries // os.ReadDir sorts by name
}

func str(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case time.Time:
		return t.Format("2006-01-02")
	default:
		return fmt.Sprint(t)
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
