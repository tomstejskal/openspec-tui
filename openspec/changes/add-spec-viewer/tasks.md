# Tasks

## 1. Setup

- [x] 1.1 Add the dependencies (bubbletea, bubbles, lipgloss, glamour v2, fsnotify, go.yaml.in/yaml/v3) and the `internal/openspec`, `internal/ui` and `testdata/` layout; verify `go build ./...` succeeds.
- [x] 1.2 Add a `Makefile` (build, test, vet, run, install) and a `.gitignore` for the binary; verify `make build` produces `./openspec-tui`.

## 2. Workspace loading

- [x] 2.1 Implement root resolution from a start path (nearest ancestor with a qualifying `openspec/`, the `openspec/` dir itself resolving to its parent, an error naming the start path); verify with tests over a temporary tree for each scenario of *Root resolution*.
- [x] 2.2 Build the fixture `testdata/project/openspec` (nested spec, hidden spec dir, root-level spec.md, plain change, namespaced change, dated archive entries, a project-local schema, a `skip_specs` change, a change with an unknown schema, a non-Markdown extra file); verify it is read without error by a smoke test.
- [x] 2.3 Discover main specs recursively with ids joined by `/`, skipping dot dirs and a root-level `spec.md`, ordered by id; verify with fixture tests for *Main specs are discovered recursively*.
- [x] 2.4 Discover active changes, namespaces (`<ns>/<name>`) and archived changes with date prefixes, ordered as specified; verify with fixture tests for *Active changes and namespaces* and *Archived changes*.
- [x] 2.5 Read `.openspec.yaml` and `config.yaml`, resolve each change's schema (project dir, user data dir, embedded `spec-driven`), and record a warning for an unknown schema; verify with fixture tests for *Workflow schema resolution*.
- [x] 2.6 Compute artifact status (done / ready / blocked / skipped) with `**`-aware glob matching of `generates`; verify with tests for *Artifact status*, including glob matching of `specs/**/*.md`.
- [x] 2.7 Count tasks with the OpenSpec task pattern in the tracked file (`apply.tracks`, artifact `tasks`, fallback `tasks.md`) and derive the status; verify with table tests covering every marker in *Task progress*, numbered bullets and `[x](link)`.
- [x] 2.8 Summarise deltas per section (ADDED / MODIFIED / REMOVED / RENAMED, fenced headings ignored) and main specs (requirements, scenarios, purpose, pending changes), and compute modification times; verify with tests for *Delta summaries*, *Spec summaries* and *Modification time*.

## 3. Command line

- [x] 3.1 Implement `main.go`: optional path argument, `--list`, `--no-watch`, `--version`, `--help`, exit codes 0 / 1 / 2; verify by running each scenario of the *cli* spec from the shell and checking the output and `$?`.
- [x] 3.2 Write `README.md` with installation, usage, key bindings and the supported OpenSpec format; verify every command in it runs as written.

## 4. Browser

- [x] 4.1 Build the two-pane layout with title line, focus-coloured borders and footer, sizing on window resize; verify with a model test that renders an 80×24 and a 160×50 frame and checks the title counts and that no line exceeds the width.
- [x] 4.2 Build the sectioned list (headers with counts, collapsed Archive, collapse/expand, row summaries with colours and ellipsis); verify with model tests for *Sectioned list* and *Row summaries*.
- [x] 4.3 Build the detail pane: header per item kind, artifact tabs in schema order with status, extra files, "not written yet" note, scrolling tab-bar when tabs overflow; verify with model tests for *Artifact tabs* and *Detail header*.
- [x] 4.4 Render documents with glamour (light/dark from the terminal background, wrap to width, non-Markdown as a code block) with the render cache; verify with a test that a resize re-wraps and a second render of an unchanged file hits the cache.
- [x] 4.5 Wire keyboard navigation, tab keeping by title, help toggle and mouse wheel/click; verify with model tests for *Keyboard navigation* and *Mouse*.
- [x] 4.6 Implement the `/` filter with live narrowing, expanded sections, Enter to keep and Esc to clear; verify with model tests for *Filtering*.

## 5. Live refresh

- [x] 5.1 Implement the recursive, debounced fsnotify watcher that adds new directories; verify with a test that a burst of writes yields one signal and that a file written in a newly created directory yields a further signal.
- [x] 5.2 Reload on watcher signals and on `r`, keeping selection, tab and scroll position, and moving to a neighbour when the item is gone; verify with model tests for *Reload keeps the place* and *Manual reload*.
- [x] 5.3 Open the shown tab's file in `$VISUAL` / `$EDITOR` / `vi` through `tea.ExecProcess` and reload after it exits, with a footer note when there is no file; verify with a model test using a stub editor command for *Open in editor*.

## 6. Integration

- [x] 6.1 `go vet ./...` and `go test ./...` pass.
- [x] 6.2 `openspec-tui --list` on two existing OpenSpec projects and this repository reports the same changes, task counts and specs as `openspec list --json` and `openspec list --specs --json`.
- [x] 6.3 The browser starts in a pseudo-terminal on an existing OpenSpec project, renders the first frame without error and quits on `q`.

## Workflow follow-up

- Review the specs and the running viewer, then archive the change with `openspec archive add-spec-viewer` so the four capabilities become main specs.
