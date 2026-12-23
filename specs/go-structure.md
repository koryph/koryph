<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Go structure: packages, returned errors, help and diagnostics for koryph's own code

**Status:** built; AC34 is open

Inherits: the Owner, Contributor, Agent and Maintainer actors, P1 and N1 to N5 of
[project](project.md); the commands, their exit statuses and the make include (F1, F6, UC12),
`koryph doctor` (UC9, AC6), the network and build rules (F9, N6, N7, AC7, AC18), the record
(N8), safe reruns (N9) and size (F16, F23) of [engine](engine.md). It changes requirements of
[engine](engine.md) and two shared pages; [what changes elsewhere](#what-changes-elsewhere)
lists each.

Every statement is the owner's decision of 2026-12-06, on the
[spike](../plans/0096-go-code-review-spike.md) or on a question this spec put, or a finding of
one of the spike's two analyses that the other does not dispute. The grouping of the moves into
three plans, the drafting of a move's plan while the move before builds, plans building and
merging one at a time, and the homes of the code added since the spike are the owner's
decisions of 2026-12-14. Returned errors in one plan in place of three, help with completion
in one plan and progress with diagnostics in one plan, which makes the nine rows after the last
move five, are the owner's decision of 2026-12-17. So are, the same day: rows 5 to 9 as one
plan, built on one branch with one commit for each row in the row order, reviewed as a whole and
tested as a whole, while row 4 stays a plan of its own; row 5's work may use a temporary
panicking form while it builds, and leaves none; and a review that stops with findings open
splits the plan after the last row it passes. On the questions of that plan the owner decided,
the same day: a failed undoing is reported alike for the cleanups of a skill's apply and of
merge's temporary worktree, which came after the spike (F8); masking covers the values koryph
reads at its entry and what it composes from them (F22); every word starting with `-` before a
command's first operand keeps today's rejection unless it is `-h` or the command's own flag as
spelt today (F16); and once this spec's last plan merges, its use cases and requirements become
links to the docs in a plan after Kinetavo adopts koryph, an exception to the
[specs](../assets/docs/specs.md#status) rule for this spec. F16's table is corrected to what
the commands do today for the arities of `approve` and `diff`, and gains `skill`, added after
the spike: a correction of fact, not a change of behaviour. N1 is restated, its figure being
already passed. The spike's notes are
not public; what this spec takes from them is stated here.

This spec's subject is how the code is organised, so it names package groups and the
declarations two groups share. Where any other function goes is each plan's.

## Problem

koryph's Go code works and is hard to read, to test in parts and to follow while it runs.
Measured at commit `b087241`:

| What                 | Today                                                                            |
| -------------------- | -------------------------------------------------------------------------------- |
| Product code         | 3,557 lines in one package, `internal/engine`, 19 files                          |
| State                | The working directory `loadConfig` changes to; 10 package variables              |
| How a command stops  | By panic: 242 calls of `refuse`, `fail`, `must` and their kin, 6 `recover`       |
| Long functions       | 18 of 103 over 50 lines: `doctor` 268, `runJob` 121, `loadConfig` 109            |
| Untyped values       | `Verify any`, `Instructions map[string]any`, the Claude agents as nested maps    |
| A failing `git`      | Reported as its exit status; git's own message is dropped                        |
| Help                 | One usage line for each command; no help for one command; no completion          |
| Tests                | 5,021 lines, 55 tests; 521 literal values repeat, 290 of them across files       |
| While a command runs | Two `remote:` lines on standard error; merge's `verify:` line on standard output |
| Product total        | 4,797 of the 10,000 lines of [project](project.md) N3                            |

## Actors

| Actor       | What they want from this feature                                                                                            |
| ----------- | --------------------------------------------------------------------------------------------------------------------------- |
| Maintainer  | To find the code for one job in one package, and to change it without reading the rest                                      |
| Agent       | As implementer in koryph's repository: the same. In any project: to follow and debug a command, and to size a plan honestly |
| Contributor | Help for each command, completion in their shell, and to see what a long step is doing                                      |
| Owner       | Every command, exit status, make target and hook to keep working; growth that stays budgeted                                |

## Use cases

A use case names its steps and its cases; what koryph does in each is the requirement it
cites.

### UC1 Read and change one part of the code

- **Actor:** maintainer, or an agent implementing a plan in koryph's repository.
- **Goal:** the code for one job is one package, and a function's signature says what it
  reads and whether it can stop the command.
- **Preconditions:** the moves of UC2 are done.
- **Criteria:** AC1 to AC4, AC7 to AC13.
- **Main flow:**
  1. The reader finds the package by what it does (F1).
  2. They read its exported names: the state each takes (F3) and the error it returns (F6).
  3. They change it and run that package's tests and the end-to-end suite.
- **Extensions:**
  - 1a. A group not yet moved is still in `internal/engine` (F4).
  - 2a. The code crashes, which is no refusal: F6.
  - 2b. A step must undo its work: F8.

### UC2 Move the package groups of one plan

- **Actor:** maintainer, through a plan; an implementer builds it.
- **Goal:** the groups the plan names are in their own packages, and nothing behaves
  differently.
- **Preconditions:** the plan's rows are next in the [order](#order-of-building).
- **Criteria:** AC5, AC6.
- **Main flow:**
  1. The planner writes the move's plan, with the size of F5, while the move before builds.
  2. Once the move before has merged, the plan is measured again on the main branch and
     approved.
  3. The implementer moves the groups' code as F4 allows.
  4. Every test passes.
  5. The review card shows the gross lines against `size:`.
- **Extensions:**
  - 3a. Another plan is building: the move's build waits (F4).
  - 3b. The move needs a change of behaviour: it stops (F4).
  - 3c. Another group uses a declaration of these, or these a declaration still in
    `internal/engine`: F2.
  - 4a. A test calls package code: F4.

```mermaid
flowchart LR
  D[draft and review the plan<br/>while the move before builds] --> Q{the move before merged?}
  Q -- no --> D
  Q -- yes --> P[measure again on main; approve:<br/>says it is a move; size: its gross lines]
  P --> O{another plan building?}
  O -- yes --> W[the build waits]
  W --> O
  O -- no --> M[move the groups: exports, qualifiers<br/>and moved files' paths only]
  M --> B{a change of behaviour needed?}
  B -- yes --> S[stop: that change<br/>is another plan]
  B -- no --> T[every test passes, changed only<br/>as F4 allows]
  T --> C[the card: gross lines against size:]
```

### UC3 Get help for a command

- **Actor:** contributor or agent.
- **Goal:** to know a command's operands, the environment variables it reads and its exit
  statuses without opening the docs.
- **Preconditions:** `koryph` on `PATH`. No repository is needed.
- **Criteria:** AC14, AC15.
- **Main flow:**
  1. The actor runs `koryph help <command>` or `koryph <command> -h`.
  2. koryph prints that command's help (F13).
- **Extensions:**
  - 1a. `koryph` alone, or `koryph help`: F13.
  - 1b. A name that is no command, or a flag the command does not have: F16.
  - 1c. `-h` inside a hook's tail or a job's line: F17.

### UC4 Complete a command in the shell

- **Actor:** contributor.
- **Goal:** their shell completes koryph's command names, and a plan's slug where a command
  takes one.
- **Preconditions:** bash or zsh.
- **Criteria:** AC18.
- **Main flow:**
  1. The contributor loads the script `koryph completion <shell>` prints (F15).
  2. The shell completes each command, and a plan's slug where one is taken.
- **Extensions:**
  - 1a. Another shell is named: F15.
  - 2a. A command is added to the table: F12.
  - 2b. Outside a project: F15.

### UC5 Call koryph from make, a hook or a supervisor as before

- **Actor:** contributor through make; git through a hook; an agent through `koryph job`.
- **Goal:** every call that works or is refused today does the same, with the same status.
- **Preconditions:** [engine](engine.md) UC1.
- **Criteria:** AC16, AC17, AC19.
- **Main flow:**
  1. A make target calls `koryph <command>` with its operands, some of them empty.
  2. A hook calls `koryph hook <name>` with git's arguments and standard input.
  3. A supervisor calls `koryph job <name> <line>`.
  4. Each ends with the status of F16.
- **Extensions:**
  - 1a. An operand is empty, missing or one too many: F16, case by case.
  - 2a, 3a. The tail holds a word that starts with `-`: F17.

### UC6 Follow a long step

- **Actor:** contributor or agent.
- **Goal:** to see which step a command is on while a child is quiet or busy.
- **Preconditions:** none; progress is always on.
- **Criteria:** AC20 to AC22, AC26.
- **Main flow:**
  1. The actor runs a command with a long step.
  2. koryph prints a line as each such step starts (F19).
  3. The child's own output appears between the lines (F20).
  4. The result is on standard output (F18).
- **Extensions:**
  - 2a. The step is a `verify:` step: F19; in JSON mode, F22.
  - 2b. The step fails: the refusal follows the lines, and no result is printed (F18).
  - 3a. The command is `koryph job`: F19, F20.

### UC7 Debug a command

- **Actor:** contributor or agent.
- **Goal:** to see each child command koryph ran, where, how it ended and how long it took,
  and why a failing `git` failed.
- **Preconditions:** none.
- **Criteria:** AC10, AC23 to AC28.
- **Main flow:**
  1. The actor sets `KORYPH_DEBUG` and runs the command, directly, through make or through a
     hook (F21).
  2. koryph writes a record on standard error for each child (F21, F22).
  3. The command's result, refusal and exit status are what they are without diagnostics.
- **Extensions:**
  - 1a. The variable is unset or empty: F21.
  - 2a. The child is the harness `koryph role` becomes: F21.
  - 2b. The child is a `verify:` step, a job's line or a `[[tool]]` command, or an argument
    comes from the environment: F22.
  - 2c. A `git` child fails with diagnostics off: F9.
  - 3a. A child prints a secret itself: F22's known limit.

### UC8 Write a test

- **Actor:** maintainer or agent.
- **Goal:** a new case is one row of a table, and a test shows what it varies.
- **Preconditions:** none.
- **Criteria:** AC29 to AC31.
- **Main flow:**
  1. Cases that share their logic are rows of one table (F25).
  2. A value no test varies comes from a shared helper (F26).
- **Extensions:**
  - 1a. The order of the steps is the behaviour under test: F26.

### UC9 Size a plan and review its size

- **Actor:** agent as planner or reviewer, in any project.
- **Goal:** a plan's `size:` covers what idiomatic code costs, and that is not taken for bloat.
- **Preconditions:** none.
- **Criteria:** AC32.
- **Main flow:**
  1. The planner argues `size:` as F27 says.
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
counted lines in `plan`, which lets `doctor` stand below `workflow`. Code added since: the user's Orca and the
skills' checks are in `doctor`, and `koryph stats` and the version order in `release`;
`koryph onboard`, which runs doctor's checks, is in `doctor` too ([onboarding](onboarding.md)).

| Group      | Holds                                                                                                                                      |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| `report`   | The refusal and the failure, the one exit mapping, confirmation; progress and diagnostics                                                  |
| `git`      | Running git; the repository's top, common directory and main branch; signers and signing key                                               |
| `settings` | `koryph.toml`: decoding, validation, globs, tool entries, scopes, independence levels                                                      |
| `plan`     | A plan's front matter, its approval and signature, scope checks, the done record, counted lines                                            |
| `setup`    | The hooks' installation, dev-shell entry, the generated files and their drift                                                              |
| `format`   | The built-in formatters, the `[[tool]]` runs, lint and the width check                                                                     |
| `roles`    | The user's settings, role pages and their composition, independence, the harness's start                                                   |
| `job`      | The compute hosts, `koryph remote`, recorded jobs, the actions of `koryph use` and the environment a `verify:` line gets                   |
| `hook`     | The git hooks: commit guards, the commit message, the pushed range                                                                         |
| `workflow` | Approve, the review card and diff, merge, rebase, push, status                                                                             |
| `release`  | Release, release next, outdated, upgrade; `koryph stats`; the version order                                                                |
| `doctor`   | Every check of `koryph doctor`, the skills' among them; the user's Orca: its checks, its range file and the settings `koryph setup` writes |
| `cli`      | The command table, dispatch, help and completion; the end-to-end suite                                                                     |

`cmd/koryph` keeps `main`, the linker's values and the tools' `PATH`.

```mermaid
flowchart BT
  report --> git --> settings
  settings --> plan & setup & format & release & job
  plan --> roles & hook & release
  format --> hook
  plan & setup & roles & job & hook --> workflow
  plan & setup & roles & release & job --> doctor
  hook & workflow & release & doctor & job & format --> cli --> main[cmd/koryph]
```

An arrow points from a group to one that imports it. `report` and `git` reach every group and
`settings` most; those arrows are left out but for the first of each.

- **F1 Packages by function** (UC1, UC2; AC1). After the last move koryph's Go code is
  `cmd/koryph` and the groups of the map, and `internal/engine` is gone.

- **F2 One direction** (UC1, UC2; AC1, AC2). No import cycle, at the end and after each move.
  A group exports only what another group uses; a helper one group uses stays unexported. A
  declaration two groups use belongs to the lower one and moves with it, so a group that
  moves early needs nothing from one that moves later:

  | Declaration, and its file today                                                                                                                                                                                           | Goes to    | Why there                                                                                                                                                                                                                                                                                                                                            |
  | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | The scope grammar `scope` (`hooks.go`); the independence levels `levels` (`roles.go`); a tool entry `projectTool` and its `formatter` type (`format.go`)                                                                  | `settings` | `loadConfig` decodes and validates with them, so `settings` imports only `report` and `git`                                                                                                                                                                                                                                                          |
  | The glob match `matches` and `directOnMain` (`precommit.go`); the protected paths `protected` and `reachesProtected` (`plan.go`), and the skills' paths `skillsDir` and `skillsLink` (`skills.go`) that `protected` lists | `settings` | `loadConfig` uses none of them. `matches` is given a plan's `files:` globs, the built-in formatters' and the tools' globs and the settings' lists; `reachesProtected` reads `protected`, a list of paths fixed in the code. None needs a higher group, and `format`, `plan`, `hook` and `workflow` use them for formatting, scope and signing checks |
  | The scissors pattern `scissors` (`hooks.go`); `identAuthor`, `signingKey`, `requireCleanMain`, and the checkout's branch `branch` (`precommit.go`)                                                                        | `git`      | `hook` and `workflow` both read a commit message's scissors line; `workflow`, `release` and `doctor` share the rest, and `requireCleanMain` calls `branch`                                                                                                                                                                                           |
  | `confirm`, `printable`                                                                                                                                                                                                    | `report`   | `workflow` and `release` both ask and print                                                                                                                                                                                                                                                                                                          |
  | `checkPlan`, `requireRecord`, `planOf`, `doneRecord`, the counted lines                                                                                                                                                   | `plan`     | `hook`, `workflow` and `doctor` share them, and `release`'s `koryph stats` reads the counted lines                                                                                                                                                                                                                                                   |
  | The environment of a `verify:` line, `verifyEnv` (`merge.go`)                                                                                                                                                             | `job`      | A job's line and merge's `verify:` both run in it                                                                                                                                                                                                                                                                                                    |
  | The version order `compareVersions` and its patterns `versionNumber` and `preRelease` (`outdated.go`)                                                                                                                     | `release`  | `release next` and `doctor`'s Orca range and version checks use them; `release` is the lower of the two                                                                                                                                                                                                                                              |

  The built-in formatters' own definitions stay in `format`.

- **F3 State passed in** (UC1; AC3, AC4). No package variable is set while a command runs,
  and the process's working directory changes in one place only: `koryph role` enters the top
  of the checkout it was called in immediately before it becomes the harness, because the
  harness takes koryph's place, and its directory with it. Each of these is a parameter or a
  field of a value passed in:

  - the checkout's top, the directory the command was called from, the common git directory,
    and the main branch's name, where the name came from and its commit;
  - the embedded files, the build stamp, koryph's repository address and its release;
  - the slot lock's function, which a test replaces today;
  - `CONFIRM`, `OVERSIZE`, `PLAN_SIGNING_KEY` and the user's settings directory, read once at
    the entry; the environment variables themselves do not change;
  - standard output and standard error.

- **F4 Staged, pure moves** (UC2; AC5, AC6). The code moves in three plans, rows 2 to 4 of the
  [order](#order-of-building), each moving the groups its row names, together. A move changes
  no behaviour: only where code is, the exports and the qualifiers. A test changes only in its
  package clause, imports and qualifiers; a test that calls package code and needs nothing
  else moves with that code. Two exceptions: the suite's `orcaMinimum` opens
  `orca-versions.toml` at its new path and fails the test when the file cannot be read or
  decoded; and the stats tests are moved or added as needed when `stats.go` moves with
  `release`. A case that calls its code moves to `release`, making there the repositories it
  reads; a case that also runs the built binary, as `koryph doctor`'s total beside
  `collectStats`'s, is split, and the binary's assertion stays in the end-to-end suite. A case
  that runs the binary and names a declaration of `stats.go`, as `statsHelp`, the type `stats`
  and its `text`, stays there and asserts the same through the command's output alone.

  - The next move's plan may be drafted and reviewed while the move before builds. It is
    measured again on the main branch and approved once that move merges. Plans build and
    merge one at a time.
  - The state change of F3 is not a move. It is a step of row 2, after `settings` moves, in
    its own commit, so every later move carries code that already takes its state.
  - Four tests call package code and need nothing else; each moves with its code: the
    protected paths with `settings`, the version order with `release`, Orca's range
    (`TestOrcaRange`) and the steady copy (`TestSteady`) with `doctor`.
  - Three tests call package code on the end-to-end suite's fixtures; the state step changes
    each, and no move does but the stats tests' under the second exception:
    - the slot lock's probe inside `TestRemote`: the lock becomes a parameter and the probe a
      test that needs neither the fixtures nor `TestMain`; it moves with `job`, and
      `TestRemote`'s end-to-end cases stay with the suite;
    - `TestRoleOrcaPage`'s subtest on the Orca link: its `readFirst` assertion becomes a test
      of the embedded supervisor page that needs no fixture, and moves with `roles`;
    - its assertions on the installed pages, the supervisor's link and every other role's
      lack of it, stay in the end-to-end suite;
    - the stats tests, which set six package variables before calling `collectStats`: they
      pass that state in, and the second exception places each case.
  - The end-to-end suite stays in one package with its one `TestMain`, and ends in `cli`. The
    budget test runs `koryph brief` on its fixtures and is part of it. The test of all guides
    needs no fixture and moves with `frontMatter`, in `plan`.

- **F5 A move's size** (UC2; AC6). A move plan's `size:` states the gross lines its moves add
  as koryph counts them, without renames, and the plan says it is a move. Row 2's `size:` is
  the added lines of its whole diff, with its moves' gross and its state step's added lines
  given beside it as estimates. How size is counted does not change ([engine](engine.md) F16).

### Errors and types

```mermaid
flowchart LR
  F[a function refuses or fails] -->|returns a typed error| S[its step]
  S --> U{work to undo?}
  U -- yes --> C[the step undoes it in its own code]
  C -->|the undoing fails too| B[both are kept:<br/>the first failure, then the undoing's]
  C --> M
  B --> M
  U -- no --> M[the one exit mapping]
  M --> L[one line on standard error]
  M --> X[exit status: 3 a refusal, 4 a failure]
  P[a crash in a command] -->|caught at the command's entry| M
  K[a doctor check ends] --> Q{how?}
  Q -- "a skip, a warning, or the<br/>signing-key check's refusal" --> O[its skip, warn or owner line<br/>on standard output: the check passes]
  Q -- "any other refusal, a failure,<br/>or a crash" --> D[the check's FAIL line<br/>on standard output]
  D --> V[doctor's verdict, exit status 1]
```

- **F6 Returned errors** (UC1; AC7). A function that can refuse or fail returns an error. A
  refusal is a typed error holding the four parts of [project](project.md) N5; a failure is
  its own type. No refusal or failure is raised by panic. A crash is still caught where it is
  today: a doctor check's is its `FAIL` line ([engine](engine.md) UC9 1a), and any other ends
  the command with status 4. Converted in row 5's commit of the
  [order](#order-of-building), so no panicking form is kept between plans:
  - a step that undoes its work converts whole, with its cleanup (F8);
  - row 5's work may use a temporary panicking form while it builds; its commit keeps none, and
    what remains of the command's entry's `recover` catches crashes alone.
- **F7 One exit mapping** (UC1, UC5; AC7, AC19). One place turns a returned error into the
  line on standard error and the exit status. Every message and status stays as it is, with
  two approved changes: F8 and F9.
- **F8 Explicit cleanup** (UC1; AC8, AC9). A step that undoes its work when it stops does so
  in its own code, where today it relies on the panic passing through: the main branch reset
  after a status commit that does not count, a release's tag deleted, an upgrade's flake
  files restored ([engine](engine.md) N9), a skill's apply removing what it wrote, and merge's
  temporary worktree removed. Changed: when the undoing fails too, the line reports the first
  failure and then the undoing's, and the status is the first's; it then does not say the state
  was restored, but that it may not be as before. Today:
  - a failing reset, restore or removal replaces the first failure, which is lost;
  - a failing deletion of a release's tag is ignored: the first failure stands, and nothing
    says the tag is still there.
- **F9 git's own words** (UC7; AC10). Changed: a failure of a `git` child says what git wrote
  on its standard error, with the subcommand and its exit status. Today a captured `git`
  child's failure gives the subcommand and the status alone; `koryph push`'s fetch of `origin`
  streams git's standard error to the person.
- **F10 Typed boundaries** (UC1; AC11, AC12). A plan's `verify:`, the `[instructions]` table
  and the agents and sandbox settings koryph hands Claude Code are typed values, not `any`.
  The same input is accepted and refused as today, at the same moment: a `verify:` that is
  not a list of commands is refused by `koryph approve` and, for a plan approved before that
  check, when a stale branch is re-verified.
- **F11 Long functions split** (UC1; AC13). `doctor` is one named function for each check,
  `loadConfig` is decoding and validation apart, and `role` is composition and start apart.
  `runJob` stays whole: the order of its signal, wait and drain steps is its behaviour.

### Command line

```mermaid
flowchart LR
  A[koryph and its arguments] --> T{first argument:<br/>a command of the table?}
  T -- none --> L[the command list,<br/>standard output, 0]
  T -- no --> U[usage error,<br/>standard error, 2]
  T -- yes, hook and job too --> G{a word starting with -<br/>before the first operand?}
  G -- "-h" --> H[the command's help, 0,<br/>no project state read]
  G -- any other --> U
  G -- none --> R{its tail is raw?}
  R -- yes: hook, job --> W[the step; what follows<br/>the name is not parsed]
  R -- no --> D[the step]
  W --> E[the exit mapping: F7, F16]
  D --> E
```

- **F12 One command table** (UC3 to UC5; AC14, AC18). Every command, `version` and `hook`
  included, is one entry of one table: its name, operands, summary, help, whether its tail is
  raw, and what it runs. The list `koryph` prints, each command's help, the completion's
  command names and the dispatch all come from it, so a command added to the table is in all
  four. Flags are parsed by the standard library's `flag`; koryph takes no command-line
  library.

- **F13 Help** (UC3; AC14, AC15). `koryph help <command>` and `koryph <command> -h` print the
  command's help on standard output and exit 0, before any project state is read. The help
  holds the operands, the environment variables the command reads and its exit statuses.
  `koryph` alone and `koryph help` print every command with its summary and exit 0.

- **F14 Who owns a fact** (UC3; AC14). A command's help owns its syntax: operands, flags,
  environment variables and exit statuses. The docs own what a step means in the workflow,
  and link to the help in place of repeating syntax.

- **F15 Completion** (UC4; AC18). koryph writes its own shell completion, for bash and zsh:
  `koryph completion <shell>` prints the script, and any other shell's name is refused, naming
  the two. It completes the command names, and the project's plan slugs for the commands that
  take one: `approve`, `merge`, `rebase`, `review` and `diff`, and the optional plan of `role` and
  `brief`. For a command with a flag before its plan, such as `rebase --abort`, the slug is
  completed after the flag too. Outside a project it completes command names alone.

- **F16 Statuses and operands kept** (UC3, UC5; AC15, AC16, AC19). 0 for success and for
  help; 1 for `koryph doctor` with a failing check; 2 for a usage error; 3 for a refusal; 4
  for a failure; the child's own status for `diff`, `remote`, `job` and `use`, with `remote`'s
  unreachable host a refusal; `enter` always 0. Each command treats a missing, an empty and
  an extra operand as it does today, and each row is tested:

  | Call                                                                                 | As today, and kept                                                                                                                                                                                          |
  | ------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | `koryph` alone                                                                       | The command list on standard output, 0                                                                                                                                                                      |
  | A name that is no command, the empty one included; `hook` with no name               | The command list on standard error, 2                                                                                                                                                                       |
  | `hook` with a name that is no hook, the empty one included                           | A failure, 4                                                                                                                                                                                                |
  | `approve`                                                                            | None, more than one, or one that starts with `-`, is a usage error, 2; an empty one is refused as a bad plan name, 3                                                                                        |
  | `rebase`                                                                             | None, more than one, or a word that starts with `-` and is not `--abort`, is a usage error, 2; `--abort` alone is a usage error, 2; an empty one is refused as a bad plan name, 3                           |
  | `release`                                                                            | The operands are joined: none, an empty one or one too many is refused as a bad version, 3                                                                                                                  |
  | `diff`                                                                               | None is allowed, and an empty one is none; more than one, or one that starts with `-`, is a usage error, 2                                                                                                  |
  | `upgrade`, `release next`                                                            | The operands are joined: one too many is refused as a bad version, 3; none is allowed, and an empty one is none                                                                                             |
  | `skill`                                                                              | `fetch` with one to three operands, or `apply` with none; any other arity, no subcommand or another one is a usage error, 2                                                                                 |
  | `review`, `merge`                                                                    | A missing or empty plan, and for `merge` a missing or empty note but on a plan already done ([engine](engine.md) F27), is refused, 3; operands past the second are ignored                                  |
  | `role`, `brief`                                                                      | None, an empty role, or more than two operands is refused as a role's name, 3; an empty plan is no plan                                                                                                     |
  | `setup`                                                                              | More than one is refused, 3; an empty one is refused as a branch that does not exist, 3                                                                                                                     |
  | `remote`                                                                             | A missing or empty target is refused, 3; an empty host or platform means any; operands past the third are ignored                                                                                           |
  | `host`                                                                               | An empty or blank name, or a missing or empty state, is refused, 3, and the pool is unchanged; so is a name the pool does not list, 3; operands past the second are ignored                                 |
  | `job`                                                                                | None lists the records; an empty name is refused as a bad name, 3; a name with no line is refused, 3; a name with an empty line, `koryph job t ""`, runs an empty shell command and ends with its status, 0 |
  | `use`                                                                                | None, an empty name or one the project does not have is refused as an unknown action, 3; more than one is refused, 3                                                                                        |
  | `fmt`                                                                                | Every operand is a file; one that is no regular file, an empty one included, is skipped                                                                                                                     |
  | `status`, `stats`, `push`, `lint`, `doctor`, `outdated`, `enter`, `hosts`, `version` | Operands are ignored; `stats` takes one flag, `--json`                                                                                                                                                      |

  One call changes: a word that starts with `-`, stands before a command's first operand and is
  no flag of that command is a usage error, 2. Today such a word is an operand. Every such word
  is checked before any is acted on, as `stats` does today: it is `-h` or one of the command's
  flags spelt as its help spells it (`stats --json`), and any other spelling, `--`, a lone `-`
  and a flag with `=` included, is a usage error, 2, beside `-h` too.

- **F17 Raw tails, verb first** (UC3, UC5; AC17). What follows `koryph hook <name>` is git's
  own arguments, passed on unparsed, and the hook reads koryph's standard input as git gave
  it. The words after `koryph job <name>` are joined into the line and never parsed; as
  today, the line's standard input is not connected, and its standard output and standard
  error are one stream. A command's name stays the first argument, as the harness baseline's
  deny rules match it ([engine](engine.md) F15).

### Progress and diagnostics

```mermaid
flowchart LR
  K[a koryph command] -->|results: the card, listings| O[standard output]
  K -->|refusals and failures, always| E[standard error]
  K -->|progress, always:<br/>one line as a long step starts| E
  K -->|diagnostics, only when<br/>KORYPH_DEBUG is set: text or JSON| E
  C[a child: git, make, nix, ssh,<br/>a verify line, a tool] -->|its streams, routed as today| O & E
  K -. no file, ever .-> X[(disk)]
```

- **F18 Channels** (UC6, UC7; AC20, AC21, AC23). Results go to standard output. Refusals,
  failures, progress and diagnostics go to standard error. A command that stops before its
  result prints none.
- **F19 Progress** (UC6; AC20 to AC22). Always on. One line `koryph <command>: <text>` on
  standard error when a long step starts, with no redraw and no colour:
  - merge: the rebase of a branch behind the main branch, its replay as one commit (engine F26), and each `verify:` step. A step's
    line shows the command it runs, as merge's `verify:` line does today; that line leaves
    standard output for this one.
  - `koryph remote`: its two lines of today. The host the job runs on is printed always; the
    wait for a slot before it, only when every slot of every host that matches is busy. Both
    are on standard error already; only their prefix changes, from `remote:` to
    `koryph remote:`.
  - a release: its signing and its push. `koryph upgrade`: before `nix` fetches.
  - `koryph job` prints no progress, and its listing is as today: each record's name, its
    commit, and `running`, `exit N` or `not finished`.
- **F20 Children's streams as today** (UC6, UC7; AC26, AC28). Each child's streams keep the
  routing they have today, in every mode, and koryph adds nothing to them and takes nothing
  from them:
  - inherited from koryph, so a child's own progress works: a `verify:` line, a `[[tool]]`
    command, `nix`, `ssh`, the secret scan, the signing `git`, the diff viewer;
  - captured, where koryph reads the output itself: `git`'s, except the standard error of
    `koryph push`'s fetch of `origin`, which is inherited;
  - piped from one child into another: the bundle into the job script, the diff into its
    viewer;
  - joined and recorded: a job's line, whose one stream koryph shows on standard output and
    writes to the record.
- **F21 Diagnostics** (UC7; AC23, AC24). Off by default, and with `KORYPH_DEBUG` unset or
  empty; turned on by that environment variable, so that make targets and hooks carry it with
  no new argument: `1` is text, `json` is JSON, any other value that is not empty is text.
  Written with `log/slog` to standard error: one record for each child command, naming its
  program, arguments, directory, exit status and duration. Every time a record states comes
  from a clock the entry injects.
  - The harness `koryph role` becomes ends no record: it gets one record of its launch, with
    no exit status and no duration.
  - In JSON mode the records are `log/slog`'s JSON lines, with no prefix; each progress line
    is a record instead, and a refusal keeps its line and a record follows it.
  - Known limit: a child's own lines share the stream, so an agent takes the records as
    advisory.
- **F22 Masking** (UC6, UC7; AC25). Masking is for records alone, those of child commands
  and, in JSON mode, of progress and refusals: the text progress lines and the refusals' own
  lines say what they say today, and a failed `verify:` step's refusal still quotes its line.
  In a record:
  - the arguments of a command koryph composes itself are printed, one over 256 bytes, such
    as a commit message or a role's instructions, as its length;
  - a `verify:` step is named by its plan's path and its number, a job's line by the job's
    name and a `[[tool]]` command by its tool's name; none of the three lines is printed, in
    a progress record or a refusal's record either;
  - no child's environment is recorded. The values koryph reads at its entry (`CONFIRM`,
    `OVERSIZE`, `PLAN_SIGNING_KEY` and the user's settings directory) are masked wherever they
    stand in a record, and so is an argument koryph composes from one, as the signing key's
    path from `PLAN_SIGNING_KEY`; this wins over the first rule. Other environment variables
    are not looked for, so a directory under `HOME` is printed;
  - known limit: a secret a child prints itself is not masked.
- **F23 No file** (UC7; AC27). Progress and diagnostics are written while a command runs and
  kept nowhere: koryph writes no log file and has no option to.

### Tests

- **F24 Standard library only** (UC8; AC29). koryph's tests use Go's `testing` package and no
  assertion library.
- **F25 Tables** (UC8; AC30). Cases that share their logic are one table, each row run by
  name: `koryph.toml` validation, which keys may sign, the review levels, the protected-path
  and oversize refusals, the release-next history, version precedence and doctor's failure
  lines. A row whose state matters gets its own repository.
- **F26 What stays explicit** (UC8; AC31). A test whose order is its behaviour stays one
  ordered test: re-verifying a stale branch, a failed rollback, the slots' order, a job's
  signals. A shared helper holds only what no test varies: the settings commit, the user's
  settings file, the ordinary review note. There is no fixture builder that every test goes
  through: the trust lists, the plan under test, scope paths, branch names and the expected
  refusal stay in the test.

### Rules

- **F27 Size includes idiom** (UC9; AC32). A plan's size estimate includes the structure its
  language's idiom needs: packages, returned errors, help, diagnostics. The planner's page
  and the review's refinement rules say so. The rules against functional and test bloat
  stand, and readability and ease of debugging are not traded for size.

## Non-functional requirements

Beyond those inherited. Each is a target, and none gates a merge or a release: the owner's
decision.

| Id  | Category        | Requirement                                                                                                                                            | Observed by                         | Gate |
| --- | --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------- | ---- |
| N1  | Maintainability | Product total after the build order: measured at the last plan's merge, within [project](project.md) N3                                                | `koryph doctor`, each merge record  | no   |
| N2  | Maintainability | Go modules beyond the TOML and YAML parsers: 0                                                                                                         | `go.mod`, at each plan's review     | no   |
| N3  | Security        | Values koryph reads at its entry, `verify:` lines, job lines and tool commands in a diagnostics record: 0                                              | the test of AC25                    | no   |
| N4  | Storage         | Files koryph writes for progress or diagnostics: 0                                                                                                     | the test of AC27                    | no   |
| N5  | Maintainability | The binary's growth: to be measured. The spike's probe of two commands on `flag` with a table added 34,224 bytes; nothing of this spec is measured yet | the record of the plan that adds it | no   |

Two inherited targets gate, and this spec changes neither:

| Inherited                                                      | At each plan of this spec                                                           | At the release audit, where it gates |
| -------------------------------------------------------------- | ----------------------------------------------------------------------------------- | ------------------------------------ |
| [engine](engine.md) N6: the binary holds no network client     | The suite's test of the linked packages passes, and `go.mod` gains no module (AC34) | [engine](engine.md) AC7              |
| [engine](engine.md) N7: two builds of one commit are identical | Nothing: a plan's checks do not build twice                                         | [engine](engine.md) AC18             |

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

- The [architecture](../docs/dev/architecture.md) page shows the package map in place of
  `internal/engine`.

- koryph's Go follows the Go guide of [language guides](language-guides.md), which owns
  koryph's own linters.

- [Decision 0004](../docs/decisions/0004-engine.md)'s interface (command names, exit statuses,
  settings keys, doctor's check names) stands. Every approved change of what a command prints
  or returns:

  | Change                                                                                                                                                                                                                                                                                                              | Requirement |
  | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------- |
  | Merge's `verify: <command>` line leaves standard output for a progress line on standard error that shows the command                                                                                                                                                                                                | F19         |
  | `koryph remote`'s two lines on standard error start `koryph remote:` in place of `remote:`                                                                                                                                                                                                                          | F19         |
  | New progress lines on standard error: merge's rebase, a release's signing and push, `koryph upgrade` before `nix` fetches                                                                                                                                                                                           | F19         |
  | A failing `git` child's line gains what git wrote on standard error                                                                                                                                                                                                                                                 | F9          |
  | When a step's undoing fails too, the first failure is reported with the undoing's after it, and the line does not say the state was restored. Today a failing reset, restore or removal (a skill's apply, merge's temporary worktree) replaces the first, and a failing deletion of a release's tag is not reported | F8          |
  | The command list gains each command's summary                                                                                                                                                                                                                                                                       | F13         |
  | `koryph help`, `-h` on every command and `koryph completion` exist                                                                                                                                                                                                                                                  | F13, F15    |
  | A word starting with `-` before the first operand that is no flag of the command is a usage error, 2, where it is an operand today                                                                                                                                                                                  | F16         |
  | With `KORYPH_DEBUG` set, records on standard error; in JSON mode progress and refusals as records too                                                                                                                                                                                                               | F21, F22    |

## Order of building

Rows 1 to 4 are one plan each. A row's plan may be drafted and reviewed while the row before
builds; they build and merge one at a time, and a move builds only as F4 allows. Rows 5 to 9
are one plan, which forks once row 4 has merged: one branch with one commit for each row, in
the row order, reviewed as a whole and tested as a whole. A fix made in review names the row
it fixes. If the review stops with gating findings open, the owner splits the plan after the
last row with none open: those rows merge, and the rest become another plan. Sizes are added
product lines. A move's is gross: the read-only analysis's estimate for its groups, raised by
the lines their files have gained since and by the files added since. The planner measures
each before approval.

```mermaid
flowchart LR
  R[1 the size rule] --> A[2 report, git, settings;<br/>then the state]
  A --> B[3 plan, setup, format, roles,<br/>job, hook, release with stats]
  B --> C[4 workflow, doctor, cli;<br/>internal/engine gone]
  C --> E
  subgraph S[one plan, a commit for each row]
    E[5 returned errors,<br/>one batch] --> Y[6 types, splits]
    Y --> T[7 test tables]
    T --> H[8 help, completion]
    H --> P[9 progress, diagnostics]
  end
```

| #   | Plan                                                                                                                                                                                                                                                                                                                                                                                     | `size:`                                                              |
| --- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| 1   | The size rule on the planner's page and in the review's refinement (F27)                                                                                                                                                                                                                                                                                                                 | 1; it adds no product line                                           |
| 2   | Move `report`, `git` and `settings`, with the declarations F2 gives them; then, in its own commit, state passed in, the slot lock's probe and `TestRoleOrcaPage`'s case on their own, the stats tests' state passed in, and `role`'s directory (F3, F4)                                                                                                                                  | about 900 to 1,250: the moves 700 to 900 gross, the state 200 to 340 |
| 3   | Move `plan` with the declarations F2 gives it; then `setup`, `format`, `roles`, `job`, `hook` and `release`, `koryph stats` with it                                                                                                                                                                                                                                                      | about 2,750 to 3,450 gross                                           |
| 4   | Move `workflow` and `doctor`, the Orca and skills checks with it; move the dispatch and the end-to-end suite into `cli`; `internal/engine` is gone (F1)                                                                                                                                                                                                                                  | about 1,850 to 2,200 gross                                           |
| 5   | Returned errors in one batch: the shared groups, every command (`status`, `review`, `diff`, `doctor`, `outdated`, `lint`, `hosts`, the job listing, `brief` and `role`, which are one function, `setup`, `enter`, `fmt`, `host`, `remote`, `job`, `approve`, `merge`, `push`, `release`, `release next`, `upgrade`, `stats`) and the hooks; explicit cleanup; git's own words (F6 to F9) | 615 to 1,005                                                         |
| 6   | Typed boundaries and the split functions (F10, F11)                                                                                                                                                                                                                                                                                                                                      | 150 to 240                                                           |
| 7   | Test tables and shared helpers (F24 to F26)                                                                                                                                                                                                                                                                                                                                              | 1; it adds no product line; tests about -60 to -300                  |
| 8   | The command table and help, with the decision record; completion: command names and plan slugs, for bash and zsh (F12 to F17)                                                                                                                                                                                                                                                            | 210 to 340                                                           |
| 9   | Progress, and diagnostics with the N8 sentence (F18 to F23)                                                                                                                                                                                                                                                                                                                              | 225 to 360                                                           |

How the figures were reached:

- Rows 1 and 7 add no product line. `koryph approve` refuses a plan without a positive
  `size:`, so each states 1.
- Row 2: the read-only analysis estimated 450 to 650 for `settings` and the state. `config.go`
  was 215 lines; with the declarations of F2 and the call sites that gain a qualifier its move
  was 300 to 400, and `report` and `git` 280 to 360. Since then `run.go` and `config.go` gained
  36 lines, F2 gained `branch`, `skillsDir` and `skillsLink`, and `orca.go`, `skills.go` and
  `stats.go` brought about 63 lines that call the base groups: the moves are about 700 to 900.
  The state's 150 to 250 is raised by the growth of `internal/engine`, 3,557 to 4,892 lines,
  to about 200 to 340.
- Row 3: the analysis's 2,210 to 2,870 for these groups, plus 175 lines their files gained,
  `stats.go` 345, and about 8 call sites in `orca.go` and `skills.go`.
- Row 4: the analysis's 1,070 to 1,410 for `workflow`, `doctor` and the dispatch, plus 40
  lines their files gained, `orca.go` 427, `orca-versions.toml` 6 and `skills.go` 312.
- Row 5: the read-only analysis estimated 620 to 1,000 for all returned errors. The three
  batches this row replaces divided it by each one's share of the 242 calls that stop a
  command today, 118, 30 and 94, into 300 to 490, 75 to 125 and 240 to 390; the row states
  their sum, 615 to 1,005, which differs from the analysis's figure by that rounding alone.
  The panicking forms the three batches would have written and removed are not written, and
  the range is not lowered for them: the analysis priced returned errors whole, with no
  separate figure for those forms.
- Row 8: help with the command table, 150 to 250, and completion, 60 to 90, as two rows
  estimated them; completion's names come from the table (F12), and both are the `cli`
  group's.
- Row 9: progress, 65 to 110, and diagnostics, 160 to 250, as two rows estimated them; both
  sit where koryph runs a child.
- Rows 5 to 9 add 1,200 to 1,945, as the nine rows they replace did, so N1 stands.
- Rows 5 to 9 keep these figures as the parts of their one plan, whose `size:` the planner
  measures at the code of the day. On 2026-12-17, at `004c60d`, it was 2,400: the parts scaled
  to 277 calls that stop a command, against the 242 above, and to the commands added since,
  1,500 to 2,600.

The moves are about 5,300 to 6,550 gross, and rows 2 to 4 with row 2's state about 5,500 to
6,900; their net is measured by each plan.

## Acceptance criteria

### Packages

- [x] AC1: after the last move `internal/engine` does not exist, the build has no import
  cycle, and each group imports only groups above it in the map.
- [x] AC2: after its move `settings` imports no group but `report` and `git`, and each
  declaration of F2's table is in the group the table names before any group that uses it
  moves.
- [x] AC3: no product code assigns a package variable after start, and none changes the
  working directory but `role` before it becomes the harness; `status`, `review` with a
  relative note, `fmt` with a relative path and `merge` with a relative note, each run from a
  subdirectory of the project, do what they do from its top.
- [x] AC4: `koryph role`, run from a subdirectory, becomes a stand-in for the harness whose
  working directory is the checkout's top and whose exit status is the command's.
- [x] AC5: once row 2 of the order merges, the slot lock's probe and `TestRoleOrcaPage`'s
  `readFirst` assertion replace no package variable and use none of the end-to-end suite's
  fixtures, and no stats test assigns a package variable; once row 3 merges, both run in
  packages without the suite's `TestMain`.
- [x] AC6: a move's change to test files is package clauses, imports, qualifiers, the tests F4
  moves with their code and F4's two exceptions, `orcaMinimum` and the stats tests, alone, in
  row 2's move commit as in rows 3 and 4; every test passes after each row; and each row's
  measured product lines are within its stated `size:`.

### Errors and types

- [x] AC7: from row 5's commit on, and when the plan merges, no refusal or failure is raised by
  panic, no panicking form remains, and `recover` remains only where a crash is reported (a
  doctor check, a command's entry); at row 5's commit every existing test of a refusal's or a
  failure's text and exit status passes unchanged, but those F8 and F9 change.
- [x] AC8: at row 5's commit the existing tests of an approval, a merge, a release and an
  upgrade that stop part-way pass unchanged: the main branch, the tag and the flake's files
  are as before the step; when the plan merges they still pass.
- [x] AC9: for each undoing of F8, the reset, the tag's deletion and the restore, with its
  step made to fail and the undoing made to fail too, the line on standard error holds the
  first failure and then the undoing's, says the state may not be as before and not that it
  was restored, and the exit status is the first's.
- [x] AC10: with a `git` child made to fail, koryph's failure line holds the text git wrote
  on standard error, the subcommand and the exit status.
- [x] AC11: a plan whose `verify:` is not a list of commands is refused by `koryph approve`
  with today's message; one approved before that check is shown by `koryph review` and merged
  while its branch is on the main branch's tip; with the branch behind, the merge is refused
  with today's message and the main branch is unchanged.
- [x] AC12: a malformed `[instructions]` table is refused with today's message, and no `any`
  remains at the three boundaries of F10.
- [x] AC13: `doctor` has one named function for each check, `loadConfig` decodes and
  validates in separate functions, `role` composes and starts in separate functions, and
  `runJob` is one function.

### Command line

- [x] AC14: for every command in the table, `koryph help <command>` and `koryph <command> -h`
  print the same help on standard output and exit 0, outside a repository too; the help names
  the operands the command's usage line names, the environment variables it reads and its
  exit statuses.
- [x] AC15: `koryph` alone and `koryph help` list every command of the table with its
  summary and exit 0; a name that is no command exits 2 with the list on standard error; a
  word that starts with `-` before a command's first operand and is no flag of it exits 2.
- [x] AC16: one table test holds every row of F16's table, each with the outcome and the exit
  status the row states.
- [x] AC17: `koryph job t go test -run X` runs `go test -run X`; a job's line reads end of
  file from standard input, and what it writes to standard output and to standard error
  arrives in order on koryph's standard output and in the record; a hook's argument that
  starts with `-` and its standard input reach the hook unchanged.
- [x] AC18: `koryph completion bash` and `koryph completion zsh` each print a script that
  holds every command of the table and no other, taken from the table, and that completes the
  project's plan slugs after `approve`, `merge`, `rebase`, `review` and `diff` and as the optional plan
  of `role` and `brief`; outside a project it completes command names alone; another shell's
  name is refused.
- [x] AC19: one table test over the commands shows the statuses of F16: 0, doctor's 1, 2, 3,
  4, a child's status through `diff`, `remote` and `job`, an unreachable host as 3, and
  `enter` as 0.

### Progress and diagnostics

- [x] AC20: a merge that succeeds, of a branch behind the main branch with two `verify:`
  steps, prints on standard error a line for the rebase and one for each step, a step's
  showing its command; standard output holds the card and the result and no `verify:` line.
- [x] AC21: the same merge with its second step failing prints the lines up to that step,
  then the refusal with the step's line quoted, as today, and exits 3; standard output holds
  no card, and the main branch is unchanged.
- [x] AC22: `koryph remote` with a free slot prints on standard error the host's line alone,
  and with every matching slot busy the wait's line before it, each with the prefix
  `koryph remote:`; `koryph release` prints a line for its signing and one for its push;
  `koryph upgrade` prints one before `nix` runs; `koryph job` prints none, and its listing is
  as today.
- [x] AC23: with `KORYPH_DEBUG` unset or empty, standard error holds no diagnostic record;
  with `1` or any other value but `json`, one text record for each child with its program,
  arguments, directory, status and duration; with `json`, each record and each progress line
  parses as JSON with no prefix, and a refusal's line is followed by its record; the durations
  are the injected clock's.
- [x] AC24: with diagnostics on, `koryph role` writes one record for the harness it becomes,
  with its program and directory and with no exit status and no duration.
- [x] AC25: with a marker in each value koryph reads at its entry, in the path
  `PLAN_SIGNING_KEY` gives, in a `verify:` line, in a job's line and in a `[[tool]]` command, no record holds the marker,
  in text or in JSON, a child command's, a progress record and a refusal's record alike: the
  records name the plan's path and the step's number, the job and the tool; an argument
  koryph composed from none of those values is in its record, and one over 256 bytes is
  there as its length.
- [x] AC26: with diagnostics off, text and JSON, the bytes are the same for one child of each
  routing of F20: what a `verify:` line writes to each stream, what koryph reads from a
  captured `git`, and what a piped child receives.
- [x] AC27: after a command with diagnostics on, the clone and the user's settings directory
  hold no file the command does not write with them off.
- [x] AC28: with diagnostics on, a job's record and koryph's standard output hold the line's
  output and nothing else.

### Tests and rules

- [x] AC29: `go.mod` names no test library.
- [x] AC30: each case list of F25 is one table whose rows run by name.
- [x] AC31: the ordered tests of F26 are each still one ordered test, and no helper builds
  the repository of every test.
- [x] AC32: the planner's page and the review's refinement rules state F27, and the review's
  rules against bloat are unchanged.
- [x] AC33: [engine](engine.md) N8 holds the sentence, and the decision record exists and is
  in the decisions' index.
- [ ] AC34: at each plan of this spec the suite's test that the binary links no `net/http`
  passes, and `go.mod` names the same modules as before the plan.

## Out of scope

- A command-line library, and a flag that turns diagnostics on.
- Completion for other shells, and of operands other than a plan's slug.
- A log file, a log level setting, tracing, metrics and colour.
- Diagnostics records of which settings files were read.
- An assertion library, a universal fixture builder, and running test rows in parallel.
- Counting renames in a plan's size.
- Any change of a command's behaviour, message or exit status beyond those listed under
  [what changes elsewhere](#what-changes-elsewhere).
- Idiom in other projects and languages, and koryph's own linters:
  [language guides](language-guides.md).
