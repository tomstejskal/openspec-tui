# cli Specification

## Purpose

Defines how the openspec-tui command is invoked: its arguments, flags, plain-text output and exit
codes, so it can be started from any directory and used in scripts.

## Requirements

### Requirement: Start path
The command SHALL take an optional path argument as the start path for root resolution, defaulting
to the working directory.

#### Scenario: Pointing at another project
- **WHEN** the user runs `openspec-tui ~/code/my-app`
- **THEN** the browser opens on the OpenSpec root of `~/code/my-app`

### Requirement: Plain listing
With `--list`, the command SHALL print the root, then the active changes with status and task
progress, the specs with requirement counts and the archived changes with dates, as plain text, and
exit without starting the browser.

#### Scenario: Listing in a script
- **WHEN** the user runs `openspec-tui --list | grep complete`
- **THEN** the lines of completed changes are printed and no terminal UI starts

### Requirement: Flags
The command SHALL accept `--no-watch` to disable live refresh, `--version` to print its version and
`--help` to print usage.

#### Scenario: Printing the version
- **WHEN** the user runs `openspec-tui --version`
- **THEN** the version is printed and the command exits with status 0

### Requirement: Exit status
The command SHALL exit with status 1 and an error on standard error when no OpenSpec root is found,
status 2 on invalid usage, and status 0 otherwise.

#### Scenario: Outside any project
- **WHEN** the user runs `openspec-tui` in a directory with no OpenSpec root above it
- **THEN** it prints `no OpenSpec root found from <path>` to standard error and exits with status 1
