---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - assets/docs/guides/bash.md
verify:
  - test -f assets/docs/guides/bash.md && make lint
  - out=$(go test -count=1 -v ./...) && printf '%s\n' "$out" | grep -q '^--- PASS[:] TestGuides ' && printf '%s\n' "$out" | grep -q '^    --- PASS[:] TestGuides/docs/guides/bash\.md '
  - test "$(grep '^## ' assets/docs/guides/bash.md | tr '\n' /)" = '## Authority/## Version/## Packages/## Errors/## Expressions/## Names/## Comments/## Output/## Tests/## Checks/## For reviewers/## Sources/' && test "$(grep -c '^covers' assets/docs/guides/bash.md)" = 1 && grep -qx "covers[:] \['[*][.]sh'\]" assets/docs/guides/bash.md
  - awk -F'|' '/^## /{s=$0; next} {gsub(/\\\|/, "")} s ~ /^## (Packages|Errors|Expressions|Names|Comments|Output)$/ && /^\|/ && !/^\| *-/ && !/^\| Pattern /{n[s]++; if (NF != 5) bad=1; for (i=2; i<=4; i++) if ($i ~ /^ *$/) bad=1} s == "## Tests" && /./{t++; if ($0 !~ /^Neither source says how to name or write Bash tests[.]$/) bad=1} END{exit bad || t != 1 || length(n) != 6}' assets/docs/guides/bash.md && test "$(grep '^|.*readarray' assets/docs/guides/bash.md | tr -s ' ')" = '| Lines collected into an array are read with `readarray -t` (Bash 4) from `< <(…)`, not from a pipe; `for` over `$(…)` splits on whitespace, not on lines; the command'\''s exit status is lost through `< <(…)` | `for host in $(list_hosts); do probe "${host}"; done` | `readarray -t hosts < <(list_hosts)`, then `for host in "${hosts[@]}"; do probe "${host}"; done` |'
  - grep -qF 'Written for Bash 5.3.' assets/docs/guides/bash.md && t=$(tr -s '\n' ' ' <assets/docs/guides/bash.md) && for s in 'Check the Bash the project pins, if any' 'intended invocation runs' '`# shellcheck shell=bash`' 'its `|` or `|&` at the end of the line before the break' 'as committed on the main branch, so the entry runs once the plan has merged' 'a script with no extension is formatted but not checked'; do printf '%s\n' "$t" | grep -qF "$s" || exit 1; done && ! grep -qiE 'modern (idiom|bash|shell|form|style)' assets/docs/guides/bash.md
  - d=$(mktemp -d) && sc=$(nix build --no-link --print-out-paths --inputs-from . nixpkgs#shellcheck.bin) && awk -F'|' -v d="$d" '/^## /{s=$0; next} s ~ /^## (Packages|Errors|Expressions|Names|Comments|Output)$/ && /^\|/ && !/^\| *-/ && !/^\| Pattern /{gsub(/\\\|/, "\001"); for (i=3; i<=4; i++) {c=$i; f=d "/c" ++k ".sh"; print "#!/usr/bin/env bash\nsrc=$1 dest=$2 log=$3 name=$4 count=$5 cache_dir=$6 CACHE_DIR=$7 flags=$8 codes=() hosts=()" >f; if (c ~ /``/ || gsub(/`/, "`", c) % 2) bad=1; while (match(c, /`[^`]+`/)) {x=substr(c, RSTART+1, RLENGTH-2); gsub(/\001/, "|", x); print x >f; n++; c=substr(c, RSTART+RLENGTH)} print "\072 \"${src}\" \"${dest}\" \"${log}\" \"${name}\" \"${count}\" \"${cache_dir}\" \"${CACHE_DIR}\" \"${codes[@]}\" \"${flags[@]}\" \"${hosts[@]}\"" >f; close(f)}} END{exit bad || n <= 30 || k != 42}' assets/docs/guides/bash.md && "$sc/bin/shellcheck" -e SC2329 "$d"/c*.sh
  - d=$(mktemp -d) && go build -o "$d/bin/koryph" ./cmd/koryph && sc=$(nix build --no-link --print-out-paths --inputs-from . nixpkgs#shellcheck.bin) && PATH="$d/bin:$sc/bin:$PATH" && mkdir -p "$d/fx/scripts" && sed -n '/^```toml$/,/^```$/p' assets/docs/guides/bash.md | sed '1d;$d' >"$d/fx/koryph.toml" && printf '[[tool]]\nname = "shellcheck"\nglob = "*.sh"\ncheck = ["shellcheck", "--source-path=SCRIPTDIR"]\n' | cmp -s - "$d/fx/koryph.toml" && cd "$d/fx" && export GIT_CONFIG_GLOBAL=/dev/null GIT_AUTHOR_NAME=fx GIT_AUTHOR_EMAIL=fx@example.invalid GIT_COMMITTER_NAME=fx GIT_COMMITTER_EMAIL=fx@example.invalid && git init -q -b main && printf '# shellcheck shell=bash\n# Says hello.\nlib::hello() {\n  echo hello\n}\n' >scripts/lib.sh && printf '#!/usr/bin/env bash\n# Runs the library.\nsource "$(dirname "$0")/lib.sh"\nlib::hello\n' >scripts/run.sh && git add -A && git commit -q -m fx && koryph lint && printf '#!/usr/bin/env bash\nlet i=1\necho "$i"\n' >scripts/style.sh && ! o=$(koryph lint 2>&1) && printf '%s\n' "$o" | grep -qF 'files fail shellcheck' && printf '%s\n' "$o" | grep -qF SC2219 && rm scripts/style.sh && printf '#!/usr/bin/env bash\necho a \\\n  | sort \\\n  |& cat\n' >scripts/pipe.sh && koryph fmt scripts/pipe.sh && grep -qx 'echo a |' scripts/pipe.sh && grep -qx '  sort |&' scripts/pipe.sh && koryph lint
  - test "$(sed -n '/^## Sources/,$p' assets/docs/guides/bash.md | grep -oE '\(https[:]//[^)]*\)' | tr -d '()' | tr '\n' ' ')" = 'https://github.com/mvdan/sh https://google.github.io/styleguide/shellguide.html https://www.shellcheck.net/ ' && ! grep -qE '[Aa]dapt|CC BY|GPL|licen[cs]e' assets/docs/guides/bash.md && grep -qx '<!-- SPDX-License-Identifier[:] Apache-2.0 -->' assets/docs/guides/bash.md && grep -q '^<!-- SPDX-FileCopyrightText[:] ' assets/docs/guides/bash.md && tr -s '\n' ' ' <assets/docs/guides/bash.md | grep -qF "Where they differ, the one listed first wins; the project's own page wins over all of them."
  - make site-build && test -f site/dist/workflow/guides/bash/index.html
  - test "$(grep -E '^[[:space:]]*- \[.\] AC(4|5|2[5-8]|31)[:]' specs/language-guides.md | sed 's/^[[:space:]]*//' | cut -d ':' -f1 | tr '\n' ' ')" = '- [x] AC4 - [ ] AC5 - [ ] AC25 - [ ] AC26 - [x] AC27 - [x] AC28 - [ ] AC31 '
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0136: the Bash guide

No Bash guide ships: `assets/docs/guides/` holds only `go.md` once plan 0134 merges. This plan
is one of row 6 of the language guides'
[order of building](../specs/language-guides.md#order-of-building): it writes
`assets/docs/guides/bash.md` (UC7, F4 to F11, F21), the `bash` row of F11, with the Go guide of
0134 as its model. It builds the Bash part of AC5, AC25, AC26 and AC31, which stay open until
every active guide holds them, and passes AC4's one test of all guides. It ticks no box, touches
no spec, no test and not `koryph.toml`, and shares no file with the other row 6 plans or with
4b. Row 4b waits for it: AC9 loads `guides: [go, bash]`.

**Preconditions for approval**: 0154 (the spec amendments), 0167 (the budget test, row 3) and
0168 (the guide's parts, the order of authority, F6's test tools, AC5 and AC25) are merged at
`0aef62a`. **0134 (row 4a: the Go guide, `TestGuides` and its ticks of AC4, AC27 and AC28) is
approved, being built; merges first**: the order of building builds row 6 once 4a has
merged, verify line 2 needs `TestGuides`, and verify line 10 reads 0134's ticks. If 0134's
`TestGuides`, its Go page's Authority or For reviewers sentences, or its ticks change before it
merges, this plan's matching text and lines are revised before approval. Every verify line is
rerun on the `main` that holds 0134 before approval.

Nothing loads the page until loading (row 4b) is built: it is installed with the other docs as
`.koryph/docs/guides/bash.md` and shown on the site.

```mermaid
flowchart LR
  S["Google's Shell Style Guide, shfmt's manual,<br/>ShellCheck's optional checks: read, none copied"] --> G["assets/docs/guides/bash.md<br/>covers:, description:"]
  T["each before and after, in a script of its own<br/>with its inputs defined: ShellCheck 0.11.0 silent"] --> G
  G --> X["TestGuides (0134):<br/>front matter, links"]
  G --> E["embedded, installed as<br/>.koryph/docs/guides/bash.md"]
  M["the entry measured through koryph lint:<br/>a finding of any severity fails it"] --> G
```

## Steps

1. **Read the sources.** Before writing, the implementer reads each source the page cites
   (UC7 precondition): Google's Shell Style Guide, every section
   (<https://google.github.io/styleguide/shellguide.html>), and shfmt's manual
   (<https://github.com/mvdan/sh>, `cmd/shfmt/shfmt.1.scd`), for what `koryph fmt`'s
   `shfmt -i 2 -ci` rewrites. ShellCheck is linked and run, never cited for text (F11); the
   implementer reads its list of optional checks (its wiki's `Optional` page) to know which of
   the guide's rules it reports only when enabled. A pattern below that Google's guide does not
   state is dropped.

2. **`assets/docs/guides/bash.md`** (F4 to F11). Front matter, the Apache-2.0 SPDX header as on
   every page, then a `##` heading for each of F10's six parts, in the Go guide's order, with
   one added part, Expressions, after Errors (F10 allows one a language needs): Authority,
   Version, Packages, Errors, Expressions, Names, Comments, Output, Tests, Checks, For
   reviewers, Sources. Every sentence and every before and after is koryph's own; the page cites
   and links each source and copies, adapts and names the licence of none (F8, AC5, AC31).
   Google's example names (`mybinary`, `BACKUP_DIR`, `cleanup`, `make-template`, the `tar` pipe)
   are not reused.

   ```yaml
   covers: ["*.sh"]
   description: How to write Bash's files, errors, expressions, names, comments and output where shfmt and ShellCheck say nothing.
   ```

   `koryph fmt` rewrites the list as `['*.sh']`; it parses the same. Verify line 3 requires that
   line.

   - **Authority** (F8): the Go guide's two sentences, word for word.

   - **Version** (F7): "Written for Bash 5.3." (the pinned nixpkgs' `bash`, 5.3p20). Bash has
     no one file that declares its version, so the page tells the agent to check two things:
     the Bash the project pins in its toolchain, if it pins one, and the Bash the script's
     intended invocation runs. `#!/usr/bin/env bash` takes the first `bash` on the caller's
     `PATH`, so a script tested in the dev shell can meet an older Bash, such as macOS's
     `/bin/bash`, when run outside it. The agent writes only what that Bash allows. The one
     pattern that needs a version names it: `readarray` (Bash 4), as Google's guide states.

   - **The patterns** (F6): one table a part, `| Pattern | Before | After |`, each row one
     pattern of Google's guide that ShellCheck 0.11.0 does not report by default:

     - Packages (Bash has none; the part is about files): an executable ends in `.sh` or has
       no extension, a library ends in `.sh` and is not executable; constants, then every
       function, only `source`, `set` and constants before them; `main` as the last function,
       called by the last non-comment line, once a script has any other function; a library's
       functions prefixed with its name and `::`; a script past about 100 lines, or with
       complex branching, rewritten in a structured language.
     - Errors: a command whose failure matters checked where it runs (`if ! …`); `PIPESTATUS`
       copied before any other command.
     - Expressions (the added part: none of the six fits them): conditions in `[[ … ]]` with
       `==`, `-z` and `-n`; numbers compared in `(( … ))`; a list of words an array, never a
       string through `eval`; a command's lines read by `readarray -t` (Bash 4), then looped
       over as an array, never split by `for`. The row says that `readarray` returns 0 even
       when the command fails (measured: a producer that prints one line and returns 12 leaves
       `readarray` at 0 with one element), so it suits only a list that may come back partial;
       its example probes hosts, where a partial list does no harm, and the Before, a `for`
       over `$(…)`, ignores the status too. No `while read` fallback: in its plain form
       ShellCheck reports it (SC2162, `read` without `-r`). No pattern for checking the
       producer: Google's guide states none.
     - Names: lower case and `_` for functions and variables; constants and exported
       variables upper case, at the top, constants `readonly`; a function's variables `local`;
       file names lower case, joined by `_` or nothing; `name()`, with `function` everywhere in
       a project or nowhere.
     - Comments: a header comment saying what the file holds; a header on each library
       function and each function not short and obvious, with what it does, its globals,
       arguments, output and return values; comments only on the tricky or unusual; a `TODO`
       naming who knows the problem.
     - Output: error messages to standard error through one function, results on standard
       output.
     - Tests (F6): no table, one sentence: "Neither source says how to name or write Bash
       tests." It names no test tool, runner or assertion library, since no naming convention
       depends on one, and sets no duty on a project.

     Left out because ShellCheck reports them by default (each probed, exit 1): backticks
     (SC2006), `let` (SC2219), `expr` (SC2003), `$[ … ]` (SC2007), an unquoted expansion and a
     string of flags expanded unquoted (SC2086), `$*` unquoted (SC2048), `local x="$(cmd)"`
     (SC2155), an array filled from unquoted `$(ls …)` (SC2207), a variable set in a piped
     `while` and read after it (SC2030, SC2031), `for` over `$(ls)`, `$(find)` or `$(cat)`
     (SC2045, SC2044, SC2013), `rm *` (SC2035), an alias that expands at definition (SC2139),
     `sed` for a substitution parameter expansion does (SC2001), `(( $? != 0 ))` after a command
     (SC2181), `$` inside `$(( … ))` (SC2004), and `<` or `>` against a number in `[[ … ]]`
     (SC2071). Left out because shfmt rewrites them: indentation, `; then` and `; do` on the
     opening line, a case's layout, spacing inside `$( … )`. The condition and number rows
     stay: `[ … ]`, `=` and `[[ x -gt 3 ]]` pass ShellCheck's defaults, its
     `require-double-brackets` being optional.

   - **Checks** (F9, AC25, AC26): two tools, one form each. shfmt is built in (`format.go`
     `kinds`: `shfmt -i 2 -ci`, on `*.sh` and on an extensionless file whose `#!` names `bash`
     or `sh`), so the page names it with no entry. Its layout wins over the style guide's: the
     guide puts a split pipeline's `|` at the start of the next line, and `shfmt -i 2 -ci`,
     without `-bn`, puts the operator, `|` or `|&`, at the end of the line before the break
     (measured: `echo a \`, `  | sort \`, `  |& cat` becomes `echo a |`, `  sort |&`, `  cat`;
     verify line 7). ShellCheck is the one entry:

     ```toml
     [[tool]]
     name = "shellcheck"
     glob = "*.sh"
     check = ["shellcheck", "--source-path=SCRIPTDIR"]
     ```

     The page says before the block: that the entry is copied into `koryph.toml` by an approved
     plan and runs only once that plan has merged, since koryph reads `koryph.toml` as committed
     on the main branch (`docs/user/config.md`, `koryph.toml`), with `shellcheck` on `PATH` from
     the project's dev shell ([engine](../specs/engine.md) F24); that its check exits 1 on a
     finding of any severity (ShellCheck's `info` and `style` included); what
     `--source-path=SCRIPTDIR` is for; that a library with no `#!` line opens with
     `# shellcheck shell=bash`, since the glob gives it to ShellCheck as a file of its own,
     which otherwise reports SC2148; and that the glob reaches only `*.sh`, so a script with no
     extension is formatted but not checked (the owner's `covers:` decision, 6).
     Why this shape, each measured (see [Trial](#trial)):

     - `glob = "*.sh"`: `koryph lint` appends every tracked `*.sh`, so a library a script
       sources is given with it and ShellCheck follows it. Without the glob, ShellCheck runs
       with no file and exits 3 with its usage.
     - `--source-path=SCRIPTDIR`: run from the project's top, ShellCheck resolves
       `source "$(dirname "$0")/lib.sh"` against the working folder, does not find it and
       reports SC1091 (`info`, exit 1), though both files are given. With the option it looks
       in the script's own folder and passes. `-x` alone does not help: ShellCheck still looks
       for `./lib.sh` in the working folder (exit 1).
     - No `write`: ShellCheck rewrites nothing, and the spec names no Bash fixer. No
       `commit = true`: the spec does not ask for the commit hooks to run it.

   - **For reviewers** (F21): the Go guide's sentence, linking `../review.md#verdict`.

   - **Sources** (F8, F11): a numbered list in the order of authority (F11: the formatter's
     output, then the maintainers' guide, a rank skipped since Bash's maintainers publish none,
     then the guide F11 cites), each linked:

     1. [shfmt](https://github.com/mvdan/sh): its output, as `koryph fmt` runs it;
     2. [Google's Shell Style Guide](https://google.github.io/styleguide/shellguide.html).

     Then one line: "Run, never copied: [ShellCheck](https://www.shellcheck.net/)'s findings."
     No licence is named. Verify line 8 holds these URLs in this order, refuses the words
     `adapt`, `CC BY`, `GPL` and `licence` anywhere on the page, and requires both SPDX comments
     of the Apache-2.0 header (AC31) and the Authority's order of precedence (F8). It does not
     judge originality: a credit in other words, such as "Based on Google's guide", passes it.
     Whether the page copies, adapts or credits a source is the review's to judge by comparing
     the page with the sources (N5).

3. **The spec stays as it is.** This plan ticks nothing: AC5, AC25, AC26 and AC31 wait for the
   other active guides. Verify line 10 checks, at any indentation, that the boxes this plan
   builds toward are as 0134 leaves them: AC4, AC27 and AC28 ticked; AC5, AC25, AC26 and AC31
   open.

## Expected size

0 added product lines; `size: 1` because approve takes a positive number, as row 6 says.
`git diff --numstat` in the scratch clone: `assets/docs/guides/bash.md` 109 (docs, `*.md`).

The page is 109 lines, at F10's "about 100" (N1, not gating). 33 are the six tables, 21 of
them pattern rows; 6 the `toml` block; 9 the Checks paragraph, which the previous cycle grew by 3
for the entry's prerequisites and the extensionless script.

## Trial

**Base**: a scratch clone of `0aef62a` (0154, 0167 and 0168 merged) with 0134's two files as
its draft's Trial page and Trial test give them (`go.md` SHA-256
`68aeba13…6a1e`, `guides_test.go` `ebb884d5…ef28`, both matching the hashes that draft
records) and its ticks of AC4, AC27 and AC28, committed as the base. `.koryph/` written by
`koryph enter`; `koryph` built from the clone, first on `PATH`. Then the page of
[Trial page](#trial-page), formatted with `koryph fmt` (109 lines, SHA-256 `297e1d3e…fa54`),
committed. Tools: the dev shell's `shfmt 3.14.1` and `bash 5.3.20`; ShellCheck 0.11.0 from the
pinned nixpkgs (`nix build --inputs-from . nixpkgs#shellcheck.bin`), as lines 6 and 7 fetch
it. The dev shell holds no ShellCheck: the one its `PATH` finds is the host's
`/opt/homebrew/bin/shellcheck`, which no line uses.

**Verify lines**, each parsed from the front matter with `go.yaml.in/yaml/v3` (ten plain
strings, none holding `: `, each passing `sh -n`) and run with `sh` from the clone's top in
`nix develop`. On the base, the page absent: lines 1, 3, 7 and 8 exit 1, lines 4, 5 and 6 exit
2, line 10 exits 0 (it checks 0134's ticks, which the base holds). With the page: lines 1 and 3
to 10 exit 0; line 9 builds 34 pages, `guides/go/` and `guides/bash/` among them. Line 2 was
not run as written, since the host was loaded: in its place
`go test -count=1 -v -run '^(TestGuides|TestBudget)$' ./internal/engine` exited 0, with
`--- PASS: TestGuides`, `--- PASS: TestGuides/docs/guides/bash.md`,
`--- PASS: TestGuides/docs/guides/go.md` and `--- PASS: TestBudget`. The whole suite is line
2's to run on `main` before approval. This cycle, after Tests' sentence lost its second clause
(the page's only change, `koryph fmt` leaving it as is), all ten lines were reparsed with `yq`
(go-yaml v3: ten strings, each passing `sh -n`), and lines 3, 4, 5, 6 and 8 exited 0 on the page
in `nix develop` (line 6 with `--inputs-from` naming the checkout); lines 1, 2, 7, 9 and 10, whose
inputs the cut leaves alone, were not rerun.

**Every before and after checked**: line 6 writes each Before and After cell to a script of
its own (42 scripts, 21 rows), each code span of the cell on its own line (`\|` read as `|`),
between a fixed head that defines the page's inputs from the script's arguments
(`src=$1 dest=$2 log=$3 name=$4 count=$5 cache_dir=$6 CACHE_DIR=$7 flags=$8 codes=() hosts=()`)
and a tail that reads each of them, and runs ShellCheck with its defaults less SC2329 (a
function never called) on all 42. A cell's names are thus checked in its own context: a name
the cell reads but neither it nor the head sets is SC2154, and one it sets and nothing reads is
SC2034. Exit 0. A renamed input fails the line until the head names it, which fails closed.

**Guide checks**, each mutation of the page or the spec exiting non-zero on the line named;
the rows for line 3, line 8 and the last for line 4 this cycle, the rest the previous one:

| Line | Mutation                                                                                                | Exit |
| ---- | ------------------------------------------------------------------------------------------------------- | ---- |
| 3    | `covers:` made `['*.bash']` (the review's case); a second line `covers: ['*.bash']` added               | 1    |
| 4    | `; or` `` `while read -r` `` appended to the `readarray` Pattern cell (the review's case)               | 1    |
| 4    | the `readarray` row duplicated                                                                          | 1    |
| 4    | Tests' sentence given back "; the project's own page names their runner"                                | 1    |
| 5    | "as committed on the main branch" made "as committed on main"                                           | 1    |
| 5    | the pipeline sentence cut back to its `\|` alone; "is formatted but not checked" made "is not checked"  | 1    |
| 6    | `"${name}"` made `"${nmae}"` in `greet`'s After (the review's case)                                     | 1    |
| 6    | `local name=$1` made `local nmae=$1`; `codes=(` made `cdoes=(`; the loop's `"${host}"` made `"${hots}"` | 1    |
| 6    | an After made ``` ``now=`date` `` ```; a Before made `echo $1`                                          | 1    |
| 7    | the check made `["true"]`; a `name = 'shfmt'` entry added                                               | 1    |
| 8    | "wins over all of them" made "comes last" (the review's case); "listed first" made "listed last"        | 1    |
| 10   | AC5 ticked; AC4 unticked; AC31 ticked under two spaces                                                  | 1    |

Line 8 exits 0 with "Based on" put before Google's link: the review's case, left to the review
as step 2 says.

Rows of earlier cycles, run on the earlier page with the lines as they then stood and not
rerun this cycle except where the table above repeats them: line 2 failed with `covers: []`
and with the `verdict` link made `#verdicts`; line 3 with Output renamed Logging and with For
reviewers made plain text; line 4 with `(Bash 4)` removed, a Before cell emptied, a row cut to
two cells, a table added under Tests, and Tests' sentence cut, replaced by or followed by "Use
Bats as the test runner."; line 5 with `Bash 5.2`, "Use modern idioms." added, the project pin
or the invocation clause cut, and `# shellcheck shell=bash` cut; line 6 with the pipe's
`"${log}"` unquoted and an After made `i=$[2 * 10]`; line 7 with the check made `["shellcheck"]`
(exit 3, SC1091 on `run.sh`) and with the glob removed (exit 3, ShellCheck's usage); line 8 with
the sources swapped, `(GPL-3.0)`, `(CC BY 3.0)` or `Adapted from` added, the
`SPDX-License-Identifier` line cut, and ShellCheck's link made plain text.

Line 7's fixture: a repository with `scripts/lib.sh` (a library function under
`# shellcheck shell=bash`, no `#!`) and `scripts/run.sh`, which sources it as
`"$(dirname "$0")/lib.sh"`, committed unsigned on `main` with `GIT_CONFIG_GLOBAL=/dev/null`, so
koryph reads its `koryph.toml` as the page says; `koryph.toml` is the page's `toml` block, byte
for byte the one approved entry, and ShellCheck is on `PATH`. It runs, in order: `koryph lint`
passes; a `scripts/style.sh` holding only a style finding that shfmt leaves alone (`let i=1`,
SC2219) fails it with `files fail shellcheck` and `SC2219`; that file removed, a
`scripts/pipe.sh` with a pipeline split before `|` and before `|&` is rewritten by
`koryph fmt scripts/pipe.sh` to end those lines with `|` and `|&`, the Checks part's claim;
`koryph lint` then passes.

**`readarray`**, in the dev shell's Bash 5.3.20: with `list_jobs() { echo one; return 12; }`,
`readarray -t jobs < <(list_jobs)` returns 0 with one element. Hence the row's sentence.

## Risks

- **0134 is not merged.** Lines 2 and 10 fail until it is; a change to its test, its page's
  shared sentences or its ticks revises this plan (see the preconditions).
- **Lines 6 and 7 need ShellCheck from the nix store**: koryph's dev shell holds none, and the
  first run fetches it from the binary cache.
- **A ShellCheck release that reports more by default** can turn a row's before into a finding;
  line 6 then fails and the row is dropped, as F6 asks.
- Known limit, now on the page: a script with no extension is formatted by `koryph fmt` but
  matched by neither `covers:` nor the entry's glob, so ShellCheck does not check it.
- Known limit: a script that sources a file the glob does not give fails with SC1091; a
  `# shellcheck source=` directive resolves a path ShellCheck cannot work out, but gives it no
  file.

## Decisions

The owner's, 2026-12-15:

1. **Where a project declares its Bash**: as drafted; the project's pin, if any, and the Bash the
   intended invocation runs; no pattern for the `#!` line.
2. **Order of authority**: shfmt's output, then the maintainers' guide (Bash's publish none),
   then Google's guide (plan 0168); `koryph fmt` keeps `shfmt -i 2 -ci`, without `-bn`.
3. **The parts**: F10's six kept, Packages about files; Tests says how tests are named and
   written per the sources (they say nothing) and leaves the runner to the project's own page;
   the expression rows move to an added Expressions part (plan 0168).
4. **`--source-path=SCRIPTDIR`**: kept, as drafted.
5. **ShellCheck's optional checks**: off; the entry runs ShellCheck's defaults, as drafted.
6. **`covers:`**: `["*.sh"]` only, as drafted.
7. **The issue**: `issue: none` until one is named.

## Trial page

`assets/docs/guides/bash.md` exactly as the trial ran it (109 lines, SHA-256 `297e1d3e…fa54`,
formatted with `koryph fmt`), for the review of AC5 and of its originality.

````markdown
---
covers: ['*.sh']
description: How to write Bash's files, errors, expressions, names, comments and output where shfmt and ShellCheck say nothing.
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Bash

## Authority

This page states its [sources](#sources) in koryph's own words and copies none of their text.
Where they differ, the one listed first wins; the project's own page wins over all of them.

## Version

Written for Bash 5.3. Check the Bash the project pins, if any, and the one the script's intended
invocation runs: `#!/usr/bin/env bash` takes the first on the caller's `PATH`, which outside the dev
shell may be older, such as macOS's `/bin/bash`. Write only what that Bash allows.

## Packages

Bash has no packages; its unit is the file.

| Pattern                                                                                                                       | Before                             | After                                                              |
| ----------------------------------------------------------------------------------------------------------------------------- | ---------------------------------- | ------------------------------------------------------------------ |
| An executable ends in `.sh` or has none; a library ends in `.sh` and is not executable                                        | `lib/strings.bash`, executable     | `lib/strings.sh`, not executable                                   |
| Constants first, then every function; only `source`, `set` and constants come before the functions                            | a command between two functions    | every function above the first command                             |
| A script with any function besides `main` puts its commands in `main`, the last function, called by its last non-comment line | commands after the functions       | `main "$@"` as the last non-comment line                           |
| A library's functions carry its name and `::`                                                                                 | `trim() { :; }` in `strings.sh`    | `strings::trim() { :; }`                                           |
| A script that passes about 100 lines or branches in complex ways is rewritten in a structured language                        | a 300-line script that parses JSON | the logic in the project's main language, called by a short script |

## Errors

| Pattern                                                                                  | Before                           | After                                                                   |
| ---------------------------------------------------------------------------------------- | -------------------------------- | ----------------------------------------------------------------------- |
| A command whose failure matters is checked where it runs                                 | `mv "${src}" "${dest}"`          | `if ! mv "${src}" "${dest}"; then err "cannot move ${src}"; exit 1; fi` |
| Each part of a pipeline is checked through `PIPESTATUS`, copied before any other command | `sort "${log}" \| uniq -c` alone | `codes=("${PIPESTATUS[@]}")` on the next line, then each code tested    |

## Expressions

| Pattern                                                                                                                                                                              | Before                                                | After                                                                                            |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| A condition is `[[ … ]]`, which neither splits words nor expands globs, with `==`, `-z` and `-n`                                                                                     | `if [ "${name}" = "" ]; then exit 1; fi`              | `if [[ -z "${name}" ]]; then exit 1; fi`                                                         |
| Numbers compare in `(( … ))`; in `[[ … ]]`, `<` and `>` compare text                                                                                                                 | `if [[ "${count}" -gt 3 ]]; then exit 1; fi`          | `if (( count > 3 )); then exit 1; fi`                                                            |
| A list of words, a command's flags above all, is an array, never a string run through `eval`                                                                                         | `eval "rsync ${flags} src/ dest/"`                    | `flags=(--archive --delete)`, then `rsync "${flags[@]}" src/ dest/`                              |
| A command's lines are read with `readarray -t` (Bash 4), never split by `for`; `readarray` returns 0 even when the command fails, so it suits only a list that may come back partial | `for host in $(list_hosts); do probe "${host}"; done` | `readarray -t hosts < <(list_hosts)`, then `for host in "${hosts[@]}"; do probe "${host}"; done` |

## Names

| Pattern                                                                                                        | Before                                        | After                                        |
| -------------------------------------------------------------------------------------------------------------- | --------------------------------------------- | -------------------------------------------- |
| Functions and variables are lower case, words joined by `_`                                                    | `parseArgs() { :; }`                          | `parse_args() { :; }`                        |
| A constant or an exported variable is upper case and set at the top of the file; a constant is made `readonly` | `cache_dir=/var/cache/app` used as a constant | `readonly CACHE_DIR=/var/cache/app`          |
| A function's variables are `local`                                                                             | `greet() { name=$1; echo "${name}"; }`        | `greet() { local name=$1; echo "${name}"; }` |
| A file's name is lower case, words joined by `_` or by nothing                                                 | `prune-cache.sh`                              | `prune_cache.sh`                             |
| A function is declared `name()`, and `function` is used in every file of a project or in none                  | `function prune { :; }`                       | `prune() { :; }`                             |

## Comments

| Pattern                                                                                                                                       | Before                           | After                                                                    |
| --------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------- | ------------------------------------------------------------------------ |
| A file opens with a comment that says what it holds                                                                                           | code on the line after `#!`      | `# Prunes the cache in CACHE_DIR.` after `#!`                            |
| A library function, and any function not short and obvious, has a header: what it does, then its globals, arguments, output and return values | `prune() { :; }` with no comment | `# Deletes entries older than $1 days.`, `# Globals: CACHE_DIR` above it |
| A comment marks only the tricky or unusual                                                                                                    | `# loop over the files`          | `# Parents first: rsync needs them before children.`                     |
| A `TODO` names who knows the problem best                                                                                                     | `# fix later`                    | `# TODO(ops): handle a full disk.`                                       |

## Output

| Pattern                                                                                   | Before                      | After                                                       |
| ----------------------------------------------------------------------------------------- | --------------------------- | ----------------------------------------------------------- |
| Error messages go to standard error through one function; results stay on standard output | `echo "cannot move ${src}"` | `err() { echo "$*" >&2; }`, then `err "cannot move ${src}"` |

## Tests

Neither source says how to name or write Bash tests.

## Checks

`koryph fmt` formats Bash itself with shfmt, as `shfmt -i 2 -ci`, on `*.sh` and on a file with
no extension whose `#!` line names `bash` or `sh`; it needs no entry. Its layout wins where the
style guide's differs: where a pipeline is split, shfmt puts its `|` or `|&` at the end of the line
before the break. ShellCheck is a `[[tool]]` entry, copied into `koryph.toml` by an approved plan:
koryph reads that file as committed on the main branch, so the entry runs once the plan has merged,
with `shellcheck` on `PATH` from the project's dev shell. Its check exits 1 on a finding of any
severity, and `--source-path=SCRIPTDIR` lets it follow a `source` relative to the script's own
folder. A library with no `#!` line opens with `# shellcheck shell=bash`, or ShellCheck reports
SC2148. The glob reaches only `*.sh`: a script with no extension is formatted but not checked.

```toml
[[tool]]
name = "shellcheck"
glob = "*.sh"
check = ["shellcheck", "--source-path=SCRIPTDIR"]
```

## For reviewers

No tool above sees the patterns on this page, or a habit brought over from another language: a
reviewer records a departure as a finding that does not gate ([verdict](../review.md#verdict)).

## Sources

1. [shfmt](https://github.com/mvdan/sh): its output, as `koryph fmt` runs it.
2. [Google's Shell Style Guide](https://google.github.io/styleguide/shellguide.html).

Run, never copied: [ShellCheck](https://www.shellcheck.net/)'s findings.
````

## Amendment, 2026-12-15

Code review (research_notes 0136-code-r1 to r3) found rules on the page stricter than Google's guide, among them the `readarray` row that verify line 4 pins word for word. The fixed row replaces the pinned text in line 4; the Trial page above is the page as first approved.
