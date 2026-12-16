---
issue: none
spec: specs/go-structure.md
status: approved
size: 1670
files:
  - internal/report/*
  - internal/git/*
  - internal/settings/*
  - internal/engine/*
  - cmd/koryph/main.go
  - specs/go-structure.md
skills: []
verify:
  - make lint
  - go build ./... && test -z "$(go list -f '{{join .Imports "\n"}}' ./internal/report | grep koryph/koryph)" && test "$(go list -f '{{join .Imports "\n"}}' ./internal/git | grep koryph/koryph | tr '\n' ' ')" = 'github.com/koryph/koryph/internal/report ' && test "$(go list -f '{{join .Imports "\n"}}' ./internal/settings | grep koryph/koryph | tr '\n' ' ')" = 'github.com/koryph/koryph/internal/git github.com/koryph/koryph/internal/report '
  - for s in Refused Failed Stop Stop.Msg Stop.Status Refuse Fail Run Confirm Printable IO IO.Out IO.Err IO.Confirm; do go doc ./internal/report "$s" >/dev/null || exit 1; done && for s in Repo Open Scissors Repo.Top Repo.Dir Repo.Common Repo.Main Repo.MainFrom Repo.MainID Repo.Run Repo.Must Repo.MainRef Repo.OnMain Repo.Branch Repo.IdentAuthor Repo.CommonDir Repo.SigningKey Repo.RequireCleanMain Repo.SignedBy Repo.WithSigners; do go doc ./internal/git "$s" >/dev/null || exit 1; done && for s in Config Skip Waiver Eps Load Policy Scope Levels Formatter Tool Matches DirectOnMain ReachesProtected SkillsDir SkillsLink; do go doc ./internal/settings "$s" >/dev/null || exit 1; done && go doc -u ./internal/settings protected >/dev/null && ! go doc ./internal/settings Protected >/dev/null 2>&1 && test -z "$(grep -nE '^(func|type|var|const) (refuse|fail|run|confirm|printable|git|must|mainBranch|mainRef|mainName|mainID|onMain|branch|identAuthor|commonDir|signingKey|requireCleanMain|signedBy|withSigners|stop|config|skip|waiver|configRefuse|loadConfig|policy|eps|scope|levels|formatter|projectTool|matches|directOnMain|protected|reachesProtected|scissors)\b|^[[:space:]]+(refused|failed|skillsDir|skillsLink)[[:space:]]+=' internal/engine/*.go)"
  - k='/^var [(]/ {b = 1; next} b && /^[)]/ {b = 0; next} b && /^\t[A-Za-z_]/ {l = substr($0, 2)} !b && /^var [A-Za-z_]/ {l = substr($0, 5)} l != "" && match(l, /^[A-Za-z_][A-Za-z0-9_]*( *, *[A-Za-z_][A-Za-z0-9_]*)*/) {c = split(substr(l, 1, RLENGTH), q, / *, */); for (i = 1; i <= c; i++) if (q[i] != "_") a[q[i]] = 1} {l = ""} END {for (x in a) {o = o s x; s = "|"}; print o}' && w='FNR == 1 {b = 0} /^(var|const) [(]/ {b = 1; next} b && /^[)]/ {b = 0; next} b || /^(var|const|type|import|package)[[:space:](]/ {next} {t = $0; gsub(/"([^"\\]|\\.)*"|`[^`]*`|\/\/.*/, "\"\"", t)} t ~ "(^|[^.A-Za-z0-9_])(" n ")([[][^]]*[]]|[.][A-Za-z_][A-Za-z0-9_]*)*( *,[^=:]*)? *([-+*/%|&^]|<<|>>|&[\\^])?=([^=]|$)|(^|[^.A-Za-z0-9_])(" n ")([[][^]]*[]]|[.][A-Za-z_][A-Za-z0-9_]*)* *([+][+]|--)" {print FILENAME ":" FNR ":" $0; e = 1} END {exit e}' && f='{{range .GoFiles}}{{$.Dir}}/{{.}} {{end}}' && ps=$(go list ./...) && test -n "$ps" && for p in $ps; do g=$(go list -f "$f" "$p") && n=$(awk "$k" $g) || exit 1; test -z "$n" || awk -v n="$n" "$w" $g || exit 1; done && n=$(awk "$k" $(go list -f "$f{{range .TestGoFiles}}{{$.Dir}}/{{.}} {{end}}" ./internal/engine)) && test -n "$n" && awk -v n="$n" "$w" internal/engine/stats_test.go && test -z "$(grep -rnE '^var flock[[:space:]]' --include='*.go' internal)" && test -z "$(grep -rnE '(^|[^.A-Za-z0-9_])(engine|git|settings|ksettings|report)[.][A-Z][A-Za-z]*( *,[^=]*)? *=[^=]' --include='*.go' internal cmd)" && test "$(grep -rl 'os[.]Chdir[(]' --include='*.go' internal cmd | grep -v '_test[.]go$')" = internal/engine/roles.go && test "$(grep -c 'os[.]Chdir[(]' internal/engine/roles.go)" -eq 1
  - o=$(go test -count=1 -v -run '^(TestFromSubdirectory|TestReview)$' ./internal/engine) && for n in TestFromSubdirectory TestReview; do printf '%s\n' "$o" | grep -q "^--- PASS[:] $n " || exit 1; done && printf '%s\n' "$o" | grep -q '^ *--- PASS[:] TestReview/review_run_from_a_subdirectory_prints_the_same_card '
  - o=$(go test -count=1 -v -run '^TestRoleFromSubdirectory$' ./internal/engine) && printf '%s\n' "$o" | grep -q '^--- PASS[:] TestRoleFromSubdirectory '
  - o=$(go test -count=1 -v -run '^(TestSlotLock|TestSupervisorReadFirst|TestStats[A-Za-z]*)$' ./internal/engine) && for n in TestSlotLock TestSupervisorReadFirst TestStats TestStatsRelease TestStatsBranches TestStatsText TestStatsCommand; do printf '%s\n' "$o" | grep -q "^--- PASS[:] $n " || exit 1; done && for f in TestSlotLock/remote_test.go TestSupervisorReadFirst/roles_test.go; do b=$(awk -v n="${f%%/*}" 'index($0, "func " n "(") == 1 {p=1} p {print} p && /^}/ {exit}' "internal/engine/${f#*/}") && test -n "$b" && ! printf '%s\n' "$b" | grep -qE 'newRepo|doctored|roled|clone[(]|[.](try|ok|fails|git|write|stage|read|commit)[(]|\b(keys|hooks|releases)\b|Command[(]"koryph"' || exit 1; done
  - export LC_ALL=C && b=$(git merge-base main HEAD) && m=$(git log --format=%H --grep='^refactor(engine)[:] move report, git and settings into packages$' "$b..HEAD") && test -n "$m" && test "$(printf '%s\n' "$m" | wc -l)" -eq 1 && z() { sed -E '/^import [(]/,/^[)]/d; /^import ([a-z]+ )?"/d; s/^[[:space:]]+//; s/[[:space:]]+$//; s/[[:space:]]+/ /g; s/(^|[{ ,(])(Msg|Status)[:] /\1/g; /^(package [a-z]+|\/\/ SPDX-[A-Za-z-]+[:] .*)?$/d; s#(^|[^/.A-Za-z0-9_])(report|git|settings|ksettings)[.]([A-Z])#\1\3#g' | tr '[:upper:]' '[:lower:]'; } && x() { awk -v w="$1" 'BEGIN {p = 0} /^func TestProtected[(]/ {p = 1} p == w {print} p && /^}/ {p = 0}'; } && c=$(git diff --name-status --no-renames "$m^" "$m" -- '*_test.go') && printf '%s\n' "$c" | grep -qE '^A[[:space:]]+internal/settings/settings_test[.]go$' && test -z "$(printf '%s\n' "$c" | grep -vE '^M[[:space:]]+internal/engine/[a-z0-9_]+_test[.]go$|^A[[:space:]]+internal/settings/settings_test[.]go$')" && test "$(git grep -h '^func Test[A-Za-z]*[(]' "$m" -- internal/engine internal/settings | grep -c '^func TestProtected[(]')" -eq 1 && p=$(git show "$m:internal/settings/settings_test.go" | z) && test -n "$p" && test "$p" = "$(git show "$m^:internal/engine/approve_test.go" | x 1 | z)" && for f in $(printf '%s\n' "$c" | sed -n 's/^M[[:space:]]*//p'); do a=$(git show "$m^:$f" | x 0 | z) && test -n "$a" && test "$a" = "$(git show "$m:$f" | x 0 | z)" || exit 1; done
  - b=$(git merge-base main HEAD) && m=$(git log --format=%H --grep='^refactor(engine)[:] move report, git and settings into packages$' "$b..HEAD") && test -n "$m" && test "$(git rev-parse "$m^")" = "$b" && test "$(git rev-parse HEAD^)" = "$m" && test "$(git rev-list --count "$b..HEAD")" -eq 2 && test "$(git rev-list --count --merges "$b..HEAD")" -eq 0 && git grep -q 'os[.]Chdir' "$m" -- internal/settings && git grep -qE '^var flock[[:space:]]' "$m" -- internal/engine && d=$(mktemp -d) && trap 'rm -rf "$d"' EXIT && git archive "$m" | tar -x -C "$d" && (cd "$d" && go build ./... && go vet ./...)
  - s=$(sed -n 's/^size[:] *//p' plans/0172-move-report-git-settings.md) && n=$(git diff --numstat --no-renames "$(git merge-base main HEAD)" HEAD | awk '$3 ~ /[.]go$/ && $3 !~ /_test[.]go$/ {a+=$1} END{print a+0}') && echo "product lines $n of size $s" && test "$n" -le "$s"
  - o=$(go test -count=1 -v -run '^TestNoNetworkClient$' ./internal/engine) && printf '%s\n' "$o" | grep -q '^--- PASS[:] TestNoNetworkClient ' && git diff --quiet "$(git merge-base main HEAD)" HEAD -- go.mod go.sum
  - test "$(grep -oE '^- \[[ x]\] AC[0-9]+' specs/go-structure.md | grep -F '[x]' | tr '\n' ' ')" = '- [x] AC3 - [x] AC4 - [x] AC32 '
  - go test -count=1 -timeout 30m ./...
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0172: move report, git and settings; then the state passed in

Row 2 of the [order of building](../specs/go-structure.md#order-of-building), and a move (F4,
F5). Two commits on the branch, in this order:

1. **The move**: `report`, `git` and `settings` leave `internal/engine` for their own packages,
   with the declarations [F2](../specs/go-structure.md#packages) gives them. Only where code is,
   its exports and its qualifiers change.
2. **The state** (F3): no package variable is set while a command runs, the process's working
   directory changes only in `koryph role`, and the slot lock's probe, `TestRoleOrcaPage`'s
   `readFirst` case and the stats tests take their state as values (F4).

Criteria: AC3 and AC4 in full (ticked here); AC2, AC5 and AC6 for row 2 (each stays open until
rows 3 and 4 hold it too); AC1's "no import cycle after each move"; AC34 at this plan.

**Precondition for approval:** row 1 (0098) is done. Plan 0135 may merge first; it touches
neither `files:` here nor the code measured. If anything else changes `internal/engine` before
approval, measure again as [expected size](#expected-size) says.

```mermaid
flowchart LR
  M0[main] --> C1["commit 1: the move<br/>report, git, settings packages;<br/>engine gains qualifiers only"]
  C1 --> C2["commit 2: the state<br/>git.Repo, report.IO, engine.Build;<br/>no package variable, one chdir"]
  C2 --> T["tests: slot lock probe, readFirst,<br/>stats state, from a subdirectory"]
  T --> S["spec: AC3, AC4 ticked"]
```

## Steps

Format only with `koryph fmt`; `golines` may break a line a qualifier takes past 120 characters.

### Commit 1: the move

Subject: `refactor(engine): move report, git and settings into packages` (verify lines 8 and 9 find
it by that subject). Each name below is the declaration's export: its own name capitalised, except
where the capitalised name would repeat the package ([Go guide](../assets/docs/guides/go.md),
Packages): `git` becomes `git.Run`, `loadConfig` becomes `settings.Load`, `projectTool` becomes
`settings.Tool`. A declaration only its own package uses stays unexported (`configRefuse`, and
`protected`, which only `reachesProtected` and `TestProtected` read).

1. **`internal/report/report.go`**, with a package comment: from `run.go` the statuses `refused`
   and `failed`, `stop` (fields `Msg`, `Status`), `refuse`, `fail`, `run`; `confirm` from
   `push.go`; `printable` from `review.go`. It imports no koryph package.
2. **`internal/git/git.go`**: from `run.go` `git` (as `Run`) and `must`; from `config.go`
   `mainName`, `mainFrom`, `mainBranch`, `mainRef`, `mainID`, `onMain`; from `precommit.go`
   `branch`, `identAuthor`; `commonDir` from `setup.go`; `signingKey`, `requireCleanMain` from
   `approve.go`; `scissors` from `hooks.go`; `signedBy`, `withSigners` from `plan.go` (the map's
   "signers and signing key"). It imports `report` alone.
3. **`internal/settings/settings.go`**: the rest of `config.go` (`eps`, `config`, `skip`,
   `waiver`, `configRefuse`, `loadConfig`, `policy`); `scope` from `hooks.go`; `levels` from
   `roles.go`; `formatter` and `projectTool` from `format.go` (`kinds` stays, typed
   `settings.Formatter`); `matches`, `directOnMain` from `precommit.go`; `protected`,
   `reachesProtected` from `plan.go`; `skillsDir`, `skillsLink` from `skills.go`. It imports
   `report`, `git` and the TOML parser. `TestProtected` moves from `approve_test.go` to
   `internal/settings/settings_test.go` (F4), the only test in that file and the only test file
   the move adds; every other test file the move changes is in `internal/engine`.
4. **`internal/engine`**: the moved declarations are deleted; `run.go` and `config.go`, left
   empty, are removed, and the package comment moves to `approve.go`. Every use gains its
   qualifier and export, and each file its imports. Two qualifier forms the compiler and
   `go vet` need are part of that (F4's "qualifiers"; trialled on a scratch copy of `ff6dac7`).
   **The import name `ksettings`:** `internal/engine` keeps its own `type settings` (the user's
   `tiers.toml`, `roles.go:29`, which no row 2 group takes), and Go refuses an import named
   `settings` in any file of that package ("settings already declared through import of
   package settings"), so every engine file, tests included, imports
   `ksettings "github.com/koryph/koryph/internal/settings"` and writes `ksettings.Load`,
   `ksettings.Config`, ...; renaming engine's type instead would change a declaration that
   does not move, which F4 does not allow. Commit 2's `settings.Load` and `settings.Policy` are
   spelled the same way in `internal/engine`. **Keyed fields:** `go vet`'s composites check
   rejects an unkeyed literal of another package's struct ("report.Stop struct literal uses
   unkeyed fields"), so `stop{...}` at `doctor.go:20` and `stats.go:132`, `178` and `193`
   becomes `report.Stop{Msg: ..., Status: failed}` (lines the qualifier already changes), and
   the three entries of `kinds` (`format.go:35-43`) name `Glob:`, `Check:` and `Write:` (5 lines
   more; `golines` leaves each within 120 characters). One test holds such a literal, `report.Stop` in push_test.go, and it is keyed the same way; line 8 reads `Msg:` and `Status:` as part of the qualifier change.
   Nothing else changes, `loadConfig`'s `os.Chdir` and every package variable included.
5. **Tests in `internal/engine`**: imports and qualifiers only (`refused` as `report.Refused`;
   `stats_test.go`'s `mainName`, `mainFrom`, `mainID` as `git.MainName`, ...; a `settings`
   declaration through `ksettings`). Run `go build ./... && go vet ./...` and the whole suite
   before committing.

### Commit 2: the state

06. **`git.Repo`** (`internal/git`): `type Repo struct` with exported fields `Top`, `Dir`,
    `Common`, `Main`, `MainFrom`, `MainID` and the signing key override, made by
    `Open(dir, signingKey string) *Repo`. `Dir` is the directory the command was called from;
    `Top` is `git rev-parse --show-toplevel` run there, or `Dir` where that fails (today's chdir
    condition); `Common` is the absolute common git directory when git gives it; `Main` and
    `MainFrom` are what `mainBranch` decides today, computed once. The functions of step 2 that
    run git become methods of `*Repo` and run git in `Top`. Where git does not give the common
    directory, the `Repo` keeps git's exit status from that call in `Open`, and `CommonDir`
    without a `Common` fails with the message and status `must` gives today, "git rev-parse
    failed with exit status N" included. `SigningKey` reads the override given to
    `Open` in place of `PLAN_SIGNING_KEY`. `MainName`, `MainBranch` and the package variables go.
07. **`report.IO`** (`internal/report`): `type IO struct { Out, Err io.Writer; Confirm string }`.
    `Run` writes its line to `Err`; `Confirm` takes the token from `IO.Confirm` in place of
    `CONFIRM` and asks on `Err`.
08. **`settings.Load(r *git.Repo)`** and **`settings.Policy(r *git.Repo)`**: no `os.Chdir`; `Load`
    sets `r.MainID` where `loadConfig` sets `mainID` today. The pre-push check's swap of `mainID`
    to a done commit's `Base:` becomes a copy of the `Repo` with that `MainID`, passed to the
    check.
09. **The entry.** `engine.Command(name, args, b Build, stdout, stderr)` and
    `engine.Hook(name, args, stdout, stderr)`; `type Build struct { Assets fs.FS; Stamp, Repository, Release string }` in `engine`, which becomes `cli` in row 4. Each reads once the
    working directory, `CONFIRM`, `OVERSIZE`, `PLAN_SIGNING_KEY` and the user's settings
    directory (`$XDG_CONFIG_HOME/koryph`, else `$HOME/.config/koryph`, as `userSettings` and
    `places` derive it today), opens the `Repo` and makes the `IO`. NOTE and `fmt` paths are made
    absolute against `Dir`, as `filepath.Abs` does today against the same directory.
    `cmd/koryph/main.go` passes `engine.Build{...}`, `os.Stdout` and `os.Stderr`, and assigns no
    engine variable; `Assets`, `Stamp`, `Repository` and `Release` go.
10. **Threading.** Each engine function that read one of these takes it as a parameter or a
    field of a value it already receives (`*git.Repo`, `report.IO`, `Build`'s fields, `oversize`,
    the settings directory). Writes to `os.Stdout`, `os.Stderr` and `fmt.Print*` go to `IO.Out`
    and `IO.Err`; a child whose stream is inherited today gets the same writer, which is
    `os.Stdout` or `os.Stderr` in a run, so `os/exec` still hands it the file itself (F20). A
    relative path or a child that today follows `loadConfig`'s chdir is joined to `Top` or run
    with `cmd.Dir = r.Top`; one that runs before or without `loadConfig` (a job's line, the
    remote job, `koryph hosts`) keeps the process's own directory, which no longer moves.
11. **The slot lock.** `flock` goes; the lock function is a parameter of `remote`, `setHost` and
    `lock`, and `Command` passes `syscall.Flock`.
12. **`role`'s directory.** `os.Chdir(r.Top)` immediately before `syscall.Exec`, the only
    `os.Chdir` in product code, failing with today's "cannot change to the repository's top"
    line.
13. **Tests** (F4: the state step changes each).
    - `remote_test.go`: `TestRemote`'s in-process block (`t.Chdir`, the `flock` swap, the call
      of `remote` and its three subtests) becomes `TestSlotLock`, which uses none of the suite's
      fixtures and does not rely on `TestMain`: its own repository in `t.TempDir()` (`git init -b main`, a Makefile with `TestRemote`'s `probe` target, one commit), git isolated with
      `t.Setenv` (`GIT_CONFIG_GLOBAL`, `GIT_CONFIG_NOSYSTEM`, author and committer), a `nix`
      stub and `HOME`, `XDG_CACHE_HOME` and the pool under the temporary directory, and a lock
      function that records attempts as today. It asserts today's three outcomes: `try` then
      `wait with head ""`; status 0 once the slot is taken; the committed HEAD received.
      `TestRemote`'s end-to-end cases stay.
    - `roles_test.go`: `TestRoleOrcaPage`'s second subtest keeps its assertions on the installed
      pages and drops its `readFirst` clause; `TestSupervisorReadFirst` asserts on
      `assets.FS`'s `roles/supervisor.md` that `readFirst(page, ".koryph/roles/supervisor.md")`
      holds no `.koryph/docs/orca.md`. `TestRoleFromSubdirectory` (AC4): with `roled`'s
      settings and a stand-in that writes `pwd -P` to a file and exits 7, `koryph role` run from
      `docs/user` leaves the checkout's top (symlinks resolved) in the file and exits 7.
    - `stats_test.go`: `collected` passes a fresh `Repo` of `r.dir`, stamp `1.2.3 abc1234` and
      release `1.2.3` into `collectStats`, and `releasesAt` returns the repository's address for
      the tests to pass in; no test assigns a package variable. Where each case lives is row 3's.
    - `review_test.go`: `TestFromSubdirectory` (AC3), each from `docs/user` against the same
      from the top: `koryph status` prints the same; `koryph fmt` with a relative path formats
      that file; `koryph merge` with a relative note merges and the done commit's body is the
      note. `review` with a relative note is `TestReview`'s existing subtest "review run from a
      subdirectory prints the same card" (`../../note.md` from `docs/user` against `note.md` from
      the top, after the subtest before it shows the note on the card); no subtest is added.
14. **The spec.** In `specs/go-structure.md`, AC3 and AC4 become `- [x]`; nothing else changes.

## Expected size

`size: 1630`: the added product lines of the whole diff (F5), as koryph counts them without
renames. No merged plan moves code, so the figure is measured, not compared: a type-checked
count (`go/types` over `internal/engine` at `ff6dac7`) of the declarations that move and the
lines that use them.

| Part                  | Lines  | How                                                                                                                                                                                                    |
| --------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| New packages          | ~580   | 452 lines of moved declarations with their comments (`report` 72, `git` 131, `settings` 249), ~95 for headers, imports and separating blank lines, ~35 for `Repo`, `Open` and `IO`                     |
| The move in `engine`  | ~595   | 465 lines that use a moved declaration outside it (21 files); 57 import lines; 5 lines of `kinds` keyed (step 4); ~70 from `golines` reflowing the 23 such lines a qualifier takes past 120 characters |
| The state in `engine` | ~305   | 89 of 117 functions need the state: ~250 signature, call and print lines the move leaves untouched; ~40 joined paths and child directories; ~15 in `main.go`, the entry and `role`'s chdir             |
| **Whole diff**        | ~1,480 | Range 1,335 to 1,630, the top holding ~10 more reflows for `ksettings.` being a character longer than `settings.`; `size:` takes the top                                                               |

Beside it, as F5 asks: the moves about 1,140 gross, the state step about 340 added lines not
already counted by the move (its ~35 in the new packages and ~305 in `engine`). The order of building's estimate, 900 to 1,250, counted each call
site's qualifier short (see [for the owner](#for-the-owner)). Tests, counted apart: about 13 lines
qualified and `TestProtected`'s 44 moved in commit 1; in commit 2 about +180 (`TestSlotLock`,
`TestSupervisorReadFirst`, `TestFromSubdirectory`, `TestRoleFromSubdirectory`, stats) and −35
(`TestRemote`'s block, the `readFirst` clause).

## Verify lines

| Line | Proves                                                                                                                                                                                                                                                                                                                                                                                           |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 2    | AC1, AC2: the build has no cycle; `report` imports no koryph package, `git` only `report`, `settings` only `git` and `report`                                                                                                                                                                                                                                                                    |
| 3    | AC2: every F2 declaration of these three groups is in its package under its export, `protected` unexported, and none is left in `internal/engine`                                                                                                                                                                                                                                                |
| 4    | AC3, AC5: no product line of any package, and no line of `stats_test.go`, assigns a package variable of its own package (by name, element, field, `++` or `--`; declarations aside); no `flock`; no assignment to another package's variable, through `ksettings` too; one `os.Chdir(` call, in `roles.go`                                                                                       |
| 5, 6 | AC3, AC4: the subdirectory tests pass, `TestReview`'s existing relative-note subtest by name                                                                                                                                                                                                                                                                                                     |
| 7    | AC5 (row 2): the probe, the `readFirst` test and the stats tests pass, and the two new tests name none of the suite's fixtures or the built binary                                                                                                                                                                                                                                               |
| 8    | AC6 (row 2): the move commit's test files are `internal/engine`'s, changed, and `internal/settings/settings_test.go`, added; that file is `TestProtected` as it was, which is nowhere else; each changed file, line for line in order, is as it was once qualifiers (`ksettings.` included), case, white space, imports, package clauses and headers are set aside; a failed step fails the line |
| 9    | F4: the move commit is the branch's first, its parent the merge base, with a commit after it and no merge; it builds and vets on its own (its copy removed on exit) and still holds `loadConfig`'s chdir and `flock`: no state in it                                                                                                                                                             |
| 10   | AC6: the branch's added product lines are within `size:`                                                                                                                                                                                                                                                                                                                                         |
| 11   | AC34: no `net/http` linked; `go.mod` and `go.sum` unchanged                                                                                                                                                                                                                                                                                                                                      |
| 12   | The spec's ticks: AC3, AC4 and row 1's AC32, no other                                                                                                                                                                                                                                                                                                                                            |

Lines 3, 4, 5, 8 and 9 were trialled on scratch clones of `ff6dac7`, and lines 4, 8 and 9 both in
the dev shell (GNU grep, sed and awk) and with macOS's own (and Homebrew's git), with the same
results; lines 3 and 5 in the dev shell only, which the suite needs. At `ff6dac7` each fails. Line 4 fails there on `mainBranch`'s, `loadConfig`'s and the pre-push
check's assignments and on `collected`'s and `releasesAt`'s; with those removed, `flock` gone and
one `os.Chdir(` in `roles.go` it passes, and it fails on a package variable given a value and
assigned in a one-line function, on a stats test assigning a product or a test package variable,
on an element assignment, on `++` in a `var` block's variable, on an assignment in a new package,
on `engine.Stamp` assigned and on a second `os.Chdir(`. Line 8 ran with a stand-in for `git`
serving `ff6dac7`'s tree as the move's parent and a copy with `TestProtected` moved and
`stats_test.go` qualified as the move: it passes, also with a `ksettings.` qualifier and an
aliased import added, and fails with no move commit or two, on `!=` made `==` in either package,
on two lines swapped, on `TestProtected` left in `internal/engine` (as well or instead), on a
changed string, on another test in `settings_test.go`, on a test file elsewhere, on another
alias and on a test file deleted. Line 9 ran on the clone's own history (its subject and the
`os.Chdir` path swapped for an existing commit's): it passes with the move first on the branch
and a commit after it, and fails with a commit before the move, with the move at `HEAD`, without
`flock` and without the `os.Chdir`; `^var flock\b` fails with the Nix and Homebrew git, so the
line uses `[[:space:]]`. Its merge check was run only on history without merges. Line 5 passes
its `TestReview` part at `ff6dac7` and fails with the subtest renamed. Line 3's `protected`
check passes on a private `protected` and fails on an exported one. Step 4's two forms were
trialled on a scratch copy of `ff6dac7`: an unaliased `settings` import fails the build at
`roles.go:29`, the `ksettings` alias builds; unkeyed `report.Stop` and `kinds` literals fail
`go vet` at the seven sites, keyed ones pass it after `golines`. Every line parses as a plain
YAML string equal to its text, passes `sh -n` and holds no `: `.

## Risks

- `go/types` counts lines, not `golines`' reflow; the range carries that.
- Exporting the embedded `formatter` as `Formatter` leaves TOML decoding as it is: the parser
  promotes an anonymous struct's fields either way. `TestTools` covers it.
- `Main` and `MainFrom` are computed when the `Repo` opens, not on first use, and git now runs in
  `Top` before `loadConfig` too; outside a repository `Top` is `Dir`, so results are the same.
  The reviewer checks each git call that runs before `loadConfig` names no relative path.
- The reviewer reads the product moves with `git diff --color-moved`.
- Line 8 lowercases whole lines, string contents included, so a change of case alone inside a
  test string passes it; the reviewer reads the move commit's test diff for one.
- Line 7 searches only the bodies of `TestSlotLock` and `TestSupervisorReadFirst`; a helper
  they call could still use the suite's fixtures or the built binary, and the reviewer reads
  each helper they call.
- Line 4 reads names, not types: a package variable written through a pointer or a function it
  is passed to passes it, and the reviewer checks for one. It names `stats_test.go`, where the
  stats tests are in row 2; row 3, which moves them, names their new place.

## For the owner

1. **Size above the order's estimate.** The table gives row 2 about 900 to 1,250; the measured
   whole diff is about 1,480, because 465 lines of `internal/engine` use a moved declaration
   (176 `refuse` and `fail` calls among them) and each changed line counts as added.
   Recommendation: approve `size: 1630` as F5 directs (the plan states its measure); leave the
   spec's estimate as it is; measure rows 3 and 4 the same way before their approval, as their
   figures were reached the same way.
2. **Exports that are not a capitalised name** (`git.Run`, `settings.Load`, `settings.Tool`, and
   `mainBranch` becoming the field `Repo.Main`): F4 allows "exports"; the Go guide's package rule
   forbids `git.Git` and `settings.LoadConfig`. Recommendation: accept as part of the export.
3. **Where the state travels:** `git.Repo` (the repository and the signing key override),
   `report.IO` (the streams and `CONFIRM`), `engine.Build` at the entry, and `OVERSIZE` and the
   settings directory as parameters. F3 leaves the shape to the plan. Recommendation: accept;
   rows 12 and 13 extend `IO` with progress and diagnostics.
4. **The architecture page** still shows `internal/engine`; the spec gives the page's change to
   no row. Recommendation: row 4, when `internal/engine` is gone.
5. **`TestSlotLock`'s own repository:** it makes a temporary repository with plain git, not the
   suite's fixtures. Recommendation: accept as "needs neither the fixtures nor `TestMain`".
6. **The import name `ksettings` in `internal/engine`** (step 4): engine's own `type settings`
   (`tiers.toml`, `roles.go:29`) stays until the group that holds it moves, and Go refuses a
   `settings` import beside it. The plan reads an import name as part of F4's "qualifiers";
   renaming engine's type would not be a move. Recommendation: accept; the alias goes when
   `internal/engine` does, and the later row that moves engine's `settings` type decides its
   own name then.
7. **Keyed fields in the move** (step 4): seven literals (`report.Stop` four times, `kinds`
   three) gain field names because `go vet` rejects unkeyed literals of another package's
   struct; values are the same. Recommendation: accept as part of the qualifier change, and
   count the 5 extra lines in `size:` as done here.

## Owner answers

The owner answered on 2026-12-16: every recommendation under "For the owner" is accepted as written (size 1630 without amending the spec; the export names; git.Repo, report.IO and engine.Build; the architecture page in row 4; TestSlotLock's own repository). Items 6 (the `ksettings` import name) and 7 (keyed fields in the move commit) are qualifier changes under F4 and follow the same answer.

## Amendment, 2026-12-16

Code review round 1 (research_notes/reviews/0172-code-r1.md) found three defects (a relative signing key read from the caller's directory, a repeated common-directory lookup, and `report.Stop` made an alias) and that lines hand-joined to fit `size:` read worse. The fixes restore `type Stop struct` with keyed fields, also in the one test literal, which line 8 now reads as a qualifier change, and put back the formatter's layout. They bring the measured product lines to 1,661, so `size:` is 1670; the reviewer judged an honest overrun better than compressed code.
