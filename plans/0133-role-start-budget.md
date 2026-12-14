---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - assets/docs/workflow.md
  - specs/language-guides.md
verify:
  - d=$(mktemp -d) && go build -o "$d/bin" ./cmd/koryph && mkdir "$d/xdg" && for r in auditor designer implementer planner reviewer supervisor; do XDG_CONFIG_HOME="$d/xdg" "$d/bin" brief "$r" >"$d/$r" && test "$(wc -c <"$d/$r")" -le 32768 && test "$(wc -l <"$d/$r")" -le 500 || exit 1; done
  - tr -s '\n' ' ' <specs/language-guides.md | grep -qF 'Row 2 measures, since row 1 and every plan before it add lines. A trim edits pages; composing part of a page would change [engine](engine.md) F10, which no decision does.' && ! grep -qF 'trims nothing' specs/language-guides.md
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0133: every role's start measured, and the supervisor's trimmed under 32 KiB

Row 2 of the language guides' [order of building](../specs/language-guides.md#order-of-building)
(UC8 3a, F18): every role's start measured with `koryph brief`, and the page that puts one over
F18 trimmed by editing it, before the budget test (row 3, its own plan) is added. `koryph brief <role>`, built from `2c74c66` with an empty `XDG_CONFIG_HOME`, prints:

| Role        | Lines | Bytes  |
| ----------- | ----- | ------ |
| auditor     | 271   | 18,219 |
| designer    | 277   | 14,088 |
| implementer | 296   | 19,965 |
| planner     | 168   | 9,191  |
| reviewer    | 289   | 19,496 |
| supervisor  | 454   | 34,365 |

The supervisor's start passes F18's 32,768 bytes by 1,597; every other start, and the shared
rules (86 lines, tags included, against 200), are within. The supervisor alone reads
`workflow.md` first; its step 6 restates the note's lines and `OVERSIZE`, which
`review.md#refinement` owns, and its guard-rails table is padded by the formatter to its
longest cell (Merge record, 329 characters) on each of its 15 lines. The spec's paragraph under
the order, "Row 2, by today's measure, trims nothing", is false at `2c74c66`.

```mermaid
flowchart LR
  M[measure: koryph brief,<br/>every role] --> O{past a ceiling<br/>of F18?}
  O -->|supervisor, bytes| T[step 1: trim workflow.md]
  T --> M2[measure again:<br/>every role within]
  M2 --> S[step 2: the spec's<br/>false sentence removed]
  S --> B[row 3, next plan:<br/>the budget test]
```

## Steps

1. **Trim** `assets/docs/workflow.md` (F18, UC8 3a), removing what `review.md#refinement`
   already owns and the padding it causes. Every removed fact stays stated once, where the link
   points (`review.md` states `Fix cycles:`, `Past the cycles:`, `Over target:` and `OVERSIZE`,
   and that merge refuses each missing one):

   - Step 6 (Merge):
     - the five sentences from "The note needs exactly one line `Fix cycles: <n>`" to "which
       goes into the done commit." become "The note and `OVERSIZE` hold what
       [refinement](review.md#refinement) requires."
     - "`Base:` and `Independence:` trailers." becomes "`Base:` (the parent of the plan's first
       commit, or of the done commit when it has none) and `Independence:` trailers." The
       definition moves here from the Merge record row (`push.go:110` states the same).
   - Guard rails table:
     - the Size gate and Fix cycles rows become one row:
       `` | Size gate and fix cycles | `koryph merge` | A note or `OVERSIZE` without what [refinement](review.md#refinement) requires | ``
     - the Merge record cell loses "`Base:` is the parent of the first commit in the run or of
       the done commit when empty."; it is then shorter than the Format and tool checks cell,
       so the column narrows on every line.

   `koryph fmt` then re-pads the table. In the trial the supervisor's start fell to 448 lines
   and 32,599 bytes (169 under); no other start changed. Each line is the owner's to accept
   (open question 1).

2. **Spec**, `specs/language-guides.md`: under the order of building, "Row 2, by today's
   measure, trims nothing: no start passes a ceiling, and guides come on top of it. It still
   measures, since row 1 and every plan before it add lines." becomes "Row 2 measures, since
   row 1 and every plan before it add lines." No criterion is ticked: AC20, AC21, AC22 and
   AC24 are the budget test's (row 3), and AC22 also waits for the planner's index (row 4).

## Expected size

1: no product line. Measured in a scratch clone of `2c74c66` with `git diff --numstat` after
`koryph fmt`: `assets/docs/workflow.md` +17 −23, `specs/language-guides.md` +1 −3 (docs,
`*.md`). `koryph approve` refuses a `size:` that is not positive, so it states 1, as row 2 of
the order says.

## Trial

In the scratch clone, with the change: the `koryph brief` line exit 0 (on `2c74c66` it exits 1
at the supervisor's bytes); the spec's line exit 0 (on `2c74c66` exit 1, and exit 1 with the
paragraph dropped); `make lint` exit 0; `make test` exit 0 (`internal/engine` 251 s); `make site-build` exit 0 (32 pages). The last three pass on `2c74c66` too, so they are regression
evidence, not `verify:` entries: `koryph lint` checks the re-padded table's format,
`roles_test.go` the embedded `docs/workflow.md` (its headings and the supervisor's pages), the
site its `workflow` page built from `assets/docs/`.

## Risks

- **Margin.** The supervisor's start is 169 bytes under the ceiling; the next plan that adds
  to `workflow.md`, `review.md`, `AGENTS.md` or the supervisor's page may pass it and must
  trim. That is UC8 3a working, not a defect. Until row 3 lands, only this plan's `verify:`
  measures it.
- **User settings.** The supervisor's start gains one line under Orca with the user's
  settings; the `koryph brief` line sets `XDG_CONFIG_HOME` to an empty directory, so it
  measures the pages koryph ships.

## Open questions for the owner

1. **The trim, line by line.** Step 1 removes what `review.md#refinement` owns from
   `workflow.md`, merges two guard-rails rows and moves `Base:`'s definition to step 6. Accept
   each line, or name another page to trim (`workflow.md` is read first by the supervisor
   alone; `review.md` and `AGENTS.md` reach other roles too).
2. **The issue.** No open tracker issue was found for this work (`kp-uq9`, the budget loop, is
   closed); `issue: none` until one is named.
