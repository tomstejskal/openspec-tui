# full-text-search Specification

## Purpose

Finds text anywhere in a project's specs and changes and opens the document it is in, so a reader can
go from a word they remember to the requirement or task that holds it.

## Requirements

### Requirement: The searched documents
Search SHALL run over one document per main `spec.md` and one per Markdown, YAML or JSON file at the
root of every active and archived change, skipping names that start with a dot. A change's delta specs
SHALL NOT be searched, since the main spec holds the same text.

#### Scenario: A term only in a design
- **WHEN** the word `debounce` appears only in a change's `design.md`
- **THEN** searching `debounce` finds that change through its design document

### Requirement: Matching
A document SHALL match when the trimmed query occurs in its text, ignoring case, as a substring. A spec
SHALL also match by its id and a change by its id, each also with `-` and `_` runs read as spaces. An
empty or blank query SHALL find nothing. Matching SHALL NOT be fuzzy.

#### Scenario: A name with spaces
- **WHEN** the user searches `data export`
- **THEN** the spec `data-export` is found

### Requirement: One result per item
Each spec and change SHALL give at most one result, taken from the first of its documents whose text
contains the query, or from its first document when only its id matched. A result SHALL name the item,
whether it is a spec, an active change or an archived change, the file, and a one-line snippet around
the first occurrence.

#### Scenario: A term in two files of one change
- **WHEN** a query occurs in a change's `proposal.md` and `tasks.md`
- **THEN** the change is listed once, from `proposal.md`

### Requirement: Result order
Results SHALL list matching specs by id, then active changes by id, then archived changes by directory
name descending, so the newest archived change comes first.

#### Scenario: Mixed results
- **WHEN** a query matches spec `b`, archived changes `2026-11-01-x` and `2026-12-01-y`, and active change `a`
- **THEN** the order is `b`, `a`, `y`, `x`

### Requirement: Search in the browser
Pressing `ctrl+k` SHALL open a search input whose results replace the list as the user types. Up and
down SHALL move through the results, Enter SHALL open the result's item on the tab of its document,
and Esc SHALL close the search and restore the list as it was.

#### Scenario: Jumping to a task
- **WHEN** the user searches `glossary` and presses Enter on an archived change found in `tasks.md`
- **THEN** the archive section opens, that change is selected and its Tasks tab is shown
