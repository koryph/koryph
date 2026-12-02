---
issue: none
spec: none
status: approved
size: 40
files:
  - assets/scripts/plan.sh
  - assets/scripts/review.sh
  - tests/workflow/*
  - plans/README.md
  - docs/dev/workflow.md
  - docs/decisions/0003-project-assets.md
verify:
  - make lint
  - make test-workflow
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0015: The size gate

Plans 0003 to 0017 grew to 1.7x their estimates, and three merged above twice their size with
none sent back: the 2x rule was advice. The owner decided (2026-12-02) that `make merge`
refuses an oversized plan unless the owner overrides it, and that every plan states its size.
This replaces the earlier warn-only step and the file-size lint. Follows
[0020](0020-trim-guards.md).

## Why koryph, not Orca

It is part of koryph's own merge.

## Steps

1. **`size:` is required and counts added lines** across every file the plan changes, tests and
   docs included, plan files and installed files excluded. Removal is free. `plans/README.md`
   says so in one line.
2. **`make approve` refuses a plan with no `size:`** (or one that is not a positive number),
   before signing anything.
3. **`make merge` refuses** when the lines the branch adds exceed twice `size:`, counted with
   the same function `review.sh` uses for the card, before rebasing or running any verify
   command. `OVERSIZE=<reason>` lets the owner merge anyway, and the reason goes into the
   commit that marks the plan done.
4. **Tests.** Two cases: over twice the size is refused with nothing moved, and the same branch
   with `OVERSIZE` merges, with the reason in the done commit. Plus one: approve refuses a plan
   without `size:`.
5. **Docs.** `docs/dev/workflow.md` step 6 mentions the gate in one sentence. Decision 0003's
   row on size checks says the gate refuses.

## Expected size

About 15 lines of script, 20 of tests and 5 of docs added.

## Risks

- **Twice a large plan is still large.** The audit after each release and every few plans
  watches totals.
- **Planners may inflate `size:`.** The owner reads it when signing, and the audit reports
  actual against planned.
