---
issue: none
spec: specs/language-guides.md
status: approved
size: 420
files:
  - internal/roles/versions.go
  - internal/roles/versions_test.go
  - internal/roles/guides.go
  - internal/roles/roles.go
  - internal/doctor/doctor.go
  - internal/cli/guides_test.go
  - internal/cli/budget_test.go
  - internal/cli/precommit_test.go
  - internal/plan/guides_test.go
  - assets/roles/implementer.md
  - assets/roles/reviewer.md
  - assets/roles/auditor.md
  - assets/docs/plans.md
  - docs/user/config.md
  - docs/user/troubleshooting.md
  - docs/decisions/0009-guide-versions.md
  - docs/decisions/README.md
  - specs/language-guides.md
skills: []
verify:
  - make lint
  - go test -count=1 -run '^(TestGuides|TestVersionPages)$' ./internal/plan
  - go test -count=1 -run '^TestVersionRange$' ./internal/roles
  - go test -count=1 -timeout 30m -run '^TestGuideLoading$' ./internal/cli
  - go test -count=1 -timeout 30m -run '^TestBudget$' -v ./internal/cli
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0179: version pages, loaded by each file's nearest declaring file, and doctor's warning

Row 7 of the language guides' [order of building](../specs/language-guides.md#order-of-building):
version pages beside their guide, found and tested apart from guides; the pages a plan's start
holds, chosen for each of its concrete files by the nearest file up the tree that declares a
version; the nearest older page, or none, where no page lists a major, and doctor's warning
(F4, F5, F12 to F17, F19, F23 to F26; UC6, UC10; the owner's decisions of 2026-12-16 and
2026-12-17).

Today `InstalledGuides` (`internal/roles/guides.go`) reads `covers:` and `description:` of
`docs/guides/*.md` and nothing under `docs/guides/<guide>/`; `planGuides` matches whole guides;
`instructions` (`internal/roles/roles.go`) composes each as one page; doctor's `guides` check
only checks `[guides] off`. No guide ships a version page yet: row 8 (the Svelte pages) waits for
this plan, so every test here is proved on a synthetic test guide, `zz`, and its pages.

It ticks AC4, AC8, AC10, AC14, AC23, AC33, AC34, AC37, AC42 to AC47 and AC49. AC48 stays with
row 8; **Status:** stays planned. It amends F13, F16 and F26 with the owner's answers of
2026-12-17 ([the owner's answers](#the-owners-answers-of-2026-12-17)).

**Preconditions for approval:** row 4 of Go structure (0177) has merged, so `internal/engine` is
gone: `files:` and every step name the paths it leaves ([After row 4](#after-row-4)). 0175, the
spec's amendment, is done. Nothing else open touches these files but 0178 (row 8), which edits
only guide pages and builds after this plan.

```mermaid
flowchart LR
  G["docs/guides/zz.md<br/>covers:, description:,<br/>versions: sources (name, file, fields)"] --> F
  V["docs/guides/zz/*.md<br/>description:, versions: [zz 1]"] --> F
  P["plan files: on main"] --> C["start directories:<br/>each covered tracked file's directory,<br/>or a zero-match entry's literal prefix"]
  C --> F["nearest declaring file up the tree,<br/>tracked on main, holding a named field"]
  F --> R["each field: its set of majors,<br/>capped per field; the union"]
  R --> A["page that lists the major,<br/>else nearest older, else none"]
  A --> S["start: guide, then its pages,<br/>once each, by source then major"]
  T["every tracked declaring file on main"] --> D["doctor guides: warn<br/>a major no page lists, a field or file it cannot use"]
  R --> D
```

## The owner's answers of 2026-12-17

The draft put four questions; the owner accepted each recommendation:

1. A field's value is read in npm's range grammar ([the grammar](#the-grammar)).
2. and 3. A declaring file that holds a named field whose value cannot be read, or that does not
   parse in its format, stops the search: the path loads no page of that source, and doctor warns,
   naming the field or the file.
3. A guide's version pages are ordered by source, in the order its `versions:` lists them, then
   by major; F13 is amended to say so.

Step 11 writes these into F13, F16 and F26.

## The grammar

What `admitted` (step 6) reads, and all it reads; it is npm's range syntax read for majors only,
not a full implementation of node-semver:

- A range is one or more sets joined by `||`. A set is one or more comparators separated by
  spaces, or one hyphen range `A - B`.
- A comparator is an operator (`<`, `<=`, `>`, `>=`, `=`, `^`, `~`, or none) and a version. A
  version is an optional `v`, a major of digits, and optionally `.minor` and `.patch`, each digits
  or `x`, `X` or `*`; then an optional pre-release (`-` and identifiers) and build (`+` and
  identifiers). A missing or wildcard minor or patch makes it partial.
- Each comparator becomes bounds on (major, minor, patch, pre-release) as npm's documentation of
  ranges defines: `^` up to the next non-zero leading part, `~` up to the next minor (or major, for
  a version with no minor), a partial version the span it names (`5` and `5.x` are `>=5.0.0 <6.0.0`), `>5` is `>=6.0.0` and `<=5` is `<6.0.0`, a hyphen range inclusive of a full upper
  version and of the span of a partial one. A set is the intersection of its comparators' bounds.
- Pre-releases are ordered as npm orders them: a version with a pre-release sorts below the same
  version without one; two pre-releases of one version compare identifier by identifier, numeric
  ones numerically and below alphanumeric ones, alphanumeric ones in ASCII order, and a shorter
  list below a longer one it begins. Build metadata is ignored. A set admits a major where a
  release version of that major lies in it, or where one of its comparators names a pre-release
  `p` of a version of that major and `p` itself or `p` with `.0` appended (the next pre-release
  above it) lies in it, as npm includes a pre-release only on a version a comparator names with
  one. So `<5` admits 0 to 4, not 5; `^5.0.0-rc.1 <5.0.0` and `>5.0.0-rc.1 <5.0.0` admit 5.
- The cap of F26 applies to every field, bounded or not: its majors above
  `max(newest, its lowest major)` are dropped, `newest` being the newest major a page of the guide
  lists for that source. So with pages 4 and 5, `4 - 7` declares 4 and 5, and `>=6` declares 6.
- Unreadable: a value with no digit major (`*`, `x`, empty), any text outside this grammar
  (`latest`, `next`, a tag, a path, a URL, `workspace:*`, an alias `npm:…`), and a range none of
  whose sets admits a version.

## Steps

Format only with `koryph fmt`. Tests first: steps 1 to 5 are written, and each test they add is run
and seen to fail (the fixtures seen to build) before steps 6 to 10 make them pass; the failing runs
go in the review notes.

### The tests

1. **The test guide and its builds**, `internal/cli/precommit_test.go` and
   `internal/cli/guides_test.go`.

   - `setup`'s `go build` of koryph moves into `buildKoryph(out, overlay string) error`, the
     same flags, with `-overlay overlay` when `overlay` is not empty; `setup` calls it as
     before.
   - `repo.try` runs `args[0]` as the command, not as a git subcommand, when it is `koryph`,
     `make` or an absolute path (one condition gains `!filepath.IsAbs(args[0])`).
   - `zzPages(pages ...string) map[string]string`: the embedded paths and texts of the test
     guide and of each page named `"<source> <major>"`, the fixture F4 lets a test name. The
     guide, `docs/guides/zz.md`: `covers: ["*.zz", "*.zz?"]` (the second pattern lets AC44's
     added case match an entry read as a path while a tracked file the entry matches is not
     covered), `description: A page added for the test.`, and `versions:` two sources read from
     `zz.json`: `zz` by `dependencies.zz`, `devDependencies.zz` and `peerDependencies.zz`, and
     `yy` by `dependencies.yy`; body `# Zz`. Each page, `docs/guides/zz/<source>-<major>.md`:
     `description: What holds only for <source> <major>.`, `versions: [<source> <major>]`, body
     `# <source> <major>` and one relative link, `[the guide](../zz.md)`, so link rewriting is
     proved for a page one folder down.
   - `guided(t, pages ...string) string`: the absolute path of a koryph built by `buildKoryph`
     with an overlay holding `zzPages(pages...)` under the module's `assets/`, built once per set
     in `TestMain`'s temporary directory and kept in a map. `go build -overlay` adds files to
     `//go:embed` (measured with Go 1.27.4 on a scratch module: a new file and a new folder both
     embed; koryph's own overlay build is first run in step 1). Five sets: `zz 1`; `zz 1, zz 2`;
     `zz 2`; `zz 4, zz 5`; `zz 3, yy 2`.
   - `guidedRepo(t, bin, tiers string) (*repo, []string)`: `roled`'s clone and environment, then
     `<bin> enter`, so `.koryph/` holds that binary's files and doctor's `version` check passes
     with it. Each subtest that runs a built binary uses its own such clone.
   - `zzFS(pages ...string) fs.FS`: `assets.FS` copied into an `fstest.MapFS` with
     `zzPages(pages...)` added, for the test's own expected text.
   - `guideElement(name)` becomes `pageElement(fsys fs.FS, page string) string`, the element of
     any installed page as the engine composes it (front matter and licence lines dropped,
     relative links led from `path.Dir(".koryph/"+page)`); `guideElement(name)` calls it with
     `assets.FS`. `brief` gains the binary, `briefWith(t, c, env, bin, ...)`, and `brief` calls it
     with `koryph`. `guideLine(page, off)` takes the FS and adds the pages' majors as step 7
     forms the index line.
   - `declaring(c, dir string, fields map[string]string)`: commits on main `<dir>/zz.json` holding
     each field (`dependencies.zz` and so on) as JSON, `{"dependencies": {"zz": "^1.0.0"}}` for
     "declaring 1".

2. **AC42, the schema**, `internal/plan/guides_test.go`: a new `TestVersionPages` beside
   `TestGuides`, over one function, `versionProblems(fsys fs.FS) (pages, problems []string)`:
   the version pages it read, and each problem, naming its page.

   - Every `docs/guides/*/*.md`: front matter parses; `description:` is one line; `versions:`
     has at least one entry, each `<source> <major>` with a source the guide's `versions:` names
     and a whole number; no `covers:` key (read into a `map[string]any`, so an empty `covers:`
     is still a key); each relative link resolves inside the embedded files, from the page's
     folder. A folder with no guide page beside it is a problem.
   - No two pages of one guide list the same source and major.
   - Each guide page's `versions:` source has a `name`, a `file` whose name ends in `.json` or
     `.toml` (F25's formats), and at least one field.
   - The link check of `TestGuides` moves into `linkProblems(fsys, page, text string) []string`,
     which both tests call; `TestGuides` keeps its subtests and their names, and still globs
     `docs/guides/*.md`, so a version page is never read as a guide (AC4).
   - Subtests: one per shipped version page, named by its embedded path, failing on its
     problems ([row 8's contract](#row-8s-contract)); `synthetic`, over `assets.FS` with the
     test guide and its page `zz 1` added in a `fstest.MapFS` copy, which requires the page
     among `pages` and no problem; and `synthetic with covers`, the same page with
     `covers: ["*.zz"]` added, which requires exactly one problem, naming
     `docs/guides/zz/zz-1.md` and `covers:`. The fixture text is written again here, as
     `internal/plan` cannot read a test file of `internal/cli`.

3. **The range**, `internal/roles/versions_test.go`, `TestVersionRange`: a table over
   `admitted(value, newest)` (step 6), each row a value, the newest major a page lists, and the
   set of majors or unreadable:
   `^5.1.0` {5}; `^4 || ^5` {4, 5}; `^4 || ^6`, newest 6, {4, 6} (the hole kept); `^4 || ^6`,
   newest 5, {4} (the cap); `>=4`, newest 5, {4, 5}; `>=6`, newest 5, {6}; `4 - 7`, newest 5,
   {4, 5} (a bounded range capped); `<5` {0 to 4}; `<=5` {0 to 5}; `>5`, newest 7, {6, 7};
   `>5.1`, newest 5, {5}; `~5.1` {5}; `~5` {5}; `5.x` {5}; `5` {5}; `4 - 5` {4, 5}; `4 - 5.1`
   {4, 5}; `^0.2.3` {0}; `v5.1.0` {5}; `^5.0.0-rc.1` {5}; `^5.0.0-rc.1 <5.0.0` {5};
   `>5.0.0-rc.1 <5.0.0` {5}; `>=5.0.0-rc.2 <5.0.0-rc.10` {5} (numeric identifiers compared as
   numbers); `>5.0.0-beta <5.0.0-alpha` unreadable (ASCII order); `<5.0.0-0` {0 to 4};
   `5.1.0+build.1` {5}; unreadable: `latest`, `next`, `*`, `x`, an empty value, `workspace:*`,
   `npm:zz@^5`, `file:../zz`, `https://example.com/zz.tgz`, `>=5 <4`. A second table checks the
   pre-release comparator alone: `rc.1 < rc.2 < rc.10 < rc.a`, `rc < rc.1`, `1 < alpha`, and every
   pre-release below its release.

4. **Loading and doctor**, `internal/cli/guides_test.go`, new subtests of `TestGuideLoading`,
   each named `AC<n> …`, each in its own `guidedRepo` clone. "The start" is `briefWith`'s
   instructions; "holds the guide, then page n" means the `tagged` sequence's guide entries are
   exactly `page .koryph/docs/guides/zz.md` then `page .koryph/docs/guides/zz/zz-<n>.md`, and each
   element is `pageElement(zzFS(...), …)` once. Each setup commits its `zz.json` files and plans
   on main. "Doctor warns X" means `koryph doctor` run with the same binary exits 0, ends with
   `installation OK: a refusal is policy, not breakage`, and prints the line `warn  guides: X`
   (the check's line then each warning, joined by `; ` as `say` joins lines); "doctor warns
   nothing" means it exits 0 with that verdict and the line `ok    guides: none off`.

   - `AC10`, rewritten to the spec's wording, with `guided(t, "zz 1")`: a plan whose `files:` are
     `x.zz` and `skills: [x]`, `zz.json` declaring 1: neither `zz.md`'s nor `zz-1.md`'s element
     nor the skill's line is in the planner's, designer's, supervisor's or auditor's brief with
     the plan, the implementer's or reviewer's without one, or the `koryph-implementer` and
     `koryph-reviewer` prompts the Claude Code stand-in gets from `koryph role supervisor`. The
     `docs/*.txt` half is kept as it is.
   - `AC14` gains, with `guided(t, "zz 1", "zz 2")`: the planner's index holds `zz`'s line ending
     `Version pages: zz 1, zz 2.` and no version page's element or heading.
   - `AC43`, `guided(t, "zz 1")`: `x.zz`, `zz.json` declaring 1; the implementer and the reviewer:
     the guide, then page 1, once each, no `\ndescription:` and no `\nversions:` in the start.
     Then, in the three-harness loop `AC9` uses (`claude`, `codex`, `grok`, one clone each),
     `koryph role <role> <plan>` gives the stand-in `harnessText(...)` equal to `briefWith`'s
     output, so the pages reach each harness.
   - `AC44`, `guided(t, "zz 1", "zz 2")`, the spec's tree committed on main (`a/x.zz`,
     `b/zz.json` declaring 2, `b/c/zz.json` holding only `{"name": "c"}`, `b/c/y.zz`, `c/z.zz`,
     `p/w/zz.json` declaring 2, `p/w/s/x.zz`, `p/v/s/y.ts`, `q/zz.json` declaring 2, root
     `zz.json` declaring 1): the seven plans of the criterion, each with its expected pages
     (`[q/*.zz]` starts its walk in `q`, so page 2). Added: `r/zz.json` declaring 2 and
     `r/a.zz.txt` tracked; a plan with `files: [r/*.zz*]` loads the guide (the entry read as a
     path matches `*.zz?`) and no page: the entry matches the tracked `r/a.zz.txt`, which the
     guide does not cover, so it stands for no file to be created and has no path.
   - `AC45`, `guided(t, "zz 1", "zz 2")`: `zz.json` declaring 3 gives page 2, and doctor warns
     `zz.json declares zz major 3, which no page of the zz guide lists; .koryph/docs/guides/zz/zz-2.md applies in its place`;
     declaring 0 gives the guide alone, and doctor warns
     `zz.json declares zz major 0, which no page of the zz guide lists; no page applies`. Then
     `zz.json` declaring 1, `o/zz.json` declaring 3 and `o/y.zz`: a plan of `x.zz` gives the guide
     and page 1; neither `briefWith`'s output nor `koryph role implementer`'s output and
     stand-in arguments hold `o/zz.json` or `major 3`; doctor warns naming `o/zz.json`, major 3
     and page 2. With `o/zz.json` declaring 2: doctor warns nothing.
   - `AC46`: with `guided(t, "zz 1", "zz 2")`, a plan of `n/x.zz` and no `zz.json` anywhere: the
     guide alone, and doctor warns nothing; with the shipped binary in a `roled` clone, a plan of
     `*.go` and a tracked `go.mod`: the `go` guide alone, and the same `ok` line.
   - `AC47`, `guided(t, "zz 2")`, `x.zz` and `zz.json` declaring 3, each setup the spec lists:
     the guide and page 2, and doctor warns naming `zz.json` and major 3; with `off = ["zz"]`
     neither, and `ok    guides: off: zz`; with `[instructions.replace]` of
     `docs/guides/zz/zz-2.md` by a project page,
     `page .koryph/docs/guides/zz/zz-2.md replaced-by="docs/dev/zz2.md"` right after the guide;
     that replacement and `off = ["zz"]`: none of the three; the implementer's page replaced by a
     project page reading `.koryph/docs/guides/zz.md` first: the guide among the pages read first,
     then page 2, once each and nowhere else; and with `off = ["zz"]` added, the guide there and
     no version page.
   - `AC49`, `guided(t, "zz 4", "zz 5")`, root `zz.json` declaring 4, `app/x.zz`, a plan of
     `app/x.zz`, and `app/zz.json` holding each of the criterion's seven values in turn: the pages
     and doctor's line, exactly. `<5` warns
     `app/zz.json declares zz majors 0 to 3, which no page of the zz guide lists; no page applies`;
     `>=6` warns
     `app/zz.json declares zz major 6, which no page of the zz guide lists; .koryph/docs/guides/zz/zz-5.md applies in its place`;
     `workspace:*` warns
     `app/zz.json gives dependencies.zz as "workspace:*", which the zz guide cannot read as a version range; no page of zz applies`.
     Added, from the owner's answers: `dependencies.zz` `"^5.0.0"` and `peerDependencies.zz`
     `"workspace:*"` together: no version page (the root's 4 is not reached), and doctor warns
     for `peerDependencies.zz` only; `dependencies.zz` `"latest"` and `devDependencies.zz`
     `"next"`: no version page, and doctor warns once for each field, in the guide's field
     order; `app/zz.json` holding `{"dependencies":` (no closing): no version page, though the
     root declares 4, and doctor warns once for the file, though both sources (`zz` and `yy`)
     name it: `app/zz.json does not parse as JSON, so the zz guide reads no version from it`.
   - `AC13 order`, with `guided(t, "zz 3", "yy 2")`: `zz.json` declaring zz 3 and
     `dependencies.yy` `"^2.0.0"`, a plan of `x.zz`: the guide, then `zz-3.md`, then `yy-2.md`
     (by source, as `versions:` lists them, though yy's major is lower), and doctor warns
     nothing.
   - `AC37` and `AC33`: the role pages' sentences, as `TestGuideLoading` compares them today,
     with step 10's new text.

   **AC8 is proved by review**, as 0170 proved it: the reviewer reads every branch, map, slice
   and string literal the diff adds to `internal/roles`, `internal/doctor` and `internal/cli`
   product code, and every list under `assets/` outside `docs/guides/`, and confirms none names
   a guide, a version page or a declaring file (`zz`, `yy`, `svelte`, `package.json` appear only
   in tests). `.json` and `.toml` are formats, as F25 names them, not files.

5. **The budget**, `internal/cli/budget_test.go` (F19, AC23): the "with every guide" part becomes
   `every(t, c, bin string, fsys fs.FS)`, run with the shipped binary and `assets.FS`, then in a
   `guidedRepo` clone with `guided(t, "zz 1")` and `zzFS("zz 1")`. Its plan holds every guide's
   `covers:` and, for each guide with version pages, one concrete path where its own patterns
   match: its first `covers:` pattern with each `*` and `?` written `x` (`src/*.zz` gives
   `src/x.zz`, `app.zz` stays `app.zz`), which that pattern always matches. In that path's
   directory goes each source's declaring file, in its format, whose first field holds every
   page's first major of that source joined as `^<a>.0.0 || ^<b>.0.0`, so every page of the guide
   applies there. Declarations that land in the same file, from several sources or guides, are
   merged into one document before it is committed. It requires each guide's and each version page's
   element once, logs `budget: <role> with every guide and version page: …` and, for each
   version page, `budget: <page>: <n> lines`, and checks no ceiling. The ceilings without a plan
   are unchanged and still checked. Before step 7, the synthetic run fails for want of
   `zz-1.md`'s element.

### The code

6. **`internal/roles/versions.go`**, new, the Apache-2.0 SPDX header, package `roles`. It names no
   guide, page or declaring file.

   - `type source struct{ Name, File string; Fields []string }`, a guide's `versions:` entry;
     `type versionPage struct{ path string; lists []listed }`;
     `type listed struct{ source string; major int }`.
   - `type version struct{ major, minor, patch int; pre []string }` and
     `compare(a, b version) int`, npm's order with its pre-release identifier rules
     ([the grammar](#the-grammar)); `parseVersion(text string) (v version, partial int, ok bool)`,
     `partial` the number of parts given; `bounds(set string) (lo, hi version, hasHi bool, pre []version, ok bool)`,
     one set's intersection, `pre` the versions its comparators name with a pre-release.
   - `admitted(value string, newest int) ([]int, bool)`: the sorted set of majors the value's
     sets admit, holes kept, an open upper end taken up to the cap, then every major above
     `max(newest, the value's lowest major)` dropped, bounded or not (F26's cap); false where
     [the grammar](#the-grammar) calls it unreadable.
   - `declaration(r *git.Repo, file string, src source, newest int) (majors []int, holds bool, unusable []string)`:
     the file read on main with `r.OnMain`, parsed as JSON (`encoding/json`) or TOML (the TOML
     parser `roles.go` already imports) by its extension into `map[string]any`. Each of
     `src.Fields`, split at dots, walked as nested keys; a file that holds none: `holds` false.
     Each present field gives its `admitted` set, capped by its own value, and the file declares
     their union. Each unreadable field adds its warning to `unusable`; a file that does not
     parse counts as holding a field and adds its parse warning; any `unusable` means no majors
     and the search of that source stops there (the owner's answers 2 and 3). Results are kept in
     a map keyed by file and source for one run.
   - `applies(g Guide, src string, major int) (page string, exact bool)`: the page listing the
     major; else the one listing the source's nearest older major; else `""`.
   - `startDirs(g Guide, entry string, tracked []string) []string`, F26: an entry without `*` or
     `?` gives `path.Dir(entry)` where `g.covers` matches it, else nothing. An entry with one
     gives `path.Dir` of each tracked file it matches that `g.covers` matches; where it matches
     **no tracked file at all**, before the guide's patterns are applied, and `g.covers` match the
     entry read as a path, it gives its literal prefix as a directory: the segments before the
     first one holding a wildcard, joined (`q/*.zz` gives `q`, `apps/*/src/*.svelte` gives
     `apps`, `*.zz` gives `.`), never passed through `path.Dir`. Otherwise nothing.
   - `planVersions(r *git.Repo, g Guide, files, tracked []string) []string`: for each entry's
     start directories and each source, from the directory up to `.`, the first
     `<dir>/<file>` tracked on main whose `declaration` holds a field, or does not parse, ends the
     search: a usable one gives the majors and their pages, an unusable one gives none. The result is the pages, each once, ordered by
     the source's place in `versions:`, then by major (the owner's answer 4).
   - `VersionGaps(r *git.Repo, assets fs.FS, off []string) []string`, F16: for each installed
     guide not off that has pages, each source, and each file tracked on main whose base name is
     the source's `file`, in path order: nothing where it holds no field; each `unusable` warning,
     one per unreadable field in the source's field order,
     `<file> gives <field> as "<text>", which the <guide> guide cannot read as a version range; no page of <source> applies`,
     or, for a file that does not parse, one warning for the file and the guide however many of
     its sources name it,
     `<file> does not parse as JSON` (or `TOML`) `, so the <guide> guide reads no version from it`;
     otherwise, for each run of consecutive declared majors with no page of their own and the
     same page applying, `<file> declares <source> major <m>` (or `majors <a> to <b>`)
     `, which no page of the <guide> guide lists; <page> applies in its place` or
     `; no page applies`.

7. **`internal/roles/guides.go`**:

   - `Guide` gains `sources []source` and `pages []versionPage`. `InstalledGuides` reads
     `versions:` from the guide's front matter, and each `docs/guides/<name>/*.md` (`fs.Glob`
     with the name the file gave), its `description:` and `versions:`, each entry split into a
     source and a whole number; a page whose front matter does not parse, or an entry that is not
     `<source> <major>`, is koryph's own fault: `report.Fail`, as for a guide. Pages are kept in
     the order step 6 composes them.
   - `planGuides` returns the guides as today and `versions map[string][]string`, each loaded
     guide's path to `planVersions` of it, reusing the tracked list it already reads.
   - `guideIndex`: a guide with pages ends its line, after the summary, with
     ` Version pages: <source> <major>, ….` in that order (F14, AC14).

8. **`internal/roles/roles.go`**:

   - `ProjectPages`: `composed` gains each version page's installed path, so
     `[instructions.replace]` takes one (F17) and doctor lists it.
   - `instructions` gains `versions map[string][]string`: after `order` is built as today, each
     page in it is followed by `versions[page]`, and the result keeps each page's first place
     only. A guide the role's page reads first keeps its place and its pages follow it there; a
     guide that is not the plan's has no entry, so it brings none (F13, F17, F24).
   - `Run`: `guides, versions, skills` for the implementer and the reviewer with a plan, and
     Claude Code's loop passes `versions` to the named role only, as it does `guides` (F13, F15).

9. **`internal/doctor/doctor.go`**, the `guides` check: after the `off` finding, when
   `roles.VersionGaps(r, assets, c.Guides.Off)` holds any, `panic(warned(line + "\n" + …))`
   joined by newlines, `line` being today's `none off` or `off: …`; it fails nothing (F16, AC45).
   With no main, `VersionGaps` reads nothing.

### Pages, records and the spec

10. Each wrapped by `koryph fmt`:

    - `assets/roles/implementer.md` step 8 and `assets/roles/reviewer.md`'s paragraph, F15's
      clause (AC37), the same rule as `startDirs`: after "as the main branch holds it" insert
      "; for a guide with version pages, also read each page in the guide's folder in
      `.koryph/docs/guides/` that applies. For each `files:` entry, start from the directory of
      the entry itself when it has no wildcard and the guide covers it; from the directory of each
      file tracked on the main branch that it matches and the guide covers; or, when it matches no
      tracked file at all and the guide covers it read as a path, from the directory its path
      segments before the first segment holding a wildcard make, the top of the checkout when
      there are none. From each start, go up the tree, for each source the guide's `versions:`
      names, to the first file of that source's name, tracked on the main branch, that holds one
      of its fields or does not parse, and stop there. If that file does not parse, or a field
      it holds cannot be read as a version range, no page of that source applies. Otherwise its
      fields declare the majors, and for each, the page whose `versions:` lists it, or else the
      one for the nearest older major, applies". The code span names the directory only, as
      `TestRoleLinks` stats it.
    - `assets/roles/auditor.md` (AC33, F23): its guide paragraph becomes "Read each guide page's
      sources again, compare the toolchain versions the page states with the languages' current
      releases, and report each guide that is behind and each new major of a language or of a
      package a guide covers whose idioms differ from the previous one's; a release that adds
      idioms is a plan that edits one guide, and such a new major is a plan that adds its version
      page and removes the page for the major before the previous."
    - `assets/docs/plans.md`: after "`koryph brief implementer <slug>` shows them.": "Each brings
      after it the version pages that apply to the majors declared nearest the plan's files: the
      nearest file up the tree, as `main` holds it, that holds a field the guide's `versions:`
      names."
    - `docs/user/config.md`: the `[guides] off` row says the guide's version pages are off with
      it; "Starting a role" says each guide is followed by its version pages that apply, by
      source, then major; `[instructions.replace]`'s list adds a version page
      (`docs/guides/<name>/<file>.md`).
    - `docs/user/troubleshooting.md`, the `guides` row gains: "warns, failing nothing, for each
      file tracked on `main` that declares a major no version page lists, naming the page that
      applies in its place or none, for each declared value it cannot read, and for each
      declaring file that does not parse".
    - `docs/decisions/0009-guide-versions.md` (AC34), in 0008's form: guides carry version pages
      per major, chosen for each file by the nearest declaring file up the tree as `main` holds it,
      the nearest older page where none lists a major, doctor warns of each gap; npm's range
      grammar, an unusable file stops the search, pages by source then major (2026-12-17);
      rejected: one version per project, a plan naming its version, toolchain or lock files;
      revisit when a guide needs a source in another format. `docs/decisions/README.md` gains its
      row, accepted.

11. **`specs/language-guides.md`**:

    - The opening paragraph's list of decisions gains "or of 2026-12-17 (on the grammar of a
      version range, a declaring file that cannot be used, and the order of version pages)".
    - F13, first bullet: "in the order of their majors" becomes "by source, in the order the
      guide's `versions:` lists them, then by major (the owner's decision of 2026-12-17)"; in
      F13's diagram, the node "version pages, by major" becomes "version pages, by source, then
      major".
    - Row 7 of the order of building: "each once, by major" becomes "each once, by source, then
      major".
    - F16, the third bullet, and F26: a file that does not parse is warned once for the file and
      the guide, whichever of its sources name it, while each source's search stops there.
    - F26, third bullet: "A field's value is read as a version range" becomes "A field's value is
      read as a version range in npm's grammar (the owner's decision of 2026-12-17)", and the
      bullet ends with: "A file that holds a named field whose value is unreadable, or that does
      not parse in the format its name gives, is unusable: the path loads no version page of that
      source, the search stops there, and doctor warns, naming the field or the file (the owner's
      decision of 2026-12-17)."
    - F16, the third bullet: "and for each such file whose value it cannot read, naming the file,
      the guide and the text" gains "; and for each such file that does not parse, naming the
      file and the guide".
    - AC4, AC8, AC10, AC14, AC23, AC33, AC34, AC37, AC42 to AC47 and AC49 become `- [x]`.

## Row 8's contract

`TestVersionPages` names each shipped version page's subtest by its embedded path. For row 8's
four pages, `go test -v ./internal/plan` prints, each on its own line:

- `--- PASS: TestVersionPages/docs/guides/svelte/svelte-4.md`
- `--- PASS: TestVersionPages/docs/guides/svelte/svelte-5.md`
- `--- PASS: TestVersionPages/docs/guides/svelte/kit-2.md`
- `--- PASS: TestVersionPages/docs/guides/svelte/kit-3.md`

A version page's summary is `description:`. 0178's verify line 2 should require all four (the
coordinator passes this to 0178's planner; this plan edits no other draft).

## After row 4

This plan is written for the tree 0177's draft leaves. If 0177 merges with other names, the
steps keep their symbols and these paths follow it:

| Today                                                            | After row 4 (0177 draft)          | Here               |
| ---------------------------------------------------------------- | --------------------------------- | ------------------ |
| `internal/engine/doctor.go` `doctor`                             | `internal/doctor/doctor.go` `Run` | step 9             |
| `internal/engine/guides_test.go`                                 | `internal/cli/guides_test.go`     | steps 1, 4         |
| `internal/engine/budget_test.go`                                 | `internal/cli/budget_test.go`     | step 5             |
| `internal/engine/precommit_test.go` (`setup`, `try`, `TestMain`) | `internal/cli/precommit_test.go`  | step 1             |
| `internal/roles/*`, `internal/plan/guides_test.go`               | unchanged                         | steps 2, 3, 6 to 8 |

`internal/doctor` imports `roles` without an alias where 0177 drops `kroles`; step 9 calls it
by whichever name `doctor.go` uses.

## Why koryph, not Orca

Only koryph composes a role's start from a plan's files; neither Orca nor a harness reads a
declaring file to choose a page (the spec's Problem; decision 0008).

## Expected size

`size: 420` added product lines (F27: idiom and diagnostics included), re-estimated after
review rounds 1 and 2 replaced the one-span range with sets of majors, npm's pre-release order, the cap on every field, start
directories and the unusable file. Basis: 0170, the guide loading this extends, estimated 190 and
measured 222 (`guides.go` +104, `roles.go` +61, `doctor.go` +52), 17% over. Counted from the
steps:

| Where                                                                                                                                                                                                                                                                   | Lines |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----- |
| `versions.go` header, imports, types (`source`, `versionPage`, `listed`, `version`)                                                                                                                                                                                     | 30    |
| The grammar: `parseVersion` with pre-release identifiers 24, `compare` with npm's identifier order 18, comparators and hyphen ranges to bounds 38, a set's majors with the pre-release rule (`p` and `p.0`) 24, `admitted` with the cap on every field and the union 12 | 116   |
| `declaration`: JSON or TOML, the field walk, the union, unusable fields and files, the cache                                                                                                                                                                            | 45    |
| `applies` 12, `startDirs` 25, `planVersions` with source-then-major order 30                                                                                                                                                                                            | 67    |
| `VersionGaps`: the scan, the three warnings, one parse warning per file and guide, the runs of majors                                                                                                                                                                   | 53    |
| Comments in `versions.go`                                                                                                                                                                                                                                               | 25    |
| `guides.go`: `versions:` and the pages in `InstalledGuides` 26, `planGuides` 8, the index 6                                                                                                                                                                             | 40    |
| `roles.go`: `composed` 3, `instructions` 8, `Run` and the Claude Code loop 7                                                                                                                                                                                            | 18    |
| `doctor.go`: the warning                                                                                                                                                                                                                                                | 6     |
| The formatter's line breaks at width 120, at 0170's rate                                                                                                                                                                                                                | 20    |
| **Counted**                                                                                                                                                                                                                                                             | 420   |

No separate allowance for review fixes: 0170's overrun was its formatter and comment lines,
counted here. Tests, not counted: `guides_test.go` about +480, `budget_test.go` +50,
`precommit_test.go` +30, `plan/guides_test.go` +110, `versions_test.go` +70. The test runs build
five more koryph binaries, each an `assets` compile and a link.

## For the owner

Nothing open: the four questions of the first draft were answered on 2026-12-17
([the owner's answers](#the-owners-answers-of-2026-12-17)), and step 11 writes them into the
spec.
