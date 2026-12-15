# Spec Delta

## ADDED Requirements

### Requirement: Change lifecycle dates
A change's created date SHALL be the `created` date of its `.openspec.yaml` when it is a valid
`YYYY-MM-DD` date, and an archived change's archived date SHALL be the date prefix of its directory
name. A change's lifecycle SHALL be the number of calendar days from its created date to its archived
date, or to today for an active change, and SHALL be unknown without a created date.

#### Scenario: An archived change
- **WHEN** `changes/archive/2026-11-11-x/.openspec.yaml` has `created: 2026-11-08`
- **THEN** the change was created 2026-11-08, archived 2026-11-11, and its lifecycle is 3 days

#### Scenario: A malformed date
- **WHEN** a change's `.openspec.yaml` has `created: soon`
- **THEN** the change has no created date and its lifecycle is unknown

### Requirement: Spec history
Each main spec SHALL list, besides its pending active changes, the archived changes that carry a delta
for its id, newest archive date first.

#### Scenario: Two archived deltas
- **WHEN** archived changes `2026-10-01-a` and `2026-11-01-b` both have a delta for `data-export`
- **THEN** the spec `data-export` lists `b` then `a` in its history
