# spec-rendering Specification

## Purpose

Typesets spec-shaped documents (main specs and delta specs) by their own rules, so that a spec opens
as an outline of its requirements and reads by meaning rather than as a wall of Markdown.

## Requirements

### Requirement: Spec-shaped documents are declared, not detected
The viewer SHALL apply spec rendering to a main spec's `spec.md` and to every delta spec of a change,
and to no other document. Whether a document is spec-shaped SHALL be decided by where it is shown,
never by matching its text.

#### Scenario: A proposal mentioning requirements
- **WHEN** a proposal contains a line `### Requirement: X`
- **THEN** the proposal renders as ordinary Markdown, unfolded and with the keyword kept

### Requirement: Folding by requirement and scenario
A spec-shaped document SHALL fold at heading levels 3 and 4. A section SHALL run from its heading to
the next heading of the same or a shallower level, outside code fences. Headings above level 3 SHALL
NOT fold, and content before the first level-3 heading SHALL show unfolded.

#### Scenario: A scenario does not swallow the next requirement
- **WHEN** a scenario is the last section of a requirement and the next line is `### Requirement: B`
- **THEN** folding the scenario leaves requirement B visible

### Requirement: Fold modes
Spec-shaped documents SHALL show in one of three fold modes: outline (requirements open, scenarios
folded), all open, and all folded (requirements folded too). Outline SHALL be the default, and the
mode SHALL apply to every spec-shaped document until changed. A folded section SHALL show as one line
with a closed marker `▸` and its name; an open one SHALL keep its heading with an open marker `▾`.

#### Scenario: Opening a spec
- **WHEN** the user opens a spec with 3 requirements of 2 scenarios each
- **THEN** each requirement shows its statement, and each scenario shows as one `▸` line with its name

#### Scenario: All folded
- **WHEN** the fold mode is all folded
- **THEN** each requirement shows as one `▸` line and no statement or scenario is shown

### Requirement: Headings without their format keyword
In a spec-shaped document a heading whose text starts with `Requirement:` or `Scenario:` (any case)
SHALL show without that keyword. A heading without the keyword SHALL show exactly as written.

#### Scenario: A requirement heading
- **WHEN** a spec has `### Requirement: Single YAML manifest`
- **THEN** its heading reads `Single YAML manifest`

### Requirement: Grouping headings are labels
In a spec-shaped document a level-2 heading such as `## Purpose` or `## ADDED Requirements` SHALL show
as a quiet uppercase label, less prominent than requirement headings, and requirement headings SHALL
be more prominent than scenario headings. Heading level markers (`##`, `###`) SHALL NOT be shown.

#### Scenario: A delta section
- **WHEN** a delta has `## MODIFIED Requirements`
- **THEN** it shows as the label `MODIFIED REQUIREMENTS` in a muted colour, without `##`

### Requirement: Keyword highlighting
Outside headings, code fences and inline code, spec-shaped documents SHALL colour uppercase `WHEN` and
`GIVEN` blue, `THEN` green, `AND` grey, `MUST` and `SHALL` red, `ADDED` orange, `MODIFIED` blue,
`REMOVED` purple and `RENAMED` pink, as whole words. Title-case `When`, `Given`, `Then` and `And` SHALL
be coloured only as the whole text of a bold run. The keyword SHALL show as written, and highlighting
SHALL NOT remove bold.

#### Scenario: A scenario step
- **WHEN** a scenario line reads `- **WHEN** the user exports` and its requirement says `The system SHALL export`
- **THEN** `WHEN` shows blue and bold, and `SHALL` shows red

#### Scenario: Ordinary prose
- **WHEN** a requirement reads `When the server starts, it SHALL listen` and `` `SHALL` `` appears in inline code
- **THEN** `When` is not coloured, the first `SHALL` is red and the inline-code one is not

#### Scenario: A heading
- **WHEN** a delta has the heading `## ADDED Requirements`
- **THEN** `ADDED` in that heading is not coloured
