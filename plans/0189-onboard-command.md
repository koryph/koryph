---
issue: none
spec: specs/onboarding.md
status: draft
size: 390
files:
  - internal/doctor/onboard.go
  - internal/doctor/doctor.go
  - internal/cli/commands.go
  - internal/cli/command.go
  - internal/cli/onboard_test.go
  - internal/cli/doctor_test.go
  - internal/cli/help_test.go
  - internal/cli/setup_test.go
  - assets/harness/claude/settings.json
  - assets/docs/workflow.md
  - docs/user/install.md
  - docs/user/troubleshooting.md
  - docs/dev/security.md
skills: []
verify:
  - make lint
  - go test -count=1 -v -run '^(TestOnboard.*|TestDoctor.*|TestHarness|TestHelp|TestCommandList|TestCompletion|TestOperands|TestMakeInclude|TestBudget)$' ./internal/cli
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

02. **May it start** (UC1 step 2). In this order, each a refusal with the form of N5, nothing written:

    1. a development build (2a); a `koryph.toml` that does not load (2f); a checkout off the main
       branch (2b); no `origin` (2c); no readable signing key or no `user.email` (2d);
    2. fetch `origin`'s main branch; `git ls-remote` first tells a remote without one from a remote that
       cannot be reached (2c);
    3. published already (2g): every owned file is on the fetched branch and the local main branch holds
       that branch. Each owned file of the working tree is checked, then step 6 is next;
    4. the local main branch is behind the remote's or has diverged from it (2e), before the hooks: a
       clone that is only behind must be told to pull, not to remove its hooks;
    5. hooks of koryph's while not published (2h): any hook file that calls `koryph hook`; then changes
       outside the owned files, untracked ones included (2b); then a local main branch ahead by anything
       but one bootstrap commit (F2, 2e). With no main branch on the remote, it may hold only that one;
    6. every present owned file's check, printing what each lacks before one refusal (2f).

03. **The checks of present files** (F3).

    - `flake.nix` and `flake.lock`: one `nix eval --json --no-update-lock-file` of
      `.#devShells.<system>.default`, `<system>` from the running Go platform, with
      `--apply 's: { hook = s.shellHook or ""; koryph = map (p: p.version or "") (builtins.filter (p: (p.pname or "") == "koryph") ((s.nativeBuildInputs or []) ++ (s.buildInputs or []))); }'`.
      It passes when a line of `hook` starts with `koryph enter` and one version is at least
      `onboardSince`, by `release.CompareVersions`. nix is called as `koryph upgrade` calls it.
    - `onboardSince` is a constant, the first release with this command: `1.1.0`, since a feature after
      1.0.0 makes the next number that. The release's plan checks it.
    - `AGENTS.md` and `.claude/settings.json`: doctor's `pointer` and `claude`, which read the working
      tree. `CLAUDE.md`: a line `@AGENTS.md`.
    - `trust/approvers` and `trust/authors`, from the working tree: an entry naming `user.email`; in
      `trust/approvers` with the signing key's public half, read from `<key>.pub` or from the file itself
      when it is one. Neither readable is the refusal of 2d.
    - An owned file with a change git does not hold passes only when its bytes are what step 4 writes; an
      uncommitted `flake.lock` only beside such a `flake.nix`, and then by the `nix eval`.

04. **Write, lock, commit** (UC1 steps 3 and 4). Write each absent file, `git add` them, run
    `nix flake lock` when `flake.lock` is absent, as `koryph upgrade` does, `git add` it, and commit the
    owned paths alone with the subject `chore: bring the repository under koryph`. A failure leaves the
    files (3a, 4a). The flake is:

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
    commit, and run doctor's `config` and `trust`; either failing stops here (5a). Print the commit and
    its files, scan it with `SecretScan`, ask with `report.Confirm` on its id, and push that id to
    `refs/heads/<main>` of `origin`, nothing else. A refusal of the remote is 6b, with git's words above.

06. **Setup and the role** (UC1 steps 7 and 8). Run `nix develop --command koryph setup` with the
    terminal. Then `.koryph/VERSION`, which the entry writes last, must name the version step 3's
    `nix eval` found, or the one just written; else 7a. Last, koryph becomes
    `nix develop --command koryph role onboarder`, in the repository's top, so a missing harness (8a) is
    that command's own refusal and status.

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
    `PATH`. The stand-in writes a lock for `flake lock`, answers `eval` from a file the case sets, runs
    the command after `develop --command` for `koryph setup`, and records `koryph role onboarder`, so
    these tests need nothing of plan 0188.

    - `TestOnboard` (AC1): the order of the calls, the one commit and its files, what the remote holds,
      `config` and `trust` of doctor; then a second run, without and with a later local commit.
    - `TestOnboardRefusals` (AC2): one row for each refusal AC2 lists. Each row compares the files,
      the local branches and the remote before and after.
    - `TestOnboardPresent` (AC3): one row for each lack, one with two files lacking, one with all files
      passing and unchanged.
    - `TestOnboardStops` (AC4): one row for each stop. The cause is then removed and the command run
      again, which must reach the onboarder's start with one bootstrap commit in all.
    - `doctor_test.go`: `TestDoctorSteering` (AC8, AC9), a table over the main branch's page, each with the
      verdict and the status; an uncommitted change of the page changes no line; a plan is approved,
      merged and pushed without steering. `TestHarness` takes AC5's rules from the baseline by itself;
      one row drops `Bash(koryph onboard)` and must fail.
    - `help_test.go`: the entry's environment and an operand row. `setup_test.go`: `onboard` joins the
      commands without a make target.

None of these paths is a protected one, so the plan takes the ordinary approval.

## Evidence

Run on 2026-12-18 with koryph 1.0.0 and the nix of this machine, in a throwaway repository with the
flake of step 4 at v1.0.0:

| Case                                                                 | Result                                                         |
| -------------------------------------------------------------------- | -------------------------------------------------------------- |
| `nix flake lock` with `flake.nix` not added to git                   | exit 1, naming `git add`                                       |
| The same after `git add`                                             | exit 0; the lock is added with `git add -N`, so step 4 adds it |
| Step 3's `nix eval`                                                  | `{"hook":"koryph enter","koryph":["1.0.0"]}`                   |
| The same in koryph's own repository, whose shell hook has more lines | the hook whole, `["1.0.0"]`                                    |
| `flake.nix` moved to another tag, the lock unchanged                 | exit 1, "requires lock file changes but they're not allowed"   |
| The same with `--no-write-lock-file`                                 | exit 0, hiding the mismatch: not to be used                    |
| No `flake.lock`                                                      | exit 1, the same words as the mismatch                         |

## Why koryph, not Orca

Orca opens a repository that is ready; it writes no flake, trust list or hook. nix and git do the work
here; koryph adds the order, the checks and a safe rerun.

## Expected size

About 390 added product lines; expect 310 to 460.

| Part                                                                | Lines |
| ------------------------------------------------------------------- | ----- |
| May it start: the order, the remote's and the local branch's states | 110   |
| The owned files: the table, their text, the checks of present ones  | 125   |
| Write, lock, commit; preflight, listing, confirmation, push         | 65    |
| Setup, the entry's check, becoming the role                         | 30    |
| The command's entry and its run                                     | 20    |
| Doctor's `steering` check and the three baseline rules              | 40    |

Measured beside it: `koryph upgrade`, with one check, one edit, a lock and a commit, is 168 lines in
`internal/release/upgrade.go`. This command has about twice its steps and more than a dozen refusals
of about five lines each. Plan 0173, the closest in kind, was sized 445 after the spec had said 250.
Tests: about 500 lines. koryph's product total stays within the expectation of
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
- **A dev shell not made by nixpkgs' `mkShell`** may carry no `shellHook`. Its owner is refused with what
  it lacks, and adds koryph by hand; the command never edits a present file.
- **`nix eval` may fetch or build** what a present flake needs to be evaluated. It writes nothing in the
  checkout. `report.Progress` names the step.
- **Every project under koryph fails `koryph doctor` after its upgrade** until its
  `.claude/settings.json` has the three rules. The release notes must say so.
- **koryph's own doctor will warn** that its steering is missing, once it runs the next release, until its
  owner runs the onboarder here or skips the check with a reason.
