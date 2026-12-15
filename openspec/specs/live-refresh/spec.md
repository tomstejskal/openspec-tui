# live-refresh Specification

## Purpose

Keeps the browser in step with the folder it shows while people or agents edit it, and hands a
shown file to the user's editor.

## Requirements

### Requirement: Reload on change
The browser SHALL watch the `openspec/` folder, including directories created after start, and
reload the project within one second after files stop changing. A burst of changes SHALL cause
a single reload.

#### Scenario: An agent ticks a task
- **WHEN** a task in a shown change's `tasks.md` is changed from `[ ]` to `[x]`
- **THEN** within one second the change's progress and the Tasks tab show it done

#### Scenario: A new change appears
- **WHEN** a new directory with a `proposal.md` is created under `openspec/changes/`
- **THEN** it is listed after the reload, and later edits inside it also reload

### Requirement: Reload keeps the place
A reload SHALL keep the selected item, the selected tab and the scroll position when they still
exist. When the selected item is gone, the selection SHALL move to the nearest remaining row.

#### Scenario: The shown change is archived
- **WHEN** the selected change is moved into `changes/archive/`
- **THEN** the selection moves to a neighbouring row and the browser keeps running

### Requirement: Manual reload
Pressing `r` SHALL reload the project immediately and report it in the footer.

#### Scenario: Reload with watching off
- **WHEN** the browser runs with `--no-watch` and the user presses `r`
- **THEN** the project is read again from disk

### Requirement: Open in editor
Pressing `e` SHALL open the file of the shown tab in `$VISUAL`, else `$EDITOR`, else `vi`, suspend
the browser until the editor exits, then reload.

#### Scenario: Editing a proposal
- **WHEN** the Proposal tab is shown and the user presses `e`
- **THEN** the editor opens `proposal.md`, and after it exits the browser shows the saved text

#### Scenario: Nothing to open
- **WHEN** the shown tab's artifact has no file yet
- **THEN** no editor starts and the footer says there is no file to open
