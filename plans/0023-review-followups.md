---
issue: none
spec: none
status: approved
size: 6
files:
  - assets/scripts/review.sh
  - docs/user/review.md
  - agents/roles/implementer.md
verify:
  - make lint
  - make test-workflow
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0023: Review follow-ups

Three one-line gaps found while reviewing 0015, 0021 and 0022.

## Steps

1. **`review.sh`:** the card's ratio divides added lines by `size:`, as the gate does, so a
   deletion plan no longer looks oversized. The `+added -removed` totals stay.
2. **`docs/user/review.md`:** the `OPEN=term` row says it needs `delta` (the dev shell has it);
   the plain `git diff` fallback is gone since 0021.
3. **`agents/roles/implementer.md`:** step 6 deletes anything no step **or the spec** names, so
   input checks the spec asks for survive the re-read.

## Expected size

About 3 lines added, 3 replaced.

## Risks

None beyond the card test's expected text, which step 1 updates if it names the ratio.
