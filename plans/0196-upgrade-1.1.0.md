---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - flake.nix
  - flake.lock
  - .claude/settings.json
verify:
  - nix develop --command koryph version | grep -qxF 'koryph 1.1.0'
  - nix develop --command koryph version | grep -qxF 'commit   fd10ca2a49bea82929a76da94563b00418cb7735'
  - nix develop --command cat .koryph/VERSION | grep -qxF '1.1.0 aypppmajp584'
  - nix develop --command koryph doctor | grep -qE '^ok +harness:claude$'
  - nix develop --command make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0196: koryph runs on 1.1.0

koryph's dev shell takes `v1.0.0`, and the owner released `v1.1.0` on 2026-12-19. A plan moves the
input after each release ([spec](../specs/engine.md) F7, UC15 step 2, AC10), by UC2.

## Steps

1. **The upgrade** (`flake.nix`, `flake.lock`). In the plan's worktree:

   ```sh
   nix develop --command koryph upgrade 1.1.0
   ```

   It commits the two files alone as `build(deps): koryph v1.0.0 to v1.1.0`. Neither is edited by hand.

2. **The four rules** (`.claude/settings.json`). The released binary, run on `main` before this plan,
   found two faults: `version`, which step 1 mends, and `harness:claude`, for want of four `deny` rules
   that 1.1.0's baseline holds. They go behind the two `koryph setup` rules, as in the baseline:

   ```text
   Bash(koryph onboard)
   Bash(koryph onboard *)
   Bash(nix run * onboard*)
   Bash(nix develop * koryph onboard*)
   ```

   The file limits the agents, so the owner makes this commit. The implementer prepares it as a patch.
   No other rule changes.

## The release's provenance (AC18)

On `darwin/arm64`, `github:koryph/koryph/v1.1.0#koryph` and the local build of
`fd10ca2a49bea82929a76da94563b00418cb7735` evaluate to the same derivation, and
`nix build --rebuild` of it exited 0 with no difference (N7). The job record is
`release-1.1.0-rebuild`. The tag's signature verifies against `trust/approvers`, by
[the steps users follow](../docs/user/verify.md).

## Expected size

One product line, in `flake.nix`; the lock and the settings file are not counted.

## Risks

- **The next merge runs under 1.1.0.** This plan's own merge runs under 1.0.0, the dev shell of
  `main`. The primary checkout takes 1.1.0 at its next shell entry.
- **No full suite.** No code changes; the suite passed at the release on both platforms.
