---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - flake.nix
  - flake.lock
  - specs/releases.md
verify:
  - nix develop --command koryph version | grep -qxF 'koryph 1.2.0'
  - nix develop --command koryph version | grep -qxF 'commit   fddd7786b3a9a81a52bf768e37fa1781811ca4c4'
  - nix develop --command cat .koryph/VERSION | grep -qxF '1.2.0 c6kmqhrkr5iw'
  - nix develop --command koryph doctor
  - nix develop --command make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0220: koryph runs on 1.2.0

koryph's dev shell takes `v1.1.0`, and the owner released `v1.2.0` on 2026-12-22. A plan moves the input after each
release ([spec](../specs/engine.md) F7, UC15 step 2, AC10), by UC2.

## Steps

1. **The upgrade** (`flake.nix`, `flake.lock`). In the plan's worktree:

   ```sh
   nix develop --command koryph upgrade 1.2.0
   ```

   It commits the two files alone as `build(deps): koryph v1.1.0 to v1.2.0`. Neither is edited by hand.

2. **The criteria the release proved** (`specs/releases.md`). Tick AC4, AC6 and AC15, by the record below. AC5 stays
   open: it needs a state without commits that change the version.

`.claude/settings.json` needs no rule. The released binary's `koryph doctor`, run on `main`, passes `harness:claude`: the
rules for the host pool are there, and those for `koryph rebase` are not asked for where the merge is delegated.

## The release's record

On 2026-12-22, for `v1.2.0` at `fddd778`:

- **AC4:** the published, immutable release holds its notes, `koryph-1.2.0.tar.gz` and its bundle. The certificate names
  the repository's `release.yml` at `refs/tags/v1.2.0`. The archive names the tagged commit and equals `git archive` of it.
- **AC6:** the [verification page](../docs/user/verify.md)'s command passes, and is refused for a changed archive, another
  tag, another commit and a run by hand.
- **AC15:** the workflow run again skipped signing and publishing, and left the release's id, files and times as they were.
  The run by hand of `v1.1.0` published nothing. The failing tags are `TestReleaseTagCheck`'s.
- **Engine AC18, N7:** two builds of the commit on `darwin/arm64` are identical, and `github:koryph/koryph/v1.2.0#koryph`
  has their store path. The tag's signature verifies against `trust/approvers`.

## Expected size

One product line, in `flake.nix`; the lock is not counted.

## Risks

- **The next merge runs under 1.2.0.** This plan's own merge runs under 1.1.0, the dev shell of `main`. The primary
  checkout takes 1.2.0 at its next shell entry.
- **No full suite.** No code changes; the suite passed at `cd525b5`, and only a line of a spec changed before the tag.
