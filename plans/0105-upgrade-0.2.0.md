---
issue: none
spec: specs/engine.md
status: draft
size: 1
files:
  - flake.nix
  - flake.lock
  - .claude/settings.json
  - specs/engine.md
verify:
  - nix develop --command make lint
  - nix develop --command make test
  - nix develop --command koryph version | grep -qx 'koryph 0.2.0'
  - nix develop --command koryph version | grep -qx 'commit   1334f56584735bdf04fe9ae81125006be8698c2e'
  - nix develop --command cat .koryph/VERSION | grep -qx '0.2.0 84fjvnw7s3af'
  - "nix develop --command koryph doctor | grep -qx 'ok    version: 0.2.0 84fjvnw7s3af'"
  - nix develop --command koryph doctor | grep -qx 'ok    harness:claude'
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0105: koryph runs on 0.2.0

koryph's dev shell takes `v0.1.0`, and `v0.2.0` is released: a plan moves the input after each
release ([spec](../specs/engine.md) F7, UC15 step 2, AC10). The move is the first update of a
project between two releases (UC2, AC5), and this plan holds the release's provenance (F4, N7,
AC18).

```mermaid
flowchart LR
  S[.claude/settings.json takes<br/>the setting 0.2.0's baseline adds] --> U[the release's koryph upgrade 0.2.0:<br/>flake.nix and flake.lock, one commit]
  U --> E[next dev-shell entry:<br/>0.2.0 rewrites .koryph/]
  E --> D[koryph doctor reports 0.2.0]
  D --> T[specs/engine.md ticks AC5]
  T -->|koryph merge, under 0.1.0's guards| M[main: the primary checkout's<br/>next entry runs 0.2.0]
```

## Steps

1. **`.claude/settings.json`** gains `"disableSkillShellExecution": true` after `$schema`, where
   `assets/harness/claude/settings.json` has it. 0.2.0's baseline holds that setting and 0.1.0's
   did not: the release's binary, run on `main`, prints

   ```text
   FAIL  harness:claude: .claude/settings.json does not set disableSkillShellExecution to true.
   ```

   and names no missing rule, so every permission rule of the baseline is already there. This
   is the plan's first commit, made under 0.1.0, whose doctor does not read the setting.

2. **The upgrade** (`flake.nix`, `flake.lock`). The dev shell's `koryph` is 0.1.0, which has no
   `upgrade`, so the release's own package runs it, from the worktree's dev shell so that the
   commit's hooks find `koryph`:

   ```sh
   nix develop --command nix run github:koryph/koryph/v0.2.0#koryph -- upgrade 0.2.0
   ```

   It rewrites the one string that names koryph's repository at a release tag, locks it,
   commits the two files alone as `build(deps): koryph v0.1.0 to v0.2.0` and prints
   `upgraded: koryph v0.1.0 to v0.2.0`. Neither file is edited by hand, and nothing else in
   `flake.nix` changes.

3. **The update, observed** (UC2 steps 2 and 3). The next `nix develop` in the worktree runs
   0.2.0's `koryph enter`. The implementer reports `.koryph/VERSION`, the whole output of
   `koryph doctor` and of `koryph version`, and which `.claude/agents/koryph-*.md` entry
   removed there.

4. **`specs/engine.md`** ticks AC5 and drops its `Missing:` line. No other line of the spec
   changes: AC18 is ticked, and its record for this release is below.

## The release's provenance (AC18)

Before the tag, the package built from commit `1334f56584735bdf04fe9ae81125006be8698c2e` on
`darwin/arm64` was `/nix/store/x93jlssrmdhh9p3157g3nm1kqlfnqrcq-koryph-0.2.0`, and
`nix build --rebuild` of its derivation exited 0 with no difference reported: two builds of the
commit are identical (N7). It printed:

```text
koryph 0.2.0
commit   1334f56584735bdf04fe9ae81125006be8698c2e
date     2026-12-07T16:01:56Z
source   84fjvnw7s3af
go       go1.27.4
system   darwin/arm64
nixpkgs  e713fda5ec9fad59317d86214b1ee646a11896ea
```

The tag `v0.2.0` on `origin` names that commit, and the package built from
`github:koryph/koryph/v0.2.0` is the same store path and prints the same.

## What starts a role after the upgrade

0.2.0's first `koryph enter` in a checkout removes the `.claude/agents/koryph-<role>.md` files
0.1.0 wrote there, and writes none (F12, AC11). From then on:

- `koryph role <role> [<plan>]` composes the shared rules, the pages the role reads first, the
  role's page and, with a plan, its task, and becomes the role's harness with that text in its
  arguments ([starting a role](../docs/user/config.md#starting-a-role)). In Claude Code the
  role, and each role its page `starts:` that the user's settings run there, is passed as
  `--agents`: the supervisor's session has `koryph-implementer` as a sub-agent, and
  `koryph-reviewer` when the reviewer is Claude Code's.
- `koryph brief <role> [<plan>]` prints the same text and starts nothing.
- A session koryph did not start has no koryph role and no `koryph-<role>` sub-agent type.

## After the merge, the coordinator checks by hand

This merge is the first use of 0.2.0. Nothing is built for these checks; a failure is a finding
against the release.

1. **The entry.** A new dev-shell entry in the primary checkout on `main`: `koryph version`
   prints the block above, `.koryph/VERSION` is `0.2.0 84fjvnw7s3af`, the six
   `.claude/agents/koryph-*.md` are gone and `git status` is clean.
2. **Doctor is clean.** `koryph doctor` prints no `FAIL` line and ends `installation OK`, with
   `ok    version: 0.2.0 84fjvnw7s3af`, `ok    skills: none` and `ok    harness:claude`.
3. **A role is started.** `koryph brief supervisor <plan>` prints the instructions and the task
   of the next approved plan, and `koryph role supervisor <plan>` starts its harness: the
   session follows the role with no file under `.claude/agents/`, and it starts the plan's
   implementer and reviewer.
4. **A plan goes through approve and merge.** The next plan the owner approves is approved
   with 0.2.0's `koryph approve`, built in a worktree made after this merge, and merged and
   pushed with 0.2.0's `koryph merge` and `koryph push`. The coordinator records the approval
   and done commits and the done commit's trailers.

## Expected size

One line of product code: the input's string in `flake.nix`, one line added for one removed,
as [0100](0100-version-0.2.0.md) changed one. [0081](0081-pin-first-release.md) added 4 there
to introduce the input. `flake.lock` and `.claude/settings.json` (one line) are uncounted, and
the spec loses a line.

## Risks

- **Every `verify:` command enters the worktree's dev shell itself**, because the shell that
  starts it, the supervisor's or `koryph merge`'s, still has 0.1.0. `koryph lint` of the
  release's binary passes on `main` today.
- **The merge itself runs under 0.1.0** (UC15 step 1): the primary checkout moves at its next
  entry after the merge.
- **AC5 ends "nothing else is needed to update"**, and step 1 is needed for a clean doctor.
  The plan reads it as what the new baseline asks of the project, which doctor names, and
  not as part of the update; the owner may leave AC5 open instead.
- **Editing `.claude/settings.json` asks the owner**, by the project's own rule for harness
  settings.
- **The two doctor lines of `verify:` are the implementing user's**: `harness:claude` is
  printed only for a user who lists `claude`, as the owner's settings do.
- **A worktree made before the merge keeps 0.1.0** in its dev shell until its branch holds
  the new input: 0103's and 0104's, if they are not merged first. `koryph merge` then runs
  0.2.0 over a branch built under 0.1.0.
- **The drafts 0018 and 0093 also list `.claude/settings.json`**; neither is approved.
