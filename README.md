# openspec-tui

A read-only terminal browser for [OpenSpec](https://github.com/Fission-AI/OpenSpec) projects,
built with Go and [Bubble Tea v2](https://github.com/charmbracelet/bubbletea).

It opens on an overview of the project, lists its active changes, main specs, archived changes
and project files beside the selected item's documents, and reloads as you (or an agent) edit
them. Specs read as outlines of their requirements, a change's deltas are compared with the specs
they change, and tasks show as progress.

```
 OpenSpec · ~/code/my-app                                          6 changes · 2 specs · 3 archived
╭──────────────────────────────╮╭──────────────────────────────────────────────────────────────────╮
│ ◆ Overview                   ││data-export                                                       │
│ ▾ Changes                   6││2 requirements · 3 scenarios · modified 12h ago                   │
│   add-export              3/8││Lets users take their data out of the product in a portable       │
│   billing/add-vat           —││format.                                                           │
│   mystery                   —││Pending: add-export                                               │
│   only-proposal             —││ Spec │ notes.md │ History                                        │
│   refactor-only             —││──────────────────────────────────────────────────────────────────│
│   rfc-change              1/3││                                                                  │
│ ▾ Specs                     2││   data-export Specification                                      │
│   data-export           2 req││                                                                  │
│   identity/user-auth    1 req││  PURPOSE                                                         │
│ ▸ Archive                   3││                                                                  │
│ ▸ Project                   2││  Lets users take their data out of the product in a portable     │
│                              ││  format.                                                         │
│                              ││                                                                  │
│                              ││  REQUIREMENTS                                                    │
│                              ││                                                                  │
│                              ││  ▾ CSV export                                                    │
│                              ││                                                                  │
│                              ││  The system SHALL export data as CSV.                            │
│                              ││                                                                  │
│                              ││    ▸ Export                                                      │
│                              ││    ▸ Empty data                                                  │
│                              ││                                                                  │
│                              ││  ▾ JSON export                                                   │
╰──────────────────────────────╯╰──────────────────────────────────────────────────────────────────╯
 ↑/k up • ↓/j down • tab switch pane • →/l next tab • z fold specs • / filter • ctrl+k search …
```

## How a project is presented

- **Overview** (the first row): counts of specs, active and archived changes, task completion
  over all changes, the average days from created to archived, and active changes older than 30
  days (stale); then every active change with its progress and age, and the ten most recently
  archived changes.
- **Specs as outlines**: main specs and delta specs open with each requirement's statement shown
  and its scenarios folded to one `▸` line; `z` cycles outline → all open → all folded.
  `Requirement:` and `Scenario:` are dropped from headings, `## ADDED Requirements` and the like
  become quiet labels, and keywords are coloured by meaning: WHEN/GIVEN blue, THEN green, AND grey,
  MUST/SHALL red, ADDED orange, MODIFIED blue, REMOVED purple, RENAMED pink.
- **One Specs tab per change**: all of a change's deltas, each under a header with its capability
  and how many requirements it adds, modifies, removes and renames.
- **Modified requirements compared**: in an active change, each `MODIFIED` requirement is checked
  against the current main spec and marked `changed`, `same as current spec`, `renamed only` or
  `not in current spec`; its scenarios are marked `new` or `changed`, and scenarios it drops are
  listed, since `openspec archive` refuses such a change.
- **Tasks as progress**: the Tasks tab opens with a progress bar, each `##` group shows its count,
  done tasks get a green ✓ and crossed-out text, open ones a ○.
- **Lifecycle**: `Active for 5 days · since 2026-12-09`, or `Lifecycle 3 days · 2026-11-08 →
  2026-11-11` for an archived change.
- **History**: a spec's History tab lists the active and archived changes that carried a delta for it.
- **Search**: `ctrl+k` finds text in any spec or change document and opens it on the right tab.

## Install

Requires Go 1.27 or newer.

```sh
go install github.com/tomstejskal/openspec-tui@latest
```

From a checkout:

```sh
make install          # go install with the version stamped in
# or
make build            # ./openspec-tui
```

## Usage

```sh
openspec-tui                 # the OpenSpec root at or above the current directory
openspec-tui ~/code/my-app   # another project; any path inside it works too
openspec-tui --list          # plain-text summary, no terminal UI
openspec-tui --no-watch      # do not reload on file changes (press r instead)
openspec-tui --version
```

The root is the nearest directory, at or above the given path, whose `openspec/` folder holds
`specs/`, `changes/` or `config.yaml`. With no such directory the command prints
`no OpenSpec root found from <path>` and exits with status 1; invalid usage exits with 2.

## Keys

| Key | Action |
| --- | --- |
| `↑`/`k`, `↓`/`j` | move in the list, or scroll the document when it has focus |
| `g` / `G` | first / last row (top / bottom of the document) |
| `tab` | switch focus between the list and the document |
| `enter` / `space` | fold or unfold a section; open an item's document |
| `esc` | back to the list; clear the filter |
| `←`/`h`, `→`/`l`, `[` `]` | previous / next tab |
| `1`–`9` | pick a tab |
| `pgup` `pgdn`, `ctrl+u` `ctrl+d` | scroll the document from either pane |
| `z` | cycle how specs fold: outline, all open, all folded |
| `/` | filter by name (`enter` keeps it, `esc` clears it) |
| `ctrl+k` | search the text of specs and changes (`↑` `↓` choose, `enter` opens, `esc` closes) |
| `r` | reload now |
| `e` | open the shown file in `$VISUAL`, `$EDITOR` or `vi` |
| `?` | full help |
| `q`, `ctrl+c` | quit |

The mouse wheel scrolls the list or the document under the pointer, and a click selects a row.

## What it reads

The folder is read directly, without the openspec CLI, following the rules of OpenSpec v2.4.1:

- **Specs**: every `spec.md` below `openspec/specs/`, nested capabilities included
  (`specs/identity/user-auth/spec.md` is `identity/user-auth`); dot directories are skipped.
- **Changes**: directories of `openspec/changes/` (except `archive/`) that hold a `.openspec.yaml`,
  a Markdown file or a `specs/` folder. Folders that only group changes are namespaces, and their
  changes show as `<namespace>/<change>`.
- **Archive**: `openspec/changes/archive/YYYY-MM-DD-<name>/`, newest first.
- **Workflow schema**: from the change's `.openspec.yaml`, else `config.yaml`, else `spec-driven`,
  looked up in `openspec/schemas/<name>/`, then `~/.local/share/openspec/schemas/<name>/`
  (`$XDG_DATA_HOME`), then the built-in `spec-driven`. The tabs follow the schema's artifact
  order, each marked ✓ done, ○ ready, ✗ blocked or – skipped (`skip_specs: true`).
- **Tasks**: counted in the schema's `apply.tracks` file (usually `tasks.md`) with the CLI's own
  pattern. `- [x]` and `- [ X ]` are done; `- [ ]`, `- [~]`, `- [-]` and `- []` are open.
- **Deltas**: each file under a change's `specs/` with its ADDED / MODIFIED / REMOVED / RENAMED
  counts; a main spec lists the active and archived changes that carry a delta for it.
  Requirements and scenarios are split the way OpenSpec splits them when it archives.
- **Dates**: a change's `created:` from `.openspec.yaml` (a valid `YYYY-MM-DD` only) and an
  archived change's date from its folder name. Dates are not taken from git.

Not supported: resolving store ids, worksets and `references:`. Open a store's checkout by path instead.

## Development

```sh
make test     # go test ./...
make vet
make run ARGS=~/some/project
```

`internal/openspec` reads the folder and has fixture tests over `testdata/project`;
`internal/ui` is the Bubble Tea program, tested by driving the model with key, mouse and resize
messages. To look at a frame without a terminal:

```sh
DUMP_ROOT=~/code/my-app DUMP_W=120 DUMP_H=35 DUMP_KEYS="j j 2" go test ./internal/ui -run TestDumpFrame -v
```

This project is planned with OpenSpec itself: see `openspec/changes/` for the current change, and
`openspec validate --strict` to check it.

## License

MIT, see [LICENSE](LICENSE).
