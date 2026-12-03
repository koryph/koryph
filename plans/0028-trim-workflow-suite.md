---
issue: none
spec: none
status: approved
size: 10
files:
  - tests/workflow/guardrails.sh
verify:
  - make lint
  - make test-workflow
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0028: Trim the workflow suite

From the v0.1.0 audit: one proof per contract. Runs before 0029, which changes code these tests
cover.

## Steps

1. Drop the unused `.claude` fixture.
2. Drop the positive docs-index case (`make lint` covers it; keep the orphan failure) and the
   duplicate tool probes (the outside-shell and doctor missing-tool cases cover them).
3. Drop the old-layout hook decoys; keep the `make setup` assertion.
4. Drop the same-name tag and raw all-zero SHA fixtures; keep fully qualified refs and git's
   range validation.
5. Keep staged formatting, unknown keys through doctor, the shared author rule, `read_paths`
   failure and the terminal diff comparison.

## Expected size

About 5 lines added, 51 removed.

## Risks

- A contract left without a test. The reviewer names the remaining test for each dropped one.
