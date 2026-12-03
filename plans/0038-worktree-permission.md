---
issue: none
spec: none
status: approved
size: 2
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
harness settings make the owner confirm each one. The owner asked for the prompts to stop. A
worktree changes no branch that reaches `main`: commits in it are still guarded by the hooks,
and merging stays the owner's.

## Steps

1. In `.claude/settings.json`, `Bash(git worktree)` and `Bash(git worktree *)` move from `ask`
   to `allow`. Nothing else changes, and the baseline in `assets/harness/` keeps the two rules
   for other projects: the engine replaces them with its own command for starting a plan.

## Expected size

Two lines added, two removed.

## Risks

- **The Delegation section forbids the coordinator from changing harness permissions.** The
  owner asked for this change, approves this plan and merges it; the implementer makes the
  edit.
