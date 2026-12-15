# Spec Delta

## MODIFIED Requirements

### Requirement: Sectioned list
The list SHALL start with an Overview row, selected when the browser opens, followed by the sections
Changes, Specs, Archive and Project, in that order, each under a header with its item count; Project
lists the project files. Archive and Project SHALL start collapsed. Enter or Space on a header SHALL
collapse or expand that section.

#### Scenario: Expanding the archive
- **WHEN** the cursor is on the collapsed `Archive 7` header and the user presses Enter
- **THEN** the 7 archived changes appear under it

#### Scenario: Opening on the overview
- **WHEN** the browser opens on a project
- **THEN** the Overview row is selected and the detail pane shows the overview

### Requirement: Artifact tabs
The detail pane for a change SHALL show one tab per schema artifact in schema order, followed by any
other file of the change. The tab of an artifact that generates delta specs SHALL be named Specs and
SHALL stack every delta of the change, each under a topic header naming its capability and how many
requirements it adds, modifies, removes and renames, leaving out the counts that are zero. Each artifact tab SHALL show its status. Selecting a tab whose
artifact has no file SHALL show a note saying it is not written yet.

#### Scenario: A change with two deltas
- **WHEN** a `spec-driven` change has proposal, design, tasks and deltas for `a` and `b`
- **THEN** the tabs read Proposal, Specs, Design, Tasks, and the Specs tab shows delta `a` then delta `b`, each under its topic header

### Requirement: Detail header
Above the tabs, a change SHALL show its id, status, a task progress bar, its lifecycle, its modified
date and its schema; a spec SHALL show its id, requirement and scenario counts, its purpose and the
active changes that touch it. An active change with a created date SHALL read `Active for <N> days ·
since <date>`, an archived one with both dates `Lifecycle <N> days · <created> → <archived>`, with
`<1 day` for a span of zero days.

#### Scenario: A spec with a pending change
- **WHEN** the selected spec `data-export` is touched by active change `add-export`
- **THEN** the header shows `Pending: add-export`

#### Scenario: An active change
- **WHEN** an active change was created on 2026-12-09 and today is 2026-12-14
- **THEN** its header reads `Active for 5 days · since 2026-12-09`

#### Scenario: A same-day archive
- **WHEN** an archived change was created and archived on 2026-11-03
- **THEN** its header reads `Lifecycle <1 day · 2026-11-03 → 2026-11-03`

### Requirement: Keyboard navigation
The browser SHALL support: up/down or `k`/`j` to move, `g`/`G` to jump to the first or last row,
Tab to switch focus between panes, Enter to open the selected item's detail, Esc to return to the
list, left/right or `h`/`l` to change tab, `1`–`9` to pick a tab, PgUp/PgDn and Ctrl+U/Ctrl+D to
scroll the document from either pane, `z` to cycle the fold mode of spec-shaped documents, Ctrl+K to
search, `?` for full help and `q` or Ctrl+C to quit.

#### Scenario: Keeping the tab while browsing
- **WHEN** the Tasks tab is shown and the user moves to another change that has tasks
- **THEN** the Tasks tab stays selected

#### Scenario: Cycling the fold mode
- **WHEN** a spec is shown in outline and the user presses `z` twice
- **THEN** the spec shows all open, then all folded, and the footer names the mode each time

## ADDED Requirements

### Requirement: Spec history tab
A spec's detail pane SHALL have a History tab after its documents, listing the active changes and then
the archived changes, newest first, that carry a delta for the spec, each with its archive date or
`active` and the non-zero added, modified, removed and renamed counts of its delta. A spec no change touched SHALL
say so.

#### Scenario: A spec changed twice
- **WHEN** spec `data-export` has a delta in active change `add-export` and in archived change `2026-11-03-csv`
- **THEN** its History tab lists `add-export` as active, then `csv` dated 2026-11-03
