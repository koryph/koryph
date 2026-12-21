---
issue: none
spec: specs/engine.md
status: approved
size: 170
files:
  - internal/workflow/merge.go
  - internal/workflow/drop.go
  - internal/plan/plan.go
  - internal/plan/record.go
  - internal/cli/commands.go
  - internal/cli/merge_test.go
  - assets/docs/workflow.md
  - assets/docs/orca.md
  - assets/docs/rebase.md
  - docs/user/review.md
  - specs/engine.md
skills: []
verify:
  - make lint
  - |-
    o=$(go test -count=1 -v -run '^(TestMerge|TestMergeDelegate|TestMergeSize)$' ./internal/cli) || { printf '%s\n' "$o"; exit 1; }
    for name in \
      TestMerge/a_clean_worktree_that_has_the_branch_is_removed_with_the_branch \
      TestMerge/a_worktree_with_an_untracked_file_keeps_the_branch_and_is_named \
      TestMerge/a_branch_checked_out_in_the_clone_itself_is_kept_naming_it \
      TestMerge/a_branch_being_rebased_is_kept_with_its_worktree \
      TestMerge/merging_a_done_plan_again_deletes_its_leftover_branch_at_the_recorded_tip \
      TestMerge/a_leftover_that_moved_from_the_recorded_tip_is_kept \
      TestMerge/a_done_commit_without_Branch_keeps_the_refusal_and_names_the_deletion_for_the_owner \
      TestMerge/an_unsigned_done_commit_naming_the_tip_deletes_nothing \
      TestMergeDelegate/the_same_key_is_refused_with_main_unchanged_while_the_setting_is_owner/a_done_commit_signed_by_a_delegate_the_merge_did_not_allow_deletes_nothing \
      TestMergeDelegate/a_delegate_merges_without_confirming_when_autonomy.merge_on_main_is_delegate/the_retry_deletes_a_branch_whose_done_commit_the_delegate_signed
    do printf '%s\n' "$o" | grep -qE -e "^ *--- PASS: $name \(" || { echo "not passed: $name"; exit 1; }; done
  - test "$(grep -c '^- \[x\] AC32:' specs/engine.md)" -eq 1
  - make test
  - nix develop --command koryph doctor
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0208: merge removes a clean worktree and deletes the merged branch

`koryph merge` deletes `plan/<slug>` only when no worktree has it checked out. A plan is always built in a worktree, so
the branch nearly always stays, and the merge prints `remove it when done: git branch -D plan/<slug>`. An agent cannot
do that: `git branch -d` refuses, because `main` holds rebased copies of the commits, and `-D` is the owner's. In the
autonomous modes the branches pile up. This plan lets the merge remove a clean worktree and delete the branch, and
lets a second `koryph merge <slug>` delete a branch the first one had to leave. Checked against `main` at `362a106`,
which holds 0207.

```mermaid
flowchart TD
  D[done commit, with Branch: tip] --> T{branch still at tip,<br/>no rebase of it?}
  T -->|no| K1[kept: moved or being rebased]
  T -->|yes| W{a worktree has it?}
  W -->|no| X[branch deleted]
  W -->|the clone's own checkout| K2[kept, named]
  W -->|changes in it| K3[kept, naming the files]
  W -->|clean, checked again| R[git worktree remove] -->|checked again| X
  R -->|git refuses| K4[kept, in git's words]
  K2 & K3 & K4 --> A[cleared later: koryph merge slug again]
  A --> T
```

## Decided before this plan

- **By the owner, 2026-12-21,** typed in the coordinating session; no time was recorded: "koryph must be able to
  delete branches after they've been merged. This is important for the autonomous modes." Then two answers, relayed
  by the coordinating session:
  - Asked what `koryph merge` should do when the merged branch is checked out in a worktree, the owner chose "Remove a
    clean worktree (Recommended)": a worktree with no uncommitted or untracked changes is removed with
    `git worktree remove`, never forced, and the branch is deleted at the tip the merge read. A worktree with changes
    is left alone and named, and the branch kept. Orca's worktrees are treated the same way.
  - Asked how branches already left behind should be cleaned up, the owner chose "Merge records the tip
    (Recommended)": the done commit gains a `Branch:` line with the branch's tip before the rebase. `koryph merge <slug>` run again on a done plan deletes a leftover still at that tip, with the same worktree handling, and
    nothing else. A done commit without the line leaves the branch to the owner, once; the refusal says so.
- **By the owner, later on 2026-12-21,** three answers relayed by the coordinating session; no time was recorded:
  - Asked whether the second run should trust `Branch:` only in a signed done commit, the owner chose "Yes, signed
    only (Recommended)": the done commit counts only when it is signed by a key in `trust/approvers` or
    `trust/delegates` on `main`.
  - Asked whether the second run in owner mode should ask for confirmation, the owner chose "No confirmation
    (Recommended)": it leaves `main` as it is and deletes only what the signed merge named.
  - Asked how a merge that lands but keeps the branch should exit, the owner chose "0, with a line (Recommended)":
    the line is on standard output, and the merge, having moved `main`, exits 0.
- **By the coordinating session, open to the owner's change:**
  - The clone's own checkout is never removed. `koryph merge` runs on `main`, so the checkout it runs from never has
    the branch; a worktree that holds that checkout's directory is not removed either.
  - The second run, which does nothing else, refuses (exit 3) when it keeps the branch.
  - No decision record: this finishes a step the merge already has ([decision 0004](../docs/decisions/0004-engine.md)).
- **By the coordinating session, from the plan's first review (round 1, triaged):** no lock. `dropBranch` checks the
  rebase state, the worktree's checkout and the branch's tip again just before each change; a race past that is a
  known limit, as in F26. A `Branch:` counts only in the commit that marked the plan done, accepted by the merge's own
  authority rules as well as the owner's signature rule.

## Open plans

None is approved on `main` at `362a106`.

## Spec

The spec text is on `main` with this plan: `specs/engine.md` UC6
(preconditions, step 4, 1g, 1k, 4a, 4b, criteria), F27, AC29 and AC32; `specs/go-structure.md` F16's `merge` row;
`specs/orca.md` UC3 step 6, its flowchart and the clean-up row. The branch's last commit ticks AC32, so
`specs/engine.md` is the only spec in `files:`.

## Design

### The record

- **`Branch:`.** The done commit's message gains `Branch: <orig>` after `Independence:`, before `Oversize:`. `orig`
  is the full id `branchTip` read, the one `tipNow` checks again before the fast-forward. It is recorded with or
  without a rebase. The trailer block stays one paragraph, so `%(trailers:key=Branch,valueonly)` reads it.

### `dropBranch`, moved to `internal/workflow/drop.go`

`dropBranch(r, o, c, slug, tip string) (kept report.Refusal, gone bool, err error)`: `gone` once the branch is
deleted; otherwise `kept` says why, and `err` is a failure of git that is no refusal. No lock: each change is
preceded by a fresh check. In order:

1. **A rebase in progress.** `planWorktree(r, slug)` reports one: kept, `plan/<slug> is being rebased in <wt>`, Next
   `koryph rebase --abort <slug>, then koryph merge <slug> again`. Its worktree is not touched.
2. **Moved.** `tipNow` is not `tip`: kept, `plan/<slug> moved from <tip12>, where the merge left it`, Next
   `the owner deletes it: git branch -D plan/<slug>` (owner). Its worktree is not touched.
3. **The worktree.** `planWorktree`'s path, as `%(worktreepath)` gives it. None: go to 7.
4. **Never removed.** The worktree is the clone's own checkout (the directory above `r.Common`), or `r.Top` is inside
   it (`filepath.Rel` without `..`): kept, `plan/<slug> is checked out in <wt>, the clone's own checkout`, Next
   `switch <wt> to another branch or detach it (git -C <wt> switch --detach), then koryph merge <slug> again`.
5. **Clean or not.** `git -C <wt> status --porcelain=v1 -z --no-renames`, untracked files counted, ignored ones not:
   any entry keeps it, `<wt>, which has plan/<slug> checked out, has changes in <files>`, Next
   `move what is needed out of <wt> and restore the rest, then koryph merge <slug> again`. The plan is done, so
   committing them on the branch is no way out: it would move the branch from its tip.
6. **Removal.** Just before it, again: `git -C <wt> symbolic-ref --quiet HEAD` is `refs/heads/plan/<slug>`, and
   `tipNow` is `tip`; else step 1 or 2's outcome, or kept with `<wt> no longer has plan/<slug> checked out`. Then
   `git worktree remove <wt>`, no `--force`. When git refuses (a locked worktree, a submodule, a directory gone),
   kept with git's words, Next `fix what git reports, then koryph merge <slug> again`. Removed: `removed <wt>, the worktree of plan/<slug>` on standard output.
7. **The branch.** Just before it, again: `planWorktree` finds no worktree that has the branch or rebases it; else
   kept as in 1, or `plan/<slug> is checked out in <wt> now`. Then `update-ref -d <ref> <tip>`: git deletes it only
   at `tip`. When that fails, `tipNow` is read again: moved, step 2's outcome; still at `tip`, a failure in git's
   words.

A race past the last check is a known limit, stated in F27 as F26 states its own: the branch can be checked out or
moved in the moment before git changes it. No commit is lost: the tip is in the done commit's `Branch:`.

**The two callers.** The merge (after the done commit, `main` moved): a kept branch prints `merged, but plan/<slug> is kept: <why>. Next: <next>` on standard output, a git failure the same line with git's words, then `merged. Push when ready: koryph push`; exit 0 either way. That replaces today's `checked out or has moved` line. The second run:
a kept branch returns the `report.Refusal` value, Why `plans/<slug>.md on main has status: done, so it is already merged, but plan/<slug> is kept: <why>`, exit 3; a git failure is returned as it is, exit 4.

### The second run on a done plan

- **Where, reading the plan once.** In `Merge`, after `RequireSlug` and `RequireCleanMain` and before the note, the
  independence and the key: `tipNow`. No branch: `branchTip`'s refusals as today, the plan's file read once there
  (AC29's paths: a done plan is merged; no plan, or a draft, even a malformed one, has no branch). A branch:
  `plan.Read`, once. `status: done`: the second run, below. Otherwise the merge goes on, and the approval check is
  `plan.RequireApproved(r, p, c)`, the body of `plan.Approved` split off it, on that plan; `Approved` stays for
  `koryph rebase`. A slug with no branch now meets the missing-branch refusal before the missing note's; both exit 3.
- **The record,** `plan.MergedTip(r, slug) (string, error)` in `record.go`, empty when no record counts:
  - The newest line of `git log --first-parent --format='%H %s' <r.MainID> -- plans/<slug>.md` that
    `plan.DoneRecord` matches with `<slug>`.
  - It marked the plan done: it changes `plans/<slug>.md` alone, and that by its status line alone, to
    `status: done`; the numstat and `-U0` diff checks that `Approved` runs for `status: approved`, shared as one
    function.
  - The merge's authority accepts it, as `koryph push` checks it: `requireDone(r, id, first, slug, trailer)`, unchanged.
    `first` is the plan's first commit, found as `RequireRecord` finds it: walking back from the done commit's first
    parent along the first-parent history, the run of commits whose `Plan:` trailer names the plan (`plan.Of`); with
    none, the done commit itself. So `Base:` must be the parent of that first commit before the policy, trust lists and
    plan at `Base:` judge the signature: a delegate's key counts only where the merge was delegated there, for files
    reaching no protected path, without `Oversize:`. A refusal there means no record counts.
  - The owner's rule as well: `r.SignedBy` accepts it against `trust/approvers` and `trust/delegates` on `main`.
  - `Branch:` holds exactly one value, a full object id (40 or 64 hex digits).
- **No record counts:** `plan.RefuseMergedKept(r, slug)`, `RefuseMerged`'s Why, its Next `its done commit records no Branch: koryph can trust, so the owner deletes plan/<slug> once: git branch -D plan/<slug>; koryph push, if origin lacks it; further work takes a new plan` (owner).
- **Else** `dropBranch(r, o, c, slug, <Branch:>)`. Gone: `deleted plan/<slug>, which its merge left at <id12>` on
  standard output, exit 0. `main` is not touched, nothing is signed, and in owner mode nothing is asked (the owner's
  decision).

### Help and docs

- **`internal/cli/commands.go`:** `merge`'s operands become `PLAN [NOTE]`, and its help gains: `On a plan already done, NOTE may be left out: it deletes the branch the merge had to leave, when the done commit's Branch: names its tip.`
- **`assets/docs/workflow.md`.** The supervisor's start is at 32,736 of its 32,768 bytes, so the two changes add 25
  bytes together:
  - Step 6, `` ...when it has none) and `Independence:` trailers.\n   It deletes `plan/<slug>` unless a worktree has it checked out or it has moved since. The note `` becomes `` ...when it has none), `Independence:` and `Branch:` (its tip)\n   trailers. It deletes the branch at that tip, with a clean worktree that has it. The note `` (+6).
  - The confirmation rule, `An owner-mode merge or push,` becomes `` An owner-mode push, or merge that moves `main`, ``
    (+19).
- **`assets/docs/orca.md`** (in no role's start), as `specs/orca.md`: the clean-up row's pitfall becomes `End every session and job in the worktree before the merge, which removes it when clean; remove a given-up plan's with git`,
  and the flowchart's `close the terminals, settle the Tasks, remove the worktree` becomes `close the terminals, end the jobs, settle the Tasks; the merge removes the worktree`.
- **`assets/docs/rebase.md`,** after `and says where.`: `` `koryph merge` removes that worktree, as any clean one that has the branch. ``
- **`docs/user/review.md`,** `## Merging`, at the end: `` End every session and job in the plan's worktree before the merge: it removes a clean worktree that has the branch and deletes the branch. When it has to keep them it says why, and `koryph merge <slug>` run again, without a note, finishes once that is cleared. A plan merged before koryph recorded `Branch:` leaves its branch to you, once: `git branch -D plan/<slug>`. ``

### Decision 0001

No new command, lane, lock or state: the merge's own step finishes, and the record is one more trailer in the
commit it already writes.

## Steps

One commit for the code and its tests, one for the docs, one that ticks AC32. Run `koryph fmt` on each changed file.

1. **`internal/plan/record.go`.** `MergedTip`, which finds the plan's first commit and calls `requireDone`.

2. **`internal/plan/plan.go`.** `RequireApproved` split off `Approved`, the shared status-line check, and
   `RefuseMergedKept`, sharing `RefuseMerged`'s Why.

3. **`internal/workflow/drop.go`,** new, with the SPDX header: `dropBranch` moved from `merge.go` and rewritten as
   above, and the second run.

4. **`internal/workflow/merge.go`.** The reordered start, the `Branch:` line, the two outcomes after the done commit,
   and `dropBranch`'s old body removed.

5. **`internal/cli/commands.go`.** The operands and the help sentence.

6. **Tests,** each behaviour once, in the existing rigs. Statuses and channels by `r.split`; every tip read before the
   merge that moves it; fresh slugs, none used in the file today. Each new subtest fails before steps 1 to 4:

   | Subtest                                                                                                                                                                              | Fixture and check                                                                                                                                                                                                                                                                                                                   | Before the change                              |
   | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------- |
   | `TestMerge`'s exact message of the done commit, `TestMergeDelegate`'s and `TestMergeSize`'s exact trailers                                                                           | each `want` gains `Branch: <tip>`, the tip read before that merge (for `c`, after its last commit, not `seen`)                                                                                                                                                                                                                      | no such line                                   |
   | a clean worktree that has the branch is removed with the branch                                                                                                                      | today's `h` (`wt-h`, clean): replaces `it stays where it was, and the merge says how to remove it`; status 0, `plan/h` gone, `wt-h` gone from `worktree list` and from disk, `removed <wt-h>` on standard output                                                                                                                    | branch and worktree stay                       |
   | a worktree with an untracked file keeps the branch and is named                                                                                                                      | plan `keep` behind, in `wt-keep` with an untracked `notes.txt`: status 0, `main~1` the rebased tip, `plan/keep` at its old tip, `wt-keep` there, the `merged, but` line on standard output naming `wt-keep` and `notes.txt`                                                                                                         | the old `git branch -D` line                   |
   | a branch checked out in the clone itself is kept naming it                                                                                                                           | its own `newRepo`: the clone on `plan/home`, the merge run from a linked worktree on `main` (`r.command`, its `Dir` changed); status 0, `plan/home` kept, the line names the clone's path and `switch --detach`                                                                                                                     | the old line                                   |
   | a branch being rebased is kept with its worktree                                                                                                                                     | plan `rebasing` kept by its merge (an untracked file), the file removed, a commit on `main` changing the branch's file, then `git -C <wt> rebase main` run by the test, which stops at the conflict (`koryph rebase` refuses a done plan): `koryph merge rebasing`, status 3, the Why names the rebase, refs and worktree unchanged | deleted, or refused as already merged          |
   | merging a done plan again deletes its leftover branch at the recorded tip                                                                                                            | `keep` after `notes.txt` is removed: `koryph merge keep` without a note, status 0, the `deleted` line on standard output, `plan/keep` and `wt-keep` gone, `main` unchanged                                                                                                                                                          | refused as already merged                      |
   | a leftover that moved from the recorded tip is kept                                                                                                                                  | plan `moved` kept as `keep` was, then a commit on `plan/moved` in its worktree (`--no-verify`) and the file removed: status 3, the Why holds `already merged` and the move, Next `git branch -D plan/moved` (owner); branch and worktree stay                                                                                       | today's refusal text                           |
   | a done commit without Branch keeps the refusal and names the deletion for the owner                                                                                                  | plan `old` approved, `plan/old` in a worktree, then on `main` a done commit for `old` signed with the approver's key as `TestMerge` signs by hand, no `Branch:`: status 3, the full text, branch and worktree stay (AC29's checked-out case)                                                                                        | today's Next, without the `git branch -D` step |
   | an unsigned done commit naming the tip deletes nothing                                                                                                                               | plan `forged`, as `old`, its done commit unsigned and holding a valid `Base:` (the parent of the plan's first commit) and `Branch: <plan/forged's tip>`: status 3, `RefuseMergedKept`'s text, branch and worktree stay. Without the signature checks it would delete them                                                           | today's refusal text                           |
   | `TestMergeDelegate`, in the row `the same key is refused with main unchanged while the setting is owner`: a done commit signed by a delegate the merge did not allow deletes nothing | after that row's refused merge, a done commit made by hand with a valid `Base:` and `Branch: <tip>`, signed with the delegate key: status 3, `RefuseMergedKept`'s text, the branch stays                                                                                                                                            | today's refusal text                           |
   | `TestMergeDelegate`, in the row `a delegate merges without confirming when autonomy.merge on main is delegate`: the retry deletes a branch whose done commit the delegate signed     | the row's branch in a worktree with an untracked file, so its delegated merge keeps it; the file removed, `koryph merge d` without a note: status 0, the branch and the worktree gone                                                                                                                                               | refused as already merged                      |

   `merging a done plan again says it is merged, with its branch deleted or checked out` keeps `c` and `h`, both now
   without a branch. `TestRebase`'s tests stay as they are. No test of a locked worktree or of a race past the last
   check: git's words and its compare-and-delete cover them.

7. **Docs,** the text above.

8. **Specs.** Tick AC32 in `specs/engine.md`.

After this merges, each branch of a plan merged before it, this plan's own included when the merge runs a koryph
without it, is the owner's to delete once. The owner lists them with
`git for-each-ref --format='%(refname:short)' 'refs/heads/plan/'` and runs `git branch -D <branch>` for each one
whose plan is done.

## Why koryph, not Orca

Orca neither merges nor tracks a plan's branch. git can remove a worktree and delete a branch, but an agent's
`git branch -D` is the owner's by policy, rightly: it deletes any branch. koryph deletes one branch, only at the
tip its signed record names, and only a worktree with nothing to lose.

## What the tests do not show

That no process still works in a removed worktree (Risks). Orca's view of a removed worktree. A race past the last
check.

## Expected size

`size: 170` added product lines, counted from the design; about 27 are removed, so the product total grows by about
143:

| Where                        | Added | Removed | What                                                                                                 |
| ---------------------------- | ----- | ------- | ---------------------------------------------------------------------------------------------------- |
| `internal/workflow/drop.go`  | 95    | 0       | `dropBranch`'s seven steps, their re-checks and lines; the second run                                |
| `internal/plan/record.go`    | 40    | 0       | `MergedTip`: the record, the status change, the plan's first commit, both signature rules, `Branch:` |
| `internal/plan/plan.go`      | 15    | 5       | `RequireApproved`, the shared status-line check, `RefuseMergedKept`                                  |
| `internal/workflow/merge.go` | 17    | 22      | the reordered start, the trailer, the two outcomes; `dropBranch`'s 19 lines go                       |
| `internal/cli/commands.go`   | 3     | 1       | the operands and the help sentence                                                                   |

Tests about 200 lines, docs about 20. The product total goes from 11,678 to about 11,821 of the 13,000 ceiling, an
advisory figure, measured on `main` at `362a106`, where `koryph doctor` reports 11,678.

## Risks

- **A session still in the worktree.** git cannot tell that a harness, a terminal or a job still runs there. A clean
  worktree is removed under it, and its next command fails in a directory that is gone; it had no changes. The docs
  say to end every session and job in the worktree before the merge; a session that writes a file before then keeps
  the worktree, as a change.
- **A race past the last check.** Another session can check the branch out, move it or start a rebase in the moment
  before git changes it. Each change is preceded by a fresh check, and no commit is lost: the done commit names the
  tip. A known limit, as F26's.
- **Orca's view.** Orca may still list a worktree git removed, or keep terminals open in it, until it reads git's
  list again. koryph writes nothing of Orca's. If Orca locks its worktrees, git refuses to remove them and the line
  says so in git's words.
- **Ignored files go.** `git worktree remove` deletes files git ignores, such as `.koryph/` and build output. koryph's
  job records live in the common git directory and stay. A user who keeps work in ignored files there loses it: a
  known limit, stated in F27.
- **A forged record.** A done commit made by hand on `main` could name any tip. It counts only when it marked the plan
  done and the merge's authority rules and the owner's signature rule both accept it.
- **Older done commits.** The branches they left stay the owner's, once (Steps, after the merge).
