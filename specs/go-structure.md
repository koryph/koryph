<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Go structure: packages, returned errors, help and diagnostics for koryph's own code

**Status:** planned

Inherits: the Owner, Contributor, Agent and Maintainer actors, P1 and N1 to N5 of
[project](project.md); the commands, their exit statuses and the make include (F1, F6, UC12),
`koryph doctor` (UC9, AC6), the network and build rules (F9, N6, N7, AC7, AC18), the record
(N8), safe reruns (N9) and size (F16, F23) of [engine](engine.md). It changes requirements of
[engine](engine.md) and two shared pages; [what changes elsewhere](#what-changes-elsewhere)
lists each.

Every statement is the owner's decision of 2026-12-06, on the
[spike](../plans/0096-go-code-review-spike.md) or on a question this spec put, or a finding
of one of the spike's two analyses that the other does not dispute. The spike's notes are in
`../research_notes/Go code review spike/`, beside the repository.

This spec's subject is how the code is organised, so it names package groups. Which function
goes where is each plan's.

## Problem

koryph's Go code works and is hard to read, to test in parts and to follow while it runs.
Measured at commit `b087241`:

| What                 | Today                                                                         |
| -------------------- | ----------------------------------------------------------------------------- |
| Product code         | 3,557 lines in one package, `internal/engine`, 19 files                       |
| State                | The working directory `loadConfig` changes to; 10 package variables           |
| How a command stops  | By panic: 109 `refuse`, 39 `fail` and 61 `must` call sites, 6 `recover`       |
| Long functions       | 18 of 103 over 50 lines: `doctor` 268, `runJob` 121, `loadConfig` 109         |
| Untyped values       | `Verify any`, `Instructions map[string]any`, the Claude agents as nested maps |
| A failing `git`      | Reported as its exit status; git's own message is dropped                     |
| Help                 | One usage line for each command; no help for one command; no completion       |
| Tests                | 5,021 lines, 55 tests; 521 literal values repeat, 290 of them across files    |
| While a command runs | Two `remote:` lines and merge's `verify:` line on standard output             |
| Product total        | 4,197 of the 10,000 lines of [project](project.md) N3                         |

## Actors

| Actor       | What they want from this feature                                                                                            |
| ----------- | --------------------------------------------------------------------------------------------------------------------------- |
| Maintainer  | To find the code for one job in one package, and to change it without reading the rest                                      |
| Agent       | As implementer in koryph's repository: the same. In any project: to follow and debug a command, and to size a plan honestly |
| Contributor | Help for each command, completion in their shell, and to see what a long step is doing                                      |
| Owner       | Every command, exit status, make target and hook to keep working; growth that stays budgeted                                |

## Use cases

### UC1 Read and change one part of the code

- **Actor:** maintainer, or an agent implementing a plan in koryph's repository.
- **Goal:** the code for one job is one package, and a function's signature says what it
  reads and whether it can stop the command.
- **Preconditions:** the moves of UC2 are done.
- **Criteria:** AC1, AC2, AC4 to AC7.
- **Main flow:**
  1. The reader finds the package by what it does ([the map](#the-package-map)).
  2. They read its exported names: each takes the state it uses as a parameter and returns an
     error when it can refuse or fail.
  3. They change it and run that package's tests and the end-to-end suite.
- **Extensions:**
  - 1a. A group not yet moved is still in `internal/engine`.
  - 2a. A crash, which is no refusal, is still caught where it is today: a doctor check's
    crash is its `FAIL` line ([engine](engine.md) UC9 1a) and any other ends the command with
    status 4.

### UC2 Move one package group

- **Actor:** maintainer, through a plan; an implementer builds it.
- **Goal:** one group is in its own packages, and nothing behaves differently.
- **Preconditions:** no other plan is open: none is approved and not done.
- **Criteria:** AC3.
- **Main flow:**
  1. The planner writes the move's plan. It says it is a move, and its `size:` is the gross
     count of F5.
  2. The implementer moves the code with the exports and package qualifiers the move needs.
  3. Every test passes, changed only in package clauses, imports and qualifiers.
  4. The review card shows the gross lines against `size:`, as for any plan.
- **Extensions:**
  - 1a. Another plan is open: the move waits.
  - 2a. The move needs a change of behaviour or of a signature's meaning: it stops; that
    change is another plan.
  - 3a. The three tests that call package code (the protected paths, the version order, the
    slot lock) move with it. The end-to-end suite stays in one package with its one
    `TestMain`.

### UC3 Get help for a command

- **Actor:** contributor or agent.
- **Goal:** to know a command's operands, the environment variables it reads and its exit
  statuses without opening the docs.
- **Preconditions:** `koryph` on `PATH`. No repository is needed.
- **Criteria:** AC8, AC9.
- **Main flow:**
  1. The actor runs `koryph help <command>` or `koryph <command> -h`.
  2. koryph prints that command's help on standard output and exits 0, before it reads any
     project state.
- **Extensions:**
  - 1a. `koryph` alone or `koryph help`: every command with its summary, exit 0.
  - 1b. A name that is no command, or a flag the command does not have: a usage error on
    standard error, exit 2.
  - 1c. `-h` inside a hook's tail or a job's line belongs to that tail (F17) and is no
    request for help.

### UC4 Complete a command in the shell

- **Actor:** contributor.
- **Goal:** their shell completes koryph's command names, and a plan's slug where a command
  takes one.
- **Preconditions:** bash or zsh.
- **Criteria:** AC10.
- **Main flow:**
  1. The contributor loads the script `koryph completion bash` or `koryph completion zsh`
     prints.
  2. The shell completes each command the table holds.
  3. Where a command takes a plan it completes the project's plan slugs: after `approve`,
     `merge`, `review` and `diff`, and for the optional plan of `role` and `brief`.
- **Extensions:**
  - 1a. Another shell is named: refused, naming the two.
  - 2a. A command is added to the table: the completion has it with no second edit.
  - 3a. Outside a project: command names only.

### UC5 Call koryph from make, a hook or a supervisor as before

- **Actor:** contributor through make; git through a hook; an agent through `koryph job`.
- **Goal:** every call that works or is refused today does the same, with the same status.
- **Preconditions:** [engine](engine.md) UC1.
- **Criteria:** AC9, AC11.
- **Main flow:**
  1. A make target calls `koryph <command>` with its operands, some of them empty.
  2. A hook calls `koryph hook <name>` with git's arguments and standard input.
  3. A supervisor calls `koryph job <name> <line>`.
  4. Each ends with the status of F16.
- **Extensions:**
  - 1a. An operand is empty: it stays an argument, and the step refuses it as today.
  - 1b. An operand is missing or one too many: the step's own refusal, status 3, as today.
  - 2a, 3a. The tail holds a word that starts with `-`: passed on, never parsed (F17).

### UC6 Follow a long step

- **Actor:** contributor or agent.
- **Goal:** to see which step a command is on while a child is quiet or busy.
- **Preconditions:** none; progress is always on.
- **Criteria:** AC12, AC15.
- **Main flow:**
  1. The actor runs a command with a long step (F19).
  2. koryph prints one line on standard error when each such step starts.
  3. The child's own output and progress appear between the lines, unchanged.
  4. The result is on standard output, as today.
- **Extensions:**
  - 2a. A `verify:` step: the line shows the command it runs, as merge's line does today.
    In JSON mode its record names the plan's path and the step's number instead (F21).
  - 3a. `koryph job`: the line's output is the record's, and koryph adds nothing to it.

### UC7 Debug a command

- **Actor:** contributor or agent.
- **Goal:** to see each child command koryph ran, where, how it ended and how long it took,
  and why a failing `git` failed.
- **Preconditions:** none.
- **Criteria:** AC6, AC13 to AC15.
- **Main flow:**
  1. The actor sets `KORYPH_DEBUG` to text or JSON (F21) and runs the command, directly,
     through make or through a hook.
  2. koryph writes one record on standard error for each child: its program, its arguments
     as F22 allows, its directory, its exit status and its duration.
  3. The command's result, refusal and exit status are what they are without diagnostics.
- **Extensions:**
  - 1a. The variable is unset or empty: no record is written.
  - 2c. The child is a `verify:` step, a job's line or a `[[tool]]` command: the record names
    it and never holds its line (F22).
  - 2a. A child that koryph becomes (`koryph role`'s harness) has a start record only.
  - 2b. A `git` child fails with diagnostics off: the failure line still carries git's own
    message (F9).
  - 3a. A secret a child prints itself is not masked: a known limit.

### UC8 Write a test

- **Actor:** maintainer or agent.
- **Goal:** a new case is one row of a table, and a test shows what it varies.
- **Preconditions:** none.
- **Criteria:** AC16.
- **Main flow:**
  1. Cases that share their logic are rows of one table, each run by name.
  2. A value no test varies comes from a shared helper; what a test varies is written in it.
- **Extensions:**
  - 1a. The order of the steps is the behaviour under test: it stays one ordered test (F26).

### UC9 Size a plan and review its size

- **Actor:** agent as planner or reviewer, in any project.
- **Goal:** a plan's `size:` covers what idiomatic code costs, and that is not taken for bloat.
- **Preconditions:** none.
- **Criteria:** AC17.
- **Main flow:**
  1. The planner argues `size:` with the structure the language's idiom needs counted in.
  2. The reviewer judges an overrun by what the lines are for.
- **Extensions:**
  - 2a. A line no step or the spec names, or a test that covers nothing required: a gating
    finding, as today ([review](../assets/docs/review.md#verdict)).

## Functional requirements

### Packages

#### The package map

Twelve groups by function, which both analyses reach, and the entry. A group imports only
groups above it. Where the analyses differed, the owner chose these names and placements:
the review card and diff are in `workflow`, the user's harness settings in `roles`, and the
counted lines in `plan`, which lets `doctor` stand below `workflow`.

| Group      | Holds                                                                                           |
| ---------- | ----------------------------------------------------------------------------------------------- |
| `report`   | The refusal and the failure, the one exit mapping, confirmation; progress and diagnostics       |
| `git`      | Running git; the repository's top, common directory and main branch; signers and signing key    |
| `settings` | `koryph.toml`: decoding, validation, globs, tool entries, scopes, independence levels           |
| `plan`     | A plan's front matter, its approval and signature, scope checks, the done record, counted lines |
| `setup`    | The hooks' installation, dev-shell entry, the generated files and their drift                   |
| `format`   | The built-in formatters, the `[[tool]]` runs, lint and the width check                          |
| `roles`    | The user's settings, role pages and their composition, independence, the harness's start        |
| `job`      | The compute hosts, `koryph remote` and recorded jobs                                            |
| `hook`     | The git hooks: commit guards, the commit message, the pushed range                              |
| `workflow` | Approve, the review card and diff, merge, push, status                                          |
| `release`  | Release, release next, outdated, upgrade                                                        |
| `doctor`   | Every check of `koryph doctor`                                                                  |
| `cli`      | The command table, dispatch, help and completion; the end-to-end suite                          |

`cmd/koryph` keeps `main`, the linker's values and the tools' `PATH`.

```mermaid
flowchart BT
  report --> git --> settings
  settings --> plan & setup & format & release
  git --> job
  plan --> roles & hook
  format --> hook
  plan & setup & roles & job --> workflow
  plan & setup & roles --> doctor
  hook & workflow & release & doctor & job & format --> cli --> main[cmd/koryph]
```

An arrow points from a group to one that imports it. `report` and `git` reach every group and
`settings` most; those arrows are left out but for the first of each.

- **F1 Packages by function** (UC1, UC2; AC1). After the last move koryph's Go code is
  `cmd/koryph` and the groups of the map, and `internal/engine` is gone.
- **F2 One direction** (UC1; AC1). No import cycle. A group exports only what another group
  uses; a helper one group uses stays unexported.
- **F3 State passed in** (UC1; AC2). No function changes the process's working directory, and
  no package variable is set while a command runs. Kept as they are: paths an actor gives
  relative to where they stand (a note, files to format), the merge's own worktree for
  `verify:`, the commands that work outside a repository, and the directory of the harness
  `koryph role` becomes. Fixed values, such as compiled patterns and name lists, stay package
  values. The change is made right after `settings` moves, so every later move carries code
  that already takes its state. Each of these is a parameter or a field of a value passed in:
  - the repository's top, the directory the command was called from, the common git
    directory, and the main branch's name, where the name came from and its commit;
  - the embedded files, the build stamp, koryph's repository address and its release;
  - the slot lock's function, which a test replaces today;
  - `CONFIRM`, `OVERSIZE`, `PLAN_SIGNING_KEY` and the user's settings directory, read once at
    the entry; the environment variables themselves do not change;
  - standard output and standard error.
- **F4 Staged, pure moves** (UC2; AC3). The code moves in stages, one package group to a
  plan, each built when no other plan is open. A move changes no behaviour: only where code
  is, the exports and the qualifiers. A test changes only in its package clause, imports and
  qualifiers.
- **F5 A move's size** (UC2; AC3). A move plan's `size:` states the gross lines the move adds
  as koryph counts them, without renames, and the plan says it is a move. How size is counted
  does not change ([engine](engine.md) F16).

### Errors and types

- **F6 Returned errors** (UC1; AC4). A function that can refuse or fail returns an error. A
  refusal is a typed error holding the four parts of [project](project.md) N5; a failure is
  its own type. No refusal or failure is raised by panic. Converted by workflow: the commands
  that only read first, then approve, merge, release and upgrade.
- **F7 One exit mapping** (UC1, UC5; AC4, AC11). One place turns a returned error into the
  line on standard error and the exit status. Every message and status stays as it is.
- **F8 Explicit cleanup** (UC1; AC5). A step that undoes its work when it stops does so in
  its own code, where today it relies on the panic passing through: the main branch reset
  after a status commit that does not count, a release's tag deleted, an upgrade's flake
  files restored ([engine](engine.md) N9). When the undoing fails too, the first failure is
  the one reported.
- **F9 git's own words** (UC7; AC6). A failure of a `git` child says what git wrote on its
  standard error, with the subcommand and its exit status.
- **F10 Typed boundaries** (UC1; AC7). A plan's `verify:`, the `[instructions]` table and the
  agents and sandbox settings koryph hands Claude Code are typed values, not `any`. The same
  input is accepted and refused as today, at the same moment: a malformed `verify:` only when
  a stale branch is re-verified.
- **F11 Long functions split** (UC1; AC7). `doctor` is one named function for each check,
  `loadConfig` is decoding and validation apart, and `role` is composition and start apart.
  `runJob` stays whole: the order of its signal, wait and drain steps is its behaviour.

### Command line

- **F12 One command table** (UC3 to UC5; AC8 to AC10). Every command, `version` and `hook`
  included, is one entry of one table: its name, operands, summary, help, whether its tail is
  raw, and what it runs. The list `koryph` prints, each command's help, the completion and
  the dispatch all come from it. Flags are parsed by the standard library's `flag`; koryph
  takes no command-line library.
- **F13 Help** (UC3; AC8). `koryph help <command>` and `koryph <command> -h` print the
  command's help on standard output and exit 0, before any project state is read. The help
  holds the operands, the environment variables the command reads and its exit statuses.
- **F14 Who owns a fact** (UC3; AC8). A command's help owns its syntax: operands, flags,
  environment variables and exit statuses. The docs own what a step means in the workflow,
  and link to the help in place of repeating syntax.
- **F15 Completion** (UC4; AC10). koryph writes its own shell completion, for bash and zsh:
  `koryph completion <shell>` prints the script. It completes the command names, from the
  command table, and the project's plan slugs for the commands that take one: `approve`,
  `merge`, `review` and `diff`, and the optional plan of `role` and `brief`.
- **F16 Exit statuses kept** (UC5; AC11). 0 for success and for help; 1 for `koryph doctor`
  with a failing check; 2 for a usage error; 3 for a refusal; 4 for a failure; the child's
  own status for `diff`, `remote` and `job`, with `remote`'s unreachable host a refusal;
  `enter` always 0. Only a name that is no command and a flag the command does not have are
  usage errors. A missing or extra operand keeps the step's refusal of today, status 3.
- **F17 Raw tails, verb first** (UC5; AC9). What follows `koryph hook <name>` and
  `koryph job <name>` is passed on unparsed, with standard input. An empty operand stays an
  argument. A command's name stays the first argument, as the harness baseline's deny rules
  match it ([engine](engine.md) F15).

### Progress and diagnostics

```mermaid
flowchart LR
  K[a koryph command] -->|results: the card, listings| O[standard output]
  K -->|refusals and failures, always| E[standard error]
  K -->|progress, always:<br/>one line as a long step starts| E
  K -->|diagnostics, only when<br/>KORYPH_DEBUG is set: text or JSON| E
  C[a child: git, make, nix, ssh,<br/>a verify line, a tool] -->|its own output, untouched| O & E
  K -. no file, ever .-> X[(disk)]
```

- **F18 Channels** (UC6, UC7; AC12, AC13). Results go to standard output. Refusals, failures,
  progress and diagnostics go to standard error.
- **F19 Progress** (UC6; AC12). Always on. One line `koryph <command>: <text>` on standard
  error when a long step starts, with no redraw and no colour: merge's rebase of a branch
  behind the main branch and each of its `verify:` steps; `koryph remote`'s wait for a slot
  and the host it runs on; a release's signing and its push; `koryph upgrade` before `nix`
  fetches. A `verify:` step's line shows the command it runs, as merge's `verify:` line does
  today; that line leaves standard output for this one. `koryph job` prints no progress: its
  record and its listing state its start and its exit.
- **F20 Children pass through** (UC6, UC7; AC15). A child's standard output and standard
  error reach the terminal as the child wrote them, in every mode, so its own progress works.
  koryph captures only output it reads itself, and adds nothing to a job's record.
- **F21 Diagnostics** (UC7; AC13, AC14). Off by default; turned on by the environment
  variable `KORYPH_DEBUG`, so that make targets and hooks carry it with no new argument: `1`
  is text, `json` is JSON, any other value that is not empty is text. Written with `log/slog`
  to standard error: one record for each child command, naming its program, arguments,
  directory, exit status and duration. Every time a record states comes from a clock the
  entry injects.
  - In JSON mode the records are `log/slog`'s JSON lines, with no prefix; each progress line
    is a record instead, and a refusal keeps its line and a record follows it.
  - Every record is diagnostics and is masked as F22 says: a `verify:` step's progress record
    names the plan's path and the step's number and never holds the command, which only the
    text progress line shows.
  - Known limit: a child's own lines share the stream, so an agent takes the records as
    advisory.
- **F22 Masking** (UC7; AC14). Masking is for records alone, those of child commands and, in
  JSON mode, of progress and refusals: the text progress lines and the refusals' own lines
  say what they say today, and a failed `verify:` step's refusal still quotes its line. In a
  record:
  - the arguments of a command koryph composes itself are printed, one over 256 bytes, such
    as a commit message or a role's instructions, as its length;
  - a `verify:` step is named by its plan's path and its number, a job's line by the job's
    name and a `[[tool]]` command by its tool's name; none of the three lines is printed;
  - no environment value is printed.
- **F23 No file** (UC7; AC15). Progress and diagnostics are written while a command runs and
  kept nowhere: koryph writes no log file and has no option to.

### Tests

- **F24 Standard library only** (UC8; AC16). koryph's tests use Go's `testing` package and no
  assertion library.
- **F25 Tables** (UC8; AC16). Cases that share their logic are one table, each row run by
  name: `koryph.toml` validation, which keys may sign, the review levels, the protected-path
  and oversize refusals, the release-next history, version precedence and doctor's failure
  lines. A row whose state matters gets its own repository.
- **F26 What stays explicit** (UC8; AC16). A test whose order is its behaviour stays one
  ordered test: re-verifying a stale branch, a failed rollback, the slots' order, a job's
  signals. A shared helper holds only what no test varies: the settings commit, the user's
  settings file, the ordinary review note. There is no fixture builder that every test goes
  through: the trust lists, the plan under test, scope paths, branch names and the expected
  refusal stay in the test.

### Rules

- **F27 Size includes idiom** (UC9; AC17). A plan's size estimate includes the structure its
  language's idiom needs: packages, returned errors, help, diagnostics. The planner's page
  and the review's refinement rules say so. The rules against functional and test bloat
  stand, and readability and ease of debugging are not traded for size.

## Non-functional requirements

Beyond those inherited. Each is a target, and none gates a merge or a release: the owner's
decision.

| Id  | Category        | Requirement                                                                                          | Observed by                         | Gate |
| --- | --------------- | ---------------------------------------------------------------------------------------------------- | ----------------------------------- | ---- |
| N1  | Maintainability | Product total after the build order: estimated 4,800 to 5,350 lines, within [project](project.md) N3 | `koryph doctor`, each merge record  | no   |
| N2  | Maintainability | Go modules beyond the TOML and YAML parsers: 0                                                       | `go.mod`, at each plan's review     | no   |
| N3  | Security        | Environment values, `verify:` lines, job lines and tool commands in a diagnostics record: 0          | the test of AC14                    | no   |
| N4  | Storage         | Files koryph writes for progress or diagnostics: 0                                                   | the test of AC15                    | no   |
| N5  | Maintainability | The binary's growth: the command table measured about 34 KB; diagnostics to be measured              | the record of the plan that adds it | no   |

[engine](engine.md) N6 and N7 are inherited as they gate: the standard library's `flag` and
`log/slog` link no network package, and AC7 and AC18 pass after every plan.

## What changes elsewhere

- [engine](engine.md) N8 gains: "koryph writes no log file: its progress and diagnostics go to
  standard error while a command runs and are kept nowhere. A job's record is that job's
  output, not a log of koryph."
- A decision record states the dependency rule that decision 0003's passed trigger asks for,
  and the command line: the TOML and YAML parsers are koryph's only modules, another takes a
  record with its measured size, licence and network packages; the standard library's `flag`
  with one command table and koryph's own completion, in place of a command-line library.
- The planner's page, step 3, and [refinement](../assets/docs/review.md#refinement) gain the
  rule of F27, for every project.
- [engine](engine.md) F1: `koryph help` and `koryph completion` are two more commands, and
  each command takes `-h`.
- [Decision 0004](../docs/decisions/0004-engine.md)'s interface (command names, exit statuses,
  settings keys, doctor's check names) stands; merge's `verify:` line moving to standard error,
  as a progress line that still shows the command, is the one change of output.
- The [architecture](../docs/dev/architecture.md) page shows the package map in place of
  `internal/engine`.
- koryph's Go follows the Go guide of [language guides](language-guides.md), which owns
  koryph's own linters.

## Order of building

Each row is one plan, drafted after the one before it merges. Sizes are added product lines.
A move's is gross, as the read-only analysis estimated it; the planner measures each before
approval. A move is built only when no other plan is open.

```mermaid
flowchart LR
  R[1 the size rule] --> M[2 to 10: the moves and the state,<br/>each with no other plan open]
  M --> E[11 to 13: returned errors,<br/>types, splits]
  E --> T[14 test tables]
  T --> H[15, 16: help, completion]
  H --> P[17, 18: progress, diagnostics]
```

| #   | Plan                                                                              | `size:`                     |
| --- | --------------------------------------------------------------------------------- | --------------------------- |
| 1   | The size rule on the planner's page and in the review's refinement (F27)          | 0; docs only                |
| 2   | Move `report` and `git`                                                           | 280 to 360 gross            |
| 3   | Move `settings`                                                                   | 450 to 650 gross with row 4 |
| 4   | State passed in (F3); not a move, and it touches most files                       | about 120 of those          |
| 5   | Move `plan`, `setup` and `format`                                                 | 750 to 1,000 gross          |
| 6   | Move `roles` and `job`                                                            | 850 to 1,050 gross          |
| 7   | Move `hook`                                                                       | 230 to 340 gross            |
| 8   | Move `workflow`                                                                   | 650 to 850 gross            |
| 9   | Move `release`                                                                    | 380 to 480 gross            |
| 10  | Move `doctor`; what is left of `internal/engine` becomes `cli` (F1)               | 340 to 430 gross            |
| 11  | Returned errors, the commands that only read; git's own words (F6, F7, F9)        | 220 to 350                  |
| 12  | Returned errors, approve, merge, release and upgrade; explicit cleanup (F6 to F8) | 400 to 650                  |
| 13  | Typed boundaries and the split functions (F10, F11)                               | 150 to 240                  |
| 14  | Test tables and shared helpers (F24 to F26)                                       | 0; tests about -60 to -300  |
| 15  | The command table and help, with the decision record (F12 to F14, F16, F17)       | 150 to 250                  |
| 16  | Completion: command names and plan slugs, for bash and zsh (F15)                  | 60 to 90                    |
| 17  | Progress (F18 to F20)                                                             | 65 to 110                   |
| 18  | Diagnostics, with the N8 sentence (F21 to F23)                                    | 160 to 250                  |

The moves net about 100 to 220 lines against a gross 3,900 to 5,200. The whole order nets
about 600 to 1,150 (N1).

## Acceptance criteria

- [ ] AC1: after the last move `internal/engine` does not exist, the build has no import
  cycle, and each group imports only groups above it in the map.
- [ ] AC2: no product code changes the process's working directory or assigns a package
  variable after start; a command run from a subdirectory of the project does what it does
  from the top; the slot lock's test replaces no package variable.
- [ ] AC3: a move plan's change to test files is package clauses, imports and qualifiers
  alone, every test passes, and its measured product lines are within its stated gross
  `size:`.
- [ ] AC4: no refusal or failure is raised by panic; `recover` remains only where a crash is
  reported (a doctor check, a command's entry); every existing test of a refusal's or a
  failure's text and exit status passes unchanged.
- [ ] AC5: the existing tests of an approval, a merge, a release and an upgrade that stop
  part-way pass unchanged: the main branch, the tag and the flake's files are as before the
  step.
- [ ] AC6: with a `git` child made to fail, koryph's failure line holds the text git wrote on
  standard error, the subcommand and the exit status.
- [ ] AC7: a malformed `verify:` and a malformed `[instructions]` table are each refused with
  today's message; no `any` remains at the three boundaries of F10; `doctor`, `loadConfig`
  and `role` are split as F11 says.
- [ ] AC8: for every command in the table, `koryph help <command>` and `koryph <command> -h`
  print the same help on standard output and exit 0, outside a repository too; the help names
  the operands the command's usage line names, the environment variables it reads and its
  exit statuses; `koryph` alone lists every command; a name that is no command exits 2 with
  the list on standard error.
- [ ] AC9: `koryph job t go test -run X` runs `go test -run X`; a hook's argument that starts
  with `-` and its standard input reach the hook unchanged; `koryph merge "" ""` is refused by
  the step with status 3, as today.
- [ ] AC10: `koryph completion bash` and `koryph completion zsh` each print a script that
  holds every command of the table and no other, taken from the table, and that completes the
  project's plan slugs after `approve`, `merge`, `review` and `diff` and as the optional plan
  of `role` and `brief`; another shell's name is refused.
- [ ] AC11: one table test over the commands shows the statuses of F16: 0, doctor's 1, 2, 3,
  4, a child's status through `diff`, `remote` and `job`, an unreachable host as 3, and
  `enter` as 0; a name that is no command and a flag a command does not have exit 2; a
  missing and an extra operand are each refused by the step with status 3, as today.
- [ ] AC12: a merge of a branch behind the main branch with two `verify:` steps prints, on
  standard error, a line for the rebase and one for each step, a step's showing its command;
  a step that fails is refused with its line quoted, as today; standard output holds the card
  and the result and no `verify:` line; `koryph remote`, `koryph release` and
  `koryph upgrade` print the lines of F19, and `koryph job` prints none.
- [ ] AC13: with `KORYPH_DEBUG` unset or empty, standard error holds no diagnostic record;
  with `1` or any other value but `json`, one text record for each child with its program,
  arguments, directory, status and duration; with `json`, each record and each progress line
  parses as JSON with no prefix, a `verify:` step's progress record holds the plan's path and
  the step's number and not its command, and a refusal's line is followed by its record; the
  durations are the injected clock's.
- [ ] AC14: with a marker in an environment value, in a `verify:` line, in a job's line and
  in a `[[tool]]` command, no record holds the marker, in text or in JSON, a child command's, a
  progress record and a refusal's record alike: the records name the plan's path and the
  step's number, the job and the tool; an argument
  koryph composed is in its record, and one over 256 bytes is there as its length.
- [ ] AC15: a child's output is byte for byte the same with diagnostics off, text and JSON;
  after a command with diagnostics on, the clone and the user's settings directory hold no
  file the command does not write with them off; a job's record holds only the line's output.
- [ ] AC16: `go.mod` names no test library; the cases of F25 are tables whose rows run by
  name; the ordered tests of F26 remain; no helper builds a repository for every test.
- [ ] AC17: the planner's page and the review's refinement rules state F27, and the review's
  rules against bloat are unchanged.
- [ ] AC18: [engine](engine.md) N8 holds the sentence, and the decision record exists and is
  in the decisions' index.

## Out of scope

- A command-line library, and a flag that turns diagnostics on.
- Completion for other shells, and of operands other than a plan's slug.
- A log file, a log level setting, tracing, metrics and colour.
- Diagnostics records of which settings files were read.
- An assertion library, a universal fixture builder, and running test rows in parallel.
- Counting renames in a plan's size.
- Any change of a command's behaviour, message or exit status beyond those named here.
- Idiom in other projects and languages, and koryph's own linters:
  [language guides](language-guides.md).
