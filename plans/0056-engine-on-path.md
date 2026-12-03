---
issue: none
spec: specs/engine.md
status: approved
size: 30
files:
  - flake.nix
verify:
  - make lint
  - make test
  - make package
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0056: The engine on the dev shell's PATH

Follows [0055](0055-engine-diff-view.md) and precedes the [cutover](0052-engine-cutover.md):
the dev shell gains `koryph`, built from this tree, and nothing calls it yet
([spec](../specs/engine.md), AC1). The shell merges the cutover and runs its `verify:` from
`main`'s dev shell, so the engine has to be on that `PATH` before the make targets call it.

## Steps

```mermaid
flowchart LR
  T[this tree: go.mod, go.sum,<br/>cmd, internal, assets, VERSION] --> P[nix build .#koryph<br/>the binary, wrapped with its tools]
  P --> D[dev shell PATH: koryph]
  M[make targets, git hooks] --> S[v0.3.0 shell, unchanged]
```

1. **The package** wraps the binary so `git`, `gitleaks`, `ssh-keygen`, `delta`, `shfmt`,
   `nixfmt` and `mdformat` (with the two plugins v0.3.0 used) come first on its `PATH`. Its
   source is only what the build reads, so a change to a plan or a doc rebuilds nothing.
2. **The dev shell** puts this tree's package on `PATH` beside what it has. Its shell hook,
   the make targets and the git hooks stay v0.3.0's.

## What follows

Before the cutover is approved the supervisor runs the engine's read-only commands (`doctor`,
`lint`, `status`, `review`, `diff`) in this repository and compares each with the shell's
answer; a difference is fixed by its own plan first.

## Expected size

About 30 lines added, all in `flake.nix`.

## Risks

- **Every change to the Go tree rebuilds the package** at the next shell entry, in each
  worktree. The plan that pins a release tag ends that.
