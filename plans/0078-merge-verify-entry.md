---
issue: none
spec: specs/engine.md
status: approved
size: 10
files:
  - internal/engine/*
  - assets/docs/workflow.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0078: the merge's verify worktree is entered

When `main` has moved, `koryph merge` rebases the plan in a temporary worktree and runs its
`verify:` commands there. That worktree has no `.koryph/`, so a command such as `make lint`
fails in a project whose Makefile includes `.koryph/koryph.mk`
([spec](../specs/engine.md), F6; found by the review of
[0054](0054-engine-self-hosting.md)).

## Steps

```mermaid
flowchart LR
  M[koryph merge, main has moved] --> W[temporary worktree,<br/>plan rebased]
  W --> G[.koryph/ written there,<br/>as entry writes it]
  G --> V[verify: commands run]
```

1. **`koryph merge`** writes `.koryph/` in the temporary worktree after the rebase and before
   the first `verify:` command, with the code entry uses: the same files and stamp, and
   entry's refusal, which is made when `.koryph/` there differs from what this build writes
   and the rebased commit tracks files under it. It writes no role definitions there and
   prints nothing about hooks.
2. **`assets/docs/workflow.md`**: the merge step says the temporary worktree gets `.koryph/`
   before `verify:` runs.
3. **Tests**: after `main` has moved, a plan whose `verify:` is `test -f .koryph/koryph.mk`
   merges, and one whose rebased commit tracks a file under `.koryph/` is refused with
   `main` unchanged.

## Expected size

About 10 lines of product code: one helper shared by entry and the merge, and its call.

## Risks

- **A commit that tracks an exact copy of this build's `.koryph/` is not refused**, at entry
  or here: nothing would be replaced, and the commands find the include.
- **Until [0054](0054-engine-self-hosting.md) merges, this repository tracks `.koryph/`**, so
  a merge here that has to rebase is refused by step 1. Only 0054 is waiting, and its tip
  tracks nothing there.
