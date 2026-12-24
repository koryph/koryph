---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - flake.nix
  - flake.lock
skills: []
verify:
  - nix develop --command koryph version | grep -qxF 'koryph 1.3.0'
  - nix develop --command koryph version | grep -qxF 'commit   8dc8792e0acd8b8a85e549d676c7703903216b01'
  - nix develop --command cat .koryph/VERSION | grep -q '^1\.3\.0 '
  - nix develop --command koryph doctor
  - nix develop --command make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0224: koryph runs on 1.3.0

koryph's dev shell takes `v1.2.0`, and the owner released `v1.3.0` on 2026-12-24. A plan moves the input after each
release ([spec](../specs/engine.md) F7, UC15 step 2), by UC2.

## Steps

1. **The upgrade** (`flake.nix`, `flake.lock`). In the plan's worktree:

   ```sh
   nix develop --command koryph upgrade 1.3.0
   ```

   It commits the two files alone as `build(deps): koryph v1.2.0 to v1.3.0`. Neither is edited by hand.

1.3.0 adds no rule to the Claude baseline, and koryph's own project defines no action yet.

## Expected size

One product line, in `flake.nix`; the lock is not counted.

## Risks

- **The next merge runs under 1.3.0.** This plan's own merge runs under 1.2.0, the dev shell of `main`. The primary
  checkout takes 1.3.0 at its next shell entry.
- **No full suite.** No code changes; the suite passed at `8cf6e30`, whose code the tag holds.
