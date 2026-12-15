---
issue: none
spec: specs/language-guides.md
status: approved
size: 190
files:
  - internal/engine/guides.go
  - internal/engine/roles.go
  - internal/engine/config.go
  - internal/engine/plan.go
  - internal/engine/doctor.go
  - internal/engine/guides_test.go
  - internal/engine/budget_test.go
  - internal/engine/roles_test.go
  - assets/AGENTS.md
  - assets/roles/planner.md
  - assets/roles/implementer.md
  - assets/roles/reviewer.md
  - assets/roles/auditor.md
  - assets/docs/plans.md
  - docs/user/config.md
  - docs/user/troubleshooting.md
  - docs/decisions/0008-language-guides.md
  - docs/decisions/README.md
  - specs/language-guides.md
  - specs/skills.md
  - specs/engine.md
verify:
  - make lint
  - out=$(go test -count=1 -timeout 30m -run '^TestGuideLoading$' -v ./internal/engine 2>&1); s=$?; printf '%s\n' "$out"; [ "$s" -eq 0 ] || exit "$s"; for a in 1 9 10 11 12 13 14 15 16 17 19 33 35 37 38 39 40 41; do printf '%s\n' "$out" | grep -qE "^ +--- PASS[:] TestGuideLoading/AC${a}_" || { echo "AC$a has no passing subtest"; exit 1; }; done; for p in assets/docs/guides/*.md; do for a in 6 7 36; do printf '%s\n' "$out" | grep -qE "^ +--- PASS[:] TestGuideLoading/every_guide/docs/guides/$(basename "$p" .md)[.]md/AC${a} " || { echo "$p has no passing AC$a"; exit 1; }; done; done
  - d=$(mktemp -d) && trap 'rm -rf "$d"' EXIT && cp -R go.mod go.sum assets cmd internal "$d" && printf -- '---\ncovers:\n  - "*.zz"\ndescription%s A page added for the test.\n---\n\n# Zz\n' ':' >"$d/assets/docs/guides/zz.md" && (cd "$d/internal/engine" && go test -count=1 -timeout 30m -run '^TestGuideLoading$/^every_guide$' -v . >"$d/out" 2>&1; s=$?; cat "$d/out"; [ "$s" -eq 0 ]) && for a in 6 7 36; do grep -qE "^ +--- PASS[:] TestGuideLoading/every_guide/docs/guides/zz[.]md/AC${a} " "$d/out" || exit 1; done
  - out=$(go test -count=1 -timeout 30m -run '^TestBudget$' -v ./internal/engine 2>&1); s=$?; printf '%s\n' "$out"; [ "$s" -eq 0 ] || exit "$s"; for r in implementer reviewer; do printf '%s\n' "$out" | grep -qE "budget[:] $r with every guide[:] [0-9]+ lines, [0-9]+ bytes, [0-9]+ rules; the shared rules [0-9]+ lines; composed more than once[:] none$" || exit 1; done
  - for n in 1 6 7 8 9 10 11 12 13 14 15 16 17 19 22 23 33 34 35 36 37 38 39 40 41; do grep -qE "^ *- \[x\] AC$n[:]" specs/language-guides.md || { echo "AC$n is not ticked"; exit 1; }; done; for n in 29 30; do grep -qE "^ *- \[ \] AC$n[:]" specs/language-guides.md || exit 1; done
  - tr '\n' ' ' <specs/skills.md | grep -q 'planned[:] the guide pages' && exit 1; tr '\n' ' ' <specs/skills.md | grep -q "it ships guide pages, which load for a plan's files, and no skill[.] "
  - test -f docs/decisions/0008-language-guides.md && grep -q '(0008-language-guides[.]md)' docs/decisions/README.md
  - go test -count=1 -timeout 30m ./...
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0170: guide loading, a plan's guides from its files, its skills, the planner's index

Row 4b of the language guides' [order of building](../specs/language-guides.md#order-of-building):
loading (F1, F2, F4, F5, F12 to F17, F19, F23, F24). Guide pages ship (`go`, `rust`,
`typescript`; `bash` and `svelte` approved), but no start holds one: `instructions` in
`internal/engine/roles.go` composes the shared rules, `[instructions].all`, the pages read first,
the role's page and the role's project pages, and nothing reads `docs/guides/`. This plan makes
the implementer's and the reviewer's start with a plan hold the guides its `files:` match and a
line for each skill it names, gives the planner an index of the guides, adds `[guides] off`,
lets `[instructions.replace]` take a guide's page, and adds doctor's two checks. It ticks AC1,
AC6 to AC17, AC19, AC22, AC23, AC33 to AC41.

**Preconditions for approval:** 0136 (the Bash guide) merged, as the order requires: AC9 and
AC40 compose `bash`. 0141 (Svelte) may merge before or after; no test here names it, and every
test that covers all guides reads them from the embedded files.

```mermaid
flowchart LR
  P["plan on main:<br/>files:, skills:"] --> M["match: each files: entry as a path,<br/>and each file tracked on main an entry matches"]
  G["embedded docs/guides/*.md:<br/>covers:, description:"] --> M
  O["koryph.toml on main:<br/>[guides] off"] --> M
  M -->|"implementer or reviewer,<br/>with a plan"| C["start: shared rules, [instructions].all,<br/>the guides by name, pages read first,<br/>role page, its project pages,<br/>one line a skill"]
  P -->|"skills: not installed,<br/>or over three"| R[refused, nothing starts]
  G --> I["planner's start: the index,<br/>one line a guide, off marked"]
  O --> I
  P --> D["doctor: plan-skills<br/>for plans not done"]
  O --> D2["doctor: guides<br/>an unknown name in off"]
```

## Steps

01. **`[guides] off`** (F24), `internal/engine/config.go`: the `config` struct gains

    ```go
    // The installed guides no plan's files load (specs/language-guides.md F24).
    Guides struct {
    	Off []string
    }
    ```

    `loadConfig` then accepts `[guides]` and its `off` and still refuses any other key in the
    table. A name that is no installed guide is not refused here (`koryph role` and `koryph brief`
    go on; doctor fails, step 6).

02. **`skills:`** (F12), `internal/engine/plan.go`: `plan` gains `Skills []string`. A plan without
    the key has none.

03. **`internal/engine/guides.go`**, new, the Apache-2.0 SPDX header, package `engine`. It names no
    guide: every guide comes from `fs.Glob(Assets, "docs/guides/*.md")`, and no branch, map, slice
    or string of product code names one (F4, AC8; proved by review, step 7).

    - `type guide struct{ name, path string; covers []string; summary string }` and
      `installedGuides() []guide`: each embedded page's `covers:` and `description:` read from its
      front matter (`frontMatter` and `yaml.Unmarshal`, as `rolePages` reads a role's), `name` the
      file's name less `.md`, `path` `.koryph/docs/guides/<name>.md`, sorted by name with
      `slices.SortFunc` (file order and name order differ for a name such as `a-b`). A page whose
      front matter does not parse is koryph's own fault: `fail`, as `rolePages` does.

    - `planGuides(p plan, off []string) []string`, the plan's guides (F12): the installed paths of
      each guide `off` does not name, one of whose `covers:` patterns matches, by `matches`
      (`precommit.go`), either a `files:` entry read as a path, or a file tracked on main
      (`git ls-tree -r -z --name-only <mainID>`, none when `mainID` is empty) that an entry matches;
      in name order. It calls `matches` as it is, which compiles a glob at each call;
      `precommit.go` does not change.

    - `guideIndex(off []string) string`, the planner's index (F14), exactly:

      ```text

      <guides>
      The guide pages, each at .koryph/docs/guides/<name>.md. A plan's files: load each guide that is not off and one of whose patterns matches an entry read as a path, or a file tracked on the main branch that an entry matches.

      - bash: `*.sh`. <its description>
      - go (off): `*.go`, `go.mod`, `go.work`. <its description>
      </guides>
      ```

      one line `- <name>[ (off)]: <each pattern in backticks, joined by ", ">. <description>` per
      installed guide, in name order. It holds no ` path=` and no link, so the budget test's scan
      and `TestRoleInstructions` read it as text, not as a composed page.

    - `skillsWrong(slug string, p plan) []string` (F13, F16): for more than three names,
      `plans/<slug>.md names <n> skills under skills:, over the three a plan may name`; for each
      name that does not match `skillName` (`skills.go`) or is not a directory at
      `.agents/skills/<name>/` in the checkout,
      `plans/<slug>.md names the skill <name>, which is not installed (no folder .agents/skills/<name>/)`.
      Installed means the folder is in the checkout (F13's known limit).

    - `skillLine(name string) string`, F13's line, exactly:
      `` The plan names the skill `<name>`: invoke it by its name or, where this session cannot invoke skills, read `.agents/skills/<name>/SKILL.md`. ``

04. **Composition** (F13, F14, F17), `internal/engine/roles.go`:

    - `sources` gains `off []string`, set by `projectPages` from `c.Guides.Off`.
    - `projectPages`: `composed`, the installed pages `[instructions.replace]` may name, gains each
      installed guide's path, so a project page replaces a guide (F17, AC15) and doctor lists it
      (AC16).
    - `instructions(role string, s sources, u settings, guides, skills []string)`: the order becomes
      the shared rules, `s.added["all"]`, then each of `guides` that `readFirst(ownText, ownFrom)`
      does not list (F17: a guide a project's role page reads first stays where that list puts it,
      and the plan does not add it a second time), then the pages read first, the role's page and
      `s.added[role]`. Each guide is a `page` element like any other: front matter and licence
      lines dropped, `replaced-by=` when `[instructions.replace]` names it. After the last element:
      for the planner, `guideIndex(s.off)`; then, after a blank line, one `skillLine` per name in
      `skills`, in the plan's order; then the supervisor's Orca line as today.
    - `role`: `c := loadConfig()` and `src := projectPages(c)`. When a plan is named and the role
      is `implementer` or `reviewer`: `p := readPlan(slug)`; if `skillsWrong(slug, p)` holds
      anything, `refuse("to start "+name, <them joined by "; ">, "correct skills: in plans/<slug>.md on main, or install the skill through a plan", "owner")`
      before anything is printed or started (AC12); then `guides := planGuides(p, c.Guides.Off)`
      and `skills := p.Skills`. These go to `instructions` for the named role only: `brief`'s text,
      the one argument of Codex and Grok, and Claude Code's `koryph-<name>` prompt. Every other
      agent in the `--agents` argument, the supervisor's implementer and reviewer among them, is
      composed with none (F13, F15, AC10). Any other role, or no plan, gets none.

05. **Shipped pages** (F1, F2, F15, F23; AC1, AC19, AC33, AC35, AC37), each wrapped by
    `koryph fmt`; the supervisor's start does not change (it reads none of these but the shared
    rules, where the word keeps its length):

    - `assets/AGENTS.md`, the rule of F1: "the guide pages the plan names" becomes "the guide
      pages the plan loads". Nothing else in the rule changes, and it names no language.
    - `assets/roles/planner.md`, a step before "Report the plan…":
      "Write `files:` so that each path the work changes or creates matches the guide that covers
      it, as the index of guides in your start shows: `web/*.svelte`, not `web/*`, for a file not
      yet tracked. Name under `skills:` the project's installed skills the work needs, three at
      most. For a language or SDK that no guide, project page or `[[tool]]` entry covers, say so
      and plan the page or the tool as its own plan; a guide marked off is the project's choice,
      not a gap."
    - `assets/roles/implementer.md`, a step before "Report what changed…", and
      `assets/roles/reviewer.md`, a paragraph after "Read first:"'s list, each F15's sentence with
      "writing code" or "reviewing it":
      "When you were started without a plan, your start holds no guide and no skill's line that a
      plan added. Before \<writing code | reviewing it>, read in `.koryph/docs/guides/` the page of
      each guide, the file named for the guide with `.md`, one of whose `covers:` patterns matches one of the plan's `files:` entries read
      as a path, or a file tracked on the main branch that an entry matches, less those `[guides] off` names in `koryph.toml` as the main branch holds it; and use each skill its `skills:`
      names: invoke it by its name or, where you cannot, read `.agents/skills/<name>/SKILL.md`. A
      guide your start holds for another reason, as one a project's page reads first, changes none
      of this." The code span names the installed directory, not a file pattern:
      `TestRoleLinks` stats each `` `.koryph/…` `` span a role page holds, and
      `docs/guides` is a directory of the embedded files, so it passes.
    - `assets/roles/auditor.md`, after "Find what to delete or merge…"'s paragraph (F23):
      "Read each guide page's sources again, compare the toolchain versions the page states with
      the languages' current releases, and report each guide that is behind; a release that adds
      idioms is a plan that edits one guide."
    - `assets/docs/plans.md` (AC19): the front matter block gains, after `files:`'s list,
      `skills: []              # at most three of the project's installed skills the work needs`,
      and the paragraph after the block gains: "A plan's `files:` load its guides: each guide
      under `.koryph/docs/guides/` that `[guides] off` in `koryph.toml` does not name and one of
      whose `covers:` patterns matches an entry read as a path, such as `web/*.svelte` for
      `*.svelte`, or a file tracked on `main` that an entry matches; `koryph brief implementer <slug>` shows them. `skills:` names at most three skills of `.agents/skills/`; `koryph role`
      and `koryph brief` refuse to start the implementer or the reviewer of a plan that names more,
      or one not installed."

06. **Doctor** (F16; AC13, AC36, AC39), `internal/engine/doctor.go`, two checks after `skills`,
    each `skip` when `koryph.toml` did not load, as `size` does:

    - `plan-skills`: for each of `planSlugs()`, its text on main through `parsePlan`; a plan whose
      `status:` is `done` is not checked. A finding names each `skillsWrong` text, joined by `; `,
      next "correct skills: in the plan on main, or install the skill through a plan", `owner`. A
      plan whose front matter does not parse is named in the same finding (`plans/<slug>.md on main does not parse`), since its skills cannot be read (For the owner, 3). With no main, it checks
      nothing.
    - `guides`: a finding for each name in `c.Guides.Off` that is no installed guide,
      `[guides] off in koryph.toml on main names <name>, which is no installed guide; the guides are <names>`,
      next "ask the owner to correct koryph.toml on main", `owner`. It shows `none off` or
      `off: <names>`.

    `[[doctor.skip]]` skips either by name, as any check.

07. **Tests**, `internal/engine/guides_test.go`, a new `TestGuideLoading` beside `TestGuides`. It
    uses `roled` (`roles_test.go`), plans committed on main with `onMain` (patterns in `files:`
    quoted, as YAML reads a leading `*` as an alias), skills written as
    `.agents/skills/<name>/SKILL.md` in the checkout, and the stand-ins' arguments from `started`.
    "Instructions" below is `koryph brief`'s output up to `\n<task>\n`. Each subtest is named
    `AC<n> …`, which verify line 2 requires to pass.

    Two helpers, used wherever a guide is required in a start:

    - `guideElement(name string) string`: the exact element the start must hold for an installed
      guide not replaced, `"\n<page path=\".koryph/docs/guides/<name>.md\">\n" + body + "\n</page>\n"`,
      where `body` is the embedded page with its front matter cut at the first `\n---\n`, its
      `<!-- SPDX-… -->` lines and the blank lines after them removed, each relative link rewritten
      to lead from the project's top (from `.koryph/docs/guides/`), and the result trimmed: the
      engine's documented transform (engine F10), written in the test, so an empty or truncated
      guide fails. A check of a guide's presence is `strings.Count(start, guideElement(name)) == 1`.

    - `harnessText(h, role, slug string, got []string) string` in `roles_test.go`: what harness
      `h`'s stand-in, started for `role` with plan `slug` or none, reads from its arguments `got`,
      which it only reads: the last argument for Codex and Grok; for Claude Code the
      `koryph-<role>` prompt from the JSON in `got[1]`, then a newline and `got[len(got)-1]` when
      `slug` is not empty; `""` when the arguments are too few or the JSON does not parse. Only the
      reading moves out of `TestRoleStart` (step 9).

    - `every guide`, one subtest per embedded page, named by its path, each with three (AC6, AC7,
      AC36; no list): a plan whose `files:` are that guide's `covers:` gives the implementer's
      instructions holding `guideElement(name)` once (`AC6`); `koryph brief planner` holds its index
      line (`AC7`); with `[guides]\noff = ["<name>"]` committed, doctor prints no `FAIL  guides`
      line (`AC36`). Verify line 3 runs this subtest in a copy of the tree with one page,
      `zz.md`, added and no other change.

    - `AC1`: the shared rules hold F1's rule with "the guide pages the plan loads", and the rule
      names no installed guide.

    - `AC9`, in a loop over `claude`, `codex` and `grok`, as `TestRoleStart` loops, one `roled`
      clone each, subtests `AC9 <harness>: …`: with `[instructions]\nall = ["docs/dev/all.md"]` and
      a plan whose `files:` are `cmd/*.go` and `scripts/*.sh`, for the implementer and the
      reviewer, `tagged` of `koryph brief <role> <plan>`'s instructions equals
      `shared-rules .koryph/AGENTS.md`, `page docs/dev/all.md`, `page .koryph/docs/guides/bash.md`,
      `page .koryph/docs/guides/go.md`, then `page .koryph/<p>` for each `p` of
      `pagesOf(role)[1:]`, the last as `role .koryph/<p>`; the instructions hold
      `guideElement("bash")` and `guideElement("go")` once each and no `\ncovers:`; and
      `koryph role <role> <plan>` gives the stand-in `harnessText(...)` equal to brief's output:
      Codex's and Grok's one argument ending with the task, Claude Code's prompt with the task as
      its last argument.

    - `AC10`: a plan whose `files:` are `*.go` and `skills: [x]`, `x` installed: no
      `path=".koryph/docs/guides/go.md"` and no `skillLine("x")` in `koryph brief` of the planner,
      designer, supervisor and auditor with the plan, of the implementer and reviewer without one,
      or in the `koryph-implementer` and `koryph-reviewer` prompts of `koryph role supervisor <plan>`
      under Claude Code. A plan whose `files:` are `docs/*.txt` with no `skills:`: the implementer's
      and the reviewer's instructions equal their brief without a plan.

    - `AC11`, in the same three-harness loop, subtests `AC11 <harness>: …`: with `skills: [x]`
      and `SKILL.md` holding a marker line, the implementer's and the reviewer's brief and
      `harnessText(...)` of `koryph role` hold `skillLine("x")` once and not the marker.

    - `AC12`: `skills: [nope]`, and `skills: [a, b, c, d]` with all four installed: `koryph brief`
      and `koryph role` of the implementer and of the reviewer refuse in `refusal`'s form, naming
      the skill or `4 skills`, and no stand-in starts.

    - `AC13`: the same two plans, `status: approved` on main: doctor's `broken` with
      `plan-skills: ` naming each plan and what is wrong; the same lines with `status: done`: no
      `FAIL  plan-skills` line.

    - `AC14`: `koryph brief planner` holds one index line per installed guide, exactly as step 3
      forms it, `(off)` on the one `[guides] off` names, and no guide's page: no
      `.koryph/docs/guides/` element and no guide's first heading.

    - `AC15`: `[instructions.replace]\n"docs/guides/go.md" = "docs/dev/go.md"` and a plan of
      `*.go`: the implementer's instructions hold
      `page .koryph/docs/guides/go.md replaced-by="docs/dev/go.md"` with the project's text, not
      koryph's `# Go`.

    - `AC16`: doctor prints
      `ok    instructions: .koryph/docs/guides/go.md is replaced by docs/dev/go.md`.

    - `AC17`: `roles/implementer.md` replaced by a project page whose `Read first:` lists
      `../../.koryph/docs/guides/go.md`: the implementer's start holds the `go` page once, where
      that list puts it, without a plan and with a plan of `*.go`.

    - `AC19`, `AC33`, `AC35`, `AC37`: `docs/plans.md`, `roles/auditor.md`, `roles/planner.md`, and
      `roles/implementer.md` and `roles/reviewer.md` hold step 5's text, compared with spaces
      collapsed, as `TestRoleLinks` compares.

    - `AC38`: the spec's three setups: `off = ["go"]` with the `go` page replaced holds neither for
      a plan of `*.go`, implementer and reviewer, and the index marks `go (off)`; `off` removed,
      the replacement kept, holds the project's page; `off = ["go"]`, no replacement of the guide,
      and the implementer's page replaced by one that reads the `go` guide first holds koryph's
      `go` page.

    - `AC39`: `off = ["nope"]`: `broken` with `guides: ` naming `nope`; `off = ["go"]`: no
      `FAIL  guides` line.

    - `AC40`: no `skills:`; `files: ["scripts/*.sh"]` with nothing under `scripts/` tracked holds
      `bash`; `files: ["scripts/*"]` with `scripts/a.sh` tracked on main holds `bash`;
      `files: ["scripts/*"]` with only `scripts/a.txt` tracked holds no guide.

    - `AC41`: the first four installed guides by name, a plan whose `files:` are their `covers:`,
      and `skills: [a, b, c]`, all installed: the implementer's and the reviewer's brief hold the
      four `page` elements once each in name order, each `guideElement` once, and the three skill
      lines.

    - **AC8 is proved by review, not by a test.** A text scan cannot tell a registry
      (`[]string{"bash", "go"}`, `case "go":`) from an unrelated word, and the `zz.md` run of verify
      line 3 proves only that a new page is found. The reviewer reads every branch, map, slice and
      string literal the diff adds to product code under `cmd/` and `internal/`, and every list in
      the pages under `assets/` outside `docs/guides/`, and confirms none names a guide or maps a
      language to one; `grep -rnwE "$(ls assets/docs/guides | sed 's/[.]md$//' | paste -sd '|' -)" --include='*.go' --exclude='*_test.go' cmd internal` lists the words to read, of which
      `cmd/koryph/main.go`'s `{"go", runtime.Version()}` (the version output) is known and names no
      guide. The verdict records the review; AC8 is ticked with the plan.

08. **The budget** (F19; AC22, AC23), `internal/engine/budget_test.go`: after the per-role loop,
    `TestBudget` commits a plan whose `files:` are every installed guide's `covers:` patterns
    (each matches itself read as a path), runs `koryph brief implementer` and `reviewer` with it,
    takes the instructions (up to `\n<task>\n`), requires `guideElement(name)` once for each
    installed guide (`guides_test.go`'s helper, same package), and
    logs `budget: <role> with every guide: ` and `measure`'s report less its leading role. It
    raises no error from those figures (AC23: no ceiling). The planner's line already measures its
    start with the index, so AC22 needs no change of the test.

09. **`internal/engine/roles_test.go`**: the subtest "the shared rules, the implementer and the
    review ask for the language's idiom" expects "the guide pages the plan loads" for "names";
    `TestRoleStart` takes its text from `harnessText(h, r, slug, got)` (step 7), called before it
    normalizes `got`, and keeps in its own switch the normalization and the expected arguments:
    the last argument becomes `<text>` for Codex and Grok and `want` gains `<text>`; for Claude
    Code `got[1]` becomes `<JSON>` when `json.Valid`, `got[5]` `<sandbox>` for a read-only role,
    and with a plan the last argument `<task>`, `want` gaining `<task>`. What it checks does not
    change. A sketch of this change in a scratch copy at `f4a80ff` passed `go vet ./internal/engine`.
    No test is removed.

10. **User docs.** `docs/user/config.md`: the settings table gains
    `` `[guides]` `off` | `[]` | Installed guides no plan's files load; a name that is no installed guide fails doctor's `guides` check `` and
    the "Starting a role" paragraph gains: "With a plan, the implementer's and the reviewer's add,
    after the pages for every role, each guide its `files:` load, in name order, and end with one
    line for each skill its `skills:` names; the planner's end with an index of the guides." Each
    `[instructions.replace]` mention of the pages it takes adds a guide's page.
    `docs/user/troubleshooting.md`: rows `plan-skills` ("every plan on `main` not `done` names at
    most three skills, each installed") and `guides` ("every name in `[guides] off` is an installed
    guide; shows them").

11. **Decision record**, `docs/decisions/0008-language-guides.md` (AC34), in the form of 0005:
    koryph ships language guides as instruction pages, loaded for a plan's files unless the
    project turns one off, within a budget, and still no skill; the choices of
    [the spec](../specs/language-guides.md) against skills and a harness's own loader, citing the
    length report's findings the spec cites; revisit when a harness loads path-scoped rules
    reliably. `docs/decisions/README.md` gains its row, status accepted. 0006 is left to the
    onboarding draft that already links it.

12. **Specs.**

    - `specs/language-guides.md`: AC1, AC6 to AC17, AC19, AC22, AC23, AC33 to AC41 become
      `- [x]`. AC5, AC25, AC26, AC31 stay with the guide plans, AC29 with the skills spec's
      AC14, AC30 with row 5; **Status:** stays planned.
    - `specs/skills.md`: "(**Status:** planned: the guide pages, and their loading for a plan.)"
      is removed from the Problem's sentence.
    - `specs/engine.md`, as the language guides' "What changes elsewhere" says: F10's order gains
      "for the implementer and the reviewer started with a plan, the plan's guides after the
      shared rules and a line for each skill it names; for the planner, an index of the guides
      ([language guides](language-guides.md) F13, F14)"; F25's `replace` list gains "or a guide's
      page ([language guides](language-guides.md) F17)"; UC9's step 1 gains "the skills of the
      plans not done and `[guides] off` ([language guides](language-guides.md) F16)"; UC10 1d gains
      "or, for the implementer or the reviewer, a plan names a skill not installed or more than
      three ([language guides](language-guides.md) F13)".

## Why koryph, not Orca

Orca and the harnesses load what a session is given or what a model chooses; none matches a
plan's files to pages, and a skill left to the model fired in 15 to 55% of runs (the spec's
Problem). koryph composes the start, so it is where the match runs.

## Expected size

`size: 190` added product lines. The closest change is 0090 (project instructions): settings,
their check, composition, refusals and doctor, estimated at 90 and measured at 119 added product
lines in its first commit (`37a0613`: `roles.go` +101, `doctor.go` +16, `config.go` +2), with
three fix commits after it, so it overran its estimate by a third. This plan has the same parts
and two more, the match and the index, each with its diagnostics. Counted from the steps:

| Where                                                                                                                                                                                | Lines |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----- |
| `guides.go`: installed guides (as `rolePages`, about 20), match (20), index (15), skills check (15), skill line (4), comments (10)                                                   | 85    |
| `roles.go`: `sources.off`, guides in `composed`, the new parameters at three calls, the guide slot and read-first filter, index and skill lines, `role`'s plan additions and refusal | 48    |
| `doctor.go`: `plan-skills` (with the unparsed plan) and `guides`, each finding on several lines as the file writes them                                                              | 40    |
| `config.go`, `plan.go`                                                                                                                                                               | 5     |
| The formatter's line breaks at width 120                                                                                                                                             | 12    |

`matches` is reused as it is (no compile-once change), so `precommit.go` adds nothing. Tests
(`guides_test.go` about +360, `budget_test.go` +25, `roles_test.go` about +15 −10) and docs are
not counted.

## Trial

Not run: the host is out of memory, so no test or build ran for this draft beyond reading the
code at `f4a80ff`. Before approval, verify lines 2 to 4 run on a scratch checkout of main with
0136 merged and this plan applied.

## Risks

- **Margin.** The supervisor's start is 169 bytes under 32 KiB; this plan changes no page it
  composes (the shared rules' word keeps its length). The planner's start grows by the index,
  about eight lines; the implementer's and the reviewer's by step 5's sentence.
- **The match reads the whole tree on main** at each start of the implementer or the reviewer
  with a plan, and `matches` compiles a glob for each tracked file it tests: milliseconds in a
  tree of koryph's size, seconds in one of a hundred thousand files. Compiling once is a later
  plan's change to `precommit.go` if a project measures it.
- **A misspelt `off` name** leaves its guide on until doctor runs (F16; the owner's answer that
  role and brief do not refuse).
- **`skills:` of the wrong YAML type** makes the plan unparseable, as a wrong `files:` does
  today: every command on that plan stops naming it.

## Owner answers

The owner answered on 2026-12-15: every recommendation below is accepted as written.

1. **Which roles refuse a plan's bad `skills:`** (AC12, F13, engine UC10 1d). F13 governs the
   implementer and the reviewer; AC12 says "koryph role and koryph brief" with no role.
   **Recommended:** refuse for the implementer and the reviewer only, so a planner can still be
   started with the plan to correct it; doctor's `plan-skills` covers every plan not done.
   Alternative: refuse for every role started with that plan.
2. **`specs/engine.md` and the user docs.** Row 4b does not list them, but the spec's "What
   changes elsewhere" says engine F10, F25, UC9 and UC10 1d and the settings reference change,
   and no other row builds them. **Recommended:** this plan edits them (steps 10, 12).
3. **A plan on main that does not parse, in `plan-skills`.** F16 says nothing of it.
   **Recommended:** a finding naming it, so the check never passes over a plan it could not read.
   Alternative: skip it silently.
4. **The decision record's number.** 0006 is free in `docs/decisions/` but the onboarding
   draft links `0006-onboarding-steward.md`. **Recommended:** 0008.
5. **AC29** needs the skills spec's AC14, which is not built. **Recommended:** this plan only
   removes the Problem sentence's planned mark (row 4b's text) and leaves AC29 open.
6. **The place of the index and the skills' lines** (F13: "a place their plan chooses"):
   after the role's project pages, before the task, so they sit nearest the work.
   **Recommended:** as drafted.
