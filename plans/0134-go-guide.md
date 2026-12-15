---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - assets/docs/guides/go.md
  - internal/engine/guides_test.go
  - specs/language-guides.md
verify:
  - test -f assets/docs/guides/go.md && make lint
  - out=$(go test -count=1 -v ./...) && printf '%s\n' "$out" | grep -q '^--- PASS[:] TestGuides '
  - test "$(grep '^## ' assets/docs/guides/go.md | tr '\n' /)" = '## Authority/## Version/## Packages/## Errors/## Names/## Comments/## Output/## Tests/## Checks/## For reviewers/## Sources/'
  - awk -F'|' '/^## /{s=$0; next} s ~ /^## (Packages|Errors|Names|Comments|Output|Tests)$/ && /^\|/ && !/^\| *-/ && !/^\| Pattern /{n[s]++; if (NF != 5) bad=1; for (i=2; i<=4; i++) if ($i ~ /^ *$/) bad=1} END{exit bad || length(n) != 6}' assets/docs/guides/go.md && grep -qE '^\| `%w` \(Go 1\.13\)' assets/docs/guides/go.md && grep -qE '`log/slog` \(Go 1\.21\)' assets/docs/guides/go.md
  - grep -qF 'Written for Go 1.27.' assets/docs/guides/go.md && grep -qF 'the `go` line of `go.mod`' assets/docs/guides/go.md && ! grep -qiE 'modern (idiom|go|form|style)' assets/docs/guides/go.md && ! grep '^|' assets/docs/guides/go.md | grep -qE '\b(min|max)\(|`(min|max)`|\bCut\(|strings\.Cut\b|\brange +([0-9]|len\(|n\b)'
  - t=$(sed -n '/^## Tests$/,/^## Checks$/p' assets/docs/guides/go.md) && printf '%s\n' "$t" | grep -qF '`testing` package alone and no assertion library.' && ! printf '%s\n' "$t" | grep -qiE '[a-z0-9-]+\.[a-z]+/|\b(testify|gomega|ginkgo|goconvey|gocheck|quicktest|go-cmp|assert)\b|\b(require|assert|cmp)\.[a-z]|\bexpect\(' && ! grep -q '^commit' assets/docs/guides/go.md
  - d=$(mktemp -d) && go build -o "$d/bin/koryph" ./cmd/koryph && mkdir "$d/fx" && sed -n '/^```toml$/,/^```$/p' assets/docs/guides/go.md | sed '1d;$d' >"$d/fx/koryph.toml" && grep '^go.yaml.in/yaml/v3 v3.0.6[ /]' go.sum >"$d/fx/go.sum" && export GOPROXY="file://$(go env GOMODCACHE)/cache/download" GOMODCACHE="$d/mc" && PATH="$d/bin:$(nix build --no-link --print-out-paths --inputs-from . nixpkgs#go-tools)/bin:$PATH" && cd "$d/fx" && export GIT_CONFIG_GLOBAL=/dev/null GIT_AUTHOR_NAME=fx GIT_AUTHOR_EMAIL=fx@example.invalid GIT_COMMITTER_NAME=fx GIT_COMMITTER_EMAIL=fx@example.invalid && four() { ! o=$(koryph lint 2>&1) && for t in 'are not formatted by gofmt' 'fail go vet' 'fail staticcheck' 'are not formatted by go fix'; do printf '%s\n' "$o" | grep -qF "files $t" || return; done; } && git init -q -b main && mkdir -p p/testdata && printf 'package bad\n\nfunc F() { undefinedThing() }\n' >p/testdata/bad.go && printf 'module fx\n\ngo 1.27\n\nrequire go.yaml.in/yaml/v3 v3.0.6\n' >go.mod && printf 'package p\n\nimport _ "go.yaml.in/yaml/v3"\n' >p/y_test.go && printf 'package p\n\nimport "strings"\n\nfunc A(s string) string {\n\tif i := strings.Index(s, "="); i >= 0 {\n\t\treturn s[:i]\n\t}\n\treturn s\n}\n' >p/a.go && sed 's/func A/func B/' p/a.go >p/b.go && git add -A && git commit -q -m fx && koryph fmt p/a.go && test -d "$d/mc/go.yaml.in/yaml/v3@v3.0.6" && grep -qF strings.Cut p/a.go && git diff --quiet p/b.go && koryph fmt && koryph lint && printf 'package p\n\nimport (\n\t"fmt"\n\t"strings"\n)\n\nfunc C(s string) string {\n  fmt.Printf("%%s", 1)\n\tif i := strings.Index(s, "="); i >= 0 {\n\t\treturn s[:i]\n\t}\n\treturn s\n}\n' >p/c.go && four && mv p/c.go "$d/c.go" && git checkout -q p && printf 'package p_test\n\nimport "testing"\n\nfunc TestX(t *testing.T) { undefinedThing() }\n' >p/x_test.go && ! koryph fmt p/a.go && git diff --quiet && rm p/x_test.go && printf 'bogus\n' >go.work && ! koryph fmt p/a.go && git diff --quiet && rm go.work && mkdir m && git mv go.mod go.sum p m && go work init ./m && ! o=$(koryph lint 2>&1) && printf '%s\n' "$o" | grep -qF 'files are not formatted by go fix' && koryph fmt m/p/a.go && grep -qF strings.Cut m/p/a.go && git diff --quiet m/p/b.go && koryph fmt && koryph lint && mv "$d/c.go" m/p && four
  - test "$(sed -n '/^## Sources/,$p' assets/docs/guides/go.md | grep -oE '\(https[:]//[^)]*\)' | tr -d '()' | tr '\n' ' ')" = 'https://pkg.go.dev/cmd/gofmt https://go.dev/wiki/CodeReviewComments https://google.github.io/styleguide/go/ https://go.dev/doc/effective_go https://go.dev/doc/modules/layout https://go.dev/blog/go1.13-errors https://go.dev/blog/slog https://go.dev/wiki/TableDrivenTests https://github.com/uber-go/guide/blob/master/style.md https://github.com/JetBrains/go-modern-guidelines ' && ! grep -qE '[Aa]dapt|CC BY' assets/docs/guides/go.md
  - make site-build && test -f site/dist/workflow/guides/go/index.html
  - test "$(grep -E '^[[:space:]]*- \[.\] AC(4|5|2[0-8]|31)[:]' specs/language-guides.md | sed 's/^[[:space:]]*//' | cut -d ':' -f1 | tr '\n' ' ')" = '- [x] AC4 - [ ] AC5 - [x] AC20 - [x] AC21 - [ ] AC22 - [ ] AC23 - [x] AC24 - [ ] AC25 - [ ] AC26 - [x] AC27 - [x] AC28 - [ ] AC31 '
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0134: the Go guide and the one test of every guide

No guide page ships: `assets/docs/` holds no `guides/` folder on `41ea572`, and no test reads
one. This plan is row 4a of the language guides'
[order of building](../specs/language-guides.md#order-of-building): it writes the first guide,
`go`, and the one test that every guide passes (UC7, F4 to F11, F21). It builds what AC4, AC27
and AC28 check, and ticks them, and the Go part of AC5, AC25, AC26 and AC31, which stay open
until every active guide holds them. It changes nothing else in the spec, and not
`koryph.toml`.

**Preconditions for approval**: 0133 (row 2), 0154 (the spec amendments) and 0168 (the guide's
parts and the order of authority, which amended F6, F10, F11, AC5 and AC25) are merged on `main`,
and so is 0167, the budget test's baseline (row 3, F18, F19), marked done at `0aef62a`;
nothing is left to merge first, and this plan follows the spec as they leave it. The order
puts row 3 before 4a, UC7 step 2 asks the budget test to pass, and step 3 reuses its fence
matcher. The trial below ran on `41ea572` with 0167's test as its plan gives it (the same text
as its branch) and its ticks of AC20, AC21 and AC24 applied; every verify line, line 2's whole
suite with the budget test among it, is rerun on `main` at `0aef62a` before approval.

**Move order**: the test calls `frontMatter` in `internal/engine`, so this plan merges before the
go-structure plan that moves `frontMatter` into `plan` (0156 in that spec's amended plan list),
which then moves `guides_test.go` beside it. If that plan merges first, this plan's test path and
step 3 are revised to the `plan` package before approval.

Nothing loads the page until loading (row 4b) is built: it is installed with the other docs as
`.koryph/docs/guides/go.md` and shown on the site, where `site/docs.mjs` takes any page under
`assets/docs/`.

```mermaid
flowchart LR
  S["sources, read and cited,<br/>none of their text copied"] --> G["assets/docs/guides/go.md<br/>covers:, description:"]
  G --> T["TestGuides: every<br/>docs/guides/*.md"]
  G --> E["embedded, installed as<br/>.koryph/docs/guides/go.md"]
  M["measured at Go 1.27.4 through koryph lint and fmt:<br/>each check exits 1 on a finding;<br/>go fix writes only the paths given"] --> G
```

## Steps

1. **Read the sources.** Before writing, the implementer reads each source the page cites
   (UC7 precondition): gofmt's documentation, Go Code Review Comments, Google's Go Style Guide
   (guide, decisions, best practices), Effective Go, go.dev's module layout page, its errors
   and `slog` posts and its table-driven tests page, and Uber's guide, and opens JetBrains'
   `go-modern-guidelines` to cite it. The spike's reading is
   `../research_notes/Go code review spike/idiom_guidance.md`
   ([0096](0096-go-code-review-spike.md)); a pattern below that no source states is dropped,
   never kept on the note's word.

2. **`assets/docs/guides/go.md`** (F4 to F11). Front matter, the Apache-2.0 SPDX header as on
   every page, then a `##` heading for each part of F10, in its order: Authority, Version,
   Packages, Errors, Names, Comments, Output, Tests, Checks, For reviewers, Sources. Every
   sentence and every before and after is koryph's own; the page cites and links each source
   and copies or adapts none of their text (F8, AC5, AC31).

   ```yaml
   covers: ["*.go", "go.mod", "go.work"]
   description: How to write Go's packages, errors, names, comments, output and tests where gofmt, go vet, staticcheck and go fix say nothing.
   ```

   The one-line summary of F5 is `description:`, the key role pages use. `koryph fmt` rewrites
   the list as `['*.go', go.mod, go.work]`; it parses the same.

   - **Authority** (F8, F11): the page states its [sources](#sources) in koryph's own words and
     copies none of their text; where they differ, the one listed first wins, and the
     project's own page wins over all.

   - **Version** (F7): "Written for Go 1.27."; a project declares its Go version in the `go`
     line of `go.mod`, and the agent writes only what that version allows. `go fix` moves code
     to the newer forms, so no pattern names `min`, `max`, `range` over an integer or
     `strings.Cut` (AC5).

   - **The patterns** (F6): one table a part, `| Pattern | Before | After |`, each row one
     pattern with its before and after, and the Go version where one is needed:

     - Packages: a package named for what it gives callers, its names not repeating it;
       binaries in `cmd/<name>/`, code no other module imports in `internal/`; the caller
       declares the interface, with only the methods it calls; no mutable package state and no
       `init()`, dependencies passed in.
     - Errors: `%w` (Go 1.13) only where callers are meant to test the cause with `errors.Is`
       or `errors.As`; an error handled once, returned or logged; the error handled first, the
       main path at the left margin; only `main` exits, through a `run` that returns an error;
       `panic` for a programming bug, `MustX` only at start-up.
     - Names: an initialism in one case inside MixedCaps; no `Get` on a getter; every method
       of a type calls its receiver by the same short name, taken from the type.
     - Comments: a doc comment on each package and exported name, a sentence that begins with
       the name; a comment says why, the code shows what.
     - Output: results on standard output, diagnostics on standard error; `log/slog` (Go 1.21)
       with key-value attributes; a library logs only to a logger its caller hands it.
     - Tests (AC28): first the sentence "Tests use Go's `testing` package alone and no
       assertion library. A project that chose one says so in its own page.", then: values
       compared with plain Go; a failure names the call, its result and the expected value; a
       table run with `t.Run` where cases share one body, a helper where they differ;
       `t.Error` to go on, `t.Fatal` only when later checks cannot run; test inputs in
       `testdata/`. Every before and after uses the `testing` package alone: the first
       pattern's before is a home-made `assertEqual(t, got, want)`, which names no library.

     None is one a listed tool reports. Error strings' case and punctuation (ST1005) and error
     variables' names (ST1012) are staticcheck's by default, so the page leaves them out;
     initialisms (ST1003), consistent receivers (ST1016) and doc comments' form (ST1020 to
     ST1022) are off by default and stay.

   - **Checks** (F9, AC25 to AC27): `koryph fmt` has no built-in Go formatter (`format.go`
     `kinds`: shfmt, nixfmt, mdformat), so each tool is a `[[tool]]` entry, ready to copy. The
     gofmt entry has no `commit = true`: the spec does not ask for the commit hooks to run it.

     ```toml
     [[tool]]
     name = "gofmt"
     glob = "*.go"
     check = ["gofmt", "-d"]
     write = ["gofmt", "-w"]

     [[tool]]
     name = "go vet"
     check = ["go", "vet", "work"]

     [[tool]]
     name = "staticcheck"
     check = ["staticcheck", "work"]

     [[tool]]
     name = "go fix"
     glob = "*.go"
     check = ["bash", "-c", "go fix -diff work", "go fix"]
     write = [
       "bash",
       "-c",
       '''
     dirs=$(go list -e -f '{{.Dir}}' work) || exit
     diff=$(printf '%s\n' "$dirs" | awk -v top="$PWD" '
       BEGIN { for (i = 1; i < ARGC; i++) { d = ARGV[i]; if (!sub(/\/[^\/]*$/, "", d)) d = "."; want[d] } ARGC = 1 }
       { d = $0 == top ? "." : substr($0, length(top) + 2) } d in want { print d }' "$@" | while read -r d; do
       err=$(go fix -diff "./$d" 2>&1 >&3 | grep -v '^go: downloading ')
       [ -z "$err" ] || { printf '%s\n' "$err" >&2; exit 1; }
     done 3>&1) || exit
     printf '%s\n' "$diff" |
       awk -v top="$PWD/" 'BEGIN { for (i = 1; i < ARGC; i++) want[ARGV[i]]; ARGC = 1 }
         /^(---|\+\+\+) \/.* \((old|new)\)$/ {
           $0 = $1 " " substr($2, length(top) + 1); if ($1 == "---") keep = $2 in want }
         keep' "$@" | patch -s -p0
     ''',
       "go fix",
     ]
     ```

     The page says before the block that each check exits 1 on a finding, that the checks run
     on `work`, every package of the module or of each module `go.work` uses, and: "`go fix`
     works on packages, not files: its write fixes the packages that hold the given files and
     keeps only those files' changes. Run the writes on the paths the plan covers,
     `koryph fmt <paths>`, never on the whole project." (F9: a fixer only on the plan's
     `files:`.) Each check is measured to exit 1 on a finding and 0 without, from a module's
     root and from a workspace root that holds `go.work` and no `go.mod` (see [Trial](#trial)),
     and verify line 7 measures it again on the entries parsed from the page itself, in both.

     **`work`, not `./...`**: `go work init ./m` makes a root with `go.work` and no `go.mod`.
     There `go vet ./...`, `staticcheck ./...` and `go fix -diff ./...` exit 1 with
     `pattern ./...: directory prefix . does not contain modules listed in go.work or their selected dependencies`,
     and `go list -e -f '{{.Dir}}' ./...` exits 0 printing nothing, so the `write` had no package
     to fix. `go help packages` at the pinned Go: "`work` expands to all packages in the main
     module (or workspace modules)". From a module's root `work` names the same packages as
     `./...`, `testdata/` left out in both; from the workspace root it names each used module's.
     `koryph.toml`'s `go vet` entry on main keeps `./...`; this plan does not change it.

     `go fix` is a `[[tool]]` entry, not a preview command: `go fix -diff` exits 1 with a
     change at the pinned Go 1.27.4, which is the measure F9 sets (AC27). Its `write` keeps
     F9's limit to the plan's paths through the tool contract (`format.go`): with a glob,
     `koryph fmt <paths>` appends the paths given; `go fix` takes packages, not files (given
     `p/a.go` alone it builds a package of that one file and fails), so the `write` runs
     `go fix -diff` on each given file's directory that `go list -e work` names as a package
     directory, keeps only the given files' parts of the
     diff (its headers carry absolute paths under the working directory as `$PWD` names it,
     which is the form `go` prints, so `pwd -P` would miss them where the path holds a
     symlink, as macOS's `/var` does; `go list` prints `.Dir` the same way) and applies them
     with `patch`. The `go list` filter keeps the `write` on the packages the `check` sees:
     `work` skips `testdata/` and directories whose names start with `.` or `_`, and
     `koryph fmt` with no paths hands the `write` every tracked `*.go`, a fixture under
     `testdata/` included, which `go fix -diff ./p/testdata` would type-check and fail on
     (`fix: p/testdata/bad.go:3:12: undefined: undefinedThing`, exit 4) though `koryph lint`
     passes. `go fix -diff` exits 1
     both on a change and on a package that fails to build, and one directory can give both
     at once: the package's diff on standard output and its external test package's compile
     error on standard error. Standard error also carries `go: downloading <module> <version>`
     when `go` fetches a module, beside a valid diff (`modfetch/fetch.go`, `DownloadZip`). So
     the `write` sends each directory's standard output to the diff and captures its standard
     error without those lines; anything left there is printed and fails the `write` before
     any patch is applied, and `koryph fmt` reports the tool failed. `go list` is run first and
     on its own, so its failure (a malformed `go.work`) fails the `write` too; through a pipe it
     handed the loop nothing and `patch` an empty diff, and the `write` exited 0. `-e` lets it
     go on only past a package that does not build, which `go fix` then reports. The
     `check` ignores the paths appended to it and runs on every package, as
     `go vet`'s and staticcheck's do.

   - **For reviewers** (F21): no listed tool sees the page's patterns, or a habit brought over
     from another language; a reviewer records a departure as a finding that does not gate,
     linking `../review.md#verdict`.

   - **Sources** (F8, F11): a numbered list in the order of authority, each source linked:

     1. [gofmt](https://pkg.go.dev/cmd/gofmt): its output;
     2. [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and
        [Google's Go Style Guide](https://google.github.io/styleguide/go/);
     3. [Effective Go](https://go.dev/doc/effective_go), from 2009 and silent on generics and
        modules, and beside it go.dev's pages on
        [module layout](https://go.dev/doc/modules/layout),
        [errors](https://go.dev/blog/go1.13-errors), [`log/slog`](https://go.dev/blog/slog)
        and [table-driven tests](https://go.dev/wiki/TableDrivenTests);
     4. [Uber's Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md), only
        where the others say nothing.

     Then one line: JetBrains'
     [go-modern-guidelines](https://github.com/JetBrains/go-modern-guidelines), read and cited,
     neither shipped nor run by koryph. No licence is named: F8 asks for none. Verify line 8
     holds these URLs in this order and refuses `adapt` and `CC BY` anywhere on the page.

3. **`internal/engine/guides_test.go`, `TestGuides`** (F4, AC4). It globs
   `docs/guides/*.md` in `assets.FS`, fails when none is found, and in a subtest per page:

   - reads the front matter with `frontMatter` (`plan.go`) and decodes it into
     `struct{ Covers []string; Description string }` with `yaml.Unmarshal`, failing when there
     is none or it does not parse;
   - fails when `covers:` is empty or holds a pattern that is blank after `strings.TrimSpace`;
   - fails when `description:` is blank after `strings.TrimSpace` or holds a newline;
   - takes each link's destination from `guideLinks`, a function beside the test, and skips a
     URL (`^[a-z]+:`); reads the page it names under `docs/guides/` in `assets.FS`, or the
     guide itself for an anchor alone, failing when it does not exist; and fails when a
     `#fragment` names no heading of that page, by `TestRoleLinks`'s rule (`roles_test.go`):
     lowercase, punctuation dropped, spaces as dashes.

   `guideLinks(text string) []string` first blanks every line of fenced code, a fence as the
   budget test reads one: it opens on a line that `codeFence` (0167's `budget_test.go`, the
   same package) matches, three or more backticks or tildes, alone or after a list marker, and
   closes on a line of the same character, at least as long, and nothing else; an unclosed
   fence runs to the end. A link definition or a link inside an example is then not read. In
   what is left it takes every inline link's destination, in angle brackets whole, spaces and
   all, or bare up to a space or `)`, and every reference definition's, wherever CommonMark
   lets one stand: at a line's start after spaces, inside a block quote or a list item, its
   destination on the same line or the next after that line's spaces or `>` marks, in angle
   brackets whole or bare:

   ```text
   (?m)\]\([ \t]*(?:<([^<>\n]*)>|([^)\s<]*))[^)]*\)
   |^(?:[ \t>]|[-+*][ \t]|\d+[.)][ \t])*\[[^\]]+\]:[ \t]*(?:\n[ \t>]*)?(?:<([^<>\n]*)>|([^\s<>]+))
   ```

   A subtest, `links`, holds `guideLinks`'s cases, each a text and the destinations it must
   give: a bare inline link, one with a title, two in angle brackets (one holding a space); a
   reference definition at a line's start, indented with an angle-bracket destination, in a
   nested block quote with its destination on the next line, in a bullet and in a numbered
   item; and none from a backtick fence, a tilde fence closed by a longer one, a four-backtick
   fence that holds a three-backtick line, a fence opened by a list item, or a fence never
   closed, while a link after each closed fence is read, as is one after a line that opens
   with a code span.

   No list names a guide (AC8): a guide is added by its file alone.

4. **Spec**, `specs/language-guides.md`: once verify lines 2, 6 and 7 pass, AC4, AC27 and AC28
   become `- [x]`, and nothing else there changes. AC5, AC25, AC26 and AC31 hold for each
   guide and stay open; AC20, AC21 and AC24, which 0167 ticks, stay ticked; AC22 and AC23
   stay with loading (row 4b). Verify line 10 checks those twelve boxes exactly, at any
   indentation.

## Expected size

0 added product lines, measured; `size: 1` because approve takes a positive number, as row 4a
of the order says. In the scratch clone of `41ea572` with 0167 applied, after `koryph fmt`:
`assets/docs/guides/go.md` 144 (docs, `*.md`), `internal/engine/guides_test.go` 125 (tests,
`*_test.go`), `specs/language-guides.md` +3 −3 (docs).

The page is 144 lines, over F10's "about 100" (N1, not gating), and kept: 39 are the `toml`
block, 23 of them the `go fix` entry that holds F9's limit to the given paths; 49 are the six
parts of patterns, one pattern a table row, each one the spec names or one no listed tool
checks; 14 are the sources, one link each. Trimmed already: For reviewers no longer repeats the
patterns (5 lines to 2). The one line added this cycle says what `work` covers.

## Trial

This cycle: a scratch clone of `41ea572` with 0167's `budget_test.go` (its plan's text, the
same as its branch) and its ticks of AC20, AC21 and AC24 applied, then the page, the test and
the ticks of AC4, AC27 and AC28 as the steps describe them, formatted with `koryph fmt`. The
exact page is in [Trial page](#trial-page) and the exact test in [Trial test](#trial-test).
Earlier cycles ran on `96fe50a`, as each paragraph below says.

**Verify lines, this cycle**, each extracted from the front matter with `go.yaml.in/yaml/v3`
(ten plain strings, none holding `: `), each passing `sh -n`, and each run with `sh` from the
clone's top in `nix develop`: lines 1 and 3 to 10 exit 0. Line 2 exited 1 on the first run:
`internal/engine` hit `go test`'s 10-minute timeout (`panic: test timed out after 10m0s`, in
`TestMergeSkills`) while another checkout's `go test ./...` and this trial's mutation runs
loaded the machine; `TestGuides` and `TestBudget` had passed. Alone, the whole suite took
263 s (`internal/engine` 262 s) and line 2, rerun as written, exited 0. Line 10 exits 1 with AC4
left open, with AC20 unticked and with AC5 ticked under two spaces; AC28 ticked under four
spaces passes, as the line reads any indentation.

**Verify lines, earlier cycles.** On `96fe50a`: line 1 exit 1 (no
page); line 2 exit 1 (no `TestGuides`, so no `--- PASS` line); lines 3, 7 and 8 exit 1, lines 4
to 6 exit 2 (no page; line 7's fixture gets an empty `koryph.toml`, so `koryph fmt p/a.go`
runs no tool and the module-cache check fails); line 9 exit 1 (`make site-build` 0, 32
pages, no `guides/go/index.html`). With the change every line exits 0: line 1's `koryph lint`
passes on the page, line 2's whole suite passes with `TestGuides`, line 9 builds 33 pages. Line
9's pairing holds against a stale build: a planted `site/dist/workflow/guides/go/index.html` is
gone after `make site-build` on main. Line 2 runs the whole suite: the assignment fails the line
when any package fails, and `grep` passes only on the top-level `--- PASS: TestGuides` line, so
a failing subtest fails it too. These results were rerun with the Sources list as it stands
now, without licences: the same on the base and with the change; and again with this
cycle's page and test (`go list` checked, the reference definitions' matcher, the plan-paths
sentence): every line exits 0; and lines 1 and 2 with this test's matcher, which reads a
definition's target on the next line after its `>` marks and an angle-bracket target whole, its
regular expression split over two lines for `lint.width`: both exit 0, and the other seven read
only the page, which is unchanged.

**`TestGuides`**, each mutation of the page failing the test with its message:

| Mutation                                                                     | `go test` output                                                                                                              |
| ---------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| `covers:` removed; `covers: []`                                              | `covers: [] holds no pattern`                                                                                                 |
| `covers: ['  ']`                                                             | `covers: ["  "] holds no pattern`                                                                                             |
| `description:` two lines                                                     | `description: "one\ntwo\n" is not one line`                                                                                   |
| `description: '   '`; `description:` removed                                 | `description: "   " is not one line`; `description: "" is not one line`                                                       |
| first `---` removed                                                          | `no front matter, or it does not parse: <nil>`                                                                                |
| flow list left open                                                          | `... yaml: line 1: did not find expected ',' or ']'`                                                                          |
| inline link to `../reviews.md#verdict`                                       | `../reviews.md#verdict does not resolve inside the embedded files: ...`                                                       |
| inline link to `../review.md#missing`                                        | `../review.md#missing names no heading of ../review.md`                                                                       |
| `(#sources)` made `(#source)`                                                | `#source names no heading of docs/guides/go.md`                                                                               |
| `[verdict][r]` with `[r]: ../missing.md`                                     | `../missing.md does not resolve inside the embedded files: ...`                                                               |
| `[verdict][r]` with `  [r]: ../missing.md`                                   | `../missing.md does not resolve inside the embedded files: ...`                                                               |
| `[verdict][r]` with `[r]: ../review.md#missing`                              | `../review.md#missing names no heading of ../review.md`                                                                       |
| `[verdict][r]` with `   [r]: ../review.md#missing`                           | `../review.md#missing names no heading of ../review.md`                                                                       |
| `[verdict][r]` with `> [r]: ../../../README.md`                              | `../../../README.md does not resolve inside the embedded files: ...`                                                          |
| `[verdict][r]` with `> > [r]: ../missing.md`                                 | `../missing.md does not resolve inside the embedded files: ...`                                                               |
| `[verdict][r]` with `- [r]: ../missing.md`                                   | `../missing.md does not resolve inside the embedded files: ...`                                                               |
| `[verdict][r]` with `1. [r]: ../review.md#missing`                           | `../review.md#missing names no heading of ../review.md`                                                                       |
| `[verdict][r]` with `[r]:`, `  ../missing.md` next                           | `../missing.md does not resolve inside the embedded files: ...`                                                               |
| `[verdict][r]` with `> [r]:`, `>   ../../../README.md` next                  | `../../../README.md does not resolve inside the embedded files: ...`                                                          |
| `[verdict][r]` with `> > [r]:`, `> >   ../missing.md` next                   | `../missing.md does not resolve inside the embedded files: ...`                                                               |
| `[verdict][r]` with `- [r]:`, `    ../missing.md` next                       | `../missing.md does not resolve inside the embedded files: ...`                                                               |
| `[verdict][r]` with `> [r]:`, `>   <../review.md missing>` next              | `../review.md missing does not resolve inside the embedded files: ...`                                                        |
| `[verdict][r]` with `[r]: <../review.md missing>`                            | `../review.md missing does not resolve inside the embedded files: ...`                                                        |
| `[verdict][r]` with `[r]:`, `  <../missing.md>` next                         | `../missing.md does not resolve inside the embedded files: ...`                                                               |
| inline link to `<../missing.md>`                                             | `../missing.md does not resolve inside the embedded files: ...`                                                               |
| inline link to `<../review.md#missing>`                                      | `../review.md#missing names no heading of ../review.md`                                                                       |
| inline link to `<../review.md missing>`                                      | `../review.md missing does not resolve inside the embedded files: ...`                                                        |
| a fenced example, then `[verdict][r]` with `[r]: ../missing.md`              | `../missing.md does not resolve inside the embedded files: ...`                                                               |
| code: `guideLinks`'s fence case removed, a fenced `[r]: ../missing.md` added | `../missing.md does not resolve ...`; `links` fails on its five fence cases, the unclosed fence's with `= "../a.md", want ""` |
| code: the inline part made the previous `\]\(([^)\s]*)[^)]*\)`               | `links`: `guideLinks("[a](<../a b.md>)") = "<../a", want "../a b.md"`, and the other angle case                               |

This cycle reran every row above with its test (the rows with `[verdict][r]` and every row of
the earlier cycles), each failing with the message shown, on `41ea572` with 0167 applied. These
pass, as CommonMark reads them: `[verdict](<../review.md#verdict>)` (the review's case);
`[r]: ../missing.md` and `[x](../missing.md)` inside a backtick fence, and `[r]: ../missing.md`
inside a tilde fence (the review's case); and, as before, `> [r]: ../review.md#verdict`,
`> [r]:` with `>   ../review.md#verdict` next, `[r]: <../review.md#verdict>` and `[r]:` with
`  <../review.md#verdict>` next. `[verdict][r\]s]` with `[r\]s]: ../missing.md` also passes:
the known limit in [Risks](#risks).

The rows for `covers:`, the front matter and the unindented links were first the trial of `2c74c66`,
whose test differs only in the key's name; the `description:` rows were run on `96fe50a`; the
`#source` row, every reference definition's row and the passing `> [r]: ../review.md#verdict`,
`> [r]:` with `>   ../review.md#verdict` next, `[r]: <../review.md#verdict>` and `[r]:` with
`  <../review.md#verdict>` next were run on `96fe50a` with this test. The previous matcher
passed with the `> [r]:`, `>   <../review.md missing>` next row, reading only `../review.md`;
the one before it with the `> [r]:`, `>   ../../../README.md` next row; and the one before that
with the `> [r]: ../../../README.md` and `- [r]: ../missing.md` rows.

**Guide checks**, each mutation exiting non-zero on the line named:

- Line 4: a before cell emptied, a row cut to two cells, `(Go 1.13)` or `(Go 1.21)` removed.
- Line 3: the Tests or For reviewers heading removed.
- Line 5 (this cycle's form, which refuses only what AC5 names: `min` and `max` called or
  named, `Cut` called, `strings.Cut`, and `range` over an integer literal, `len(...)` or F6's
  `n`, in a table row): exit 1 for "Written for Go 1.27." changed; the `go.mod` sentence
  changed; "Use modern idioms." added; a pattern row holding `for i := range 10 {`,
  `for range len(xs) {`, `for i := range n {`, `x := min(a, b)`, the built-in `` `max` ``,
  `strings.Cut(s, "=")` or `bytes.Cut(b, x)`. Exit 0, as AC5 allows, for the table test's
  loop with `range tests` made `range cases` (the review's case), for
  `for i := range tests {` and for a row holding `maxRetries`.
- Line 6 (this cycle's form: the sentence inside the Tests part, and no import path, test
  library's name, `require.`, `assert.` or `cmp.` call or Gomega `Expect(` there; a field
  selector such as `tc.Name` is plain Go and passes): exit 1 for
  the `testing` sentence cut; "Use Testify for assertions." added after the sentence (the
  review's case); the first before made `require.Equal(t, want, got)` again; its after made
  `assert.Equal(t, want, got)`, `cmp.Diff(want, got)` or Gomega's `Expect(got).To(Equal(want))`;
  `github.com/stretchr/testify/require` or `gotest.tools/v3/assert` named; `commit = true`
  added to the gofmt entry. Exit 0 on the page as it stands and with the table's `tc.name` made
  `tc.Name` (the review's case, which the previous form refused).
- Line 7, each a change to the page's `toml` block: the `go fix`, gofmt, staticcheck or
  `go vet` check made `["true"]` (exit 1: the finding fixture's `koryph lint` no longer names
  that tool); the `go vet` check made `["false"]` (exit 3: the clean fixture's `koryph lint`
  fails); the `write`'s `keep = $2 in want` made `keep = 1` (exit 1: `p/b.go` changes too);
  `top="$PWD/"` made `top="$(pwd -P)/"` (exit 1: macOS's temporary directory is under the
  `/var` symlink, so no diff header matches and `p/a.go` is left unchanged); the stderr capture
  replaced by a test of standard output alone, `err=$(go fix -diff "./$d" >&3 2>/dev/null)`
  (exit 1: with `p/x_test.go` failing to build, `koryph fmt p/a.go` applies `p/a.go`'s diff
  and exits 0); the `grep -v '^go: downloading '` filter removed, or the whole cycle-2 loop
  body `err=$(go fix -diff "./$d" 2>&1 >&3) || [ -z "$err" ] || ...` put back (exit 4: the
  first `koryph fmt p/a.go` fetches `go.yaml.in/yaml/v3 v3.0.6` into the empty module cache,
  prints `go: downloading go.yaml.in/yaml/v3 v3.0.6` beside `p/a.go`'s diff, and fails with
  `go fix failed: exit status 1`, the review's reproduction); the `go list` filter replaced by
  the cycle-3 selection `for f; do dirname "$f"; done | sort -u` (exit 4: the whole-tree
  `koryph fmt` hands the `write` `p/testdata/bad.go`, and `go fix -diff ./p/testdata` fails
  with `fix: p/testdata/bad.go:3:12: undefined: undefinedThing`, the review's case); the
  `go list` check undone, `diff=$(go list -e -f '{{.Dir}}' ./... | awk ...` as before (exit 1:
  with `bogus` in `go.work`, `go list` prints `go.work:1: unknown directive: bogus` and exits 1,
  the loop runs on nothing, and `koryph fmt p/a.go` exits 0; with that last step cut, the line
  passes, so the step alone catches it).
  This cycle, the workspace steps, each a change back to `./...`: the `write`'s
  `go list -e -f '{{.Dir}}' work` (exit 1: from the workspace root `go list` names no package,
  `koryph fmt m/p/a.go` exits 0 having changed nothing, and `grep -qF strings.Cut m/p/a.go`
  fails); the `go vet`, the staticcheck or the `go fix` check (exit 3 each: the module's steps
  pass, and the workspace's `koryph lint` after the whole-tree `koryph fmt` fails).
- Line 8: Uber's link put before Effective Go's; the `slog` or the gofmt link made plain text;
  `(CC BY 4.0)` added after the `slog` link; `Adapted from` added before Uber's link.

Line 7's fixture fetches a real module offline: `GOPROXY` is the `file://` form of the dev
shell's `cache/download` folder, which `go build ./cmd/koryph` has filled with koryph's own
`go.yaml.in/yaml/v3 v3.0.6`; `GOMODCACHE` is empty under the fixture; `go.sum` takes that
module's two lines from koryph's; `p/y_test.go` imports it. `go list` loads no test
imports, so the fetch happens inside `go fix -diff`, whose standard error the filter reads;
with the import in `p/y.go`, `go list` fetched it first and removing the filter passed. `test -d`
after the first `koryph fmt p/a.go` shows the fetch happened during that `write`. The
fixture's `p/testdata/bad.go` builds with gofmt but not with `go`, a fixture of the kind a
`testdata/` folder holds: `koryph lint` passes, since every check's `work` skips it, and the
whole-tree `koryph fmt` must pass too. Its next step writes a `go.work` that `go` cannot
parse, untracked, and requires `koryph fmt p/a.go` to fail with the tree unchanged. Its last
steps make the layout `go work init ./m` makes: the module moved under `m/` with `git mv`, the
root holding `go.work` and no `go.mod`. There the unfixed tree fails `koryph lint` on `go fix`,
`koryph fmt m/p/a.go` fixes `m/p/a.go` alone, the whole-tree `koryph fmt` leaves `koryph lint`
passing, and `m/p/c.go`, kept from the module's run, fails all four checks again (`four`, the
function the line defines for both layouts).

**Tools** (AC26, AC27), in the dev shell with
`nix shell --inputs-from . nixpkgs#go-tools`: `go1.27.4`, `staticcheck 2026.2.2 (0.8.2)`. Each
entry's check as `koryph lint` ran it in the previous cycle's form (`./...`), on a module of
one clean file and on one with a finding:

```text
== clean
$ gofmt -d p/p.go        exit 0
$ go vet ./...           exit 0
$ staticcheck ./...      exit 0
$ go fix -diff ./...     exit 0
== find
$ gofmt -d p/p.go
-  if i := strings.Index(s, "="); i >= 0 {
+	if i := strings.Index(s, "="); i >= 0 {
exit 1
$ go vet ./...
p/p.go:26:31: fmt.Printf format %s has arg n of wrong type int
exit 1
$ staticcheck ./...
p/p.go:19:2: should use 'return strings.Index(s, x) != -1' instead of ... (S1008)
p/p.go:19:5: should use strings.Contains(s, x) instead (S1003)
p/p.go:26:30: Printf format %s has arg #1 of wrong type int (SA5009)
exit 1
$ go fix -diff ./...
-  if i := strings.Index(s, "="); i >= 0 {
-		return s[:i]
+	if before, _, ok := strings.Cut(s, "="); ok {
+		return before
exit 1
```

The same with `work`, this cycle's form, on a module's root (`plain`) and on a root made by
`go work init ./m` (`ws`), each with `p/a.go` clean (`strings.Cut`) and then with the
unfixed `p/a.go` and a `p/c.go` that `go vet` and staticcheck report; `testdata/bad.go`, which
does not build, sits in both:

```text
== plain, clean
$ gofmt -d p/a.go  exit 0
$ go vet work  exit 0
$ staticcheck work  exit 0
$ go fix -diff work  exit 0
$ go list -e -f {{.Dir}} work  exit 0  p
== ws, clean
$ gofmt -d m/p/a.go  exit 0
$ go vet work  exit 0
$ staticcheck work  exit 0
$ go fix -diff work  exit 0
$ go list -e -f {{.Dir}} work  exit 0  m/p
== ws, finding (plain gives the same without m/)
$ gofmt -d m/p/c.go
-  fmt.Printf("%s", 1)
exit 1
$ go vet work
m/p/c.go:9:15: fmt.Printf format %s has arg 1 of wrong type int
exit 1
$ staticcheck work
m/p/c.go:9:14: Printf format %s has arg #1 of wrong type int (SA5009)
m/p/c.go:14:9: should use strings.Contains(s, x) instead (S1003)
exit 1
$ go fix -diff work
--- …/ws/m/p/a.go (old)
-	if i := strings.Index(s, "="); i >= 0 {
-		return s[:i]
exit 1
== ws, the review's case: ./... from the workspace root
$ go vet ./...
pattern ./...: directory prefix . does not contain modules listed in go.work or their selected dependencies
exit 1
$ staticcheck ./...
-: pattern ./...: directory prefix . does not contain modules listed in go.work or their selected dependencies (compile)
exit 1
$ go fix -diff ./...       exit 1, the same message
$ go list -e -f {{.Dir}} ./...   exit 0, nothing printed
```

A `_u/` and a `.h/` package under `m/` are left out of `go list -e -f {{.Dir}} work` as of
`./...`.

`go fix -diff` exits **1** with a change at the pinned Go (AC27). Verify line 7 repeats the
measure on the entries parsed from the page.

**The entries through `koryph`**, in a fixture repository whose `koryph.toml` is the page's
`toml` block cut out with line 7's `sed`, committed unsigned on `main` with
`GIT_CONFIG_GLOBAL=/dev/null` and the author and committer in the environment. Module `fx`,
`go 1.27`: `p/a.go` (`strings.Index` that `go fix` makes `strings.Cut`, and a call to `B`),
`p/b.go` (`B`, a counted loop `go fix` makes `range 10`), `q/c.go` (another `strings.Index`).
`koryph` is `go build ./cmd/koryph` of the scratch clone. These runs used the cycle-2 loop
body. Cycles 3 and 4 change only which standard-error lines fail the `write` and which
directories it runs `go fix` on; line 7 reruns the `p/a.go`, `p/b.go`, `p/testdata/` and
`p/x_test.go` cases with the cycle-4 entry, and `koryph lint`, `koryph fmt p/a.go`,
`koryph fmt q/c.go p/b.go`, `koryph fmt ../q/c.go` from `p/`, and `koryph fmt p/a.go r/r.go`
were rerun with it to the same results. This cycle's change, `work` for `./...`, is measured by line 7
in both layouts, its cases above among them.

```text
$ koryph lint                    exit 3, "files are not formatted by go fix", diffs of c.go, a.go, b.go
$ koryph fmt p/a.go              exit 0; git status: M p/a.go only (strings.Cut)
$ koryph lint                    exit 3, diffs of q/c.go and p/b.go only
$ koryph fmt q/c.go p/b.go       exit 0; git status: M p/a.go, p/b.go, q/c.go
$ koryph lint                    exit 0
reset; m.go added at the top (counted loop), and from p/:
$ koryph fmt ../m.go             exit 0; git status: M m.go only, which gets `range 3`
reset:
$ koryph fmt                     exit 0; a.go, b.go, c.go fixed; koryph lint exit 0
```

With a fourth package `r/r.go` that does not build (`undefined: undefinedThing`), committed:

```text
$ koryph fmt p/a.go r/r.go       exit 4, "fix: r/r.go:3:9: undefined: undefinedThing",
                                 "go fix failed: exit status 1"; git status clean
$ koryph fmt r/r.go q/c.go       exit 4, the same; git status clean
$ koryph fmt                     exit 4, the same; git status clean
$ koryph fmt p/a.go              exit 0; git status: M p/a.go only
```

With `r/` removed and `p/x_test.go` added in package `p_test`, calling an undefined function,
committed:

```text
$ koryph fmt p/a.go              exit 4, "fix: p/x_test.go:5:28: undefined: undefinedThing",
                                 "go fix failed: exit status 1"; git status clean
$ koryph fmt q/c.go              exit 0; git status: M q/c.go only
$ koryph fmt                     exit 4, the same as the first; nothing more changed
```

`go fix -diff ./p` there exits 1 with `p/a.go`'s diff on standard output and
`# fx/p_test`, `fix: p/x_test.go:5:28: undefined: undefinedThing` on standard error, the mixed
result the review reported; with `x_test.go` in package `p` instead, it exits 1 with
nothing on standard output. On `./r` it exits 1 with nothing on standard output and the error on
standard error; on a package with only a change it exits 1 with the diff and nothing on standard
error; on a clean package it exits 0.

`go fix -diff` given `p/a.go` alone fails (`undefined: B`), given files of two directories
refuses (`named files must all be in one directory`), and given `./p` also rewrites `p/b.go`:
why the `write` reads the package's diff and keeps the given files' parts.

## Risks

- **koryph's own tree fails the `go fix` entry today.** `go fix -diff work` on `41ea572` exits
  1 with changes in 17 files. This plan does not change `koryph.toml`; whether koryph's own
  `koryph.toml` takes the entry is a separate decision, and those files would be modernised
  first. A project that copies the entry
  meets every older form at once, since the check gates every package as `go vet`'s does.
- **staticcheck must match the toolchain.** staticcheck 2025.1.1 cannot read Go 1.27's export
  data and exits 1 with an internal error on clean code; the pinned nixpkgs' `go-tools`
  (2026.2.2) works.
- **The page is 143 lines**, over F10's "about 100" (N1, not gating); see
  [Expected size](#expected-size).
- Known limit: the `write` reads paths one a line, so a path holding a newline breaks it.
- Known limit: a reference label holding an escaped bracket, as `[r\]s]: ../missing.md`, is
  not read, so its destination is not checked.
- Known limit: a fenced block in a list item that the item's end closes is read as running on,
  so a link after it is not checked.
- Known limit: line 5 is a text check, so a `range` over an integer variable not spelled `n`
  passes it; code review catches that.
- Known limit: a fence inside a block quote is not one `codeFence` opens, so the links in it
  are checked as if they were live; that fails a page, never passes a broken link.
- Known limit: a `testdata/` fixture that gofmt cannot parse fails the gofmt entry's check and
  write, as gofmt does on any file it is given.

## Trial page

`assets/docs/guides/go.md` exactly as the trial ran it (SHA-256 `68aeba13…6a1e`), for the review
of AC5 and of its originality; the page's own Apache-2.0 header is on its lines 6 to 8.

````markdown
---
covers: ['*.go', go.mod, go.work]
description: How to write Go's packages, errors, names, comments, output and tests where gofmt, go vet, staticcheck and go fix say nothing.
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Go

## Authority

This page states its [sources](#sources) in koryph's own words and copies none of their text.
Where they differ, the one listed first wins; the project's own page wins over all of them.

## Version

Written for Go 1.27. A project declares its Go version in the `go` line of `go.mod`: write only
what that version allows. `go fix` moves code to the newer forms that version allows, so this
page lists none of them.

## Packages

| Pattern                                                                           | Before                                                      | After                                                                                                   |
| --------------------------------------------------------------------------------- | ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| A package is named for what it gives callers, and its names do not repeat it      | `package utils`, `utils.LoadConfig`                         | `package config`, `config.Load`                                                                         |
| Binaries live in `cmd/<name>/`; code no other module imports lives in `internal/` | `pkg/common/`                                               | `internal/plan/`                                                                                        |
| The caller declares the interface, with only the methods it calls                 | `NewRepo` returns `type Repo interface{...}`                | `NewRepo` returns `*Repo`; the caller declares `type finder interface{ Find(id string) (User, error) }` |
| No mutable package state and no `init()`: dependencies are passed in              | `var client *http.Client; func init() { client = build() }` | `func NewFetcher(c *http.Client) *Fetcher`                                                              |

## Errors

| Pattern                                                                                               | Before                                                          | After                                                                      |
| ----------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `%w` (Go 1.13) only where callers are meant to test the cause with `errors.Is` or `errors.As`         | `fmt.Errorf("open store: %w", err)`, exposing an internal error | `fmt.Errorf("open store: %v", err)`                                        |
| An error is handled once: returned or logged                                                          | `log.Println(err); return err`                                  | `return fmt.Errorf("load %s: %v", name, err)`                              |
| The error is handled first and returns; the main path stays at the left margin                        | `if err == nil { ... } else { return err }`                     | `if err != nil { return err }`, then the main path                         |
| Only `main` exits, through a `run` that returns an error; nothing else calls `os.Exit` or `log.Fatal` | `log.Fatal(err)` in a library                                   | `if err := run(); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }` |
| `panic` marks a programming bug; a `MustX` function runs only at start-up                             | `panic(err)` on bad input                                       | `return fmt.Errorf("parse %q: %v", s, err)`                                |

## Names

| Pattern                                                                               | Before                                                   | After                        |
| ------------------------------------------------------------------------------------- | -------------------------------------------------------- | ---------------------------- |
| An initialism keeps one case inside MixedCaps                                         | `httpUrl`, `userId`                                      | `httpURL`, `userID`          |
| A getter has no `Get` prefix                                                          | `func (c *Cart) GetTotal() int`                          | `func (c *Cart) Total() int` |
| Every method of a type calls its receiver by the same short name, taken from the type | `func (ledger *Ledger) Add()`, `func (lg *Ledger) Sum()` | `l` in both                  |

## Comments

| Pattern                                                                                | Before               | After                                        |
| -------------------------------------------------------------------------------------- | -------------------- | -------------------------------------------- |
| Each package and exported name has a doc comment, a sentence that begins with the name | `// handles loading` | `// Load reads the settings from r.`         |
| A comment says why; the code shows what                                                | `// add one to n`    | `// n counts from one: zero means no limit.` |

## Output

| Pattern                                                               | Before                                        | After                                                 |
| --------------------------------------------------------------------- | --------------------------------------------- | ----------------------------------------------------- |
| Results go to standard output, diagnostics to standard error          | `fmt.Println("warning: cache missing")`       | `fmt.Fprintln(os.Stderr, "warning: cache missing")`   |
| Diagnostics go through `log/slog` (Go 1.21) with key-value attributes | `log.Printf("fetch %s failed: %v", url, err)` | `logger.Warn("fetch failed", "url", url, "err", err)` |
| A library logs only to a logger its caller hands it                   | `slog.Info(...)` in a library                 | `func NewClient(logger *slog.Logger) *Client`         |

## Tests

Tests use Go's `testing` package alone and no assertion library. A project that chose one says
so in its own page.

| Pattern                                                                                  | Before                              | After                                                                     |
| ---------------------------------------------------------------------------------------- | ----------------------------------- | ------------------------------------------------------------------------- |
| Values are compared with plain Go                                                        | `assertEqual(t, got, want)`         | `if got != want { t.Errorf(...) }`                                        |
| A failure names the call, its result and the expected value                              | `t.Error("bad output")`             | `t.Errorf("Split(%q) = %q, want %q", in, got, want)`                      |
| Cases that share one body are a table run with `t.Run`; cases that differ share a helper | the same body pasted for each input | `for _, tc := range tests { t.Run(tc.name, func(t *testing.T) { ... }) }` |
| `t.Error` reports and goes on; `t.Fatal` only when later checks cannot run               | `t.Fatalf` on the first wrong field | `t.Errorf`, so the other fields are still checked                         |
| Test inputs live in `testdata/`                                                          | `fixtures/input.json`               | `testdata/input.json`                                                     |

## Checks

`koryph fmt` has no built-in Go formatter, so each tool is a `[[tool]]` entry to copy into
`koryph.toml`; each check exits 1 on a finding. The checks run on `work`: every package of the
module, or of each module `go.work` uses. `go fix` works on packages, not files: its write
fixes the packages that hold the given files and keeps only those files' changes.
Run the writes on the paths the plan covers, `koryph fmt <paths>`, never on the whole project.

```toml
[[tool]]
name = "gofmt"
glob = "*.go"
check = ["gofmt", "-d"]
write = ["gofmt", "-w"]

[[tool]]
name = "go vet"
check = ["go", "vet", "work"]

[[tool]]
name = "staticcheck"
check = ["staticcheck", "work"]

[[tool]]
name = "go fix"
glob = "*.go"
check = ["bash", "-c", "go fix -diff work", "go fix"]
write = [
  "bash",
  "-c",
  '''
dirs=$(go list -e -f '{{.Dir}}' work) || exit
diff=$(printf '%s\n' "$dirs" | awk -v top="$PWD" '
  BEGIN { for (i = 1; i < ARGC; i++) { d = ARGV[i]; if (!sub(/\/[^\/]*$/, "", d)) d = "."; want[d] } ARGC = 1 }
  { d = $0 == top ? "." : substr($0, length(top) + 2) } d in want { print d }' "$@" | while read -r d; do
  err=$(go fix -diff "./$d" 2>&1 >&3 | grep -v '^go: downloading ')
  [ -z "$err" ] || { printf '%s\n' "$err" >&2; exit 1; }
done 3>&1) || exit
printf '%s\n' "$diff" |
  awk -v top="$PWD/" 'BEGIN { for (i = 1; i < ARGC; i++) want[ARGV[i]]; ARGC = 1 }
    /^(---|\+\+\+) \/.* \((old|new)\)$/ {
      $0 = $1 " " substr($2, length(top) + 1); if ($1 == "---") keep = $2 in want }
    keep' "$@" | patch -s -p0
''',
  "go fix",
]
```

## For reviewers

No tool above sees the patterns on this page, or a habit brought over from another language: a
reviewer records a departure as a finding that does not gate ([verdict](../review.md#verdict)).

## Sources

1. [gofmt](https://pkg.go.dev/cmd/gofmt): its output.
2. [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and
   [Google's Go Style Guide](https://google.github.io/styleguide/go/).
3. [Effective Go](https://go.dev/doc/effective_go), from 2009 and silent on generics and
   modules; beside it, go.dev's pages on [module layout](https://go.dev/doc/modules/layout),
   [errors](https://go.dev/blog/go1.13-errors), [`log/slog`](https://go.dev/blog/slog) and
   [table-driven tests](https://go.dev/wiki/TableDrivenTests).
4. [Uber's Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md), only where
   the others say nothing.

Read and cited, neither shipped nor run by koryph: JetBrains'
[go-modern-guidelines](https://github.com/JetBrains/go-modern-guidelines).
````

## Trial test

`internal/engine/guides_test.go` exactly as the trial ran it (SHA-256 `ebb884d5…ef28`), after
`koryph fmt`; it uses `codeFence` from 0167's `budget_test.go`.

`````go
// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/koryph/koryph/assets"
	"go.yaml.in/yaml/v3"
)

var (
	// An inline link's destination, in angle brackets or bare, and a reference definition's, at a line's start after
	// spaces, block quote marks or a list marker, its destination on the same line or the next.
	guideLink = regexp.MustCompile(
		`(?m)\]\([ \t]*(?:<([^<>\n]*)>|([^)\s<]*))[^)]*\)` +
			`|^(?:[ \t>]|[-+*][ \t]|\d+[.)][ \t])*\[[^\]]+\]:[ \t]*(?:\n[ \t>]*)?(?:<([^<>\n]*)>|([^\s<>]+))`,
	)
	linkURL      = regexp.MustCompile(`^[a-z]+:`)
	guideHeading = regexp.MustCompile(`(?m)^#+ (.*)$`)
	// A heading's anchor as GitHub makes it: lowercase, punctuation dropped, spaces as dashes.
	anchorPunct = regexp.MustCompile(`[^a-z0-9 _-]`)
)

// guideLinks is each link destination in text outside fenced code, a fence as the budget test reads one; a reference
// label holding an escaped bracket is not read.
func guideLinks(text string) []string {
	lines := strings.Split(text, "\n")
	fenced := ""
	for i, line := range lines {
		t := strings.TrimSpace(line)
		switch {
		case fenced != "":
			if strings.HasPrefix(t, fenced) && strings.Trim(t, fenced[:1]) == "" {
				fenced = ""
			}
			lines[i] = ""
		case codeFence.MatchString(line):
			f := codeFence.FindStringSubmatch(line)
			fenced, lines[i] = f[2]+f[3], ""
		}
	}
	var links []string
	for _, m := range guideLink.FindAllStringSubmatch(strings.Join(lines, "\n"), -1) {
		links = append(links, m[1]+m[2]+m[3]+m[4])
	}
	return links
}

// TestGuides is the one test of every guide page: adding a guide adds its file and nothing here.
func TestGuides(t *testing.T) {
	pages, _ := fs.Glob(assets.FS, "docs/guides/*.md")
	if len(pages) == 0 {
		t.Fatal("no guide under docs/guides/")
	}
	for _, page := range pages {
		t.Run(page, func(t *testing.T) {
			text, _ := fs.ReadFile(assets.FS, page)
			front, ok := frontMatter(string(text))
			var g struct {
				Covers      []string
				Description string
			}
			if err := yaml.Unmarshal([]byte(front), &g); !ok || err != nil {
				t.Fatalf("no front matter, or it does not parse: %v", err)
			}
			if len(g.Covers) == 0 || slices.ContainsFunc(g.Covers, func(c string) bool { return strings.TrimSpace(c) == "" }) {
				t.Errorf("covers: %q holds no pattern", g.Covers)
			}
			if s := strings.TrimSpace(g.Description); s == "" || strings.Contains(s, "\n") {
				t.Errorf("description: %q is not one line", g.Description)
			}
			for _, link := range guideLinks(string(text)) {
				target, anchor, _ := strings.Cut(link, "#")
				// A URL leaves the embedded files.
				if linkURL.MatchString(target) {
					continue
				}
				linked := text
				if target != "" {
					var err error
					if linked, err = fs.ReadFile(assets.FS, path.Join("docs/guides", target)); err != nil {
						t.Errorf("%s does not resolve inside the embedded files: %v", link, err)
						continue
					}
				}
				named := func(h []string) bool {
					return strings.ReplaceAll(anchorPunct.ReplaceAllString(strings.ToLower(h[1]), ""), " ", "-") == anchor
				}
				if anchor != "" && !slices.ContainsFunc(guideHeading.FindAllStringSubmatch(string(linked), -1), named) {
					t.Errorf("%s names no heading of %s", link, cmp.Or(target, page))
				}
			}
		})
	}
	t.Run("links", func(t *testing.T) {
		for _, c := range []struct{ text, want string }{
			{"[a](../review.md#verdict)", "../review.md#verdict"},
			{`[a](../review.md "title")`, "../review.md"},
			{"[a](<../review.md#verdict>)", "../review.md#verdict"},
			{"[a](<../a b.md>)", "../a b.md"},
			{"[a][r]\n\n[r]: ../a.md", "../a.md"},
			{"   [r]: <../a b.md>", "../a b.md"},
			{"> > [r]:\n> >   ../a.md", "../a.md"},
			{"- [r]: ../a.md\n1. [s]:\n   <../b.md>", "../a.md ../b.md"},
			{"```\n[r]: ../a.md\n[a](../b.md)\n```\n[c](../c.md)", "../c.md"},
			{"~~~ text\n[a](../a.md)\n~~~~\n[r]: ../c.md", "../c.md"},
			{"````md\n```\n[a](../a.md)\n```\n````\n[c](../c.md)", "../c.md"},
			{"- ```toml\n  [r]: ../a.md\n  ```\n- [c](../c.md)", "../c.md"},
			{"```\n[a](../a.md)", ""},
			{"``` `x` ```\n[a](../a.md)", "../a.md"},
		} {
			if got := strings.Join(guideLinks(c.text), " "); got != c.want {
				t.Errorf("guideLinks(%q) = %q, want %q", c.text, got, c.want)
			}
		}
	})
}
`````
