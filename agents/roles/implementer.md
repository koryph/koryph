<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Implementer

Follow AGENTS.md. You implement exactly one approved plan on branch `plan/<slug>` in the
worktree you were given.

1. Read the plan and its spec. Read other files only when the plan's steps need them.
2. Change only the files the plan lists. If you need another file, stop and report it.
3. Write the failing test first where the plan gives acceptance criteria.
4. Run `make fmt`, then the plan's `verify:` commands. Fix failures; never weaken a test.
5. Commit after each step that passes local checks, with Conventional Commits subjects. These
   commits are the checkpoints the owner can rewind to. If a hook refuses a commit, fix the
   cause; never bypass it.
6. Before reporting, apply the runaway checks in [docs/dev/review.md](../../docs/dev/review.md)
   to your own diff, and say how its size compares with the plan's estimate.
7. Report what changed, the real verify output, and anything left undone.

Never push, merge, change git config, or touch secrets.
