---
issue: none
spec: specs/project-assets.md
status: approved
size: 40
files:
  - .koryph/*
  - Makefile
  - flake.nix
  - .claude/settings.json
  - docs/dev/*
verify:
  - nix run git+ssh://git@github.com/koryph/koryph?ref=refs/tags/v0.2.0#koryph -- check .
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0014: koryph runs on its own release

koryph's own commits are guarded by the working copy under `assets/`, so a broken edit to a hook
or script guards the very commit that broke it. This plan makes koryph a project like any other:
its guard rails are the installed last release. Follows [0013](0013-release.md).

## Why koryph, not Orca

This is koryph adopting its own assets.

## Steps

```mermaid
flowchart LR
  A[assets/<br/>next version] -->|tested by the suite| S[CLI built<br/>from the tree]
  R[released CLI v0.2.0] -->|koryph init| K[.koryph/]
  K -->|Makefile include,<br/>hooks, dev shell| G[guards koryph's<br/>own commits]
```

1. **Install.** In this plan's worktree run `koryph init .` with the CLI built from tag `v0.2.0`
   (`nix run git+ssh://git@github.com/koryph/koryph?ref=refs/tags/v0.2.0#koryph -- init .`).
   It writes `.koryph/`, `lock.toml` and `SHA256SUMS`. Commit this first, alone.
2. **Switch.**
   - `Makefile` includes `.koryph/workflow.mk` instead of `assets/workflow.mk`.
   - `flake.nix`: the dev shell takes the tools of both `.koryph/nix/tools.nix` (what guards
     koryph) and `assets/nix/tools.nix` (what the next version needs), and its hook runs
     `.koryph/nix/shell-hook.sh .koryph/hooks`.
   - `.claude/settings.json` denies edits under `.koryph/`.
3. **Hooks.** After the merge the owner runs `make setup`, which points `core.hooksPath` at
   `.koryph/hooks`; `make doctor` reports the old path until then, so it is not a `verify:`.
   `koryph check` runs with the released CLI: one built from this tree has the same `VERSION` but
   newer assets, and would report every changed file.
4. **Docs.** `docs/dev/architecture.md`: koryph's guards come from its installed release;
   changing them means changing `assets/`, releasing, then a `koryph update` plan here.
   `docs/dev/testing.md`: the suite tests `assets/` through a CLI built from the working tree,
   never through `.koryph/`.

The suite needs no change: it already builds the CLI from the working tree and installs into a
throwaway clone.

## Expected size

About 40 lines of koryph's own, plus the installed `.koryph/` (left out of the size count).

## Risks

- **A fix to a guard takes a release to reach koryph itself.** That delay is the point: a guard
  is tested and released before it guards anything.
- **v0.2.0 lacks 0012's doctor checks**, so koryph's own doctor runs without them until a
  `koryph update` plan after the next release.
