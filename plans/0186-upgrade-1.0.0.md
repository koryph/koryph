---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - flake.nix
  - flake.lock
verify:
  - nix develop --command koryph version | grep -qxF 'koryph 1.0.0'
  - nix develop --command koryph version | grep -qxF 'commit   ab8045c4f4654d78851f13804ac352cabfb6b896'
  - nix develop --command cat .koryph/VERSION | grep -qxF '1.0.0 07gw2qq6ijqz'
  - nix develop --command make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0186: koryph runs on 1.0.0

koryph's dev shell takes `v0.3.0`, and the owner released `v1.0.0` on 2026-12-18. A plan moves the
input after each release ([spec](../specs/engine.md) F7, UC15 step 2, AC10), by UC2. From then on
koryph's own work runs under the guards it ships.

## Steps

1. **The upgrade** (`flake.nix`, `flake.lock`). In the plan's worktree:

   ```sh
   nix develop --command koryph upgrade 1.0.0
   ```

   It rewrites the one string that names koryph's repository at a release tag, locks it and commits
   the two files alone as `build(deps): koryph v0.3.0 to v1.0.0`. Neither is edited by hand.

2. **The update, observed.** The next `nix develop` in the worktree writes `.koryph/` from 1.0.0.
   The implementer records the whole output of `koryph doctor` there. The released binary, run on
   `main` before this plan, found one fault, `version`, which this step mends; `harness:claude`,
   `config` and `trust` were `ok`, so no setting changes.

## The release's provenance (AC18)

On `darwin/arm64`, `github:koryph/koryph/v1.0.0#koryph` and the local build of
`ab8045c4f4654d78851f13804ac352cabfb6b896` evaluate to the same derivation,
`/nix/store/msc6qqd5s1j92py2m0lvd64p6g590mkq-koryph-1.0.0.drv`. `nix build --rebuild` of it exited 0
with no difference: two builds of the commit are identical (N7). The job record is
`release-1.0.0-rebuild`.

GitHub accepted the tag with no setting changed, after refusing `v0.4.0`. That fits the cause
[plan 0184](0184-version-1.0.0.md) gives, a name held by an earlier immutable release.

## Expected size

One product line, in `flake.nix`; the lock is not counted.

## Risks

- **The next merge runs under 1.0.0.** This plan's own merge runs under 0.3.0, the dev shell of
  `main`. The primary checkout takes 1.0.0 at its next shell entry.
- **No full suite.** No code changes; the suite passed at the release on both platforms.
