# requirement-comparison Specification

## Purpose

Shows what each modified requirement of an active change actually changes against the current main
spec, so a reviewer sees the substance of a MODIFIED block instead of re-reading two copies of it.

## Requirements

### Requirement: Requirements and scenarios are read as OpenSpec reads them
Both texts SHALL have a leading byte order mark removed and line endings normalised to `\n`. Outside
code fences, a requirement SHALL start at a `### Requirement:` header and run to the next one or to a
`## ` header; a scenario SHALL be any `#### ` header inside it, running to the next `#### ` header or
the end of the requirement. The base requirements SHALL come from the main spec's `## Requirements`
section only.

#### Scenario: A non-scenario level-4 heading
- **WHEN** a modified requirement holds `#### Notes` between two scenarios
- **THEN** `Notes` is compared as a scenario, as OpenSpec would read it

### Requirement: Matching a modified requirement with its base
A requirement under `## MODIFIED Requirements` of an active change's delta SHALL be matched by name,
case-sensitively, with the requirement of the same name in the main spec of the delta's capability.
When the delta's `## RENAMED Requirements` pairs `FROM:` an old name `TO:` this name, the old name SHALL
be used, unless the base has no requirement under the old name and one under the new name.

#### Scenario: A renamed and modified requirement
- **WHEN** a delta renames `JSON export` to `JSON document export` and modifies `JSON document export`
- **THEN** the modified requirement is compared with the base's `JSON export`

### Requirement: Requirement marks
A modified requirement SHALL be marked `not in current spec` when it has no base, `changed` when its
statement differs from the base statement, `renamed only` when it matched through a rename and is
otherwise equal, and `same as current spec` when its statement and scenarios equal the base in the
same order. Text SHALL be compared ignoring trailing whitespace and blank lines.

#### Scenario: An unchanged copy
- **WHEN** a modified requirement equals its base exactly
- **THEN** it is marked `same as current spec`

#### Scenario: A requirement with no base
- **WHEN** a delta modifies a requirement the main spec does not have
- **THEN** it is marked `not in current spec` and its scenarios carry no marks

### Requirement: Scenario marks
A scenario of a modified requirement that has a base SHALL be marked `new` when the base requirement has
no scenario of that name, and `changed` when its text differs from the base scenario's. Same-named
scenarios SHALL pair k-th to k-th in document order.

#### Scenario: A changed scenario
- **WHEN** a modified requirement keeps its statement and changes the THEN line of scenario `Export`
- **THEN** the requirement carries no `changed` mark and scenario `Export` is marked `changed`

#### Scenario: A new scenario
- **WHEN** a modified requirement adds scenario `Empty data` that its base lacks
- **THEN** `Empty data` is marked `new`

### Requirement: Dropped scenarios
Scenarios of the base requirement that the modified requirement no longer has SHALL be listed under the
requirement's heading as dropped, with a note that OpenSpec refuses to archive a modification that
drops scenarios.

#### Scenario: A dropped scenario
- **WHEN** the base requirement has scenarios `A` and `B` and the modified one has only `A`
- **THEN** `B` is listed as dropped with the archive note

### Requirement: Only active changes are compared
Comparison marks SHALL be shown only for active changes, only on requirements under
`## MODIFIED Requirements`, and only in the Specs tab. An archived change with modified requirements
SHALL say that marks are shown for active changes only.

#### Scenario: An archived change
- **WHEN** the user opens the Specs tab of an archived change whose delta modifies a requirement
- **THEN** no marks are shown and a note says marks are shown for active changes only
