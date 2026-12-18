---
issue: none
spec: specs/onboarding.md
status: approved
size: 450
files:
  - internal/doctor/onboard.go
  - internal/doctor/doctor.go
  - internal/cli/commands.go
  - internal/cli/command.go
  - internal/cli/onboard_test.go
  - internal/cli/doctor_test.go
  - internal/cli/help_test.go
  - internal/cli/remote_test.go
  - internal/cli/setup_test.go
  - assets/harness/claude/settings.json
  - assets/docs/workflow.md
  - docs/user/install.md
  - docs/user/troubleshooting.md
  - docs/dev/security.md
skills: []
verify:
  - make lint
  - go test -count=1 -v -run '^(TestOnboard.*|TestDoctor.*|TestHarness|TestHelp|TestCommandList|TestCompletion|TestOperands|TestMakeInclude|TestBudget|TestNoTransportOrSSH)$' ./internal/cli
  - go test -count=1 ./internal/doctor
  - make site-build
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0189: `koryph onboard` and the steering warning

One command takes a repository from nothing to an onboarder session: it writes the files the project
owns, locks, commits, checks, pushes after a confirmation, runs `koryph setup` and starts the role.
`koryph doctor` warns while the steering is not approved. Spec: UC1, F1 to F3, F10; AC1 to AC5, AC8 and
AC9. Why: [decision 0006](../docs/decisions/0006-onboarding-steward.md).

**Parallel with [0188](0188-onboarder-steward-roles.md),** which shares no file with this plan and
brings the role this command starts. Both must merge before the recorded runs of AC10 to AC13.

## Steps

01. **Where it lives.** `internal/doctor/onboard.go`, package `doctor`: the command needs doctor's
    `pointer`, `claude`, `config` and `trust` checks, and the package already holds the commands that
    need its checks (`SkillFetch`, `SkillApply`, `ConfigureOrca`). `Onboard` takes the repository, the
    IO, the embedded files, the stamp, koryph's repository address and its release. One table of the
    seven owned files (F3) holds each path, what the command writes and the check of a present one.

02. **Which state, and what to do** (UC1 step 2). Nothing is written before this step ends, and each
    refusal has the form of N5. First the refusals that hold in every state, in this order: a development
    build (2a); a `koryph.toml` that does not load (2f); a checkout off the main branch (2b); no `origin`,
    or one that cannot be reached (2c); no readable signing key or no `user.email` (2d). `git ls-remote`
    tells an `origin` without the main branch from one that cannot be reached; then the branch is fetched.

    The first row that holds decides. `L` is the local main branch, `R` the fetched one.

    | State     | `L` and `R`                                                                                                                        | The command                                                                                                           |
    | --------- | ---------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
    | published | `R` holds all seven owned files, and `L` contains `R`                                                                              | step 3 with none absent allowed, then step 6, whatever else `L` or the working tree holds                             |
    | refused   | `L` lacks a commit of `R`                                                                                                          | 2e: pull with `--ff-only`, or reconcile where `L` has commits of its own. Before the hooks: pulling is the way out    |
    | refused   | any hook file calls `koryph hook`                                                                                                  | 2h                                                                                                                    |
    | refused   | the working tree has a change outside the owned files, untracked ones included                                                     | 2b                                                                                                                    |
    | new       | `L` is `R`, or neither has a commit                                                                                                | step 3 with absent files allowed, then steps 4, 5 and 6                                                               |
    | pending   | `L` is one commit ahead of `R`, or its only commit when there is no `R`; it changes only owned files, and its tree holds all seven | no owned file may differ from that commit; step 3 with none absent allowed; then steps 5 and 6, with no second commit |
    | refused   | anything else                                                                                                                      | 2e: the owner pushes or drops `L`'s own commits first                                                                 |

    A commit with `AGENTS.md` alone is in the last row, even with the other six in the working tree. In
    the pending state an owned file that differs from the commit is refused with the next step
    `git commit --amend` with that file, so what is checked, shown and pushed is one thing. koryph amends
    nothing itself.

03. **One check of the owned files** (F3), one function for every state, on the working tree. Its one
    parameter is whether a file may be absent. It prints every lack of every file, then refuses once (2f).
    It changes neither the working tree nor the index. Absent means in neither the working tree nor `L`: an
    owned file `L` holds and the working tree lacks is refused, to be restored, and never written anew.
    A staged change to an owned file, other than intent-to-add, passes only when what is staged is what
    the working tree holds; a staged deletion is refused. So `git add` never drops an edit of the owner's.

    | File                                     | Passes when                                                                                                                                                      |
    | ---------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
    | any, with a change git has not committed | its bytes are what step 4 writes; for `flake.lock`, `flake.nix`'s are, and the pair passes below                                                                 |
    | `AGENTS.md`                              | doctor's `pointer`                                                                                                                                               |
    | `CLAUDE.md`                              | a line is `@AGENTS.md`                                                                                                                                           |
    | `.claude/settings.json`                  | doctor's `claude`                                                                                                                                                |
    | `trust/approvers`, `trust/authors`       | an entry names `user.email`; in `trust/approvers` with the signing key's public half, from `<key>.pub` or the file itself when it is one; neither readable is 2d |

    The flake and its lock are judged together:

    | `flake.nix`                    | `flake.lock` | Result                                                                                              |
    | ------------------------------ | ------------ | --------------------------------------------------------------------------------------------------- |
    | absent                         | absent       | passes where absent files are allowed; step 4 writes and locks                                      |
    | absent                         | present      | refused: remove the lock, or restore its flake                                                      |
    | what step 4 writes             | absent       | passes where absent files are allowed, with no `nix eval`, which fails without a lock; step 4 locks |
    | any other                      | absent       | refused: lock it and commit both                                                                    |
    | present, one of them untracked | present      | refused: `git add` both, since nix reads only what git tracks                                       |
    | present                        | present      | the `nix eval` below decides, also for a flake the command wrote                                    |

    The eval is `nix eval --json --no-update-lock-file` of `.#devShells.<system>.default`, `<system>` from
    the running Go platform, with
    `--apply 's: { hook = s.shellHook or ""; koryph = map (p: p.version or "") (builtins.filter (p: (p.pname or "") == "koryph") ((s.nativeBuildInputs or []) ++ (s.buildInputs or []))); }'`.
    It passes when a line of `hook` starts with `koryph enter` and one version is at least `onboardSince`,
    by `release.CompareVersions`. nix is called as `koryph upgrade` calls it. `onboardSince` is a constant,
    the first release with this command: `1.1.0`, since a feature after 1.0.0 makes the next number that.
    The release's plan checks it.

04. **Write, lock, commit** (UC1 steps 3 and 4), in the new state only. Write each absent file but the
    lock. `git add` all owned files there are, those an earlier run left untracked too. With no
    `flake.lock`, run `nix flake lock`, as `koryph upgrade` does, and `git add` it. Commit the seven paths
    alone, with the subject `chore: bring the repository under koryph`. A failure leaves the files (3a, 4a),
    and a rerun is in the new state again. The flake is:

    ```nix
    {
      inputs.koryph.url = "github:<owner>/<name>/v<release>";
      inputs.nixpkgs.follows = "koryph/nixpkgs";

      outputs =
        { nixpkgs, koryph, ... }:
        {
          devShells = builtins.mapAttrs (system: packages: {
            default = nixpkgs.legacyPackages.${system}.mkShell {
              packages = [ packages.koryph ];
              shellHook = "koryph enter";
            };
          }) koryph.packages;
        };
    }
    ```

05. **Check and push** (UC1 steps 5 and 6). Read the settings again, now that the main branch has a
    commit, and run doctor's `config` and `trust`; either failing stops here (5a).

    The commit's full id is `MainID`, which that reading of the settings captured and the two checks read. Use
    that value alone for the rest: print
    `git show --stat` of it; run `git rev-list --quiet` on it, since gitleaks exits 0 on a commit git cannot
    read; scan it with `SecretScan` and `--log-opts=--root -1 <id>`, where `--root` shows a first commit whole
    whatever `log.showRoot` says; ask with `report.Confirm`; push `<id>:refs/heads/<main>` to `origin`, and
    nothing else. No branch name stands for the commit after the capture. A refusal of the remote is 6b, with
    git's words above.

06. **Setup and the role** (UC1 steps 7 and 8). Three runs of
    `nix develop --no-update-lock-file --command …` in the repository's top:

    1. `koryph setup`, with the terminal;
    2. `koryph doctor`, its output read: the line `ok    version:` must be there. It is the existing drift
       check (`setup.Drift`), run by the koryph whose files the entry wrote, which may be another release than
       this one. A missing, changed or extra file under `.koryph/` is its `FAIL`. Doctor's other lines and
       its exit status decide nothing here, and its `version` line is printed when it is not `ok` (7a);
    3. `koryph role onboarder`, in koryph's place, so a missing harness (8a) is that command's own refusal and
       status.

07. **The command.** One entry in `commandTable`, after `setup`, with no operand: an operand is a usage
    error. Its help names `CONFIRM`, `PLAN_SIGNING_KEY` and `HOME`. The command list, `koryph help onboard`
    and the completion follow from the entry: koryph keeps no generated command page in the repository, so
    there is none to update.

08. **Doctor's `steering` check** (F8, F10), after `pointer`. It reads `specs/project.md` as the main
    branch holds it. For each of the headings `## Objectives`, `## Users and markets`, `## Team` and
    `## Constraints` that is missing or has no text before the next `#` or `##` heading, and for each line
    with `(unconfirmed)`, it names the heading or the line number in one `warn` line, with the next step
    `koryph role onboarder`. Approved, it is `ok`. It is never a `FAIL`. Neither `approve`, `merge` nor
    `push` reads it (F9).

09. **The baseline** (AC5). `assets/harness/claude/settings.json` denies `Bash(koryph onboard)`,
    `Bash(koryph onboard *)` and `Bash(nix run * onboard*)`, beside the rules for `koryph setup`. koryph's
    own `.claude/settings.json` does not change here: its doctor runs the last release, and the plan that
    takes koryph to the next one adds the rules, as the [engine spec](../specs/engine.md) UC2 says.

10. **`assets/docs/workflow.md`,** 39 bytes, no more ([budget](#start-budget)): "An owner-mode merge or
    push, the push of `koryph onboard` and every release require confirmation.", and in the guard table
    "setup, onboard, raw push".

11. **User and developer pages.**

    - `docs/user/install.md`: the bootstrap is `nix run github:koryph/koryph/<tag>#koryph -- onboard`; what
      it writes, what a present file must hold, that it asks before its one push, and that it goes on
      where it stopped. The order by hand stays as what the command does, for who cannot run it. Under
      Update: doctor names the baseline rules a release adds, and the upgrade's plan adds them.
    - `docs/user/troubleshooting.md`: the `steering` row, and each refusal of step 2 whose way out is more
      than its own line: hooks installed before the bootstrap, a remote that protects its main branch.
    - `docs/dev/security.md`: the baseline's list names `koryph onboard`.

12. **Tests.** `internal/cli/onboard_test.go`, with a local bare remote and a stand-in for `nix` first on
    `PATH`. The stand-in behaves as nix was seen to ([evidence](#evidence)): `flake lock` fails while git does not
    track `flake.nix`, and else writes a lock naming the flake's hash; `eval` fails without
    `--no-update-lock-file`, with no lock, with one of another flake, or with either file untracked, and else
    answers from a file the case sets; `develop` fails on the same, and else runs `koryph enter`, then its
    command. `koryph role onboarder` it only records, so these tests need nothing of plan 0188.

    - `TestOnboard` (AC1): the order of the calls, the one commit and its files, what the remote holds,
      `config` and `trust` of doctor; then a second run, without and with a later local commit.
    - `TestOnboardPushesTheConfirmedCommit` (AC1, F2): a stand-in for `gitleaks` runs the real one, then
      commits a file on the local main branch. So the branch has moved after the capture and before the push,
      with no clock. The remote's main branch must be the id that was listed and confirmed. One row has a
      secret in a root commit, with `log.showRoot` off, and is refused.
    - `TestOnboardRefusals` (AC2): one row for each refusal AC2 lists and each refused row of step 2's table,
      among them the `AGENTS.md`-only commit with the other six files in the working tree. Each row compares
      the files, what is staged, the local branches and the remote before and after.
    - `TestNoTransportOrSSH`: `onboard` joins the commands that may use the network, as engine F9 says.
    - `TestOnboardPresent` (AC3): one row for each lack and each row of the flake's table; one with the
      owner's edit staged and the generated bytes in the working tree, refused with both unchanged; one with two files
      lacking; one with a committed file deleted from the working tree; one with all files passing and unchanged.
    - `TestOnboardStops` (AC4): one row for each stop. The cause is then removed and the command run again,
      which must reach the onboarder's start with one bootstrap commit in all. Among them: a failed lock, with
      the generated files untracked again; a confirmation refused, then given, with no second commit; an
      uncommitted correction of the pending commit, refused until it is amended; a tracked `.koryph/` whose
      `VERSION` is right and one of whose files is missing.
    - `doctor_test.go`: `TestDoctorSteering` (AC8, AC9), a table over the main branch's page, each with the
      verdict and the status; an uncommitted change of the page changes no line; a plan is approved,
      merged and pushed without steering.
    - `doctor_test.go`, `TestHarness` (AC5): the three rules of step 9 are written out in the test. Each must be
      in the shipped baseline, and with each alone removed from the project's file, doctor must fail naming
      it.
    - `help_test.go`: the entry's environment and an operand row. `setup_test.go`: `onboard` joins the
      commands without a make target.

None of these paths is a protected one, so the plan takes the ordinary approval.

## Evidence

Run on 2026-12-18 with koryph 1.0.0 and the nix of this machine, in a throwaway repository with the
flake of step 4 at v1.0.0:

| Case                                                                          | Result                                                           |
| ----------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| `nix flake lock` with `flake.nix` not added to git                            | exit 1, naming `git add`                                         |
| The same after `git add`                                                      | exit 0; the lock is added with `git add -N`, so step 4 adds it   |
| Step 3's `nix eval`                                                           | `{"hook":"koryph enter","koryph":["1.0.0"]}`                     |
| The same in koryph's own repository, whose shell hook has more lines          | the hook whole, `["1.0.0"]`                                      |
| `flake.nix` moved to another tag, the lock unchanged                          | exit 1, "requires lock file changes but they're not allowed"     |
| The same with `--no-write-lock-file`                                          | exit 0, hiding the mismatch: not to be used                      |
| No `flake.lock`                                                               | exit 1, the same words as the mismatch                           |
| `nix develop --no-update-lock-file --command koryph doctor`, after its entry  | `ok    version: 1.0.0 …`, though doctor exits 1 for other checks |
| The same with `.koryph/` tracked, its `VERSION` right and one file missing    | `FAIL  version: .koryph/docs/plans.md differs …`                 |
| `gitleaks git --log-opts="-1 <id>"`, a root commit, with and without `--root` | exit 0, "1 commits scanned"                                      |
| The same with an id git does not hold                                         | exit 0, "0 commits scanned": so `git rev-list` runs first        |

## Why koryph, not Orca

Orca opens a repository that is ready; it writes no flake, trust list or hook. nix and git do the work
here; koryph adds the order, the checks and a safe rerun.

## Expected size

About 450 added product lines; expect 380 to 520.

| Part                                                                                            | Lines | Before the review |
| ----------------------------------------------------------------------------------------------- | ----- | ----------------- |
| The refusals of every state; the state from the remote, the local branch and the pending commit | 130   | 110               |
| The owned files: their text, the one check, the flake's table and its eval                      | 145   | 125               |
| Write, stage, lock, commit; preflight; the captured id listed, scanned, confirmed and pushed    | 75    | 65                |
| The three dev-shell runs, with doctor's `version` line read                                     | 40    | 30                |
| The command's entry and its run                                                                 | 20    | 20                |
| Doctor's `steering` check and the three baseline rules                                          | 40    | 40                |

The 60 lines the review added: 20 tell a pending bootstrap commit from any other and refuse an uncommitted
correction of it; 20 give the flake and its lock an answer for each row; 10 check the captured id before the
scan and stage files an earlier run left; 10 run doctor in the dev shell and read its line.

Measured beside it: `koryph upgrade`, with one check, one edit, a lock and a commit, is 168 lines in
`internal/release/upgrade.go`. This command has over twice its steps and about fifteen refusals
of five lines each. Plan 0173, the closest in kind, was sized 445 after the spec had said 250.
Tests: about 600 lines. koryph's product total stays within the expectation of
[N3](../specs/project.md#non-functional-requirements-for-all-of-koryph).

## Start budget

`workflow.md` is read by the supervisor, which starts at 32,687 of 32,768 bytes, measured with
`koryph brief supervisor` of koryph 1.0.0. The 39 bytes of step 10 leave 42. `TestBudget` fails past the
ceiling. No other role page or shared page changes.

## Risks

- **`onboardSince` names a release that does not exist yet.** If the next release takes another number,
  its plan changes the constant. Too high, it refuses the flake the command itself wrote; AC10's run on
  a candidate and the release's check both meet that.
- **The written flake names the release's tag,** so writing and locking it for real can be seen only once
  the tag exists. The recorded runs before it use a flake that names the
  candidate's commit, and come after the plan that sets the release's version, or `onboardSince` refuses it.
- **A project that skips doctor's `version` check** in `koryph.toml` is stopped at step 6 (7a), naming the
  skip. It is refused, not worked around.
- **Another release's flake, left uncommitted** by a run of an older koryph, is not what this one writes: it
  is refused, and the owner removes it or commits it.
- **A dev shell not made by nixpkgs' `mkShell`** may carry no `shellHook`. Its owner is refused with what
  it lacks, and adds koryph by hand; the command never edits a present file.
- **`nix eval` may fetch or build** what a present flake needs to be evaluated. It writes nothing in the
  checkout. `report.Progress` names the step.
- **Every project under koryph fails `koryph doctor` after its upgrade** until its
  `.claude/settings.json` has the three rules. The release notes must say so.
- **koryph's own doctor will warn** that its steering is missing, once it runs the next release, until its
  owner runs the onboarder here or skips the check with a reason.
