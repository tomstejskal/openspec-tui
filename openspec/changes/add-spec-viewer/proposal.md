# Proposal

## Why

Reading an OpenSpec project means opening many small Markdown files by hand: a change's
proposal, design, tasks and one delta per capability, plus the main specs they will change.
`openspec view` gives only counts, and `openspec show` prints one item at a time. While an
agent writes or applies a change, there is no way to watch the whole project in one place.

## What Changes

- A new command, `openspec-tui [path]`, that finds the nearest OpenSpec root from the given
  path or the working directory and opens a full-screen terminal browser over it.
- A sectioned list of active changes, main specs and archived changes, each row with its
  summary: task progress for a change, requirement count for a spec, date for an archived change.
- A detail pane that shows the selected item's documents as tabs in the order its workflow
  schema defines, each artifact marked done, ready or blocked, rendered as formatted Markdown.
- Delta specs summarised by operation (added, modified, removed, renamed requirements), and a
  main spec shows which active changes carry a delta for it.
- Live refresh: the view reloads when files under `openspec/` change, keeping the selection.
- Filtering by name, keyboard and mouse navigation, and opening the shown file in `$EDITOR`.
- A non-interactive `--list` mode that prints the same summary as plain text.
- The folder is read using the OpenSpec v2.4.1 rules: nested capability paths, namespace folders
  under `changes/`, project-local schemas, `.openspec.yaml` metadata and the CLI's task-counting
  rule.

## Capabilities

### New Capabilities

- `workspace-loading`: finding the OpenSpec root and reading changes, specs, archive, schemas,
  artifact status, task progress and delta summaries from disk.
- `tui-browser`: the full-screen list and detail browser, its navigation, filtering and rendering.
- `live-refresh`: reloading the view when the folder changes, manual reload and opening a file in
  the editor.
- `cli`: the command's arguments, flags, plain-text listing and exit codes.

### Modified Capabilities

None.

## Impact

- New Go module `openspec-tui` with dependencies on Bubble Tea v2, bubbles v2, lipgloss v2,
  glamour v2 and fsnotify.
- No code outside this repository changes; the viewer only reads the folder it shows.
