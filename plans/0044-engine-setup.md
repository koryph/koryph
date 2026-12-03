---
issue: none
spec: specs/engine.md
status: approved
size: 240
files:
  - internal/engine/*
  - cmd/koryph/main.go
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0044: Setup and the generated directory in Go

Follows [0043](0043-engine-push.md): `koryph setup` installs the hook calls once per clone and
each dev-shell entry writes `.koryph/` from the binary ([spec](../specs/engine.md), Setup).
Nothing is wired in until the cutover. AC1, AC2, AC5.

## Steps

```mermaid
flowchart TD
  S[koryph setup<br/>the owner, once per clone] --> H[git directory: hooks/<br/>pre-commit, commit-msg, pre-push,<br/>pre-applypatch, applypatch-msg<br/>each: exec koryph hook name]
  E[dev-shell entry:<br/>koryph enter] --> V{.koryph/ missing, or<br/>written by another version?}
  V -- yes --> W[rewrite .koryph/:<br/>AGENTS.md, roles, docs, VERSION]
  V -- no --> N
  W --> X[.git/info/exclude lists /.koryph/]
  X --> N{hooks installed and<br/>core.hooksPath not elsewhere?}
  N -- no --> M[one line: the hooks are not enabled.<br/>Next: koryph setup]
```

1. **Why the git directory.** A generated `.koryph/hooks` exists only in a worktree whose dev
   shell was entered; in any other worktree git would find no hooks and run none. Hooks in the
   clone's common git directory serve every worktree, are never in the working tree and need
   no git setting.
2. **`koryph setup`** writes the five hook files (`#!/bin/sh`, then
   `exec koryph hook <name> "$@"`) into the common git directory's `hooks/`, executable. It
   refuses, changing nothing, when one of those files exists with other content, or when
   `core.hooksPath` is set to anything else: the owner removes what is in the way. A second
   run changes nothing and says so.
3. **`koryph enter`** is what a project's dev shell runs. It never fails the shell and prints
   nothing when all is in order. It rewrites `.koryph/` (removing what was there) when
   `.koryph/VERSION` is missing or names another version or commit, from the embedded shared
   rules, roles and docs; it adds `/.koryph/` to the common git directory's `info/exclude`
   once; and it prints one line when the hooks are not installed or `core.hooksPath` points
   elsewhere. Outside a git repository it does nothing.
4. **No path under `.koryph/` is committed.** The pre-commit check refuses a staged path under
   `.koryph/` on any branch, whatever a plan's `files:` say, unless the commit deletes it: a
   project that committed v0.3.0's copy removes it that way.
5. **The version** the binary was built with reaches the engine from `main`; `koryph version`
   stays as it is.
6. **Tests.** In a fresh clone: the first entry writes `.koryph/` with the shared rules, a
   role and a doc; `git status` is clean; setup installs the hooks and a commit then meets the
   guards, also from a second worktree that was never entered; a second run of either command
   changes nothing; setup refuses over a foreign hook and over a `core.hooksPath` set
   elsewhere; a `.koryph/` stamped with another version is rewritten and a stale file in it
   is gone; `git add -f` of a path under `.koryph/` cannot be committed, and a committed one can be
   deleted; the entry says when
   the hooks are not enabled (the suite's "the dev shell says when the hooks are off") and is
   silent outside a repository.
7. **Measurement.** The record gives the product lines added beside the shell and Go they
   replace at the cutover (the shell hook wrappers, `shell-hook.sh`, and the copy, lock and
   checksum code of `init`, `update` and `check`), and the running total.

## Expected size

About 240 lines added: product code about 90, tests about 150.

## Risks

- **A clone set up by v0.3.0 has `core.hooksPath` set to `.koryph/hooks`.** `koryph setup`
  refuses until the owner unsets it; the cutover names that step.
- **The hooks call `koryph` by name**, so a commit outside the dev shell fails where it finds
  no `koryph`. That is the refusal v0.3.0 gave outside the dev shell.
