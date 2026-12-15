// Package openspec reads an OpenSpec project folder from disk, following the
// on-disk rules of OpenSpec v2.4.1. It never writes to the folder.
package openspec

import (
	"path/filepath"
	"time"
)

// Workspace is everything read from one OpenSpec root.
type Workspace struct {
	Root     string // project directory that contains openspec/
	Dir      string // the openspec/ directory
	Config   Config
	Changes  []*Change // active changes, ordered by id
	Archived []*Change // archived changes, newest first
	Specs    []*Spec   // main specs, ordered by id
	Files    []string  // project files directly in openspec/, absolute paths
	Warnings []string
}

// Config is the part of openspec/config.yaml the viewer uses.
type Config struct {
	Path    string
	Schema  string
	Context string
	Store   string
}

// ChangeStatus is derived from task progress, as `openspec list` does.
type ChangeStatus int

const (
	NoTasks ChangeStatus = iota
	InProgress
	Complete
)

func (s ChangeStatus) String() string {
	switch s {
	case InProgress:
		return "in progress"
	case Complete:
		return "complete"
	default:
		return "no tasks"
	}
}

// TaskProgress counts tracked tasks.
type TaskProgress struct {
	Done, Total int
}

// Status maps progress to the CLI's change status.
func (t TaskProgress) Status() ChangeStatus {
	switch {
	case t.Total == 0:
		return NoTasks
	case t.Done == t.Total:
		return Complete
	default:
		return InProgress
	}
}

// Change is an active or archived change directory.
type Change struct {
	ID         string // "add-export", or "billing/add-vat" inside a namespace
	Dir        string
	Archived   bool
	ArchivedOn string // YYYY-MM-DD for a dated archive entry
	Meta       ChangeMeta

	Created    time.Time // from .openspec.yaml created; zero when absent or invalid
	ArchivedAt time.Time // from the archive directory's date prefix; zero otherwise

	SchemaName string
	Schema     *Schema // nil when the schema could not be found
	Artifacts  []*Artifact
	Tasks      TaskProgress
	TaskFiles  []string
	Deltas     []*Delta
	Extra      []string // files that belong to no artifact, absolute paths
	Modified   time.Time
	Warnings   []string
}

// Status of the change from its tasks.
func (c *Change) Status() ChangeStatus { return c.Tasks.Status() }

// DirName is the change's directory name, with the date prefix of an
// archived change.
func (c *Change) DirName() string { return filepath.Base(c.Dir) }

// LifecycleDays is the number of calendar days from the created date to the
// archived date, or to today for an active change. ok is false without a
// created date, or for an archived change without an archive date.
func (c *Change) LifecycleDays(today time.Time) (days int, ok bool) {
	if c.Created.IsZero() {
		return 0, false
	}
	end := dateOf(today)
	if c.Archived {
		if c.ArchivedAt.IsZero() {
			return 0, false
		}
		end = c.ArchivedAt
	}
	return int(end.Sub(c.Created).Hours() / 24), true
}

// dateOf is t's calendar date as midnight UTC.
func dateOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// ParseDate parses a YYYY-MM-DD date as midnight UTC.
func ParseDate(s string) (time.Time, bool) {
	if len(s) != 10 {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", s)
	return t, err == nil
}

// DeltaFor returns the change's delta for a capability, or nil.
func (c *Change) DeltaFor(capability string) *Delta {
	for _, d := range c.Deltas {
		if d.Capability == capability {
			return d
		}
	}
	return nil
}

// ChangeMeta is the change's .openspec.yaml.
type ChangeMeta struct {
	Schema             string
	Preset             string
	Created            string
	Goal               string
	SkipSpecs          bool
	RetireCapabilities bool
}

// ArtifactState is the state `openspec status` reports for an artifact.
type ArtifactState int

const (
	Blocked ArtifactState = iota
	Ready
	Done
	Skipped
)

func (s ArtifactState) String() string {
	switch s {
	case Ready:
		return "ready"
	case Done:
		return "done"
	case Skipped:
		return "skipped"
	default:
		return "blocked"
	}
}

// Satisfied reports whether dependants may treat the artifact as present.
func (s ArtifactState) Satisfied() bool { return s == Done || s == Skipped }

// Artifact is one schema artifact of a change.
type Artifact struct {
	ID          string
	Generates   string
	Description string
	Requires    []string
	State       ArtifactState
	Files       []string // files matching Generates, absolute, sorted
	Missing     []string // requirements not yet satisfied
}

// IsGlob reports whether the artifact generates a set of files.
func (a *Artifact) IsGlob() bool { return hasGlobMeta(a.Generates) }

// Delta is one delta spec of a change.
type Delta struct {
	Capability string
	Path       string
	Added      int
	Modified   int
	Removed    int
	Renamed    int
}

// Spec is a main spec under openspec/specs/.
type Spec struct {
	ID           string
	Path         string
	Purpose      string
	Requirements int
	Scenarios    int
	Modified     time.Time
	Pending      []string  // ids of active changes with a delta for this spec
	PendingBy    []*Change // the same active changes
	History      []*Change // archived changes with a delta for this spec, newest first
	Extra        []string  // other Markdown files in the spec's directory
}
