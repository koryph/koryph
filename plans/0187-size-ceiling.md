---
issue: none
spec: specs/project.md
status: approved
size: 1
files:
  - koryph.toml
  - specs/project.md
verify:
  - grep -Fxq 'ceiling = 13000' koryph.toml
  - grep -Fq 'within 13,000 lines' specs/project.md
  - make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0187: the size ceiling is 13,000

koryph 1.0.0 holds 10,411 product lines, over its ceiling of 10,000, so `koryph doctor` and every
merge record warn each time and the warning says nothing new. An independent analysis of 1.0.0 found
about 97% of those lines serve behaviour a spec requires, with no dead code and no large duplicate. The
owner set the ceiling to 13,000 on 2026-12-18. It warns and refuses nothing
([engine](../specs/engine.md) F23).

## Steps

1. **`koryph.toml`:** `ceiling = 13000` under `[refinement]`.
2. **`specs/project.md`, N3:** product code is expected within 13,000 lines.

## Expected size

One product line, in `koryph.toml`.

## Risks

- **Room to grow unseen.** The size gate on each plan, and the review, still judge every change.
- **`koryph.toml` is protected,** so an approver signs this plan's approval.
