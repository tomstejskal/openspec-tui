# Design

## Context

A new repository with no code yet. Existing OpenSpec projects on this machine show what the viewer
must read (flat specs, archives, `.openspec.yaml` per change, extra non-Markdown files in a change). The format rules come from OpenSpec v2.4.1's source
(`utils/task-progress.ts`, `utils/spec-discovery.ts`, `core/list.ts`, `core/artifact-graph/*`,
`parsers/requirement-blocks.ts`, `core/root-selection.ts`); the CLI installed here is 1.16.0, so
the viewer cannot shell out to it for the latest behaviour.

## Goals / Non-Goals

**Goals:**
- Read the folder directly, with no Node.js or openspec CLI at run time.
- Stay responsive on folders with hundreds of files.

**Non-Goals:**
- Writing anything: no archiving, validation, task ticking or spec merging.
- Stores, worksets and `references:`: a store's checkout is an ordinary OpenSpec root and can be
  opened by path; resolving store ids through the user's registry is left out.
- Full validation of requirement text (lengths, SHALL wording, WHEN/THEN steps).

## Decisions

**Package layout.** `internal/openspec` holds the model and the readers and knows nothing of the
terminal; `internal/ui` holds the Bubble Tea program; `main.go` parses flags and wires them. The
model is testable on fixture folders under `testdata/`. *Alternative:* one package, rejected
because the format rules are the part most worth testing and they need no terminal.

**Parse files directly instead of `openspec … --json`.** The installed CLI is older than the
format we target, it needs Node.js or a 90 MB binary, and spawning it per reload is slow. The
rules we need are a handful of regexes and directory walks.

**Built-in `spec-driven` schema embedded with `go:embed`.** The artifact list, `requires` edges and
`apply.tracks` come from schema YAML, parsed with `go.yaml.in/yaml/v3` (the maintained successor of `gopkg.in/yaml.v3`); the default schema ships in
the binary so a project without a schemas folder still gets statuses. Lookup order follows
`artifact-graph/resolver.ts`: project `openspec/schemas/<name>/`, then
`$XDG_DATA_HOME/openspec/schemas/<name>/` (default `~/.local/share/openspec/schemas/`), then
built-in.

**Glob matching for `generates`.** Patterns such as `specs/**/*.md` are matched with a small
`**`-aware matcher over a walk of the change directory, which avoids another dependency.
`path.Match` handles single segments.

**Task pattern.** The OpenSpec regex
`^\s*(?:[-*+]|\d{1,9}[.)])\s*\[(?:\s*([^\]\s]?)\s*\](?![([])|\s+\])\s*(.*)` uses a negative
lookahead that Go's RE2 lacks. It is implemented as a regex without the lookahead plus a check of the
character after the match. As in the CLI, lines inside code fences count.

**A custom list instead of `bubbles/list`.** The list needs section headers, collapse, per-row
right-aligned summaries and filtering that keeps headers; `bubbles/list`'s delegate model makes
headers awkward. The custom list is a slice of rows with a cursor and an offset. `bubbles/viewport`,
`textinput`, `help` and `key` are used as they are.

**Rendering with glamour, cached.** Rendered output is cached by path, size, modification time,
width and light/dark style, so moving through the list re-renders only what changed. The style
follows the terminal background reported to Bubble Tea, dark by default.

**Watching with fsnotify.** fsnotify is not recursive: every directory under `openspec/` is added at
start and each directory created later is added on its Create event. Events are debounced (200 ms)
in the watcher goroutine, which sends one signal on a channel of size 1; a Bubble Tea command waits on
the channel and is issued again after each reload.

**Keeping the place on reload.** Rows are keyed by kind and id; after a reload the cursor goes to the
row with the same key, else the same index clamped. The tab is kept by title, and the viewport
offset is kept when the same file is still shown.

## Risks / Trade-offs

- [The format moves on after v2.4.1] → All format rules sit in `internal/openspec` with fixture
  tests, so a change in OpenSpec means one place to update.
- [Very large folders and many watched directories] → Watch only `openspec/`, and debounce reloads.
  A failed watcher add is ignored, and `r` still reloads.
- [glamour styles look different across terminals] → Only the standard light and dark styles are used.
- [Terminals that do not answer the background colour query] → Dark style stays the default.
