# overview-dashboard Specification

## Purpose

Shows the state of a whole OpenSpec project at a glance, before any change or spec is opened: how much
is specified, what is in flight, how far along it is and what has recently landed.

## Requirements

### Requirement: Overview statistics
The overview SHALL show six statistics side by side: the number of main specs, of active changes and
of archived changes, the task completion of all changes together (active and archived) as a whole
percentage rounded down, so that 100% means every task is done, the average archived lifecycle and the
number of stale active changes.

#### Scenario: A project with tasks
- **WHEN** a project has 7 specs, 2 active and 7 archived changes, and 90 of 100 tasks done across them
- **THEN** the overview shows `7`, `2`, `7` and `90%` under their labels

#### Scenario: Almost done
- **WHEN** 199 of 200 tasks are done
- **THEN** the task completion reads `99%`

#### Scenario: No tasks anywhere
- **WHEN** no change has a task
- **THEN** the task completion reads `—`

### Requirement: Average archived lifecycle
The average lifecycle SHALL be the mean number of days from created date to archived date over the
archived changes that have both, rounded to the nearest whole day and shown with a `d` suffix. A mean
above 0 and below 1 SHALL read `<1d`, and with no such change it SHALL read `—`.

#### Scenario: Three archived changes
- **WHEN** three archived changes took 5, 10 and 15 days
- **THEN** the average lifecycle reads `10d`

#### Scenario: Same-day archives
- **WHEN** archived changes took 0, 0 and 1 days
- **THEN** the average lifecycle reads `<1d`

### Requirement: Stale active changes
A stale active change SHALL be an active change created more than 30 days before today. Active
changes without a created date SHALL NOT be counted.

#### Scenario: Two old changes
- **WHEN** two active changes were created 40 and 31 days ago, one 30 days ago and one has no created date
- **THEN** the stale count reads `2`

### Requirement: Active changes with progress
The overview SHALL list every active change with a task progress bar, its `done/total` count and its
lifecycle in the form `<Mon DD> · <N>d`, or a note that there are no active changes.

#### Scenario: An active change
- **WHEN** active change `add-export` has 3 of 8 tasks done and was created 5 days ago on Dec 09
- **THEN** its overview line shows a bar, `3/8` and `Dec 09 · 5d`

### Requirement: Recently archived changes
The overview SHALL list the ten most recently archived changes, newest first, each with its archive
date and, when its created date is known, its lifecycle in days.

#### Scenario: Many archived changes
- **WHEN** a project has 14 archived changes
- **THEN** the overview lists the 10 with the latest archive dates
