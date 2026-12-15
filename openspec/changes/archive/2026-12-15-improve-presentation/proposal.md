# Proposal

## Why

The viewer shows OpenSpec files as they are written: every document is plain rendered Markdown, a
change's deltas are scattered over one tab each, and a spec opens as a wall of scenarios. Nothing shows
the state of the project as a whole, what a modified requirement actually changes, or how far a
change's tasks have got. An OpenSpec repository reads better with an overview first, specs as
outlines, a change's deltas stacked under their topic, modified requirements compared against the
spec they change, and tasks shown as progress. This change presents a repository that way.

## What Changes

- **Overview**: a first list row that opens a dashboard: counts of specs, active and archived changes,
  overall task completion, average archived lifecycle, stale active changes, the active changes with
  their progress, and the most recently archived changes.
- **Specs read as outlines**: main specs and delta specs render with requirements open and scenarios
  folded to one line each; a key cycles outline / all open / all closed. Requirement and scenario
  headings drop their `Requirement:` / `Scenario:` keyword, the `##` grouping headings become quiet
  labels, and BDD and normative keywords (WHEN, THEN, SHALL, ADDED, …) are coloured by meaning.
- **One Specs tab per change**: a change's delta specs are stacked in a single tab, each under a
  prominent topic header with its operation counts, instead of one tab per delta.
- **Modified requirements are compared**: in an active change, each requirement under
  `## MODIFIED Requirements` is compared with the current main spec and marked `changed`,
  `same as current spec`, `renamed only` or `not in current spec`; its scenarios are marked `new` or
  `changed`, and dropped scenarios are listed with OpenSpec's archive warning.
- **Tasks as progress**: the Tasks tab opens with a progress bar, each `##` group shows its own count,
  done tasks show a green check and muted, crossed-out text, open tasks an empty circle.
- **Lifecycle**: a change shows `Active for N days · since <date>` or `Lifecycle N days · <created> →
  <archived>`.
- **Spec history**: a spec gets a History tab listing the active and archived changes that carry a
  delta for it, newest first.
- **Full-text search**: `ctrl+k` searches the text of every spec and change file and jumps to the
  matching document.
- Out of scope, because they do not translate to a terminal or need more than reading the folder: a
  graph of specs and changes, a timeline chart, schema diagrams, Mermaid drawing, aggregation over git
  worktrees and dates taken from git.

## Capabilities

### New Capabilities

- `overview-dashboard`: the overview of a project shown before any item is opened.
- `spec-rendering`: how spec-shaped documents are typeset, folded and keyword-highlighted.
- `requirement-comparison`: comparing a change's modified requirements with the current main spec.
- `task-view`: how a change's tracked task file is presented.
- `full-text-search`: searching the text of specs and change files.

### Modified Capabilities

- `tui-browser`: the list gains the Overview row; a change's deltas share one Specs tab; a spec gains a
  History tab; the change header leads with its lifecycle; new keys for folding and search.
- `workspace-loading`: changes carry their created and archived dates and lifecycle; specs carry the
  archived changes that touched them.

## Impact

- `internal/openspec`: lifecycle dates, spec history, requirement-block parsing for the comparison,
  and the search corpus.
- `internal/ui`: overview view, spec-shaped Markdown transformation before rendering and keyword
  colouring after it, the tasks view, the stacked Specs tab, the search mode, new keys.
- No new dependencies. The `tui-browser` and `workspace-loading` deltas modify the requirements that
  `add-spec-viewer` introduces, so that change is archived first.
