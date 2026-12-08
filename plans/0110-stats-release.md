---
issue: none
spec: specs/stats.md
status: approved
size: 110
files:
  - internal/engine/stats.go
  - internal/engine/stats_test.go
  - internal/engine/releasenext.go
verify:
  - make lint
  - test "$(go test -list '^TestStats(Release|Branches)$' ./internal/engine | grep -c '^TestStats')" = 2
  - go test -count=1 -run '^TestStats' ./internal/engine
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0110: the release state and plan branches of a project as values

Row 2 of the stats [order of building](../specs/stats.md#order-of-building): F7 in part (the last
release, the commits on main since it, main against the clone's copy of origin's) and F8 read
into the value row 1 built, with their JSON names, and AC5's fallback to the last release tag.
UC1 2c, 2d and 2f; UC2 2a. No command, make target or network call: the value is reached by
the tests alone until row 3 exposes it with the newest koryph release.

```mermaid
flowchart LR
  T[tags merged into main:<br/>releaseTags] --> R[release.last]
  T --> N[koryph release next]
  O[refs/remotes/origin/main] --> G[release.origin]
  R --> V[version: VERSION, else the last tag]
  P[plans figure: each status] --> B[branches]
  F[refs/heads/plan/*:<br/>for-each-ref, worktreepath] --> B
  R --> S[stats]
  G --> S
  V --> S
  B --> S
  S -->|row 3| C[koryph stats, --json]
```

## Steps

1. **The release tags, read once** (F7; shared contract). In `releasenext.go`, the tag loop of
   `releaseNext` moves into `releaseTags(rev string) (last, newest string)`: the newest stable
   release tag merged into `rev` and the newest of every release tag merged into it, as
   versions without the leading `v`, empty when there is none. `releaseNext` calls
   `releaseTags("HEAD")`; its behaviour and output are unchanged.

2. **The value** (`stats.go`). `stats` gains `Release` and `Branches` after `Plans`, and these
   types, with these JSON names; as in row 1, `error` is present only when the figure cannot
   be read, and then the figure's other fields are zero:

   | Type               | Field: JSON name                                                                                                                            |
   | ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------- |
   | `stats`            | adds `Release`: `release`, `Branches`: `branches`                                                                                           |
   | `releaseStats`     | `Last`: `last`, `Origin`: `origin` (row 3 adds the newest koryph release here)                                                              |
   | `lastReleaseStats` | `Tag`: `tag` (`v1.2.3`; empty: none merged into main), `Commits`: `commits`, `Error`: `error,omitempty`                                     |
   | `originStats`      | `Equal`: `equal` (main's commit equals the clone's copy of origin's), `Error`: `error,omitempty`                                            |
   | `branchStats`      | `Plan`: `plan` (`[]`, never `null`, when read), `Error`: `error,omitempty`                                                                  |
   | `planBranchStats`  | `Slug`: `slug`, `State`: `state` (`open`, `merged` or `no_plan`), `Worktree`: `worktree` (the path of the worktree holding it; empty: none) |

   `versionStats`'s comment says the project's version is `VERSION` on main, else the last
   release, else empty.

3. **The last release** (F7; AC15, AC16, AC32, AC33). In `collectStats`, inside its own
   `reason` and before the version: `releaseTags(mainID)`. A version found gives `Tag` `v` and
   that version, and `Commits` is `git rev-list --count refs/tags/<tag>..<mainID>`; none gives
   `Tag` empty and `Commits` `git rev-list --count <mainID>`, every commit reachable from main,
   by the same rule as `releaseNext`'s log.

4. **The version's fallback** (F4; AC5; UC2 2a). The version reads `onMain("VERSION")` as
   today; when it is absent, `Project` is `Last.Tag` as it stands (`v0.2.0`). When it is absent
   and the last release holds a reason, the project's version is unknown, not none: the version
   figure holds that same reason as its `Error`, its other fields zero.

5. **Main against origin's** (F7; AC17, AC18). No `reason` and no `git` against another
   machine: `git remote get-url origin` failing gives `Error` "the clone has no remote
   origin"; else `git rev-parse --verify --quiet refs/remotes/origin/<mainBranch()>^{commit}`
   failing gives "the clone holds no copy of origin/<main>; git fetch origin makes one"; else
   `Equal` is that id equal to `mainID`. The text's "as last fetched" label is row 3's.

6. **Branches and worktrees** (F8; AC24 to AC27). The plans figure keeps each slug's status in
   a map as it counts. A branch's state is its plan's status, so when the plans figure holds a
   reason, the branches figure holds the same one. Else, inside its own `reason`:
   `git for-each-ref --format=%(refname:lstrip=3)%00%(worktreepath) refs/heads/plan/` (the
   format `koryph merge` reads a branch's worktree with), one entry per line in ref order:
   `no_plan` when the slug is not in the map, `merged` when its status is `done`, else `open`.
   Other branches, and worktrees on them or detached, are never read.

7. **Nothing exposes it.** No entry in `Command` or `Usage`, no make target, no `git` against
   another machine.

8. **Tests** (`stats_test.go`), on the end-to-end fixtures through `collected`, as row 1's.
   Each case fails without the code it covers:

   - `TestStats`'s three JSON literals gain the `release` and `branches` keys: populated
     (`"last":{"tag":"","commits":<main's count>}` with no `error` key, the origin's `error`,
     `plan/c` as `open` with `"worktree":""`), failed (the unterminated plan's reason also in
     `branches.error`, `plan` `null`) and empty (`"plan":[]`).
   - `TestStatsRelease`:
     - AC15, AC32, AC33: tags `v0.1.0` and `v0.2.0` on main, `v0.3.0-rc.1` past them on main,
       `v0.4.0` on a branch not merged into main, and `v0.5.0` on a commit of `plan/x` checked
       out past main (`HEAD` differs from main): `Tag` is `v0.2.0` and `Commits` the commits
       on main after it.
     - AC16: no tag, only `v0.1.0-rc.1`, and only `v0.1.0` on an unmerged branch each give
       `Tag` empty and `Commits` equal to `git rev-list --count main`.
     - AC5: with no `VERSION`, `Project` is `v0.2.0`; with `VERSION` on main it is that
       file's.
     - The last release unread: a `newRepo` of its own, so its own object store, with no tag
       and no `VERSION` and one commit on main past the first, whose loose object is removed
       from `.git/objects`. Before reading the figures the test asserts that the object file
       is gone, that `git rev-list --count main` fails and that `git ls-tree main` succeeds;
       then a JSON literal pins `release.last` as
       `{"tag":"","commits":0,"error":"<the reason>"}` and `version` as
       `{"project":"","koryph":"","error":"<the same reason>"}`, with the lines read.
     - AC17: an `origin` whose URL is a path that does not exist, and
       `refs/remotes/origin/main` set with `git update-ref` to main's id, give a JSON literal
       whose `origin` is `{"equal":true}`, with no `error` key; a commit on main then gives
       `{"equal":false}` and leaves that ref where it was.
     - AC18: no `origin` and an `origin` with no copy of its main give the two reasons.
   - `TestStatsBranches`, AC24 to AC27: plans `o` approved, `n` draft and `d`, `m` done;
     branches `plan/o` and `plan/m` held by worktrees, `plan/n`, `plan/d` and `plan/ghost`
     (no plan) not; a branch `feature` held by a worktree. `plan/d`'s tip is a commit that is
     not on main, so its state follows its plan's status, not git's merged test. `Plan` is exactly
     `d` merged, `ghost` no_plan, `m` merged with its worktree, `n` open, `o` open with its
     worktree, in that order. Worktree paths are compared after `filepath.EvalSymlinks` on
     both sides, as `t.TempDir` can sit under a link (macOS's `/var`).
   - The existing `TestReleaseNext*` tests stand unchanged and prove step 1.

9. **Each test shown to bite.** With the tests in place, break each changed behaviour in turn
   and report the assertion that then fails, before restoring it and
   running every `verify:` command: `releaseTags` read at `HEAD` in place of main, the
   pre-release filter, the `v` on an empty version, the count with no tag, the version's
   fallback, the version's inherited reason, the origin's two reasons and its `Equal`, the
   branches' inherited reason, the `done` test, the `no_plan` test, the worktree path and the
   `[]` list.

## Why koryph, not Orca

`orca worktree ps` lists worktrees and git lists branches and tags; neither knows which plan
is done, which tag is the last release by `koryph release next`'s rule, or that only `plan/*`
branches matter ([spec](../specs/stats.md#problem)).

## Expected size

About 110 added product lines, from a sketch of the code: the five types with their JSON tags
and comments and the two fields of `stats` (36), the last release (9), main against origin's
(10), the branches with the status map (22), the version's fallback and its inherited reason
(8), `releaseTags` and its
call, the moved loop counted as added (12), the `strconv` import (3), and the line breaks
`koryph fmt` adds (about 9). The spec's row gives 100 to 130; its 15 for errors is here the
two origin reasons and the branches' inherited one. Measured beside it: `0087-release-next`
landed tags and the commits since one in 141 lines, the whole command included, and row 1
(`0108-stats-figures`) its sketch of 136 at 149. Tests are not counted.

## Risks

- **In a partial clone, git may fetch a missing object from the promisor remote** while
  stats reads tags, commits or plans; stats sets nothing to stop it.
- **A worktree's path is as git records it**, which may keep a symbolic link; the text shows it
  as git does.
- **`Commits` counts every commit reachable from main since the tag**, not first parents only,
  as `koryph release next` reads its notes.
- **`TestStats`'s literals change** with the value; no test is removed.
- **The criteria stay unticked**: each is stated of `koryph stats`'s output, which row 3
  builds and ticks. Row 3 also adds the newest koryph release under `release`, the command,
  the make target and the spec edits of What changes elsewhere.
