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
[spike](../plans/0096-go-code-review-spike.md), on a guide page's requirements or on a
question this spec put) or of 2026-12-14 (on building plans in parallel where files and
dependencies allow, on guides in koryph's own words that adapt nothing, and on `go fix` as a
`[[tool]]` entry) or of 2026-12-15 (on test tools, a guide's parts, the order of authority and
the parked Python and JavaScript guides), or a finding of the research a decision rests on.
That research is beside the repository: the spike's reading of published guidance, in
`../research_notes/Go code review spike/idiom_guidance.md`, and the report on instruction
length, in `../reports/Agent instruction length tradeoffs.md`, called the length report
below.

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

| Actor       | What they want from this feature                                                                      |
| ----------- | ----------------------------------------------------------------------------------------------------- |
| Owner       | To see which guides a plan loads before approving it, and to put the project's own in place           |
| Agent       | As planner: to name the guides a plan needs. As implementer and reviewer: to start with exactly those |
| Contributor | Linters and fixers for the project's languages, ready to copy into its settings                       |
| Maintainer  | To add a language by adding one file, to keep each guide true to its sources and each start in budget |
| Publisher   | Secondary: a vendor that publishes skills for its SDK; koryph asks nothing of it                      |

```mermaid
flowchart LR
  G["guide pages koryph ships:<br/>.koryph/docs/guides/name.md,<br/>front matter: covers:, a summary"] -->|"koryph generates the index:<br/>one line a guide"| I[the planner's start]
  I --> P["plan: guides: [go, bash], the guides that cover<br/>the paths the work changes or creates;<br/>skills: the installed skills the work needs;<br/>three names at most"]
  P -->|owner reads the line,<br/>edits it or approves| A[approved plan]
  A -->|koryph role implementer or reviewer,<br/>with the plan| C["the role's start: shared rules,<br/>then exactly the plan's guides;<br/>a line to invoke each of its skills"]
  A -.->|a role started without a plan reads the<br/>named guides by path, invokes the skills| W[Orca worker,<br/>Claude Code sub-agent]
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
- **Goal:** the plan names exactly the guides its files call for and the skills its work
  needs, and the owner saw them.
- **Preconditions:** a spec to plan ([engine](engine.md) UC4).
- **Criteria:** AC12 to AC14, AC19, AC35.
- **Main flow:**
  1. The planner's start holds the index of the installed guides (F14).
  2. It writes `guides:` in the plan with the guides that cover the paths the work changes or
     creates, and `skills:` with the installed skills the work needs (F12).
  3. The owner reads the two lines with the rest of the plan and approves.
- **Extensions:**
  - 1a. The index does not say enough about a guide: the planner reads that one page (F14).
  - 2a. No guide matches: the plan has no `guides:` and none loads.
  - 2b. Guides and skills together come to more than three: F12.
  - 2c. The work uses a language or SDK that no guide, `[instructions]` page or `[[tool]]`
    entry covers: F2.
  - 3a. The owner wants another set: they edit the lines, as any change of a plan's scope is
    made, and approve ([plans](../assets/docs/plans.md)).
  - 3b. A line names a guide or a skill that is not installed, or the two name more than
    three: UC6.

### UC2 Implement and review with exactly the plan's guides

- **Actor:** agent in the implementer or reviewer role.
- **Goal:** the session starts with the guides the plan names and no other, writes the
  language's idiom for the declared toolchain, and the review holds it to that.
- **Preconditions:** an approved plan (UC1).
- **Criteria:** AC1 to AC3, AC9 to AC12, AC15, AC37.
- **Main flow:**
  1. `koryph role implementer <plan>` composes the role's start with the plan's guides and a
     line for each of its skills (F13).
  2. The implementer reads the toolchain version the project declares (F7), writes each
     pattern that version allows, and runs the fixers and checks the guides name (F9).
  3. `koryph role reviewer <plan>` starts with the same guides, and the reviewer holds the
     code to them (F3).
- **Extensions:**
  - 1a. The plan names a guide or a skill that is not installed, or more than three: F13.
  - 1b. A guide is replaced (UC4): F17.
  - 1c. The role is started without a plan, as an implementer under [Orca](orca.md) and a
    Claude Code supervisor's sub-agents are: F15.
  - 1d. Any other role: no guide is composed (F13).
  - 1e. The session cannot invoke a skill, or its harness does not list it: F13.
  - 1f. The project's page for the role reads a guide first: F17.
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
  - A guide the project does not want for one plan: the owner takes it off that plan's
    `guides:` (UC1 3a).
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
- **Goal:** to know that every guide a plan names exists, and which guide a plan may lack.
- **Preconditions:** none.
- **Criteria:** AC13, AC16, AC18, AC36.
- **Main flow:**
  1. `koryph doctor` reads the plans not yet done and fails for a guide or a skill one names
     that is not installed (F16).
  2. It prints an `info` line for a plan that may lack a guide (F16).
- **Extensions:**
  - 1a. A plan names more than three: F16.
  - 1b. The guide is replaced by a project page: the line says so
    ([engine](engine.md) AC28).

### UC7 Add or update a guide in koryph

- **Actor:** maintainer, through a plan; the auditor at each release.
- **Goal:** a new language's guide ships, or a guide follows its language's new release.
- **Preconditions:** each source the page cites was read for that plan.
- **Criteria:** AC4 to AC8, AC28, AC31, AC33, AC34, AC36.
- **Main flow:**
  1. The plan adds or edits one file, `assets/docs/guides/<name>.md` (F4 to F10).
  2. The one test of all guides and the budget test pass (F4, F19).
  3. A release installs it as `.koryph/docs/guides/<name>.md`.
- **Extensions:**
  - 1a. A source the research did not read (PEP 257, PEP 484, every TypeScript source): the
    plan reads it before the page cites it (F11).
  - 2a. The guide makes a role's start pass a ceiling: UC8.
  - A guide falls behind its language: the release audit says so (F23).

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

## Functional requirements

### The rule

- **F1 The general rule** (UC2; AC1). The shared rules gain one rule, which names no
  language and no version file:

  > Write each language the way its own maintainers do: follow its authoritative style guide,
  > its standard formatter, linters and fixers, and the guide pages the plan names, with the
  > project's own pages winning where they differ. Read the toolchain version the project
  > declares and use the idioms that version allows, not older ones. In code a step changes,
  > prefer the idiom to an older pattern nearby; leave code no step names alone. A language
  > or SDK the project uses with no guide page or linter is a gap to report under
  > `Proposed, not built`.

- **F2 The roles' steps** (UC1, UC2; AC2, AC35). The implementer's step on readable code
  gains: prefer the language's idiom to a habit from another language, and run the fixers and
  checks the plan's guides name before reporting. The planner's page gains a step: write
  `guides:` from the index and `skills:` from the project's installed skills, three names at
  most together (F12, F14), and for a language or SDK nothing covers, say so and plan the
  project's page or the tool as its own plan.

- **F3 The review** (UC2; AC3). The Understandable row of the review's expectations gains:
  the code follows its language's idiom as the plan's guide pages state it, beyond what its
  tools already check. Idiom is none of the gating kinds.

### A guide page

- **F4 One file is one guide** (UC7; AC4, AC6, AC8, AC36). A guide is `assets/docs/guides/<name>.md`,
  embedded with the other docs and installed as `.koryph/docs/guides/<name>.md`; its name is
  its file's. A language is added by adding its file: no list, table or code names the
  guides or maps a language to one. One test covers every guide: its front matter parses and
  holds what F5 names, and each relative link resolves inside the embedded files.

- **F5 Its front matter** (UC1, UC6; AC4, AC7, AC14). Each guide declares, in its own front matter:

  - `covers:`, the file patterns it covers, a list in the grammar of a plan's `files:`, such
    as `covers: ["*.go", "go.mod", "go.work"]`;
  - a summary of one line.

  The index and doctor's `info` line read them; composition drops the front matter as it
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

- **F7 Anchored to a version** (UC2; AC5). A pattern that needs a toolchain version names it.
  Each guide says where its language's project declares the version (`go.mod`'s `go` line,
  `rust-version`, `requires-python`, `engines`); the shared rule names no such file. The
  agent uses what the declared version allows. The page states the toolchain versions it was
  written for.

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

- **F10 Short** (UC2; AC5). A guide is about 100 lines (N1). It has these parts: authority
  and precedence, version, the patterns (packages, errors, names, comments, output, tests),
  checks, for reviewers (what no tool sees), sources. A guide keeps these six guide parts and
  may add one its language needs, such as types, code, expressions, components or reactivity.

- **F11 The first guides** (UC7; AC5, AC31). Seven. Five are active: `go`, `bash`, `rust`,
  `typescript` and `svelte`. `python` and `javascript` are parked: no plan builds them and
  nothing depends on them.

  | Guide        | Cited and linked as sources                                                                                                                                       | Linked or named only                                                                | Tools it lists                                                                                                  |
  | ------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
  | `bash`       | Google's Shell Style Guide                                                                                                                                        | ShellCheck's findings (a tool: run, never copied)                                   | shfmt, built in; shellcheck, an entry                                                                           |
  | `go`         | go.dev: Effective Go, Code Review Comments, module layout, the errors and `slog` posts, table tests; Google's Go Style Guide; Uber's guide where those are silent | JetBrains' `go-modern-guidelines`, read and cited; koryph neither ships nor runs it | gofmt, `go vet`, staticcheck and `go fix`, entries (F9)                                                         |
  | `rust`       | The Rust Style Guide, then the Rust API Guidelines                                                                                                                | Microsoft's Pragmatic Rust Guidelines (too long to load)                            | rustfmt (`cargo fmt --check`), clippy (`cargo clippy -- -D warnings`)                                           |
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

### Loading

- **F12 `guides:` and `skills:` in a plan** (UC1, UC5; AC9, AC11, AC12, AC19). A plan's front
  matter may hold two lists, which together hold at most three names:

  - `guides:`, guide names. The planner names a guide when a path the work will change or
    create matches one of the guide's `covers:` patterns. It judges that from the plan's
    `files:` and steps: both lists are globs, and koryph matches nothing at planning;
  - `skills:`, the names of the installed skills the work needs, each a folder
    `.agents/skills/<name>/` of the project ([skills](skills.md) F1).

  Both are part of the plan the owner reads and approves, and change as a plan's scope does.

  - Where more are wanted than the three allow, the plan names three at most: which, or a
    narrower plan, is the planner's to argue and the owner's to approve.
  - A project's own page is not named in `guides:`; it loads as F17 says.
  - Why three: one to three pages chosen for the task gave the whole gain, and a fourth lost
    most of it (length report).
  - Why a skill is named: one left to the model to load fired in 15 to 55% of runs, and an
    explicit instruction to use it raised the pass rate from 53% to 79% (length report).

- **F13 Exactly the plan's guides and skills** (UC2, UC5; AC9 to AC12). For the implementer or
  the reviewer started with a plan, the start holds:

  - each guide the plan names once, in the order listed, after the shared rules and the
    project's pages for every role and before the pages the role reads first;
  - one line for each skill the plan names: invoke the skill by its name, or, where the
    session cannot invoke skills, read `.agents/skills/<name>/SKILL.md`. koryph composes no
    skill's text.

  ```mermaid
  flowchart LR
    A[the shared rules] --> B["the project's pages for every role:<br/>[instructions].all"]
    B --> C["the plan's guides, in the order listed:<br/>implementer and reviewer, with a plan"]
    C --> D[the pages the role's page reads first]
    D --> E[the role's page]
    E --> F["the project's pages for the role"]
    F --> H[the task, with a plan]
    X["before the task, at a place their plan chooses:<br/>the planner's index; a line for each of the plan's skills"] -.-> H
  ```

  - `koryph brief` prints the role's instructions, with the plan's guides and skills' lines
    in them, and then the task. `koryph role` hands a harness the same two parts as it
    builds them today. Claude Code gets the instructions as the named role's prompt in its
    `--agents` argument and the task as a separate argument. Any other harness gets the
    instructions and the task as one argument. The prompts of the roles the named role
    starts, in the same `--agents` argument, hold nothing a plan adds: no guide for its
    `guides:` and no skill's line (F15).
  - A plan adds no other guide and no other skill, and gives neither to another role. A name
    with no installed guide or skill, or more than three names in the two lists together, is
    refused, and no harness starts.
  - Known limit: installed means the skill's folder is in the checkout. Whether the harness
    lists it is [skills](skills.md) UC6: a checkout without symbolic links, or a listing
    over the harness's budget, leaves it out. A session may also lack the means to invoke
    one: koryph gives the Claude Code reviewer the tools to read and to run a shell, and no
    other. In each case the session reads `SKILL.md` by its path, as the line says.

- **F14 The planner's index** (UC1; AC7, AC14). koryph composes into the planner's start an
  index it generates, when the role is started, from the installed guides: one line for each,
  holding its name, its `covers:` patterns and its summary. No guide page is composed into
  the planner's start, and the planner reads a page, by its installed path, only when it
  needs one. The index comes from the files, so adding a language still edits no list.

- **F15 A role started without a plan** (UC2; AC10, AC37). Two paths start a role without a
  plan, so with no guide composed and no skill named:

  - an implementer as a worker under [Orca](orca.md), handed its task later; Orca runs no
    reviewer as a worker;
  - the implementer and the reviewer a Claude Code supervisor starts as its sub-agents, whose
    prompts share one argument with its own.

  The implementer's and the reviewer's pages say: when you were started without a plan, your
  start holds no guide and no skill's line that a plan added. Read each guide its `guides:` names, at
  `.koryph/docs/guides/<name>.md`, and use each skill its `skills:` names as F13's line
  says, before writing code or reviewing it. A guide the start holds for another reason, as
  one a project's page reads first, changes none of this. Known limit:
  read this way, a guide the project replaced is koryph's page, not the project's.

- **F16 Doctor** (UC6; AC13, AC18, AC36). `koryph doctor` reads every plan the main branch holds,
  with its `status:` there, and checks each that is not `done`.

  - It fails, naming the plan and the guide or the skill, for one the plan names that is not
    installed, and for a plan whose two lists name more than three.
  - It prints one line marked `info` for a plan and each guide its `guides:` does not name,
    where a tracked file matches both one of the plan's `files:` globs and one of the
    guide's `covers:` patterns. The line fails nothing and loads nothing. Known limit: a
    file the plan will create is not tracked, so the line does not see it.

- **F17 Replace or add** (UC4; AC15 to AC17). `[instructions.replace]` takes a guide's installed
  page as it takes any installed page, and the project's page is composed wherever the guide
  would be. A project's page for a language or SDK without a guide is an `[instructions]`
  page, in `all` or a role's list, which every plan's session starts with
  ([engine](engine.md) F25).

  - A project's replacement of a role's page may link a guide among the pages it reads
    first, as it may any installed page. The guide is then composed for every start of that
    role, with a plan or without, where that list puts it, and counts in the role's start
    (F18). A plan that names the same guide does not add it a second time. F13 governs only
    what a plan adds; koryph's own role pages read no guide first.

### The budget

```mermaid
flowchart LR
  S[the shared rules] --> E["what every role gets:<br/>200 lines"]
  A["the pages [instructions].all adds"] --> E
  E --> W["a role's start without a plan:<br/>500 lines and 32 KiB"]
  F[the pages the role reads first,<br/>its page, the project's pages for it] --> W
  I[the planner's index] --> W
  W --> P["with a plan, on top and outside the ceiling:<br/>its guides and skills, three at most,<br/>a guide about 100 lines; the task"]
  W --> T{the budget test}
  T -->|always| R[a report for each role: lines, bytes,<br/>rules, pages composed twice]
  T -->|past a ceiling| X[fails, naming the role<br/>and the ceiling]
```

- **F18 Ceilings** (UC8; AC21, AC22). Counted as `koryph brief` prints them:

  | What                                                                                                                            | Ceiling                             | From, in the length report                                                                                       |
  | ------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
  | What every role gets: the shared rules and the pages `[instructions].all` adds                                                  | 200 lines                           | One vendor's figure for text that is always loaded                                                               |
  | A role's start without a plan, the planner's index in it; a plan's task, guides and skill lines come on top and are not counted | 500 lines and 32 KiB (32,768 bytes) | The range in which length showed no effect; two vendors' 500 lines; another's 32 KiB limit, taken as a reference |
  | Guides and skills one plan names (F12)                                                                                          | 3                                   | The benchmark of curated skills                                                                                  |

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
    reviewer's start with the longest guides koryph ships by then, three at most, composed
    in. That sum has no ceiling.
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
  current releases, and reports what is behind. A language release that adds idioms is a
  plan that edits one guide.

## Non-functional requirements

Beyond those inherited. Each is a target and none gates: the owner's decision. The ceilings
of F18 are functional, and their test fails as any test does.

| Id  | Category   | Requirement                                                             | Observed by                    | Gate |
| --- | ---------- | ----------------------------------------------------------------------- | ------------------------------ | ---- |
| N1  | Efficiency | A guide's length: about 100 lines; its bytes in a start: to be measured | the report of F19's test       | no   |
| N2  | Efficiency | Guides in the start of a role whose plan names none: 0                  | the test of AC10               | no   |
| N3  | Efficiency | Rules in one start: to be measured, and kept as few as the work allows  | the report of F19's test       | no   |
| N4  | Security   | Skills and sources koryph ships: 0, as [skills](skills.md) N2           | [skills](skills.md) AC14       | no   |
| N5  | Compliance | Text copied or adapted from a source: 0                                 | the review of the guide's plan | no   |

## What changes elsewhere

- [skills](skills.md) AC14 stands, with F4, F24 and N2: a guide is an instruction page,
  composed as a role's page is, and no skill; the embedded files hold no skill and no source.
  One sentence of its Problem changes: "koryph is agnostic of every language, SDK and
  platform and ships no skill" becomes "koryph's engine names no language, SDK or platform;
  it ships guide pages, which a plan names, and no skill".
- [engine](engine.md) F10: the order of composition gains the plan's guides, after the
  shared rules, and a line for each of its skills, for the implementer and the reviewer
  started with a plan (F13); the planner's start gains the index (F14).
- [engine](engine.md) F25: `replace` also takes a guide's installed page (F17).
- [engine](engine.md) UC9 and UC10 1d: doctor gains F16, and a plan that names a guide or a
  skill not installed, or more than three, starts no harness.
- The shared rules, the review's expectations and the implementer's, the reviewer's and the
  planner's pages: F1 to F3 and F15. The plan format gains `guides:`, `skills:` and their three
  ([plans](../assets/docs/plans.md)).
- The auditor's page gains the step of F23
  ([releases](../assets/docs/review.md#releases)).
- A page that puts a role's start over F18 is trimmed by editing it, before the test is added.
- A decision record: koryph ships language guides as instruction pages, loaded by plan and
  within a budget, and still no skill.
- [project](project.md) P1 stands: a language is no project, and the engine's code maps none
  to a guide.
- The size rule a plan's estimate follows is [Go structure](go-structure.md) F27.

## Order of building

Each row is one plan, except row 4, which is two, 4a and 4b, and row 6, which is four. A plan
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
```

| #   | Plan                                                                                                                                                                                                                                                                                                                                                                     | `size:`                                                                                                                                    |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------ |
| 1   | The rule: F1, F3, the implementer's sentence on idiom of F2, and the sentence of [skills](skills.md)                                                                                                                                                                                                                                                                     | 1                                                                                                                                          |
| 2   | Measure and trim: every role's start measured with `koryph brief`, and a page that puts one over F18 trimmed by editing it                                                                                                                                                                                                                                               | 1                                                                                                                                          |
| 3   | The budget test's baseline: each role's start without a plan, its report and the ceilings (F18, F19)                                                                                                                                                                                                                                                                     | 1                                                                                                                                          |
| 4a  | The Go guide and the one test of all guides: `go` as the model for the others, with its `[[tool]]` entries, `go fix`'s among them, measured, and the test of F4 (F4 to F11, F21)                                                                                                                                                                                         | 1                                                                                                                                          |
| 4b  | Loading: `guides:`, `skills:` and their three, composition and the skills' lines, the planner's index, the pages' sentences, doctor's check and `info` line, the budget test's report of the starts with the guides shipped by then, the audit's step, the decision record and the skills spec's Problem sentence unmarked as planned (F2, F4, F5, F12 to F17, F19, F23) | The planner's to argue: the spike estimated about 60 lines for an earlier form, without the index, `skills:`, the three or the `info` line |
| 5   | koryph's own checks (F22): staticcheck in the dev shell (`flake.nix`) and in `koryph.toml`; built when no move of [Go structure](go-structure.md) is open                                                                                                                                                                                                                | The dev shell's lines, 1 to 3, and the fixes its findings need, to be measured                                                             |
| 6   | The other four active guides, one plan each, in any order, once 4a has merged: `bash`, `rust`, `typescript`, `svelte`. Each plan reads its sources first. They share no file with each other or with 4b, and build in parallel; 4b waits for `bash`                                                                                                                      | 1 each                                                                                                                                     |

Row 2 measures, since row 1 and every plan before it add lines. A trim edits
pages; composing part of a page would change [engine](engine.md) F10, which no decision
does.

## Acceptance criteria

### The rule and a guide page

- [x] AC1: the shared rules hold the rule of F1 and name no language in it.
- [x] AC2: the implementer's page holds the sentence of F2, from row 1 of the
  [order](#order-of-building).
- [ ] AC35: the planner's page holds the step of F2, from row 4b.
- [ ] AC37: the implementer's and the reviewer's pages hold the sentence of F15, from row 4b.
- [x] AC3: the review's Understandable row holds the phrase of F3.
- [x] AC4: one test, over every embedded page under `docs/guides/`, passes: the front matter
  parses and holds `covers:` with at least one pattern and a summary of one line, and each
  relative link resolves inside the embedded files.
- [ ] AC5: each of the five active guides of F11 holds: its patterns, each with a before and
  an after, and the toolchain version of each that needs one; where the project declares that
  version; its references, each linked, in order of authority; no sentence that asks for
  modern idioms without naming a pattern; and no pattern that a check it lists under F9
  rewrites or reports. The Go guide holds none for `min`, `max`, `range` over an integer or
  `strings.Cut`.
- [ ] AC6: with one page added under the embedded `docs/guides/` and no other change, the
  start of a role whose plan names it holds it.
- [ ] AC36: with the same page added, `koryph doctor` accepts a plan that names it.
- [ ] AC7: with the same page added, the planner's index holds its line.
- [ ] AC8: no Go file and no list names a guide.

### Loading

- [ ] AC9: for a plan with `guides: [go, bash]`, `koryph brief implementer <plan>` and
  `koryph brief reviewer <plan>` each hold the two guides once, in that order, after the
  shared rules and the project's pages for every role and before the pages the role reads
  first, without front matter. `koryph role` hands the stand-in for each harness the same
  instructions: to Claude Code's as the named role's prompt in the `--agents` argument, with
  the task as a separate argument; to any other's in the one argument that ends with the
  task.
- [ ] AC10: what a plan adds reaches no start but the implementer's and the reviewer's
  started with that plan. For a plan with `guides: [go]` and `skills: [x]`, neither the
  guide composed for the plan nor a line for `x` is in: the planner's, the designer's, the
  supervisor's or the auditor's start with that plan; the implementer's or the reviewer's
  without a plan; or the implementer's and the reviewer's prompts in the `--agents`
  argument the stand-in for Claude Code gets from `koryph role supervisor <plan>`. For a
  plan with neither list, the implementer's and the reviewer's start with it holds no guide
  and no skill's line that a plan adds: its instructions are those of the start without a
  plan. A guide a project's page reads first (AC17) is not the plan's and is forbidden in
  none of these.
- [ ] AC11: for a plan with `skills: [x]` and the skill `x` installed, the implementer's and
  the reviewer's start, printed by `koryph brief` and handed to each harness's stand-in,
  holds one line that names `x` and says to invoke it or, where the session cannot, to read
  `.agents/skills/x/SKILL.md`; it holds none of the skill's own text.
- [ ] AC12: `koryph role` and `koryph brief` refuse and start nothing for a plan that names a
  guide that is not installed, for one that names a skill that is not installed, and for one
  whose `guides:` and `skills:` together name four.
- [ ] AC13: for each of those three plans, with a status on the main branch that is not
  `done`, `koryph doctor` fails, naming the plan and what is wrong; with the same lines and
  the status `done` on the main branch, it fails nothing.
- [ ] AC14: `koryph brief planner` holds one line for each installed guide, with its name,
  its `covers:` patterns and its summary, and no guide's page.
- [ ] AC15: with `[instructions.replace]` naming a guide's installed page, the project's page
  stands in its place in the start of a role whose plan names the guide.
- [ ] AC16: `koryph doctor` lists that replacement.
- [ ] AC17: with a role's page replaced by a project page that links a guide among the pages
  it reads first, that role's start holds the guide with a plan and without, and once when
  the plan names it too.
- [ ] AC18: for a plan not yet done, where a tracked file matches both one of its `files:`
  globs and one of a guide's `covers:` patterns and its `guides:` does not name the guide,
  `koryph doctor` prints one `info` line naming the plan and the guide; its verdict, its
  exit status and every role's start are as without the line.
- [ ] AC19: the plan format documents `guides:`, `skills:` and their three together.

### The budget

- [x] AC20: the budget test's report holds, for every role, the lines and bytes of its
  start without a plan, a count of its rules and each page composed more than once.
- [x] AC21: over the pages koryph ships, what every role gets is within 200 lines.
- [ ] AC22: over the pages koryph ships, every role's start without a plan is within 500
  lines and 32,768 bytes, the planner's with its index.
- [ ] AC23: once loading is built, the report holds the implementer's and the reviewer's
  lines and bytes with the longest guides koryph ships, three at most, composed in, and
  those figures fail nothing.
- [x] AC24: with a page lengthened so that a start passes a ceiling, the test fails, naming
  the role and the ceiling.

### Tools, sources and upkeep

- [ ] AC25: every tool a guide lists as a check (formatter, linter, fixer or type checker) has
  exactly one form of F9; a test runner it names only where a naming convention depends on it
  (F6) needs none. A formatter `koryph fmt` runs itself, as shfmt, is named as built in and has
  no entry.
- [ ] AC26: every `[[tool]]` entry a guide lists is one the settings accept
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
- [ ] AC30: koryph's dev shell provides staticcheck, its `koryph.toml` holds a staticcheck
  entry, and `koryph lint` passes on koryph's own code.
- [ ] AC31: each guide's page carries the Apache-2.0 header, cites and links each source, and
  holds no text copied or adapted from any source and no statement of a source's licence or of
  adaptation.
- [ ] AC33: the auditor's page holds the step of F23.
- [ ] AC34: the decision record exists and is in the decisions' index.

## Out of scope

- Guides shipped as skills, and any skill or source koryph would ship.
- Loading a guide because a file was detected, with no plan naming it, and a harness's own
  loader for guides: rules scoped to a path, or a skill the model chooses.
- Naming a project's own page in `guides:`.
- A guide for an SDK, a framework other than SvelteKit, or a cloud platform.
- A ceiling on the count of rules, and checking a project's own pages against the budget.
- Composing part of a page.
- Measuring whether a guide improves the code written.
- Running or shipping a published skill's tools, JetBrains' included, and a model context
  server for a language.
