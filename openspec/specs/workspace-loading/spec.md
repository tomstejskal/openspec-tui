# workspace-loading Specification

## Purpose

Reads an OpenSpec project folder from disk by the rules of the latest OpenSpec release, so that
the viewer shows the same changes, specs, progress and status the openspec CLI would report.

## Requirements

### Requirement: Root resolution
The viewer SHALL resolve the OpenSpec root from a start path by taking the nearest directory, the
start path or one of its ancestors, that contains an `openspec/` directory holding a `specs/` or
`changes/` directory or a `config.yaml`. A start path that is itself such an `openspec/` directory
SHALL resolve to its parent.

#### Scenario: Started inside a project
- **WHEN** the viewer starts in `/work/app/src/ui` and `/work/app/openspec/changes/` exists
- **THEN** the root is `/work/app`

#### Scenario: Started on the openspec folder
- **WHEN** the viewer is given `/work/app/openspec` as its path
- **THEN** the root is `/work/app`

#### Scenario: No project
- **WHEN** no directory from the start path up to the filesystem root contains a qualifying `openspec/`
- **THEN** loading fails with an error that names the start path

### Requirement: Main specs are discovered recursively
Every `spec.md` in a subdirectory of `openspec/specs/` SHALL be a main spec whose id is its
directory path relative to `specs/`, joined with `/`. Directories whose name starts with a dot
SHALL be skipped, and a `spec.md` directly in `specs/` SHALL be ignored. Specs SHALL be ordered by id.

#### Scenario: A nested capability
- **WHEN** `openspec/specs/identity/user-auth/spec.md` exists
- **THEN** a spec with id `identity/user-auth` is listed

#### Scenario: A hidden directory
- **WHEN** `openspec/specs/.drafts/x/spec.md` exists
- **THEN** no spec is listed for it

### Requirement: Active changes and namespaces
Each non-dot directory of `openspec/changes/` other than `archive` SHALL be an active change when
it holds a `.openspec.yaml`, a Markdown file or a `specs/` directory. A directory holding none of
these but containing such change directories SHALL be a namespace, and each nested change SHALL be
listed with the id `<namespace>/<name>`. Active changes SHALL be ordered by id.

#### Scenario: A plain change
- **WHEN** `openspec/changes/add-export/proposal.md` exists
- **THEN** an active change `add-export` is listed

#### Scenario: A namespaced change
- **WHEN** `openspec/changes/billing/` holds only the directory `add-vat/` with a `proposal.md`
- **THEN** an active change `billing/add-vat` is listed and `billing` is not listed as a change

### Requirement: Archived changes
Each non-dot directory of `openspec/changes/archive/` SHALL be an archived change. A name that
starts with a `YYYY-MM-DD-` prefix SHALL be shown as the remaining name with that date as its
archive date. Archived changes SHALL be ordered newest date first, then by name.

#### Scenario: A dated archive entry
- **WHEN** `openspec/changes/archive/2026-11-03-add-localization/` exists
- **THEN** an archived change `add-localization` dated 2026-11-03 is listed

### Requirement: Workflow schema resolution
A change's schema SHALL be the `schema` of its `.openspec.yaml`, else the `schema` of
`openspec/config.yaml`, else `spec-driven`. The schema definition SHALL be looked up in
`openspec/schemas/<name>/schema.yaml`, then the user's OpenSpec data directory, then the built-in
`spec-driven` definition.

#### Scenario: A project-local schema
- **WHEN** a change's `.openspec.yaml` names `schema: rfc` and `openspec/schemas/rfc/schema.yaml` exists
- **THEN** the change's artifacts are those that schema defines, in its order

#### Scenario: An unknown schema
- **WHEN** a change names a schema that no location defines
- **THEN** the change is still listed, its Markdown files are shown, and a warning names the missing schema

### Requirement: Artifact status
Each artifact of a change's schema SHALL be done when at least one file matches its `generates`
path or glob inside the change directory, ready when it is not done and every artifact it requires
is done, and blocked otherwise. When `.openspec.yaml` sets `skip_specs: true`, an artifact that
generates under `specs/` SHALL be shown as skipped and count as done for its dependants.

#### Scenario: Proposal written, nothing else
- **WHEN** a `spec-driven` change holds only `proposal.md`
- **THEN** proposal is done, specs and design are ready, and tasks is blocked

#### Scenario: Specs skipped
- **WHEN** a change sets `skip_specs: true` and holds `proposal.md` and `design.md`
- **THEN** specs is skipped and tasks is ready

### Requirement: Task progress
Task progress SHALL be counted in the file of the artifact whose `generates` equals the schema's
`apply.tracks`, or the artifact with id `tasks`, falling back to `tasks.md`. A task SHALL be a line
matching the OpenSpec task pattern (a `-`, `*`, `+` or `1.` / `1)` bullet followed by a `[ ]` box),
and it SHALL be done only when the box holds `x` or `X`, with any spacing.

#### Scenario: Mixed markers
- **WHEN** `tasks.md` holds `- [x] a`, `- [ X] b`, `- [ ] c`, `- [~] d` and `- plain`
- **THEN** progress is 2 of 4

#### Scenario: Status from progress
- **WHEN** a change has 0 tasks, 3 of 5, or 5 of 5
- **THEN** its status is no tasks, in progress, or complete respectively

### Requirement: Delta summaries
Each Markdown file under a change's `specs/` SHALL be a delta for the capability given by its
directory path. Its requirements SHALL be counted per `## ADDED`, `## MODIFIED`, `## REMOVED` and
`## RENAMED Requirements` section, matched case-insensitively, with headings inside code fences ignored.

#### Scenario: A delta with three operations
- **WHEN** a delta has two `### Requirement:` headings under ADDED, one under MODIFIED and one `FROM:`/`TO:` pair under RENAMED
- **THEN** its summary is 2 added, 1 modified, 0 removed, 1 renamed

### Requirement: Spec summaries
Each main spec SHALL report its requirement count (`### Requirement:` headings), its scenario count
(`#### Scenario:` headings), both outside code fences, and its purpose as the text of its
`## Purpose` section. Each main spec SHALL list the active changes that carry a delta for its id.

#### Scenario: A spec touched by a change
- **WHEN** change `add-export` has `specs/data-export/spec.md` and main spec `data-export` exists
- **THEN** the spec `data-export` lists `add-export` among its pending changes

### Requirement: Project files
Every regular file directly in `openspec/` whose name does not start with a dot SHALL be a project
file, such as `config.yaml` or a legacy `project.md` or `AGENTS.md`, ordered by name.

#### Scenario: A legacy project
- **WHEN** `openspec/` holds `project.md`, `AGENTS.md` and `.gitkeep`
- **THEN** the project files are `AGENTS.md` and `project.md`

### Requirement: Modification time
A change's modification time SHALL be the newest modification time of any file under its directory,
falling back to the directory's own.

#### Scenario: A recently edited task list
- **WHEN** `tasks.md` of a change was written after every other file in it
- **THEN** the change's modification time is that of `tasks.md`

### Requirement: Change lifecycle dates
A change's created date SHALL be the `created` date of its `.openspec.yaml` when it is a valid
`YYYY-MM-DD` date, and an archived change's archived date SHALL be the date prefix of its directory
name. A change's lifecycle SHALL be the number of calendar days from its created date to its archived
date, or to today for an active change, and SHALL be unknown without a created date.

#### Scenario: An archived change
- **WHEN** `changes/archive/2026-11-11-x/.openspec.yaml` has `created: 2026-11-08`
- **THEN** the change was created 2026-11-08, archived 2026-11-11, and its lifecycle is 3 days

#### Scenario: A malformed date
- **WHEN** a change's `.openspec.yaml` has `created: soon`
- **THEN** the change has no created date and its lifecycle is unknown

### Requirement: Spec history
Each main spec SHALL list, besides its pending active changes, the archived changes that carry a delta
for its id, newest archive date first.

#### Scenario: Two archived deltas
- **WHEN** archived changes `2026-10-01-a` and `2026-11-01-b` both have a delta for `data-export`
- **THEN** the spec `data-export` lists `b` then `a` in its history
