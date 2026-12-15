# Design

## Context

See proposal.md for why. openspec-tui renders every document with glamour into a viewport; glamour has one style per document
and no hook for per-word colour, folding or custom heading text.

## Goals / Non-Goals

**Goals:**
- Keep glamour for Markdown (lists, tables, code, inline styles) and shape spec-shaped and task
  documents around it, rather than writing a second Markdown renderer.
- Keep all comparison and search rules in `internal/openspec`, testable without a terminal.

**Non-Goals:**
- Per-section folding with a cursor inside the document; the fold mode is global.
- Persisting the fold mode between runs.
- Git-derived dates, worktree aggregation, graph, timeline and schema views.

## Decisions

**Transform Markdown before glamour, colour after it.** Spec-shaped documents go through a pure
line-based transformation (fence-aware) that folds sections, drops heading keywords, adds `▸`/`▾`
markers, inserts comparison marks and wraps keywords in sentinels: a start rune U+E100 plus the
span's kind, and an end rune U+E001. Private-use runes pass through glamour unchanged and stay next to
the word they wrap (checked with a probe before choosing this). After rendering, a colouriser replaces
each start with the kind's foreground colour and each end with a reset followed by the SGR state that
was active before the start, so the surrounding bold and colour survive. *Alternative:* a custom
Markdown renderer for specs, rejected as a second renderer to keep in step with glamour for every
inline construct. *Alternative:* search the rendered ANSI text for keywords, rejected because by then
headings, inline code and fences can no longer be told apart.

**Folded sections become one-line paragraphs.** A folded scenario or requirement turns into a
paragraph `▸ Name` instead of a heading (a scenario indented with no-break spaces, which Markdown keeps).
glamour separates paragraphs with a blank line and renders hard line breaks as spaces, so after
rendering the blank lines between consecutive folded paragraphs are removed, and an outline takes one
line per section. List items were rejected: their bullet would sit in front of the `▸`, and dropping
bullets in the spec style would drop them from scenario steps too.

**A spec style derived from glamour's standard styles.** For spec-shaped documents, a copy of
`styles.DarkStyleConfig` / `LightStyleConfig` has no heading prefixes, an uppercase muted `h2`, an
accent bold `h3` and a bold `h4`. Every document style sets strikethrough to the muted colour and the
task markers to sentinel-wrapped `✓` and `○`, which is how done tasks get green checks and muted,
crossed-out text without per-span colouring.

**Task boxes are normalised to what OpenSpec counts.** Before rendering, each line the task pattern
counts is rewritten to `- [x] ~~text~~` or `- [ ] text`, so glamour's GFM task list shows exactly the
tasks OpenSpec counts (`- [ X]` done, `- [~]` open), and `##` group headings get their counts appended.

**Comparison in `internal/openspec/compare.go`.** Requirement blocks are parsed with the rules of
OpenSpec's `requirement-blocks.ts`, as restated in the requirement-comparison spec, and the result is
a set of marks keyed by the delta's line number. The UI transformation places them by line, never by
heading text, because emphasis and code spans make rendered text differ from source.

**Render cache keyed by variant.** The cache key gains a variant string: the document kind, the fold
mode, and for a compared delta the size and modification time of the main spec. A fold change or an
edit to the main spec renders again; moving through the list does not.

**Search builds its corpus once per search session** when the input opens and drops it on close, so
typing re-scans memory, not the disk.

## Risks / Trade-offs

- [glamour changes how it emits SGR codes] → The colouriser restores whatever state preceded the start
  sentinel instead of assuming glamour's codes; a test renders through glamour and checks that the
  sentinels are gone and the colours present.
- [Private-use runes counted as one column by the wrapper] → Lines with keywords wrap up to two columns
  early per keyword; harmless next to the pane margin.
- [A coloured span that glamour wraps onto two lines] → Comparison marks join their words with no-break
  spaces so they never wrap; keywords are single words.
- [The global fold mode is coarser than folding each section on its own] → The outline default answers
  the common case; per-section toggling can follow once the document has a cursor.
