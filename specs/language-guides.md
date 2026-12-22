<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Language guides: idiomatic code from every project's agents

**Status:** planned

Inherits: the Owner, Contributor, Agent, Project and Maintainer actors, P1 to P3 and N2 of
[project](project.md); roles and their composition (F10, UC10), project instructions (F25,
AC28), project tools (F24, UC14), `koryph doctor` (UC9) and the approval of a plan (UC4) of
[engine](engine.md); authorised sources and their approval (UC1, UC2, F4, F10, F11, AC14, N2)
of [skills](skills.md). It changes requirements of [engine](engine.md) and one sentence of
[skills](skills.md); [what changes elsewhere](#what-changes-elsewhere) lists each.

Every statement is the owner's decision of 2026-12-06 (on question 7 of the
[spike](../plans/0096-go-code-review-spike.md), on a guide page's requirements or on a question this
spec put) or of 2026-12-14 (on building plans in parallel where files and dependencies allow, on
guides in koryph's own words that adapt nothing, and on `go fix` as a `[[tool]]` entry) or of
2026-12-15 (on test tools, a guide's parts, the order of authority, the parked Python and JavaScript
guides, and every guide on by default unless the project turns it off) or of 2026-12-16 (on several
versions of a language, or of a package a guide covers, at once, across projects and within one
repository, from version pages per major loaded by the version a file's nearest declaring file
names) or of 2026-12-17 (on a declaring file that cannot be used, and the order of version pages)
or of 2026-12-18 (on which version ranges are read), or a finding of the research a decision rests
on. That research is beside the repository:
the spike's reading of published guidance, in
`../research_notes/Go code review spike/idiom_guidance.md`, and the report on instruction length,
in `../reports/Agent instruction length tradeoffs.md`, called the length report below.

The decision of 2026-12-16: guides support several versions of a language or SDK (a package a
shipped guide covers) at once, across projects and within one repository whose parts are on
different versions; what holds for every version stays on the guide's page, and what holds only
for one goes on a page for that major version, only where needed; koryph picks the version for
each of a plan's files from the nearest file up the tree that declares one, loads the guide and
the matching version page or pages, and ships a page for the current and the previous major where
idioms differ; and a project on a version with no page gets the nearest older page, and
`koryph doctor` warns, naming the gap.

## Problem

An agent writes each language in the style most common in its training data, which is older
than the toolchain the project declares, and a general instruction does not change that.
More instructions do not help either: what is followed is short, chosen for the task and few.

| What the research read                                               | What it says                                                                                                                                              |
| -------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| The Go team, on `go fix` (<https://go.dev/blog/gofix>)               | Assistants write the style of their training data and refuse newer ways "even when directed to do so in general terms"; tools that rewrite and check work |
| The three harness vendors' guidance                                  | Short, specific instructions are followed; long or vague ones are not                                                                                     |
| A study of agent context files (arXiv 2602.11988)                    | They raise cost by over 20% and help mostly with non-standard practice; a tool the file names is run                                                      |
| The published Go skills and instruction packs, each read             | None fits as it is: scripts, tools granted to themselves, a network install, or rules against the language's own guides                                   |
| A controlled study of 1,650 coding-agent sessions (arXiv 2605.10039) | An instruction file's length, from 25 to 500 lines, showed no effect on adherence; each further function written lowered it                               |
| A study of many instructions at once (arXiv 2509.21051)              | Each holds well alone; the chance that all hold falls with their number, and fastest for rules of code style                                              |
| A benchmark of curated skills (arXiv 2602.12670)                     | One to three skills raised pass rates by about 18 points, four or more by 5.9; "comprehensive" ones lost 2.9                                              |
| Evaluations of how skills load (Vercel's, and two smaller tests)     | A skill the model must choose to load fired in 15 to 55% of runs; with an index of paths always loaded, every run passed                                  |

The last four rows are the length report's.

koryph tells an implementer to write readable code and names no language's idiom, nothing
loads a language's guidance only for the plans that touch that language, and nothing bounds
what a role starts with. Each role's start without a task, measured with `koryph brief` at
commit `79bc37e`:

| Role        | Lines | Bytes  |
| ----------- | ----- | ------ |
| Planner     | 155   | 7,854  |
| Auditor     | 256   | 16,666 |
| Designer    | 268   | 13,292 |
| Reviewer    | 272   | 17,785 |
| Implementer | 279   | 18,273 |
| Supervisor  | 433   | 31,872 |

- The supervisor's start is 896 bytes under 32 KiB.
- With three guides of about 100 lines the implementer's start would be about 580 lines and
  the reviewer's about 570.
- A planner that read seven guide pages would spend an estimated 10,500 to 17,500 tokens on
  about seven lines of front matter (length report).
- The roles a Claude Code supervisor starts get their prompts in one argument of at most
  120,000 bytes, about 68,000 today; three guides in each would pass it (length report).

## Actors

| Actor       | What they want from this feature                                                                                                                                                  |
| ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Owner       | To have every guide for the project's languages load unless the project turns it off, to see which guides a plan loads before approving it, and to put the project's own in place |
| Agent       | As planner: to write the files a plan's guides follow from, and name the skills it needs. As implementer and reviewer: to start with exactly those guides and skills              |
| Contributor | Linters and fixers for the project's languages, ready to copy into its settings                                                                                                   |
| Maintainer  | To add a language by adding one file, to keep each guide true to its sources and each start in budget                                                                             |
| Publisher   | Secondary: a vendor that publishes skills for its SDK; koryph asks nothing of it                                                                                                  |

```mermaid
flowchart LR
  G["guide pages koryph ships:<br/>.koryph/docs/guides/name.md,<br/>front matter: covers:, a summary,<br/>versions: where a project declares one;<br/>version pages beside it: name/*.md"] -->|"koryph generates the index:<br/>one line a guide"| I[the planner's start]
  I --> P["plan: files:, the paths the work changes or creates;<br/>skills: the installed skills the work needs,<br/>three at most"]
  P -->|owner reads the lines,<br/>edits them or approves| A[approved plan]
  A -->|koryph role implementer or reviewer,<br/>with the plan| C["the role's start: shared rules,<br/>then every guide on whose covers:<br/>match the plan's files, each with the version pages<br/>its files' declared majors select;<br/>a line to invoke each of its skills"]
  A -.->|a role started without a plan reads the<br/>matching guides by path, invokes the skills| W[Orca worker,<br/>Claude Code sub-agent]
  O["koryph.toml, [guides] off:<br/>the guides the project does not use"] -.->|never loaded for a plan| C
  X["[instructions].replace:<br/>the project's page for a guide"] -.-> C
  G -->|"[[tool]] entries, copied by a plan"| T["koryph.toml: linters and fixers"]
  T -->|koryph lint in verify:| V[a failing check gates]
  C --> R[review: idiom no tool sees<br/>is a finding, not a gate]
  S[SDK guidance: a vendor's skill<br/>from an authorised source] -->|skills spec| H[installed: the harness lists it]
  H -->|named under skills:| P
```

## Use cases

A use case names its steps and its cases; what koryph does in each is the requirement it
cites.

### UC1 Plan work with the guides its files need

- **Actor:** agent in the planner role; the owner at approval.
- **Goal:** the plan's `files:` load the guides for the paths the work changes or creates, the plan
  names the skills its work needs, and the owner saw both.
- **Preconditions:** a spec to plan ([engine](engine.md) UC4).
- **Criteria:** AC12 to AC14, AC19, AC35, AC40.
- **Main flow:**
  1. The planner's start holds the index of the installed guides and the versions their
     pages list (F14).
  2. It writes `files:` so that each path the work changes or creates matches the guide that covers
     it, and `skills:` with the installed skills the work needs (F12).
  3. The owner reads `files:` and `skills:` with the rest of the plan, and the guides they load in
     `koryph brief implementer <plan>`, and approves.
- **Extensions:**
  - 1a. The index does not say enough about a guide: the planner reads that one page (F14).
  - 2a. No guide matches: none loads.
  - 2b. More than three skills: F12.
  - 2d. A guide the files match is off: it does not load (F24).
  - 2c. The work uses a language or SDK that no guide, `[instructions]` page or `[[tool]]`
    entry covers: F2.
  - 2e. The parts the files fall in declare different versions: each loads its version's page
    (F26); the planner writes nothing for it.
  - 3a. The owner wants another set: they edit `files:` or `skills:`, as any change of a plan's
    scope is made, and approve ([plans](../assets/docs/plans.md)). A guide the project does not want
    at all: UC9.
  - 3b. `skills:` names a skill that is not installed, or more than three: UC6.

### UC2 Implement and review with exactly the plan's guides

- **Actor:** agent in the implementer or reviewer role.
- **Goal:** the session starts with the plan's guides (F12) and no other, writes the language's
  idiom for the declared toolchain, and the review holds it to that.
- **Preconditions:** an approved plan (UC1).
- **Criteria:** AC1 to AC3, AC9 to AC12, AC15, AC37, AC38, AC40, AC41, AC43, AC44, AC49.
- **Main flow:**
  1. `koryph role implementer <plan>` composes the role's start with the plan's guides (F12) and a
     line for each of its skills (F13).
  2. The implementer reads the toolchain version the project declares (F7), writes each
     pattern that version allows, and runs the fixers and checks the guides name (F9).
  3. `koryph role reviewer <plan>` starts with the same guides, and the reviewer holds the
     code to them (F3).
- **Extensions:**
  - 1a. The plan names a skill that is not installed, or more than three: F13.
  - 1b. A guide is replaced (UC4): F17.
  - 1c. The role is started without a plan, as an implementer under [Orca](orca.md) and a
    Claude Code supervisor's sub-agents are: F15.
  - 1d. Any other role: no guide is composed (F13).
  - 1e. The session cannot invoke a skill, or its harness does not list it: F13.
  - 1f. The project's page for the role reads a guide first: F17.
  - 1g. A guide the plan's files match is off: the plan's files do not add it, and only a project
    page that reads it first composes it (F24).
  - 1h. The guide has version pages: the start holds, after the guide, the page that applies to
    each major the plan's concrete files declare (UC10, F26).
  - 2a. A pattern needs a newer toolchain than the project declares: it is not used (F7).
  - 2b. Older code that no step names is left alone (F1).
  - 3a. A finding of idiom, and a failing linter: F21.

### UC3 Gate idiom with the language's own tools

- **Actor:** contributor or owner.
- **Goal:** the project's formatter, linter and fixer for a language run in `koryph lint` and
  `koryph fmt`.
- **Preconditions:** the project provides each tool in its dev shell
  ([engine](engine.md) F24).
- **Criteria:** AC25 to AC27, AC30.
- **Main flow:**
  1. A plan copies the `[[tool]]` entries the guide lists into `koryph.toml`; an approver's
     key approves it ([engine](engine.md) F15).
  2. `koryph lint` in a plan's `verify:` runs each check, and a finding fails it (F21).
- **Extensions:**
  - 1a. A tool is built into koryph, or a fixer's check is not measured to fail on a finding:
    F9.
  - 1b. A fixer would change files outside the plan: F9.
  - 2a. A tool is not on `PATH`: refused, naming it ([engine](engine.md) UC14 2b).

### UC4 Replace a guide or add the project's own

- **Actor:** owner, through a plan.
- **Goal:** the project's own page governs a language in place of koryph's, or beside the
  guides for a language or SDK koryph has no guide for.
- **Preconditions:** [engine](engine.md) F25.
- **Criteria:** AC15 to AC17.
- **Main flow:**
  1. `[instructions.replace]` names the guide's installed page and the project's page.
  2. Every role that would get the guide composed gets the project's page in its place (F17).
- **Extensions:**
  - A language or SDK koryph has no guide for: F17.
  - A guide the project does not want: UC9.
  - The role reads its guides by path (UC2 1c): F15's known limit.

### UC5 Take an SDK's guidance from its vendor

- **Actor:** owner.
- **Goal:** agents write an SDK as its vendor advises, from a skill the owner read.
- **Preconditions:** [skills](skills.md) UC1.
- **Criteria:** AC11, AC29.
- **Main flow:**
  1. The owner authorises the vendor's source and the skill is fetched, read and approved
     ([skills](skills.md) UC1, UC2).
  2. A plan whose work needs the skill names it under `skills:`, and the session is told to
     invoke it (F12, F13).
- **Extensions:**
  - The skill bundles scripts or declares tools, as many vendors' do: it needs a
    `[[skill.allow]]` exception ([skills](skills.md) F11).
  - A guide names an official skill as one to consider, as the Svelte guide does: F20.
  - 2a. The skill counts toward the plan's three (F12).
  - 2b. A skill no plan names is still listed by the harness, which may or may not load it.
  - No vendor skill exists: the project's own page (UC4).

### UC6 Check the guides

- **Actor:** anyone working in the clone.
- **Goal:** to know that every skill a plan names exists, and that every guide the project turns off
  is installed, and to learn of each major the project declares that no version page lists, and of
  each declared version it cannot read.
- **Preconditions:** none.
- **Criteria:** AC13, AC16, AC36, AC39, AC45, AC49.
- **Main flow:**
  1. `koryph doctor` reads the plans not yet done and fails for a skill one names that is not
     installed (F16).
  2. It fails for a name in `[guides] off` that is no installed guide (F16).
  3. It warns, without failing, for each major a file of the project declares that no page lists,
     and for each value it cannot read (F16, F26).
- **Extensions:**
  - 1a. A plan names more than three skills: F16.
  - 2a. A guide is replaced by a project page: doctor lists the replacement ([engine](engine.md)
    AC28).

### UC7 Add or update a guide in koryph

- **Actor:** maintainer, through a plan; the auditor at each release.
- **Goal:** a new language's guide ships, or a guide follows its language's new release.
- **Preconditions:** each source the page cites was read for that plan.
- **Criteria:** AC4 to AC8, AC28, AC31, AC33, AC34, AC36, AC42, AC48.
- **Main flow:**
  1. The plan adds or edits one file, `assets/docs/guides/<name>.md`, or one version page,
     `assets/docs/guides/<name>/<file>.md`, and the guide's `versions:` where it names a new source
     (F4 to F10, F25).
  2. The one test of all guides and the budget test pass (F4, F19).
  3. A release installs it as `.koryph/docs/guides/<name>.md`.
- **Extensions:**
  - 1a. A source the research did not read (PEP 257, PEP 484, every TypeScript source): the
    plan reads it before the page cites it (F11).
  - 2a. The guide makes a role's start pass a ceiling: UC8.
  - A guide falls behind its language: the release audit says so (F23).
  - A new major whose idioms differ: its page is added, and the page for the major before the
    previous is removed (F23; decision of 2026-12-16).

### UC8 Keep a role's start within its budget

- **Actor:** maintainer, through any plan that changes a page a role starts with.
- **Goal:** every role starts with no more than agents are measured to follow.
- **Preconditions:** none.
- **Criteria:** AC20 to AC24.
- **Main flow:**
  1. A plan changes the shared rules, a page a role reads first, a role's page or a guide.
  2. The budget test reports what each role's start now holds (F19).
  3. Every start is within its ceilings (F18), and the test passes.
- **Extensions:**
  - 3a. A start passes a ceiling: the test fails, naming the role and the ceiling, and the
    plan trims a page.
  - 3b. A page is composed twice in one start: the report names it (F19).

### UC9 Turn a guide off

- **Actor:** owner, through a plan.
- **Goal:** a plan's files add no guide the project does not use to a start.
- **Preconditions:** none.
- **Criteria:** AC36, AC38, AC39.
- **Main flow:**
  1. A plan adds the guide's name to `off` in the `[guides]` table of `koryph.toml`; an approver's
     key approves it ([engine](engine.md) F15).
  2. Once it merges, no plan's files add the guide to a start (F24); a project page that reads it
     first still composes it (F17).
- **Extensions:**
  - 1a. The name is no installed guide: doctor fails (F16).
  - The project wants a guide off for one plan only: no plan turns a guide on or off for itself
    alone (F12).

### UC10 Work on a part that declares another version

- **Actor:** agent in the implementer or reviewer role; the owner, through doctor.
- **Goal:** each file the plan changes is written to the idiom of the version its part declares,
  whether the project is on one version or its parts on several.
- **Preconditions:** an approved plan (UC1); a guide its files match (F12).
- **Criteria:** AC43 to AC47, AC49.
- **Main flow:**
  1. koryph finds, for each of the plan's concrete files the guide covers and each of the guide's
     sources, the majors the nearest file up the tree declares (F26).
  2. The start holds the guide, then the page that applies to each such major (F13, F26).
  3. The implementer writes each file to its part's version, and the reviewer holds it to it
     (F7).
- **Extensions:**
  - 1a. No file up the tree declares a version, or the guide has no version pages: the guide
    alone (F26).
  - 1b. The plan's parts declare several versions: a page for each (F26).
  - 1c. The plan creates or changes the declaring file: the main branch's is read (F26).
  - 1d. An entry with a wildcard matches no tracked file: its literal directory prefix stands in
    for the file to be created (F26).
  - 1e. The declaring file's value is no readable range: no version page, and doctor warns (F16,
    F26).
  - 2a. No page lists the source's major: its nearest older page, and doctor warns (F16); none
    older: the guide alone, and doctor warns.
  - 2b. The guide is off: none of its pages (F24).
  - 2c. A version page is replaced: the project's page in its place (F17).
  - 2d. The role's page reads the guide first: its version pages follow it there (F13, F17).

## Functional requirements

### The rule

- **F1 The general rule** (UC2; AC1). The shared rules gain one rule, which names no
  language and no version file:

  > Write each language the way its own maintainers do: follow its authoritative style guide, its
  > standard formatter, linters and fixers, and the guide pages the plan loads, with the project's
  > own pages winning where they differ. Read the toolchain version the project declares and use the
  > idioms that version allows, not older ones. In code a step changes, prefer the idiom to an older
  > pattern nearby; leave code no step names alone. A language or SDK the project uses with no guide
  > page or linter is a gap to report under `Proposed, not built`.

- **F2 The roles' steps** (UC1, UC2; AC2, AC35). The implementer's step on readable code gains:
  prefer the language's idiom to a habit from another language, and run the fixers and checks the
  plan's guides name before reporting. The planner's page gains a step: write `files:` so that each
  path the work creates matches the guide that covers it, as the index shows (F12, F14), and
  `skills:` from the project's installed skills, three at most; for a language or SDK nothing
  covers, say so and plan the project's page or the tool as its own plan.

- **F3 The review** (UC2; AC3). The Understandable row of the review's expectations gains:
  the code follows its language's idiom as the plan's guide pages state it, beyond what its
  tools already check. Idiom is none of the gating kinds.

### A guide page

- **F4 One file is one guide** (UC7; AC4, AC6, AC8, AC36). A guide is
  `assets/docs/guides/<name>.md`, embedded with the other docs and installed as
  `.koryph/docs/guides/<name>.md`; its name is its file's. A language is added by adding its file,
  and a version by adding its page (F25): no list or table koryph ships, and no code that finds or
  selects guides and version pages, names the guides or their version pages, maps a language to one,
  or names a file that declares a version; a test's fixtures may. One test covers every
  guide and every version page: its front matter parses and holds what F5 or F25 names, and each
  relative link resolves inside the embedded files.

- **F5 Its front matter** (UC1, UC6; AC4, AC7, AC14). Each guide declares, in its own front matter:

  - `covers:`, the file patterns it covers, a list in the grammar of a plan's `files:`, such
    as `covers: ["*.go", "go.mod", "go.work"]`;
  - a summary of one line;
  - where the guide has version pages, `versions:`, the sources of a project's version (F25).

  A version page's front matter is its own (F25): a summary and `versions:`, never `covers:`.
  The index, the match of F12 and that of F26 read them; composition drops the front matter as it
  does a role page's.

- **F6 Only what no tool enforces** (UC2; AC5, AC28). A guide lists its tools (F9) and writes
  patterns only for idiom that none of them enforces: names, errors, the design of packages,
  tests. Each pattern is exact, with a short before and after, and never an instruction such
  as "use modern idioms". What a listed fixer rewrites or a listed linter reports is left to
  the tool.

  - For Go, `go fix`'s modernizers apply the built-in `min` and `max`, `for i := range n`,
    `strings.Cut` and the rest, so the guide writes none of them. It writes, for example: a
    package named for what it provides, never `util`; `%w` only where a caller inspects the
    cause; an error returned or logged, not both; an interface declared where it is used; a
    table with `t.Run` where cases share their logic.
  - The Go guide's part on tests states the owner's decision: Go's `testing` package alone,
    and no assertion library. A project that chose one says so in its own page (F17). Every
    other guide names no test tool, runner or assertion library, except a runner where a
    naming convention depends on it, and then says so. It says how tests are named and written
    where its sources give that guidance, and says so where they give none.
  - Why: rules of code style are the kind that hold worst as their number grows, and a model
    told of a newer idiom in general terms still writes the older one, while a fixer costs
    no instruction (length report; <https://go.dev/blog/gofix>).

- **F7 Anchored to a version** (UC2; AC5). A pattern that needs a toolchain version names it. Each
  guide says where its language's project declares the version (`go.mod`'s `go` line,
  `rust-version`, `requires-python`, `engines`); the shared rule names no such file. A guide with
  version pages also names that file in its front matter (F25). The agent uses what the version
  declared nearest the file it changes allows (the decision of 2026-12-16). The page states the
  toolchain versions it was written for; a guide with version pages states the majors they cover,
  and each version page its own. Version pages are per major (F25); a difference within a major,
  such as a Go or Rust minor version or a Rust edition, stays a pattern on the guide's page, tagged
  with the version that needs it.

- **F8 Sources** (UC7; AC5, AC31). A guide is written in koryph's own words and carries the
  Apache-2.0 header every koryph page does. It cites and links each authoritative reference,
  in the order they win where they differ, and the project's own page wins over all. It copies
  and adapts no source's text, and states no source's licence and nothing about adaptation. A
  guide links one level deep and restates no guide it links.

- **F9 Tools, one form each** (UC2, UC3; AC25 to AC27). A guide names its formatter, linter
  and fixer; a tool named in what an agent starts with is run far more often (length
  report). Each tool has exactly one of three forms on the page:

  | Form               | For                                                      | What the page gives                                                             |
  | ------------------ | -------------------------------------------------------- | ------------------------------------------------------------------------------- |
  | Built in           | A formatter `koryph fmt` runs itself, as it does shfmt   | Its name; no entry, since the project needs none                                |
  | A `[[tool]]` entry | A tool whose check is measured to fail on a finding      | The entry, ready to copy ([engine](engine.md) F24), with `write` if it rewrites |
  | A preview command  | A fixer whose check is not measured to fail on a finding | The command that shows its changes and writes nothing                           |

  - A preview command becomes an entry only when its check is measured to fail, with an exit
    status other than 0, on a finding. The Go guide lists `go fix` as a `[[tool]]` entry
    whose check is `go fix -diff`: at the Go version koryph's dev shell pins, it exits 1 when
    it has a change to show, and the Go guide's plan records that measure.
  - A fixer changes only files the plan's `files:` cover: the implementer applies it to those
    paths and never to the whole project, as the general rule leaves alone code no step
    names (F1).
  - Each command runs from the project's dev shell, never through `npx`.

- **F10 Short** (UC2; AC5). A guide is about 100 lines (N1). It has these parts: authority and
  precedence, version, the patterns (packages, errors, names, comments, output, tests), checks, for
  reviewers (what no tool sees), sources. A guide keeps these six guide parts and may add one its
  language needs, such as types, code, expressions, components or reactivity. A version page holds
  only what differs for its majors, in the parts of the guide where something differs, and its
  sources for those majors; it repeats nothing its guide says (the decision of 2026-12-16). Its
  length is reported (F19) and has no figure.

- **F11 The first guides** (UC7; AC5, AC31). Seven. Five are active: `go`, `bash`, `rust`,
  `typescript` and `svelte`. `python` and `javascript` are parked: no plan builds them and
  nothing depends on them.

  | Guide        | Cited and linked as sources                                                                                                                                       | Linked or named only                                                                | Tools it lists                                                                                                  |
  | ------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
  | `bash`       | Google's Shell Style Guide                                                                                                                                        | ShellCheck's findings (a tool: run, never copied)                                   | shfmt, built in; shellcheck, an entry                                                                           |
  | `go`         | go.dev: Effective Go, Code Review Comments, module layout, the errors and `slog` posts, table tests; Google's Go Style Guide; Uber's guide where those are silent | JetBrains' `go-modern-guidelines`, read and cited; koryph neither ships nor runs it | gofmt, `go vet`, staticcheck and `go fix`, entries (F9)                                                         |
  | `rust`       | The Rust Style Guide, then the Rust API Guidelines, then the standard library's documentation                                                                     | Microsoft's Pragmatic Rust Guidelines (too long to load)                            | rustfmt (`cargo fmt --check`), clippy (`cargo clippy -- -D warnings`)                                           |
  | `python`     | PEP 8, with PEP 257 and PEP 484 once read; then Google's Python Style Guide                                                                                       | None                                                                                | `ruff format`, `ruff check`, the project's type checker                                                         |
  | `javascript` | MDN's JavaScript code style                                                                                                                                       | ESLint's recommended rules. Google's guide is no longer updated                     | The project's ESLint, and Prettier or its equivalent                                                            |
  | `typescript` | The TypeScript handbook, once read; then Google's TypeScript Style Guide                                                                                          | typescript-eslint's recommended rules (a tool: run, never copied)                   | The project's ESLint with typescript-eslint's recommended rules, Prettier or its equivalent, and `tsc --noEmit` |
  | `svelte`     | Svelte's and SvelteKit's docs for models                                                                                                                          | Svelte's official best-practices skill, named as one to authorise                   | svelte-check, eslint-plugin-svelte, prettier-plugin-svelte                                                      |

  The Go guide's order of authority: gofmt's output, then Code Review Comments and Google's
  guide, then Effective Go, then Uber's only where those are silent. Every other guide's order
  of authority is its formatter's output, then its language maintainers' own guides, then the
  other guide this table cites for it, in the order the table lists them. A rank with no guide
  is skipped: the maintainers of Bash and JavaScript publish none, and Rust and Svelte have no
  other. The Svelte guide covers SvelteKit: its load functions, form actions and `$app`
  modules.

  Version pages ship only for `svelte`: its `versions:` names two sources, `svelte` and `kit`,
  both read from `package.json`, and it has a page for each of Svelte 4 and 5 and SvelteKit 2
  and 3. The rows of today's page that hold for only one of those move to that page; the plan
  reads Svelte 4's and SvelteKit 2's documentation before it cites them. `go`, `rust`,
  `typescript` and `bash` have none: go fix and clippy carry their versions' changes,
  TypeScript's idioms do not differ between 6 and 7, and Bash has no file that declares a
  version.

### Loading

- **F12 A plan's guides and `skills:`** (UC1, UC5, UC9; AC9, AC11, AC12, AC19, AC40, AC41). A plan's
  guides follow from its `files:`, and its front matter may hold `skills:`:

  - the plan's guides are every installed guide that is on (F24) and has a `covers:` pattern that
    matches one of the plan's `files:` entries read as a path, or a file tracked on the main branch
    that an entry matches. koryph matches them each time the implementer or the reviewer is started
    with the plan, and with each the version pages that apply to its paths (F26). The planner names
    no guide and no version, a plan has no `guides:`, and no plan turns a guide on or off for itself
    alone;
  - `skills:`, at most three names of the installed skills the work needs, each a folder
    `.agents/skills/<name>/` of the project ([skills](skills.md) F1).

  Both lists are part of the plan the owner reads and approves, and change as a plan's scope does.

  - Where more skills are wanted than the three allow, the plan names three at most: which, or a
    narrower plan, is the planner's to argue and the owner's to approve.
  - The plan's guides and version pages are not counted in the three, and no number of them is
    refused.
  - A project's own page is never matched; it loads as F17 says.
  - Known limit: a path the plan creates under an entry that names no pattern a guide covers, such
    as `web/*` for the first `.svelte` file, matches no guide until such a file is tracked on the
    main branch; the planner writes the entry so that it matches, such as `web/*.svelte` (F2).
  - Known limit: the tracked files are read at each start, so a merge between the implementer's
    start and the reviewer's can change the match.
  - Why three skills: one to three pages chosen for the task gave the whole gain, and a fourth lost
    most of it (length report).
  - Why a skill is named: one left to the model to load fired in 15 to 55% of runs, and an
    explicit instruction to use it raised the pass rate from 53% to 79% (length report).

- **F13 Exactly the plan's guides and skills** (UC2, UC5; AC9 to AC12). For the implementer or
  the reviewer started with a plan, the start holds:

  - each of the plan's guides once, in the order of their names, each followed by its version
    pages that apply (F26) once each, by source, in the order the guide's `versions:` lists them,
    then by major (the owner's decision of 2026-12-17), after the shared rules and the
    project's pages for every role and before the pages the role reads first. A version page always
    follows its guide wherever the guide stands: where the role reads the guide first (F17), the
    guide stays there and its version pages follow it there, once each and nowhere else;
  - one line for each skill the plan names: invoke the skill by its name, or, where the
    session cannot invoke skills, read `.agents/skills/<name>/SKILL.md`. koryph composes no
    skill's text.

  ```mermaid
  flowchart LR
    A[the shared rules] --> B["the project's pages for every role:<br/>[instructions].all"]
    B --> C["the plan's guides, by name, each with its<br/>version pages, by source, then major:<br/>implementer and reviewer, with a plan"]
    C --> D[the pages the role's page reads first]
    D --> E[the role's page]
    E --> F["the project's pages for the role"]
    F --> H[the task, with a plan]
    X["before the task, at a place their plan chooses:<br/>the planner's index; a line for each of the plan's skills"] -.-> H
  ```

  - `koryph brief` prints the role's instructions, with the plan's guides and skills' lines in them,
    and then the task. `koryph role` hands a harness the same two parts as it builds them today.
    Claude Code gets the instructions as the named role's prompt in its `--agents` argument and the
    task as a separate argument. Any other harness gets the instructions and the task as one
    argument. The prompts of the roles the named role starts, in the same `--agents` argument, hold
    nothing a plan adds: none of its guides and no skill's line (F15).
  - A plan adds no other guide and no other skill, and gives neither to another role. A name in
    `skills:` with no installed skill, or more than three names in it, is refused, and no harness
    starts.
  - Known limit: installed means the skill's folder is in the checkout. Whether the harness
    lists it is [skills](skills.md) UC6: a checkout without symbolic links, or a listing
    over the harness's budget, leaves it out. A session may also lack the means to invoke
    one: koryph gives the Claude Code reviewer the tools to read and to run a shell, and no
    other. In each case the session reads `SKILL.md` by its path, as the line says.

- **F14 The planner's index** (UC1; AC7, AC14). koryph composes into the planner's start an index it
  generates, when the role is started, from the installed guides: one line for each, holding its
  name, its `covers:` patterns, its summary, the majors its version pages list, if any, and, for
  one `[guides] off` names, `off` (F24). From it
  the planner knows which guides the plan's `files:` load and which languages no guide covers (F2).
  No guide page is composed into the planner's start, and the planner reads a page, by its installed
  path, only when it needs one. The index comes from the files, so adding a language still edits no
  list.

- **F15 A role started without a plan** (UC2; AC10, AC37). Two paths start a role without a
  plan, so with no guide composed and no skill named:

  - an implementer as a worker under [Orca](orca.md), handed its task later; Orca runs no
    reviewer as a worker;
  - the implementer and the reviewer a Claude Code supervisor starts as its sub-agents, whose
    prompts share one argument with its own.

  The implementer's and the reviewer's pages say: when you were started without a plan, your start
  holds no guide and no skill's line that a plan added. Read, at `.koryph/docs/guides/<name>.md`,
  each of the plan's guides by both cases of F12, a `files:` entry read as a path and a file tracked
  on the main branch that an entry matches, less those `off` names in `koryph.toml` as the main
  branch holds it (F24), and, for a guide with version pages, each page under
  `.koryph/docs/guides/<name>/` that applies to a major declared nearest one of the plan's
  concrete files (F26); and use each skill its `skills:` names as F13's line says, before writing
  code or reviewing it. A guide the start holds for another reason, as one a project's page reads
  first, changes none of this. Known limit: read this way, the agent makes the match, and a guide
  the project replaced is koryph's page, not the project's.

- **F16 Doctor** (UC6, UC9; AC13, AC36, AC39). `koryph doctor` reads every plan the main branch
  holds, with its `status:` there, and checks each that is not `done`, and it reads `[guides]` in
  `koryph.toml` on the main branch.

  - It fails, naming the plan and the skill, for one the plan's `skills:` names that is not
    installed, and for a plan whose `skills:` names more than three.
  - It fails, naming the name, for a name in `[guides] off` that is no installed guide.
  - It warns, and fails nothing, for each file tracked on the main branch that declares, by a source
    of a guide that is on and has version pages, a major of that source no page lists: naming the
    file, the guide, the major, and the page that applies in its place or that none does; and for
    each such file whose value it cannot read, naming the file, the guide and the text; and for
    each such file that does not parse, naming the file and the guide, once for the file and the
    guide whichever of its sources name it (F26). A
    guide with no version pages, and a file that declares nothing, warn nothing.

- **F17 Replace or add** (UC4; AC15 to AC17). `[instructions.replace]` takes a guide's or a version
  page's installed page as it takes any installed page, and the project's page is composed wherever
  that page would be. Replacing one leaves the other koryph's. A project's page for a language or
  SDK without a guide is an `[instructions]` page, in `all` or a role's list, which every plan's
  session starts with ([engine](engine.md) F25).

  - A project's replacement of a role's page may link a guide among the pages it reads first, as it
    may any installed page. The guide is then composed for every start of that role, with a plan or
    without, where that list puts it, and counts in the role's start (F18). A plan whose files match
    the same guide does not add it a second time. F13 governs only what a plan adds; koryph's own
    role pages read no guide first. A guide a project's page reads first brings its version pages
    only when it is also the plan's guide: they are the plan's (F26) and follow it there (F13);
    without a plan, or with the guide off, it brings none.

- **F24 A guide turned off** (UC9; AC36, AC38, AC39). Every installed guide is on. `off` in the
  `[guides]` table of `koryph.toml` on the main branch lists the guides the project does not use,
  such as:

  ```toml
  [guides]
  off = ["svelte"]
  ```

  It changes as any setting there does ([engine](engine.md) F15).

  - A guide it names is no plan's guide (F12), brings none of its version pages (F26), is marked
    `off` in the planner's index (F14), is read by no role started without a plan (F15) and has no
    version checked by doctor (F16). `off` names guides only, never one version page. Where
    `[instructions.replace]` names its page, the project's page is no plan's either (F17). A guide a
    project's page reads first is still composed: `off` governs only what a plan adds.
  - A language whose guide is off is the project's choice, not a gap to report (F1, F2).
  - A name that is no installed guide: doctor fails (F16).
  - Why: the owner's decision of 2026-12-15, that whether a project uses a guide is optional and
    that every guide for a language it uses is on until it turns it off.

### Versions

- **F25 A version page** (UC7, UC10; AC42, AC43, AC48). Where a major version of a language, or of a
  package a shipped guide covers, changes its idiom, the guide has a page for that major beside its
  own page: `assets/docs/guides/<guide>/<file>.md`, embedded and installed as
  `.koryph/docs/guides/<guide>/<file>.md`. The guide's page keeps all that holds for every version;
  a version page holds only what differs for its majors, opens by naming them, and cites its sources
  for them (the decision of 2026-12-16; F8, F10). A guide with no version page holds for every
  version, as each does today.

  - Version pages are per major only, and list majors only. A difference within a major, such as a
    Go or Rust minor version or a Rust edition, stays a pattern on the guide's page tagged with the
    version that needs it, as F7, F10 and AC5 ask today (the decision of 2026-12-16). Go's and
    Rust's major is 1, so neither has a version page.

  - A version page has a schema of its own, apart from a guide page's (F5): its front matter
    holds a summary of one line and `versions:`, never `covers:`; it lies under
    `docs/guides/<guide>/` and is never found as a guide by `docs/guides/*.md`.

  - The guide's front matter names, under `versions:`, each source of a version: a name, the
    declaring file's name, and the fields of that file that declare it, such as

    ```yaml
    versions:
      - name: svelte
        file: package.json
        fields: [dependencies.svelte, devDependencies.svelte, peerDependencies.svelte]
      - name: kit
        file: package.json
        fields: [dependencies.@sveltejs/kit, devDependencies.@sveltejs/kit, peerDependencies.@sveltejs/kit]
    ```

    The file is read in the format its name gives (`.json`, `.toml`); only the named fields
    count, so `overrides`, `resolutions` and every other field declare nothing. A source in
    another format, such as `go.mod`'s `go` line, is added with the first version page that needs
    it; none does now.

  - A version page's `versions:` lists the majors it holds for, each a source's name and a major,
    such as `versions: [svelte 5]`; a page may list more than one, as `[svelte 5, svelte 6]`. No two
    pages of one guide list the same source and major. The file's name is free;
    `<source>-<major>.md` is the convention.

  - koryph ships a page for the current major and the one before it, where their idioms differ
    (the decision of 2026-12-16).

  - Adding a version is adding its page (F4).

  - These pages add no guide for an SDK: F20 and the Out of scope line on SDK guides stand, and
    "SDK" in the decision of 2026-12-16 is read as a package a shipped guide already covers, such as
    SvelteKit.

- **F26 A plan's version pages** (UC10; AC43 to AC47, AC49). For each of a plan's guides (F12)
  whose front matter names `versions:`, and each of its sources:

  - The paths read are the plan's concrete files that the guide covers, never a pattern (the
    decision of 2026-12-16). An entry with no wildcard is its own path where one of the guide's
    `covers:` matches it, and no path of the guide where none does. An entry with a wildcard stands
    for the files tracked on the main branch that it matches and the guide covers; only where it
    matches no tracked file, and one of the guide's `covers:` matches the entry read as a path, does
    it stand for a file to be created in its literal directory prefix, the directories before its
    first segment with a wildcard (`apps/*/src/*.svelte` gives `apps/`). F12's match of the guide
    itself is unchanged.
  - Each path takes its majors from the nearest file up the tree, from the path's own directory
    (or the prefix) to the top of the checkout, whose name is the source's `file`, that is tracked
    on the main branch and that holds one of the source's `fields` there. A file that holds none of
    them declares nothing, and the search goes on up (the decision of 2026-12-16).
  - A field's value declares the major of each of its alternatives, `||` separating alternatives (the
    owner's decision of 2026-12-18, in place of npm's whole range grammar). An alternative is one
    version in npm's form, alone or right after `^`, `~` or `=`, with or without a `v`, which stays
    within one major: `^5.1.0`, `~5.1`, `5.x` and `^5.0.0-rc.1` declare 5; `^4 || ^5` declares 4 and 5. Where
    several of the fields are present, the file declares every major any of them does.
  - A value with any other alternative is unreadable: a range that can span majors, such as `>=4`,
    `>=4 <6`, `<5` or `4 - 5`, every other use of a comparator or of two in a row, a malformed
    version such as `5.`, and `latest`, `*`, a tag, a path, a URL or `workspace:*`. The path loads no version page of that source,
    the search stops there, and doctor warns (F16). A file that holds a named field whose value is
    unreadable, or that does not parse in the format its name gives, is unusable: the path loads no
    version page of that source, the search stops there, and doctor warns, naming the field or the
    file, once for a file that does not parse and the guide whichever of its sources name it (the
    owner's decision of 2026-12-17).
  - The page that applies to a source's major is the one that lists that source and major; failing
    that, the one that lists the same source's nearest older major, and doctor warns (F16); failing
    that, none, and doctor warns (the decision of 2026-12-16).
  - The plan's version pages are each page that applies to a source's major of one of its paths,
    each once:
    one where its parts declare one major, one for each where they declare several (the decision of
    2026-12-16).
  - A path with no declaring file above it loads its guide alone.
  - Known limits: a declaring file the plan creates or changes is read as the main branch holds
    it, so a plan that moves a part to a new major starts with the old major's page; a merge
    between the implementer's start and the reviewer's can change the version, as F12's match.

### The budget

```mermaid
flowchart LR
  S[the shared rules] --> E["what every role gets:<br/>200 lines"]
  A["the pages [instructions].all adds"] --> E
  E --> W["a role's start without a plan:<br/>500 lines and 32 KiB"]
  F[the pages the role reads first,<br/>its page, the project's pages for it] --> W
  I[the planner's index] --> W
  W --> P["with a plan, on top and outside the ceiling:<br/>the guides its files match, a guide about 100 lines,<br/>and their version pages;<br/>its skills, three at most; the task"]
  W --> T{the budget test}
  T -->|always| R[a report for each role: lines, bytes,<br/>rules, pages composed twice]
  T -->|past a ceiling| X[fails, naming the role<br/>and the ceiling]
```

- **F18 Ceilings** (UC8; AC21, AC22). Counted as `koryph brief` prints them:

  | What                                                                                                                            | Ceiling                             | From, in the length report                                                                                       |
  | ------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
  | What every role gets: the shared rules and the pages `[instructions].all` adds                                                  | 200 lines                           | One vendor's figure for text that is always loaded                                                               |
  | A role's start without a plan, the planner's index in it; a plan's task, guides and skill lines come on top and are not counted | 500 lines and 32 KiB (32,768 bytes) | The range in which length showed no effect; two vendors' 500 lines; another's 32 KiB limit, taken as a reference |
  | Skills one plan names (F12)                                                                                                     | 3                                   | The benchmark of curated skills                                                                                  |

  The figures are that report's judgment from those sources, which the owner adopted. A
  project's own pages count toward its roles' starts.

- **F19 The budget test** (UC7, UC8; AC20 to AC24). One test of koryph's suite, over
  `koryph brief` for every role without a plan, and the pages koryph ships.

  - It reports for each role: the lines and bytes of its start, a count of its rules, and
    each page composed more than once. How a rule is counted is stated in the test; the
    count has no ceiling.
  - It fails, naming the role and the ceiling, when a ceiling of F18 is passed: by what
    every role gets, or by any role's start without a plan.
  - Once loading is built, it reports also the lines and bytes of the implementer's and the
    reviewer's start with every guide and every version page koryph ships by then composed in, and
    the lines of each version page. That sum has no ceiling.
  - Every role is measured before the test is added, and a page over its ceiling is trimmed
    by editing it ([order](#order-of-building)).

### SDKs and linters

- **F20 SDK guidance is the vendor's** (UC5; AC29). koryph ships no guide for an SDK. A
  project takes a vendor's skill from a source it authorises under [skills](skills.md), or
  writes its own page. A plan whose work needs an installed skill names it (F12). A guide may
  name an official skill; that is prose, and never a source or a default.
- **F21 Tools gate, judgment advises** (UC2, UC3; AC26). What a linter enforces gates as a
  failing `verify:` command. Idiom no tool sees is a reviewer's finding, recorded and not
  gating ([review](../assets/docs/review.md#verdict)). Formatting stays `koryph fmt`'s.
- **F22 koryph's own checks** (UC3; AC30). koryph's repository adds staticcheck to its own
  checks: staticcheck joins the dev shell and a staticcheck entry its `koryph.toml`, beside the
  `golines` and `go vet` entries it holds.

### Upkeep

- **F23 The release audit reads the guides** (UC7; AC33). At each release the audit reads
  each guide's sources again and compares the toolchain versions the guide states with the
  current releases, and reports what is behind, and each new major of a language or a package
  a guide covers whose idioms differ from the previous one's. A language release that adds idioms
  is a plan that edits one guide; a new major whose idioms differ is a plan that adds its version
  page and removes the page for the major before the previous (the decision of 2026-12-16).

## Non-functional requirements

Beyond those inherited. Each is a target and none gates: the owner's decision. The ceilings
of F18 are functional, and their test fails as any test does.

| Id  | Category   | Requirement                                                                                                   | Observed by                    | Gate |
| --- | ---------- | ------------------------------------------------------------------------------------------------------------- | ------------------------------ | ---- |
| N1  | Efficiency | A guide's length: about 100 lines; its bytes in a start, and a version page's lines and bytes: to be measured | the report of F19's test       | no   |
| N2  | Efficiency | Guides in the start of a role whose plan's files match none: 0                                                | the test of AC10               | no   |
| N3  | Efficiency | Rules in one start: to be measured, and kept as few as the work allows                                        | the report of F19's test       | no   |
| N4  | Security   | Skills and sources koryph ships: 0, as [skills](skills.md) N2                                                 | [skills](skills.md) AC14       | no   |
| N5  | Compliance | Text copied or adapted from a source: 0                                                                       | the review of the guide's plan | no   |

## What changes elsewhere

- [skills](skills.md) AC14 stands, with F4, F24 and N2: a guide is an instruction page, composed as
  a role's page is, and no skill; the embedded files hold no skill and no source. One sentence of
  its Problem changes: "koryph is agnostic of every language, SDK and platform and ships no skill"
  becomes "koryph's engine names no language, SDK or platform; it ships guide pages, which load for
  a plan's files, and no skill".
- [engine](engine.md) F10: the order of composition gains the plan's guides, after the
  shared rules, and a line for each of its skills, for the implementer and the reviewer
  started with a plan (F13); the planner's start gains the index (F14).
- [engine](engine.md) F25: `replace` also takes a guide's installed page (F17).
- [engine](engine.md) UC9 and UC10 1d: doctor gains F16, and a plan that names a skill not
  installed, or more than three, starts no harness.
- The settings reference gains `[guides]` and its `off` (F24) ([settings](../docs/user/config.md)).
- The shared rules, the review's expectations and the implementer's, the reviewer's and the
  planner's pages: F1 to F3 and F15. The plan format gains `skills:` and its three, and says that a
  plan's `files:` load its guides ([plans](../assets/docs/plans.md)).
- The auditor's page gains the step of F23
  ([releases](../assets/docs/review.md#releases)).
- A page that puts a role's start over F18 is trimmed by editing it, before the test is added.
- A decision record: koryph ships language guides as instruction pages, loaded for a plan's files
  unless the project turns one off, within a budget, and still no skill.
- [project](project.md) P1 stands: a language is no project, and the engine's code maps none
  to a guide.
- The size rule a plan's estimate follows is [Go structure](go-structure.md) F27.
- The plan format says that a plan's `files:` also load the version pages their declaring files
  select ([plans](../assets/docs/plans.md)); the settings reference says `[guides] off` turns off a
  guide's version pages with it, and doctor's `guides` check warns of a major no page lists and a
  declared version it cannot read
  ([settings](../docs/user/config.md), [troubleshooting](../docs/user/troubleshooting.md)).
- The implementer's and the reviewer's pages: F15's added clause. The planner's page: nothing;
  the index carries the majors (F14).
- The auditor's page: F23's added sentence.
- A new decision record (0009), rather than an edit of 0008: guides carry version pages, chosen by
  each file's nearest declaring file.

## Order of building

Each row is one plan, except row 4, which is two, 4a and 4b, and row 6, which is four. Rows 7 and
8 come from the owner's decision of 2026-12-16; this amendment is applied first, as a plan of its
own of `size: 1`, as 0169 was. A plan
builds once the plans its arrows come from have merged; plans whose prerequisites have merged
and whose `files:` share nothing build together. Guides, pages and tests add no product line,
and `flake.nix` does; `koryph approve` refuses a plan without a positive `size:`, so such a
plan states 1.

```mermaid
flowchart LR
  R[1 the rule] --> M[2 measure and trim]
  M --> B[3 the budget test]
  B --> G[4a the Go guide and<br/>the one test of all guides]
  G --> S[6 the Bash guide]
  G --> O[6 the other three guides,<br/>one plan each, in parallel]
  S --> L[4b loading]
  G --> K[5 koryph's own checks]
  L[4b loading] --> V[7 version pages:<br/>loading and doctor]
  V --> SV[8 the Svelte version pages]
```

| #   | Plan                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | `size:`                                                                                                                                              |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | The rule: F1, F3, the implementer's sentence on idiom of F2, and the sentence of [skills](skills.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | 1                                                                                                                                                    |
| 2   | Measure and trim: every role's start measured with `koryph brief`, and a page that puts one over F18 trimmed by editing it                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | 1                                                                                                                                                    |
| 3   | The budget test's baseline: each role's start without a plan, its report and the ceilings (F18, F19)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | 1                                                                                                                                                    |
| 4a  | The Go guide and the one test of all guides: `go` as the model for the others, with its `[[tool]]` entries, `go fix`'s among them, measured, and the test of F4 (F4 to F11, F21)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | 1                                                                                                                                                    |
| 4b  | Loading: the plan's guides matched from its `files:`, `[guides] off`, `skills:` and its three, composition and the skills' lines, the planner's index, the rule's word and the pages' sentences, doctor's checks, the budget test's report of the starts with every guide shipped by then, the audit's step, the decision record and the skills spec's Problem sentence unmarked as planned (F1, F2, F4, F5, F12 to F17, F19, F23, F24)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | The planner's to argue: the spike estimated about 60 lines for an earlier form, without the index, `skills:`, the three, the match or `[guides] off` |
| 5   | koryph's own checks (F22): staticcheck in the dev shell (`flake.nix`) and in `koryph.toml`; built when no move of [Go structure](go-structure.md) is open                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | The dev shell's lines, 1 to 3, and the fixes its findings need, to be measured                                                                       |
| 6   | The other four active guides, one plan each, in any order, once 4a has merged: `bash`, `rust`, `typescript`, `svelte`. Each plan reads its sources first. They share no file with each other or with 4b, and build in parallel; 4b waits for `bash`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | 1 each                                                                                                                                               |
| 7   | Version pages: version pages per major beside their guide, each naming its majors in front matter `versions:`, found apart from guides and tested by their own schema, proved on a synthetic version page beside a test guide as well as on the pages shipped (F4, F5, F25; AC4, AC8, AC42); for each of a plan's concrete files the guide covers, a wildcard entry standing for the tracked files it matches, the nearest declaring file up the tree as the main branch holds it, its named fields read as a range (F26; AC49); the guide followed by the pages that apply, one for each source and major the plan's parts declare, each once, by source, then major (F12, F13; AC10, AC43, AC44, AC46); the nearest older page, or none, and doctor's warning over every declaring file tracked on the main branch (F16; AC45); `off` taking the version pages with the guide, `[instructions.replace]` of a version page, and version pages following a guide read first (F13, F17, F24; AC47); the majors in the planner's index (F14; AC14); the F15 clause (AC37); the auditor's step, the page for the major before the previous removed with a new major's (F23; AC33); the budget report with every version page composed, proved on a synthetic version page by AC23's fixture, the figures with the pages shipped and the ceilings without a plan still checked (F19; AC23); the plan format, the settings reference, troubleshooting and the new decision record (0009) | The planner's to argue; the code that loads guides today, `guides.go`, is about 100 lines                                                            |
| 8   | The Svelte version pages: the `svelte` guide's `versions:` sources `svelte` and `kit` in `package.json`, and pages for Svelte 4 and 5 and SvelteKit 2 and 3, with the rows that hold for one major moved from the guide's page (F11, F25; AC48); Svelte 4's and SvelteKit 2's documentation read first                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | The planner's to argue                                                                                                                               |

Row 2 measures, since row 1 and every plan before it add lines. A trim edits
pages; composing part of a page would change [engine](engine.md) F10, which no decision
does.

## Acceptance criteria

### The rule and a guide page

- [x] AC1: the shared rules hold the rule of F1, from row 4b, and name no language in it.
- [x] AC2: the implementer's page holds the sentence of F2, from row 1 of the
  [order](#order-of-building).
- [x] AC35: the planner's page holds the step of F2, from row 4b.
- [x] AC37: the implementer's and the reviewer's pages hold the sentence of F15, from row 4b, and
  its clause on version pages, from row 7.
- [x] AC3: the review's Understandable row holds the phrase of F3.
- [x] AC4: one test, over every embedded guide page, `docs/guides/*.md`, passes: the front matter
  parses and holds `covers:` with at least one pattern and a summary of one line, and each
  relative link resolves inside the embedded files.
- [x] AC5: each of the five active guides of F11 holds: its patterns, each with a before and
  an after, and the toolchain version of each that needs one; where the project declares that
  version; its references, each linked, in order of authority; no sentence that asks for
  modern idioms without naming a pattern; and no pattern that a check it lists under F9
  rewrites or reports. The Go guide holds none for `min`, `max`, `range` over an integer or
  `strings.Cut`.
- [x] AC6: with one page added under the embedded `docs/guides/` and no other change, the start of a
  role whose plan's files match it holds it.
- [x] AC36: with the same page added, `koryph doctor` accepts `[guides] off` naming it.
- [x] AC7: with the same page added, the planner's index holds its line.
- [x] AC8: no list koryph ships, and no Go file of the code that finds and selects guides and
  version pages, its tests apart, names a guide, a version page, or a file that declares a version;
  test fixtures may name them.

### Loading

- [x] AC9: for a plan whose `files:` are `cmd/*.go` and `scripts/*.sh`,
  `koryph brief implementer <plan>` and `koryph brief reviewer <plan>` each hold the `bash` and `go`
  guides once, in that order, after the shared rules and the project's pages for every role and
  before the pages the role reads first, without front matter. `koryph role` hands the stand-in for
  each harness the same instructions: to Claude Code's as the named role's prompt in the `--agents`
  argument, with the task as a separate argument; to any other's in the one argument that ends with
  the task.
- [x] AC10: what a plan adds reaches no start but the implementer's and the reviewer's started with
  that plan. For a plan whose `files:` are `x.zz`, with the test guide, a version page listing
  `zz 1` beside it and `zz.json` declaring 1 tracked on the main branch (AC43), and with
  `skills: [x]`, neither the guide composed for the plan, nor its version page, nor a line for `x`
  is in: the planner's,
  the designer's, the supervisor's or the auditor's start with that plan; the implementer's or the
  reviewer's without a plan; or the implementer's and the reviewer's prompts in the `--agents`
  argument the stand-in for Claude Code gets from `koryph role supervisor <plan>`. For a plan whose
  `files:` match no guide and with no `skills:`, the implementer's and the reviewer's start with it
  holds no guide and no skill's line that a plan adds: its instructions are those of the start
  without a plan. A guide a project's page reads first (AC17) is not the plan's and is forbidden in
  none of these.
- [x] AC11: for a plan with `skills: [x]` and the skill `x` installed, the implementer's and
  the reviewer's start, printed by `koryph brief` and handed to each harness's stand-in,
  holds one line that names `x` and says to invoke it or, where the session cannot, to read
  `.agents/skills/x/SKILL.md`; it holds none of the skill's own text.
- [x] AC12: `koryph role` and `koryph brief` refuse and start nothing for a plan that names a skill
  that is not installed and for one whose `skills:` names four.
- [x] AC13: for each of those two plans, with a status on the main branch that is not `done`,
  `koryph doctor` fails, naming the plan and what is wrong; with the same lines and the status
  `done` on the main branch, it fails nothing.
- [x] AC14: `koryph brief planner` holds one line for each installed guide, with its name, its
  `covers:` patterns, its summary, the majors its version pages list, and, for one `[guides] off`
  names, `off`, and no guide's or version page's text.
- [x] AC15: with `[instructions.replace]` naming a guide's installed page, the project's page stands
  in its place in the start of a role whose plan's files match the guide.
- [x] AC16: `koryph doctor` lists that replacement.
- [x] AC17: with a role's page replaced by a project page that links a guide among the pages it
  reads first, that role's start holds the guide with a plan and without, and once when the plan's
  files match it too.
- [x] AC19: the plan format documents `skills:` and its three, and that a plan's `files:` load its
  guides.
- [x] AC40: for a plan with no `skills:`, the implementer's start holds the `bash` guide when its
  `files:` hold `scripts/*.sh` and no file under `scripts/` is tracked, and when they hold
  `scripts/*` and `scripts/a.sh` is tracked on the main branch; it holds no guide when they hold
  `scripts/*` and no file under `scripts/` matches a guide's `covers:`.
- [x] AC38: with `off = ["go"]` in the `[guides]` table of `koryph.toml` on the main branch, the
  implementer's and the reviewer's start for a plan whose `files:` match the `go` guide holds
  neither the guide nor a project page that `[instructions.replace]` puts in its place, and the
  planner's index marks `go` `off`. With `off` removed and the replacement of the `go` guide's page
  kept, the start holds the project's page in the guide's place (F17). In a separate setup, with
  `off = ["go"]` still set, no replacement of the `go` guide's page, and only the implementer's page
  replaced by a project page that reads the `go` guide first (AC17), the implementer's start holds
  koryph's `go` guide.
- [x] AC39: with `[guides] off` naming a name that is no installed guide, `koryph doctor` fails,
  naming it; with only installed names, that check fails nothing.
- [x] AC41: for a plan whose `files:` match four installed guides, pages added as in AC6 where
  koryph ships fewer, and whose `skills:` names three installed skills,
  `koryph brief implementer <plan>` and `koryph brief reviewer <plan>` each hold all seven entries:
  the four guides once each, by name, and one line for each of the three skills.

### Versions

The test guide is the one AC6's check adds, here with a `versions:` source named `zz` read from a
file `zz.json` by the fields `dependencies.zz`, `devDependencies.zz` and `peerDependencies.zz`.
"Declaring n" means a `zz.json` whose `dependencies.zz` is `"^n.0.0"`.

- [x] AC42: one test passes over every embedded version page, `docs/guides/*/*.md`, apart from AC4's
  over the guide pages: its front matter parses and holds a summary of one line and `versions:` with
  at least one entry, each a source its guide's `versions:` names and a major that is a whole
  number, and no `covers:`; no two pages of one guide list the same source and major; each source of
  its guide names a file and at least one field; each relative link resolves inside the embedded
  files. The test also runs over a synthetic version page added beside the test guide (AC43), so it
  is proved before any version page ships: it passes for that page, and fails, naming it, when the
  page holds `covers:`.
- [x] AC43: with a version page listing `zz 1` added beside the test guide and no other change,
  the implementer's and the reviewer's start for a plan whose `files:` are `x.zz`, with `zz.json`
  declaring 1 tracked on the main branch, holds the guide and then the page, once each and
  without front matter.
- [x] AC44: with pages listing `zz 1` and `zz 2`, and tracked on the main branch `zz.json`
  declaring 1, `a/x.zz`, `b/zz.json` declaring 2, `b/c/zz.json` declaring nothing, `b/c/y.zz`,
  `c/z.zz`, `p/w/zz.json` declaring 2, `p/w/s/x.zz`, `p/v/s/y.ts` and `q/zz.json` declaring 2: a
  plan with `files: [a/*.zz]` loads the guide and page 1; one with `[b/*]` the guide and page 2;
  one with `[c/*.zz]` the guide and page 1; one with `[a/*.zz, b/*]` the guide, page 1 and page 2,
  each once, in that order; one with `[p/*/s/*.zz]`, whose literal prefix `p/` alone would
  declare 1, the guide and page 2 only; one with `[q/*.zz]`, matching no tracked file, the guide
  and page 2; one with `[n/new/*.zz]`, matching no tracked file, the guide and page 1.
- [x] AC45: with pages listing `zz 1` and `zz 2`, `zz.json` declaring 3 loads page 2, and
  declaring 0 loads the guide alone; for each, `koryph doctor` warns, naming `zz.json`, the guide,
  the major and page 2 or none, and fails nothing. With `zz.json` declaring 1, and `o/zz.json`
  declaring 3 and `o/y.zz` tracked on the main branch, a plan whose `files:` are `x.zz` loads the
  guide and page 1 only; neither its start nor the output of `koryph role` or `koryph brief` names
  the gap, and `koryph doctor` warns, naming `o/zz.json`, the guide, major 3 and page 2. With every
  declared major listed, that check warns nothing.
- [x] AC46: a plan whose paths have no declaring file above them, and a guide with no version
  pages, load the guide alone, and doctor warns nothing for them.
- [x] AC47: for a plan whose `files:` are `x.zz`, with `zz.json` declaring 3 and only a page
  listing `zz 2`, so that page 2 applies as the nearest older and major 3 is a gap, each in its own
  setup:
  - with the guide on, the start holds the guide and page 2, and `koryph doctor` warns, naming
    `zz.json` and major 3; with `off = ["zz"]` added and nothing else changed, the start holds
    neither the guide nor a version page of it, and doctor warns nothing for it;
  - with `[instructions.replace]` naming page 2's installed path, the project's page stands in
    page 2's place, right after koryph's guide;
  - with that replacement kept and `off = ["zz"]` added, the start holds neither the guide, nor
    page 2, nor the project's page;
  - with the implementer's page replaced by a project page that reads the test guide first
    (AC17), the implementer's start holds the guide among the pages read first, followed there by
    page 2, each once and nowhere else; with `off = ["zz"]` added, it holds the guide there and no
    version page.
- [x] AC48: the `svelte` guide names the sources `svelte` and `kit` in `package.json` and ships
  pages listing `svelte 4`, `svelte 5`, `kit 2` and `kit 3`; each holds what AC5 asks of a guide
  for its rows; the guide's own page holds no row that holds for only one of those majors.
- [x] AC49: with pages listing `zz 4` and `zz 5`, and `app/zz.json` tracked on the main branch
  beside `app/x.zz`, under a root `zz.json` declaring 4, the start for a plan whose `files:` are
  `app/x.zz` holds, and `koryph doctor` warns, as follows when `app/zz.json` holds:
  - `devDependencies.zz` `"^5.1.0"`: page 5; no warning;
  - `peerDependencies.zz` `"^4 || ^5"`: page 4 then page 5; no warning;
  - `dependencies.zz` `"^5.0.0"` and `overrides.zz` `"^4.0.0"`: page 5 only; no warning;
  - `overrides.zz` `"^5.0.0"` only: page 4, from the root; no warning;
  - `dependencies.zz` `">=4"`: no version page; a warning naming `app/zz.json`, the guide and the
    text it could not read;
  - `dependencies.zz` `"^6 || ^7"`: page 5; a warning naming `app/zz.json` and majors 6 to 7;
  - `dependencies.zz` `"workspace:*"`: no version page; a warning naming `app/zz.json`, the guide
    and the text it could not read.

### The budget

- [x] AC20: the budget test's report holds, for every role, the lines and bytes of its
  start without a plan, a count of its rules and each page composed more than once.
- [x] AC21: over the pages koryph ships, what every role gets is within 200 lines.
- [x] AC22: over the pages koryph ships, every role's start without a plan is within 500
  lines and 32,768 bytes, the planner's with its index.
- [x] AC23: once version pages are built, the report holds the implementer's and the reviewer's
  lines and bytes with every guide and every version page koryph ships composed in, and the lines
  of each version page, and those figures fail nothing. The test's plan holds every guide's
  `covers:` patterns and, for each version page, a path under a declaring file tracked on the main
  branch that declares the page's first major, and it checks that each guide and each version page
  is in the start once. With a synthetic version page added beside the test guide and its
  declaring file (AC43), the report holds that page's lines and the start holds it once, so the
  report is proved before any version page ships. AC21 and AC22, the ceilings without a plan, are
  unchanged and still checked.
- [x] AC24: with a page lengthened so that a start passes a ceiling, the test fails, naming
  the role and the ceiling.

### Tools, sources and upkeep

- [x] AC25: every tool a guide lists as a check (formatter, linter, fixer or type checker) has
  exactly one form of F9; a test runner it names only where a naming convention depends on it
  (F6) needs none. A formatter `koryph fmt` runs itself, as shfmt, is named as built in and has
  no entry.
- [x] AC26: every `[[tool]]` entry a guide lists is one the settings accept
  ([engine](engine.md) F24), and its check is measured to fail on a finding. A fixer without
  that measurement is a preview command, which writes nothing.
- [x] AC27: the Go guide lists `go fix` as a `[[tool]]` entry whose check is `go fix -diff`,
  and its plan records that `go fix -diff` exits other than 0, at the Go version koryph's dev
  shell pins, when it has a change to show.
- [x] AC28: the Go guide's part on tests names Go's `testing` package alone and no assertion
  library.
- [ ] AC29: with the guides embedded, [skills](skills.md) AC14 passes: it owns the check
  that the embedded files hold no skill and no source. [skills](skills.md)' Problem holds
  the changed sentence.
- [x] AC30: koryph's dev shell provides staticcheck, its `koryph.toml` holds a staticcheck
  entry, and `koryph lint` passes on koryph's own code.
- [x] AC31: each guide's page carries the Apache-2.0 header, cites and links each source, and
  holds no text copied or adapted from any source and no statement of a source's licence or of
  adaptation.
- [x] AC33: the auditor's page holds the step of F23, with its sentence on a new major, from row 7.
- [x] AC34: the decision record exists and is in the decisions' index; from row 7, so does decision
  record 0009, `docs/decisions/0009-*.md`, with its row in `docs/decisions/README.md`.

## Out of scope

- Guides shipped as skills, and any skill or source koryph would ship.
- Loading a guide for a file outside a plan's `files:`, and a harness's own loader for guides: rules
  scoped to a path, or a skill the model chooses.
- Loading a project's own page by matching a plan's files, and turning a guide on or off for one
  plan.
- A guide for an SDK, a framework other than SvelteKit, or a cloud platform.
- A ceiling on the count of rules, and checking a project's own pages against the budget.
- Composing part of a page.
- Measuring whether a guide improves the code written.
- Running or shipping a published skill's tools, JetBrains' included, and a model context
  server for a language.
- A version read from anything but the fields a guide's `versions:` names in a file up the tree:
  a lock file, `overrides` or `resolutions`, a toolchain file such as `rust-toolchain.toml` or
  `.nvmrc`, or the toolchain installed.
- A version page for a minor version or an edition (F25).
- A project's own page loaded for a version, and turning one version page off.
- A plan that names its version.
