---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - internal/engine/budget_test.go
  - specs/language-guides.md
verify:
  - make lint
  - out=$(go test -count=1 -run '^TestBudget$' -v ./internal/engine 2>&1); s=$?; printf '%s\n' "$out"; [ "$s" -eq 0 ] || exit "$s"; for f in assets/roles/*.md; do printf '%s\n' "$out" | grep -qE "budget[:] $(basename "$f" .md)[:] [0-9]+ lines, [0-9]+ bytes, [0-9]+ rules; the shared rules [0-9]+ lines; composed more than once[:] (none|[^ ,]+(, [^ ,]+)*)$" || exit 1; done; printf '%s\n' "$out" | grep -qE '^--- PASS[:] TestBudget \('
  - d=$(mktemp -d) && trap 'rm -rf "$d"' EXIT && cp -R go.mod go.sum assets cmd internal "$d" && awk 'BEGIN { while (n++ < 33000) printf "x" }' >>"$d/assets/docs/workflow.md" && yes Line. | head -n 120 >>"$d/assets/AGENTS.md" && (cd "$d/internal/engine" && go test -count=1 -run '^TestBudget$' . >"$d/out" 2>&1; s=$?; cat "$d/out"; [ "$s" -eq 1 ]) && grep -qE '[:] supervisor[:] its start without a plan is [0-9]+, over the ceiling of 32,768 bytes$' "$d/out" && grep -qE '[:] supervisor[:] its start without a plan is [0-9]+, over the ceiling of 500 lines$' "$d/out" && grep -qE '[:] supervisor[:] what every role gets is [0-9]+, over the ceiling of 200 lines$' "$d/out"
  - test "$(grep -E '^[[:space:]]*- \[.\] AC2[0-4][:]' specs/language-guides.md | sed 's/^[[:space:]]*//' | cut -c1-10 | tr '\n' ' ')" = '- [x] AC20 - [x] AC21 - [ ] AC22 - [ ] AC23 - [x] AC24 '
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0167: the budget test, every role's start against its ceilings on each run

Row 3 of the language guides'
[order of building](../specs/language-guides.md#order-of-building) (UC8, F18, F19): the
budget test's baseline. Plan 0133 (row 2) measured every role's start with `koryph brief` and
trimmed `workflow.md` until the supervisor's start was 32,599 bytes, 169 under F18's 32,768.
Only 0133's own `verify:` measured it, once; nothing in koryph's suite measures a start, so the
next page that grows passes a ceiling unseen. This plan adds `TestBudget` in
`internal/engine/budget_test.go`, which runs `koryph brief` for every role without a plan over
the pages koryph ships, reports what each start holds and fails for each ceiling one passes.
It builds AC20, AC21 and AC24, and AC22 for every start as it is today.

**Preconditions for approval:** 0133 merged (its trim and the spec's "Row 2 measures"
sentence) and 0154 merged (the amended order, in which row 3 precedes 4a and the guide plans).
Neither is merged at `034576e`, so the trial below ran on bases that apply them. Before
approval, all five verify lines run on a scratch checkout of `main` after both merge, with
this plan applied, and their results replace the trial's.

```mermaid
flowchart LR
  R["assets/roles/*.md:<br/>every role, no list"] --> B["koryph brief ROLE<br/>in a doctored clone"]
  B --> M["measure: lines, bytes,<br/>rules, the shared rules' lines,<br/>pages composed more than once"]
  M --> L["t.Log: one report line a role"]
  M --> C{"past 200, 500 lines<br/>or 32,768 bytes?"}
  C -->|yes| F["t.Error: the role, the figure<br/>and the ceiling"]
  C -->|no| P[pass]
  S["subtests: each ceiling at its edge, the scan,<br/>a page lengthened, a page composed twice"] --> M
```

## Steps

1. **`internal/engine/budget_test.go`** (F19, UC8; AC20, AC21, AC22, AC24), the Apache-2.0
   SPDX header, package `engine`; its exact text is in [Trial test](#trial-test).

   - **What is measured.** `TestBudget` takes a `doctored` clone (`doctor_test.go`), as
     `TestRoleInstructions` does: its `koryph.toml` has no `[instructions]`, and `TestMain`'s
     `XDG_CONFIG_HOME` holds no `tiers.toml`, so each start is the pages koryph ships with no
     user setting. It runs `koryph brief <role>` for each page `roles/*.md` in `assets.FS`, so
     a new role is measured by its page alone (no list names a role).
   - **`measure(role, start string) (string, []string)`**, counted as `koryph brief` prints a
     start (F18):
     - lines: the newlines, as `wc -l` counts them; bytes: its length;
     - what every role gets: the `<shared-rules>` element, its two tags included (86 lines
       today, the figure 0133 recorded). koryph ships no page for `[instructions].all`, and a
       project's own pages are not checked (Out of scope), so the element is all of it;
     - one scan of the start's lines: an element opens on a line such as
       `<page path="…" replaced-by="…">` (`shared-rules` or `role` for `page`, `replaced-by=`
       only for a replaced page) outside any element and closes on its own `</…>` outside
       fenced code; a fence opens on three or more backticks or tildes, alone or after a list
       marker, a backtick fence's line holding no other backtick, and closes on a line of the
       same character, at least as long, and nothing else;
     - rules (F19 asks the test to state how they are counted; no ceiling): inside an element
       and outside fenced code, each list item (a line that starts, after spaces, with `-`,
       `*`, `+` or a number and `.` or `)`, then a space or tab), one that opens a fence
       included, and each table row below a header and its separator line, indented or not,
       each separator cell holding a dash and a row of dashes inside a table being a row; the
       rule is the comment above the regular expressions;
     - pages composed more than once: each file, the `replaced-by=` one where there is one,
       that more than one element opened by the scan names (UC8 3b), so a tag a page quotes
       in code is not counted;
     - the report line, `<role>: <n> lines, <n> bytes, <n> rules; the shared rules <n> lines; composed more than once: <pages or none>`;
     - one message for each ceiling passed, a figure at its ceiling being within it:
       `<role>: what every role gets is <n>, over the ceiling of 200 lines`,
       `<role>: its start without a plan is <n>, over the ceiling of 500 lines`, and the same
       with `32,768 bytes`.
   - **The run:** for each role `t.Log("budget: " + report)`, which `go test -v` prints and a
     failure prints too, and `t.Error` for each message, so one run names every role and
     ceiling passed. Verify line 3 proves that path: in a copy of the tree with
     `docs/workflow.md` 33,000 bytes and `AGENTS.md` 120 lines longer, `TestBudget` exits 1
     naming the supervisor and each of the three ceilings (AC24).
   - **Subtests:**
     - each ceiling at its edge: `measure` of a made-up start of 200 shared lines, 500 lines
       and 32,768 bytes passes nothing, and one more of any of the three passes exactly one
       ceiling; each report is required whole, its lines, bytes, rules and shared lines;
     - the scan: a made-up page with one list item, a list item that opens a fence holding a
       list item and closed by an indented line, a four-backtick fence that holds a
       three-backtick line, a list item and the page's own tag, a line `| not a table`, a table
       of two rows, one of dashes, a line that starts with a code span of three backticks, two
       list items, a table of one row indented under the second, and a table whose separator
       is `| : |`, gives `7 rules` and `composed more than once: none`;
     - AC24, a page lengthened: `[instructions.replace]` puts project pages, the installed
       text of `docs/plans.md` and of `AGENTS.md`, in their place; each case appends to one,
       runs `koryph brief planner` and requires, among its messages, the one naming the planner
       and that ceiling: 501 lines to `docs/plans.md` (500 lines), 41 lines of 800 bytes to it
       (32,768 bytes), 201 lines to `AGENTS.md` (200 lines); then puts the text back. Each
       addition passes its ceiling on its own, so a later trim of the page cannot bring the case
       back within it; the edge subtest is the one that requires exactly one;
     - UC8 3b: with `docs/review.md` and `docs/testing.md` both replaced by one project page,
       the implementer's report ends `composed more than once: docs/dev/plans.md`.

2. **Spec**, `specs/language-guides.md`: AC20, AC21 and AC24 become `- [x]`. AC22 stays open:
   it holds "the planner's with its index", and the index is row 4b's. The test measures the
   planner's start as `koryph brief` prints it, so 4b's plan, which adds the index, ticks AC22
   with no change to the test (decision 3). AC23 is 4b's too ("once loading is built").

## Expected size

0 added product lines, measured; `size: 1` because approve takes a positive number, as row 3
of the order says. After `koryph fmt`: `internal/engine/budget_test.go` +176, a new file
(tests, `*_test.go`, second run); `specs/language-guides.md` +3 −3 (docs, `*.md`,
`git diff --numstat` in the first run's clone).

## Trial

**Status:** to rerun on `main` before approval.

Five runs. The first: a scratch clone of `034576e` with, committed as its base, 0133's commit
`bd81974` (`workflow.md` trimmed, the "Row 2 measures" sentence), 0154's amendment of the
language guides' and Go structure specs, formatted by `koryph fmt`, and the 0134 draft's two
files (`assets/docs/guides/go.md`, SHA-256 `1bbb5cfe…`, and its `guides_test.go`) as the
caller asked; `koryph` on `PATH` built from the clone, `.koryph/` written by its
`koryph enter`. It ran the earlier test (SHA-256 `709a39ad…`) and every verify line of that
draft, `make lint` and `make test` (`internal/engine` 256 s) among them, exit 0. The second,
after review: `go.mod`, `go.sum`, `assets/`, `cmd/` and `internal/` of `034576e` with
`bd81974`'s `assets/docs/workflow.md`, and the previous revision of the test; it ran lines 2
and 3, not `make lint` or `make test`. The third, after the second review: the second run's
tree with the test below and `specs/language-guides.md` with AC20, AC21 and AC24 ticked; it
ran lines 2 to 4 and the mutations, not `make lint` or `make test`. The fourth, after the
third review: the same tree with the test below, which reads indented tables and no longer
takes a code span for a fence; it ran lines 2 to 4, line 3 with its exit trap, and the
mutations, not `make lint` or `make test`. The fifth, after the fourth review: `go.mod`,
`go.sum`, `assets/`, `cmd/`, `internal/` and `specs/` of `d56814c` (0133 merged, 0154 not), the
test below, which requires the edge subtest's reports whole, and AC20, AC21 and AC24 ticked; it
ran lines 2 to 4 and the mutations below, not `make lint` or `make test`, which have not run on
this revision. No start loads a guide until row 4b, so all five give 0133's measure.

**Verify lines**, each with `sh -c` from the tree's top. All five parse as plain YAML strings
(checked with Ruby Psych) and pass `sh -n`. Without the test: line 2 exit 1 (no
report), line 3 exit 1 (`TestBudget` does not fail), line 4 exit 1 (AC20 not ticked). With the
change: lines 2 to 4 exit 0; line 4 also exits 1 with AC22 ticked, AC24 open, AC23 `[X]` or a
second `- [ ] AC20:` line. Line 2 prints Go's
output and exits with its status on a failure, takes the roles from `assets/roles/*.md`, not a
list, and accepts a report that names pages composed more than once (UC8 3b) as well as `none`. Line
3's output ends:

```text
    budget_test.go:109: budget: supervisor: 569 lines, 66320 bytes, 99 rules; the shared rules 206 lines; composed more than once: none
    budget_test.go:111: supervisor: what every role gets is 206, over the ceiling of 200 lines
    budget_test.go:111: supervisor: its start without a plan is 569, over the ceiling of 500 lines
    budget_test.go:111: supervisor: its start without a plan is 66320, over the ceiling of 32,768 bytes
FAIL
FAIL	github.com/koryph/koryph/internal/engine	1.480s
FAIL
```

**The report**, line 2's output:

```text
=== RUN   TestBudget
    budget_test.go:109: budget: auditor: 271 lines, 18219 bytes, 60 rules; the shared rules 86 lines; composed more than once: none
    budget_test.go:109: budget: designer: 277 lines, 14088 bytes, 45 rules; the shared rules 86 lines; composed more than once: none
    budget_test.go:109: budget: implementer: 296 lines, 19965 bytes, 73 rules; the shared rules 86 lines; composed more than once: none
    budget_test.go:109: budget: planner: 168 lines, 9191 bytes, 36 rules; the shared rules 86 lines; composed more than once: none
    budget_test.go:109: budget: reviewer: 289 lines, 19496 bytes, 65 rules; the shared rules 86 lines; composed more than once: none
    budget_test.go:109: budget: supervisor: 448 lines, 32599 bytes, 99 rules; the shared rules 86 lines; composed more than once: none
=== RUN   TestBudget/a_start_at_its_ceilings_is_within_them,_and_one_past_each_fails
=== RUN   TestBudget/a_tag_or_a_list_a_page_quotes_in_code_is_not_counted,_nor_a_false_fence_or_table_row
=== RUN   TestBudget/a_start_past_500_lines_fails,_naming_the_role_and_the_ceiling
=== RUN   TestBudget/a_start_past_32_KiB_fails,_naming_the_role_and_the_ceiling
=== RUN   TestBudget/the_shared_rules_past_200_lines_fails,_naming_the_role_and_the_ceiling
=== RUN   TestBudget/the_report_names_a_page_composed_twice
--- PASS: TestBudget (0.90s)
    --- PASS: TestBudget/a_start_at_its_ceilings_is_within_them,_and_one_past_each_fails (0.00s)
    --- PASS: TestBudget/a_tag_or_a_list_a_page_quotes_in_code_is_not_counted,_nor_a_false_fence_or_table_row (0.00s)
    --- PASS: TestBudget/a_start_past_500_lines_fails,_naming_the_role_and_the_ceiling (0.09s)
    --- PASS: TestBudget/a_start_past_32_KiB_fails,_naming_the_role_and_the_ceiling (0.09s)
    --- PASS: TestBudget/the_shared_rules_past_200_lines_fails,_naming_the_role_and_the_ceiling (0.09s)
    --- PASS: TestBudget/the_report_names_a_page_composed_twice (0.07s)
PASS
ok  	github.com/koryph/koryph/internal/engine	1.367s
```

The lines and bytes equal 0133's `koryph brief` measure with an empty `XDG_CONFIG_HOME`, and
the earlier test's figures.

**A shipped page lengthened** (AC24, UC8 3a), first run, each edit in the clone's `assets/`,
then `go test -count=1 -run '^TestBudget$' ./internal/engine`, which builds `koryph` with the
edit. The scan changed after it, three times; lines, bytes and the shared rules' lines did
not, and the fourth run's rule counts equal the second's:

| Edit                                                | Result                                                                                                                                                |
| --------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| `docs/workflow.md` + one line of 200 bytes          | FAIL: `supervisor: its start without a plan is 32800, over the ceiling of 32,768 bytes`                                                               |
| `docs/workflow.md` + 169 bytes, the start at 32,768 | ok                                                                                                                                                    |
| `docs/review.md` + 250 lines                        | FAIL: auditor 521, implementer 546, reviewer 539, supervisor 698 `over the ceiling of 500 lines`; supervisor 34099 `over the ceiling of 32,768 bytes` |
| `AGENTS.md` + 115 lines                             | FAIL: each of the six `what every role gets is 201, over the ceiling of 200 lines`; supervisor 563 lines and 33289 bytes past their ceilings          |
| `AGENTS.md` + 114 lines                             | the report gives `the shared rules 200 lines` and no message for it; supervisor 562 lines fails                                                       |
| `AGENTS.md` − 6 blank lines                         | ok: the shared rules 80 lines; every subtest passes                                                                                                   |

**The test mutated**, fourth run and, from the report's figures on, fifth, each failing the
line named:

| Mutation                                                                | Fails                                                                     |
| ----------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| `t.Error(o)` in the run removed                                         | line 3 (exit 0, no message); line 2 still passes                          |
| `c.n > c.most` made `c.n > c.most+1`                                    | line 2: `a start at its ceilings is within them, and one past each fails` |
| the shared rules' closing line not counted                              | line 2: the same subtest                                                  |
| every fence closed by a line of three backticks                         | line 2: the scan's subtest, 3 rules                                       |
| a fence after a list marker not recognized                              | line 2: the scan's subtest, 9 rules                                       |
| a backtick fence's line allowed another backtick                        | line 2: the scan's subtest, 4 rules                                       |
| an opening tag counted inside fenced code                               | line 2: the scan's subtest, `composed more than once: a.md`               |
| a separator or table row only at column zero                            | line 2: the scan's subtest, 6 rules                                       |
| a separator cell without a dash accepted                                | line 2: the scan's subtest, 8 rules                                       |
| every line that starts with `\|` below one counted, no separator needed | line 2: the scan's subtest, 8 rules                                       |
| a row of dashes inside a table taken for a separator                    | line 2: the scan's subtest, 6 rules                                       |
| the report's lines, bytes or shared lines printed as 0                  | line 2: the edge subtest                                                  |
| `t.Error(o)` skipping the 200-line or the 500-line message              | line 3 (exit 1, a diagnostic missing)                                     |

In the first run, `c.n >= c.most`, the 200-line ceiling's row removed and pages counted by
`path=` alone, not `replaced-by=`, each failed a subtest that is unchanged.

## Risks

- **Margin.** The supervisor's start is 169 bytes under its ceiling. From this plan on, a plan
  whose addition takes a start past a ceiling fails this test in `make test` and trims a page
  (UC8 3a), as F19 asks; an addition within the ceilings passes.
- **The rule count is a proxy.** It counts the "Read first:" link lists and each step of a
  numbered list as rules, and a rule written in a paragraph not at all. It has no ceiling and
  gates nothing (F19, N3 "to be measured"); the figure shows its trend between plans.
- **User settings.** The supervisor's start gains one line under Orca with the user's
  settings, which the test leaves out as 0133's measure did; `koryph brief` of the pages
  koryph ships is what F19 names.
- **Time.** One doctored clone and ten `koryph brief` runs: about one second of `make test`.
  Verify line 3 builds `koryph` once more in a copy of the tree.
- Known limit: the scan reads a start as `koryph brief` writes it; a page whose text holds its
  own element's closing tag outside fenced code ends that element early.

## Decisions

The owner's decisions of 2026-12-15 on guide tests, parts and authority touch no clause this
plan changes; plan 0168 writes them into the same spec. Each former question keeps its
proposal.

1. **How a rule is counted:** inside a composed element, each list item and each table row
   below a header and its separator (a dash in every cell), indented or not, outside fenced
   code.
2. **What every role gets:** the `<shared-rules>` element with its two tags, 86 lines today.
3. **AC22:** stays open until row 4b adds the planner's index; 4b ticks it with no change to
   the test.
4. **The report's place:** `t.Log` lines, which `go test -v` and any failure print; no file.
5. **The issue:** `issue: none` until one is named.
6. **Order:** this plan merges before 0134, the Go guide (0154's order: row 3, then row 4a);
   they share no file. 0168 also changes `specs/language-guides.md`, in other clauses (its
   preamble, F6, F10 and F11; this plan the AC20, AC21 and AC24 boxes), so the two build one
   after the other; the second reruns its verify lines on the first's text, and 0168's hash
   of the whole file changes if this plan merges first.

## Trial test

`internal/engine/budget_test.go` exactly as the fifth run ran it, after `koryph fmt`: 176
lines, SHA-256 `b5a66774…`.

`````go
// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/koryph/koryph/assets"
)

var (
	// A rule is a list item, or a table row below its header and separator, outside fenced code.
	listItem  = regexp.MustCompile(`^[ \t]*([-*+]|\d+[.)])[ \t]`)
	separator = regexp.MustCompile(`^\|([ \t]*:?-+:?[ \t]*\|)+$`)
	// A backtick fence's line holds no other backtick, so a code span at the start of a line opens none.
	codeFence = regexp.MustCompile("^[ \t]*((?:[-*+]|\\d+[.)])[ \t]+)?(?:(`{3,})[^`]*|(~{3,}).*)$")
	// koryph brief composes each page between a line that opens its element and one that closes it.
	element = regexp.MustCompile(`^<(shared-rules|page|role) path="([^"]*)"(?: replaced-by="([^"]*)")?>$`)
)

// measure is role's start, as koryph brief printed it, against the ceilings of specs/language-guides.md F18: a line
// of the report, and each ceiling it passes.
func measure(role, start string) (string, []string) {
	lines := strings.Count(start, "\n")
	// Only the lines that open and close elements count as composed, so a tag a page quotes in code is not; what
	// every role gets is the shared rules' element, as koryph ships no page for [instructions].all.
	var open, fenced, prev string
	sharedLines, rules, table := 0, 0, false
	times := map[string]int{}
	for _, line := range strings.Split(start, "\n") {
		shared := open == "shared-rules"
		m := element.FindStringSubmatch(line)
		t := strings.TrimSpace(line)
		switch {
		case open == "":
			if m != nil {
				open = m[1]
				times[cmp.Or(m[3], m[2])]++
			}
		case fenced != "":
			// A fence closes on a line of its own character, at least as long, and nothing else.
			if strings.HasPrefix(t, fenced) && strings.Trim(t, fenced[:1]) == "" {
				fenced = ""
			}
		case line == "</"+open+">":
			open = ""
		case codeFence.MatchString(line):
			// A list item may open a fence on its own line: the item is a rule, its code is not.
			f := codeFence.FindStringSubmatch(line)
			fenced = cmp.Or(f[2], f[3])
			if f[1] != "" {
				rules++
			}
		case listItem.MatchString(line):
			rules++
		// A table may be indented under a list item; inside one, a row of dashes is a row, not a separator.
		case !table && separator.MatchString(t) && strings.HasPrefix(prev, "|"):
			table = true
		case table && strings.HasPrefix(t, "|"):
			rules++
		}
		if shared || open == "shared-rules" {
			sharedLines++
		}
		table = table && strings.HasPrefix(t, "|")
		prev = t
	}
	var twice []string
	for p, n := range times {
		if n > 1 {
			twice = append(twice, p)
		}
	}
	slices.Sort(twice)
	var over []string
	for _, c := range []struct {
		what    string
		n, most int
		ceiling string
	}{
		{"what every role gets is", sharedLines, 200, "200 lines"},
		{"its start without a plan is", lines, 500, "500 lines"},
		{"its start without a plan is", len(start), 32768, "32,768 bytes"},
	} {
		if c.n > c.most {
			over = append(over, fmt.Sprintf("%s: %s %d, over the ceiling of %s", role, c.what, c.n, c.ceiling))
		}
	}
	return fmt.Sprintf("%s: %d lines, %d bytes, %d rules; the shared rules %d lines; composed more than once: %s",
		role, lines, len(start), rules, sharedLines, cmp.Or(strings.Join(twice, ", "), "none")), over
}

// TestBudget measures each role's start without a plan, printed by koryph brief over the pages koryph ships, and
// fails for each ceiling one passes.
func TestBudget(t *testing.T) {
	c := doctored(t)
	pages, _ := fs.Glob(assets.FS, "roles/*.md")
	for _, page := range pages {
		r := strings.TrimSuffix(path.Base(page), ".md")
		report, over := measure(r, c.ok(t, "koryph", "brief", r))
		t.Log("budget: " + report)
		for _, o := range over {
			t.Error(o)
		}
	}
	t.Run("a start at its ceilings is within them, and one past each fails", func(t *testing.T) {
		start := func(shared, lines, bytes int) string {
			s := "\n<shared-rules path=\"a\">\n" + strings.Repeat("\n", shared-2) + "</shared-rules>\n" +
				strings.Repeat("\n", lines-shared-1)
			return s + strings.Repeat("x", bytes-len(s))
		}
		for _, n := range []struct{ shared, lines, bytes, over int }{
			{200, 500, 32768, 0}, {201, 500, 32768, 1}, {200, 501, 32768, 1}, {200, 500, 32769, 1},
		} {
			report, over := measure("r", start(n.shared, n.lines, n.bytes))
			want := fmt.Sprintf("r: %d lines, %d bytes, 0 rules; the shared rules %d lines; composed more than once: none",
				n.lines, n.bytes, n.shared)
			if len(over) != n.over || report != want {
				t.Errorf("%d shared lines, %d lines and %d bytes: %s, passing %q", n.shared, n.lines, n.bytes, report, over)
			}
		}
	})
	t.Run("a tag or a list a page quotes in code is not counted, nor a false fence or table row", func(t *testing.T) {
		start := "\n<page path=\"a.md\">\n- one\n- ```sh\n- quoted\n  ```\n````md\n```\n- quoted\n" +
			"<page path=\"a.md\">\n```\n````\n| not a table\n\n| a |\n| - |\n| two |\n| --- |\n\n" +
			"``` ` and `` ```\n- five\n- six\n  | b |\n  | - |\n  | seven |\n\n| c |\n| : |\n| not a row |\n</page>\n"
		if report, _ := measure("r", start); !strings.HasSuffix(report, " 7 rules; the shared rules 0 lines; "+
			"composed more than once: none") {
			t.Errorf("the report: %s", report)
		}
	})
	installed := func(p string) string {
		b, _ := fs.ReadFile(assets.FS, p)
		return string(b)
	}
	// Each case lengthens one installed page the planner reads, through the project page that replaces it, by more
	// than the ceiling on its own, so a later trim of the page leaves the case past it.
	for _, p := range []string{"docs/plans.md", "AGENTS.md"} {
		c.onMain("docs/dev/"+path.Base(p), installed(p))
	}
	c.onMain("koryph.toml", "[instructions.replace]\n\"docs/plans.md\" = \"docs/dev/plans.md\"\n"+
		"\"AGENTS.md\" = \"docs/dev/AGENTS.md\"\n")
	for _, tc := range []struct{ name, page, longer, want string }{
		{"a start past 500 lines", "docs/plans.md", strings.Repeat("Line.\n", 501),
			`^planner: its start without a plan is \d+, over the ceiling of 500 lines$`},
		{"a start past 32 KiB", "docs/plans.md", strings.Repeat(strings.Repeat("x", 799)+"\n", 41),
			`^planner: its start without a plan is \d+, over the ceiling of 32,768 bytes$`},
		{"the shared rules past 200 lines", "AGENTS.md", strings.Repeat("Line.\n", 201),
			`^planner: what every role gets is \d+, over the ceiling of 200 lines$`},
	} {
		t.Run(tc.name+" fails, naming the role and the ceiling", func(t *testing.T) {
			c.onMain("docs/dev/"+path.Base(tc.page), installed(tc.page)+tc.longer)
			_, over := measure("planner", c.ok(t, "koryph", "brief", "planner"))
			c.onMain("docs/dev/"+path.Base(tc.page), installed(tc.page))
			if !slices.ContainsFunc(over, regexp.MustCompile(tc.want).MatchString) {
				t.Errorf("koryph brief planner passes %q, not /%s/", over, tc.want)
			}
		})
	}
	t.Run("the report names a page composed twice", func(t *testing.T) {
		c.onMain("koryph.toml", "[instructions.replace]\n\"docs/review.md\" = \"docs/dev/plans.md\"\n"+
			"\"docs/testing.md\" = \"docs/dev/plans.md\"\n")
		report, _ := measure("implementer", c.ok(t, "koryph", "brief", "implementer"))
		if !strings.HasSuffix(report, "; composed more than once: docs/dev/plans.md") {
			t.Errorf("the implementer's report: %s", report)
		}
	})
}
`````
