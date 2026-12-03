<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Engine: one Go tool that projects consume

**Status:** planned. Why each choice was made: [decision 0004](../docs/decisions/0004-engine.md).
[Project assets](project-assets.md) describes v0.3.x until this spec's cutover plan merges.

## Problem

v0.3.0 copies its hooks, scripts and rules into every project and then needs a lock, checksums
and five commands to keep the copies honest. Its guards are shell, its CLI is Go, and some logic
exists in both. A project can edit what governs it, and a review found the copy machinery held
most of the defects.

## Behaviour

```mermaid
flowchart LR
  K[koryph repository<br/>Go engine, signed release tag] -->|flake input,<br/>pinned by flake.lock| D[project dev shell<br/>koryph on PATH]
  D -->|koryph setup| G[.koryph/ generated, git-ignored<br/>rules, roles, docs, hook calls]
  D -->|git hooks call koryph hook| C[commit guards]
  D -->|koryph approve, merge,<br/>push, review, doctor| W[the workflow]
  P[project, tracked:<br/>koryph.toml, trust/, plans/,<br/>specs/, AGENTS.md pointer] --> C & W
  E[enhancement request<br/>in koryph's tracker] --> K
```

- **One binary.** Every guard, check and workflow step is a `koryph` command written in Go. Git
  hooks are one-line calls to `koryph hook <name>`. No shell or make logic ships.
- **Consumed, never changed.** A project tracks only what it owns: `koryph.toml`, `trust/`, its
  plans and specs, its `AGENTS.md` (which points at the shared rules) and its harness settings.
  Nothing of koryph's is committed in a project.
- **Distribution.** A project's flake takes koryph at a release tag and puts the package in its
  dev shell; `flake.lock` pins it. Updating koryph is updating that input, through a plan like
  any other change. Homebrew, apt and other package managers: **Status:** planned, for
  bootstrapping a project that has no flake yet.
- **Setup.** The owner runs `koryph setup` once per clone; it points `core.hooksPath` at
  `.koryph/hooks`. Each dev-shell entry writes `.koryph/` from the binary's embedded files (the
  shared agent rules, roles, docs and the hook calls) when it is missing or another version
  wrote it, and says when the hooks are not enabled. The directory is git-ignored.
- **Guards.** The guard rails keep the behaviour [workflow](../assets/docs/workflow.md) lists.
  One is added: `koryph push` refuses a commit on `main` that has no approved plan and touches a
  file outside `workflow.direct_on_main`, which closes `git cherry-pick` and `git revert`.
- **Doctor.** `koryph doctor` changes nothing. It reports the version in use, the hooks path,
  the trust lists, `koryph.toml`, the project's pointer to the shared rules and the harness
  baseline rules, and its verdict and exit status agree.
- **Network.** The binary holds no network client. Only `koryph push` and `koryph remote` run
  `git` or `ssh` against another machine.
- **Self-hosting.** koryph's own repository takes its last release as a flake input, so a
  change to the engine guards nothing until it is released.

### Constraints

- At parity the engine's product code (tests excluded) is no larger than v0.3.0's 2,464 lines
  of Go, shell, make, Nix and harness baselines, measured by git.
- A guarded commit stays under the two-second budget of
  [decision 0001](../docs/decisions/0001-reboot.md).

## Acceptance criteria

- [ ] AC1: a project whose flake takes koryph as an input has `koryph` in its dev shell; in a
  fresh clone the first shell entry writes `.koryph/`, `koryph setup` enables the hooks, and a
  second run of either changes nothing.
- [ ] AC2: after setup `git status` is clean, and no path under `.koryph/` can be committed.
- [ ] AC3: every assertion of v0.3.0's workflow suite has a Go test of the same behaviour, and
  the tests pass on `aarch64-darwin`, `x86_64-linux` and `aarch64-linux`.
- [ ] AC4: `koryph push` refuses a cherry-picked or reverted commit on `main` that touches a
  file outside `workflow.direct_on_main`.
- [ ] AC5: with the flake input moved to a newer tag, the next dev-shell entry rewrites
  `.koryph/` and `koryph doctor` reports the new version; nothing else is needed to update.
- [ ] AC6: `koryph doctor` changes nothing, reports a crashing check as `FAIL`, and its verdict
  and exit status agree.
- [ ] AC7: the binary links no network client (`go list -deps` shows no `net/http`), and no
  command other than `push` and `remote` runs `git` or `ssh` against another machine.
- [ ] AC8: the tests need no terminal, no network and no host configuration, and every clock
  they read is injected.
- [ ] AC9: at the cutover no shell script, hook script or make include ships, and the product
  code is within the size constraint.
- [ ] AC10: koryph's repository runs on its own last release through its flake input.

## Out of scope

- Package-manager builds, until the flake path is released.
- The Orca plugin and launching harness sessions ([decision 0001](../docs/decisions/0001-reboot.md)).
- Containers and test tiers ([containers](containers.md), [test tiers](test-tiers.md)).
- Windows.
