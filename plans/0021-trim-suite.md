---
issue: none
spec: none
status: approved
size: 250
files:
  - tests/workflow/*
  - assets/scripts/review.sh
verify:
  - make lint
  - make test-workflow
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0021: Trim the workflow suite

`tests/workflow/guardrails.sh` is 1,246 lines, about 250 assertions and roughly 105 seconds per
platform, against 21 seconds for its predecessor. It proves several guards more than once and
tests inputs the owner chose to record as known limits. Follows [0020](0020-trim-guards.md).

## Steps

1. **Every security guard stays proven at least once:** scope, signed approval, trust lists,
   linear history, secret scan, author identity and installed files. That includes the cases
   where a verify list of the wrong shape must fail closed.
2. **Cut:**
   - duplicate merge cases;
   - trailer cases beyond plan 0004's five;
   - repeated doctor checks;
   - compute race cases beyond one wait-and-release;
   - same-line duplicates;
   - exotic lint and path spellings;
   - assertions on source text or exact `make help` output;
   - the 50,000-line message.
3. **Add the two missing guards:**
   - the commit-time secret scan refuses a staged secret;
   - a commit on a branch that is neither `main` nor `plan/<slug>` is refused.
4. **Faster and clearer.**
   - `draft_plan` and `start_branch` helpers replace repeated set-up.
   - Set-up commits skip hooks.
   - `set -Eeuo pipefail`, so a failing set-up step stops the suite with its line number.
   - The clone starts from `git init` rather than this repository's history.
5. **`review.sh`:** `view_term` uses `require delta`, so the fallback branch and its test go.

## Expected size

About 235 lines removed and 15 added. The suite runs in about 60 seconds per platform.

## Risks

A cut case might have been the only proof of a guard. Step 1's list is checked case by case,
and the reviewer receives the list of cuts with the guard each one duplicated.
