---
issue: none
spec: none
status: approved
size: 35
files:
  - AGENTS.md
  - agents/roles/*
  - docs/dev/review.md
  - docs/dev/workflow.md
  - docs/decisions/0001-reboot.md
verify:
  - make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0022: Rules that keep plans small

The anti-bloat review of 2026-12-02 found the runaway rules in a page agents read only on demand,
a review loop that turned every finding into code and a test, and stacked branches that hid each
plan's size. This plan puts the owner's decisions where every harness reads them, and pays for
them by deleting the text they replace, so net lines stay near zero. Follows
[0020](0020-trim-guards.md), which edits the same files. The size gate itself is
[0015](0015-size-checks.md).

## Why koryph, not Orca

These are koryph's own working rules, later installed into projects by plan 0012.

## Steps

1. **`AGENTS.md`**, five hard rules:
   - build only what the plan's steps name: no new file, make target, option, environment
     variable, configuration key, fallback or test beyond them; if one is needed, stop and say
     so;
   - no compatibility, migration or fallback path for anything no release has shipped;
   - a plan's `size:` is its target in added lines; any session coordinating work follows
     `docs/dev/review.md`'s Supervising section;
   - guards stop an honest agent's mistake in a default setup; unusual configuration, odd paths
     or a hostile local user get one line under known limits, never code or a test;
   - no error handling, retry, logging, guard or single-use helper unless a step or the spec
     asks for it or the input is untrusted, and no refactoring of code no step names.
2. **`docs/dev/review.md`.**
   - The reviewer reports at most five findings, of three kinds:
     - an acceptance criterion is not met;
     - a guard lets through the ordinary form of a mistake (quote the command);
     - something no step names, or a second copy.
   - Each finding gives its fix's added lines and what could be deleted instead.
   - The Stopping section becomes Supervising:
     - only unmet criteria and guard let-throughs go back to the implementer, for one round,
       and everything else is dropped;
     - a fix adds a test only where none exists;
     - added lines are measured with git;
     - no stacked branches;
     - a plan is approved only when it is next to be built.
   - Delete runaway check 3 and the size bullets the gate (0015) replaces.
3. **Roles.**
   - `agents/roles/implementer.md`: step 6 becomes: before reporting, re-read your diff and
     delete anything no step names. Report git-measured added lines against `size:`; rejecting
     a finding with a reason is normal.
   - `agents/roles/reviewer.md` points at `docs/dev/review.md` instead of repeating it.
4. **`docs/dev/workflow.md`:** step 3 says a plan starts from `main`, with no stacking.
5. **Decision 0001:** add the row the first project's decision already has: no compatibility or parity
   layers before the first release.

## Expected size

About 35 lines added and 30 removed.

## Risks

Rules are only as good as the session applying them; the size gate (0015) and the audit
cadence are the checks that do not depend on reading.
