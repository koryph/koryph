---
issue: none
spec: specs/project-assets.md
status: approved
files:
  - .koryph/*
  - .githooks/*
  - Makefile
  - flake.nix
  - VERSION
  - .claude/settings.json
  - tests/workflow/*
  - docs/dev/workflow.md
  - docs/dev/testing.md
verify:
  - koryph check
  - make doctor
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0014: koryph runs on its own release

koryph becomes a project like any other: its guard rails are the installed `v0.1.0`, not the
working copy under `assets/`. Starts after the owner has released `v0.1.0`
([0013](0013-release.md)) and installed that CLI.

## Why koryph, not Orca

This is koryph adopting its own assets.

## Steps

1. **Install.** Run `koryph init` in this plan's worktree with the released CLI. It writes
   `.koryph/` and keeps every existing seed. Commit this first.
2. **Switch.**
   - `Makefile` includes `.koryph/workflow.mk` instead of `assets/workflow.mk`.
   - `flake.nix` imports the tool lists of both `.koryph/nix/tools.nix` (what guards koryph)
     and `assets/nix/tools.nix` (what the next version needs).
   - `.claude/settings.json` denies edits under `.koryph/`.
   - `VERSION` becomes `0.2.0-dev`.
3. **Remove the forwarders.** Delete `.githooks/` in the last commit. After the merge the
   owner runs `make setup`, which points `core.hooksPath` at `.koryph/hooks`.
4. **Tests.** The suite keeps testing `assets/` through a CLI built from the working tree. Add
   one case: with `core.hooksPath` at `.koryph/hooks`, an edit to `assets/hooks/pre-commit`
   that would refuse everything does not affect a commit.
5. **Docs.** `docs/dev/workflow.md`: koryph's own rules come from its installed release;
   changing them means changing `assets/`, releasing, then a `koryph update` plan here.
   `docs/dev/testing.md`: what the suite builds and installs.

## Expected size

About 30 lines of koryph's own changed, plus the installed `.koryph/` (about a thousand lines,
never edited).

## Risks

- **Hooks are off between the merge and `make setup`.** The last commit removes the
  forwarders, so `core.hooksPath` points at nothing until the owner runs `make setup`.
  `make doctor` and the dev shell's notice both report it.
- **A fix to a guard takes a release to reach koryph itself.** That delay is the point: a
  guard is tested and released before it guards anything.
