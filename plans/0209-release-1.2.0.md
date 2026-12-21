---
issue: none
spec: specs/engine.md
status: approved
size: 65
files:
  - VERSION
  - internal/workflow/rebase.go
  - internal/workflow/merge.go
  - internal/cli/rebase_test.go
  - assets/docs/workflow.md
  - assets/docs/orca.md
  - assets/docs/rebase.md
  - docs/user/install.md
  - docs/user/review.md
  - docs/dev/architecture.md
  - docs/decisions/0004-engine.md
skills: []
verify:
  - make lint
  - make site-build
  - v=$(cat VERSION) && test "$v" = 1.2.0 && grep -Fqx "koryph $v" docs/user/install.md && grep -Fqx 'const onboardSince = "1.1.0"' internal/doctor/onboard.go
  - |-
    o=$(go test -count=1 -v -run '^(TestRebase|TestMerge|TestBudget)$' ./internal/cli) || { printf '%s\n' "$o"; exit 1; }
    for name in \
      TestRebase/a_change_staged_after_a_recorded_resolution_is_refused_naming_it_and_left_as_it_was \
      TestRebase/a_resolution_committed_before_an_interruption_is_continued_and_kept_once \
      TestRebase/each_kept_commit_is_on_top_of_main_and_the_range_diff_is_printed \
      TestRebase/a_resolution_koryph_committed_before_it_could_record_it_is_kept_once_as_made \
      TestRebase/a_matching_commit_made_by_hand_while_an_attempt_is_recorded_is_refused_naming_the_state \
      TestRebase/a_refused_commit_attempt_is_voided_and_a_commit_under_its_id_is_refused
    do
      printf '%s\n' "$o" | grep -Eq "^ +--- PASS: $name " || { echo "missing: $name"; exit 1; }
    done
  - |-
    u=$(sed -n '/^## Update$/,/^## /p' docs/user/install.md) && test -n "$u" || exit 1
    for rule in 'Bash(koryph rebase)' 'Bash(koryph rebase *)' 'Bash(make rebase)' 'Bash(make rebase *)'; do
      printf '%s\n' "$u" | grep -Fq "\`$rule\`" || { echo "Update lacks $rule"; exit 1; }
    done
    printf '%s\n' "$u" | grep -Fq '`permissions.deny`'
  - grep -Fq -- '"--no-update-refs"' internal/workflow/merge.go
  - grep -Fq 'review, rebasing, testing rules' specs/site.md && grep -Fq 'or the steward on the owner' docs/decisions/0004-engine.md
  - git grep -nE 'command or conflict stops it|`Branch:` \(its tip\)|for the steward, planned|; planned +\||shown a steward in Orca|marks that \*\*Status:\*\* planned|finishes once that is cleared|`pre-applypatch` (scan|check) staged|Outside runs and done records|does not name this replay' -- assets/docs docs/user docs/dev; test $? -eq 1
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0209: the release 1.2.0

The release audit's first round of 1.2.0 failed with five gating findings. This plan fixes them and sets the version.
Spec: engine UC17 1b, F26, AC31; site F17, AC57. Checked against `main` at `52c33cf`, which holds 0207 and 0208.

The owner decided on 2026-12-21 that finding 2 is fixed in code: AC31 keeps its promise and is not narrowed. The
other four take the audit's smallest fixes. Of the audit's proposals only `--no-update-refs` on the merge's own
rebase is taken.

## The audit's findings

| Finding                                                      | Here    |
| ------------------------------------------------------------ | ------- |
| 1. A resumed rebase can bypass commit guards                 | Step 1  |
| 2. AC31 overstates interruption recovery                     | Step 2  |
| 3. Merge, rebase and upgrade instructions disagree           | Step 4  |
| 4. Architecture and decisions describe superseded behaviour  | Step 5  |
| 5. The new sidebar violates site AC57                        | Spec    |
| Proposed: `--no-update-refs` missing on the merge's rebase   | Step 3  |
| Proposed: enter a new worktree before verification           | Dropped |
| Proposed: the cleanup refusal's `you` in owner mode          | Dropped |
| Proposed: ignored files and `Branch:` retention in review.md | Dropped |
| Trim: one section for rebase.md's repeated instructions      | Dropped |

Dropped, one line each:

- **Enter a new worktree:** the refusal names the worktree each step runs in, and the proposal adds no guard.
- **Who repairs:** `you` is who acts on the worktree, which the owner's agent does in either mode.
- **Ignored files and retention:** F27 states the first, and `Branch:` claims an id, not that git keeps it.
- **The trim:** `rebase.md` is in no role's start, and its size costs nothing against a ceiling.

## Steps

Each step is one commit.

1. **The index before a continuation** (finding 1; UC17 1b, F26). `git rebase --continue` commits whatever is staged
   itself, without the commit hooks. So before koryph continues from a committed resolution, recorded or recognised
   by step 2, the index must equal that commit's tree. After the checks for unmerged and unstaged files, `carryOn`
   compares `git write-tree`, the tree the index would commit, with `git rev-parse HEAD^{tree}`. A tree id covers a
   staged gitlink and both paths of a rename, which a plain `diff --cached` can hide. When they differ it names the
   paths by `git diff --cached --name-only -z --no-renames --ignore-submodules=none HEAD`, as the commit guard does,
   and refuses, on one line:

   ```text
   staged after the resolution was committed, so git would commit it without the hooks: <paths>.
   Next: move the change out of the worktree, git restore --staged --worktree each file, then koryph rebase <slug> again (you)
   ```

   The refusal writes nothing: the index and the files stay as they were. The same comparison replaces the
   `diff --cached --quiet HEAD` that finds a resolution that empties its commit, so both read the index one way.

2. **koryph knows its own commit** (finding 2; AC31). The commit of a resolution and the line that records it are two
   writes, so a run can end between them. Today the next run then refuses koryph's own commit as one made by hand.
   Provenance comes from a unique attempt id and git's HEAD reflog, never from the message, which the commit-msg hook
   may lengthen with an `Issue:` trailer.

   - **Before the commit**, `carryOn` takes a new id, `rand.Text()` of `crypto/rand`, and appends
     `committing <id> <tree>` to `koryph-stop`, `<tree>` being step 1's `write-tree`. It runs the commit with
     `GIT_REFLOG_ACTION=koryph rebase <id>` in its environment, so git writes HEAD's reflog entry as
     `<stop> <new> <ident>\tkoryph rebase <id>: <subject>`.
   - **When the commit fails**, koryph reads `HEAD` again. Only if it is still the stop does it append
     `committing none`, which voids the attempt: the record keeps each key's last line. If `HEAD` moved, the commit
     was made, and the attempt stays for the next run to recognise.
   - **The next run**, where `HEAD` is not the stop, no `resolved` is recorded and an attempt is, accepts `HEAD` as
     koryph's when all of these hold. The last line of the worktree's `logs/HEAD` (`git rev-parse --git-path`) moves
     HEAD from the recorded stop to `HEAD`, and its action starts `koryph rebase <id>: `. `HEAD`'s one parent is the
     stop and its tree the recorded one: `git show --no-patch --format='%P %T' HEAD` prints `<stop> <tree>`. It then
     appends `resolved <HEAD>` and goes on as from a recorded resolution, through step 1. Anything else is refused as
     today, with `--abort` as the way out.
   - **Only without `resolved`.** Once a resolution is recorded, a later commit is never recognised, so an amend
     after it cannot stand in for the recorded commit.

   Why each part. The id comes from no file a commit carries, so an ordinary `git commit -C REBASE_HEAD`, hooks and
   all, does not match: its reflog action is `commit`. The reflog's old and new ids tie the attempt to this exact
   move of HEAD, and a later amend or reset writes a newer entry. Parent and tree tie the commit to the recorded stop
   and the index koryph handed to the hooks.

   **Known limits.** With `core.logAllRefUpdates` off the worktree has no HEAD reflog: nothing is recognised, and
   the commit is refused as one made by hand, failing closed. A process that reads the id out of the record can forge
   the entry; any process of the user's can edit the record anyway, so that is outside the threat model, as the
   record's other lines are.

   Considered: undoing the commit (`git reset --soft <stop>`) and committing again through the hooks. It would
   discard a commit koryph cannot know it made. The owner chose recognition.

3. **The merge's own rebase** passes `--no-update-refs` (proposal). With `rebase.updateRefs = true` in a user's git
   settings, `replay`'s rebase in the temporary worktree would move each branch that points into the range, before
   anything is confirmed. `koryph rebase` passes it already. It goes after `--quiet` on the one line. No test: it
   needs the setting, a second branch and a check of it, more than one line in an existing case.

4. **The pages that disagree with the engine** (finding 3).

   - **`assets/docs/workflow.md`, step 6.** "and checks the rewritten commits again; a failing command or conflict
     stops it with `main` unchanged." becomes "and checks the rewritten commits again. When a commit conflicts but
     the whole change merges cleanly, it replays the change as one commit; a failing command or a conflict of the
     whole change stops it with `main` unchanged." And "`Branch:` (its tip)" becomes "`Branch:` (its tip before any
     rebase)".

   - **`assets/docs/workflow.md`, the guard table**, to pay for both. Three cells of the third column say the same in
     fewer words: "`pre-commit` and `pre-applypatch` scan staged content." becomes "Both commit hooks scan staged
     content."; "`pre-commit` and `pre-applypatch` check staged content" becomes "Both commit hooks check staged
     content"; "Outside runs and done records, only paths" becomes "Elsewhere, only paths". The column's widest cell
     goes from 248 to 235 characters, and each of its 14 lines loses 13 bytes of padding. The Scope guard row's
     first sentence already says "Both commit hooks", so the table reads the same throughout.

   - **`assets/docs/orca.md`, Clean up.** The command cell becomes
     "`orca terminal close --worktree WT --all --json`; for a given-up plan, `git worktree remove <path>`". The
     pitfall cell becomes "End every session and job in the worktree before the merge, which removes it when clean".
     Neither cell is the widest of its column, so the page's size is unchanged.

   - **`docs/user/review.md`, Merging.** "When it has to keep them it says why, and `koryph merge <slug>` run again,
     without a note, finishes once that is cleared." becomes "When it has to keep them it says why and who acts.
     Once the worktree's changes are moved out, or its checkout switched, `koryph merge <slug>` run again, without
     a note, finishes; a branch that moved since the merge, or a done record that does not count, is the owner's to
     delete: `git branch -D plan/<slug>`."

   - **`assets/docs/rebase.md`, the merge's replay.** Its two-line known limit, "step 6 of workflow does not name
     this replay, to keep the supervisor's start within its budget; this page holds it", is false once step 6 names
     it: the two lines and the blank line before them go. The page is in no role's start.

   - **`docs/user/install.md`, Update.** The paragraph on baseline rules becomes:

     ```markdown
     A release may add rules to the Claude baseline. `koryph doctor` then fails for users with Claude,
     naming each rule the project's `.claude/settings.json` lacks, but for the rules of a step
     `[autonomy]` delegates and those `koryph.toml` waives with a reason. The upgrade's plan lists that
     file and adds them.

     From 1.1.0, koryph 1.2.0 adds four for `koryph rebase`, entries of `permissions.deny`:
     `Bash(koryph rebase)`, `Bash(koryph rebase *)`, `Bash(make rebase)` and `Bash(make rebase *)`. Doctor requires them while
     `[autonomy]` leaves `merge` to the owner, and none of them where it delegates the merge, as
     `koryph rebase` follows the merge.
     ```

   **The supervisor's start.** `TestBudget` holds it to 32,768 bytes; it is 32,761. Of the pages above only
   `assets/docs/workflow.md` is in a start: the supervisor's, through its Read first list. Measured on a copy with
   the column padded again, the page goes from 13,044 to 13,003 bytes: +141 for step 6's two changes, -182 for the
   table, net -41. The start goes to 32,720, 48 bytes under the ceiling. `orca.md` is in no start:
   `internal/roles/roles_test.go` forbids it in the supervisor's Read first list, and no other role page links it
   there. The other pages are user and developer docs, which no role starts with.

5. **The architecture and decision 0004** (finding 4).

   - **The package diagram:** `plan & setup & roles & job --> workflow` becomes
     `plan & setup & roles & job & hook --> workflow`, since `internal/workflow/merge.go` imports `hook`.
   - **E10:** "and the merge is not over size" becomes "and the merge is not over `size_cap` times its size".
   - **E23:** "; for the steward, planned" becomes "; the steward's too".
   - **E26:** the cell's "; planned" goes.
   - **The Rex sequence**, its note: "instead of the first idle; the page marks that **Status:** planned." becomes
     "instead of the first idle, as plan 0200's recorded runs showed."
   - **The Orca sequence:** "**Status:** planned: no recorded run has shown a steward in Orca." becomes "Plan
     0200's recorded run showed each step (onboarding AC15)."
   - **Decision 0004:** "the owner starts each supervisor ([Orca spec](../../specs/orca.md#out-of-scope))." becomes
     "the owner starts each supervisor, or the steward on the owner's word
     ([onboarding](../../specs/onboarding.md) F5)." Its status line gains "; amended 2026-12-21: the steward may start
     a supervisor on the owner's word".

   No table cell grows past its column's widest, so no padding changes.

6. **The version.** `VERSION` is `1.2.0`, and so is the sample output of `koryph version` in `docs/user/install.md`.
   `onboardSince` stays `1.1.0`: it is the first release with `koryph onboard`, the least a project's dev shell may
   hold, and `internal/doctor/onboard.go` is unchanged since `v1.1.0`. The flake row of the install page says
   "koryph 1.1.0 or later" for the same reason and stays. `flake.nix` and `flake.lock` pin 1.1.0 until the owner
   tags; moving them is a later plan ([engine](../specs/engine.md) UC15).

## Tests

All in `TestRebase`, in `internal/cli/rebase_test.go`. Each behaviour once, each with an assertion that decides it.
The existing assertions on commit order and the range diff stay.

- **Staged after a recorded resolution** (step 1). Plan `r`'s second stop keeps its set-up: `r-c.md` resolved, a
  commit by hand with `-C REBASE_HEAD`, then `resolved <HEAD>` written into the record. The case then stages a change
  to `docs/user/r-b.md`, a path in `files:`, and keeps `HEAD`, the `git write-tree` id and the file's content. New
  case, "a change staged after a recorded resolution is refused naming it and left as it was": step 1's refusal,
  naming `docs/user/r-b.md`, and all three unchanged after it. Then the file is restored, and the existing "a
  resolution committed before an interruption is continued and kept once" and the range-diff case run as today.
  Before the fix the run continues and exits 0.
- **Recognised after an interruption** (step 2). A new plan `i` from `conflicting`, rebased to its first stop. The
  case stages `i-a.md`'s resolution, appends `committing t1 <git write-tree>` to the record and commits with
  `GIT_REFLOG_ACTION=koryph rebase t1` and `-C REBASE_HEAD`: koryph's own steps, stopped before the record. It keeps
  that commit's id. New case, "a resolution koryph committed before it could record it is kept once as made": the
  run stops at the third commit (`REBASE_HEAD` is its id, status 3), the kept id is the first commit of
  `main..HEAD`, and "change i 1" appears once in its subjects. Before the fix the run is refused at the first stop.
- **A matching hand commit** (step 2). At `i`'s third stop the case stages the resolution, appends
  `committing t2 <git write-tree>`, and commits with `-C REBASE_HEAD`, the hooks on, without the reflog action. New
  case, "a matching commit made by hand while an attempt is recorded is refused naming the state": the present
  refusal, `HEAD is at <id>, a commit made during the rebase outside koryph`. Then `koryph rebase --abort i`. It
  passes before the fix too: it guards the new recognition.
- **A refused attempt is voided** (step 2). The `h` case stages `h-a.md`'s resolution and a `Makefile`, which the
  scope guard refuses, and runs `koryph rebase h`. It reads the attempt's id from the record, then commits that index
  by hand with `-n` and `GIT_REFLOG_ACTION=koryph rebase <that id>`. The case "a commit made outside koryph during
  the rebase is refused naming the state" becomes "a refused commit attempt is voided and a commit under its id is
  refused": the record's last line is `committing none`, and the run is refused as above. Before the fix the record
  has no `committing` line. The cases after it, without the hooks and abort, are unchanged.
- **The pages:** `TestBudget` for the supervisor's start, `make site-build` for the site, `verify:`'s greps for the
  wording.

## The spec

On `main` with this plan: [site](../specs/site.md) F17 names rebasing between review and testing (finding 5);
[engine](../specs/engine.md) UC17 1b, F26 and AC31 describe steps 1 and 2; [Orca](../specs/orca.md) F18's Clean up
row and its Out of scope line match step 4 and decision 0004. AC31 and AC57 stay ticked: the tests above prove the
first and the built site the second. No other criterion changes state.

## For the release notes

> Four rules join the Claude baseline's `permissions.deny`: `Bash(koryph rebase)`, `Bash(koryph rebase *)`,
> `Bash(make rebase)` and `Bash(make rebase *)`. `koryph doctor` requires them while `[autonomy]` leaves `merge` to
> the owner, and none of them where the merge is delegated. A project in owner mode whose users have Claude fails
> `koryph doctor` after the upgrade until `permissions.deny` in its `.claude/settings.json` has them, or `koryph.toml`
> waives them with a reason: list that file in the upgrade's plan. The least Orca stays 1.4.291, as
> `internal/doctor/orca-versions.toml` sets.

koryph's own project delegates the merge, so its upgrade needs none of them.

What 1.2.0 brings:

- `koryph merge` replays a branch whose commit conflicts as one commit, when the whole change merges cleanly.
- `koryph rebase <slug>` rebases a plan's branch commit by commit, stops at each conflict, and commits each
  resolution through the commit hooks.
- `koryph merge` removes a clean worktree that has the branch and deletes the branch. Run again on a done plan, it
  deletes a branch the first run had to keep. Only when the plan's done commit counts: the merge's own rules at its
  `Base:` accept its signature, as `koryph push` checks it, and a key in `trust/approvers` or `trust/delegates` on
  `main` signed it. Only while the branch is still at the tip that commit records as `Branch:` and no rebase of it is
  in progress. Only once the worktree that has it has no uncommitted or untracked changes and is not the clone's own
  checkout. Otherwise the branch stays, and its deletion is the owner's.
- The onboarder, the steward, the designer and the planner start interactively in Codex and Grok.
- A steward in Orca, with its own host page.
- The steward hands over the owner's request word for word, and tells which host it runs on.
- The site's sections are arranged by reader.

## Expected size

`size: 65` added product lines, counted from the design; 7 are removed, so the product total grows by about 58, from
11,890 to about 11,948 of the 13,000 ceiling, an advisory figure, measured by the audit on `main` at `52c33cf`.

| Where                         | Added | Removed | What                                                                                                                                                                                                      |
| ----------------------------- | ----- | ------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/workflow/rebase.go` | 63    | 5       | the index tree, 9; step 1's refusal, 9; the attempt, its id and environment, 6; `committing none`, 5; the recognition in `carryOn`, 11, and its helper `committed`, 20; the import, 1; the empty check, 2 |
| `internal/workflow/merge.go`  | 1     | 1       | the flag                                                                                                                                                                                                  |
| `VERSION`                     | 1     | 1       | the version                                                                                                                                                                                               |

Tests about 40 lines changed or added, docs about 30.

## Risks

- **No reflog, no recovery.** Step 2's known limit: with `core.logAllRefUpdates` off an interrupted commit is
  refused, and `--abort` is the way out. Nothing is lost but the resolution.
- **A forged entry.** The id is in the record, which any process of the user's can read and write. Recognition
  separates koryph's commit from an ordinary hand commit; it authenticates nothing against a process that sets out to
  forge it, as no record of koryph's does. `koryph merge` checks every commit's scope, author and trailers again.
- **The restore advice discards work.** Step 1's next step tells the user to restore the staged files. A change
  staged there was meant for no commit of the rebase; the refusal says to move it out first.
- **Padding is part of the budget.** A later cell wider than 235 characters in the guard table spends 14 bytes per
  character of the supervisor's start. `TestBudget` catches it.
- **A later merge on main.** If `main` moves before this plan merges, the merge rebases it like any other; none of
  its files is a hotspot.
