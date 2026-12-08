<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Stats: the state of a project in one command

Inherits: the Owner, Contributor, Agent and Project actors, P1 and N1 to N5 of
[project](project.md); the main branch (F5), the make include (UC12, F6), the network rule (F9,
N6, AC7) and the line counts (F16, F23) of [engine](engine.md); the last release that is not
a pre-release, from which `koryph release next` counts (F1), and the release check (UC4, F7)
of [releases](releases.md). It changes requirements of
[engine](engine.md) and [go structure](go-structure.md);
[what changes elsewhere](#what-changes-elsewhere) lists each.

Every statement is the owner's request or decision of 2026-12-07, or an existing contract it
cites.

AC34, the sentence of F8 on a plan that does not parse, and AC12 for a plan whose front matter closes on its last line with no newline are **Status:** planned.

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
- **Criteria:** AC1, AC2, AC5 to AC28, AC30, AC32, AC33.
- **Main flow:**
  1. The person runs `koryph stats`.
  2. koryph reads the clone through git, asks koryph's repository for its release tags, and
     prints each group of figures as aligned text (F4 to F8).
  3. It exits 0, having changed nothing (F1).
- **Extensions:**
  - 1a. Outside a clone, or in one with no main branch: refused, in the form of N5.
  - 1b. A flag `koryph stats` does not have: a usage error (F3).
  - 2a. One figure cannot be read: its line says why, every other figure is printed, and the
    exit status is still 0.
  - 2b. The product total is over `refinement.ceiling`: its line warns, as
    [engine](engine.md) F23 says; with no ceiling the total stands alone.
  - 2c. No stable release tag is merged into the main branch, because the project has no
    release tag, only pre-releases, or only tags outside the main branch: the line says so,
    and the commits counted are all of the main branch's.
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
- **Criteria:** AC3, AC4, AC20, AC21, AC23, AC29.
- **Main flow:**
  1. The agent runs `koryph stats --json`.
  2. koryph prints one JSON object that holds every figure of UC1, and nothing else on
     standard output.
- **Extensions:**
  - 2a. A figure cannot be read: it is present with the reason, never left out, so an agent
    tells "none" from "unknown".
  - The refusal, the usage error and the exit statuses are UC1's.

### UC3 Run it from make

- **Actor:** contributor.
- **Goal:** the figures sit beside the project's other targets, as the owner asked.
- **Preconditions:** the project's `Makefile` includes `.koryph/koryph.mk`
  ([engine](engine.md) UC12).
- **Criteria:** AC31.
- **Main flow:**
  1. `make stats` runs `koryph stats`.
- **Extensions:**
  - An agent runs it: allowed. It changes nothing, so the harness baseline denies nothing.

## Functional requirements

### The command

- **F1 Reads, never writes** (UC1 to UC3; AC1). `koryph stats` works in every project
  (P1) and changes nothing: no file, ref or setting of the clone and nothing on a remote. It
  fetches nothing.
- **F2 Text for people** (UC1; AC2, AC28, AC30). Without a flag the figures are aligned text, one
  group for each of F4 to F8.
- **F3 JSON for agents** (UC2; AC3, AC4, AC29). With `--json` the same figures are one JSON
  object. It is the command's one flag of its own, beside the help flag every command has
  ([go structure](go-structure.md) F13). As go structure F16 says for every command, a word
  that starts with `-`, stands before the first operand and is no flag of the command is a
  usage error, exit status 2. The command's help owns the names (go structure F14).

### The figures

- **F4 Version** (UC1; AC5). Always shown, on one line: the project's version and the
  running koryph's. The project's is its `VERSION` file on the main branch, else its last
  release tag (F7), else none.
- **F5 Lines** (UC1; AC6 to AC11). koryph's own split, not `cloc`'s: the product, test and
  doc lines the tracked files hold, each path classified as [engine](engine.md) F16 and F23
  classify it (the `[refinement]` globs of `koryph.toml` on the main branch, its `uncounted`
  list, `plans/` left out).
  - The commit counted is the one checked out, as `koryph doctor` counts, and the line names
    it.
  - The product total is shown against `refinement.ceiling`.
  - Two counts of one commit agree when they classify alike, by the same `tests`, `docs`
    and `uncounted` globs; `refinement.ceiling` changes no count. `koryph stats` and
    `koryph doctor` both classify by `koryph.toml` on the main branch as it is, so their
    product totals agree. A merge record's `Total:` was classified by what the main branch
    held when that merge began, and agrees while those globs are unchanged.
- **F6 Plans** (UC1; AC12 to AC14). The count of plans by status (`draft`, `approved`,
  `done`) as `koryph status` reads them on the main branch, and each approved plan by name
  with whether its branch `plan/<slug>` exists.
- **F7 Release state** (UC1, UC2; AC15 to AC23, AC32, AC33).
  - The project's last release tag and the commits on the main branch since it. The last
    release is the newest stable release tag, `v<MAJOR.MINOR.PATCH>` with no pre-release
    part, merged into the main branch. The rule is `koryph release next`'s
    ([releases](releases.md) F1), which counts from the last release that is not a
    pre-release among the tags merged into the commit it runs at.
  - Whether the main branch equals origin's, read from the clone's copy of origin's branch
    without the network; the line says it is as last fetched.
  - The newest koryph release and whether it is newer than the koryph that runs, as
    `koryph outdated` gives them ([releases](releases.md) UC4, F7). `koryph stats` asks
    koryph's repository at every run, through `git`, and keeps no answer; where
    `koryph outdated` refuses because the repository cannot be reached, `koryph stats` says so
    on that line and refuses nothing.
- **F8 Branches and worktrees** (UC1; AC24 to AC27, AC34). The open plan branches and the worktrees that
  hold them, and the merged ones not yet deleted. A plan branch is merged when its plan is
  `done` on the main branch. `koryph merge` leaves such a branch when a worktree has it
  checked out or it has moved ([workflow](../assets/docs/workflow.md)). Branches that are
  not `plan/*`, and worktrees on them, are left out. With a plan on the main branch whose
  front matter does not parse, every branch is still listed; that plan's own branch is listed
  as unknown, with the reason the plans figure gives.
- **F9 Make target** (UC3; AC31). The make include gains `stats`, a one-line call to
  `koryph stats` with no variable ([engine](engine.md) F6).

## Non-functional requirements

Beyond those of [project](project.md). The owner marked no gate.

| Id  | Category | Requirement                                                                                                                                      | Observed by             | Gate |
| --- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------- | ---- |
| N1  | Security | The binary holds no network client ([engine](engine.md) N6 stands); `koryph stats` reaches one other machine, koryph's repository, through `git` | [engine](engine.md) AC7 | no   |

## What changes elsewhere

Each is edited by the plan that exposes the command, row 3 of the
[order](#order-of-building), and by no earlier one.

- [engine](engine.md) F9 and AC7: `koryph stats` joins the commands that run `git` against
  another machine. N6 stands.
- [releases](releases.md) F7: `koryph stats` learns koryph's releases as `koryph outdated`
  does. Its Out of scope stands: a person who runs `koryph stats` has asked.
- [engine](engine.md) F6 and AC20: the include has a `stats` target.
- [go structure](go-structure.md) F16: `stats` takes one flag, `--json`, and ignores
  operands as `status` does.
- [install](../docs/user/install.md): the target table gains `stats`.

## Order of building

`koryph stats` and `make stats` exist only once every figure of F4 to F8 works, the newest
koryph release included. Rows 1 and 2 therefore add no command, no target and no network
call: their code is reached by their tests alone until row 3 exposes it. Each row is one plan,
drafted after the one before it merges, against the layout the main branch then holds: a move
of [go structure](go-structure.md) is built only when no other plan is open, so each stats
plan goes in a gap the owner picks.

```mermaid
flowchart LR
  A[1 version, lines, plans:<br/>collected, no command] --> B[2 release state from the clone,<br/>branches and worktrees:<br/>collected, no command]
  B --> C[3 the newest koryph release,<br/>the command, text and JSON,<br/>the make target, the spec edits]
```

Sizes are rough targets in added product lines, by part. Shared contract is what existing
code gives up so that `stats` reuses it; figures is reading each one into a value; wiring is
the command, its flag and the target; output is the text and the JSON; errors is a figure's
reason, the refusal and the usage error.

| #   | Plan                                                                                                                                                               | Shared contract                                                                                   | Figures | Wiring | Output | Errors | `size:`    |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------- | ------- | ------ | ------ | ------ | ---------- |
| 1   | Version, lines and plans as one value with its JSON names, tested, with no command (F4 to F6)                                                                      | 25: test and doc totals beside the product total; the plans as values                             | 85      | 0      | 0      | 25     | 120 to 150 |
| 2   | The last release, the commits since it, the main branch against origin's, branches and worktrees, with no command (F7 in part, F8)                                 | 15: the release tags merged into the main branch, read once for `stats` and `koryph release next` | 80      | 0      | 0      | 15     | 100 to 130 |
| 3   | The newest koryph release, then the command, `--json`, the make target and the user page, with every edit of What changes elsewhere (F1 to F3, the rest of F7, F9) | 20: the release check gives "unreachable" back where `stats` asks                                 | 10      | 25     | 75     | 20     | 140 to 170 |

Measured from the plans that added comparable code, as product lines their merge records
give, or `git log --numstat` between a plan's approval and its done commit where the record
has none:

| Plan                           | Comparable to                                             | Its `size:` | Product lines added |
| ------------------------------ | --------------------------------------------------------- | ----------- | ------------------- |
| `0082-outdated`                | Row 3's lookup and wiring: one check, a command, a target | 45          | 67                  |
| `0045-engine-doctor`           | Row 3's output: a line for each check, text alone         | 280         | 208                 |
| `0041-engine-review`           | Row 1: the card and the line count                        | 230         | 125                 |
| `0072-product-ceiling-warning` | Row 1's shared contract: the total, in three places       | 20          | 41                  |
| `0087-release-next`            | Row 2: release tags and the commits since one             | 100         | 141                 |

The two oldest landed under their `size:` and the three newest at 1.4 to 2.1 times it; each
row's range allows for the second.

## Acceptance criteria

- [x] AC1: after `koryph stats`, with and without `--json`, `git status`, every ref and every
  worktree of the clone are as before.
- [x] AC2: `koryph stats` prints one group for each of F4 to F8, its labels aligned, and
  exits 0.
- [x] AC3: `koryph stats --json` prints one JSON object and nothing else on standard output,
  and it holds every figure the text shows, with the same values.
- [x] AC4: `koryph stats` with a word that starts with `-`, stands before the first operand
  and is neither `--json` nor the help flag exits 2 and prints no figure.
- [x] AC5: the version line gives the running koryph's version and the project's, which is
  the first of: the `VERSION` file on the main branch, the last release tag as F7 defines it,
  none.
- [x] AC6: for one commit, the product total equals `koryph doctor`'s.
- [x] AC7: at a plan's done commit, with the `tests`, `docs` and `uncounted` globs the main
  branch held when that merge began, the product total equals the record's `Total:`, whatever
  the ceiling.
- [x] AC8: a file matching a `tests` glob counts as tests, a `docs` glob as docs, an
  `uncounted` glob and `plans/` as nothing, and an untracked file as nothing.
- [x] AC9: the lines name the commit counted, which is the one checked out.
- [x] AC10: over `refinement.ceiling` the product line warns and the exit status is 0.
- [x] AC11: with no ceiling the product total stands alone.
- [ ] AC12: the plan counts equal the lines of `koryph status` by status.
- [x] AC13: a plan whose status is none of the three is counted as `other` and named.
- [x] AC14: each approved plan is listed with or without its branch, as the clone holds it.
- [x] AC15: the last release tag is the newest stable release tag merged into the main
  branch, and the commits counted are the main branch's since it.
- [x] AC16: with no stable release tag merged into the main branch, whether the project has
  no release tag, only pre-releases or only tags outside the main branch, the line says so
  and counts every commit of the main branch.
- [x] AC17: the main branch is reported equal to the clone's copy of origin's or not, as last
  fetched, with no `git` run against another machine for it.
- [x] AC18: with no `origin`, or no copy of origin's main branch, that line says so.
- [x] AC19: with koryph's repository a local git repository, the text gives its newest
  release and whether it is newer, as `koryph outdated` does for the same repository.
- [x] AC20: the same, in the JSON object.
- [x] AC21: a stable release tagged in that repository between two runs is the newest in the
  second, in the text and in the JSON object.
- [x] AC22: with koryph's repository unreachable, the text says so on that line, every other
  figure is given and the exit status is 0.
- [x] AC23: the same, in the JSON object: the figure is present with the reason.
- [x] AC24: a branch of a plan that is not `done` is listed as open, with its worktree when one
  holds it.
- [x] AC25: a branch of a plan that is `done` is listed as merged and not deleted, with its
  worktree when one holds it.
- [x] AC26: a `plan/*` branch with no plan on the main branch is listed as such.
- [x] AC27: a branch that is not `plan/*`, and a worktree on it, are not listed.
- [ ] AC34: with a plan on the main branch whose front matter does not parse, every other plan
  branch is listed by its state, and that plan's branch is listed as unknown with the reason.
- [x] AC28: with a plan on the main branch whose front matter does not parse, the plans group
  gives the reason in the text, every other figure is given and the exit status is 0.
- [x] AC29: the same, in the JSON object: the figure is present with the reason.
- [x] AC30: outside a clone, or in one with no main branch, `koryph stats` is refused and
  prints no figure.
- [x] AC31: in a project whose `Makefile` includes `.koryph/koryph.mk`, `make stats` prints
  what `koryph stats` prints.
- [x] AC32: a pre-release tag newer than the last stable one is not the last release.
- [x] AC33: a stable release tag not merged into the main branch is not the last release.

## Out of scope

- Tracker issues, the open backlog and the issues in progress: koryph has no contract for a
  project's tracker, and the tracker's own command gives them.
- Counting by language, and `cloc` itself.
- History and trends: the figures are of the moment and nothing is stored.
- Figures of the remote's platform, such as pull requests and CI runs: koryph asks the
  platform nothing ([engine](engine.md) F21).
- Branches on a remote; only the clone's are read.
