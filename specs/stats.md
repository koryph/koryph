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
cites.

## Problem

The owner asked for "a make target for creating statistics about the repo (version, cloc, open
issues/backlog, active issues, and other relevant information as to the state of the repo)".
Today that is several commands and a count by hand, and an agent that needs the figures scrapes
each one. Tracker issues are [out of scope](#out-of-scope).

| Figure                 | What gives it today                                                                                                                                 |
| ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| Version                | A project's `VERSION` file where it has one; `koryph version` describes koryph, not the project                                                     |
| Lines                  | `koryph doctor`, the review card and each merge record give the product total ([engine](engine.md) F23). Nothing gives the totals of tests and docs |
| Plans                  | `koryph status` lists each plan with its status; it counts nothing and names no branch                                                              |
| Release state          | `git tag`, `git log` and `git status` by hand; `koryph outdated` for the newest koryph ([releases](releases.md) UC4)                                |
| Branches and worktrees | `git branch` and `git worktree list`; under Orca, `orca worktree ps` ([orca](orca.md)). Neither knows which plan is done                            |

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
  G[the clone, through git:<br/>tracked files, plans on main, tags,<br/>branches, worktrees, its copy of origin's main] --> S[koryph stats]
  T[koryph.toml on main:<br/>refinement globs and ceiling] --> S
  K[koryph's repository, through git:<br/>its release tags] --> S
  S --> X[aligned text, for people]
  S -->|--json| J[one JSON object, for agents]
  M[make stats] --> S
```

## Use cases

### UC1 See the state of a project

- **Actor:** owner or contributor.
- **Goal:** one screen gives the version, the lines, the plans, the release state and the
  branches and worktrees.
- **Preconditions:** a clone with a main branch ([engine](engine.md) F5).
- **Criteria:** AC1, AC2, AC4 to AC10.
- **Main flow:**
  1. The person runs `koryph stats`.
  2. koryph reads the clone through git, asks koryph's repository for its release tags, and
     prints each group of figures as aligned text (F4 to F8).
  3. It exits 0, having changed nothing (F1).
- **Extensions:**
  - 1a. There is no clone or no main branch: refused, as every command that reads
    `koryph.toml` is.
  - 2a. One figure cannot be read: its line says why, every other figure is printed, and the
    exit status is still 0.
  - 2b. The product total is over `refinement.ceiling`: its line warns, as
    [engine](engine.md) F23 says; with no ceiling the total stands alone.
  - 2c. The project has no release tag: the line says so, and the commits counted are all of
    the main branch's.
  - 2d. The clone has no `origin`, or no copy of origin's main branch: the line says so.
  - 2e. A plan's status is none of `draft`, `approved` and `done`: it is counted as `other`
    and named.
  - 2f. A branch `plan/<slug>` has no plan on the main branch: it is listed as such.
  - 2g. koryph's repository cannot be reached: that line says so, as 2a, and nothing is
    refused.

### UC2 Read the state as an agent

- **Actor:** agent.
- **Goal:** the agent holds every figure of UC1 without parsing text meant for people.
- **Preconditions:** as UC1.
- **Criteria:** AC3, AC9.
- **Main flow:**
  1. The agent runs `koryph stats --json`.
  2. koryph prints one JSON object that holds every figure of UC1, and nothing else on
     standard output.
- **Extensions:**
  - 2a. A figure cannot be read: it is present with the reason, never left out, so an agent
    tells "none" from "unknown".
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
  (P1) and changes nothing: no file, ref or setting of the clone and nothing on a remote. It
  fetches nothing.
- **F2 Text for people** (UC1; AC2). Without a flag the figures are aligned text, one group
  for each of F4 to F8.
- **F3 JSON for agents** (UC2; AC3). With `--json`, its only flag, the same figures are one
  JSON object. The command's help owns the names ([go structure](go-structure.md) F14).

### The figures

- **F4 Version** (UC1; AC4). Always shown, on one line: the project's version and the
  running koryph's. The project's is its `VERSION` file on the main branch, else its last
  release tag, else none.
- **F5 Lines** (UC1; AC5). koryph's own split, not `cloc`'s: the product, test and doc
  lines the tracked files hold, each path classified as [engine](engine.md) F16 and F23
  classify it (the `[refinement]` globs of `koryph.toml`, its `uncounted` list, `plans/` left
  out). The product total is shown against `refinement.ceiling` and is the number
  `koryph doctor`, the review card and the merge record give for the same commit. The
  commit counted is the one checked out, as `koryph doctor` counts, and the line names it.
- **F6 Plans** (UC1; AC6). The count of plans by status (`draft`, `approved`, `done`) as
  `koryph status` reads them on the main branch, and each approved plan by name with
  whether its branch `plan/<slug>` exists.
- **F7 Release state** (UC1; AC7 to AC9).
  - The last release tag ([releases](releases.md) F1) and the commits on the main branch
    since it.
  - Whether the main branch equals origin's, read from the clone's copy of origin's branch
    without the network; the line says it is as last fetched.
  - The newest koryph release and whether it is newer than the koryph that runs, as
    `koryph outdated` gives them ([releases](releases.md) UC4, F7). `koryph stats` always
    asks koryph's repository, through `git`; where `koryph outdated` refuses because the
    repository cannot be reached, `koryph stats` says so on that line and refuses nothing.
- **F8 Branches and worktrees** (UC1; AC10). The open plan branches and the worktrees that
  hold them, and the merged ones not yet deleted. A plan branch is merged when its plan is
  `done` on the main branch; git cannot tell, because the main branch holds rebased copies.
  `koryph merge` leaves such a branch when a worktree has it checked out or it has moved
  ([workflow](../assets/docs/workflow.md)). Branches that are not `plan/*`, and worktrees on
  them, are left out.
- **F9 Make target** (UC3; AC11). The make include gains `stats`, a one-line call to
  `koryph stats` with no variable ([engine](engine.md) F6).

## Non-functional requirements

Beyond those of [project](project.md). The owner marked no gate.

| Id  | Category | Requirement                                                                                                                                      | Observed by             | Gate |
| --- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------- | ---- |
| N1  | Security | The binary holds no network client ([engine](engine.md) N6 stands); `koryph stats` reaches one other machine, koryph's repository, through `git` | [engine](engine.md) AC7 | no   |

## What changes elsewhere

- [engine](engine.md) F9 and AC7: `koryph stats` joins the commands that run `git` against
  another machine.
- [releases](releases.md) F7: `koryph stats` learns koryph's releases as `koryph outdated`
  does. Its Out of scope stands: a person who runs `koryph stats` has asked.
- [engine](engine.md) F6 and AC20: the include has a `stats` target.
- [go structure](go-structure.md) F16: `stats` takes one flag, `--json`, and ignores
  operands as `status` does.
- [install](../docs/user/install.md): the target table gains `stats`.

## Order of building

Each row is one plan, usable when it merges and drafted after the one before it merges,
against the layout the main branch then holds: a move of [go structure](go-structure.md) is
built only when no other plan is open, so each stats plan goes in a gap the owner picks. Sizes
are rough targets in added product lines and include the returned errors, the help entry and
the package structure go structure asks of new code. Measured for comparison:
`koryph doctor` is 357 lines, the review card with the line counts 190 and `koryph outdated`
92 lines.

```mermaid
flowchart LR
  A[1 the command:<br/>version, lines, plans] --> B[2 release state from the clone,<br/>branches and worktrees]
  B --> C[3 the newest koryph release]
```

| #   | Plan                                                                                                                | `size:`    |
| --- | ------------------------------------------------------------------------------------------------------------------- | ---------- |
| 1   | The command, its text and `--json`, the make target and the user page, with version, lines and plans (F1 to F6, F9) | 200 to 260 |
| 2   | The last release, the commits since it, the main branch against origin's, branches and worktrees (F7 in part, F8)   | 130 to 180 |
| 3   | The newest koryph release (the rest of F7), with the edits to engine F9 and AC7                                     | 30 to 60   |

## Acceptance criteria

- [ ] AC1: after `koryph stats`, with and without `--json`, `git status`, every ref and every
  worktree of the clone are as before.
- [ ] AC2: `koryph stats` prints one group for each figure built, its labels aligned, and
  exits 0.
- [ ] AC3: `koryph stats --json` prints one JSON object and nothing else on standard output,
  and it holds every figure the text shows, with the same values.
- [ ] AC4: the version line gives the project's version and the running koryph's: the
  `VERSION` file on the main branch, without one the last release tag, and without either
  none.
- [ ] AC5: the product total equals `koryph doctor`'s for the same commit, and the line names
  the commit; a file matching a `tests` glob counts as tests, a `docs` glob as docs, an
  `uncounted` glob and `plans/` as nothing, and an untracked file as nothing; over the ceiling
  the line warns and the exit status is 0.
- [ ] AC6: the plan counts equal the lines of `koryph status` by status, a status that is none
  of the three is counted as `other` and named, and each approved plan is listed with or
  without its branch, as the clone holds it.
- [ ] AC7: the last release tag and the count of commits since it are those of the main
  branch; with no release tag the line says so and counts every commit of the main branch.
- [ ] AC8: the main branch is reported equal to the clone's copy of origin's or not, as last
  fetched, with no `git` run against another machine for it; with no `origin` or no copy the
  line says so.
- [ ] AC9: the newest koryph release and whether it is newer are `koryph outdated`'s; with
  koryph's repository unreachable that line says so, in the text and in the JSON object, every
  other figure is given and the exit status is 0.
- [ ] AC10: a branch of a plan that is not `done` is listed as open, with its worktree when one
  holds it; a branch of a plan that is `done` as merged and not deleted; a `plan/*` branch
  with no plan as such; a branch that is not `plan/*` not at all.
- [ ] AC11: in a project whose `Makefile` includes `.koryph/koryph.mk`, `make stats` prints
  what `koryph stats` prints.

## Out of scope

- Tracker issues, the open backlog and the issues in progress: koryph has no contract for a
  project's tracker, and the tracker's own command gives them.
- Counting by language, and `cloc` itself.
- History and trends: the figures are of the moment and nothing is stored.
- Figures of the remote's platform, such as pull requests and CI runs: koryph asks the
  platform nothing ([engine](engine.md) F21).
- Branches on a remote; only the clone's are read.
