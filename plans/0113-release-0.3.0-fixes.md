---
issue: none
spec: specs/engine.md
status: approved
size: 35
files:
  - internal/engine/release.go
  - internal/engine/release_test.go
  - internal/engine/plan.go
  - internal/engine/stats.go
  - internal/engine/stats_test.go
  - specs/stats.md
verify:
  - make lint
  - test "$(go test -count=1 -run '^TestRelease$/version_(0\.03\.0|1\.2\.3-01),' -v ./internal/engine | grep -c -- '--- PASS:.TestRelease/release_refuses_the_version_')" = 2
  - test "$(go test -count=1 -run '^TestStats(Text)?$/(of_its_branch|every_branch_is_still_listed)$' -v ./internal/engine | grep -cE -- '--- PASS:.TestStats(Text)?/')" = 2
  - go test -count=1 -run '^(TestRelease|TestReleaseNext|TestStats.*|TestSkills.*)$' ./internal/engine
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0113: the 0.3.0 audit's three code findings

The audit of 0.3.0 ([engine](../specs/engine.md) UC16) returned three gating findings in the
engine's code. This plan is their fix cycle (F18): each fix changes what its finding names and
nothing else, and each starts from a test that fails without it. The audit's two evidence
findings and its trim plan are not part of it.

| Finding | What is wrong today                                                                                                              | What it breaks                                                             |
| ------- | -------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| 1       | `koryph release 0.03.0` passes the version check, so a tag `release next`, stats, outdated and the site ignore can be signed     | [engine](../specs/engine.md) UC8, F20; [releases](../specs/releases.md) F1 |
| 2       | One plan whose front matter does not parse empties the whole branch list                                                         | [stats](../specs/stats.md) F8, AC34; AC28 and AC29 hold                    |
| 3       | A plan whose LF front matter closes on its last line with no newline is counted by its status in stats, blank in `koryph status` | [stats](../specs/stats.md) F6, AC12                                        |

```mermaid
flowchart LR
  F["frontMatter: one rule,<br/>a closing --- line, the last line too"] --> R[readPlan: koryph status,<br/>approve, enter, review, merge]
  F --> S[planOnMain strict: stats]
  F --> K[skills check: SKILL.md]
  S -->|a plan that does not parse| P[plans figure: the reason]
  S -->|every other plan's status| B[branches: open, merged, no_plan]
  S -->|that plan's slug| U[its branch: unknown, the reason]
```

## Steps

Write each finding's tests first, run them before the fix and keep the failing output for the
report. The tests of findings 2 and 3 compile only once `planBranchStats` has its `Error` field
(step 4), so add the field alone first.

1. **Finding 1, the test** (`TestRelease` in `release_test.go`). The subtest `release refuses a version not in the form` becomes a loop over `1.2`, `0.03.0` and `1.2.3-01`, each a subtest
   named `"release refuses the version "+v+", not in the form"`, each refused with the reason
   `'<v>' is not a version MAJOR.MINOR.PATCH` (`regexp.QuoteMeta(v)` in the pattern). Before the
   fix the two new versions pass the check and are refused later as not `VERSION`.

2. **Finding 1, the fix** (`release` in `release.go`). The version check matches
   `` `^` + versionNumber + preRelease + `$` `` from `outdated.go`, as `releaseNext` does, and
   its reason reads `with an optional -pre.release part` in place of `with an optional -suffix`: `1.2.3-01` has a suffix and is refused.

3. **Findings 2 and 3, the tests** (`stats_test.go`).

   - `TestStats`, the subtest `a plan that opens its front matter and never closes it gives the plans its reason` is renamed `a front matter that never closes is the reason of the plans and of its branch`. Its fixture gains the branches `plan/a` and `plan/open` before the
     first collect, and its JSON literal's `branches` object, which today requires
     `"plan":null` and the plans' reason, becomes
     `{"plan":[{"slug":"a","state":"open","worktree":""},{"slug":"open","state":"unknown","worktree":"","error":"<the plans' reason>"}]}`;
     the `plans` object stays as it is (AC29). After the check of the front matter that closes
     on the file's last line (`"---\nstatus: draft\n---"`), `koryph status` lists
     `plans/open.md` as `draft`: `shows(t, r.ok(t, "koryph", "status"), ...)` (AC12).

   - `TestStatsText`, the subtest `a figure that cannot be read is its reason, and the rest are read` is renamed `a figure that cannot be read is its reason, and every branch is still listed`. Its fixture gains the branches `plan/ghost` and `plan/open`, and its expected
     `branches` group, today the reason alone, becomes:

     ```text
     branches  2 plan branches
     no plan   plan/ghost
     unknown   plan/open, <the plans' reason>
     ```

   - `TestStatsBranches`: its `planBranchStats` literals gain the empty `Error` field.

   The renamed subtests are the verify commands' names; the test that checks the plans figure
   alone after a plan that does not parse (`TestStats`, `a plan that does not parse gives the plans its reason and leaves the rest read`) and `TestStatsCommand`'s AC28 and AC29 case
   stay as they are.

4. **Finding 2, the fix** (`collectStats` in `stats.go`).

   - `planBranchStats` gains `Error string` with the JSON name `error,omitempty`, the name every
     figure gives its reason; its comment names the state `unknown`, whose reason it holds.
   - The plans figure reads each plan inside its own `reason`. A plan that stops is kept in a
     map `unread` of slug to reason and is not counted; every other plan's status still goes
     into `statuses`. After the loop, the first reason in `planSlugs` order, if any, stops the
     figure (`panic(stop{first, failed})`, as the version figure stops), so the plans figure is
     its reason with zero counts and `null` lists, as today.
   - The branches figure is read when the plans figure has no reason or `unread` is not empty;
     otherwise it holds the plans' reason, as today. A branch whose slug is in `unread` has
     state `unknown` and its `Error` that reason; the rest are classified as today.
   - `text` prints an `unknown` branch as `unknown   plan/<slug>, <reason>`, with `, in <path>`
     after it when a worktree holds it: the map that adds `, not deleted` to a merged branch
     gains `"unknown": ", " + pb.Error`.

5. **Finding 3, the fix** (`plan.go`). `frontMatter` reads by lines, the rule of the strict
   reader: the text without one trailing newline, split on `\n`; the first line is `---`, and
   the front matter is the lines up to the next line that is `---`, which may be the file's
   last with no newline and may follow the first at once (an empty front matter). `planOnMain`
   keeps no scan of its own: with `strict`, a text that is `---` or opens with `---\n` and for
   which `frontMatter` reports no front matter stops with the existing "opens its front matter
   and never closes it". So `koryph status`, every other `readPlan` caller and stats read one
   rule. A CRLF plan's first line is `---\r`, which is not `---`: both readers see no front
   matter, as both do today (known limit).

6. **The spec** (`specs/stats.md`). AC12 and AC34 are ticked, the line that marks AC34, F8's
   sentence on a plan that does not parse and AC12 **Status:** planned is removed, and UC1's
   Criteria name AC34, which F8 cites.

7. **Break each fix in turn** and report the failing assertion of each, then restore it:
   the old permissive version pattern (`TestRelease`, versions `0.03.0` and `1.2.3-01`); the
   branches figure read only when the plans have no reason; `unknown` replaced by `open`; the
   reason left out of the text's `unknown` line (`TestStatsText`); `frontMatter`'s old
   `strings.Cut` on `\n---\n` (`TestStats`, the front matter closed on the file's last line, in
   stats and in `koryph status`).

No test is removed. The audit's trim plan, which folds the plans fixture into the CLI case, is
not done here.

## Expected size

35 added product lines, measured from a sketch built and tested in a throwaway clone:
`stats.go` +23 −11 (the field and its comment 4, the per-plan read and the first reason 9, the
branches' condition and the `unknown` state 6, the text 1, comments 3), `plan.go` +10 −12
(`frontMatter` by lines replaces the strict scan), `release.go` +2 −2. Net +10. The audit gave
about 10 for finding 2 and none for the others. Measured beside it: `0101-release-fixes`, the
0.2.0 audit's three code fixes, landed 62 against `size: 42`, and `0103-release-trims` 1 against

1. Tests are about +20 −9 and not counted.

## Risks

- **The skills check reads by the same rule** ([skills](../specs/skills.md)): `frontMatter` is
  also how `koryph doctor` reads `SKILL.md`, and two forms change. A front matter that closes
  on the file's last line with no final newline is now read and checked key by key, where it
  was refused as having no front matter. An empty front matter followed by more lines and a
  second `---`, such as `---\n---\nname: good\ndescription: Good.\n---\n`, was read by the old
  reader as the text up to the second `---`, the body taken for metadata; the shared reader
  stops at the first closing `---`, so doctor now refuses it for its missing name and
  description. Both readings follow "front matter between two `---` lines" as
  [the skills page](../docs/user/skills.md) states it.
- **Two plans that do not parse** give the plans figure the first reason in `git ls-tree`
  order, as today, and each of their branches its own.
- **Verify commands 2 and 3 count passing subtests by name**, so they fail before the change
  because the renamed subtests do not exist yet; step 7 shows that the assertions fail against
  the old code.
