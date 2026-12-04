---
issue: none
spec: specs/engine.md
status: approved
size: 20
files:
  - internal/engine/*
  - koryph.toml
  - assets/docs/review.md
  - assets/docs/workflow.md
  - docs/user/config.md
  - docs/user/review.md
  - docs/user/troubleshooting.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0072: the product total is reported, and past the ceiling it is a warning

Follows [0071](0071-fix-cycles-and-scope.md). The spec expects a project's product code
within a ceiling that stops nothing ([spec](../specs/engine.md), AC9, AC26). Nothing
measures the total today, so it is counted by hand for each record.

## Steps

```mermaid
flowchart LR
  T[tracked files, plans/ left out] --> G{first glob matched:<br/>uncounted, tests, docs}
  G -->|none| P[product total]
  P --> D[koryph doctor: size line]
  P --> C[review card and done commit]
  P -->|over refinement.ceiling| W[the same lines carry a warning;<br/>nothing is refused]
```

1. **The total.** The product total of a commit is the lines of its files that the
   `refinement` globs leave as product: the same count a plan's size uses, taken against
   the empty tree.
2. **Setting.** `refinement.ceiling`, a whole number, 0 by default for no ceiling; below 0
   is refused.
3. **Doctor.** A `size` check prints the total of the checked-out commit. Over a set
   ceiling the line is a `warn` line with both numbers, which counts as no finding and
   leaves the exit status alone.
4. **The record.** The card's `size` row and the done commit (a `Total:` trailer) give the
   total the merge leaves on `main`; over the ceiling the card adds a warning line with both
   numbers.
5. **This repository's `koryph.toml`**: `ceiling = 3500`, and `uncounted` gains the files
   this project does not write as product: `.koryph/*`, `.claude/*`, `LICENSE` and
   `trust/*`.
6. **Pages**: the key in `docs/user/config.md`; the check in
   `docs/user/troubleshooting.md`; the card's row in `docs/user/review.md`; the trailer in
   `assets/docs/workflow.md`; one sentence in `assets/docs/review.md`'s Refinement.
7. **Tests**: doctor prints the total under a ceiling and with none; over it the line is
   `warn`, the verdict stays OK and the exit status 0; the card and the done commit give the
   total; the card warns past the ceiling and the merge still lands; a ceiling below 0 is
   refused.

## Expected size

About 20 lines of product code; tests about 40 and pages about 15, which the size does not
count.

## Risks

- **A project that names no globs** counts every tracked file but `plans/` as product.
- **The total is of the files in the commit**: an untracked file never counts, and a
  tracked generated file counts unless a glob names it.
- **The record's total is by the settings on `main` when the merge starts**, so a plan that
  changes the globs or the ceiling shows the new measure from `koryph doctor` and the next
  record.
