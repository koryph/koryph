---
issue: none
spec: none
status: draft
files:
  - scripts/plan.sh
  - tests/workflow/*
verify:
  - make lint
  - make test-workflow
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0004: Trim the shared workflow

An audit of the first project's copy (2026-12-01) found parts of the workflow that cost more than they
protect. This plan trims them in the reference copy before projects install it
([0005](0005-workflow-release.md)).

## Why koryph, not Orca

These are koryph's own files; Orca has no git policy.

## Steps

1. **Trailers.** `plan.sh trailers` keeps two rules: a `Plan:` or `Issue:` trailer that
   disagrees with the branch's plan is refused, and missing ones are appended with
   `git interpret-trailers` under fixed settings. Drop the line-preservation diff and the
   placement edge cases. The worst remaining case is an odd-looking message, not a bypass.
2. **One rebase check.** `require_clean_main` and `rebase_onto_main` share one
   `rebase_in_progress DIR` helper.
3. **Test suite.**
   - Each section starts from a clean `main` with its own plan slug; no section uses a branch
     an earlier one left behind.
   - Name what each section guards instead of citing review finding numbers.
   - Trailer cases shrink to four: refused on disagreement, added when missing, kept when
     present, placed above the `commit -v` cut line.

## Expected size

About 20 lines added and 80 removed.

## Risks

Fewer trailer cases means an unusual message layout may get a misplaced trailer. The scope
guard does not read trailers, so nothing it protects depends on them.
