# Tasks

## 1. Workspace data

- [x] 1.1 Add created and archived dates and a lifecycle-days helper to changes, accepting only valid `YYYY-MM-DD` dates; verify with fixture tests for *Change lifecycle dates*.
- [x] 1.2 Add spec history (archived changes with a delta for the spec, newest first); verify with a fixture test for *Spec history*.
- [x] 1.3 Implement the requirement-block parser and the comparison (requirement marks, scenario marks, dropped scenarios, rename resolution) keyed by delta line; verify with table tests for every scenario of *requirement-comparison*.
- [x] 1.4 Implement the search corpus, matching, one-result-per-item selection, ordering and snippets; verify with tests for every scenario of *full-text-search* except *Search in the browser*.

## 2. Rendering

- [x] 2.1 Implement the sentinel colouriser (start/kind/end runes to SGR with state restore); verify with a test that renders through glamour and checks the sentinels are gone, the colours present and bold kept.
- [x] 2.2 Implement the spec-shaped transformation: fence-aware sections, the three fold modes, keyword elision, open/closed markers, folded sections as list items, keyword sentinels by group rules; verify with tests for every scenario of *spec-rendering*.
- [x] 2.3 Add the spec style (no heading prefixes, muted uppercase h2, accent h3, bold h4) and the shared muted strikethrough and task markers; verify a rendered delta shows `MODIFIED REQUIREMENTS` without `##`.
- [x] 2.4 Implement the task transformation (normalised boxes, crossed-out done text, per-group counts); verify with tests for every scenario of *task-view* except the progress bar.
- [x] 2.5 Key the render cache by variant (kind, fold mode, compared base); verify that a fold change misses the cache and moving back hits it.

## 3. Browser

- [x] 3.1 Add the Overview row and the overview view (statistics boxes, active changes with bars and lifecycle, ten recent archived); verify with model tests for every scenario of *overview-dashboard* and *Opening on the overview*.
- [x] 3.2 Replace per-delta tabs with the stacked Specs tab (topic headers with counts, comparison marks for active changes, the archived note); verify with model tests for *Artifact tabs* and *Only active changes are compared*.
- [x] 3.3 Show the lifecycle line in the change header and the Tasks tab progress line; verify with model tests for *Detail header* and *Overall progress above the tasks*.
- [x] 3.4 Add the spec History tab; verify with a model test for *Spec history tab*.
- [x] 3.5 Add `z` fold cycling with a footer note and `ctrl+k` search mode (live results, Enter jumps to item and tab, Esc restores); verify with model tests for *Cycling the fold mode* and *Search in the browser*.
- [x] 3.6 Update README (overview, outline, keys `z` and `ctrl+k`); verify the documented keys match the key map.

## 4. Integration

- [x] 4.1 `go vet ./...` and `go test ./...` pass and `openspec validate improve-presentation --strict` reports the change valid.
- [x] 4.2 Dump frames of the overview, a spec outline, a stacked Specs tab with marks and a Tasks tab on this repository and on a large real-world project (56 specs, 110 archived changes), and check them by eye for layout and colour placement.

## Workflow follow-up

- Archive `add-spec-viewer` first, then this change: its `tui-browser` delta modifies requirements that exist only once the first change is archived.
