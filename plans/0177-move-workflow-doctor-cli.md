---
issue: none
spec: specs/go-structure.md
status: approved
size: 2630
files:
  - internal/engine/*
  - internal/workflow/*
  - internal/doctor/*
  - internal/cli/*
  - internal/plan/plan.go
  - cmd/koryph/main.go
  - docs/dev/architecture.md
  - site/release.mjs
  - specs/go-structure.md
skills: []
verify:
  - make lint
  - go test -count=1 -run '^(TestOrcaRange|TestSteady)$' ./internal/doctor
  - go test -count=1 -run '^(TestOrcaTypeNames|TestOrcaVersion|TestOrcaConfigure|TestStats|TestStatsCommand|TestFromSubdirectory|TestReview|TestRoleFromSubdirectory|TestNoNetworkClient)$' ./internal/cli
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0177: move workflow and doctor; the dispatch and the suite into cli

Row 4 of the [order of building](../specs/go-structure.md#order-of-building), the last move (F1,
F4, F5). Two commits on the branch, in this order:

1. **The build's fields**: `merge`, `rebaseAndVerify` and `doctor` take the fields of
   `engine.Build` they read, as 0176's commit 1 did for `setup` and `release`; and
   `TestOrcaTypeNames` records two refusals whose text names a type of `internal/engine`. No
   behaviour changes.
2. **The move**: `workflow` and `doctor` leave `internal/engine` for their own packages, `doctor`
   with the Orca and skills checks and the `koryph skill` commands (owner question 1), the
   dispatch and the end-to-end suite go to `cli`, and `internal/engine` is gone. Only where code
   is, its exports and its qualifiers change; the tests change as F4 allows.

Criteria: AC1 and AC6 in full, ticked here; AC2 to AC5 kept; AC34 at this plan. The
[architecture](../docs/dev/architecture.md) page shows the package map, as the spec's
[what changes elsewhere](../specs/go-structure.md#what-changes-elsewhere) asks and the owner put
in row 4 (0172, answer 4).

**Precondition for approval:** 0176 is done (`e5210e1`). Measured on main at `e5210e1`. 0135
(staticcheck), merged since at `004c60d`, touches no Go file; `staticcheck` passes on the trial
tree. This plan names code by symbol; if
anything else changes `internal/engine` before approval, measure again as
[expected size](#expected-size) says.

```mermaid
flowchart LR
  M0[main] --> C1["commit 1: the build's fields<br/>merge and doctor take Assets and Stamp;<br/>TestOrcaTypeNames"]
  C1 --> C2["commit 2: the move<br/>workflow, doctor, cli packages;<br/>checkPins to plan; internal/engine gone"]
  C2 --> T["tests: the suite to cli unchanged but its package;<br/>TestOrcaRange, TestSteady to doctor; orcaMinimum"]
  T --> S["docs: the package map; spec: AC1, AC6 ticked"]
```

## Steps

Format only with `koryph fmt`.

### Commit 1: the build's fields

Subject: `refactor(engine): pass merge and doctor the build as fields` (59 characters). `workflow` and `doctor` stand below `cli`, where `Build` goes, so no
function of theirs can take `engine.Build` (owner question 2).

1. **`merge.go`**: `merge(r, o, assets fs.FS, stamp, user, oversize, slug, note string)` and
   `rebaseAndVerify(r, o, assets fs.FS, stamp, slug string, p plan.Plan, base, tip string)`;
   `kroles.UserSettings` and `ksetup.Generate` get `assets` and `stamp` in place of `b.Assets`
   and `b.Stamp`.
2. **`doctor.go`**: `doctor(r, o, assets fs.FS, stamp, user string)`, the same replacement in
   its body.
3. **`approve.go`**: `Command` passes `b.Assets` and `b.Stamp` to both. `Build` stays, the
   entry's value. Trialled: commit 1 adds 17 product lines and removes 16; it builds, vets and
   is `golines`-clean.
4. **`orca_test.go`**: at its end, `TestOrcaTypeNames` (owner question 3). JSON's decoder names
   the type it decodes into with its package, so two refusals of `koryph setup` name
   `internal/engine`'s types: an `orca-runtime.json` that is no object ("... of type
   engine.orcaRuntime") and an answer whose `result` is no object ("... of type
   engine.launch"). The test runs `koryph setup` on the Orca rig with a runtime file of `[]`,
   then with the answer `{"id":"%s","ok":true,"result":"x"}`, and asserts exit status 3 and
   that the output holds each refusal as a whole line, from `koryph setup: refused` to the
   next action and its owner (`(owner)`), type name included. The move carries the test into
   `cli` unchanged. It is the commit's only test change; trialled at commit 1, both
   subtests pass.

### Commit 2: the move

Subject: `refactor(engine): move workflow, doctor and the dispatch into cli` (65 characters). Each moved name is its export where another group uses
it: its own name capitalised, except where that would repeat the package, as in 0172 and 0176
(owner question 4). A declaration only its own package uses stays unexported. Whole files keep
their names in their new package. In `workflow` and `doctor`, `settings`, `roles` and `setup`
are imported without an alias but in `doctor.go` (step 6).

05. **`internal/workflow`** (imports `report`, `git`, `settings`, `plan`, `setup`, `roles`, `job`):
    - `approve.go`, with the package comment: from engine's `approve.go` `approve` (as
      `Approve`), `statusLine`, `commitStatus` and `status` (as `Status`); `approve` calls
      `plan.CheckPins` (step 7).
    - `merge.go`, `push.go`, `review.go`, whole: `merge` as `Merge`, `push` as `Push`, `review`
      as `Review`, `diff` as `Diff`; `stated`, `checkCommits`, `rebaseAndVerify`, `planTip` and
      `card` stay unexported.
06. **`internal/doctor`** (`report`, `git`, `settings`, `plan`, `setup`, `roles`, `release`, the
    TOML and YAML parsers):
    - `doctor.go`, whole, with the package comment: `doctor` as `Run`. Its `harness:claude`
      check declares a local `settings` before it reads `ksettings.Waiver`, so this file keeps
      `ksettings`, as 0172 did for engine's `settings` type (owner question 5).
    - `orca.go` and `orca-versions.toml`, whole: `configureOrca` as `ConfigureOrca`. The two
      refusals of step 4 keep their text, as 0176 keeps `engine.pin` in the lock's diagnostic
      (`settings/lock.go`; owner question 3). A new function at the end of `orca.go`,
      `engineType(err error) error`, changes only a `*json.UnmarshalTypeError` whose destination
      type is `doctor`'s (`e.Type.PkgPath()`): it returns the error's text with the trailing
      `e.Type.String()` replaced by `"engine." + e.Type.Name()`. Any other error, a file read's
      or a socket's among them, and any other type, is returned as it is. It wraps only the two
      decodes: `err = engineType(json.Unmarshal(b, &rt))` for the runtime file and
      `err = engineType(json.NewDecoder(conn).Decode(&answer))` in `orcaCall`; both refusals
      print `err.Error()` as on main. Ten added lines (doc comment, function, blank).
    - `skills.go`, whole, and `skillfetch.go` but `checkPins`: `skillFetch` as `SkillFetch`,
      `skillApply` as `SkillApply`, which calls `plan.CheckPins` (owner question 1).
07. **`internal/plan`**: `checkPins` from `skillfetch.go`, as `CheckPins`, at the end of
    `plan.go`. `workflow`'s `Approve` and `doctor`'s `SkillApply` both call it, and by F2's rule
    it goes to `plan`, the lowest group it can stand in and one both import (owner question 1).
    `plan`'s imports do not change.
08. **`internal/cli`**:
    - `command.go`, with the package comment `// Package cli holds koryph's dispatch: the usage text and the switch that runs each command and git hook main names.` (the command table
      is row 10): `Usage`, `Build`, `Command` and `usage` from
      engine's `approve.go`. `Command` calls `workflow.` and `doctor.` for the moved steps.
    - `hooks.go`, whole: `Hook`.
    - It imports `kroles` and `ksetup` as today: the suite, now in `cli`, declares `var roles` and
      `func setup` (owner question 5).
09. **`internal/engine`** is gone, its package comment with it; `cmd/koryph/main.go` imports
    `internal/cli` and calls `cli.Command`, `cli.Hook`, `cli.Build` and `cli.Usage`.
10. **The suite** (F4): every test file of `internal/engine` moves to `internal/cli` with its name,
    and changes only in its package clause, but `orca_test.go`:
    - `TestOrcaRange` and `TestSteady` move to `internal/doctor/orca_test.go`, as they were,
      with its package clause and imports (F4).
    - `orcaMinimum` opens the range file at its new path and fails each test that reads it when
      the file cannot be read or decoded (F4's first exception). It becomes
      `var orcaMinimum, orcaMinimumErr = func() (string, error)`, decoding
      `../doctor/orca-versions.toml` and returning the minimum and the error, and
      `newOrcaRig`, which every test reading `orcaMinimum` calls first, starts with
      `if orcaMinimumErr != nil { t.Fatal(orcaMinimumErr) }`, three lines as `gofmt` writes it.
    - The budget test and the test of the linked packages stay in the suite, which keeps its one
      `TestMain`.
11. Run `go build ./... && go vet ./...` and the whole suite before committing.

### After the move

12. **`docs/dev/architecture.md`**: the first flowchart's engine box names `cmd/koryph` and
    `internal/`'s packages in place of `internal/engine`; a section "Packages" says koryph's Go
    code is `cmd/koryph`, the twelve groups of the
    [package map](../../specs/go-structure.md#the-package-map) and `cli`, the entry, each a
    package under `internal/`, and that a group imports only groups above it, and shows the
    map's flowchart as the spec draws it. It links to the spec for what each group holds.
13. **`site/release.mjs`**: its comment names `internal/release/outdated.go` in place of
    `internal/engine/outdated.go`, where `versionNumber` has been since 0176 (owner question 6).
14. **The spec.** In `specs/go-structure.md`, AC1 and AC6 become `- [x]`; nothing else changes.

Steps 12 to 14 go in the move commit, so the branch keeps 0176's two-commit shape (owner
question 7).

## Expected size

`size: 2630`: the gross added product lines of the whole diff (F5), as koryph counts them
(every path but tests, docs, `plans/` and `refinement.uncounted`), without renames. Measured,
not compared: a type-checked count (`go/types` over `internal/engine` at `e5210e1`, product and
in-package tests) of the declarations that move and of every use of product code by a test;
then both commits made on a scratch copy of `e5210e1`, built, vetted, `golines`-clean, and
counted against `e5210e1` file by file.

| Part                          | Lines | How                                                                                                                                                                                         |
| ----------------------------- | ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Moved declarations            | 2,260 | 66 declarations with their comments (`go/types`): `workflow` 531, `doctor` 1,538 (`doctor.go` 383, `orca.go` 393, `skills.go` 315, `skillfetch.go` 447), `cli` 175, `plan`'s `CheckPins` 16 |
| New files' heads              | 237   | 10 Go files: SPDX, package clause, each file's measured imports; 3 package comments of 5 lines                                                                                              |
| Blank lines between them      | 56    | 55 in the new files; 1 before `CheckPins` in `plan.go`                                                                                                                                      |
| The two refusals (step 6)     | 10    | `engineType` in `orca.go`                                                                                                                                                                   |
| `orca-versions.toml`          | 6     | Moved whole; koryph counts it as product                                                                                                                                                    |
| `main.go`, `site/release.mjs` | 6     | The import and four uses of `engine.`; one comment line                                                                                                                                     |
| Commit 1 in moved code        | 0     | Its changed lines move anyway; `golines` breaks none. Commit 1 alone is +17 and -16 product lines (remade on `e5210e1`)                                                                     |
| **Whole diff**                | 2,575 | The trial tree counted: 2,574, and `site/release.mjs`'s line. `size:` adds 55 for review fixes, twice the 31 that put 0172 over its measure (0176 came in 4 over)                           |

The order of building's estimate, 1,850 to 2,200 gross, holds for what it counted: without
`skillfetch.go` (503 lines at `e5210e1`, added by 0173 after the estimate) the measure is
2,064. Tests, counted apart: commit 1 adds 31 lines (`TestOrcaTypeNames`); the move adds 9,000
gross (the suite's 8,928 lines at their new paths, `doctor`'s 72) and removes 8,986.

## Verify lines

| Line | Proves                                                                                                                                                                                                                                      |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1    | Lint passes: formatters, `go vet`, `staticcheck` (in lint since 0135), the width                                                                                                                                                            |
| 2    | F4: `TestOrcaRange` and `TestSteady` pass in `doctor`                                                                                                                                                                                       |
| 3    | F4, F7: in `cli`, `TestOrcaTypeNames` (step 6's refusals, full line and exit 3), `TestOrcaVersion` and `TestOrcaConfigure` (`orcaMinimum`'s new path), the stats tests, the subdirectory and review tests, and `TestNoNetworkClient` (AC34) |
| 4    | The whole suite passes                                                                                                                                                                                                                      |

The owner's rule of 2026-12-17: verify lines are named tests, lint and the suite; structure,
purity and size are the reviewer's, by reading ([for the reviewer](#for-the-reviewer)).

## For the reviewer

Read these; no verify line checks them.

- **The build and `internal/engine` (F1, AC1).** `go build ./...` passes; `internal/engine` does
  not exist, and `git ls-files internal/engine` lists nothing.
- **Packages and imports (AC1).** No package under `internal/` imports `cli`; `workflow` and
  `doctor` do not import each other (the map puts them side by side). `go list ./...` gives exactly `assets`, `cmd/koryph` and the
  map's thirteen groups; `cmd/koryph` imports `assets` and `cli` alone; every group imports only
  groups above it in the map's order; `plan` imports `git`, `report` and `settings`, as on main.
- **Exports (F2, AC2).** `workflow` exports `Approve`, `Diff`, `Merge`, `Push`, `Review`,
  `Status`; `doctor` exports `ConfigureOrca`, `Run`, `SkillApply`, `SkillFetch`; `cli` exports
  `Build`, `Command`, `Hook`, `Usage`; `plan` gains `CheckPins`. Nothing else, grouped `var` and
  `const` blocks and each name of a list included. `Build`'s fields are as on main.
- **No shared state (AC3 to AC5).** No package variable is written after start, neither from
  another package (`X.Name = …` on an imported package) nor by a command in its own package: a
  package variable is set only by its declaration or by `init`; `os.Chdir` only in `roles/roles.go`, once; the stats tests
  write no package variable.
- **The test files (F4, AC6).** In the move commit, each of `internal/engine`'s test files is
  deleted and added under `internal/cli` unchanged but its package clause, except
  `orca_test.go`: it loses `TestOrcaRange`, `TestSteady` and the old `orcaMinimum`, and gains the
  new `orcaMinimum` (reading `../doctor/orca-versions.toml`, returning its error) and
  `newOrcaRig`'s three-line check of that error. `internal/doctor/orca_test.go` holds exactly
  the two moved tests, unchanged. No test file of `plan`, `roles`, `job`, `release` or `doctor`
  has a `TestMain`, runs the binary or names the suite's fixtures. `TestStatsCommand`'s subtest
  "the JSON object holds every figure the text shows" keeps its three assertions.
- **History (F4).** Two commits, no merge: commit 1 touches only `internal/engine`'s Go files,
  adds `TestOrcaTypeNames` and nothing else to the tests, leaves no `merge`, `rebaseAndVerify`
  or `doctor` taking `Build`, and passes `TestOrcaTypeNames` on its own. The move adds and drops
  no top-level product declaration other than step 6's `engineType`, its sole addition (`doctor`
  becomes `Run`); read it with
  `git diff --color-moved`.
- **Subjects.** `refactor(engine): pass merge and doctor the build as fields` (59 characters) and
  `refactor(engine): move workflow, doctor and the dispatch into cli` (65); `commit-msg` accepts
  both.
- **Size (F5, AC6).** Added product lines, counted as koryph counts them, within `size:`.
- **Elsewhere.** `go.mod` and `go.sum` unchanged; AC1 and AC6 ticked, nothing else; the
  architecture page's flowchart equals the spec's and links
  `../../specs/go-structure.md#the-package-map`; no file outside `plans/` and `specs/` names
  `internal/engine`.

## Trials

Every verify line is a plain YAML string equal to its text, has no `: `, and passes `sh -n` under
macOS `/bin/sh` and `nix develop --command sh -c`. Trials ran in `mktemp -d` copies, under both
shells; the macOS runs keep `/usr/bin` (BSD `awk`, `sed`, `grep`) ahead of the dev shell's
`PATH`, which the suite needs for `mdformat` and `gitleaks`. No commit was made.

- **The trial tree.** Both commits remade on a copy of `e5210e1`, docs and ticks included.
  `go build`, `go vet`, `staticcheck`, `golines -m 120 -t 1 -l` (no file), `mdformat --check` on
  the two pages and the 120-column width on every changed file that is not Markdown pass; the
  whole suite passes (`cli` 380 s). At commit 1, `go vet` passes and `TestOrcaTypeNames` passes
  both subtests in `engine`.
- **Lines 2 and 3** pass on the trial tree under both shells and fail on main, where neither
  package exists.
- **Breaks** fail line 3: with `engineType`'s two calls removed (the evidence that
  `TestOrcaTypeNames` needs them), with `orcaMinimum` reading the old path, and with
  `TestOrcaRange` left in `cli`.
- **The reviewer's checks** were trialled as shell checks in an earlier draft, against a
  stand-in `git` playing the branch's history, main and about forty breaks; the trial tree
  passed them all.

## Risks

- `go test -run` passes when no test matches, so lines 2 and 3 do not catch a renamed test; the
  reviewer checks the names.
- The moved exported functions of `workflow` and `doctor` but `Run`, `ConfigureOrca`,
  `SkillFetch` and `SkillApply` have no doc comment, as they had none unexported; a move adds
  none. Row 8 or the Go guide's linters may.
- The suite builds the binary once per `go test` of `internal/cli`; lines 3 and 4 each do.

## For the owner

1. **Where `koryph skill fetch` and `koryph skill apply` go.** The spec's map names no home for
   `skillfetch.go` (0173 added it after the map). Its `checkTree` runs `doctor`'s checks of a
   skill (`checkSkill`, `allowedFor`, `diffAttrs`, `shownAsText`, `skillFile`), and `approve`
   (`workflow`) calls its `checkPins`. Recommendation: `skillfetch.go` goes to `doctor` beside
   the skills' checks it runs, and `checkPins` to `plan`, below both `workflow` and `doctor`
   (F2's rule, as 0176's answer 10 put the lock reader in `settings`). Alternatives: (a) the
   skill commands to `workflow`, with `checkSkill` and its helpers moved below both, out of the
   `doctor` the spec gives them; (b) `checkPins` in `workflow`, with `doctor` importing
   `workflow`, an arrow the map's flowchart does not draw.
2. **The build's fields (commit 1).** As 0176's accepted answer 1: `merge`, `rebaseAndVerify`
   and `doctor` take `assets` and `stamp`; `Build` stays with `Command` and goes to `cli`.
   Recommendation: accept.
3. **Two refusals that name `internal/engine`'s types.** `koryph setup`'s refusals for an
   `orca-runtime.json` that is no object and for an answer whose `result` is no object print
   JSON's error, which names `engine.orcaRuntime` and `engine.launch`; moved, they would name
   `doctor.`'s, a change of message F7 does not allow. Recommendation: keep the text by
   renaming the destination type in JSON's decoding error only (step 6), as 0176's code review
   had `settings/lock.go` keep `engine.pin`; and add `TestOrcaTypeNames` in commit 1, where it
   passes on today's code, so the move must keep it passing, as 0176 added
   `TestLockDiagnostic`. It is a new test in a move's row, beyond AC6's list, though not in the
   move commit. Alternative: accept the two messages naming `doctor.`, and amend F7's list.
4. **Exports that are not the capitalised name**, as 0172's and 0176's accepted answer 2:
   `doctor.Run`. Recommendation: accept.
5. **Import names.** `cli` keeps `kroles` and `ksetup`: the suite moves into `cli` unchanged but
   its package clause, and declares `var roles` and `func setup`, which an unaliased import
   would clash with (0176's answer 3 expected them to go with `internal/engine`; they cannot
   while the suite holds those names). `doctor.go` keeps `ksettings` for its local
   `settings`. Recommendation: accept as qualifiers under F4; renaming the test names or the
   local is not a move. Row 9 (test tables) may rename them.
6. **`site/release.mjs`**: its comment points at `internal/engine/outdated.go`, stale since 0176.
   Recommendation: correct it here, one line, so no file outside `plans/` and `specs/` names
   `internal/engine` once it is gone.
7. **Docs and the spec's ticks in the move commit** (steps 12 to 14), so the branch keeps 0176's
   two-commit shape. Recommendation: accept.
8. **AC1 and AC6 ticked here.** After this row `internal/engine` is gone and rows 2 to 4 have
   each held AC6. Recommendation: tick both.

## Owner answers

The owner answered on 2026-12-17: questions 1 to 8 are accepted as recommended, at size 2630.
