package openspec

import (
	"embed"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"go.yaml.in/yaml/v3"
)

//go:embed schemas
var builtinSchemas embed.FS

// DefaultSchema is used when neither the change nor config.yaml names one.
const DefaultSchema = "spec-driven"

// Schema is a workflow schema (schema.yaml).
type Schema struct {
	Name        string           `yaml:"name"`
	Description string           `yaml:"description"`
	Artifacts   []SchemaArtifact `yaml:"artifacts"`
	Apply       *SchemaApply     `yaml:"apply"`

	Source string `yaml:"-"` // "project", "user" or "built-in"
	Path   string `yaml:"-"`
}

// SchemaArtifact is one artifact definition.
type SchemaArtifact struct {
	ID          string   `yaml:"id"`
	Generates   string   `yaml:"generates"`
	Description string   `yaml:"description"`
	Template    string   `yaml:"template"`
	Requires    []string `yaml:"requires"`
}

// SchemaApply is the schema's apply block.
type SchemaApply struct {
	Requires []string `yaml:"requires"`
	Tracks   string   `yaml:"tracks"`
}

// TrackedArtifact returns the artifact whose file holds the tasks: the one
// generating apply.tracks, else the one with id "tasks".
func (s *Schema) TrackedArtifact() *SchemaArtifact {
	if s.Apply != nil && s.Apply.Tracks != "" {
		for i := range s.Artifacts {
			if s.Artifacts[i].Generates == s.Apply.Tracks {
				return &s.Artifacts[i]
			}
		}
	}
	for i := range s.Artifacts {
		if s.Artifacts[i].ID == "tasks" {
			return &s.Artifacts[i]
		}
	}
	return nil
}

func parseSchema(data []byte) (*Schema, error) {
	var s Schema
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if len(s.Artifacts) == 0 {
		return nil, fmt.Errorf("schema defines no artifacts")
	}
	return &s, nil
}

// userDataDir is OpenSpec's global data directory (getGlobalDataDir).
func userDataDir() string {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "openspec")
	}
	if runtime.GOOS == "windows" {
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "openspec")
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "openspec")
}

// schemaResolver looks schemas up in the order of artifact-graph/resolver.ts:
// the project's openspec/schemas, the user data dir, then built-in schemas.
type schemaResolver struct {
	openspecDir string
	userDir     string
	cache       map[string]*Schema
	errs        map[string]error
}

func newSchemaResolver(openspecDir string) *schemaResolver {
	return &schemaResolver{
		openspecDir: openspecDir,
		userDir:     userDataDir(),
		cache:       map[string]*Schema{},
		errs:        map[string]error{},
	}
}

func (r *schemaResolver) resolve(name string) (*Schema, error) {
	if s, ok := r.cache[name]; ok {
		return s, nil
	}
	if err, ok := r.errs[name]; ok {
		return nil, err
	}
	s, err := r.load(name)
	if err != nil {
		r.errs[name] = err
		return nil, err
	}
	r.cache[name] = s
	return s, nil
}

func (r *schemaResolver) load(name string) (*Schema, error) {
	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return nil, fmt.Errorf("invalid schema name %q", name)
	}
	type candidate struct{ source, file string }
	cands := []candidate{{"project", filepath.Join(r.openspecDir, "schemas", name, "schema.yaml")}}
	if r.userDir != "" {
		cands = append(cands, candidate{"user", filepath.Join(r.userDir, "schemas", name, "schema.yaml")})
	}
	for _, c := range cands {
		data, err := os.ReadFile(c.file)
		if err != nil {
			continue
		}
		s, err := parseSchema(data)
		if err != nil {
			return nil, fmt.Errorf("schema %q (%s): %w", name, c.file, err)
		}
		s.Source, s.Path = c.source, c.file
		if s.Name == "" {
			s.Name = name
		}
		return s, nil
	}
	data, err := builtinSchemas.ReadFile(path.Join("schemas", name, "schema.yaml"))
	if err != nil {
		return nil, fmt.Errorf("schema %q not found", name)
	}
	s, err := parseSchema(data)
	if err != nil {
		return nil, fmt.Errorf("built-in schema %q: %w", name, err)
	}
	s.Source, s.Path = "built-in", ""
	return s, nil
}
