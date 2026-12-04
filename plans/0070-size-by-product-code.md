---
issue: none
spec: specs/engine.md
status: approved
size: 160
files:
  - internal/engine/*
  - koryph.toml
  - assets/AGENTS.md
  - assets/docs/plans.md
  - assets/docs/review.md
  - assets/docs/workflow.md
  - assets/roles/implementer.md
  - docs/user/config.md
  - docs/user/review.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0070: a plan's size counts product code

Follows [0069](0069-generated-files-drift.md). A plan's `size:` counts every added line
alike, so a test or a true sentence competes with product code for the same number and the
merge refuses on the number alone ([spec](../specs/engine.md), Size, AC22).

## Steps

```mermaid
flowchart LR
  D[the change's added lines] --> K{path matches a glob<br/>in koryph.toml?}
  K -->|uncounted| U[not counted]
  K -->|tests| T[test lines]
  K -->|docs| C[doc lines]
  K -->|none| P[product lines]
  P --> G{against size:}
  G -->|within| M[merge]
  G -->|over| N[the note says what the<br/>extra lines are for]
  N --> M
  G -->|over size_cap times| O[scope review, then the owner's<br/>reason and an approver's key]
  O --> M
```

1. **Settings.** `refinement.tests`, `refinement.docs` and `refinement.uncounted` in
   `koryph.toml` are lists of globs, none by default, refused when not lists. A path the
   change touches is uncounted, test, doc or product by the first of those it matches, in
   that order; `plans/` stays out of every count.
2. **The measure.** The card's `size` row gives the product lines added against `size:`, and
   the test, doc and removed lines beside them. The done commit's trailers give the product,
   test and doc lines in place of `Added:`.
3. **The gate.** The merge compares product lines with `size:`. Within it nothing more is
   asked. Over it the note must hold a line `Over target:` with the reason, or the merge is
   refused naming that line. Over `size_cap` times it the merge is refused as now without
   `OVERSIZE=<reason>` and an approver's key; the refusal's next step names the scope review
   first.
4. **This repository's `koryph.toml`** names its tests (`*_test.go`), its docs (`*.md`) and
   what is not counted (`go.sum`, `flake.lock`).
5. **The pages** say what is counted and what the gate asks: the shared rule on `size:` in
   `assets/AGENTS.md`, the plan template's `size:` comment, the first Refinement bullet and
   the over-target rule in `assets/docs/review.md`, the merge gate's row in
   `assets/docs/workflow.md`, the keys in `docs/user/config.md`, the card's rows in
   `docs/user/review.md`, and what the implementer reports against `size:` in
   `assets/roles/implementer.md`. The fix-cycle budgets are another plan's.
6. **Tests**: lines under each glob count as their kind and never against `size:`; a path
   matching two globs takes the first kind; a change over `size:` is refused without the
   note's line and merges with it; over `size_cap` times `size:` a delegate's merge is refused
   and an approver's merges with a reason; the card and the done commit give the three
   numbers; a glob setting that is not a list is refused.

## Expected size

About 160 added lines by the measure in force until this plan merges, which counts every
line: product code about 45, tests about 85, pages about 30.

## Risks

- **A project with no globs counts every line as product**, as before this plan.
- **The note's `Over target:` line is the reviewer's claim**: the engine checks that it is
  there, the review that it is true.
