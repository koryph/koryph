---
issue: none
spec: specs/stats.md
status: approved
size: 136
files:
  - internal/engine/stats.go
  - internal/engine/stats_test.go
  - internal/engine/review.go
  - internal/engine/doctor.go
  - internal/engine/plan.go
  - internal/engine/approve.go
verify:
  - make lint
  - go test -list '^TestStats$' ./internal/engine | grep -qx TestStats
  - go test -count=1 -run '^TestStats$' ./internal/engine
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0108: the version, lines and plans of a project as one value

Row 1 of the stats [order of building](../specs/stats.md#order-of-building): the figures of
F4 to F6 read into one value whose JSON names are the contract `koryph stats --json` will
print, with a figure that cannot be read holding its reason (UC1 2a, 2b, 2e; UC2 2a). No
command, make target or network call: the value is reached by `TestStats` alone until row 3
exposes it.

```mermaid
flowchart LR
  T[koryph.toml on main:<br/>loadConfig] --> L[lines: total at HEAD]
  V[VERSION on main: onMain] --> S[collectStats]
  B[Stamp: the running koryph] --> S
  L --> S
  P[plans on main: planSlugs,<br/>planOnMain strict] --> S
  R[refs/heads/plan/slug] --> S
  S --> X[stats: version, lines, plans]
  X -->|row 3| C[koryph stats, --json]
  X --> TS[TestStats, in process]
```

## Steps

1. **Test and doc totals** (F5; shared contract). In `review.go`, `total(c config, tip string)`
   returns the whole `count` of `lines(c, empty, tip)` in place of its `product`. Its two
   callers take `.product`: `doctor`'s `size` check (`doctor.go`) and `card` (`review.go`), so
   the doctor line, the card and the merge record's `Total:` are unchanged.

2. **The plans as values** (F6; shared contract). `plan.go` gains `planSlugs() []string`: the
   slugs of `plans/*.md` on main in `git ls-tree` order, `README` left out, as `status()` reads
   them today. `status()` in `approve.go` prints from it, its output unchanged.

3. **A strict read** (UC1 2a; AC28, AC29). `readPlan`'s body moves into
   `planOnMain(slug string, strict bool) plan` in `plan.go`, and `readPlan(slug)` becomes
   `planOnMain(slug, false)`, so every caller, `status()` included, behaves as today. With
   `strict`, a text that opens with `---` and has no closing `---` line, which `frontMatter`
   reports as no front matter and `readPlan` reads as status `''`, stops with
   `fail("plans/%s.md on %s opens its front matter and never closes it", …)`.

4. **The value** (`stats.go`, new). These types, with these JSON names; `error` is present
   only when the figure cannot be read, and then the figure's other fields are zero:

   | Type                | Field: JSON name                                                                                                                                                                                            |
   | ------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
   | `stats`             | `Version`: `version`, `Lines`: `lines`, `Plans`: `plans`                                                                                                                                                    |
   | `versionStats`      | `Project`: `project` (empty: none), `Koryph`: `koryph`, `Error`: `error,omitempty`                                                                                                                          |
   | `lineStats`         | `Commit`: `commit` (full id), `Product`: `product`, `Tests`: `tests`, `Docs`: `docs`, `Ceiling`: `ceiling,omitempty` (no ceiling: absent), `Error`: `error,omitempty`                                       |
   | `planStats`         | `Draft`: `draft`, `Approved`: `approved`, `Done`: `done`, `Other`: `other`, `ApprovedPlans`: `approved_plans`, `OtherPlans`: `other_plans` (both `[]`, never `null`, when read), `Error`: `error,omitempty` |
   | `approvedPlanStats` | `Slug`: `slug`, `Branch`: `branch`                                                                                                                                                                          |
   | `otherPlanStats`    | `Slug`: `slug`, `Status`: `status`                                                                                                                                                                          |

5. **The figures** (`stats.go`). `collectStats() stats` reads the clone in the working
   directory:

   - It calls `loadConfig` under `reason` (step 6). `loadConfig` sets `mainID` before it
     decodes `koryph.toml`, so a `koryph.toml` that does not load leaves only the lines unread:
     their `Error` is that message and nothing is counted.
   - **Version** (F4): `Project` is `VERSION` on main through `onMain`, space trimmed, else
     empty; `Koryph` is `Stamp` up to its first space, which is `main.version`: the
     version `koryph version` prints, which every build linked with `-X main.version` has (the
     flake's dev shell and package, a release's), with or without a commit. A build linked
     without it, such as a plain `go build`, leaves `Koryph` empty; F4 does not say how that
     shows, so row 3's text decides. `Release` is set only in a build with a commit, and `koryph doctor`
     prints the whole stamp, source hash and all. The fallback to the last release tag is row 2's (see Risks).
   - **Lines** (F5): `total(c, "HEAD")` as `koryph doctor` counts, `Commit` the id of `HEAD`
     from `git rev-parse`, `Ceiling` `refinement.ceiling`.
   - **Plans** (F6): for each of `planSlugs()`, `planOnMain(slug, true).Status` counts as `draft`,
     `approved` or `done`, else as `other` and is named with its status in `OtherPlans`; each
     approved plan is named in `ApprovedPlans` with whether `refs/heads/plan/<slug>^{commit}`
     resolves (`git rev-parse --verify --quiet`). A plan whose front matter does not parse,
     or opens and never closes, stops `planOnMain`, so the figure holds that reason.

6. **A figure's reason** (`stats.go`). `reason(read func()) string` runs `read` and returns
   the message of the `stop` that ends it, or empty; any other panic goes on, so `run` still
   reports a bug as one. Each figure is read inside its own `reason`, so one that stops leaves
   the others read.

7. **Nothing exposes it.** No entry in `Command` or `Usage`, no make target, no `git` against
   another machine.

8. **Tests** (`stats_test.go`, `TestStats`). The package's end-to-end fixtures build each
   repository (`newRepo`, `onMain`, `approved`, `merging`, `rebased`); the test then enters it
   with `t.Chdir`, sets `mainName`, `mainFrom` and `mainID` to `""` (`mainBranch` caches the
   name for the process; `loadConfig` sets `mainID`) and `Stamp` to `1.2.3 abc1234`, and
   calls `collectStats`, as `TestRemote` calls `remote` in process. Each fixture restores all
   four to their values before it through `t.Cleanup`. No case runs in parallel, since the
   four are package variables. Each case fails without the code it covers:

   - AC5 in part: `VERSION` committed on main gives `Project`; an uncommitted `VERSION` and
     no `VERSION` give empty; `Koryph` is `1.2.3`.
   - AC8: with `tests`, `docs` and `uncounted` globs on main, one tracked file of each kind,
     a file under `plans/` and an untracked file give exact product, test and doc totals.
   - AC9: on a branch one commit past main, `Commit` is that commit's id.
   - AC6: `Product` equals the number in `koryph doctor`'s size line in the same clone,
     whatever doctor's verdict.
   - AC7: after a merge as in `TestMergeCeiling`, at the done commit `Product` equals the
     record's `Total:`, and still does with the ceiling then changed on main and the done
     commit checked out detached.
   - AC10, AC11 as values: a ceiling below the total gives `Ceiling` and no `Error`; no
     ceiling gives 0, absent from the JSON.
   - AC12 to AC14: plans `draft`, `done`, `approved` with and without a branch, a status
     `wip` and a `README.md`: the counts equal `koryph status`'s lines grouped by status, `wip`
     is named under `OtherPlans`, and each approved plan's `Branch` is as the clone holds it.
   - AC28 as a value: a plan whose front matter does not parse, and in a second fixture a
     plan that opens its front matter and never closes it, each give the plans figure its
     reason and leave the version and the lines read; `koryph status` in the second still
     lists that plan with status `''`; a `koryph.toml` on main that does not
     parse gives the lines figure its reason and leaves the other two read.
   - The JSON names: `encoding/json` of collected values equals a literal written out in the
     test, in three fixtures. Populated: the plans fixture of AC12 to AC14, with
     `slug`, `branch` and `status` in `approved_plans` and `other_plans`, a `ceiling` and no
     `error` key. Failed: the unterminated plan's fixture, whose `plans` object is the zero
     counts, `null` lists and its `error` text. Empty: a repository with no plans and no
     ceiling, with `[]` for both lists and no `ceiling` or `error` key.

## Why koryph, not Orca

Orca lists worktrees and runs agents; it reads no plan, `koryph.toml` or line count. git
gives the raw refs, files and diffs. The split of product, tests and docs, the plans'
statuses and the version from `VERSION` on main are koryph's own contracts
([spec](../specs/stats.md#problem)).

## Expected size

About 136 added product lines, from a sketch of the code: the types with their JSON tags and
comments (50), `collectStats` (30), the plans figure (20), `reason` (13), and the shared
contract: `planSlugs` and `status` (12), the strict read (6), `total` and its two callers
(5). The spec's row gives
120 to 150; the 25 it sets for errors is here `reason`, the strict read and the lines' config case, since the
refusal and the usage error are row 3's. Measured beside it: `0041-engine-review` landed the
card and the line count in 125 lines, and `0072-product-ceiling-warning` the total in three
places in 41. Tests are not counted.

## Risks

- **AC5's middle case waits for row 2.** The last release tag is read by the shared contract
  row 2 adds ("the release tags merged into the main branch, read once for `stats` and
  `koryph release next`"); building it here would take that row's contract early. Until row 2
  a project with no `VERSION` file shows none even with a release tag. Row 3 ships the
  command, so no user sees the gap.
- **`TestStats` calls package code on the end-to-end fixtures**, as `TestRemote`'s lock probe
  does, and resets and restores the package's main-branch variables and `Stamp`. [go structure](../specs/go-structure.md)
  F3 and F4 (planned) pass that state in and separate such tests; its move plan carries this
  test with the rest. `stats.go` follows today's one package; the map's `plan` group holds the
  counted lines it calls and `workflow` holds `status`.
- **A figure's reason is the stop's whole message**, its `Next:` part included, as the
  refusal reads elsewhere; row 3 decides how the text prints it.
- **The criteria stay unticked**: each is stated of `koryph stats`'s output, which row 3
  builds and ticks.
