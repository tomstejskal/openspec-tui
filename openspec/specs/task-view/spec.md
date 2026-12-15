# task-view Specification

## Purpose

Presents a change's tracked task file as progress — overall and per group — so a reader sees at once
how far the work is and what is left, while the file's own text stays readable.

## Requirements

### Requirement: Overall progress above the tasks
The tab of the tracked task artifact SHALL open with a progress bar and the text `<done> / <total>
completed`, counted by the task-progress rule of workspace loading.

#### Scenario: A change half done
- **WHEN** a change has 4 of 8 tasks done
- **THEN** its Tasks tab opens with a half-filled bar and `4 / 8 completed`

### Requirement: Progress per group
Each `##` heading of the task file that has tasks under it, up to the next `##` heading, SHALL show its
own `done/total` count after its title, in the complete colour when every task under it is done.

#### Scenario: A finished group
- **WHEN** group `## 1. Setup` has 2 tasks, both done, and group `## 2. Core` has 1 of 3 done
- **THEN** the first heading shows `2/2` in the complete colour and the second shows `1/3`

### Requirement: Task marks follow the counting rule
A line the task-progress rule counts as a done task SHALL show a green check and its text muted and
crossed out; a line it counts as open SHALL show an empty circle and its text unchanged. Lines the rule
does not count, such as plain bullets, SHALL render as ordinary Markdown. Task lines inside code fences
SHALL count towards the progress, as OpenSpec counts them, but show as the code they are.

#### Scenario: Markers OpenSpec reads as open
- **WHEN** a task file holds `- [ X] a`, `- [~] b` and `- plain`
- **THEN** `a` shows a check and crossed-out muted text, `b` shows an empty circle, and `plain` is an ordinary bullet

#### Scenario: A task line in a code fence
- **WHEN** a task file shows an example `- [x] done` inside a code fence
- **THEN** the example counts as a done task and shows inside the code block as written
