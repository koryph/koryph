---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - flake.nix
  - flake.lock
verify:
  - nix develop --command koryph version | grep -qxF 'koryph 0.3.0'
  - nix develop --command koryph version | grep -qxF 'commit   50eb5fe6cd9c601a5a57e932c5358b2cfdb34f9e'
  - nix develop --command cat .koryph/VERSION | grep -qxF '0.3.0 8wxdadix2mfy'
  - out=$(nix develop --command make stats) && printf '%s\n' "$out" | grep -qxF 'koryph stats' && printf '%s\n' "$out" | grep -qE '^version +project .*, koryph 0\.3\.0$'
  - "nix develop --command sh -c 'out=$(koryph doctor) && echo \"$out\" | grep -qxF \"ok    version: 0.3.0 8wxdadix2mfy\" && echo \"$out\" | grep -qxF \"ok    harness:claude\"'"
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0114: koryph runs on 0.3.0

koryph's dev shell takes `v0.2.0`, and `v0.3.0` is released: a plan moves the input after each
release ([spec](../specs/engine.md) F7, UC15 step 2, AC10) by UC2. Until it does, the
repository's own `make stats` has no target ([stats](../specs/stats.md) UC3): 0.2.0's
`.koryph/koryph.mk` lacks it. This plan holds the release's provenance (F4, N7, AC18).

```mermaid
flowchart LR
  U[0.2.0's koryph upgrade 0.3.0:<br/>flake.nix and flake.lock, one commit] --> E[next dev-shell entry:<br/>0.3.0 rewrites .koryph/]
  E --> D[koryph doctor exits 0<br/>and reports 0.3.0]
  E --> S[make stats runs koryph stats]
  D -->|koryph merge, under 0.2.0's guards| M[main: the primary checkout's<br/>next entry runs 0.3.0]
  S --> M
```

## Steps

1. **The state before, recorded.** In the `plan/0114-upgrade-0.3.0` worktree, with the hooks
   enabled and the primary checkout clean on `main`, the dev shell is still 0.2.0's. The
   implementer records `.koryph/VERSION`, which is `0.2.0 84fjvnw7s3af`, that `make stats`
   exits 2 with `No rule to make target 'stats'`, and the whole output and exit status of
   `nix develop --command koryph doctor`: exit 0 with `ok    version: 0.2.0 84fjvnw7s3af`.

2. **The upgrade** (`flake.nix`, `flake.lock`). 0.2.0 has `koryph upgrade`, so the dev shell's
   own `koryph` runs it in the worktree:

   ```sh
   nix develop --command koryph upgrade 0.3.0
   ```

   It rewrites the one string that names koryph's repository at a release tag, locks it,
   commits the two files alone as `build(deps): koryph v0.2.0 to v0.3.0` and prints
   `upgraded: koryph v0.2.0 to v0.3.0`. The lock's release node is
   `50eb5fe6cd9c601a5a57e932c5358b2cfdb34f9e` at `v0.3.0`, with 0.2.0's input nested under it.
   Neither file is edited by hand, and nothing else in `flake.nix` changes.

3. **The update, observed** (UC2 steps 2 and 3). The next `nix develop` in the same worktree,
   in the same setup as step 1, runs 0.3.0's `koryph enter`; every `verify:` command passes
   and the implementer reports their output, with `git status` clean. The implementer records
   the whole output of `nix develop --command koryph doctor` again: exit 0, with the lines
   `ok    version: 0.3.0 8wxdadix2mfy` and `ok    harness:claude`.

4. **Regression checks**, run in the worktree after step 3 and reported:
   `nix develop --command make lint` and `nix develop --command make test` pass. Neither
   asserts this plan's change, so neither is a `verify:` command.

No setting changes: from 0.2.0 to 0.3.0 the installed assets change only
`.koryph/docs/workflow.md` and the `stats` target of `.koryph/koryph.mk`, the harness baseline
not at all, and 0.3.0's doctor prints `ok    harness:claude` over this repository's settings.
No spec line changes: AC5, AC10, AC18 and stats AC31 are ticked.

## How it is verified

Each `verify:` command fails on `main` today, where the dev shell runs 0.2.0.

| Command                  | Asserts                                                                                             | Scratch clone of `main` | The same after step 2           |
| ------------------------ | --------------------------------------------------------------------------------------------------- | ----------------------- | ------------------------------- |
| the two `koryph version` | the dev shell's `koryph` is 0.3.0, built from the tagged commit                                     | exit 1                  | exit 0                          |
| `.koryph/VERSION`        | entry rewrote `.koryph/` (UC2 step 2)                                                               | exit 1                  | exit 0                          |
| `make stats`             | the include's `stats` target echoes and runs `koryph stats`, which reports koryph 0.3.0 (stats UC3) | exit 2                  | exit 0                          |
| `koryph doctor`          | doctor exits 0 and prints the version line (UC2 step 3) and Claude's                                | exit 1                  | exit 1; both lines were printed |

A throwaway clone cannot show doctor passing: it has no hooks, its plan is not on its `main`
and its own checkout is on the plan's branch. Steps 1 and 3 hold that evidence, from the
worktree itself.

## The release's provenance (AC18)

On `darwin/arm64`, the build from the tag, `github:koryph/koryph/v0.3.0#koryph`, and the local
commit-addressed build, `git+file:` at `50eb5fe6cd9c601a5a57e932c5358b2cfdb34f9e`, evaluate to
the same derivation, `/nix/store/m1z511h6fr4s52bjs5m7liid93qq1yl0-koryph-0.3.0.drv`, and the
same store path, `/nix/store/1jf9za01swzzx3vkh1xysrhpm089c1n0-koryph-0.3.0`. `nix build --rebuild` of that derivation, run through the tag's reference, exited 0 with no difference
reported: two builds of the commit are identical (N7). It prints:

```text
koryph 0.3.0
commit   50eb5fe6cd9c601a5a57e932c5358b2cfdb34f9e
date     2026-12-08T06:20:53Z
source   8wxdadix2mfy
go       go1.27.4
system   darwin/arm64
nixpkgs  e713fda5ec9fad59317d86214b1ee646a11896ea
```

The tag `v0.3.0` on `origin` (`cf9add9`) names that commit.

## After the merge, the coordinator checks by hand

A new dev-shell entry in the primary checkout on `main`: `koryph version` prints the block
above, `.koryph/VERSION` is `0.3.0 8wxdadix2mfy`, `git status` is clean, `make stats` exits 0
and `koryph doctor` exits 0, ending `installation OK: a refusal is policy, not breakage`.

## Expected size

One line of product code: the input's string in `flake.nix`, one added for one removed, as in
[0105](0105-upgrade-0.2.0.md). `flake.lock` is uncounted.

## Risks

- **Every `verify:` command enters the worktree's dev shell itself**, because the shell that
  starts it, the supervisor's or `koryph merge`'s, still has 0.2.0.
- **The merge itself runs under 0.2.0** (UC15 step 1): the primary checkout moves at its next
  entry after the merge.
- **The doctor command of `verify:` is the runner's**: `harness:claude` is printed only for a
  user whose settings list `claude`, and doctor exits 0 only while the primary checkout is on
  `main` with nothing uncommitted. `koryph merge` re-runs `verify:` in the owner's same setup,
  where both hold.
- **A worktree made before the merge keeps 0.2.0** until its branch holds the new input.
