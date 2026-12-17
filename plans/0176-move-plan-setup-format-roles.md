---
issue: none
spec: specs/go-structure.md
status: approved
size: 3370
files:
  - internal/engine/*
  - internal/plan/*
  - internal/setup/*
  - internal/format/*
  - internal/roles/*
  - internal/job/*
  - internal/hook/*
  - internal/release/*
  - internal/settings/*
  - specs/go-structure.md
skills: []
verify:
  - make lint
  - go build ./... && for p in settings:'git report' plan:'git report settings' setup:'git report settings' format:'git report settings' roles:'git plan report settings' job:'git report' hook:'format git plan report settings' release:'git plan report settings'; do n=${p%%:*} && i=$(go list -f '{{join .Imports "\n"}}' "./internal/$n") && test "$(printf '%s\n' "$i" | sed -n 's#^github[.]com/koryph/koryph/internal/##p' | tr '\n' ' ')" = "${p#*:} " || exit 1; done
  - for s in Plan Plan.Listed Plan.Target Read OnMain Parse Slugs FrontMatter RequireSlug RefuseMerged Approved RequireSigned RequireAuthor Check Of RequireRecord DoneRecord Count Count.Product Count.Tests Count.Docs Count.Removed Lines Total; do go doc ./internal/plan "$s" >/dev/null || exit 1; done && for s in InstallHooks HooksInstalled Generate Enter Drift; do go doc ./internal/setup "$s" >/dev/null || exit 1; done && for s in Run Files Lint; do go doc ./internal/format "$s" >/dev/null || exit 1; done && for s in Settings Settings.File Settings.Warnings Settings.Independence UserSettings RequireIndependence Sources Sources.Listed Sources.Wrong Sources.Require ProjectPages Run Guide Guide.Name InstalledGuides SkillsWrong SkillLine; do go doc ./internal/roles "$s" >/dev/null || exit 1; done && for s in Run List Remote SetHost Places Pool VerifyEnv; do go doc ./internal/job "$s" >/dev/null || exit 1; done && for s in PreCommit CommitMsg PrePush PatchAuthor; do go doc ./internal/hook "$s" >/dev/null || exit 1; done && for s in Run Next Check Upgrade Stats CompareVersions VersionNumber PreRelease; do go doc ./internal/release "$s" >/dev/null || exit 1; done && for s in Pin LockFile ObjectID AskFault PinsFault ParseLock ReadLock FetchedGlobs SkillName; do go doc ./internal/settings "$s" >/dev/null || exit 1; done && for s in plan:SlugPattern settings:PinFault roles:ReadFirst release:StatsHelp release:CollectStats release:VersionStats; do ! go doc "./internal/${s%%:*}" "${s#*:}" >/dev/null 2>&1 || exit 1; done && test -z "$(awk -v n='^(slugPattern|requireSlug|plan|readPlan|planOnMain|parsePlan|planSlugs|frontMatter|refuseMerged|approvedPlan|requireSigned|requireAuthor|checkPlan|planOf|requireRecord|doneRecord|count|lines|total|lockFile|objectID|pin|pinFault|askFault|pinsFault|parseLock|readLock|fetchedGlobs|legacyRoles|hookNames|hookCall|hooksPath|readHook|hooksInstalled|installHooks|wrote|generate|enter|drift|exclude|kinds|shebang|format|runFormatter|projectFiles|fmtFiles|lint|docsIndex|settings|userSettings|requireIndependence|tiers|rolePage|rolePages|readFirst|sources|projectPages|instructions|task|role|guide|installedGuides|planGuides|guideIndex|skillsWrong|skillLine|skillName|jobName|runJob|listJobs|jobScript|places|readPool|pool|lock|remote|job|setHost|verifyEnv|secretScan|commitMsg|prePush|patchAuthor|preCommit|checkMain|release|conventional|releaseNext|mergedReleaseTags|nextVersion|versionNumber|releaseTag|identifier|preRelease|compareVersions|koryphReleases|releaseTags|newerRelease|checkRelease|upgrade|stats|[a-z][A-Za-z]*Stats|statsHelp|statsCommand|printStats|reason|fence|codeSpan|link)$' '/^(var|const|type) [(]/ {b = 1; next} b && /^[)]/ {b = 0; next} b && /^\t[A-Za-z_]/ {l = substr($0, 2)} !b && /^(func|type|var|const) [A-Za-z_]/ {l = $0; sub(/^[a-z]+ /, "", l)} l != "" && match(l, /^[A-Za-z_][A-Za-z0-9_]*( *, *[A-Za-z_][A-Za-z0-9_]*)*/) {c = split(substr(l, 1, RLENGTH), q, / *, */); for (i = 1; i <= c; i++) if (q[i] ~ n) print FILENAME ":" FNR ":" $0} {l = ""}' $(ls internal/engine/*.go | grep -v '_test[.]go$'))"
  - k='/^var [(]/ {b = 1; next} b && /^[)]/ {b = 0; next} b && /^\t[A-Za-z_]/ {l = substr($0, 2)} !b && /^var [A-Za-z_]/ {l = substr($0, 5)} l != "" && match(l, /^[A-Za-z_][A-Za-z0-9_]*( *, *[A-Za-z_][A-Za-z0-9_]*)*/) {c = split(substr(l, 1, RLENGTH), q, / *, */); for (i = 1; i <= c; i++) if (q[i] != "_") a[q[i]] = 1} {l = ""} END {for (x in a) {o = o s x; s = "|"}; print o}' && w='FNR == 1 {b = 0} /^(var|const) [(]/ {b = 1; next} b && /^[)]/ {b = 0; next} b || /^(var|const|type|import|package)[[:space:](]/ {next} {t = $0; gsub(/"([^"\\]|\\.)*"|`[^`]*`|\/\/.*/, "\"\"", t)} t ~ "(^|[^.A-Za-z0-9_])(" n ")([[][^]]*[]]|[.][A-Za-z_][A-Za-z0-9_]*)*( *,[^=:]*)? *([-+*/%|&^]|<<|>>|&[\\^])?=([^=]|$)|(^|[^.A-Za-z0-9_])(" n ")([[][^]]*[]]|[.][A-Za-z_][A-Za-z0-9_]*)* *([+][+]|--)" {print FILENAME ":" FNR ":" $0; e = 1} END {exit e}' && f='{{range .GoFiles}}{{$.Dir}}/{{.}} {{end}}' && ps=$(go list ./...) && test -n "$ps" && for p in $ps; do g=$(go list -f "$f" "$p") && n=$(awk "$k" $g) || exit 1; test -z "$n" || awk -v n="$n" "$w" $g || exit 1; done && for q in engine release; do g=$(go list -f "$f{{range .TestGoFiles}}{{$.Dir}}/{{.}} {{end}}" "./internal/$q") && n=$(awk "$k" $g) && test -n "$n" && awk -v n="$n" "$w" "internal/$q/stats_test.go" || exit 1; done && test -z "$(grep -rnE '^var flock[[:space:]]' --include='*.go' internal)" && test -z "$(grep -rnE '(^|[^.A-Za-z0-9_])(engine|git|settings|ksettings|report|plan|setup|ksetup|format|roles|kroles|job|hook|release)[.][A-Z][A-Za-z]*( *,[^=!<>]*)? *=[^=]' --include='*.go' internal cmd)" && test "$(grep -rl 'os[.]Chdir[(]' --include='*.go' internal cmd | grep -v '_test[.]go$')" = internal/roles/roles.go && test "$(grep -c 'os[.]Chdir[(]' internal/roles/roles.go)" -eq 1 && o=$(go test -count=1 -v -run '^(TestFromSubdirectory|TestReview|TestRoleFromSubdirectory)$' ./internal/engine) && for n in TestFromSubdirectory TestReview TestRoleFromSubdirectory; do printf '%s\n' "$o" | grep -q "^--- PASS[:] $n " || exit 1; done && printf '%s\n' "$o" | grep -q '^ *--- PASS[:] TestReview/review_run_from_a_subdirectory_prints_the_same_card '
  - for t in job/TestSlotLock roles/TestSupervisorReadFirst plan/TestGuides release/TestVersionOrder release/TestStats release/TestStatsRelease release/TestStatsBranches release/TestStatsText engine/TestStats; do n=${t#*/} && o=$(go test -count=1 -v -run "^$n\$" "./internal/${t%%/*}") && printf '%s\n' "$o" | grep -q "^--- PASS[:] $n " || exit 1; done && o=$(go test -count=1 -v -run '^TestStatsCommand$' ./internal/engine) && printf '%s\n' "$o" | grep -q '^--- PASS[:] TestStatsCommand ' && printf '%s\n' "$o" | grep -q '^ *--- PASS[:] TestStatsCommand/the_JSON_object_holds_every_figure_the_text_shows ' && j=$(awk '/^\tt[.]Run[(]"the JSON object holds every figure the text shows", / {p = 1} p {print} p && /^\t}[)]$/ {exit}' internal/engine/stats_test.go) && for e in 'DisallowUnknownFields[(][)]' 'InputOffset[(][)]' ' != text'; do printf '%s\n' "$j" | grep -q "$e" || exit 1; done && test -z "$(grep -lE '^func TestMain[(]|cmd/koryph|Command[(]"koryph"|newRepo|doctored|roled|clone[(]' internal/plan/*_test.go internal/roles/*_test.go internal/job/*_test.go internal/release/*_test.go)" && test -z "$(grep -nE '^func TestStats(Release|Branches|Text)[(]|release[.]' internal/engine/stats_test.go)"
  - export LC_ALL=C && b=$(git merge-base main HEAD) && m=$(git log --format=%H --grep='^refactor(engine)[:] move plan, setup, format, roles, job, hook, release$' "$b..HEAD") && test -n "$m" && test "$(printf '%s\n' "$m" | wc -l)" -eq 1 && z() { sed -E '/^import [(]/,/^[)]/d; /^import ([a-z]+ )?"/d; s/^[[:space:]]+//; s/[[:space:]]+$//; s/[[:space:]]+/ /g; /^(package [a-z]+|\/\/ SPDX-[A-Za-z-]+[:] .*)?$/d; s#(^|[^/.A-Za-z0-9_])(plan|setup|ksetup|format|roles|kroles|job|hook|release)[.]([A-Z])#\1\3#g' | tr '[:upper:]' '[:lower:]'; } && x() { awk -v n="$1" -v w="$2" -v v="$3" 'p == 0 && /^\/\// {c = c $0 "\n"; next} p == 0 && ($0 ~ ("^func (" n ")[(]") || v && /^var [(]/) {p = 1; if (w) printf "%s", c; c = ""} p == 0 {if (!w) printf "%s%s\n", c, $0; c = ""; next} w {print} /^[)}]$/ {p = 0} END {if (!w) printf "%s", c}'; } && y() { case $1 in remote) echo TestSlotLock;; roles) echo TestSupervisorReadFirst;; releasenext) echo TestVersionOrder;; guides) echo 'guideLinks|TestGuides';; *) echo '-';; esac; } && c=$(git diff --name-status --no-renames "$m^" "$m" -- '*_test.go') && test -z "$(printf '%s\n' "$c" | grep -vE '^M[[:space:]]+internal/engine/[a-z0-9_]+_test[.]go$|^M[[:space:]]+internal/settings/settings_test[.]go$|^A[[:space:]]+internal/(plan/guides|roles/roles|job/remote|release/releasenext|release/stats)_test[.]go$')" && test "$(printf '%s\n' "$c" | grep -c '^A')" -eq 5 && test "$(git grep -h '^func Test[A-Za-z]*[(]' "$m" -- internal | grep -cE '^func (TestSlotLock|TestSupervisorReadFirst|TestGuides|TestVersionOrder|TestStatsRelease|TestStatsBranches|TestStatsText)[(]')" -eq 7 && for f in job/remote:engine/remote roles/roles:engine/roles release/releasenext:engine/releasenext; do a=$(git show "$m:internal/${f%%:*}_test.go" | z) && test -n "$a" && test "$a" = "$(git show "$m^:internal/${f#*:}_test.go" | x "$(y "${f##*/}")" 1 0 | z)" || exit 1; done && F=$(git show "$m^:internal/engine/budget_test.go" | awk '/^\t\/\// {c = c $0 "\n"; next} /^\tcodeFence = / {printf "%s%s\n", c, $0} {c = ""}') && test -n "$F" && a=$(git show "$m:internal/plan/guides_test.go" | z) && test -n "$a" && test "$a" = "$(git show "$m^:internal/engine/guides_test.go" | x 'guideLinks|TestGuides' 1 1 | F="$F" awk '{print} !d && /^var [(]$/ {printf "%s\n", ENVIRON["F"]; d = 1}' | z)" && for f in $(printf '%s\n' "$c" | sed -n 's/^M[[:space:]]*//p' | grep -vE '/(stats|settings)_test[.]go$'); do g=${f##*/} && g=${g%_test.go} && v=0 && test "$g" != guides || v=1; a=$(git show "$m^:$f" | x "$(y "$g")" 0 "$v" | z) && test -n "$a" && test "$a" = "$(git show "$m:$f" | z)" || exit 1; done && a=$(git show "$m^:internal/settings/settings_test.go" | z) && test -n "$a" && test "$a" = "$(git show "$m:internal/settings/settings_test.go" | x TestLockDiagnostic 0 0 | z)"
  - b=$(git merge-base main HEAD) && m=$(git log --format=%H --grep='^refactor(engine)[:] move plan, setup, format, roles, job, hook, release$' "$b..HEAD") && s=$(git log --format=%H --grep='^refactor(engine)[:] pass the build as its fields$' "$b..HEAD") && test -n "$m" && test -n "$s" && test "$(git rev-parse HEAD)" = "$m" && test "$(git rev-parse "$m^")" = "$s" && test "$(git rev-parse "$s^")" = "$b" && test "$(git rev-list --count "$b..HEAD")" -eq 2 && test "$(git rev-list --count --merges "$b..HEAD")" -eq 0 && l=$(git diff --name-only --no-renames "$b" "$s") && test -z "$(printf '%s\n' "$l" | grep -v '^internal/engine/[a-z0-9_]*[.]go$')" && t=$(git diff --numstat --no-renames "$b" "$s" -- '*_test.go') && test "$t" = "$(printf '1\t1\tinternal/engine/stats_test.go')" && u=$(git diff -U0 --no-renames "$b" "$s" -- '*_test.go') && test "$(printf '%s\n' "$u" | grep -cE '^[-+][[:space:]]return collectStats[(]git[.]Open[(]r[.]dir, ""[)], ')" -eq 2 && test -z "$(git grep -nE '^func (generate|enter|drift|koryphReleases|releaseTags|newerRelease|checkRelease|upgrade|collectStats|statsCommand|printStats)[(].*[ (]Build[,)]' "$s" -- internal/engine)" && d=$(mktemp -d) && trap 'git worktree remove --force "$d"' EXIT && git worktree add -q --detach "$d" "$s" && (cd "$d" && go build ./... && go vet ./...)
  - s=$(sed -n 's/^size[:] *//p' plans/0176-move-plan-setup-format-roles.md) && test -n "$s" && b=$(git merge-base main HEAD) && d=$(git diff --numstat --no-renames "$b" HEAD) && n=$(printf '%s\n' "$d" | awk '$3 ~ /[.]go$/ && $3 !~ /_test[.]go$/ {a+=$1} END{print a+0}') && echo "product lines $n of size $s" && test "$n" -le "$s"
  - o=$(go test -count=1 -v -run '^TestNoNetworkClient$' ./internal/engine) && printf '%s\n' "$o" | grep -q '^--- PASS[:] TestNoNetworkClient ' && git diff --quiet "$(git merge-base main HEAD)" HEAD -- go.mod go.sum
  - test "$(grep -oE '^- \[[ x]\] AC[0-9]+' specs/go-structure.md | grep -F '[x]' | tr '\n' ' ')" = '- [x] AC2 - [x] AC3 - [x] AC4 - [x] AC5 - [x] AC32 '
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0176: move plan, setup, format, roles, job, hook and release

Row 3 of the [order of building](../specs/go-structure.md#order-of-building), and a move (F4,
F5). Two commits on the branch, in this order:

1. **The build's fields**: the functions of `setup` and `release` that take `engine.Build` take
   the fields they read, so neither group needs `internal/engine` (F2, F3). No behaviour changes.
2. **The move**: `plan`, `setup`, `format`, `roles`, `job`, `hook` and `release` leave
   `internal/engine` for their own packages, `plan` with the declarations
   [F2](../specs/go-structure.md#packages) gives it, `koryph stats` with `release`, and the
   skills' lock reader that three of them read into `settings` (owner question 10). Only where
   code is, its exports and its qualifiers change; the tests change as F4 allows.

Criteria: AC2 and AC5 in full (ticked here); AC1's "no import cycle after each move" and its
import direction for these seven groups; AC6 for row 3 (open until row 4 holds it too); AC3 and
AC4 kept; AC34 at this plan.

**Precondition for approval:** 0172 is done (`f5d7afe`) and 0173 is done (`e1785a2`). Measured
on main at `e1785a2`. 0173 added `skillfetch.go` and changed `approve.go`, `format.go`,
`plan.go`, `precommit.go`, `review.go` and `skills.go`; this plan names code by symbol, not
line, and if anything else changes `internal/engine` before approval, measure again as
[expected size](#expected-size) says.

```mermaid
flowchart LR
  M0[main] --> C1["commit 1: the build's fields<br/>setup and release take Assets, Stamp,<br/>Repository, Release as values"]
  C1 --> C2["commit 2: the move<br/>plan, setup, format, roles, job, hook,<br/>release packages; the lock reader to settings;<br/>engine gains qualifiers"]
  C2 --> T["tests: four move with their code;<br/>stats tests into release, split"]
  T --> S["spec: AC2, AC5 ticked"]
```

## Steps

Format only with `koryph fmt`; `golines` may break a line a qualifier or a parameter takes past
120 characters.

### Commit 1: the build's fields

Subject: `refactor(engine): pass the build as its fields` (line 7 finds it by that subject).
`setup` and `release` sit below `cli`, where `Build` goes in row 4, and import nothing above
them, so a function of theirs cannot take `engine.Build` (owner question 1).

1. **`setup.go`**: `generate(r, assets fs.FS, stamp, top, what, why string)`,
   `enter(r, o, assets fs.FS, stamp string)`, `drift(assets fs.FS, stamp, dir string)`.
2. **`outdated.go`, `upgrade.go`, `stats.go`**: `koryphReleases(r, repository, what)`,
   `releaseTags(r, repository, what, command)`, `newerRelease(running, newest)`,
   `checkRelease(r, o, repository, running)`, `upgrade(r, o, repository, v)`,
   `collectStats(r, stamp, repository, running)`, `statsCommand(o, stamp, repository, running, args, run)`, `printStats(r, o, stamp, repository, running, asJSON)`; `running` is
   `Build.Release`, the running version, empty in a development build. `collectStats`'s comment
   names its new parameters in place of `b`.
3. **Callers**: `Command`, `merge`'s `rebaseAndVerify` and `doctor` pass `b.Assets`, `b.Stamp`,
   `b.Repository` and `b.Release`; `stats_test.go`'s `collected` passes the three strings, the
   one test line this commit changes (line 7 holds it to that line). `Build` stays in
   `engine`, the entry's value. Nothing else changes.

### Commit 2: the move

Subject: `refactor(engine): move plan, setup, format, roles, job, hook, release` (69
characters; the commit hook refuses a subject over `commit.subject_max`, 72 by default; lines 6
and 7 find it by that subject). Each package gets a package
comment. Each moved name is its export where another group or the end-to-end suite uses it: its
own name capitalised, except where that would repeat the package or a field, as in 0172 (owner
question 2). A declaration only its own package uses stays unexported. Whole files keep their
names in their new package. Within the new packages `settings` is imported without an alias.

04. **`internal/plan`** (imports `report`, `git`, `settings` and the YAML parser):
    - `plan.go`: all of `plan.go`, with `checkPlan` from `precommit.go`. Exports: the type `plan`
      as `Plan`; its method `size` as `Target`, as the field `Size` holds the name; `listed` as
      `Listed`; `readPlan` as `Read`, `planOnMain` as `OnMain`, `parsePlan` as `Parse`,
      `planSlugs` as `Slugs`, `approvedPlan` as `Approved`, `checkPlan` as `Check`;
      `FrontMatter`, `RequireSlug`, `RefuseMerged`, `RequireSigned`, `RequireAuthor`.
      `slugPattern` stays unexported. `Plan`'s field `Pins`, added by 0173, holds `settings.Pin`
      (step 11).
    - `record.go`: `planOf` (as `Of`) and `requireRecord` from `push.go`, `doneRecord` from
      `approve.go`.
    - `lines.go`: the counted lines from `review.go`: `count` as `Count` with fields `Product`,
      `Tests`, `Docs`, `Removed`; `Lines`, which leaves out the fetched skills' files through
      `settings.FetchedGlobs`; `Total`.
05. **`internal/setup`** (`report`, `git`, `settings`): `setup.go`. Exports `InstallHooks`,
    `HooksInstalled`, `Generate`, `Enter`, `Drift`.
06. **`internal/format`** (`report`, `git`, `settings`): `format.go`. Exports `format` as `Run`,
    with the parameter `fetched` 0173 gave it, `fmtFiles` as `Files`, `Lint`; `kinds` stays
    unexported. `Files` and `Lint` read the lock through `settings.FetchedGlobs`, so no signature
    changes.
07. **`internal/roles`** (`report`, `git`, `settings`, `plan`, the TOML and YAML parsers):
    - `roles.go`: all of it, its one `os.Chdir` included. Exports: the type `settings` as
      `Settings` with `File`, `Warnings` and the method `Independence`; `File` and `Warnings`
      carry `toml:"-"`. `userSettings` decodes `tiers.toml` into this struct, and the TOML
      decoder fills any exported field whose name matches a key, case aside, while it skips
      unexported ones. Untagged, a `file` or `warnings` key in `tiers.toml` would be decoded
      into them, so it would not be among the undecoded keys `userSettings` refuses, and it would
      replace the path or warnings the diagnostics print (trialled: untagged, `file = "/x"`
      replaced the path and no key was left undecoded; tagged, both stayed undecoded). The tag
      keeps the decoding as it is: a behaviour F4 does not let a move change. `UserSettings`,
      `RequireIndependence`, `ProjectPages`, `role` as `Run`; the type `sources` as `Sources`
      (`ProjectPages` returns it and `doctor` reads it) with `Listed`, `Wrong` and `Require`.
      `rolePages`, `rolePage` and `readFirst` stay unexported.
    - `guides.go`: all of it. Exports: the type `guide` as `Guide` with `Name`;
      `InstalledGuides`, `SkillsWrong`, `SkillLine`. `skillsWrong` reads `settings.SkillName`
      (step 11).
08. **`internal/job`** (`report`, `git`): `job.go`, with `verifyEnv` from `merge.go`; `remote.go`.
    Exports `runJob` as `Run`, `listJobs` as `List`, `Remote`, `SetHost`, `Places`, `Pool`,
    `VerifyEnv`.
09. **`internal/hook`** (`report`, `git`, `settings`, `plan`, `format`): `hooks.go` but `Hook`;
    `precommit.go` but `checkPlan`; `preCommit` passes `settings.FetchedGlobs` to `format.Run`.
    Exports `PreCommit`, `CommitMsg`, `PrePush`, `PatchAuthor`.
    `Hook` stays in `engine`'s `hooks.go`: like `Command`, it is the entry, which row 4 puts in
    `cli`, so `cmd/koryph/main.go` does not change.
10. **`internal/release`** (`report`, `git`, `settings`, `plan`): `release.go`, `releasenext.go`,
    `outdated.go`, `upgrade.go`, `stats.go`. Exports `release` as `Run`, `releaseNext` as
    `Next`, `checkRelease` as `Check`, `Upgrade`, `statsCommand` as `Stats`, and for `doctor`'s
    Orca checks `CompareVersions`, `VersionNumber`, `PreRelease`. `stats`, its groups' types,
    `statsHelp` and `collectStats` stay unexported.
11. **`internal/settings`** (imports unchanged: `report`, `git`, the TOML parser): a new
    `lock.go` with the lock reader from `skillfetch.go`, which `format`, `plan` and `hook` all
    read, and `settings` is the one group below all three (F2's rule; owner question 10):
    `lockFile` as `LockFile`, `objectID` as `ObjectID`, the type `pin` as `Pin` (its fields and
    tags as they are), `pinFault`, `askFault` as `AskFault`, `pinsFault` as `PinsFault`,
    `parseLock` as `ParseLock`, `readLock` as `ReadLock`, `fetchedGlobs` as `FetchedGlobs`; and
    `skillName` from `skills.go` as `SkillName`, which `askFault`, `roles`' `skillsWrong` and
    `doctor`'s `checkSkill` read. `pinFault` stays unexported. The rest of `skillfetch.go`,
    `writeLock` and `checkPins` among it, stays in `engine`: the `koryph skill` commands are
    not among row 3's groups.
12. **`internal/engine`**: the moved declarations are deleted, and the files left empty
    removed. Every use gains its qualifier and export, each file its imports. **Import names:**
    the end-to-end suite declares `var roles` (`roles_test.go`) and `func setup`
    (`precommit_test.go`, the `TestMain` fixture) in the package, and Go refuses an import of
    the same name in any file of it ("roles already declared through import of package roles",
    trialled), so every engine file imports `kroles` and `ksetup`, as `ksettings` in 0172
    (owner question 3). No literal of a moved struct is written unkeyed in engine's code.
    `skillfetch.go` and `skills.go` gain `plan.` and `ksettings.` qualifiers like the rest; a
    comment keeps its words, so "pin" in prose stays "pin".
13. **Tests that move with their code** (F4), each in the package's own test file, as it was,
    with its package clause, imports and qualifiers:
    - `TestSlotLock` (`remote_test.go`) to `internal/job/remote_test.go`;
    - `TestSupervisorReadFirst` (`roles_test.go`) to `internal/roles/roles_test.go`;
    - `TestVersionOrder` (`releasenext_test.go`) to `internal/release/releasenext_test.go`;
    - the test of all guides, `TestGuides`, with `guideLinks` and the `var` block they read
      (`guides_test.go`), to `internal/plan/guides_test.go`. `guideLinks` reads `codeFence`,
      which `budget_test.go` declares and keeps; its comment and line are copied as the first
      entry of that `var` block (owner question 4).
14. **The stats tests** (F4's second exception):
    - `internal/release/stats_test.go`: `TestStatsRelease`, `TestStatsBranches`, `TestStatsText`
      and every in-process assertion of `TestStats`, with `jsonIs`, `encoded` and `offMain`.
      Their repositories are made there, with plain git isolated as `TestSlotLock` isolates it,
      holding the files whose lines the cases count (the Makefile line and the trust files the
      suite's repository holds), so each expected figure stays; `history` and `releasesAt` are
      made the same way. No test there builds or runs the binary.
    - A case that also runs the binary is split, under the same subtest name: the in-process
      half to `release`, the binary's half stays in `internal/engine`'s `TestStats`, comparing
      `koryph stats --json` with `koryph doctor`'s total, with the merge record's `Total:`, and
      with `koryph status`'s listing, and keeping its assertions on `koryph status`'s output.
      In `release` the done commit is made by plain git in place of `koryph merge`.
    - `TestStatsCommand` stays, naming no declaration of `stats.go`, and asserts the same
      through the command's output alone (F4): `-h` is compared with the help's text written
      in the test. Engine's stats test declares one test-local mirror of the public JSON
      format, every object and field of `koryph stats --json` with its JSON name and
      `omitempty` as the output has them, and a test-local function that writes that mirror as
      the public text format (the groups, labels and lines `koryph stats` prints). Every case
      of `TestStats` and `TestStatsCommand` that decodes the binary's JSON decodes it into the
      mirror. "the JSON object holds every figure the text shows" keeps, under its name, every
      assertion it makes on the binary today: the JSON decodes with `DisallowUnknownFields`,
      only the encoder's newline follows the one object (`InputOffset`), the exit is 0 with
      nothing on standard error, and the mirror written as text equals `koryph stats`' text
      (`!= text`). It adds one: the mirror encoded again equals the binary's JSON byte for
      byte, so a figure the binary leaves out fails it, as the strict decode into `stats` fails
      on a figure the binary adds. `release` keeps the in-process round trip through `text` as
      well. Line 5 runs the subtest by name and finds those three assertions in it.
15. Run `go build ./... && go vet ./...` and the whole suite before committing.
16. **The spec.** In `specs/go-structure.md`, AC2 and AC5 become `- [x]`; nothing else changes.

## Expected size

`size: 3370`: the gross added product lines of the whole diff (F5), as koryph counts them,
without renames. Measured, not compared: a type-checked count (`go/types` over `internal/engine`
at `e1785a2`) of the declarations that move, the lines outside them that gain a qualifier or an
export, the imports each new or changed file needs and the lines that pass 120 characters; and
commit 1 made on a scratch copy of `e1785a2`, built, vetted and formatted. 0173 adds about 170
lines to the measure of `3f296f4` (3,085): the lock reader that moves to `settings` (100 lines),
the lines it added to moved code (about 13), and `skillfetch.go`'s and `skills.go`'s qualifiers.

| Part                   | Lines  | How                                                                                                                                                                                                                                                                                          |
| ---------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Moved declarations     | ~2,755 | 2,647 lines of declarations with their comments (`plan` 302, `setup` 177, `format` 198, `roles` 590, `job` 346, `hook` 247, `release` 687, `settings`' lock reader 100) and the ~108 blank lines between them                                                                                |
| New files' heads       | ~345   | 17 files, `settings/lock.go` among them: SPDX, package clause and imports, 332 by each file's measured imports; 7 package comments                                                                                                                                                           |
| Commit 1 in moved code | ~5     | Its changed lines move anyway; `golines` breaks `statsCommand`'s signature (+5, trialled). Commit 1 alone is +49 and -43, 48 of them added product lines (remade on `e1785a2`)                                                                                                               |
| `internal/engine`      | ~150   | 122 lines that use a moved declaration or a field or method made exported (`skillfetch.go` 29, `approve.go` 23, `merge.go` 21, `doctor.go` 19, `review.go` 9, `orca.go` 9, `skills.go` 6, `hooks.go` 5, `push.go` 1); 21 import lines; ~8 from `golines` reflowing the 4 such lines past 120 |
| **Whole diff**         | ~3,255 | Range 3,200 to 3,370: the low end has fewer files in `plan`; the top holds more reflows and review fixes, which put 0172 31 lines over its measure; `size:` takes the top                                                                                                                    |

The order of building's estimate, 2,750 to 3,450, holds. Tests, counted apart: about 255 lines
of the four moved tests with their heads; about 510 in `release`'s stats tests (about 430 moved,
about 80 of repositories and heads); in `internal/engine` about 205 lines added to `TestStats`
and `TestStatsCommand` (about 95 of them the mirror of the JSON format and its text writer) and
about 650 removed, and 4 qualified lines in `guides_test.go`; commit 1 changes one test line.
0173's tests (`skillfetch_test.go`, `skills_test.go`, `merge_test.go`) run the binary and name
no moved declaration, so they do not change.

## Verify lines

| Line | Proves                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| ---- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2    | AC1: the build has no cycle, and each new group, and `settings` with the lock reader, imports exactly the groups the map puts above it (`settings` only `git` and `report`; `job` the same; `hook` `format` and `plan` too); a `go list` that fails fails the line before its output is read                                                                                                                                                                                     |
| 3    | AC2: every export of steps 4 to 11 is in its package, `slugPattern`, `pinFault`, `readFirst`, `statsHelp`, `collectStats` and the stats types are not exported, and no moved declaration is left in `internal/engine`'s product code, at top level or in a grouped `const (`, `var (` or `type (` block, each name of a list counted                                                                                                                                             |
| 4    | AC3, AC4: 0172's line 4, with both stats tests, engine's and `release`'s, checked against their own package's variables, the new packages and their engine import names among the qualifiers, and the one `os.Chdir(` in `internal/roles/roles.go`; then 0172's lines 5 and 6: `TestFromSubdirectory`, `TestReview` with its subtest run from a subdirectory, and `TestRoleFromSubdirectory` pass by name                                                                        |
| 5    | AC5, AC6, F4: the moved tests pass in their packages, as do both halves of `TestStats` and `TestStatsCommand`, whose subtest "the JSON object holds every figure the text shows" passes by name and holds the strict decode, the one-object check and the comparison with the binary's text; no test of `plan`, `roles`, `job` or `release` has a `TestMain`, builds or runs the binary or names the suite's fixtures; engine's stats test holds no moved test and no `release.` |
| 6    | AC6 (row 3): the move commit's test files are engine's, changed, and the five added; each moved test is what it was, nowhere else; each other changed engine test file is what it was less the moved tests, once qualifiers, case, white space, imports and headers are set aside; the stats tests aside                                                                                                                                                                         |
| 7    | F4, F5: the branch is commit 1 then the move at `HEAD`, no merge; commit 1 touches only `internal/engine`'s Go files, changes one test line, `collected`'s call of `collectStats`, leaves no function of steps 1 and 2 taking `Build`, and builds and vets on its own                                                                                                                                                                                                            |
| 8    | AC6: the branch's added product lines are within `size:`; a `git merge-base` or `git diff` that fails fails the line before its output is counted                                                                                                                                                                                                                                                                                                                                |
| 9    | AC34: no `net/http` linked; `go.mod` and `go.sum` unchanged                                                                                                                                                                                                                                                                                                                                                                                                                      |
| 10   | The spec's ticks: AC2, AC5 added to AC3, AC4 and AC32                                                                                                                                                                                                                                                                                                                                                                                                                            |

Every line parses as a plain YAML string equal to its text, holds no `: ` and passes `sh -n`
under macOS `sh` and `nix develop --command sh -c`. Round 1's trials ran under
`nix develop --command sh -c` on scratch copies of `f5d7afe`. Round 2's trials of the changed
lines (2, 4 to 8) ran under both shells on `mktemp -d` copies of main at `3f296f4`. Round 3's
trials of the lines 0173 changed (2 and 3) ran under both shells on `mktemp -d` copies of main
at `e1785a2`, one with commit 1 and the lock reader moved to `settings` as step 11 says. No
commit was made for any, so the branch's history came from a stand-in for `git`, as in 0172.

- At main lines 2 to 8 and 10 fail; line 9 passes, as it must on main.
- Line 2 passes on a stand-in `go` whose packages import as the map says, and fails with `hook`
  not importing `format`, with `job` importing `settings`, with `plan` importing `roles` and
  (round 2) with `go list` printing the map's imports and exiting 1, which the line before
  round 2 passed. Round 3: its `settings` entry passes at main and on the trial with the lock
  reader in `settings`; the whole line fails at main, passes on the stand-in with `settings`
  importing `git` and `report`, and fails with `settings` importing `plan`, with it importing
  `git` alone, and with `go list` exiting 1.
- Line 3: its leftover check, run on the files that stay, lists exactly the moved declarations
  of `approve.go`, `hooks.go`, `merge.go`, `push.go`, `review.go` and `skills.go` and nothing
  else; `go doc` finds a field and a method by `Type.Name`, and fails on an unexported name
  asked for by its export. Round 3: at `e1785a2` the leftover check lists also the lock
  reader of `skillfetch.go` and `skillName` of `skills.go`, and on the trial with the lock
  reader in `settings` neither; the `settings` exports pass on that trial and fail at main;
  the check that `pinFault` is unexported passes on the trial and fails with it exported.
  Round 4 (review r3: the `grep` missed a name in a grouped block): the leftover check is an
  `awk` over top-level declarations and the bodies of `const (`, `var (` and `type (` blocks,
  each name of a list such as `var a, b` checked. At `e1785a2` it lists the same 120 lines the
  `grep` did, `fence`, `codeSpan` and `link` in `format.go`'s `var (` among them, and fails;
  on the settings trial it lists none of the lock reader; it fails on `lockFile` in a
  `const (` block, on `skillName` in a `var (` block and on `objectID` second in
  `var other, objectID`, which the `grep` passed.
- Line 4 passes on a tree with a `release` package and one `os.Chdir(` in
  `internal/roles/roles.go`, the named AC3 and AC4 tests run for real, and fails on a release test
  or product line assigning its package variable, on `release.X =` and `kroles.X =` in engine,
  on a second `os.Chdir(` in `roles` and on one left in engine. Round 2: it fails on engine's
  `stats_test.go` assigning the suite's `releases` (the line before round 2 passed it), on
  `release`'s assigning its own, and on `TestReview`'s subtest renamed.
- Line 5's checks of the test files pass on the trial's moved tests and fail at `f5d7afe` on the
  three stats tests in engine. Round 2: its `TestStatsCommand` part passes at main and fails
  with the subtest renamed, with `DisallowUnknownFields()` taken out and with `!= text` made a
  check that the text is not empty.
- Line 6 ran with a stand-in for `git` serving `f5d7afe` with commit 1 as the move's parent and a
  copy with the four tests moved, `codeFence` copied and `guides_test.go` qualified as the move:
  it passes, and fails on a changed string in `TestSlotLock`, two lines of `TestGuides` swapped,
  `TestVersionOrder` left in engine as well, another test file added, `codeFence` copied last
  or not at all, `!=` made `==` in engine's `guides_test.go`, `TestStatsText` left in engine,
  an engine test file deleted, another qualifier, and no move commit or two. Round 2: with
  the new subject, its search finds the move commit, and fails on one with round 1's subject.
- The new subject passes the commit hook built from main (69 characters); round 1's, 86, is
  refused for passing 72.
- Line 7 ran with a stand-in history and the real `git grep` and `git worktree`: it passes, the
  worktree removed after, and fails with `Build` still taken at commit 1 (`f5d7afe`'s tree), the
  move not at `HEAD`, a commit between, a commit before commit 1, three commits, a merge, a new
  package in commit 1, and either commit missing. Round 2, with commit 1 remade on main as the
  stand-in's first commit: it passes, and fails on the move with round 1's subject, on commit 1
  also deleting `TestRoleFromSubdirectory` (the line before round 2 passed it), and on commit 1
  also changing an assertion of `TestStatsCommand`.
- Line 8 passes on commit 1's diff (50 product lines of 3200), and fails with `size: 40`, with
  no plan file (main), and with `git diff` failing, which the line before round 2 passed as
  "product lines 0". Round 3: unchanged; commit 1 remade on `e1785a2` adds 48 product lines.
- Commit 1 was made on scratch copies of `f5d7afe`, of `3f296f4` and of `e1785a2`: it builds,
  vets and is `golines`-clean (on `e1785a2`, after `golines` breaks `statsCommand`'s signature).

## Risks

- Verify line 3 reads Go text with awk, not a parser. A raw string with a line that begins `const (`, `var (` or `type (` would make it treat what follows as a group and could hide a leftover declaration. No file it reads has such a string today, and the reviewer reads the move commit's diff for a declaration left behind.

- `go/types` counts lines, not `golines`' reflow or a reviewer's fixes; the range carries both.

- Line 6 lowercases whole lines, string contents included, so a change of case alone passes
  it; the reviewer reads the move commit's test diff for one.

- The stats tests are exempt from line 6 by F4; the reviewer checks each case of `TestStats`,
  `TestStatsRelease`, `TestStatsBranches` and `TestStatsText` asserts what it did, in `release`
  or, for the binary's half, in the suite.

- The mirror and its text writer copy the public formats of `koryph stats` into engine's test;
  a change to either format changes both `stats.go` and the mirror. They are the formats a
  user reads, so the suite should break when they change.

- `commitMsg` declares a local `plan` on the line that reads `readPlan`, to become `plan.Read`; it
  compiles, as the local's scope starts after that line, and F4 leaves the name.

- Line 5 greps the new packages' tests for the suite's fixture names; a helper under another
  name could still build the binary, and the reviewer reads each helper the release tests call.

- The reviewer reads the product moves with `git diff --color-moved`.

## For the owner

01. **The build's fields (commit 1).** `engine.Build` is the entry's value (0172), and `setup` and
    `release`, below `cli`, cannot import it. Recommendation: commit 1 passes the fields each
    function reads as parameters (F3 allows "a parameter or a field of a value passed in"), and
    `Build` stays in `engine` for row 4's `cli`. Alternative: `Build` moves to `report` beside
    `IO` in the move commit (a pure move, one commit), though `report` holds no build facts.
02. **Exports that are not the capitalised name**, as 0172's accepted answer 2: `plan.Read`,
    `OnMain`, `Parse`, `Slugs`, `Approved`, `Check`, `Of`; `format.Run`, `Files`; `job.Run`,
    `List`; `roles.Run`; `release.Run`, `Next`, `Check`, `Stats`; `Plan.Target` for the method
    `size`, which the field `Size` blocks; and `plan.Plan` for the type, as Effective Go's
    `ring.Ring`. Also exported though no other group names them: `roles.Sources` and
    `roles.Guide`, which other groups receive and read. Recommendation: accept.
03. **Import names `kroles` and `ksetup` in `internal/engine`** (step 12), for the same reason as
    `ksettings`. Recommendation: accept as qualifiers under F4; they go with `internal/engine` in
    row 4.
04. **`codeFence` copied into `plan`'s test** (step 13): `TestGuides` moves with `frontMatter` as
    F4 says, and its `guideLinks` reads `codeFence`, which the budget test in the suite keeps.
    Recommendation: accept the one copied declaration; line 6 allows it, first in the moved
    `var` block, and nothing else.
05. **AC2 ticked here.** After this plan every declaration of F2's table is in its group, before
    `workflow` and `doctor`, which use them, move; row 4 moves none of them. Recommendation: tick
    it here.
06. **The stats tests' new repositories** (step 14): `release`'s tests make their repositories
    with plain git, holding the counted files the suite's repository holds so the figures stay;
    the binary's halves keep their subtest names in the suite; `TestStatsCommand` compares `-h`
    with the help's text written in the test. Recommendation: accept as F4's second exception.
07. **`Hook` stays in `engine`** (step 9) as the entry beside `Command`, for row 4's `cli`.
    Recommendation: accept.
08. **A mirror of `koryph stats`' formats in the suite** (step 14): F4 keeps the binary's
    assertion in the suite "through the command's output alone", and the existing one decodes
    into `stats` and compares its `text` with the binary's text. Recommendation: accept a
    test-local mirror of the JSON format and a test-local writer of the text format (about 95
    test lines), so the suite still proves the binary's JSON is strict, complete and the same
    figures as its text. Alternative: export `release.Stats`' type and its text for the suite;
    that adds exports only a test reads and a `release.` import to the stats test, which F4's
    wording rules out.
09. **`toml:"-"` on `Settings.File` and `Settings.Warnings`** (step 7): a struct tag added in a
    move. Without it the export lets `tiers.toml` set them, a change of behaviour F4 forbids.
    Recommendation: accept as part of the export. Alternative: keep the fields unexported
    behind methods `File()` and `Warnings()`; no tag, but two methods and their comments, and
    every reader in `doctor` and `orca` calls them.
10. **The lock reader in `settings`** (step 11, new since 0173): `format`'s `fmtFiles` and
    `lint`, `plan`'s `lines` and `hook`'s `preCommit` call `fetchedGlobs`, and `Plan.Pins`
    holds a `pin`; `fetchedGlobs` reads the lock through `readLock`, `parseLock`, `pinsFault`,
    `pinFault` and `askFault`, which reads `skillName`. F2's table does not name them, and
    `format` and `plan` import neither each other nor `engine`. Recommendation: by F2's rule, a
    declaration two groups use goes to the lower one, so the chain and `skillName` go to
    `settings`, the one group below `format`, `plan` and `hook`, with `pin` as `Pin`, and
    `lockFile`, `objectID`, `askFault`, `pinsFault`, `parseLock`, `readLock`, `fetchedGlobs` and
    `skillName` exported; `settings` already holds the skills' paths and `skill.sources`, and its
    imports do not change. Pure moves, no signature changes; `skillName` goes there instead of
    `roles`, where step 7 put it before 0173. Trialled on `e1785a2`: it builds, vets, is
    `golines`-clean, and the skill and stats tests pass. Alternative: the chain goes to `plan`
    (a plan's `pins:` are its front matter) with `skillName`, and `format.Files` and
    `format.Lint` take the globs as a parameter that `engine` passes, a signature change for
    commit 1.

## Owner answers

The owner answered on 2026-12-16: every recommendation under "For the owner" (items 1 to 9) is accepted as written, at size 3200.
The owner answered item 10 on 2026-12-16: the lock reader and skillName go to settings, at size 3370.
