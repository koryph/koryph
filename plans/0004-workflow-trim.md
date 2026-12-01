---
issue: none
spec: none
status: approved
files:
  - scripts/plan.sh
  - tests/workflow/*
  - docs/dev/workflow.md
  - docs/dev/security.md
verify:
  - make lint
  - make test-workflow
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0004: Trim the shared workflow

An audit of the first project's copy (2026-12-01) found parts of the workflow that cost more than they
protect. This plan trims them before the files become installable assets
([decision 0003](../docs/decisions/0003-project-assets.md)). First of the sequence 0004 to 0016.

## Why koryph, not Orca

These are koryph's own files; Orca has no git policy.

## Steps

1. **Trailers.** `plan.sh trailers` keeps three rules:

   - a `Plan:` or `Issue:` trailer that disagrees with the branch's plan is refused;
   - a missing `Plan:` is appended with `git interpret-trailers` under fixed settings;
   - `Issue:` is appended only when the plan's `issue:` is set to something other than `none`.

   Drop the line-preservation diff and the placement edge cases. The worst remaining case is an
   odd-looking message, not a bypass.

2. **One rebase check.** `require_clean_main` and `rebase_onto_main` share one
   `rebase_in_progress DIR` helper.

3. **Test suite.**

   - Each section starts from a clean `main` with its own plan slug; no section uses a branch
     an earlier one left behind.
   - Name what each section guards instead of citing review finding numbers.
   - The write uses fixed settings that override per-clone and per-key trailer configuration
     (`--if-missing add`, `--where end`), so no clone setting can suppress `Plan:`.
   - Trailer cases shrink to five: refused on disagreement, `Plan:` added when missing, kept
     when present, placed above the `commit -v` cut line, and no `Issue:` when the plan has
     none.

4. **Docs.** `docs/dev/workflow.md`: the commit-message row says `Issue:` is added only when
   set. `docs/dev/security.md`, known limits of the trailer hook:

   - adding a trailer to a `git commit -F` message may drop a `#` line that sits between
     existing trailers;
   - clones with a non-default `trailer.separators` or comment-character setting are
     unsupported. The trailers label commits; no guard depends on them.

## Expected size

About 150 lines touched: 60 added and 110 removed. Making the 17 sections independent is most
of it.

## Risks

Fewer trailer cases means an unusual message layout may get a misplaced trailer. The scope
guard does not read trailers, so nothing it protects depends on them.
