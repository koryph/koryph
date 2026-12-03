---
issue: none
spec: none
status: approved
size: 3
files:
  - .claude/settings.json
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0038: Creating a worktree needs no prompt here

Every plan starts with `git worktree add` and ends with `git worktree remove`, and koryph's
harness settings make the owner confirm each one. The owner asked for the prompts to stop. Creating
or removing a worktree without force moves no branch: commits in it are still guarded by the
hooks, and merging stays the owner's.

## Steps

1. In `.claude/settings.json` the two `ask` rules for `git worktree` are replaced by three that
   keep the prompt for the forms that can lose work or move a branch:
   `Bash(git worktree * --force*)`, `Bash(git worktree * -f*)` and `Bash(git worktree * -B *)`.
   Nothing is added to `allow`: for every other `git worktree` command the harness's permission
   mode decides. The baseline in `assets/harness/` keeps its two rules for other projects: the
   engine replaces them with its own command for starting a plan.

## Expected size

Three lines added, two removed.

## Risks

- **The Delegation section forbids the coordinator from changing harness permissions.** The
  owner asked for this change, approves this plan and merges it; the implementer makes the
  edit.
