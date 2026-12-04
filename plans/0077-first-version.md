---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - VERSION
  - docs/user/install.md
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0077: the version before the first release

koryph has no published release: the owner removed the shell version's tags when the history
was rewritten ([0064](0064-engine-release.md)). The owner decided on 2026-12-04 that the
first release is `v0.1.0`.

## Steps

1. **`VERSION`** is `0.1.0`.
2. **`docs/user/install.md`**: the sample output of `koryph version` says `koryph 0.1.0`.

## Expected size

One line of product code.

## Risks

- **The tracked shell copy under `.koryph/` records 0.3.0 as installed.** If one of its
  guards compares that with `VERSION`, the implementer stops and says so.
