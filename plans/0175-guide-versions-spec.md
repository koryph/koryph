---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - specs/language-guides.md
verify:
  - make lint
  - grep -q '^- \*\*F25 A version page\*\*' specs/language-guides.md && grep -q '^- \*\*F26 A plan.s version pages\*\*' specs/language-guides.md
  - grep -q '^### UC10 Work on a part that declares another version$' specs/language-guides.md
  - test "$(grep -Ec '^- \[ \] AC4[2-9]:' specs/language-guides.md)" = 8
  - grep -Eq '^\| 7 +\| Version pages' specs/language-guides.md && grep -Eq '^\| 8 +\| The Svelte version pages' specs/language-guides.md
  - test "$(grep -Ec '^- \[ \] AC(4|8|10|14|23|33|34|37):' specs/language-guides.md)" = 8
  - grep -q '^The decision of 2026-12-16' specs/language-guides.md && test "$(grep -Ewc 'D[1-6]|Q[0-9]+' specs/language-guides.md)" = 0
  - test "$(git hash-object specs/language-guides.md)" = 03feaebd00d2b8cc5bc1c6dca4adbb373eca74ad
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0175: guides for several versions of a language at once

The owner decided on 2026-12-16 that guides support several versions of a language or SDK at
once: across projects, and within one repository whose parts are on different versions. What
holds for every version stays on the guide's page; what holds only for one major goes on a version
page, only where needed. koryph picks the version for each of a plan's files from the nearest file
up the tree that declares one, loads the guide and the matching version page or pages, and ships a
page for the current and the previous major where idioms differ. A project on a version with no
page gets the nearest older page, and `koryph doctor` warns, naming the gap.

This plan writes that decision into `specs/language-guides.md`, as 0169 wrote the decision of
2026-12-15. It is docs only: nothing of version pages is built, and no code, setting or shipped
page changes here. Rows 7 and 8 of the spec's order of building build it.

```mermaid
flowchart LR
  D[owner's decision,<br/>2026-12-16] --> P[0175: the spec takes it]
  Q[Owner answers:<br/>14 questions] --> P
  P --> R7[row 7, version pages:<br/>loading and doctor]
  R7 --> R8[row 8, the Svelte<br/>version pages]
```

## Owner answers

The amendment, with each change's old text, new text and reason, is
`research_notes/drafts/spec-guide-versions-amendment.md` beside the repository. Its 14 questions
were answered on 2026-12-16: every recommendation is accepted; "SDK" means a package a shipped
guide already covers, such as SvelteKit, so F20 and the Out of scope line on SDK guides are
unchanged; version pages ship now for Svelte only, Svelte 4 and 5 and SvelteKit 2 and 3 (row 8).
That file's "What was decided" section records each answer.

What the spec gains:

- The decision, stated once in the preamble; the requirements cite it as "the decision of
  2026-12-16".
- UC10, work on a part that declares another version; extensions in UC1, UC2 and UC7; a doctor
  step and goal in UC6.
- A "Versions" group after "Loading": F25, a version page, and F26, a plan's version pages; and
  changes to F4, F5, F7, F10 to F17, F19, F23, F24, N1, What changes elsewhere and Out of scope.
- AC42 to AC49, under their own "Versions" heading; AC4, AC8, AC10, AC14, AC23, AC33, AC34 and AC37
  changed or extended and unticked until row 7 merges.
- Rows 7 and 8 of the order of building, with their arrows from 4b.

## Steps

1. Replace `specs/language-guides.md` with the amended spec,
   `research_notes/drafts/language-guides-amended.md` beside the repository (from the primary
   checkout, `../research_notes/drafts/language-guides-amended.md`). Its `git hash-object` is
   `03feaebd00d2b8cc5bc1c6dca4adbb373eca74ad`; the spec it amends, as `main` holds it, is
   `274868817eb2f4ca23177a702c1ffa2c623f96c5`. If `main`'s spec has a different hash, stop and
   report: the amendment was made against that text.
2. Run `koryph fmt`. The amended file is already formatted, so this changes nothing; it is the step
   that pads a table or a loose list if the copy differs.

Nothing else in the repository changes.

## Verify

- `make lint`: the spec formats and lints clean.
- F25 and F26 exist, each as the opening of its bullet.
- UC10 exists as a heading.
- AC42 to AC49 exist, each unticked, eight lines in all.
- Rows 7 and 8 exist in the order's table.
- AC4, AC8, AC10, AC14, AC23, AC33, AC34 and AC37 are unticked, eight lines in all.
- The preamble states the decision of 2026-12-16, and no draft label (`D1` to `D6`) or question
  mark (`Q1` and on) is left as a word anywhere in the spec.
- The spec's blob hash is the approved replacement's, the one step 1 pins, so a change of a word
  the content checks do not read, such as "nearest older" turned to "nearest newer", fails.

## Trial

On `main` `f5d7afe`, in two scratch clones with the primary checkout's `.koryph/` copied in (it is
not tracked, and `make lint` includes `.koryph/koryph.mk`): one as `main` holds it, one with step 1
applied and then step 2.

- The eight verify entries parse as YAML strings (`yq '.verify[] | type'`: `!!str` each), none
  holds `: `, and each passes `sh -n` (exit 0).
- The spec as `main` holds it: `make lint` exit 0; each of the other seven entries exit 1.
- The amended spec with "nearest older" turned to "nearest newer" in F26: the six content checks
  exit 0 and the hash entry exits 1.
- Steps 1 and 2 applied: every entry exit 0.
- The amended spec before it was formatted: `make lint` exit 2; `koryph fmt` padded the tables and
  loosened the F25 list, and the file in `research_notes/drafts` is that formatted output.

## Risks

- **`main` moves.** Step 1 replaces the whole file, so a change merged to the spec after `f5d7afe`
  would be lost; the hash check in step 1 stops the plan instead. `main`'s spec is unchanged from
  `569e725`, which the amendment was drafted against, to `f5d7afe`.
- **Rows 7 and 8.** Both are planned against this text; their planners argue their sizes, and
  row 8 starts only once row 7's test of version pages (AC42) has merged.
- **Unticked criteria.** AC4, AC8, AC10, AC14, AC23, AC33, AC34 and AC37 stay unticked until row 7
  builds what their new text asks, which is the order's normal state for a planned change.
