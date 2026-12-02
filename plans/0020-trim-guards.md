---
issue: none
spec: none
status: approved
size: 450
files:
  - assets/scripts/*
  - assets/hooks/*
  - assets/workflow.mk
  - assets/nix/*
  - .githooks/*
  - Makefile
  - flake.nix
  - .claude/settings.json
  - AGENTS.md
  - upgrade/pending/*
  - tests/workflow/*
  - docs/*
verify:
  - make lint
  - make test-workflow
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0020: Trim the guards

A review of `main` at `6846b9f` found koryph growing the way decision 0001 warns about. Plans
0003 to 0017 changed 4,309 lines against 2,490 expected, and 37 to 41% of the added lines came
from review-fix rounds. This plan removes code that guards its own features or re-implements
what git does, without weakening any guard. It comes before [0021](0021-trim-suite.md),
[0018](0018-review-bindings.md) and the CLI plans.

## Why koryph, not Orca

These are koryph's own scripts.

## Steps

Each step keeps or adds the test that proves its guard, and removes the tests of what it
deletes.

1. **`make merge` leaves the plan branch alone.**
   - It rebases a detached copy with `--committer-date-is-author-date` and
     `-c notes.rewriteRef=refs/notes/koryph`, runs the plan's `verify:` on it, and fast-forwards
     `main` to exactly the confirmed commit. The branch is never moved.
   - After the merge it deletes `plan/<slug>` with `git branch -D` when no worktree has it
     checked out, and otherwise says the branch can be removed.
   - Delete `require_free_branch`, `advance_branch` and `rebase_in_progress` (and doctor's use
     of it), the "detach the worktree" rule and its tests, and the detach paragraphs in
     `docs/dev/workflow.md` and `docs/user/review.md`.
   - `CONFIRM` and `TIP` still name the commit `main` moves to.
2. **The author check reads principals only.** `check-author` accepts an email listed in
   `trust/approvers` or `trust/authors` and stops parsing OpenSSH validity options. An author
   email is self-declared, so expiry on it protected nothing. Approver signatures keep git's own
   expiry handling. `docs/dev/security.md` says how to remove an author: delete the line.
3. **Hooks without forwarders.**
   - koryph's `core.hooksPath` is `assets/hooks`; delete `.githooks/` in the last commit.
   - Remove `KORYPH_HOOKS` and the two-directory hook check in doctor.
   - The owner runs `make setup` once after the merge; `make doctor` reports the hooks path
     until then.
4. **No `allowed_signers` fallback.**
   - The scripts read only `trust/approvers` and `trust/authors`.
   - Remove the fallback, its tests and the upgrade note's mention.
   - A project still on `allowed_signers` adds `trust/` before installing koryph, as the
     install guide says.
5. **Pre-push scans a new ref's whole history.** Remove the narrowing that asks the destination
   which commits it has. A new ref is scanned in full: more scanning, never less.
6. **One dev-shell check.**
   - `lib.sh` checks once that the GNU tools are present (`realpath -m`), with one refusal
     naming `nix develop`.
   - The separate bash-version guard and the probe in `plan.sh` go.
7. **`make approve` uses `require_clean_main`.** Remove its own dirty-tree check and index
   rollback. On a refused signature it resets the approval commit with
   `git reset --hard HEAD~`; the tree was clean before it began.
8. **Small defects.**
   - A missing plan prints one refusal, not two.
   - A plan without `issue:` gets no `Issue:` trailer (`.issue // "none"`).
   - Doctor refuses the same keys `make approve` refuses.
   - `jq` leaves `tools.nix` and doctor's list.
   - `applypatch-msg` is one `exec`.
   - `LIB_PREFIX` comes from the script's name.
   - The trailer hook keeps `--no-divider` and drops its configuration isolation.
9. **Docs in these files.**
   - Correct the stale statements in `docs/dev/architecture.md`, `docs/dev/workflow.md`,
     `docs/dev/security.md`, `docs/user/README.md`, `docs/user/config.md` and `AGENTS.md`.
   - Remove repeats: `docs/dev/review.md` against `AGENTS.md`, and `AGENTS.md`'s command table
     against `make help`.
   - Delete known-limit paragraphs that describe only refusals.
   - Keep grouped `make help`.

## Expected size

About 400 lines removed and 50 added. `plan.sh` ends near 430 lines.

## Risks

- **Hooks are off between the merge and `make setup`.** `make doctor` and the dev shell's
  notice report it.
- **Re-signing.** Plans 0014 (its forwarder step) and 0016 (its fallback step) are amended in the
  same sitting as this plan and need the owner's approval again.
- **Reverses parts of approved plans** (0008 author expiry, 0017 branch moving). The owner
  chose this after the review.
