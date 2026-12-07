<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Stats: the state of a project in one command

**Status:** planned

Inherits: the Owner, Contributor, Agent and Project actors, P1 and N1 to N5 of
[project](project.md); the main branch (F5), the make include (UC12, F6), the network rule (F9,
N6, AC7) and the line counts (F16, F23) of [engine](engine.md); the last release (F1) and the
release check (UC4, F7) of [releases](releases.md). It changes requirements of
[engine](engine.md) and [go structure](go-structure.md);
[what changes elsewhere](#what-changes-elsewhere) lists each.

Every statement is the owner's request or decision of 2026-12-07, or an existing contract it
cites. A statement that is neither is marked `(unconfirmed)` and has its question under
[Open questions](#open-questions).

## Problem

The owner asked for "a make target for creating statistics about the repo (version, cloc, open
issues/backlog, active issues, and other relevant information as to the state of the repo)".
Today that is several commands and a count by hand, and an agent that needs the figures scrapes
each one:

| Figure                 | What gives it today                                                                                                                                 |
| ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| Version                | A project's `VERSION` file where it has one; `koryph version` describes koryph, not the project                                                     |
| Lines                  | `koryph doctor`, the review card and each merge record give the product total ([engine](engine.md) F23). Nothing gives the totals of tests and docs |
| Plans                  | `koryph status` lists each plan with its status; it counts nothing and names no branch                                                              |
| Release state          | `git tag`, `git log` and `git status` by hand; `koryph outdated` for the newest koryph ([releases](releases.md) UC4)                                |
| Branches and worktrees | `git branch` and `git worktree list`; under Orca, `orca worktree ps` ([orca](orca.md)). Neither knows which plan is done                            |
| Tracker issues         | The tracker's own command. koryph knows no tracker: a plan's `issue:` is an id it copies into a commit trailer and never looks up                   |

`cloc` counts by language. koryph already counts by what a line is for (product, tests, docs),
which is the split its size rules use, so the owner chose that split.

## Actors

| Actor       | What they want from this feature                                          |
| ----------- | ------------------------------------------------------------------------- |
| Owner       | To see where the project stands before deciding what is built or released |
| Contributor | The same, in their own clone                                              |
| Agent       | The same figures in a form it parses, in place of scraping five commands  |

```mermaid
flowchart LR
  G[the clone, through git:<br/>tracked files, plans on main,<br/>tags, branches, worktrees] --> S[koryph stats]
  T[koryph.toml on main:<br/>refinement globs and ceiling] --> S
  K[koryph's repository:<br/>its release tags, Q2] -.-> S
  I[the project's tracker,<br/>planned, Q1] -.-> S
  S --> X[aligned text, for people]
  S -->|--json| J[one JSON object, for agents]
  M[make stats] --> S
```

## Use cases

### UC1 See the state of a project

- **Actor:** owner or contributor.
- **Goal:** one screen gives the version, the lines, the plans, the release state, the branches
  and worktrees and, where a tracker is configured, the issues.
- **Preconditions:** a clone with a main branch ([engine](engine.md) F5).
- **Criteria:** AC1, AC2, AC4 to AC10.
- **Main flow:**
  1. The person runs `koryph stats`.
  2. koryph reads the clone through git and prints each group of figures as aligned text (F4
     to F9).
  3. It exits 0, having changed nothing (F1).
- **Extensions:**
  - 1a. There is no clone or no main branch: refused, as every command that reads
    `koryph.toml` is.
  - 2a. One figure cannot be read: its line says why, every other figure is printed, and the
    exit status is still 0. (unconfirmed, Q7)
  - 2b. The product total is over `refinement.ceiling`: its line warns, as
    [engine](engine.md) F23 says; with no ceiling the total stands alone.
  - 2c. The project has no release tag: the line says so, and the commits counted are all of
    the main branch's. (unconfirmed, Q7)
  - 2d. The clone has no `origin`, or no copy of origin's main branch: the line says so.
  - 2e. A plan's status is none of `draft`, `approved` and `done`: it is counted as `other`
    and named. (unconfirmed, Q7)
  - 2f. A branch `plan/<slug>` has no plan on the main branch: it is listed as such.
    (unconfirmed, Q7)
  - 2g. No tracker is configured: the line says so (F9).
  - 2h. koryph's repository cannot be reached: Q2.

### UC2 Read the state as an agent

- **Actor:** agent.
- **Goal:** the agent holds every figure of UC1 without parsing text meant for people.
- **Preconditions:** as UC1.
- **Criteria:** AC3.
- **Main flow:**
  1. The agent runs `koryph stats --json`.
  2. koryph prints one JSON object that holds every figure of UC1, and nothing else on
     standard output.
- **Extensions:**
  - 2a. A figure cannot be read: it is present with the reason, never left out, so an agent
    tells "none" from "unknown". (unconfirmed, Q7)
  - The refusals and the exit statuses are UC1's.

### UC3 Run it from make

- **Actor:** contributor.
- **Goal:** the figures sit beside the project's other targets, as the owner asked.
- **Preconditions:** the project's `Makefile` includes `.koryph/koryph.mk`
  ([engine](engine.md) UC12).
- **Criteria:** AC11.
- **Main flow:**
  1. `make stats` runs `koryph stats`.
- **Extensions:**
  - An agent runs it: allowed. It changes nothing, so the harness baseline denies nothing.

## Functional requirements

### The command

- **F1 Reads, never writes** (UC1 to UC3; AC1). `koryph stats` works in every project
  (P1) and changes nothing: no file, ref or setting of the clone, nothing on a remote and
  nothing in a tracker. It fetches nothing.
- **F2 Text for people** (UC1; AC2). Without a flag the figures are aligned text, one group
  for each of F4 to F9.
- **F3 JSON for agents** (UC2; AC3). With `--json` the same figures are one JSON object. The
  command's help owns the names ([go structure](go-structure.md) F14).

### The figures

- **F4 Version** (UC1; AC4). Always shown: the project's version and the koryph that runs.
  The project's version is its `VERSION` file on the main branch, else its last release.
  (unconfirmed, Q5)
- **F5 Lines** (UC1; AC5). koryph's own split, not `cloc`'s: the product, test and doc
  lines the tracked files hold, each path classified as [engine](engine.md) F16 and F23
  classify it (the `[refinement]` globs of `koryph.toml`, its `uncounted` list, `plans/` left
  out). The product total is shown against `refinement.ceiling` and is the number
  `koryph doctor`, the review card and the merge record give for the same commit. The
  commit counted is the one checked out, as `koryph doctor` counts. (unconfirmed, Q6)
- **F6 Plans** (UC1; AC6). The count of plans by status (`draft`, `approved`, `done`) as
  `koryph status` reads them on the main branch, and each approved plan by name with
  whether its branch `plan/<slug>` exists.
- **F7 Release state** (UC1; AC7, AC8). The last release tag
  ([releases](releases.md) F1), the commits on the main branch since it, whether the main
  branch equals origin's (Q3), and the newest koryph release with whether it is newer than
  the koryph that runs, as `koryph outdated` gives them ([releases](releases.md) UC4; Q2).
- **F8 Branches and worktrees** (UC1; AC9). The open plan branches and the worktrees that
  hold them, and the merged ones not yet deleted. A plan branch is merged when its plan is
  `done` on the main branch: `koryph merge` leaves such a branch when a worktree has it
  checked out or it has moved ([workflow](../assets/docs/workflow.md)). (unconfirmed, Q4)
- **F9 Tracker issues** (UC1; AC10). **Status:** planned, until Q1 is answered. Where a
  tracker is configured: the open backlog and the issues in progress, each by priority.
  Where none is: the line says so. How koryph learns a project's tracker is Q1; koryph
  names no tracker of its own (P1).
- **F10 Make target** (UC3; AC11). The make include gains `stats`, a one-line call to
  `koryph stats` ([engine](engine.md) F6).

## Non-functional requirements

Beyond those of [project](project.md).

| Id  | Category | Requirement                                                                                                                                              | Observed by             | Gate |
| --- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------- | ---- |
| N1  | Security | The binary holds no network client ([engine](engine.md) N6 stands); `koryph stats` reaches another machine only as Q2 and Q3 are answered, through `git` | [engine](engine.md) AC7 | no   |

## What changes elsewhere

- [engine](engine.md) F6 and AC20: the include has a `stats` target.
- [engine](engine.md) F9 and AC7, and the last line of [releases](releases.md) Out of scope:
  only if Q2 or Q3 lets `koryph stats` ask another machine; it then joins the commands
  that do.
- [go structure](go-structure.md) F16: `stats` takes one flag, `--json`, and ignores
  operands as `status` does. (unconfirmed, Q7)
- [install](../docs/user/install.md): the target table gains `stats`.

## Order of building

Each row is one plan, usable when it merges and drafted after the one before it merges. Sizes
are rough targets in added product lines and include the returned errors, the help entry and
the package structure [go structure](go-structure.md) asks of new code. Measured for
comparison: `koryph outdated` is 92 lines, the review card with the line counts 190, and
`koryph doctor` 357.

```mermaid
flowchart LR
  A[1 the command:<br/>version, lines, plans] --> B[2 release state from the clone,<br/>branches and worktrees]
  B --> C[3 the newest koryph release,<br/>after Q2]
  B --> D[4 tracker issues,<br/>after Q1]
```

| #   | Plan                                                                                                                    | `size:`                        |
| --- | ----------------------------------------------------------------------------------------------------------------------- | ------------------------------ |
| 1   | The command, its text and `--json`, the make target and the user page, with version, lines and plans (F1 to F6, F10)    | 200 to 260                     |
| 2   | The last release, the commits since it, the main branch against origin's, branches and worktrees (F7, F8); needs Q3, Q4 | 130 to 180                     |
| 3   | The newest koryph release (F7), with the edits to engine F9 and AC7; needs Q2                                           | 30 to 60                       |
| 4   | Tracker issues (F9); drafted only when Q1 is answered                                                                   | 110 to 180 under Q1's option A |

## Acceptance criteria

- [ ] AC1: after `koryph stats`, with and without `--json`, `git status`, every ref and every
  worktree of the clone are as before.
- [ ] AC2: `koryph stats` prints one group for each figure built, its labels aligned, and
  exits 0.
- [ ] AC3: `koryph stats --json` prints one JSON object and nothing else on standard output,
  and it holds every figure the text shows, with the same values.
- [ ] AC4: the version line gives the project's version and the running koryph's; a project
  with no `VERSION` file and no release tag is said to have none.
- [ ] AC5: the product total equals `koryph doctor`'s for the same commit; a file matching a
  `tests` glob counts as tests, a `docs` glob as docs, an `uncounted` glob and `plans/` as
  nothing, and an untracked file as nothing; over the ceiling the line warns and the exit
  status is 0.
- [ ] AC6: the plan counts equal the lines of `koryph status` by status, and each approved plan
  is listed with or without its branch, as the clone holds it.
- [ ] AC7: the last release tag and the count of commits since it are those of the main
  branch; with no release tag the line says so.
- [ ] AC8: the main branch is reported equal to origin's, ahead, behind or unknown as Q3
  decides, and the newest koryph release as Q2 decides.
- [ ] AC9: a branch of a plan that is not `done` is listed as open, with its worktree when one
  holds it; a branch of a plan that is `done` is listed as merged and not deleted.
- [ ] AC10: with no tracker configured the tracker line says so. **Status:** planned: the
  figures, when Q1 is answered.
- [ ] AC11: in a project whose `Makefile` includes `.koryph/koryph.mk`, `make stats` prints
  what `koryph stats` prints.

## Open questions

- **Q1 How does koryph learn a project's tracker?** No contract exists: the engine holds no
  tracker setting, and [architecture](../docs/dev/architecture.md) says a project's tracker is
  a fact the project owns. Options:

  - A. `koryph.toml` names a command, as a `[[tool]]` entry does
    ([engine](engine.md) F24); koryph runs it and reads counts by state and priority in a
    form koryph defines. The project writes the line for its tracker. koryph stays generic;
    the cost is one new key and one output form.
  - B. `koryph.toml` names a tracker koryph knows, and koryph runs that tracker's command.
    No line for the project to write; koryph carries code for each tracker and breaks when
    one changes.
  - C. Tracker figures stay planned, and `koryph stats` ships without them.

  Suggested default: A, built last (plan 4); until then C. Also to confirm under A or B:
  "backlog" is every open issue not in progress, "active" is in progress, and priorities are
  shown as the tracker names them.

- **Q2 May `koryph stats` use the network for the newest koryph release?** `koryph outdated`
  asks koryph's repository through `git`; [engine](engine.md) F9 lists the only commands that
  may, and [releases](releases.md) rules out checking without being asked. Options: `stats`
  always asks and joins F9's list; it asks only with a flag; it never asks and names
  `koryph outdated`. Suggested default: it always asks, since the owner asked for the figure,
  and an unreachable repository is said in that line and refuses nothing, where
  `koryph outdated` refuses.

- **Q3 Is "main equals origin's" read from the clone or asked of origin?** The clone's copy of
  origin's branch needs no network and may be stale; asking origin (`git ls-remote`, as
  `koryph release` does) is exact and is one more network call under F9. F1 rules out a
  fetch. Suggested default: the clone's copy, with the line saying it is as last fetched.

- **Q4 What counts as merged and not yet deleted?** Suggested default: a branch `plan/<slug>`
  whose plan is `done` on the main branch, with any worktree that holds it. git cannot tell:
  the main branch holds rebased copies, so git calls such a branch unmerged. Branches that are
  not `plan/*`, and worktrees on them, are left out.

- **Q5 Which version is "the version"?** Suggested default: both, on one line: the project's
  (`VERSION` on the main branch, else the last release tag, else none) and the running
  koryph's. In koryph's own repository the two differ today.

- **Q6 Which commit are the lines counted at?** Suggested default: the commit checked out, as
  `koryph doctor` counts, with the line naming it; the alternative is always the main branch,
  where the plans are read.

- **Q7 The edge cases marked unconfirmed.** Suggested default: as written: an unreadable figure
  says why and exits 0 (UC1 2a, UC2 2a); no release tag (2c); a status of `other` (2e); a plan
  branch with no plan (2f); `--json` as the only flag, with no `make stats` variable for it.

- **Q8 Does any target gate?** Suggested default: none.

- **Q9 Before or between the moves of [go structure](go-structure.md)?** A move is built only
  when no other plan is open, so a stats plan and a move never overlap. Suggested default:
  each stats plan is drafted against the layout the main branch then holds, in whichever gap
  the owner picks.

## Out of scope

- Counting by language, and `cloc` itself.
- History and trends: the figures are of the moment and nothing is stored.
- Figures of the remote's platform (pull requests, CI runs, its issues other than through
  Q1): koryph asks the platform nothing ([engine](engine.md) F21).
- Branches on a remote; only the clone's are read.
- Writing to a tracker, or looking up a plan's `issue:`.
