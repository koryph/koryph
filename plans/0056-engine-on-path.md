---
issue: none
spec: specs/engine.md
status: approved
size: 45
files:
  - flake.nix
  - tests/workflow/guardrails.sh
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
   source is only what the build reads.
2. **The dev shell** puts this tree's build on `PATH` beside what it has, stamped with its
   source's hash where the package has the commit: there a change confined to `plans/` or
   `docs/` rebuilds nothing. Its shell hook,
   the make targets and the git hooks stay v0.3.0's.
3. **The shell suite** takes the dev shell's `koryph` off `PATH` before its section on a
   project that needs no CLI, so "koryph is not on PATH" and the three assertions after it
   still prove what they say.

## What follows

Before the cutover is approved the supervisor runs the engine's read-only commands (`doctor`,
`lint`, `status`, `review`, `diff`) in this repository and compares each with the shell's
answer; a difference is fixed by its own plan first.

## Expected size

About 45 lines added: `flake.nix` about 40, the suite about 5.

## Risks

- **Every change to the Go tree rebuilds the package** at the next shell entry, in each
  worktree. The plan that pins a release tag ends that.
