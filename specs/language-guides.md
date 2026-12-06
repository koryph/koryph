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

Every statement is the owner's decision of 2026-12-06 on question 7 of the
[spike](../plans/0096-go-code-review-spike.md), the owner's requirements for a guide page
given with it, or the spike's research of published guidance, in
`../research_notes/Go code review spike/idiom_guidance.md`, beside the repository. What none
of them settles is under [Open questions](#open-questions), each default a proposal.

## Problem

An agent writes each language in the style most common in its training data, which is older
than the toolchain the project declares, and a general instruction does not change that:

| What the research read                                   | What it says                                                                                                                                              |
| -------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| The Go team, on `go fix` (<https://go.dev/blog/gofix>)   | Assistants write the style of their training data and refuse newer ways "even when directed to do so in general terms"; tools that rewrite and check work |
| The three harness vendors' guidance                      | Short, specific instructions are followed; long or vague ones are not                                                                                     |
| A study of agent context files (arXiv 2602.11988)        | They raise cost by over 20% and help mostly with non-standard practice                                                                                    |
| The published Go skills and instruction packs, each read | None fits as it is: scripts, tools granted to themselves, a network install, or rules against the language's own guides                                   |

koryph tells an implementer to write readable code and names no language's idiom, and nothing
loads a language's guidance only for the plans that touch that language.

## Actors

| Actor       | What they want from this feature                                                                      |
| ----------- | ----------------------------------------------------------------------------------------------------- |
| Owner       | To see which guides a plan loads before approving it, and to put the project's own in place           |
| Agent       | As planner: to name the guides a plan needs. As implementer and reviewer: to start with exactly those |
| Contributor | Linters and fixers for the project's languages, ready to copy into its settings                       |
| Maintainer  | To add a language by adding one file, and to keep each guide true to its sources                      |
| Publisher   | Secondary: a vendor that publishes skills for its SDK; koryph asks nothing of it                      |

```mermaid
flowchart LR
  G["guide pages koryph ships:<br/>.koryph/docs/guides/name.md,<br/>each with the file patterns it covers"] -->|planner reads them by path| P["plan: guides: [go, bash],<br/>from the guides matching files:"]
  P -->|owner reads the line,<br/>edits it or approves| A[approved plan]
  A -->|koryph role implementer or reviewer| C["the role's start: shared rules,<br/>then exactly the plan's guides"]
  X["[instructions].replace:<br/>the project's page for a guide"] -.-> C
  G -->|"[[tool]] entries, copied by a plan"| T["koryph.toml: linters and fixers"]
  T -->|koryph lint in verify:| V[a failing check gates]
  C --> R[review: idiom beyond the linters<br/>is a finding, not a gate]
  S[SDK guidance: a vendor's skill<br/>from an authorised source] -->|skills spec| H[the harness loads it]
```

## Use cases

### UC1 Plan work with the guides its files need

- **Actor:** agent in the planner role; the owner at approval.
- **Goal:** the plan names exactly the guides its files call for, and the owner saw them.
- **Preconditions:** a spec to plan ([engine](engine.md) UC4).
- **Criteria:** AC5, AC6, AC13.
- **Main flow:**
  1. The planner reads each page under `.koryph/docs/guides/`, by its path, for the file
     patterns it covers.
  2. It writes `guides:` in the plan with the name of each guide whose patterns match the
     plan's `files:`.
  3. The owner reads the line with the rest of the plan and approves.
- **Extensions:**
  - 2a. No guide matches: the plan has no `guides:` and none loads.
  - 2b. The work uses a language or SDK that no guide, `[instructions]` page or `[[tool]]`
    entry covers: the planner says so and plans the project's page or the tool as its own
    plan.
  - 3a. The owner wants another set: they edit the line, as any change of a plan's scope is
    made, and approve ([plans](../assets/docs/plans.md)).
  - 3b. The line names a guide that is not installed: UC6.

### UC2 Implement and review with exactly the plan's guides

- **Actor:** agent in the implementer or reviewer role.
- **Goal:** the session starts with the guides the plan names and no other, writes the
  language's idiom for the declared toolchain, and the review holds it to that.
- **Preconditions:** an approved plan (UC1).
- **Criteria:** AC1, AC5 to AC7.
- **Main flow:**
  1. `koryph role implementer <plan>` composes the shared rules, then each guide the plan
     names, then the rest ([engine](engine.md) F10, F25).
  2. The implementer reads the toolchain version the project declares, writes each pattern
     that version allows, and runs the fixers and checks the guides name.
  3. `koryph role reviewer <plan>` starts with the same guides. The reviewer reports code
     that departs from them, beyond what the linters check, under the Understandable
     expectation.
- **Extensions:**
  - 1a. The plan names a guide that is not installed: refused, and no harness starts.
  - 1b. A guide is replaced (UC4): the project's page stands in its place.
  - 1c. Any other role, and a role started without a plan: no guide is composed.
  - 2a. A pattern needs a newer toolchain than the project declares: it is not used.
  - 2b. Older code that no step names is left alone.
  - 3a. A finding of idiom is recorded and is not gating; a failing linter is a failing
    `verify:` command, which is ([review](../assets/docs/review.md#verdict)).

### UC3 Gate idiom with the language's own tools

- **Actor:** contributor or owner.
- **Goal:** the project's formatter, linter and fixer for a language run in `koryph lint` and
  `koryph fmt`.
- **Preconditions:** the project provides each tool in its dev shell
  ([engine](engine.md) F24).
- **Criteria:** AC9, AC11.
- **Main flow:**
  1. A plan copies the `[[tool]]` entries the guide lists into `koryph.toml`; an approver's
     key approves it ([engine](engine.md) F15).
  2. `koryph lint` in a plan's `verify:` runs each check, and a finding fails it.
- **Extensions:**
  - 1a. A tool's check does not fail on a finding, or that is not measured: the guide lists
    the tool as a fix to run, not as a check (F9).
  - 2a. A tool is not on `PATH`: refused, naming it ([engine](engine.md) UC14 2b).

### UC4 Replace a guide or add the project's own

- **Actor:** owner, through a plan.
- **Goal:** the project's own page governs a language in place of koryph's, or beside the
  guides for a language or SDK koryph has no guide for.
- **Preconditions:** [engine](engine.md) F25.
- **Criteria:** AC7.
- **Main flow:**
  1. `[instructions.replace]` names the guide's installed page and the project's page.
  2. Every role that would get the guide gets the project's page in its place.
- **Extensions:**
  - A language or SDK koryph has no guide for: the project's page in `all` or a role's list
    ([engine](engine.md) F25), which every plan's session then starts with.
  - A guide the project does not want for one plan: the owner takes it off that plan's
    `guides:` (UC1 3a).

### UC5 Take an SDK's guidance from its vendor

- **Actor:** owner.
- **Goal:** agents write an SDK as its vendor advises, from a skill the owner read.
- **Preconditions:** [skills](skills.md) UC1.
- **Criteria:** AC10.
- **Main flow:**
  1. The owner authorises the vendor's source and the skill is fetched, read and approved
     ([skills](skills.md) UC1, UC2).
- **Extensions:**
  - The skill bundles scripts or declares tools, as many vendors' do: it needs a
    `[[skill.allow]]` exception ([skills](skills.md) F11).
  - A guide names an official skill as one to consider, as the Svelte guide does: that
    authorises nothing and adds no source.
  - No vendor skill exists: the project's own page (UC4).

### UC6 Check the guides

- **Actor:** anyone working in the clone.
- **Goal:** to know that every guide a plan names exists, and which guide a plan may lack.
- **Preconditions:** none.
- **Criteria:** AC6, AC8.
- **Main flow:**
  1. `koryph doctor` fails, naming the plan and the guide, when a plan names a guide that is
     not installed.
  2. It may print a hint, which fails nothing and loads nothing, for a guide whose patterns
     match files it sees and that no plan names.
- **Extensions:**
  - 1a. The guide is replaced by a project page: the line says so
    ([engine](engine.md) AC28).

### UC7 Add or update a guide in koryph

- **Actor:** maintainer, through a plan.
- **Goal:** a new language's guide ships, or a guide follows its language's new release.
- **Preconditions:** each source the page cites was read for that plan.
- **Criteria:** AC2 to AC4, AC12.
- **Main flow:**
  1. The plan adds or edits one file, `assets/docs/guides/<name>.md`.
  2. The one test of all guides passes (F4).
  3. A release installs it as `.koryph/docs/guides/<name>.md`.
- **Extensions:**
  - 1a. A source's licence does not allow adapting it, or none is found: the page links to it
    and copies nothing.
  - 1b. A source the research did not read (PEP 257, PEP 484, every TypeScript source): the
    plan reads it before the page cites it.

## Functional requirements

### The rule

- **F1 The general rule** (UC2; AC1). The shared rules gain one rule, which names no
  language:

  > Write each language the way its own maintainers do: follow its authoritative style guide,
  > its standard formatter, linters and fixers, and the guide pages the plan names, with the
  > project's own pages winning where they differ. Read the toolchain version the project
  > declares and use the idioms that version allows, not older ones. In code a step changes,
  > prefer the idiom to an older pattern nearby; leave code no step names alone. A language
  > or SDK the project uses with no guide page or linter is a gap to report under
  > `Proposed, not built`.

- **F2 The roles' steps** (UC1, UC2; AC1, AC13). The implementer's step on readable code
  gains: prefer the language's idiom to a habit from another language, and run the fixers and
  checks the plan's guides name before reporting. The planner's page gains a step: read the
  guides by their installed path, write `guides:` from those whose patterns match the plan's
  `files:`, and for a language or SDK nothing covers, say so and plan the project's page or
  the tool as its own plan.

- **F3 The review** (UC2; AC1). The Understandable row of the review's expectations gains:
  the code follows its language's idiom as the plan's guide pages state it, beyond what its
  linters already check. The reviewer's page does not change, and idiom is none of the gating
  kinds.

### A guide page

- **F4 One file is one guide** (UC7; AC2, AC4). A guide is `assets/docs/guides/<name>.md`,
  embedded with the other docs and installed as `.koryph/docs/guides/<name>.md`; its name is
  its file's. A language is added by adding its file: no list, table or code names the
  guides or maps a language to one. One test covers every guide: its front matter parses and
  declares at least one pattern, and each relative link resolves inside the embedded files.

- **F5 The patterns it covers** (UC1, UC6; AC2). Each guide declares, in its own front
  matter, the file patterns it covers. The planner and doctor's hint read them; composition
  drops the front matter as it does a role page's.

- **F6 Concrete and checkable** (UC2; AC3). A guide is a list of exact preferred patterns,
  each with a short before and after, and never an instruction such as "use modern idioms".
  For Go, for example: `any` over `interface{}`, `for i := range n`, the built-in `min` and
  `max`, `slices`, `maps`, `cmp` and `strings.Cut`, `%w` with `errors.Is` and `errors.As`,
  and the standard library before a third-party package. It holds what a model gets wrong by
  default and what its language's guides disagree on; what a linter says is left to the
  linter.

- **F7 Anchored to a version** (UC2; AC3). Each pattern names the toolchain version it needs.
  The guide says where its language's project declares the version (`go.mod`'s `go` line,
  `rust-version`, `requires-python`, `engines`), and the agent uses what that version allows.
  The page states the toolchain versions it was written for.

- **F8 Sources and licences** (UC7; AC3, AC12). A guide cites each authoritative reference by
  URL with its licence, in the order they win where they differ, and the project's own page
  wins over all. Text is adapted only where the licence allows, with the source, its licence
  and the fact of adaptation stated on the page; any other source is linked and never
  copied. A guide links one level deep and restates no guide it links.

- **F9 Fixers and checks** (UC2, UC3; AC9). Running the language's fixer and linter after the
  code is written is the most reliable step, so each guide lists its formatter, linter and
  fixer as `[[tool]]` entries ready to copy ([engine](engine.md) F24). A check that cannot
  fail on a finding, or is not measured to, is listed as a fix and not as a check. Each
  command runs from the project's dev shell, never through `npx`.

- **F10 Short** (UC2; AC3). A guide is about 100 lines. It has these parts: authority and
  precedence, version, the patterns (structure, errors, names, comments, output, tests),
  checks, for reviewers (what no linter sees), sources.

- **F11 The first guides** (UC7; AC3, AC12). Seven:

  | Guide        | Adapted, with attribution                                                                                                                                                                              | Linked or named only                                                                                                                 | Tools it lists                                                                                         |
  | ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ |
  | `bash`       | Google's Shell Style Guide (CC BY 3.0)                                                                                                                                                                 | ShellCheck's findings (a GPL-3.0 tool: run, never copied)                                                                            | shfmt (built in), shellcheck                                                                           |
  | `go`         | go.dev: Effective Go, Code Review Comments, module layout, the errors and `slog` posts, table tests (CC BY 4.0); Google's Go Style Guide (CC BY 3.0); Uber's guide where those are silent (Apache-2.0) | JetBrains' `go-modern-guidelines`, read and cited for patterns by version; koryph neither ships nor runs it                          | gofmt, `go vet`, staticcheck; `go fix ./...` as the fix, `go fix -diff ./...` as a check once measured |
  | `rust`       | The Rust API Guidelines and the Rust Style Guide (MIT or Apache-2.0)                                                                                                                                   | Microsoft's Pragmatic Rust Guidelines (MIT; too long to load)                                                                        | rustfmt (`cargo fmt --check`), clippy (`cargo clippy -- -D warnings`)                                  |
  | `python`     | PEP 8 (public domain); Google's Python Style Guide (CC BY 3.0)                                                                                                                                         | PEP 257 and PEP 484, once read                                                                                                       | `ruff format`, `ruff check`, the project's type checker                                                |
  | `javascript` | None                                                                                                                                                                                                   | MDN's JavaScript code style (share-alike); ESLint's recommended rules. Google's guide is no longer updated                           | The project's ESLint, and Prettier or its equivalent                                                   |
  | `typescript` | To be read ([open questions](#open-questions))                                                                                                                                                         | To be read                                                                                                                           | As `javascript`, and `tsc --noEmit`                                                                    |
  | `svelte`     | None                                                                                                                                                                                                   | Svelte's and SvelteKit's docs for models (no licence found); Svelte's official best-practices skill (MIT), named as one to authorise | svelte-check, eslint-plugin-svelte, prettier-plugin-svelte                                             |

  The Go guide's order of authority: gofmt's output, then Code Review Comments and Google's
  guide, then Effective Go, then Uber's only where those are silent. The Svelte guide covers
  SvelteKit: its load functions, form actions and `$app` modules.

### Loading

- **F12 `guides:` in a plan** (UC1; AC5, AC13). A plan's front matter may hold `guides:`, a
  list of guide names. The planner fills it from the guides whose patterns match the plan's
  `files:`. It is part of the plan the owner reads and approves, and changes as a plan's
  scope does.
- **F13 Exactly the plan's guides** (UC2; AC5, AC6). `koryph role` and `koryph brief`, for
  the implementer or the reviewer with a plan, compose each guide the plan names once, in
  the order listed, after the shared rules. No other guide is composed, and no other role
  gets one. A name with no installed guide is refused, and no harness starts.
- **F14 The planner reads by path** (UC1; AC13). No guide is composed into the planner's
  start: it reads the installed pages itself.
- **F15 Doctor** (UC6; AC6, AC8). `koryph doctor` fails, naming the plan and the guide, for a
  guide a plan names that is not installed. It may hint a guide from the files it sees; a
  hint fails nothing and loads nothing.
- **F16 Replace or add** (UC4; AC7). `[instructions.replace]` takes a guide's installed
  page as it takes any installed page. A project's page for a language or SDK without a
  guide is an `[instructions]` page ([engine](engine.md) F25).

### SDKs and linters

- **F17 SDK guidance is the vendor's** (UC5; AC10). koryph ships no guide for an SDK. A
  project takes a vendor's skill from a source it authorises under [skills](skills.md), or
  writes its own page. A guide may name an official skill; that is prose, and never a source
  or a default.
- **F18 Linters gate, judgment advises** (UC2, UC3; AC9). What a linter enforces gates as a
  failing `verify:` command. Idiom no linter sees is a reviewer's finding, recorded and not
  gating. Formatting stays `koryph fmt`'s.
- **F19 koryph's own checks** (UC3; AC11). koryph's repository takes the Go guide's tools for
  its own code: staticcheck joins `golines` and `go vet` in its `koryph.toml`, and `go fix`
  as F9 lists it.

## Non-functional requirements

Beyond those inherited. Each is a target.

| Id  | Category   | Requirement                                                                          | Observed by                    | Gate |
| --- | ---------- | ------------------------------------------------------------------------------------ | ------------------------------ | ---- |
| N1  | Efficiency | A guide's length: about 100 lines; estimated 1,500 to 2,500 tokens in a role's start | the review of the guide's plan | no   |
| N2  | Efficiency | Guides in the start of a role whose plan names none: 0                               | the test of AC5                | no   |
| N3  | Security   | Skills and sources koryph ships: 0, as [skills](skills.md) N2                        | [skills](skills.md) AC14       | no   |
| N4  | Compliance | Text copied from a source whose licence does not allow it: 0                         | the review of the guide's plan | no   |

## What changes elsewhere

- [skills](skills.md) AC14 stands, with F4, F24 and N2: a guide is an instruction page,
  composed as a role's page is, and no skill; the embedded files hold no skill and no source.
  One sentence of its Problem changes: "koryph is agnostic of every language, SDK and
  platform and ships no skill" becomes "koryph's engine names no language, SDK or platform;
  it ships guide pages, which a plan names, and no skill".
- [engine](engine.md) F10: the order of composition gains the plan's guides, after the
  shared rules, for the implementer and the reviewer started with a plan (F13).
- [engine](engine.md) F25: `replace` also takes a guide's installed page (F16).
- [engine](engine.md) UC9 and UC10 1d: doctor gains F15, and a plan that names a guide not
  installed starts no harness.
- The shared rules, the implementer's and the planner's pages and the review's expectations:
  F1 to F3. The plan format gains `guides:` ([plans](../assets/docs/plans.md)).
- A decision record: koryph ships language guides as instruction pages, loaded by plan, and
  still no skill.
- [project](project.md) P1 stands: a language is no project, and the engine's code maps none
  to a guide.
- The size rule a plan's estimate follows is [Go structure](go-structure.md) F27.

## Order of building

Each is one plan. Guides are docs, so they add no product lines.

1. **The rule** (docs only): F1 to F3 and the sentence of [skills](skills.md).
2. **Loading, with the Go guide** (about 60 product lines, the spike's estimate for an earlier
   form of the key; the planner argues it again): `guides:` in a plan, composition, doctor's
   check and hint, the one test of all guides, the decision record (F4, F5, F12 to F16) and
   `go` as the model for the others (F6 to F11).
3. **koryph's own checks** (no product lines but the fixes its findings need, to be
   measured): F19, built when no move of [Go structure](go-structure.md) is open.
4. **The other six guides** (docs only), one plan each, in any order: `bash`, `rust`,
   `python`, `javascript`, `typescript`, `svelte`. Each plan reads its sources first. They
   share no file and may be built together.

## Acceptance criteria

- [ ] AC1: the shared rules hold the rule of F1 and name no language in it; the implementer's
  and the planner's pages hold the steps of F2; the review's Understandable row holds the
  phrase of F3; the reviewer's page is unchanged.
- [ ] AC2: one test, over every embedded page under `docs/guides/`, passes: the front matter
  parses and declares at least one pattern, and each relative link resolves inside the
  embedded files.
- [ ] AC3: each of the seven guides holds: its patterns, each with a
  before, an after and the toolchain version it needs; where the project declares that
  version; its references by URL with their licences, in order of authority; its tools as
  `[[tool]]` entries; and no sentence that asks for modern idioms without naming a pattern.
- [ ] AC4: with one page added under the embedded `docs/guides/` and no other change, a plan
  that names it gets it composed and `koryph doctor` accepts it; no Go file and no list
  names a guide.
- [ ] AC5: for a plan with `guides: [go, bash]`, `koryph brief implementer <plan>` and
  `koryph brief reviewer <plan>` each hold the two guides once, in that order, after the
  shared rules, without front matter; for a plan without the line they hold none; the
  planner's, the designer's, the supervisor's and the auditor's hold none.
- [ ] AC6: for a plan that names a guide that is not installed, `koryph role` and
  `koryph brief` refuse and start nothing, and `koryph doctor` fails, naming the plan and the
  guide.
- [ ] AC7: with `[instructions.replace]` naming a guide's installed page, the project's page
  stands in its place in the role's start, and `koryph doctor` lists the replacement.
- [ ] AC8: a hint of `koryph doctor` leaves its verdict, its exit status and every role's
  start as they are without it.
- [ ] AC9: every `[[tool]]` entry a guide lists is one the settings accept
  ([engine](engine.md) F24); no guide lists as a check a command that is not measured to fail
  on a finding.
- [ ] AC10: the embedded files hold no skill and no source ([skills](skills.md) AC14), and
  [skills](skills.md)' Problem holds the changed sentence.
- [ ] AC11: koryph's `koryph.toml` holds a staticcheck entry, and `koryph lint` passes on
  koryph's own code.
- [ ] AC12: each guide's page states, for every source it adapts, the source, its licence and
  that it was adapted; no guide holds text from MDN, from Svelte's docs or from a GPL tool.
- [ ] AC13: the plan format documents `guides:`, and the planner's page tells it to read the
  guides by their installed path.

## Open questions

Each default is a proposal the owner has not confirmed.

- **The front-matter key.** What is the key for a guide's patterns, and its glob grammar?
  Suggested default: `covers:`, a list in the grammar of a plan's `files:`, such as
  `covers: ["*.go", "go.mod", "go.work"]`.
- **TypeScript's sources.** The research read none: it folded TypeScript into the JavaScript
  guide. Suggested default: the guide's plan reads Google's TypeScript Style Guide, the
  TypeScript handbook and typescript-eslint's recommended rules, records each licence, and
  adapts only what a licence allows.
- **A role started without a plan.** A worker under [Orca](orca.md) is started with no plan
  and handed its task later, so no guide is composed. Suggested default: the implementer's
  and the reviewer's pages tell them to read the guides their plan names, by installed path,
  when they were not composed in.
- **What doctor checks and hints.** Which plans does the check read, and what does the hint
  compare? Suggested default: plans not yet done; the hint is one `info` line for a plan not
  yet done whose `files:` match tracked files a guide covers and whose `guides:` does not
  name it.
- **A project's own guide by plan.** May `guides:` name a project's page, so that it too
  loads only where needed? Suggested default: not at first; a project's page loads through
  `[instructions]` for every plan, until a project has enough of them to need it.
- **A fixer with no failing check.** A `[[tool]]` entry needs a check. Where does a guide
  list a fixer whose check is not measured, such as `go fix`? Suggested default: as a command
  under its checks that the implementer runs, and as a `[[tool]]` entry with `write` once its
  check is measured to fail on a finding.
- **Where the version is named.** Does the shared rule itself name `go.mod`, `rust-version`,
  `requires-python` and `engines`, or does each guide? Suggested default: each guide, so the
  shared rule names no language (F1, F7).
- **Keeping a guide current.** Who notices that a guide is behind its language? Suggested
  default: the release audit reads each guide's sources again and compares its stated
  toolchain versions with the current releases; a language release that adds idioms is a
  plan that edits one guide.
- **Gates.** Should any target of this spec gate a merge or a release? Suggested default:
  none.

## Out of scope

- Guides shipped as skills, and any skill or source koryph would ship.
- Loading a guide because a file was detected, with no plan naming it.
- A guide for an SDK, a framework other than SvelteKit, or a cloud platform.
- Measuring whether a guide improves the code written.
- Running or shipping a published skill's tools, JetBrains' included, and a model context
  server for a language.
- Judging a source's licence beyond what the guide's plan records.
