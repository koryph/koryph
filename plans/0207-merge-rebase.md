---
issue: none
spec: specs/engine.md
status: approved
size: 450
files:
  - internal/workflow/merge.go
  - internal/workflow/rebase.go
  - internal/git/git.go
  - internal/hook/hooks.go
  - internal/hook/precommit.go
  - internal/cli/commands.go
  - internal/cli/command.go
  - internal/cli/completion.go
  - internal/doctor/doctor.go
  - assets/harness/claude/settings.json
  - assets/koryph.mk
  - internal/cli/merge_test.go
  - internal/cli/rebase_test.go
  - internal/cli/help_test.go
  - internal/cli/doctor_test.go
  - assets/AGENTS.md
  - assets/docs/workflow.md
  - assets/docs/review.md
  - assets/roles/supervisor.md
  - assets/roles/steward.md
  - docs/user/review.md
  - docs/user/install.md
  - docs/dev/security.md
  - docs/dev/architecture.md
  - specs/engine.md
skills: []
verify:
  - make lint
  - make site-build
  - |-
    o=$(go test -count=1 -v -run '^(TestMerge|TestRebase|TestHarness|TestOperands|TestCompletion|TestHelp)$' ./internal/cli) || { printf '%s\n' "$o"; exit 1; }
    for name in \
      TestMerge/a_behind_branch_whose_middle_commit_conflicts_is_replayed_as_one_commit \
      TestMerge/main_holds_the_one_commit_then_the_done_commit \
      TestMerge/a_replay_whose_merged_content_fails_a_commit_guard_is_refused \
      TestMerge/a_rebase_that_fails_without_a_conflict_keeps_the_words_of_git \
      TestMerge/a_branch_whose_whole_change_conflicts_is_refused_naming_the_file_and_koryph_rebase \
      TestMerge/a_merge_while_the_branch_is_being_rebased_is_refused \
      TestRebase/an_unapproved_plan_or_a_bad_commit_range_is_refused \
      TestRebase/without_the_hooks_it_is_refused_but_abort_still_works \
      TestRebase/a_worktree_with_uncommitted_changes_is_refused \
      TestRebase/in_owner_mode_a_refused_confirmation_changes_nothing \
      TestRebase/with_no_worktree_holding_the_branch_it_adds_one_beside_the_clone_and_says_where \
      TestRebase/a_conflicting_commit_stops_the_rebase_naming_it_and_the_file \
      TestRebase/run_again_with_the_file_unmerged_it_is_refused_naming_the_file \
      TestRebase/a_resolution_not_staged_is_refused_naming_the_file \
      TestRebase/a_staged_path_outside_files_is_refused_by_the_commit_guard \
      TestRebase/a_resolution_is_committed_with_the_message_author_and_trailer_of_its_commit_and_stops_at_the_next_conflict \
      TestRebase/a_resolution_committed_before_an_interruption_is_continued_and_kept_once \
      TestRebase/a_commit_made_outside_koryph_during_the_rebase_is_refused_naming_the_state \
      TestRebase/a_rebase_that_fails_without_a_conflict_keeps_the_words_of_git_and_records_nothing \
      TestRebase/a_resolution_that_empties_its_commit_drops_it_with_a_line \
      TestRebase/each_kept_commit_is_on_top_of_main_and_the_range_diff_is_printed \
      TestRebase/abort_puts_the_branch_back_at_its_tip \
      TestHarness/with_merge_owner_doctor_requires_the_four_rebase_rules \
      TestHarness/with_merge_delegated_the_rebase_rules_are_not_required
    do printf '%s\n' "$o" | grep -qE -e "^ *--- PASS: $name \(" || { echo "not passed: $name"; exit 1; }; done
  - |-
    for n in 30 31; do test "$(grep -c "^- \[x\] AC$n:" specs/engine.md)" -eq 1 || exit 1; done
  - make test
  - nix develop --command koryph doctor
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0207: merge replays a conflicting branch, and koryph rebase resolves the rest

`koryph merge` rebases a branch that is behind `main` commit by commit, in a temporary worktree. When one commit
conflicts it refuses and names the owner, because an agent's `git rebase` is denied. So every conflict lands on the
owner. This plan lets koryph go on by itself in two ways: merge replays the whole change as one commit when that merges
cleanly, and a new command, `koryph rebase`, stops at each conflict for an agent to resolve. Checked against `main` at
`952c64c`, which holds 0200.

```mermaid
flowchart TD
  M[koryph merge: main has moved] --> R{rebase commit by commit}
  R -->|clean| V[verify: on the rebased tip]
  R -->|stopped at a conflicting commit| W{the whole change merges cleanly?}
  R -->|any other failure| G[refused in git's words]
  W -->|yes| O[stage it, run the commit guards,<br/>commit it as one] --> V
  W -->|no| X[refused: names the files and koryph rebase]
  X --> K[koryph rebase slug, in the plan's worktree]
  K -->|conflict| S[stops, naming the commit and files] --> A[resolve, git add] --> K
  K -->|done| E[verify and review the resolution] --> M
```

The case that brought it: `plan/0200-live-runs`. `git merge-tree --write-tree main plan/0200-live-runs` was clean
(tree `f2ff6d7`), but its commit `a0006dc` conflicts in `docs/user/config.md` with commits `main` took later, so the
merge refused, and the owner rebased that branch by hand before it merged.

## Decided before this plan

- **By the owner, 2026-12-21,** typed in the coordinating session; no time was recorded. The request: "koryph should
  be able to rebase on its own without my intervention!" Then two answers:
  - Asked what koryph merge should do itself when its rebase conflicts, the owner chose "Both (Recommended)": (a) when
    the whole change still merges cleanly with `main`, merge replays it as one commit on `main` and goes on; (b)
    otherwise a new command `koryph rebase <slug>` rebases the branch in its worktree, stops at each conflict listing
    the files, and goes on when run again after the agent resolves and stages them. Each commit is kept in (b).
  - Asked which `[autonomy]` setting allows an agent to do this, the owner chose "The merge key (Recommended)": where
    `merge = "delegate"` an agent may run both; otherwise they are the owner's.
- **By the owner, later on 2026-12-21,** answers typed in the coordinating session and relayed by it; no time was
  recorded:
  - The order of plans: 0200 merges first, rebased by the owner by hand; this plan then starts from the new `main`.
  - When no worktree holds the branch: "koryph makes one (Recommended)". It makes it at a fixed place beside the clone,
    says where on standard error, and rebases there.
  - In owner mode: "Ask, as merge does (Recommended)". The run that starts a rebase asks for confirmation; a run that
    continues after a resolution does not ask again.
  - The review after a resolution: "No, a new note (Recommended)". It is no fix cycle; the reviewer writes a new note
    that names the resolved files.
  - The one commit's subject: "Branch's first commit (Recommended)"; its body lists every subject of the branch.
- **By the coordinating session, open to the owner's change:**
  - A resolution that leaves its commit empty drops it, with a line on standard error, as git drops a commit whose
    change `main` already holds.
  - No decision record: the command is a step of the engine's merge, under decision 0004.
- **By the coordinating session, from the plan's first review (round 1, triaged):** no lock or serialization between
  merge and rebase; each re-checks the branch's tip before it changes a ref, and a race past that is a fail-closed
  limit. `specs/review-flow.md`, which describes the retired shell version, stays as it is.
- **By the owner, 2026-12-21:** the worktree koryph adds goes to `<parent of the clone>/worktrees/<slug>`, chosen over
  `<clone>-worktrees/<slug>` (Design). No page or code of koryph named a place for worktrees before.

## Open plans

None is approved on `main` at `952c64c`.

## Spec

This plan's spec text is on `main` with it: in `specs/engine.md` UC6 1h to 1j, UC17, the F15 lines on `rebase`,
F26 and AC30 and AC31; in `specs/go-structure.md` the package map, F15, AC18, F16's `rebase` row and F19. The
branch's last commit ticks AC30 and AC31, so `specs/engine.md` is the only spec in `files:`. `specs/review-flow.md`,
which describes the retired shell version, is left as it is.

## Design

### The commit guards, reused

- **The hooks keep `Branch()` as it is.** `git.Repo.Branch` still returns `(detached)` during a rebase, so
  `RequireCleanMain`, `upgrade` and `skill apply` are unchanged. A new `Rebasing(dir)` in `git.go` returns the branch
  `rebase-merge/head-name` names in the worktree at `dir` (by `--git-path`), `""` when none; merge's own temporary
  rebase is of a detached `HEAD`, whose `head-name` is `detached HEAD`, so it gives `""`.
- **Only the commit hooks use it.** In `internal/hook`, `commitBranch(r)` is `Branch()`, or the branch `Rebasing`
  names when that is `(detached)`. `checkScope` and `CommitMsg` call it in place of `Branch()`. A resolution is then
  checked as on `plan/<slug>`: scope, approval, author, secrets, format, the subject and the `Plan:` trailer.
- **One entry for the replay.** `hook.CheckCommit(r, o, slug, author, message string) error` runs the pre-commit
  checks on the staged index as on `plan/<slug>` and the commit-msg checks on `message`, refusing where they refuse.
  `PreCommit` and `CommitMsg` call the same functions; nothing is checked twice. `workflow` then imports `hook`, the
  map change in `specs/go-structure.md`.

### (a) The replay in `koryph merge`

- **Where.** `rebaseAndVerify` in `merge.go` splits in two: `replay` makes the tip in the temporary worktree, and the
  `.koryph/` write and the `verify:` loop stay as they are. The flow after it is today's: `checkCommits` on
  `base..tip`, the card, the size checks, `CONFIRM`, the fast-forward, the done commit and `dropBranch`.

- **Only at a conflict.** The commit-by-commit rebase runs first, so a branch that rebases keeps its commits. When it
  exits non-zero, merge looks at the worktree: `REBASE_HEAD` present and an unmerged path is a conflict. Anything else
  (a hook that refused, git that could not run) is refused with git's own words, as today, and no replay runs. After a
  conflict, `git -C <wt> rebase --abort`; if that fails too, `report.Undone` keeps both errors.

- **The clean merge.** `git merge-tree --write-tree --name-only --no-messages --merge-base=<fork> <main> <orig>`:
  exit 0 is clean, 1 a conflict, anything else git's failure.

- **Guards before the commit.** In the worktree, `HEAD` at `main`, `git read-tree --reset -u <tree>` stages the
  synthesized tree. `hook.CheckCommit` runs on it, through a `git.Repo` opened at the worktree, with the tip's author
  and the message below. A refusal stops the merge, `main` unchanged, the worktree removed as on every way out.

- **The commit.** `git commit-tree <tree> -p <main> -F -`, run with `GIT_AUTHOR_NAME`, `GIT_AUTHOR_EMAIL`,
  `GIT_AUTHOR_DATE` from the tip and `GIT_COMMITTER_DATE` its author date, through a small `RunEnv` in `git.go`, which
  runs git as `Run` does with variables added. The committer is the user, as in today's rebase. The same branch and
  `main` give the same id, which the owner's `CONFIRM` from the first run needs. Then
  `git -C <wt> checkout --quiet --detach <id>`, and verify runs on it.

- **The message,** for a branch like 0200's:

  ```text
  docs(plans): record the runs in Codex, Grok and Orca

  koryph merge replayed plan/0200-live-runs onto main as one commit: its commit "docs: mark the
  steward in Orca and roles in Codex and Grok as seen" conflicts with main, and the whole change
  does not.

  The branch's commits, oldest first:
  - docs(plans): record the runs in Codex, Grok and Orca
  - docs: mark the steward in Orca and roles in Codex and Grok as seen
  - docs: reopen three Grok rows and AC14 after review
  - docs: record the Grok reruns and tick AC14

  Co-Authored-By: ...
  Claude-Session: ...
  Plan: plans/0200-live-runs.md
  ```

  The trailers are `git log --reverse --format=%(trailers:only,unfold) <fork>..<orig>`, each distinct line once in
  the order it first appears. `checkCommits` ran on that range first, so `Plan:` is among them.

- **On standard error,** before the guards: `koryph merge: commit <id12> of plan/<slug> conflicts with main, but the whole change merges cleanly: replaying it as one commit`.

- **A whole conflict** is refused with the files merge-tree named: `plan/<slug> conflicts with main in <file>, <file>`,
  Next `koryph rebase <slug>, then koryph merge <slug> <NOTE> again`, `(you)` where `merge` is delegated, else
  `(owner)`.

- **The branch must not move under the merge.** At its start, and again just before `git merge --ff-only`, merge
  refuses while `planWorktree` finds a rebase of `plan/<slug>` in progress (`plan/<slug> is being rebased in <wt>`,
  Next `koryph rebase <slug> to finish it, or koryph rebase --abort <slug>`), and refuses when `plan/<slug>` no longer
  points at the tip it read (`plan/<slug> moved after the merge read it, so nothing was done`, Next `koryph merge <slug> <NOTE> again`). The second check sits beside today's check that `main` has not moved. `dropBranch` already deletes
  the branch only at that tip.

### (b) `koryph rebase <slug>`

- **Before anything else,** with today's words: a bad slug (`plan.RequireSlug`); no branch or a merged plan
  (`branchTip`); a plan not approved (`plan.Approved`, as merge reads it); no history shared with `main`; and the
  branch's commits from the merge base, by `checkCommits`, which merge runs, so that a range merge would refuse is
  never rewritten into one it would take (a merge commit flattened, a commit with no trailer). With a rebase in
  progress these were checked when it started.

- **The hooks.** `setup.HooksInstalled`, as `koryph push` checks it, is required for every run but `--abort`:
  `the hooks are not enabled in this clone, so a resolution would not be checked`, Next `koryph setup` (owner).

- **Where it runs: the worktree that has the branch.** A conflict needs a checkout that lasts between runs for the
  agent to edit, which merge's temporary worktree is not. `planWorktree` finds it: the path `for-each-ref --format=%(worktreepath)` gives for a branch checked out; else each worktree of `git worktree list --porcelain -z`
  whose `Rebasing` names `plan/<slug>`. It returns the path and whether a rebase is in progress. It runs from any
  checkout of the clone.

- **The order of a run,** so that nothing is made before it is allowed:

  1. `--abort`: with a rebase in progress, `git -C <wt> rebase --abort` and `plan/<slug> is back at <id12>`, 0; with
     none, refused: `no rebase of plan/<slug> is in progress` (you). No worktree is made.
  2. A rebase in progress: continue, below.
  3. Otherwise: the branch on top of `main` prints `plan/<slug> is on top of main already`, 0. A worktree that has the
     branch with uncommitted changes (`status --porcelain --untracked-files=no`) is refused: `<wt> has changes in <files>`, Next `commit them on plan/<slug> or restore them` (you).
  4. In owner mode, `report.Confirm` with the tip's id: `Rebase plan/<slug> onto main?`. A refusal has changed
     nothing.
  5. No worktree has the branch: `git worktree add --quiet <place> plan/<slug>`, `<place>` being
     `<parent of the clone>/worktrees/<slug>`, the clone being the primary checkout, the directory above `r.Common`.
     On standard error: `koryph rebase: plan/<slug> is checked out in no worktree: added one at <place>`. A `<place>`
     that exists is refused, naming it, Next `remove it, or check plan/<slug> out in a worktree of your own` (you).
     The worktree stays: a conflict is resolved there, and verify runs there afterwards, after `koryph enter`.
  6. `plan/<slug>` must still point at the confirmed tip, else refused: `plan/<slug> moved after it was confirmed, so nothing was rebased`. Then `git -C <wt> rebase --quiet --no-update-refs --reapply-cherry-picks <main id>`, then the stop below.

- **koryph's record of a stop.** git's own state cannot tell a resolution koryph committed from a commit made by hand
  with the same message and author, nor a conflict from another stop. So koryph keeps a small record,
  `koryph-stop` in the rebase's git directory (`--git-path rebase-merge/koryph-stop`), which git removes with the
  rebase. After each git step that moves the rebase (start, continue, skip), koryph deletes the record, then:

  - git stopped with `REBASE_HEAD` present and a path unmerged: it writes `pick <REBASE_HEAD id>` and `stop <HEAD id>`,
    and refuses with the stop's message below;
  - git failed any other way: it writes nothing and refuses with git's own words, Next `koryph rebase --abort <slug>`;
  - the rebase finished: the end, below.

  After it commits a resolution it adds `resolved <new HEAD id>` to the record before it runs `rebase --continue`.

- **Continuing,** by the record, read top to bottom; the first row that holds decides:

  | State                                         | What it does                                                                                                                                               |
  | --------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | No record, or `REBASE_HEAD` is not its `pick` | Refused, naming the state: `plan/<slug>'s rebase is in a state koryph did not record`, Next `koryph rebase --abort <slug>`                                 |
  | `HEAD` is its `resolved`                      | The resolution was committed before a run stopped: continue                                                                                                |
  | `HEAD` is not its `stop`                      | Refused, naming `HEAD`: a commit was made during the rebase outside koryph, Next `koryph rebase --abort <slug>`                                            |
  | A path unmerged                               | Refused, naming the files (`diff --name-only --diff-filter=U -z`)                                                                                          |
  | A change not staged                           | Refused, naming the files: a commit would leave them out                                                                                                   |
  | The index differs from `HEAD`                 | `git -C <wt> commit --quiet -C REBASE_HEAD`: the hooks run, the commit keeps the message, trailers, author and date; the record gains `resolved`; continue |
  | The index equals `HEAD`                       | The resolution emptied the commit: `koryph rebase: commit <id12> is empty once resolved: dropped` on standard error, then `git rebase --skip`              |

  `--skip` therefore runs only at a stop koryph recorded, with `HEAD` where git stopped, no path unmerged, nothing
  unstaged and the index equal to `HEAD`. Continuing is `git -C <wt> -c core.editor=true rebase --continue`; the
  resolution is committed already, so git edits no message, and the setting only keeps a run without a terminal from
  waiting on an editor. It changes no hook. koryph never passes `--no-verify` or `-n`. With `--reapply-cherry-picks`,
  git drops a commit only when it becomes empty on top of `main`, not one whose copy `main` holds (a copy `main` later
  reverted would otherwise vanish); no other commit is dropped.

- **A stop** (exit 3): `refused the rebase: commit <id12> <subject> of plan/<slug> conflicts with main in <file>, <file>. Next: resolve each file in <wt>, keeping both sides' intent, git add it, then koryph rebase <slug> again; or koryph rebase --abort <slug> (you)`, `(owner)` where `merge` is the owner's.

- **The end** (exit 0), on standard output: `rebased plan/<slug> onto main at <id12>. Before the merge, run verify: again and have the reviewer read: git range-diff main <old12> plan/<slug>`. The old tip is read from
  `rebase-merge/orig-head` before each continue, or is the tip on the first run.

- **Autonomy.** `c.Autonomy["merge"]` decides, as merge reads it: the owner's confirmation at step 4, and the
  baseline's deny rules, which `koryph doctor` requires while `merge` is `owner`. Continue and abort runs ask nothing.
  Nothing is signed: the merge after it signs.

- **The CLI.** One entry in the command table: `rebase`, operands `PLAN`, flag `--abort`, its help naming `CONFIRM`,
  `KORYPH_DEBUG` and the statuses. `completionScript` adds, for a command with flags and a plan operand at word `n`,
  the pattern for word `n+1` too, so `koryph rebase --abort <TAB>` completes slugs.

- **Make and harness rules.** The include gains `rebase: ## Rebase plan/P onto main in its worktree; the owner's unless [autonomy] delegates the merge (P=slug [A=--abort])` with `koryph rebase $(A) $(P)`, and `rebase` in
  `.PHONY` after `merge`. The baseline gains `Bash(koryph rebase)`, `Bash(koryph rebase *)`, `Bash(make rebase)` and
  `Bash(make rebase *)`. Doctor reads the step from the rule's second word; `rebase` maps to `merge` there. koryph's
  own `.claude/settings.json` does not change: its `merge` is delegated.

### Decision 0001

A new command is a mechanism, so it needs this plan. It adds no lane, daemon, lock or state of its own: it runs git's
rebase in a worktree, and the state between runs is git's. No decision record: it is a step of the engine's merge
within [decision 0004](../docs/decisions/0004-engine.md).

## Steps

One commit for the code and its tests, one for the docs, one that ticks AC30 and AC31. Run `koryph fmt` on each
changed file.

01. **`internal/git/git.go`.** `Rebasing(dir)` and `RunEnv`.

02. **`internal/hook/precommit.go`, `internal/hook/hooks.go`.** `commitBranch`, and `CheckCommit` over the functions
    `PreCommit` and `CommitMsg` already run.

03. **`internal/workflow/merge.go`.** The conflict test of the failed rebase, the replay with its guards, the
    whole-conflict refusal, the progress line, and the two re-checks before the fast-forward.

04. **`internal/workflow/rebase.go`,** new, with the SPDX header: `Rebase(r, o, slug string, abort bool) error` and
    `planWorktree`.

05. **`internal/cli/commands.go`, `internal/cli/command.go`, `internal/cli/completion.go`.** The entry, `runRebase`
    and the completion after a flag.

06. **`internal/doctor/doctor.go`.** The `rebase` to `merge` mapping.

07. **`assets/harness/claude/settings.json`, `assets/koryph.mk`.** The four rules, the target and `.PHONY`.

08. **Tests,** in the same commit; each behaviour once, at the command's level, in the existing rigs:

    | Test                    | Subtests                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
    | ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
    | `TestMerge`             | the six named in `verify:`                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
    | `TestRebase` (new file) | the sixteen named in `verify:`                                                                                                                                                                                                                                                                                                                                                                                                                                              |
    | `TestHarness`           | two new rows. With `merge` owner, settings that are the new baseline less its four rebase rules: doctor lists exactly those four. With `merge` delegated, the same settings: none listed, after the row first asserts that the baseline holds all four rules. Both fail before step 7: the owner row lists nothing, and the delegated row's assertion fails. Existing rows build their settings from the baseline, so the new rules are present there and their counts stay |
    | `TestOperands`          | `rebase` with none, two, `--abort` alone, `--bogus a` (2 each) and `""` (3)                                                                                                                                                                                                                                                                                                                                                                                                 |
    | `TestCompletion`        | `koryph rebase ` and `koryph rebase --abort ` offer the slugs                                                                                                                                                                                                                                                                                                                                                                                                               |
    | `TestHelp`              | `rebase`'s variables: `CONFIRM`                                                                                                                                                                                                                                                                                                                                                                                                                                             |

    The `.PHONY` check of `setup_test.go` reads the include and the table, so it covers the target unchanged.

    - **The replay's fixture.** On the branch, commit 1 adds `docs/user/b.md`; commit 2 changes `docs/user/a.md`'s
      first line from `one` to `two`; commit 3 changes it back and adds `docs/user/c.md`. `main` then changes that
      line to `three`. The whole merge is clean (checked with `git merge-tree`), commit 1 rebases, and commit 2
      conflicts. Its `verify:` is `grep -qx three docs/user/a.md && test -f docs/user/b.md && test -f docs/user/c.md && touch "$MARK/verified"`, so a pass shows it ran on the synthesized tree. Before the change the first subtest
      fails with today's refusal `conflicts with main`. The second run uses the id the first printed as `CONFIRM`; the
      expected message is written out whole.
    - **The guard.** The same shape with a `[[tool]]` of `commit = true` on `docs/user/*.md` whose check fails a file
      that holds both the line `three` and the line `added on the branch`: each branch commit and `main` pass it, the
      merged `a.md` does not.
    - **The failure that is no conflict.** A `pre-rebase` hook in the test clone's hooks directory that exits 1: the
      merge is refused with git's words, and no replay line is printed.
    - **`TestRebase`** uses a branch of three commits, the first and third conflicting with `main`, so one rebase stops
      twice. The interruption subtest commits the resolution with `git commit -C REBASE_HEAD` and adds its id
      to the record as `resolved`, as a run stopped after that step leaves it, then runs `koryph rebase`: the rebase
      goes on and the history holds that commit once. The hand-commit subtest commits a resolution with `git commit`
      and no record line: refused, naming `HEAD`. The git-failure subtest reuses the `pre-rebase` hook that exits 1:
      `koryph rebase` is refused with git's words, and no record exists. The empty subtest stages `main`'s side alone.
      The commit-guard subtest stages a path outside `files:` beside the resolution; before step 2 the guard refuses
      it as on `(detached)`, after it as out of scope. The owner-mode subtest runs without a terminal or `CONFIRM`
      and with no worktree holding the branch: refs, `worktree list` and the place are as before.

09. **Docs,** the text below.

10. **Specs.** Tick AC30 and AC31 in `specs/engine.md`.

No test of a race between merge and rebase: the re-checks narrow it, and what is left is a fail-closed limit (Risks).

### The docs

- **`assets/docs/workflow.md`,** step 6: `If \`main\` has moved, it rebases a detached copy in a temporary worktree,
  writes \`.koryph/\` there as entry does, re-runs \`verify:\` there without the merge's own variables or make's, and
  checks the rewritten commits again; a failing command or conflict stops it with \`main\` unchanged.\` becomes:

  ```markdown
  If `main` has moved, it rebases a detached copy in a temporary worktree, commit by commit. When a
  commit conflicts but the branch's whole change merges cleanly with `main`, it replays the change
  there as one commit on `main` instead, once the commit guards pass it, and says so; that commit's
  body lists the branch's subjects and keeps their trailers. It writes `.koryph/` there as entry
  does, re-runs `verify:` there without the merge's own variables or make's, and checks the rewritten
  commits again; a failing command, or a conflict of the whole change, stops it with `main`
  unchanged, and a conflict's refusal names [`koryph rebase`](#rebasing).
  ```

  A new section before `## Autonomy`:

  ```markdown
  ## Rebasing

  `koryph rebase <slug>` rebases `plan/<slug>` onto `main` in the worktree that has it checked out,
  keeping each commit. Whoever may merge may run it ([autonomy](#autonomy)); where the merge is the
  owner's, the run that starts a rebase asks for confirmation. It needs the hooks enabled and a clean
  worktree; when no worktree has the branch, koryph adds one at
  `<parent of the clone>/worktrees/<slug>` and says where.

  1. At a commit that conflicts it stops and is refused, naming the commit and each conflicted file.
  2. Resolve each file in that worktree so that both sides' intent survives: what the branch's commit
     changes, as its plan states it, and what `main`'s commits changed. Never drop a side to make the
     change apply, and change nothing else. Stage each file with `git add`; do not commit.
  3. Run `koryph rebase <slug>` again. It commits the resolution with the stopped commit's message and
     author, through the commit hooks, and goes on. Repeat until it prints the new tip.

  `koryph rebase --abort <slug>` puts the branch back as it was. A resolution is new code: before the
  merge, run `verify:` again (step 4), and a reviewer reads the resolved commits with the
  `git range-diff` the rebase printed and writes a new note naming the files resolved; that review is
  no fix cycle ([review](review.md#refinement)).
  ```

  In `## Autonomy`, after the first paragraph: `` `koryph rebase` follows `merge`. `` In the confirmation paragraph,
  `An owner-mode merge or push` becomes `An owner-mode merge, rebase or push`, and `of the plan tip being merged`
  becomes `of the plan tip being merged or rebased`. In the guard rails' `Harness permissions` row, `Approve, merge, push` becomes `Approve, merge, rebase, push`.

- **`assets/docs/review.md`,** `## Refinement`, a bullet after the fix-cycle bullet:

  ```markdown
  - After `koryph rebase` resolved a conflict, the review reads each resolved commit against its old
    form with the `git range-diff` the rebase printed. A side whose intent the resolution lost, or a
    change beyond the conflict, is a gating finding. It reviews the resolution, not the plan again,
    and is no fix cycle: the reviewer writes a new note that names the files resolved, its
    `Fix cycles:` count unchanged.
  ```

- **`assets/AGENTS.md`,** the first hard rule: after `delegates that step.` add `` Rebase a plan's branch only with `koryph rebase`, where `merge` is delegated. ``

- **`assets/roles/supervisor.md`,** step 7 gains: `` When `koryph merge` refuses because the branch conflicts with main, run `koryph rebase <slug>` where the merge is delegated, else hand the owner that command; have the implementer resolve the files it names ([rebasing](../docs/workflow.md#rebasing)), then run step 2 again. ``

- **`assets/roles/steward.md`:** `Never approve, merge or push` becomes `Never approve, merge, rebase or push`.

- **`docs/user/review.md`,** `## Merging`: after the link, `` When the branch conflicts with `main`, `koryph merge` replays it as one commit when the whole change merges cleanly; otherwise `koryph rebase` (`koryph help rebase`) stops at each conflict for you to resolve ([rebasing](../../assets/docs/workflow.md#rebasing)). ``

- **`docs/user/install.md`,** the include's table, after `merge`: `` | `rebase` | `koryph rebase $(A) $(P)` | ``.

- **`docs/dev/security.md`,** Agent permissions: `` `koryph approve`, `merge`, `push`, `release` and `setup` `` becomes
  `` `koryph approve`, `merge`, `rebase`, `push`, `release` and `setup` ``.

- **`docs/dev/architecture.md`,** row E30: `` the baseline denies `approve`, `merge`, `push`, `setup`, `onboard`, `release` to agents `` becomes `` the baseline denies `approve`, `merge`, `rebase`, `push`, `setup`, `onboard`, `release` to agents ``.

Budgets: the supervisor's start grows by about 330 bytes and 3 lines, the steward's by 8 bytes; both are far below
their ceilings by `TestBudget`.

## Why koryph, not Orca

Orca neither rebases nor resolves. git does both, but koryph's baseline denies an agent `git rebase`, rightly: a raw
rebase can rewrite any branch, `main` included. The command lets a delegated agent rebase one plan's branch, in its
own worktree, through the hooks, under the merge's autonomy.

## What the tests do not show

They show koryph's steps, not that an agent's resolution keeps both sides' intent; the review does. Nor a merge and a
rebase run at the same moment (Risks).

## Expected size

`size: 420` product lines, counted from the design:

| Where                                     | Lines | What                                                                                                                                           |
| ----------------------------------------- | ----- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/workflow/rebase.go`             | 245   | the preconditions, the order of a run, `planWorktree`, the stop record, the continue states, the git-failure path, the messages, with comments |
| `internal/workflow/merge.go`              | 110   | the conflict test, merge-tree, the staged tree and its guards, the commit, the refusals, two re-checks                                         |
| `internal/hook/`                          | 35    | `commitBranch` and `CheckCommit` over the existing checks                                                                                      |
| `internal/git/git.go`                     | 25    | `Rebasing` and `RunEnv`                                                                                                                        |
| `internal/cli/` (table, run, completion)  | 25    |                                                                                                                                                |
| doctor, the baseline's rules, the include | 10    |                                                                                                                                                |

Tests about 480 lines, docs about 50. The product total goes from 11,067 to about 11,520 of the 13,000 ceiling, an
advisory figure, measured on `main` at `952c64c`, where `koryph doctor` reports 11,067.

## Risks

- **No lock between merge and rebase.** Each re-checks the branch's tip, and merge the rebase state, just before it
  changes a ref; a rebase that starts in the moment between merge's last check and its fast-forward is not caught.
  Then the reviewed tip lands, `dropBranch` keeps the branch because it moved, and the rebase finishes on a branch
  whose plan is done; its next merge is refused as merged. That is a fail-closed limit, stated under known limits, with
  no code or test.
- **A replay loses the branch's history on `main`.** The commits become one: their subjects are kept in its body,
  their trailers in its trailers, and the branch, until merge deletes it, and the reflog keep the commits. Authors other
  than the tip's are not recorded. That is the owner's choice of (a); (b) keeps each commit when that matters.
- **A resolution can change meaning.** An agent may drop a side to make a commit apply. The rule to keep both sides'
  intent, `verify:` run again, and the review of the range-diff are the guards; no check can read intent.
- **A clean merge can still be wrong.** A three-way merge without conflicts can combine two changes that break each
  other; the commit guards and verify run on the replayed commit, as on today's rebased tip.
- **An emptied commit is dropped.** A mistaken resolution that stages nothing loses its commit; the line on standard
  error and the range-diff show it.
- **Unusual setups.** A rebase someone started with `git rebase --apply` (`rebase-apply/`) is not found, nor is a
  worktree in a path git cannot read; each gets a line under known limits, no code.
- **git versions.** `--no-update-refs` needs git 2.38 and `--reapply-cherry-picks` 2.27; the dev shell's git is newer. `REBASE_HEAD` needs 2.17.
