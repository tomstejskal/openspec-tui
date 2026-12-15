# Spec Delta

## Purpose

The full-screen terminal browser over a loaded OpenSpec project: a list of changes, specs and
archived changes beside a detail pane that renders the selected item's documents.

## ADDED Requirements

### Requirement: Two-pane layout
The browser SHALL show a title line with the project path and counts, a list pane on the left, a
detail pane on the right and a one-line footer with key hints. The pane with keyboard focus SHALL be
marked by its border colour.

#### Scenario: Opening a project
- **WHEN** the browser opens on a project with 2 active changes, 7 specs and 7 archived changes
- **THEN** the title line reads the project path and `2 changes · 7 specs · 7 archived`, and the list has focus

### Requirement: Sectioned list
The list SHALL show the sections Changes, Specs, Archive and Project, in that order, each under a
header with its item count; Project lists the project files. Archive and Project SHALL start
collapsed. Enter or Space on a header SHALL collapse or expand that section.

#### Scenario: Expanding the archive
- **WHEN** the cursor is on the collapsed `Archive 7` header and the user presses Enter
- **THEN** the 7 archived changes appear under it

### Requirement: Row summaries
A change row SHALL show its id and its task progress `done/total`, marked complete, in progress or
without tasks by colour. A spec row SHALL show its requirement count. An archived row SHALL show its
archive date. A row too long for the pane SHALL be cut with an ellipsis.

#### Scenario: A finished change
- **WHEN** a change has 11 of 11 tasks done
- **THEN** its row shows `11/11` in the complete colour

### Requirement: Artifact tabs
The detail pane for a change SHALL show one tab per schema artifact in schema order, a delta artifact
expanding to one tab per delta file named after its capability, followed by any other Markdown file
of the change. Each artifact tab SHALL show its status. Selecting a tab whose artifact has no file
SHALL show a note saying it is not written yet.

#### Scenario: A change with two deltas
- **WHEN** a `spec-driven` change has proposal, design, tasks and deltas for `a` and `b`
- **THEN** the tabs read Proposal, Δ a, Δ b, Design, Tasks

### Requirement: Detail header
Above the tabs, a change SHALL show its id, status, a task progress bar, its created and modified
dates and its schema; a spec SHALL show its id, requirement and scenario counts, its purpose and the
active changes that touch it.

#### Scenario: A spec with a pending change
- **WHEN** the selected spec `data-export` is touched by active change `add-export`
- **THEN** the header shows `Pending: add-export`

### Requirement: Rendered Markdown
Documents SHALL be rendered as formatted terminal Markdown wrapped to the pane width, in a light or
dark style that follows the terminal background. A non-Markdown file SHALL be shown as a code block.
The tab content SHALL scroll.

#### Scenario: Resizing the terminal
- **WHEN** the terminal is narrowed
- **THEN** the shown document is wrapped again to the new pane width

### Requirement: Keyboard navigation
The browser SHALL support: up/down or `k`/`j` to move, `g`/`G` to jump to the first or last row,
Tab to switch focus between panes, Enter to open the selected item's detail, Esc to return to the
list, left/right or `h`/`l` to change tab, `1`–`9` to pick a tab, PgUp/PgDn and Ctrl+U/Ctrl+D to
scroll the document from either pane, `?` for full help and `q` or Ctrl+C to quit.

#### Scenario: Keeping the tab while browsing
- **WHEN** the Tasks tab is shown and the user moves to another change that has tasks
- **THEN** the Tasks tab stays selected

### Requirement: Mouse
The mouse wheel SHALL scroll the list or the document under the pointer, and a click on a list row
SHALL select it.

#### Scenario: Wheel over the document
- **WHEN** the user turns the wheel down over the detail pane
- **THEN** the document scrolls down and the list selection does not change

### Requirement: Filtering
Pressing `/` SHALL open a filter input. While it holds text, the list SHALL show only items whose id
contains it, ignoring case, with every section expanded. Enter SHALL keep the filter and return to
the list; Esc SHALL clear it.

#### Scenario: Filtering by a word
- **WHEN** the user types `/export` and Enter
- **THEN** only items whose id contains `export` are listed, in every section
