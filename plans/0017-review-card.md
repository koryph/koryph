---
issue: none
spec: specs/review-flow.md
status: approved
size: 450
files:
  - assets/scripts/*
  - assets/workflow.mk
  - assets/nix/tools.nix
  - tests/workflow/*
  - plans/README.md
  - docs/dev/workflow.md
  - docs/user/*
  - upgrade/pending/*
verify:
  - make lint
  - make test-workflow
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0017: Review card and a one-step merge

The first half of the [review flow](../specs/review-flow.md): the review card, its terminal
diff, the implementer's note, and a `make merge` that verifies after rebasing instead of
stopping. Covers AC1 to AC6. Follows [0009](0009-doctor.md); the editor and Rex bindings are
[0018](0018-review-bindings.md).

## Why koryph, not Orca

Reviewing and merging a signed plan is koryph's governance. Orca's diff views know neither
plans nor their approvals.

## Steps

1. **Expected size in the plan.** Plans may carry `size: <lines>` in their front matter: the
   lines they expect to add plus remove. `plans/README.md` documents it, and this plan uses
   it. The merge warning past twice the size stays in [0015](0015-size-checks.md).

2. **`assets/scripts/review.sh` and `make review P=<slug>`.** It reads only and prints the card
   from the spec:

   - expected size against actual added plus removed lines, installed files excluded;
   - the changed files, each marked against the plan's `files:` on `main`;
   - the commits;
   - limits added (lines added under a `Known limits` heading anywhere in the diff);
   - the rebase state;
   - the note;
   - the approval line with the short commit id.

   Numbers come from git. The note is shown under "claims".

3. **The note.** `make review-note P=<slug> FILE=<path>` attaches a Markdown file as a git note
   on the branch tip, under `refs/notes/koryph`, replacing any earlier one. The implementer
   and the supervisor write verify results, review rounds and surprises there. Notes are
   local; nothing pushes `refs/notes/*`.

4. **Terminal view.** `make review P=<slug> OPEN=term` follows the card with
   `git diff main...plan/<slug>` through `delta` in side-by-side mode. `delta` joins
   `tools.nix`.

5. **Review worktree.** `make review P=<slug> OPEN=worktree` creates a detached worktree of the
   branch tip under `$(git rev-parse --git-common-dir)/koryph-review/<slug>`, soft-reset to the
   merge base with `main`, so its staged changes are exactly the change. `make review-done P=<slug>` removes it. Neither the branch nor `main` moves. [0018](0018-review-bindings.md)
   opens this worktree in an editor.

6. **One-step merge.** When the branch is behind `main`, `plan.sh merge` still rebases it in its
   worktree, then:

   - runs each `verify:` command from the plan on `main` in that worktree, inside the dev shell,
     showing the output;
   - on any failure, stops with the failing command and its output, as today;
   - on success, re-checks scope, signatures, authors and linearity on the rebased commits,
     prints the card, and asks for confirmation as today.

   `CONFIRM=<id>` still has to match the tip after the rebase, so a stale id is refused.

7. **Tests.**

   - The card's sizes, file marks, limits and rebase state match a constructed branch.
   - Without a note the card says so; with one it shows the note under claims.
   - The review worktree's staged diff equals `git diff main...plan/<slug>` after `main` moves,
     and `review-done` leaves the branch tip unchanged.
   - A behind branch with passing verify commands merges in one run with the right `CONFIRM`.
   - With a failing command it stops, names the command, and `main` does not move.
   - A `CONFIRM` that names the pre-rebase tip is refused.

8. **Docs.** `docs/user/review.md` (indexed): the card, the three views, the note, the merge.
   `docs/dev/workflow.md` step 6 describes the one-step merge.

9. **Upgrade note.** Projects gain `make review`; nothing to change.

## Expected size

About 300 lines added (review.sh about 120, merge changes about 40, tests about 120) and 30
removed.

## Risks

- **Verify commands run inside `make merge`.** They are the plan's own commands, already
  reviewed and signed, run on the owner's command. A plan whose `verify:` is slow makes the
  merge slow; the output streams.
- **Limits detection is textual.** It finds lines added under a `Known limits` heading, the
  convention koryph's docs use. A limit written elsewhere is missed, so the card says where it
  looked.
- **The note is a claim.** The card labels it, and every number beside it comes from git.
