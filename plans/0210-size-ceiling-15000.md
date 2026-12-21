---
issue: none
spec: specs/project.md
status: draft
size: 1
files:
  - koryph.toml
  - specs/project.md
verify:
  - grep -Fxq 'ceiling = 15000' koryph.toml
  - grep -Fq 'within 15,000 lines' specs/project.md
  - make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0210: the size ceiling is 15,000

The [container](../specs/containers.md) and [test tier](../specs/test-tiers.md) specs are to be built, and
koryph is at about 11,950 of 13,000 product lines. The owner set the ceiling to 15,000 on 2026-12-21,
and asked that code and documentation growth stay closely watched and nothing be repeated without
need. It warns and refuses nothing ([engine](../specs/engine.md) F23).

## Steps

1. **`koryph.toml`:** `ceiling = 15000` under `[refinement]`.
2. **`specs/project.md`, N3:** product code is expected within 15,000 lines.

## Expected size

One product line, in `koryph.toml`.

## Risks

- **Room to grow unseen.** The size target on each plan, and the review, still judge every change.
- **`koryph.toml` is protected,** so an approver signs this plan's approval and its merge.
