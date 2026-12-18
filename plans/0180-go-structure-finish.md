---
issue: none
spec: specs/go-structure.md
status: approved
size: 2400
files:
  - internal/report/report.go
  - internal/report/progress.go
  - internal/report/diagnostics.go
  - internal/report/report_test.go
  - internal/report/diagnostics_test.go
  - internal/git/git.go
  - internal/git/git_test.go
  - internal/settings/settings.go
  - internal/settings/lock.go
  - internal/settings/settings_test.go
  - internal/plan/plan.go
  - internal/plan/record.go
  - internal/plan/lines.go
  - internal/setup/setup.go
  - internal/format/format.go
  - internal/hook/hooks.go
  - internal/hook/precommit.go
  - internal/roles/roles.go
  - internal/roles/guides.go
  - internal/roles/versions.go
  - internal/job/job.go
  - internal/job/remote.go
  - internal/job/remote_test.go
  - internal/release/release.go
  - internal/release/upgrade.go
  - internal/release/stats.go
  - internal/release/releasenext.go
  - internal/release/outdated.go
  - internal/release/stats_test.go
  - internal/release/releasenext_test.go
  - internal/workflow/approve.go
  - internal/workflow/merge.go
  - internal/workflow/push.go
  - internal/workflow/review.go
  - internal/doctor/doctor.go
  - internal/doctor/orca.go
  - internal/doctor/skills.go
  - internal/doctor/skillfetch.go
  - internal/doctor/orca_test.go
  - internal/cli/command.go
  - internal/cli/hooks.go
  - internal/cli/commands.go
  - internal/cli/help.go
  - internal/cli/completion.go
  - internal/cli/helpers_test.go
  - internal/cli/undo_test.go
  - internal/cli/shape_test.go
  - internal/cli/help_test.go
  - internal/cli/diagnostics_test.go
  - internal/cli/approve_test.go
  - internal/cli/merge_test.go
  - internal/cli/doctor_test.go
  - internal/cli/push_test.go
  - internal/cli/remote_test.go
  - internal/cli/stats_test.go
  - internal/cli/precommit_test.go
  - internal/cli/roles_test.go
  - internal/cli/releasenext_test.go
  - internal/cli/diff_test.go
  - internal/cli/job_test.go
  - internal/cli/outdated_test.go
  - internal/cli/release_test.go
  - internal/cli/skillfetch_test.go
  - internal/cli/setup_test.go
  - internal/cli/upgrade_test.go
  - cmd/koryph/main.go
  - flake.nix
  - docs/decisions/0010-dependencies-and-command-line.md
  - docs/decisions/README.md
  - docs/user/config.md
  - docs/user/install.md
  - docs/user/jobs.md
  - docs/user/review.md
  - docs/user/skills.md
  - docs/user/troubleshooting.md
  - specs/go-structure.md
  - specs/engine.md
skills: []
verify:
  - make lint
  - go test -count=1 -v -run '^(TestStops|TestProgress|TestRecords)$' ./internal/report
  - go test -count=1 -v -run '^TestGitWords$' ./internal/git
  - go test -count=1 -v -timeout 30m -run '^(TestUndoFails|TestVerifyShape|TestHelp|TestCommandList|TestOperands|TestRawTails|TestCompletion|TestStatuses|TestProgressLines|TestDiagnostics|TestLaunchRecord|TestMasking|TestStreamsKept|TestNoFile)$' ./internal/cli
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0180: finish go structure: returned errors, types, test tables, help, progress and diagnostics

Rows 5 to 9 of the [order of building](../specs/go-structure.md#order-of-building), as one plan
(the owner's decision of 2026-12-17): returned errors (F6 to F9), typed boundaries and split
functions (F10, F11), test tables (F24 to F26), the command table with help and completion (F12
to F17), progress and diagnostics (F18 to F23). One branch, **one commit for each row, in row
order**, reviewed as a whole and tested as a whole. It ticks AC7 to AC31 and AC33, and holds
AC34, which holds at each plan.

```mermaid
flowchart LR
  F[fork: main after 0177] --> B1[B1: E1]
  B1 --> B2[B2: E2a E2b E2c together]
  B2 --> B3[B3: E3a E3b together]
  B3 --> C5[step 16: commit row 5,<br/>full prior suite recorded]
  F -.-> T[T test tables]
  F -.-> H0[H0 help files]
  F -.-> D0[D0 report files]
  C5 --> R6[R6] --> C6[commit row 6]
  C6 --> C7[commit row 7: T]
  C7 --> C8[commit row 8: H0 + H]
  C5 --> H[H]
  C5 --> D[D]
  C8 --> DL[D late] --> C9[commit row 9: D0 + D + D late]
  C9 --> Z[0179 merged; branch on current main]
  Z --> V[verify lines recorded at the tip]
  C5 -.-> P12[review P1, P2]
  V --> P[P3 to P6 and the whole pass]
```

**Preconditions for approval:**

- 0177 (row 4) has merged: this plan is written against the tree its draft leaves
  (`internal/workflow`, `internal/doctor`, `internal/cli`; `plan.CheckPins`; `cli.Build`,
  `cli.Command`, `cli.Hook`, `cli.Usage`; `doctor.Run`). If 0177 merges with other names, the
  steps keep their symbols and follow it.
- The spec amendment is on `main`, applied as a diff after 0177
  ([apply](#applying-the-spec-amendment)).
- The planner counts again on `main` at 0177's merge, by the method of
  [expected size](#expected-size).

**Today's exception.** Language guides row 7 (plan 0179, approved at `8bce85a`) builds beside this
plan although their `files:` overlap (`internal/roles/*`, `internal/doctor/doctor.go`, the suite),
against `assets/docs/plans.md` ("Plans whose `files:` overlap never run at the same time"). The
owner allowed it for 2026-12-17 only: 0179 merges first, and this branch is rebuilt on the new
`main` ([rebuild](#rebuild-on-the-new-main)). **No final evidence is recorded, and no merge runs,
until 0179 has merged and this branch's fork point is `main`'s tip.**

## How the work runs

- **The integrator** is the implementer session. It alone holds `plan/0180-go-structure-finish`,
  checked out in its worktree, and alone commits there, through the hooks. The commit hook
  refuses any commit off `main` or an approved plan's branch, a detached worktree included
  (`hook.PreCommit`), so lanes never commit.
- **A lane** is one agent in its own detached worktree: `git worktree add --detach ../0180-<lane> <commit>`, then `koryph enter` in it. Its **base** is that commit plus the patches its step
  names, applied with `git apply --index` and so staged: what the lane writes is what the index
  does not hold.
- **Handoff.** The lane runs `git add -N` on its new files and writes `git diff --binary` to
  `../0180-patches/<lane>.patch`, with `<lane>.md` beside it: its evidence, its focused runs, and
  what its step asks it to list. The patches directory is outside the repository and is kept
  until the plan is done.
- **A lane runs focused tests only**: `go build ./... && go vet ./...`, `go test` of the packages
  it changed, and the suite's tests it names through `go test -run '<names>' ./internal/cli`.
- **Build boundaries.** A boundary is a set of patches the integrator applies together with
  `git apply --3way --index`, before it runs `koryph fmt`, `go build ./... && go vet ./...` and
  every focused test of the set. It then stages `koryph fmt`'s output with `git add -A`, so the
  index and the working tree agree before the next `git apply --3way --index`. Each file, or each named hunk of a file, has one owner within a
  boundary ([owners](#owners-at-each-boundary)). Nothing between two boundaries need build.
- **How work reaches a commit.** Row 5's three boundaries stay staged in the integrator's
  worktree until step 16 commits them as one. Every later row's commit is its boundary's
  patches, applied on the commit before. No rebase, no merge; cherry-pick only in the
  [rebuild](#rebuild-on-the-new-main) and the [split](#review).
- **Commits.** Five, with the `Plan:` trailer, in row order: row 5, 6, 7, 8, 9. Each holds its
  row's spec ticks. A fix in a review cycle is its own commit after row 9, its subject naming the
  row it fixes, as `fix(errors): ...` for row 5.
- At most five lanes at once on the laptop. Format only with `koryph fmt`.

### Evidence

Each lane writes its tests before its code and records, in its note, the evidence its criterion
needs. There are three kinds:

| Kind              | What the note holds                                                    | Criteria                                                                                       |
| ----------------- | ---------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| Changed behaviour | The test's failing run on the lane's base, then its passing run        | AC9, AC10; AC14, AC15, AC18; AC16, AC19 for their changed rows (`-` words, `-h`); AC20 to AC25 |
| Kept behaviour    | The test's passing run on the lane's base, before any code, then after | AC8, AC11, AC12; AC16, AC17, AC19 for their kept rows; AC26 to AC28; AC7's unchanged tests     |
| Structure         | Nothing to run: the reviewer reads the diff                            | AC7's forms, AC12's `any`, AC13, AC29 to AC31, AC33                                            |

### Owners at each boundary

| Boundary | Patches       | Owner of each file or hunk outside the lane's own packages                                                                                                                                                                                                                                                                                                     |
| -------- | ------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| B1       | E1            | E1 owns every edit, in any file, that its signatures need to build                                                                                                                                                                                                                                                                                             |
| B2       | E2a, E2b, E2c | `cli/hooks.go` and `cli/command.go`'s `fmt`, `lint`, `enter` and `setup` cases: E2a. The cases `role`, `brief`, `remote`, `job`, `hosts`, `host`: E2b. The cases `outdated`, `upgrade`, `release`: E2c; the `stats` case stays as it is until B3. In `workflow` and `doctor`, each lane owns the calls of its own packages' functions. `cli/undo_test.go`: E2c |
| B3       | E3a, E3b      | `cli/command.go` but its `doctor`, `setup` and `skill` cases, `cli/hooks.go`'s `report.Run` call, `report.Run` in `report/report.go`, and both sides of the runner `release.Stats` takes (its `run` parameter in `stats.go` and the `stats` case): E3a. The `doctor`, `setup` and `skill` cases: E3b. `cli/undo_test.go`: E3a                                  |
| Row 6    | R6            | Alone                                                                                                                                                                                                                                                                                                                                                          |
| Row 7    | T             | Alone; test files only                                                                                                                                                                                                                                                                                                                                         |
| Row 8    | H0, H         | H0's new files and records; H the rest                                                                                                                                                                                                                                                                                                                         |
| Row 9    | D0, D, D late | D0's new files; D and D late by [site](#child-sites)                                                                                                                                                                                                                                                                                                           |

## Steps

### Row 5: returned errors

#### B1, lane E1: the shared layer

Base: the fork. Scope: `internal/report/report.go`, `internal/git/git.go`,
`internal/settings/settings.go`, `internal/settings/lock.go`, `internal/plan/plan.go`,
`internal/plan/record.go`, `internal/plan/lines.go`, the new `report_test.go` and `git_test.go`,
and every other edit its signatures need to build.

1. **Tests.** `internal/report/report_test.go`, new: `TestStops`, a table run by name: a refusal
   prints `refused <what>: <why>. Next: <next> (<who>)` and maps to 3; a failure prints its text
   and `. Next: koryph doctor` and maps to 4; a crash in a command's body prints `stopped unexpectedly (...)` and maps to 4; under `enter` each is a warning as `report.Run` makes it
   today; an undoing that fails after a refusal or a failure gives step 4's line with the first's
   status. `internal/git/git_test.go`, new: `TestGitWords` (AC10), on a repository made in
   `t.TempDir()`: `Must` of a subcommand that fails (`rev-parse` of a ref that does not exist)
   returns a failure whose line holds the subcommand, the exit status and git's text; so do
   `Branch`, `CommonDir` (a directory that is no repository) and `SignedBy` when git fails.
2. **`report`**. `Refuse(what, why, next, who string) error` and `Fail(format string, a ...any) error` keep their names and text, and return `Refusal{What, Why, Next, Who}` and `Failure`.
   `Confirm` and `Answered` return their refusal. `Exit(o IO, command string, err error) int` is
   the one mapping (F7): the line on `o.Err`, then 3 or 4. `Stop`, `Run` and `Run`'s `recover`
   stay as they are until B3 and step 16, so every `recover` that reads a `Stop` keeps working.
3. **The temporary helpers**, at the end of `report.go`, deleted in step 16: `Raise(err error)`,
   `Raised[T any](v T, err error) T` and `Raised2[A, B any](a A, b B, err error) (A, B)`. Where
   `err` is not nil they panic with the `Stop` that `Refuse` or `Fail` panicked with before, the
   same message and status, so output is the same at every boundary.
4. **A failed undoing** (F8): `report.Undone(first, undo error, what string) error` keeps the
   first's type and status, and reads `<first>; the undoing failed too, so <what> may not be as before: <undo>`. A first failure whose text states the restored state (`so <main> is unchanged`, `so flake.nix and flake.lock are as they were`, `so no tag is left here`) is
   built without that clause when the undoing fails, so the line never claims it (the owner's
   answer 3, F8).
5. **`git`**: `Run` returns `(string, int, error)`, `Must` `(string, error)`, and `OnMain`,
   `Branch`, `IdentAuthor`, `CommonDir`, `SigningKey`, `RequireCleanMain`, `SignedBy` and
   `WithSigners` their error last. F9: `run` keeps git's standard error (`exec.ExitError.Stderr`,
   which `cmd.Output` captures), and every failure of a captured `git` child reads `git <sub> failed with exit status <n>: <git's text>`, its lines joined by `; ` through
   `report.Printable`: `Must`'s, `Branch`'s, `SignedBy`'s, and `CommonDir`'s, for which `Open`
   keeps the standard error of `rev-parse --git-common-dir` beside `commonCode`. `koryph push`'s
   fetch of `origin` keeps streaming git's standard error (F20).
6. **`settings`** (`configRefuse`, `Load`, `Policy`, `ReadLock`, `FetchedGlobs`, `pinFault` and
   kin) and **`plan`** (`RequireSlug`, `OnMain`, `Read`, `Parse`, `Slugs`, `RefuseMerged`,
   `Approved`, `RequireSigned`, `RequireAuthor`, `Check`, `CheckPins`, `Of`, `RequireRecord`,
   `Lines`, `Total`) return their error.
7. **Callers above.** Each call of a converted function from another package takes one helper:
   `report.Raise(f())`, `report.Raised(f())`, `report.Raised2(r.Run(...))`. Two shapes need more,
   and E1 owns them: a deferred call becomes `defer func() { report.Raised(r.Must(...)) }()`; a
   converted method passed as a value, as `hook.PreCommit(r, o, r.IdentAuthor)`, gets a closure.
8. **Tests that call changed functions** (the owner's answer 9): `TestConfirmAnswer`
   (`internal/cli/push_test.go`) calls `report.Answered`, which now returns its refusal; it
   compares the returned error's line and status to today's `want`, its every case and expected
   text unchanged. No other test changes at B1.
9. **Note:** each edit outside E1's packages that is not a one-line wrap, and the evidence of
   `TestStops` and `TestGitWords`.

#### B2, lanes E2a, E2b, E2c: the middle layer

Base: the fork with E1's patch. Each converts its packages as E1 did, replaces the helpers E1
left inside them with returned errors, and wraps its own converted functions where
[owners](#owners-at-each-boundary) gives it the caller. The three apply together.

10. **E2a**: `internal/setup/setup.go` (`InstallHooks`, `Generate`, `Enter`, `exclude`, `wrote`),
    `internal/format/format.go` (`Run`, `runFormatter`, `Files`, `Lint`),
    `internal/hook/hooks.go` and `precommit.go` (`secretScan`, `CommitMsg`, `PrePush`,
    `PreCommit`, which returns `func() error`, `checkMain`); `cli/hooks.go`'s hook map.
11. **E2b**: `internal/roles/roles.go`, `guides.go` and, once 0179 is in, `versions.go`
    (`UserSettings`, `RequireIndependence`, `ProjectPages`, `Sources.Require`, `task`, `Run`,
    which `brief` and `role` share, `InstalledGuides`, `planGuides`, and 0179's `planVersions`
    and `VersionGaps`); `internal/job/job.go` and `remote.go` (`Run`, `List`, `Remote`, `job`,
    `SetHost`, `lock`, `readPool`, `Pool`). `TestSlotLock` (`internal/job/remote_test.go`) calls
    `Remote`; it takes the returned error beside the status, and its three subtests assert as
    today.
12. **E2c**: `internal/release/*`. Tests first: `internal/cli/undo_test.go`, new, `TestUndoFails`
    (AC9) with two subtests, the release's tag and the upgrade's restore. Each makes its step fail
    as the existing test of that stop does (`TestRelease`, `TestUpgrade`), and the undoing fail
    through a stand-in `git` first on `PATH` that exits 1 for `tag -d` or for `checkout HEAD --`
    alone and runs the real `git`, found on `PATH` after its own directory, for every other call.
    Each asserts the line holds the first failure, then the undoing's, says the tag or the flake's
    files may not be as before and not that they were restored, and the status is the first's.
    Then: `Run` checks the exit status of `git tag -d` on each way out but a pushed tag, and
    joins its failure with `report.Undone`; `Upgrade`'s `recover` that restores `flake.nix` and
    `flake.lock` becomes the same; `collectStats`' `reason(func())` becomes `reason(err error) string`, and its three `panic(report.Stop{...})` return failures of the same text; `Next`,
    `mergedReleaseTags`, `koryphReleases`, `releaseTags` and `Check` return their error. `printStats`
    returns its error, and until B3 `Stats` calls it through `report.Raise`, its `run` parameter
    unchanged. The stats
    tests' `collectStats` helper (`internal/release/stats_test.go`) keeps its signature and
    assertions; only its call changes if `collectStats` returns an error. One expected value
    changes, as F9 makes it: `TestStatsRelease`'s `why`, used in two fields of its JSON, gains
    git's text, read from the failing `git rev-list --count main` the test already runs, as
    `git rev-list failed with exit status 128: <git's text>. Next: koryph doctor`; the rest of
    that assertion is unchanged (the owner's answer 9 covers call forms; this is F9's approved
    change).
13. **Notes:** each lane's wraps in files it does not own as a package, by file.

#### B3, lanes E3a, E3b: the top layer

Base: the fork with E1's and E2's patches. The two apply together.

14. **E3a**: `internal/workflow/*`, `cli/command.go` but the `doctor`, `setup` and `skill` cases,
    and `report.Run`. Tests first: `TestUndoFails` gains the reset after a status commit that
    does not count (approve, made to fail as `TestApprove` makes it), with the stand-in `git`
    failing `reset`. Then: `Approve`, `Status`, `Merge`, `stated`, `checkCommits`,
    `rebaseAndVerify`, `planTip`, `Push`, `Review`, `Diff` and `card` return their error.
    `commitStatus`'s `recover` becomes explicit cleanup: every way out after it writes the
    plan's file, the failed write itself, a signing that fails before any commit, and every check
    after the status commit, resets `main` to `reset` with `git reset --hard`, as today's
    deferred reset does, joined by `report.Undone`; the signature's refusal keeps its two lines.
    `rebaseAndVerify`'s deferred `worktree remove` returns its failure joined the same way (the
    owner's answer 1). `Diff`'s `panic(err)` when the viewer did not start becomes a failure
    whose line is today's, `stopped unexpectedly (<err>). Next: koryph doctor`, status 4.
    `report.Run(o, command, body func() error) int` maps the returned error through `Exit`, and
    keeps the `Stop` case until step 16; `Command`'s `run` takes `func(r *git.Repo) error`;
    `Hook` calls the new `Run`, an unknown hook's failure as today. `release.Stats`' `run`
    parameter becomes `func(body func(r *git.Repo) error) int` and its call passes
    `printStats`' error, so row 5 builds without `Stop` or the helpers; row 8 moves `Stats`'
    flags and help, not this.
15. **E3b**: `internal/doctor/*`; `cli`'s `doctor`, `setup` and `skill` cases. A check's `run`
    returns `(string, error)`: `finding` becomes a `report.Failure` with its own next step and
    who; `skipped` and `warned` become error types, returned; `runCheck`'s `recover` is left for
    crashes alone, its `FAIL` line as today (F6). `Run`'s `loadErr` and `userErr` are the
    returned errors of `settings.Load` and `roles.UserSettings`. `orcaRefused`, `orcaCall`,
    `configureOrca`, `steady`, `checkSkills`, `lockFindings`, `SkillFetch`, `SkillApply`,
    `commitStaged` and the fetch helpers return their error. `SkillApply`'s `recover`, which
    removes what it wrote, becomes explicit cleanup joined by `report.Undone` (the owner's answer
    1). The `guides` check's warning from `roles.VersionGaps`, when 0179 is in, is a returned
    `warned` with today's text. `TestSteady` (`internal/doctor/orca_test.go`) passes `steady` a
    step that returns an error; its cases and expectations are unchanged. **Note:** every
    `recover` and `panic` left in product code, each with why (AC7).

#### Step 16: row 5's commit

16. Delete `Raise`, `Raised`, `Raised2`, `Stop` and `Run`'s `Stop` case, so `recover` is left
    only in `report.Run` and `doctor`'s `runCheck`, for crashes (AC7). Read every remaining
    `panic(` and `recover(` against E3's list. Tick AC7 to AC10 in `specs/go-structure.md`.
    Build, vet, and **the full prior suite**, `go test -timeout 30m ./...`, as a recorded job,
    `koryph job 0180-row5 go test -timeout 30m ./...`, so AC7's and AC8's unchanged tests are
    proved at this commit before row 7 rewrites them. Commit `refactor(errors): return refusals and failures, explicit cleanup, git's words`. **Review parts P1 and P2 start.**

### Row 6: types and splits, lane R6

Base: row 5's commit. Scope, by hunk: `plan.Plan` and its decoding (`plan.go`); `Config`, `Policy`
and `Load` (`settings.go`); `ProjectPages` and `Run` (`roles.go`); `doctor.go`, `orca.go`'s
`orcaChecks` and `skills.go`'s `checkSkills`; `rebaseAndVerify`'s two lines that read `p.Verify`
(`merge.go`); `card` only (`review.go`). `internal/cli/shape_test.go`, new.

17. **Tests first:** `TestVerifyShape` (AC11, kept behaviour) holds only what no test holds today:
    review's card of a plan approved before the check, its merge at the main branch's tip, and the
    main branch unchanged after the merge behind it is refused. The refusals themselves stay where
    they are: `TestApprove`'s of a `verify:` that is no list and `TestMerge`'s "a verify: that is
    not a list of commands is refused". AC12's messages stay `TestRoleProject`'s.
18. **`plan.Plan.Verify`** (F10): `type Verify struct{ Commands []string; Listed bool }` with an
    `UnmarshalYAML` that never fails: a list of strings fills `Commands` and sets `Listed`;
    anything else leaves `Listed` false. `Listed()` reads it; `rebaseAndVerify` and `card` read
    `Commands`. Refused by `koryph approve` and by a stale merge, at the moment and with the
    message of today.
19. **`settings.Config.Instructions`**: `type Instructions struct` holding, per key, its list of
    strings, the `replace` table of strings, and each entry no such shape can hold, kept as its
    printed form, with an `UnmarshalTOML` that never fails, so `settings.Load` accepts every
    `[instructions]` it accepts today. `ProjectPages` validates where it does today, in the same
    key order and with the same lines: AC12's timing and messages are kept. The `any` left is the
    parameter of the TOML library's own `Unmarshaler` interface.
20. **The agents and sandbox settings** `roles.Run` hands Claude Code: struct types that marshal
    to the same JSON, in place of `map[string]any`.
21. **Splits** (F11, AC13): `doctor.Run` keeps its order and calls one named function per check,
    `orcaChecks`' and the skills' checks included; `settings.Policy` decodes in one function and
    validates in another; `roles.Run` composes in one and starts in another. `job.Run` stays one.
22. Tick AC11 to AC13; commit `refactor: type the boundaries, split long functions`.

### Row 7: test tables, lane T

Base: the fork; its patch applies on row 6's commit. Test files only.

23. **First handoff, before any edit:** the case map below to subtest level, each old subtest
    with its row, which the integrator checks against the files before T goes on.

    | F25 list                 | Today, after 0177                                                                                                                    | Into             |
    | ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------ | ---------------- |
    | `koryph.toml` validation | `TestDoctor`'s config cases, `internal/cli/doctor_test.go`                                                                           | One table        |
    | Which keys may sign      | `TestDelegate`, `internal/cli/approve_test.go`; `TestMergeDelegate`, `internal/cli/merge_test.go`                                    | One table each   |
    | The review levels        | `TestMergeIndependence`, `merge_test.go`                                                                                             | One table        |
    | Protected-path refusals  | `TestDelegate`'s plans `p`, `q`, `n`, `w`; `TestPushDelegate`, `push_test.go`; `TestProtected`, `internal/settings/settings_test.go` | One table each   |
    | Oversize refusals        | `TestMergeSize`, `merge_test.go`                                                                                                     | One table        |
    | Release-next history     | `TestReleaseNextCalculates`, `TestReleaseNextRefuses`, `internal/cli/releasenext_test.go`                                            | Rows run by name |
    | Version precedence       | `TestVersionOrder`, `internal/release/releasenext_test.go`                                                                           | Rows run by name |
    | Doctor's failure lines   | `TestDoctor`, `doctor_test.go`                                                                                                       | One table        |

24. **Tables** (F25, AC30): rows run by name with `t.Run`; a row whose state matters gets its own
    repository. No case is dropped or weakened.

25. **Ordered tests stay** (F26, AC31): `TestMerge`'s re-verification of a stale branch and its
    "a failed done step leaves main where it was"; `TestRemote` (`remote_test.go`) and
    `TestSlotLock` for the slots' order; `TestJob` (`job_test.go`) for the signals. Each keeps its
    steps and assertions in order.

26. **Shared helpers** (F26): the settings commit, the user's settings file and the ordinary
    review note, each one helper in `internal/cli/helpers_test.go`, new; nothing else there.
    The suite's `func setup` (`precommit_test.go`) becomes `setupSuite` and `var roles`
    (`roles_test.go`) `roleNames`, so row 8 can drop `cli`'s import aliases.

27. `go.mod` gains nothing (AC29). **Note:** `go test -v` of every test it touched, before and
    after, with the same count of passing cases. Tick AC29 to AC31; commit `test: tables and shared helpers`.

### Row 8: help and completion

#### Lane H0: the new files

Base: the fork. Scope: `internal/cli/commands.go`, `help.go`, `completion.go`,
`internal/cli/help_test.go`, `pkgs.zsh` in `flake.nix`'s dev shell, `docs/decisions/0010-dependencies-and-command-line.md` and its line
in `docs/decisions/README.md`.

28. **Tests** in `help_test.go`: `TestHelp` (AC14), `TestCommandList` (AC15), `TestCompletion`
    (AC18). `TestCompletion` runs each script in `bash` and in `zsh` from the dev shell, which
    gains `pkgs.zsh` in `flake.nix`'s `devShells` `packages` (H0 owns that line), in a
    project with two plans and outside any repository, and checks the words offered after
    `koryph `, `koryph approve `, `merge `, `review `, `diff `, `role implementer ` and `brief implementer `: in bash through the script's function with `COMP_WORDS` and `COMP_CWORD` set,
    reading `COMPREPLY`; in zsh through the function with `compadd` replaced by one that prints
    its words. They fail until the table is wired.
29. **`commands.go`**: `type command struct` with the fields of F12 (name, operands, summary,
    help, whether the tail is raw, the flags as spelt, and `run`, filled by H), and the table:
    every command of `Usage`, `skill` with its `fetch` and `apply` lines, `version`, `hook`,
    `help` and `completion`. Each help follows the form `stats`' has today, which `TestStats`
    asserts byte for byte: usage line, flags, operands, environment variables read, exit
    statuses. The variables are those the code reads for that command today (`CONFIRM`,
    `OVERSIZE`, `PLAN_SIGNING_KEY`, `XDG_CONFIG_HOME` or `HOME`); row 9 adds `KORYPH_DEBUG`.
30. **`help.go`**: the command list with summaries, and one command's help.
31. **`completion.go`**: the scripts, built from the table's names. For a slug, each runs
    `koryph status 2>/dev/null` and takes from each line the last field, `plans/<slug>.md`,
    without `plans/` and `.md`; outside a project `status` fails, prints nothing on standard
    output, and only command names are offered (the owner's answer 6). Another shell's name is
    refused, naming the two.
32. **The decision record** `0010` (the owner's answer 5): the rule of
    [what changes elsewhere](../specs/go-structure.md#what-changes-elsewhere) for modules (the
    TOML and YAML parsers are koryph's only ones; another takes a record with its measured size,
    licence and network packages) and the command line (`flag` with one table and koryph's own
    completion, no command-line library).

#### Lane H: the wiring

Base: row 7's commit with H0's patch. Scope: `internal/cli/command.go`, `hooks.go`,
`commands.go`'s `run` fields, `cmd/koryph/main.go`, `internal/release/stats.go`'s `Stats` and `statsHelp`, the six pages of
`docs/user/` in `files:`, `specs/engine.md` F1.

33. **Tests first** in `help_test.go`: `TestOperands` (AC16), one table holding every row of
    F16's table as the amendment corrects it (`approve` and `diff`'s arities 2, `skill`'s row);
    `TestRawTails` (AC17): `koryph job t go test -run X` runs `go test -run X`; the line reads end
    of file from standard input; its standard output and standard error arrive in order on
    koryph's standard output and in the record; `koryph hook commit-msg -msg` reads the message
    from the file `-msg`, an argument that starts with `-` (a refused subject in it is refused,
    so a dropped argument fails the test); `koryph hook pre-push origin <url>` with git's lines
    on standard input refuses a push the lines name as `PrePush` does today, so the hook read
    them unchanged;
    `TestStatuses` (AC19), one table over the commands.
34. **Dispatch from the table** (F12, F13, F16, F17): `cli.Command(args []string, b Build, stdout, stderr io.Writer) int` replaces `Command`, `Hook`, `Usage` and `usage`. Every word
    starting with `-` before the first operand is checked before any is acted on: it is `-h` or
    one of the entry's flags spelt as today, and any other, `--`, `-` and `--json=true` included,
    is a usage error, 2, beside `-h` too (the owner's answer 7; `TestStats`' cases stand). Then
    `flag` (`ContinueOnError`, its output discarded) parses the declared flags. `-h` and `koryph help <command>` print before any project state is read. `hook` and `job` pass their tails on
    unparsed, the hook reading koryph's standard input as git gave it and the job's line with no
    standard input. `skill` keeps its dispatch: `fetch` with one to three operands, `apply` with
    none, else 2. Every other case keeps its operands' handling, row by row of F16.
35. `cli` imports `roles` and `setup` without the aliases `kroles` and `ksetup`, now that row 7
    renamed the suite's `roleNames` and `setupSuite`.
36. **`main`** keeps the linker's values and the tools' `PATH`, composes the text `koryph version`
    prints today into `Build.Version`, and calls `os.Exit(cli.Command(os.Args[1:], b, os.Stdout, os.Stderr))`.
37. **Docs** (F14, the owner's answer 4): in `docs/user/config.md`, `install.md`, `jobs.md`,
    `review.md` and `skills.md`, a sentence that states a command's operands, environment
    variables or statuses links to `koryph help <command>` in place of the syntax; what a step
    means stays. `troubleshooting.md`'s "`koryph stats` is the only command that reads flags"
    becomes true of every command: `-h`, and a usage error, 2, for any other `-` word.
    `specs/engine.md` F1: `koryph help` and `koryph completion` are two more commands, and every
    command takes `-h`.
38. Tick AC14 to AC19 (AC33 stays open); commit `feat(cli): one command table, help and completion`.

### Row 9: progress and diagnostics

#### Lane D0: the new files

Base: the fork. Scope: `internal/report/progress.go`, `diagnostics.go`, `diagnostics_test.go`.

39. **Tests first**, in-process: `TestProgress` (one line `koryph <command>: <text>`; in JSON mode
    a record instead) and `TestRecords` (F21, F22): none with `KORYPH_DEBUG` unset or empty; text
    for `1` and any other value but `json`; JSON lines with no prefix; program, arguments,
    directory, status and duration, the duration from an injected clock; a launch record with
    neither; an argument over 256 bytes as its length; a `verify:` step by its plan's path and
    number, a job by its name, a tool by its name; the values of the entry masked wherever they
    stand, and an argument composed from one (the owner's answer 2, F22 as amended).
40. **`progress.go`, `diagnostics.go`**: the progress line; the `log/slog` handler chosen from
    the value; `Child`, which a site calls before it starts a child and whose returned function it
    calls after the child's `Wait`, writing that child's record; `Launched` for the harness
    `koryph role` becomes; the masking, given the entry's values. Logger and clock are parameters
    here; D late puts them on `report.IO`.

#### Child sites

Every site where koryph runs a child, its owner, and how its record is written:

| Site                                                                                                                                                         | Owner  | Record                                    |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------ | ----------------------------------------- |
| `git.Repo.run` (`git.go`)                                                                                                                                    | D      | One per call                              |
| `job.Run`'s `sh -c` line (`job.go`)                                                                                                                          | D      | After its wait; the line named by the job |
| `job.job`'s script, `ssh`, and the `git bundle` piped into it (`remote.go`)                                                                                  | D      | One each, after each's own wait           |
| `format.runFormatter` (`format.go`)                                                                                                                          | D      | The tool named by its name                |
| `hook.secretScan`'s `gitleaks` (`hooks.go`)                                                                                                                  | D      | One                                       |
| `release.Run`'s signed tag and push; `Upgrade`'s `step` (`release.go`, `upgrade.go`)                                                                         | D      | One each                                  |
| `commitStatus`'s signed commit (`approve.go`)                                                                                                                | D      | One                                       |
| `Push`'s fetch and push (`push.go`)                                                                                                                          | D      | One each                                  |
| `Diff`'s `git diff` piped into `delta` (`review.go`, `Diff` only)                                                                                            | D      | One each, after each's wait               |
| `rebaseAndVerify`'s `verify:` steps (`merge.go`)                                                                                                             | D late | The plan's path and step number           |
| `roles.Run`'s start, `syscall.Exec` (`roles.go`)                                                                                                             | D late | `Launched`, before the exec               |
| `doctor.go`'s `ssh-keygen`; `orca.go`'s `orca`, `sqlite3`, `ps`; `skills.go`'s `git diff`; `skillfetch.go`'s `sourceGit`, `cat-file --batch`, `commitStaged` | D late | One each, after each's wait               |

#### Lane D

Base: row 5's commit with D0's patch. Scope: the D sites above; `job.Remote`'s two lines;
`release.Run`'s and `Upgrade`'s progress lines; `internal/cli/remote_test.go`'s prefix
assertions; `internal/cli/diagnostics_test.go`, new.

41. **Tests first**, running the suite's built binary: `TestProgressLines` (AC20 to AC22),
    `TestLaunchRecord` (AC24, with a stand-in harness), `TestMasking` (AC25; it includes a merge
    whose second `verify:` step fails, in JSON mode, and asserts that the refusal's record names
    `plans/<slug>.md` and step 2 and holds no text of the step's command), `TestStreamsKept`
    (AC26, AC28), `TestNoFile` (AC27). `TestStreamsKept` runs each case with `KORYPH_DEBUG`
    unset, `1` and `json`: standard output's bytes, a `verify:` line's two streams, what koryph
    reads from a captured `git`, what the piped child receives, and a job's output and record are
    the same in all three, once the record lines, which the test tells by the handler's start, are
    taken from standard error.
42. **Approved changes to existing assertions** (F19): `TestRemote`'s `^remote: job on local$`
    becomes `^koryph remote: job on local$`, and its `remote: job on box-x` becomes `koryph remote: job on box-x`. `remote: make probe at ...` is the job script's own line, a child's output
    (F20), and stays.
43. Each D site is wrapped in `report.Child`, its streams as F20 routes them. Progress: `koryph remote`'s host line always and its wait line only when every matching slot is busy, both
    prefixed `koryph remote:`; a release's signing and push; `koryph upgrade` before `nix`
    fetches. `koryph job` prints none.

#### D late, and row 9's commit

Base: row 8's commit with D0's and D's patches. Scope: the D late sites; `report.go`'s `IO` and
`Exit`; `cli`'s entry; `Build`; `main.go`'s `Build.Now`; every help's environment line;
`internal/cli/stats_test.go`'s help text; `specs/engine.md` N8.

44. **Tests first**, in-process: `TestDiagnostics` (AC23) calls `cli.Command` in the suite's
    package with `Build.Now` a clock that steps a fixed duration per reading, under `t.Chdir`
    and `t.Setenv`, and checks each mode's records and that every duration is the clock's.
    Commands that become the harness are never called in-process; `TestLaunchRecord` covers them.
45. **The entry**: `KORYPH_DEBUG` read once; `report.IO` gains the logger and the clock, from
    `Build.Now`, which `main` sets to `time.Now`.
46. **`report.Exit`**: in JSON mode, after a refusal's line, a record of the refusal through the
    masking: its command, status, what, next and who, and its why. A failure gets no record, as
    F21 and F22 scope records to refusals; its line is as today. A refusal whose why quotes a line
    F22 masks carries the name to record instead: `rebaseAndVerify`'s failed step's refusal gives
    `plans/<slug>.md` and the step's number, never the command's text (F22 as amended).
47. **Merge** (F19): a progress line for the rebase of a branch behind the main branch, and one
    per `verify:` step showing its command; the `verify: <command>` line on standard output goes.
48. **Helps**: each names `KORYPH_DEBUG`, which every command now reads (F21, AC14); `TestStats`'
    help text changes in that one line, an approved change.
49. `specs/engine.md` N8 gains the spec's sentence. Tick AC20 to AC28, and AC33 now that rows 8
    and 9 have both landed; commit `feat(report): progress and diagnostics`.

### Rebuild on the new main

50. **When.** Once 0179 has merged: before step 16 if it has by then, else after row 9's commit.
    Final evidence (step 52) waits for it.
51. **How.** Make a clean checkpoint first, and reset nothing until it is complete: write the
    old tip's id and `git format-patch <fork>..HEAD` into `../0180-patches/rebuild-<n>/`, the
    staged work as `git diff --cached --binary`, the unstaged edits to tracked files as `git diff --binary`, and the untracked files' list with a copy of each; the lane patches not yet applied
    stay where they are. Check that `git status --porcelain` shows nothing the checkpoint does not
    hold. Then, on the plan branch, `git reset --hard main`, and replay each row in order with `git cherry-pick -n <old row commit>` (or its saved
    patch through `git apply --3way --index`), resolve, and commit through the hooks with the
    same message. Re-apply the staged work, then the outstanding patches, with `--3way`. Row 5's
    replay converts 0179's code as E2b and E3b say (`InstalledGuides`' `report.Fail`,
    `planVersions`, `VersionGaps`, the `guides` check's warning), keeping its warning's text and
    its tests (`TestGuideLoading`, `TestVersionPages`, `TestVersionRange`, `TestBudget`)
    unchanged. If row 5 was already committed, the full prior suite of step 16 is recorded again
    at the new row 5. The parts whose commits changed beyond the replay, P1 and P2 at least, are
    reviewed again on `git range-diff` of old and new.

### Verify

52. With 0179 merged and the fork point at `main`'s tip: every `verify:` line as a recorded job
    at the branch's tip (`koryph job <name> <line>`), the worktree clean. After a fix cycle, the
    same at the new tip. If `main` moves before the merge, steps 51 and 52 run again first.

## Review

One review, by Codex, started from the main session (workflow subagents abandon backgrounded
Codex runs; each output file is checked to be not empty). `koryph.toml` asks `harness`
independence: Codex reviews what Claude implemented, so every part is at `harness`, and the
note's `Independence:` says so. All parts and the whole pass are **round 1**: one verdict and
one count of gating findings. Each part gives at most five numbered findings; the count covers
all.

| Part  | Reads                                                                                            | Criteria                                                                                      | When                               |
| ----- | ------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------- | ---------------------------------- |
| P1    | Row 5's commit in `report`, `git`, `settings`, `plan`, `setup`, `format`, `hook`, `roles`, `job` | AC7, AC10                                                                                     | After step 16, while wave 2 builds |
| P2    | Row 5's commit in `workflow`, `doctor`, `release`, `cli`, and the recorded full prior suite      | AC7 to AC9                                                                                    | After step 16                      |
| P3    | Row 6's commit                                                                                   | AC11 to AC13                                                                                  | After step 52                      |
| P4    | Row 7's commit, tests only, against T's case map                                                 | AC29 to AC31; no case removed or weakened                                                     | After step 52                      |
| P5    | Row 8's commit                                                                                   | AC14 to AC19, AC33's record                                                                   | After step 52                      |
| P6    | Row 9's commit                                                                                   | AC20 to AC28, AC33                                                                            | After step 52                      |
| Whole | `git diff main...plan/0180-go-structure-finish` and the job records                              | Rows interfering; no panicking form; AC34; false statements in docs; size; the runaway checks | After step 52                      |

Fixes for P1 and P2 may be written when known; they are cycle 1 with the rest. Round 2 is one
session that checks the fixes only. A later cycle runs only when the count fell.

**The split rule.** If the loop stops with gating findings open, the plan keeps the longest run
of rows from row 5 with none open; if row 5 has one, no row is kept and the owner re-plans. The
owner edits this plan on `main` to the kept rows (`files:`, `size:`, `verify:` naming only their
tests, `status: draft`) and approves it; the integrator saves the branch as in step 51, resets it
to the new `main`, replays the kept rows and the fixes that apply to them, commits through the
hooks, and records the verify lines at the new tip. AC33 stays open unless rows 8 and 9 are both
kept. The rest becomes a new plan.

## Applying the spec amendment

`research_notes/drafts/spec-go-structure-whole.patch` is the diff from `specs/go-structure.md` at
`004c60d` to the amended draft. It touches neither AC1 nor AC6. On `main`, after 0177 merges:
`git apply --3way ../research_notes/drafts/spec-go-structure-whole.patch` from the
repository's top, then commit. 0177's ticks stay
(checked: the patch applies cleanly to the file with AC1 and AC6 ticked).

## Expected size

`size: 2400` is an **estimate**, the owner's figure of 2026-12-17: added product lines as koryph
counts them (every path but tests, docs, `plans/` and `refinement.uncounted`). The temporary
helpers are never committed and count nothing.

**Counting the stopping calls.** At `004c60d`, in product Go files under `internal/` and `cmd/`
(6,330 lines): 142 `report.Refuse(`, 53 `report.Fail(` and 82 `.Must(` calls, 277, the analysis'
and the review's figure; beside them doctor's own forms, 26 calls of `finding` and 14
`panic(skipped(...))` or `panic(warned(...))`, and 3 `panic(report.Stop{...})` in `stats.go`:
320 sites, and 8 `recover`. The planner counts the same patterns again after 0177 and after
0179, whose `report.Fail` calls in `guides.go` and `versions.go` and one `panic(warned(...))` in
the `guides` check are row 5's too.

| Row             | Spec's part    | At today's code | What the lines are                                                                                              |
| --------------- | -------------- | --------------- | --------------------------------------------------------------------------------------------------------------- |
| 5 errors        | 615 to 1,005   | 800 to 1,500    | Error types and the exit mapping; `if err != nil { return ... }` at about 320 sites; five cleanups; git's words |
| 6 types, splits | 150 to 240     | 200 to 310      | Three typed boundaries; about 25 check functions; two splits                                                    |
| 7 tables        | 0              | 0               | Tests only                                                                                                      |
| 8 help          | 210 to 340     | 250 to 400      | The table with every command's help text; dispatch; two completion scripts                                      |
| 9 progress      | 225 to 360     | 250 to 400      | Progress lines; `slog` set-up and masking; `report.Child` at about 25 sites; the JSON refusal record            |
| **All**         | 1,200 to 1,945 | 1,500 to 2,600  |                                                                                                                 |

Over 2,400 the note needs `Over target:`; over 4,800 the owner signs with `OVERSIZE`. Tests, not
counted: about 1,500 to 2,500 added, and row 7 about 60 to 300 removed.

## Risks

- **Patches that collide** inside a boundary are settled by the owners' table; across
  boundaries by `--3way` against the staged base. T meets the tests F8 and F9 changed at row 5;
  its patch is applied after row 6.
- **`go test -run` passes when no test matches.** Each named-test line runs with `-v`; the
  reviewer reads every name's `--- PASS` in the record.
- **The stand-in `git` of `TestUndoFails`** finds the real `git` on `PATH` after its own
  directory, and fails only the one call its subtest names.
- **zsh in `TestCompletion`** comes from the dev shell (`pkgs.zsh`, step 28) on every host the
  suite runs on; without it the test fails, it does not skip.
- **`main` moving after step 52.** The merge is not left to rebase onto it: the integrator
  replays the branch on the new `main` as step 51 does, records the verify lines again at the new
  tip (step 52), and has the parts whose commits changed reviewed again on `git range-diff`
  before `koryph merge` runs, so the merged tip is the reviewed and verified one.

## For the reviewer

- Read each part from its commit: `git show <row commit> -- <paths>`. After a rebuild, read
  `git range-diff` of old and new.
- Structure is read, not grepped by a `verify:` line: AC7 (every `panic(` and `recover(` in
  product code, against E3's list: `recover` only in `report.Run` and `runCheck`), AC12 (no `any`
  at the three boundaries of F10 but the TOML `Unmarshaler`'s parameter), AC13, AC29, AC1 (the
  imports still point up the map).
- AC7 and AC8 are judged at row 5's commit: the recorded full prior suite there, and `git diff <fork> <row 5> -- '*_test.go'` showing only the new tests and the call forms of
  `TestConfirmAnswer`, `TestSlotLock`, `TestSteady` and the stats helper, with no assertion
  changed.
- AC34: `TestNoNetworkClient` passes in `make test`'s record; `git diff <fork> HEAD -- go.mod go.sum` is empty.
- Each lane's note holds the evidence of [its kind](#evidence).
- Row 7: every old subtest has its row (T's case map); a dropped case is kind 5.
- Messages: no line changes but those F8, F9, F13, F16, F19 and F21 approve; the existing
  assertions that change are step 42's and step 48's alone.

## Owner answers

The owner answered on 2026-12-17, accepting every recommendation of the first draft:

1. The cleanups of a skill's apply and of merge's temporary worktree report a failed undoing as
   F8's three do; tested by their existing tests; AC9 unchanged.
2. Masking covers the values koryph reads at its entry and arguments composed from them; a
   child's environment is never recorded. Written into F22 by the amendment.
3. A failed undoing reads `<first>; the undoing failed too: <undoing's>`, refined in step 4 so it
   never claims the state was restored.
4. Help links in `docs/user/` only.
5. The decision record is 0010.
6. Completion takes slugs from `koryph status`.
7. Only `-h` and today's flag spellings; every other `-` word before the first operand keeps
   today's rejection.
8. The spec's closing docs come in a plan after Kinetavo's adoption, an exception recorded in
   the spec's decision paragraph.
9. Tests that call a changed function change only in the call's form, their assertions not at
   all.

And N1 is restated as "measured at the last plan's merge".

## For the owner

Nothing open.
