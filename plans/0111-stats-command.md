---
issue: none
spec: specs/stats.md
status: draft
size: 180
files:
  - internal/engine/stats.go
  - internal/engine/stats_test.go
  - internal/engine/outdated.go
  - internal/engine/approve.go
  - internal/engine/setup_test.go
  - internal/engine/remote_test.go
  - assets/koryph.mk
  - docs/user/install.md
  - specs/engine.md
  - specs/releases.md
  - specs/go-structure.md
verify:
  - make lint
  - test "$(go test -list '^TestStats(Text|Command)$' ./internal/engine | grep -c '^TestStats')" = 2
  - go test -count=1 -run '^(TestStats.*|TestMakeInclude|TestOutdated|TestUpgrade|TestNoTransportOrSSH)$' ./internal/engine
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0111: `koryph stats`, its JSON and `make stats`

Row 3 of the stats [order of building](../specs/stats.md#order-of-building): the newest koryph
release (the rest of F7), then the command that prints the value rows 1 and 2 collect, as text
(F2) and as JSON (F3), read-only (F1), the make target (F9), and every edit of
[what changes elsewhere](../specs/stats.md#what-changes-elsewhere). UC1 with 1a, 1b, 2a, 2b and
2g; UC2; UC3. With it every criterion, AC1 to AC33, is stated of output that exists: this plan
tests AC1 to AC4, AC19 to AC23, AC28's text, AC30 and AC31 directly, and the rest through the
text of the values rows 1 and 2 test.

```mermaid
flowchart LR
  A[koryph stats args] --> F{flag.Parse}
  F -->|-h| H[help on standard output, 0]
  F -->|other word starting with -| U[usage error, 2]
  F --> P[printStats]
  P -->|not a clone, or no main| R[refused, 3]
  P --> C[collectStats]
  K[koryphReleases:<br/>git ls-remote koryph's repository] -->|newest, reached| C
  C -->|--json| J[one JSON object]
  C --> T[stats.text: aligned groups]
  M[make stats] --> A
  O[koryph outdated, koryph upgrade] --> RT[releaseTags: refuses when unreached] --> K
```

## Steps

1. **The release check gives "unreachable" back** (F7; shared contract). In `outdated.go`,
   `releaseTags(what, command)`'s body becomes
   `koryphReleases(what string) (newest string, all []string, reached bool)`: it still refuses
   as `what` when `Repository` is empty, and returns `reached` false, in place of refusing, when
   `git ls-remote` fails. `releaseTags` keeps its signature and callers (`checkRelease`,
   `upgrade`) and refuses as today when `koryphReleases` was not reached. The test
   `newest != "" && compareVersions(newest, Release) > 0` moves into
   `newerRelease(newest string) bool`, false when `Release` is empty, which `checkRelease` calls;
   `koryph outdated`'s and `koryph upgrade`'s behaviour and output are unchanged.

2. **The newest koryph release as a figure** (F7; AC19 to AC23). `releaseStats` gains
   `Koryph koryphReleaseStats` with JSON name `koryph`, after `origin`:

   | Field: JSON name           | Holds                                                                    |
   | -------------------------- | ------------------------------------------------------------------------ |
   | `Running`: `running`       | `Release`, the running koryph's release; empty in a development build    |
   | `Newest`: `newest`         | the newest release in koryph's repository, as `koryph outdated` reads it |
   | `Newer`: `newer`           | `newerRelease(newest)`                                                   |
   | `Error`: `error,omitempty` | as every figure: present only when unread, the other fields then zero    |

   `collectStats` reads it inside its own `reason`, after the origin, with
   `koryphReleases("the release check")`; not reached stops the read with
   `panic(stop{"koryph's repository " + Repository + " cannot be reached", failed})`, as the
   version figure already stops with the last release's reason, so the figure holds that text
   (UC1 2g) and nothing is refused. A build that names no repository holds `koryphReleases`'s
   refusal message as the reason (UC1 2a). Nothing is kept between runs.

3. **The command** (`approve.go`; F3, UC1 1b; AC4). `Usage` gains `"stats [--json]"` after
   `upgrade`. `Command`'s case `stats` parses `args` with a
   `flag.NewFlagSet(name, flag.ContinueOnError)` holding one bool flag `json` ("print the
   figures as one JSON object") and an empty `Usage` func, so the flag package prints only its
   own error line:

   - `flag.ErrHelp` (`-h`, `-help`; [go structure](../specs/go-structure.md) F13): print
     `usage: koryph stats [--json]` and the flag set's `PrintDefaults` on standard output,
     exit 0, before any project state is read.
   - any other error: print `usage: koryph stats [--json]` on standard error, exit 2.
   - else `run(name, func() { printStats(*asJSON) })`. Words after the first operand are
     operands and are ignored, as `status` ignores them.

4. **Refused outside a clone or without main** (`stats.go`; UC1 1a; AC30).
   `printStats(asJSON bool)` first refuses as `the stats`, in N5's form:
   `git rev-parse --git-dir` failing gives "this is not a git clone", next "run koryph stats in
   a project's clone" (you); `git rev-parse -q --verify <mainRef()>^{commit}` failing gives
   "the clone has no branch <main>", next "create it from origin's (git branch <main>
   origin/<main>)" (you), as `loadConfig` words it. Then it calls `collectStats` and prints
   `json.NewEncoder(os.Stdout).Encode(s)`, one line, or `s.text()`. It writes nothing and runs
   no `git` that changes a file, ref or setting (F1).

5. **The text** (`stats.go`; F2, AC2). `func (s stats) text() string`. Every line is
   `fmt.Sprintf("%-10s%s\n", label, value)`; the five groups, in the order below, are separated
   by one empty line. A group whose figure holds an `Error` is its first label with the reason,
   the whole stop message as rows 1 and 2 store it, and no other line; the origin and koryph
   lines each print their own reason the same way. Text uses only the value's fields, so the
   JSON holds every figure the text shows (AC3); the main branch is "the main branch", since its
   name is not a figure.

   | Label                       | Value                                                                                                                                                                                                  |
   | --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
   | `version`                   | `project <Project or none>, koryph <Koryph or unknown>` (AC5)                                                                                                                                          |
   | `lines`                     | `at <Commit>`, the full id (AC9)                                                                                                                                                                       |
   | `product`                   | `<n>` with no ceiling (AC11); `<n>, refinement.ceiling: <c>`; over it `<n>, warning: over refinement.ceiling: <c>` (AC10)                                                                              |
   | `tests`, `docs`             | `<n>`                                                                                                                                                                                                  |
   | `plans`                     | `<d> draft, <a> approved, <n> done, <o> other` (AC12)                                                                                                                                                  |
   | `approved`, one per plan    | `<slug>, branch plan/<slug>` or `<slug>, no branch` (AC14)                                                                                                                                             |
   | `other`, one per plan       | `<slug>, status '<status>'` (AC13)                                                                                                                                                                     |
   | `release`                   | `<tag>, <n> commits on the main branch since` (AC15); `none merged into the main branch, <n> commits on it` (AC16)                                                                                     |
   | `origin`                    | `the main branch equals origin's, as last fetched` or `differs from` (AC17); the reason (AC18)                                                                                                         |
   | `koryph`                    | `newest <Newest or none>, newer than the running <Running>`, or `not newer`; with no `Running`, `newest <x>; the running koryph is a development build, with no release to compare`; the reason (AC22) |
   | `branches`                  | `<k> plan branches`, or `no plan branch`                                                                                                                                                               |
   | `open`, `merged`, `no plan` | `plan/<slug>`; `merged` adds `, not deleted`; a held branch adds `, in <Worktree>` (AC24 to AC26)                                                                                                      |

6. **The make target** (`assets/koryph.mk`; F9, UC3; AC31). A target `stats` after
   `plan-status`, its help "Show the project's version, lines, plans, release state and plan
   branches; changes nothing" and its recipe `koryph stats`, and `stats` in `.PHONY` in that
   place. The `.PHONY` line would then be 121 characters, over `lint.width`, so it goes on past
   a backslash onto a line that starts with one space before `hosts host release`.

7. **What changes elsewhere** (docs, not counted):

   - `specs/engine.md` F9: "Only `koryph push`, `koryph release`, `koryph remote`,
     `koryph outdated`, `koryph upgrade` and `koryph stats` run `git` or `ssh` against another
     machine (N6); …"; AC7 lists `stats` after `upgrade` the same way.
   - `specs/engine.md` F6: "has one target for each command a person runs as a workflow step,
     and one for `koryph stats`, each a one-line call to `koryph`; …"; AC20: "runs each workflow
     step and `koryph stats` as a make target and …".
   - `specs/releases.md` F7: "`koryph outdated`, `koryph upgrade` and `koryph stats` learn
     koryph's releases from …". Its Out of scope is unchanged.
   - `specs/go-structure.md` F16: the row `status`, `push`, `lint`, … becomes
     `status`, `stats`, `push`, …, its outcome "Operands are ignored; `stats` takes one flag,
     `--json`".
   - `docs/user/install.md`: the make include's target table gains the row of the target
     `stats`, which runs `koryph stats`, after `plan-status`; it is the only user page the spec
     names.

8. **Tests**. Each fails without the code it covers.

   - `stats_test.go`'s `collected` also saves, sets to `1.2.3` and restores `Release`. A helper
     `releasesAt(t) *repo` sets `Repository` to a new empty git repository for the rest of `t`
     and restores it; `TestStats` and `TestStatsRelease` call it first, and their four JSON
     literals gain `"koryph":{"running":"1.2.3","newest":"","newer":false}` in `release`.
   - `TestStatsText`, in process on `releasesAt` tagged `v1.9.0` and `v2.0.0-rc.1`: the whole
     text of a fixture with a last release, a ceiling, plans of each status, approved plans
     with and without a branch, an open, a merged (held by a worktree) and a no-plan branch,
     and `origin/main` equal to main, as one literal (AC2, AC5, AC9, AC12 to AC15, AC17, AC19,
     AC24 to AC26); the whole text of an unclosed plan's fixture, whose plans and branches
     lines are the reason (AC28, AC16, AC18, AC11); and one line each from values set in the
     test: over the ceiling (AC10), an unknown version, origin differing, a development build,
     no release, the unreachable reason (AC22), no plan branch.
   - `TestStatsCommand`, end to end with a binary it builds as `TestOutdated` does, release
     `1.2.3`, linked to a path under its temporary directory, in a `clone` with a plan branch
     in a worktree, a staged and an untracked file; standard output and standard error read
     apart by a helper `stdoutOf`:
     - AC30: outside a clone and in a repository on `trunk` alone: exit 3, the refusal form,
       each reason, no standard output.
     - AC4: `-x`, `--jsn` and `--json=maybe`: exit 2, no standard output; `-h`: exit 0 and the
       usage line on standard output; `stats operand -x`: exit 0 and the plain text.
     - AC22, AC23: the path absent: the `koryph` line is the reason, five groups, exit 0;
       the JSON's `release.koryph` is `{"error": …}` alone; `koryph outdated` refuses with the
       same reason.
     - AC19 to AC21: the path made a repository with `v2.0.0-rc.1`, then `v1.2.3`, `v1.9.0`
       and `v2.0.0` tagged one per case: `koryph outdated`'s newest and newer, the text's
       `koryph` line and the JSON's `release.koryph` agree in each.
     - AC2: the groups' first labels are `version`, `lines`, `plans`, `release`, `branches`,
       and every line's value starts at column 11.
     - AC3: standard output of `--json` decodes, unknown fields disallowed, as one object with
       nothing after it, and its `text()` equals the plain run's output.
     - AC1: `state(".")` of the clone, `.git` included, is the same after `stats` and after
       `stats --json`.
   - `TestMakeInclude` (`setup_test.go`): `make -s stats` prints what `koryph stats` prints
     (AC31); its `.PHONY` check joins a line ending in a backslash with the next before it
     compares the list, unchanged otherwise.
   - `TestNoTransportOrSSH` (`remote_test.go`): `stats` joins `push`, `release`, `remote`,
     `outdated` and `upgrade` as a command it does not run, as engine F9 now lists it; its
     comment says so.
   - `TestOutdated` and `TestUpgrade` stand unchanged and prove step 1.

9. **Each test shown to bite.** With the tests in place, break each behaviour in turn, report
   the test that then fails, restore it, then run every `verify:` command: the unreachable
   reason given as `releaseTags`'s refusal, `newerRelease`, each of the two refusals, `-h` as a
   usage error, a usage error as 0, a line printed after the JSON, a ref written by the
   command, the ceiling's warning, the empty line between groups, the label column, the make
   target removed and its recipe changed.

## Why koryph, not Orca

Orca, git and a harness give the raw refs, worktrees and tags; none counts by koryph's split,
reads plan statuses, or knows koryph's release check ([spec](../specs/stats.md#problem)).

## Expected size

180 added product lines, measured: a sketch of these steps, formatted by `koryph fmt` and
passing `make lint` and `make test` in a throwaway clone, added `stats.go` 136 (the text 93,
`printStats` with its refusals 17, the figure and its type 17, the release field and imports
9), `outdated.go` 21 for 8 removed, `approve.go` 19 (the `Usage` line, the flag set, help and
usage error, two imports) and `koryph.mk` 4. By the spec's columns: shared contract about 25,
figures 17, wiring 30, output 95, errors 13. The spec's row gives 140 to 170; the text exceeds
its 75. Measured beside it: `0082-outdated` landed its lookup, command and target in 67,
`0045-engine-doctor` its line per check in 208, and rows 1 and 2 at 1.10 and 1.01 times their
sketched `size:`. Tests (about +300) and docs are not counted.

## Risks

- **`-h` is built for `stats` alone** ahead of go structure's help row (F13, its row 17), as
  F3 and AC4 name the help flag beside `--json`. The help is the usage line and the flag's
  default listing; row 17 replaces it with the command table's help.
- **The flag package's forms are accepted**: `-json`, `--json=true` and `-json=false` set the
  flag, and `--` ends the flags, so `koryph stats -- -x` exits 0 (go structure F12 names the
  standard library's `flag`).
- **Text prints names as git and the plans hold them**: a plan status or a worktree path with
  a control character is printed as it is, unlike the review card's `printable`.
- **`TestStatsCommand` builds a binary** as `TestOutdated` and `TestUpgrade` do, so it does not
  share `releases`, the path the tests' `koryph` is linked to, whose tags `TestOutdated` adds.
  `TestMakeInclude` compares two runs of that `koryph`, which agree whether or not
  `TestOutdated` ran first.
- **A partial clone may fetch missing objects** while stats reads history (row 2's limit);
  stats sets nothing to stop it.
- **The criteria are ticked on main after the merge**, with the spec's status line, as the
  site spec's were.
