---
issue: none
spec: none
status: approved
size: 1
files:
  - .claude/settings.json
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0040: Restoring a file needs no prompt here

An implementer that restores a file with `git checkout` after a check, or moves between
commits in its own worktree, makes the owner confirm each command: koryph's harness settings
list `git checkout` and `git switch` under `ask`. The owner asked for the prompts to stop.

## Steps

1. In `.claude/settings.json` the four `ask` rules `Bash(git checkout)`, `Bash(git checkout *)`,
   `Bash(git switch)` and `Bash(git switch *)` are removed. Nothing is added: the harness's
   permission mode decides. A mode that asks for every unlisted command still asks; the mode
   that judges each command decides for itself and may let a forced one through. The
   baseline in `assets/harness/` keeps the four rules for other projects.

## Expected size

No line added, four removed.

## Risks

- **A forced checkout or switch discards uncommitted work, and no koryph rule asks any more.**
  The patterns that would keep a prompt for every forced spelling are many. Commits are guarded
  only on a branch that holds the hooks (`.koryph/hooks`); every owner command needs the primary
  checkout on `main`.
- **The Delegation section forbids the coordinator from changing harness permissions.** The
  owner asked for this change; the implementer makes the edit.
