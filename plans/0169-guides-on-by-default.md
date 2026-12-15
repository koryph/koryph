---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - specs/language-guides.md
  - specs/skills.md
verify:
  - make lint
  - test "$(mdformat --wrap no --number - <specs/language-guides.md | git hash-object --stdin)" = 8c7cda92ac299f3190ec6df66c9668e57ed6d4d3
  - test "$(mdformat --wrap no --number - <specs/skills.md | git hash-object --stdin)" = 671475352c6c04070a9ee8f764e6c34d413f9526
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0169: guides on by default, chosen by a plan's files, and turned off by the project

The owner decided on 2026-12-15: "Whether a project uses a guide for a particular
language/sdk should be optional; however, all guides should be enabled by default if a
project is using a supported language/sdk." The design chosen:

1. **Per plan, automatic.** koryph adds every enabled guide whose `covers:` patterns match the
   plan's `files:`. The planner no longer picks guides, and guides stop counting toward the
   three-name cap, which then holds skills only.

2. **Off for the project.** A project turns a guide off in its committed `koryph.toml`, such as:

   ```toml
   [guides]
   off = ["svelte"]
   ```

It replaces the spec's selection by the planner: today `specs/language-guides.md` has the
planner write `guides:` in each plan, judged from its `files:` and steps (F12), caps guides and
skills at three together (F12, F13, F16, F18), and has doctor print an `info` line for a guide a
plan may lack (F16). Nothing of loading is built yet (row 4b of the spec's order of building),
so no code, setting or shipped page changes here; two shipped sentences that say "the plan
names" are rewritten by row 4b (step 8, step 22). This plan writes the decision into the spec,
and the one sentence of `specs/skills.md` the spec owns. It is docs only.

```mermaid
flowchart LR
  D[owner's decision,<br/>2026-12-15] --> P[0169: the spec takes it]
  Q[Owner answers:<br/>the open questions] --> P
  P --> L[row 4b, loading,<br/>planned against it]
  P -.->|unchanged| G[guide plans 0136, 0137,<br/>0140, 0141: own files only]
```

The table is `[guides]`, its key `off`: `koryph.toml` holds no such table today, and
`loadConfig` in `internal/engine/config.go` refuses every key its `config` struct does not
declare, so row 4b adds the field (`Guides struct { Off []string }`) when it builds F24. Like
every setting in `koryph.toml`, it is read on the main branch and changed only through a plan
that an approver's key approves ([engine](../specs/engine.md) F15).

## Owner answers

The decision left these open. The owner answered on 2026-12-15: questions 1, 2 and 4 as
recommended, and every other recommendation accepted. The steps write those answers.

01. **How a guide's `covers:` match a plan's `files:`.** Both are globs, `*` matching across
    directories; the spec has no rule for matching one glob against another.
    **Recommended:** a guide matches when one of its patterns matches a `files:` entry read as
    a path (`web/*.svelte` against `*.svelte`), or a file tracked on the main branch that an
    entry matches (`web/*` and a tracked `web/a.svelte`). Two known limits follow, both in F12:
    a new file under a broad entry is not seen until one is tracked, so the planner writes the
    entry with its extension (F2); and a merge between the implementer's and the reviewer's
    start can change the match. Rejected: tracked files only (misses every file a plan
    creates); any overlap of the two globs (`site/*` would load every guide). Steps 3, 8, 10,
    20 (AC40).
02. **How many matched guides a start may hold.** With no cap, a plan touching Go, Bash,
    TypeScript and Svelte files starts with four guides, about 400 lines, plus up to three
    skills, where the length report found a fourth page loses most of the gain. F18's ceilings
    already leave a plan's guides on top and uncounted.
    **Recommended:** no cap and no refusal: guides stay outside the three and the ceilings;
    F19's report shows the implementer's and the reviewer's start with every guide koryph
    ships, with no ceiling; a plan stays inside one component, which keeps the count low
    ([plans](../assets/docs/plans.md#sizing-plans-for-parallel-work)). Alternative: a doctor
    `info` line for a plan whose guides and skills come to more than three. Steps 10, 16, 20
    (AC23).
03. **Doctor's `info` line for a guide a plan may lack.** Moot: a plan can no longer lack an
    enabled guide. **Recommended:** remove it and AC18; the owner sees a plan's guides before
    approving in `koryph brief implementer <plan>`, which reads any plan on main. Alternative:
    one `info` line per plan not done, naming the guides it loads. Steps 3, 6, 9, 14, 20.
04. **A guide off for one plan only.** The decision names only the project-wide switch.
    **Recommended:** none; no plan turns a guide on or off for itself alone. Steps 5, 7, 10, 21.
05. **The order of several matched guides in a start.** F13 said "in the order listed".
    **Recommended:** by name, so every start of a plan composes the same text. Step 11 (AC9
    then expects `bash` before `go`).
06. **The planner's index.** The planner no longer picks guides.
    **Recommended:** keep it, with a stated purpose: the planner sees which guides its `files:`
    load, writes entries that match new files, and reports a language no guide covers (F2). A
    guide turned off stays in the index, marked `off`. Alternative: drop the index, which
    changes F14, AC7, AC14, AC22 and the planner's start. Steps 8, 12, 20 (AC14, AC38).
07. **A role started without a plan (F15).** It has no composed guide.
    **Recommended:** its page tells it to read the plan's guides by both match cases of F12,
    less those `off` names in `koryph.toml` as the main branch holds it (F24); a new known limit
    says the agent then makes the match. Step 13.
08. **An unknown name in `[guides] off`.** Decided: doctor fails. **Recommended:** doctor only;
    `koryph role` and `koryph brief` do not refuse, since a misspelt name only leaves a guide on.
    Step 14 (AC39).
09. **`off` beside `[instructions.replace]` and a project page that reads a guide first.**
    **Recommended:** `off` governs only what a plan adds: the project's replacement of an off
    guide loads for no plan either (F17's "wherever the guide would be"), and a guide a
    project's own page reads first is still composed. Steps 7, 15 and 20 (AC38).
10. **A language whose guide is off, under F1's gap rule.** **Recommended:** the project's
    choice, not a gap to report. Step 15.
11. **The two shipped sentences that say "the plan names".** The shared rules' F1 text ("the
    guide pages the plan names") and the skills spec's Problem ("which a plan names") become
    untrue. **Recommended:** F1 says "the plan loads", AC1 is unchecked and moves to row 4b,
    which edits the shared rules; this plan edits the skills sentence, so `specs/skills.md`
    joins `files:`. Steps 8, 19, 20, 22.
12. **Bookkeeping.** **Recommended:** `issue: none`, as plan 0168; the preamble records the
    decision with the other 2026-12-15 ones (step 1); the new items take the next free ids,
    UC9, F24 and AC38 to AC40, and F24 sits after F17 under Loading.

## Steps

Each step quotes the old text and what it becomes, as `mdformat --wrap no` prints the spec at
`dd2127c`, each paragraph on one line; the implementer edits the wrapped file to the same
words. Each old text occurs exactly once. New table rows are given unpadded, and the last step
pads them. Nothing else in either file changes.

01. **Preamble.**

    ```text
    the order of authority and the parked Python and JavaScript guides), or a finding
    ```

    becomes:

    ```text
    the order of authority, the parked Python and JavaScript guides, and every guide on by default unless the project turns it off), or a finding
    ```

02. **Actors and the first diagram.**

    ```text
    | Owner       | To see which guides a plan loads before approving it, and to put the project's own in place           |
    ```

    becomes:

    ```text
    | Owner | To have every guide for the project's languages load unless the project turns it off, to see which guides a plan loads before approving it, and to put the project's own in place |
    ```

    ```text
    | Agent       | As planner: to name the guides a plan needs. As implementer and reviewer: to start with exactly those |
    ```

    becomes:

    ```text
    | Agent | As planner: to write the files a plan's guides follow from, and name the skills it needs. As implementer and reviewer: to start with exactly those guides and skills |
    ```

    ```text
      I --> P["plan: guides: [go, bash], the guides that cover<br/>the paths the work changes or creates;<br/>skills: the installed skills the work needs;<br/>three names at most"]
      P -->|owner reads the line,<br/>edits it or approves| A[approved plan]
      A -->|koryph role implementer or reviewer,<br/>with the plan| C["the role's start: shared rules,<br/>then exactly the plan's guides;<br/>a line to invoke each of its skills"]
      A -.->|a role started without a plan reads the<br/>named guides by path, invokes the skills| W[Orca worker,<br/>Claude Code sub-agent]
    ```

    becomes:

    ```text
      I --> P["plan: files:, the paths the work changes or creates;<br/>skills: the installed skills the work needs,<br/>three at most"]
      P -->|owner reads the lines,<br/>edits them or approves| A[approved plan]
      A -->|koryph role implementer or reviewer,<br/>with the plan| C["the role's start: shared rules,<br/>then every guide on whose covers:<br/>match the plan's files;<br/>a line to invoke each of its skills"]
      A -.->|a role started without a plan reads the<br/>matching guides by path, invokes the skills| W[Orca worker,<br/>Claude Code sub-agent]
      O["koryph.toml, [guides] off:<br/>the guides the project does not use"] -.->|never loaded for a plan| C
    ```

03. **UC1.**

    ```text
    - **Goal:** the plan names exactly the guides its files call for and the skills its work needs, and the owner saw them.
    ```

    becomes:

    ```text
    - **Goal:** the plan's `files:` load the guides for the paths the work changes or creates, the plan names the skills its work needs, and the owner saw both.
    ```

    ```text
    - **Criteria:** AC12 to AC14, AC19, AC35.
    ```

    becomes:

    ```text
    - **Criteria:** AC12 to AC14, AC19, AC35, AC40.
    ```

    ```text
      2. It writes `guides:` in the plan with the guides that cover the paths the work changes or creates, and `skills:` with the installed skills the work needs (F12).
      3. The owner reads the two lines with the rest of the plan and approves.
    ```

    becomes:

    ```text
      2. It writes `files:` so that each path the work changes or creates matches the guide that covers it, and `skills:` with the installed skills the work needs (F12).
      3. The owner reads `files:` and `skills:` with the rest of the plan, and the guides they load in `koryph brief implementer <plan>`, and approves.
    ```

    ```text
      - 2a. No guide matches: the plan has no `guides:` and none loads.
      - 2b. Guides and skills together come to more than three: F12.
    ```

    becomes:

    ```text
      - 2a. No guide matches: none loads.
      - 2b. More than three skills: F12.
      - 2d. A guide the files match is off: it does not load (F24).
    ```

    ```text
      - 3a. The owner wants another set: they edit the lines, as any change of a plan's scope is made, and approve ([plans](../assets/docs/plans.md)).
      - 3b. A line names a guide or a skill that is not installed, or the two name more than three: UC6.
    ```

    becomes:

    ```text
      - 3a. The owner wants another set: they edit `files:` or `skills:`, as any change of a plan's scope is made, and approve ([plans](../assets/docs/plans.md)). A guide the project does not want at all: UC9.
      - 3b. `skills:` names a skill that is not installed, or more than three: UC6.
    ```

04. **UC2.**

    ```text
    - **Goal:** the session starts with the guides the plan names and no other,
    ```

    becomes:

    ```text
    - **Goal:** the session starts with the plan's guides (F12) and no other,
    ```

    ```text
    - **Criteria:** AC1 to AC3, AC9 to AC12, AC15, AC37.
    ```

    becomes:

    ```text
    - **Criteria:** AC1 to AC3, AC9 to AC12, AC15, AC37, AC38, AC40, AC41.
    ```

    ```text
    composes the role's start with the plan's guides and a line for each of its skills (F13).
    ```

    becomes:

    ```text
    composes the role's start with the plan's guides (F12) and a line for each of its skills (F13).
    ```

    ```text
      - 1a. The plan names a guide or a skill that is not installed, or more than three: F13.
    ```

    becomes:

    ```text
      - 1a. The plan names a skill that is not installed, or more than three: F13.
    ```

    ```text
      - 1f. The project's page for the role reads a guide first: F17.
    ```

    becomes:

    ```text
      - 1f. The project's page for the role reads a guide first: F17.
      - 1g. A guide the plan's files match is off: the plan's files do not add it, and only a project page that reads it first composes it (F24).
    ```

05. **UC4.**

    ```text
      - A guide the project does not want for one plan: the owner takes it off that plan's `guides:` (UC1 3a).
    ```

    becomes:

    ```text
      - A guide the project does not want: UC9.
    ```

06. **UC6.**

    ```text
    - **Goal:** to know that every guide a plan names exists, and which guide a plan may lack.
    ```

    becomes:

    ```text
    - **Goal:** to know that every skill a plan names exists, and that every guide the project turns off is installed.
    ```

    ```text
    - **Criteria:** AC13, AC16, AC18, AC36.
    ```

    becomes:

    ```text
    - **Criteria:** AC13, AC16, AC36, AC39.
    ```

    ```text
      1. `koryph doctor` reads the plans not yet done and fails for a guide or a skill one names that is not installed (F16).
      2. It prints an `info` line for a plan that may lack a guide (F16).
    - **Extensions:**
      - 1a. A plan names more than three: F16.
      - 1b. The guide is replaced by a project page: the line says so ([engine](engine.md) AC28).
    ```

    becomes:

    ```text
      1. `koryph doctor` reads the plans not yet done and fails for a skill one names that is not installed (F16).
      2. It fails for a name in `[guides] off` that is no installed guide (F16).
    - **Extensions:**
      - 1a. A plan names more than three skills: F16.
      - 2a. A guide is replaced by a project page: doctor lists the replacement ([engine](engine.md) AC28).
    ```

07. **UC9, new, after UC8.**

    ```text
      - 3b. A page is composed twice in one start: the report names it (F19).

    ```

    becomes:

    ```text
      - 3b. A page is composed twice in one start: the report names it (F19).

    ### UC9 Turn a guide off

    - **Actor:** owner, through a plan.
    - **Goal:** a plan's files add no guide the project does not use to a start.
    - **Preconditions:** none.
    - **Criteria:** AC36, AC38, AC39.
    - **Main flow:**
      1. A plan adds the guide's name to `off` in the `[guides]` table of `koryph.toml`; an approver's key approves it ([engine](engine.md) F15).
      2. Once it merges, no plan's files add the guide to a start (F24); a project page that reads it first still composes it (F17).
    - **Extensions:**
      - 1a. The name is no installed guide: doctor fails (F16).
      - The project wants a guide off for one plan only: no plan turns a guide on or off for itself alone (F12).

    ```

08. **F1 and F2.**

    ```text
    linters and fixers, and the guide pages the plan names, with the project's own pages winning
    ```

    becomes:

    ```text
    linters and fixers, and the guide pages the plan loads, with the project's own pages winning
    ```

    ```text
    The planner's page gains a step: write `guides:` from the index and `skills:` from the project's installed skills, three names at most together (F12, F14), and for a language or SDK nothing covers, say so and plan the project's page or the tool as its own plan.
    ```

    becomes:

    ```text
    The planner's page gains a step: write `files:` so that each path the work creates matches the guide that covers it, as the index shows (F12, F14), and `skills:` from the project's installed skills, three at most; for a language or SDK nothing covers, say so and plan the project's page or the tool as its own plan.
    ```

09. **F5.**

    ```text
      The index and doctor's `info` line read them; composition drops the front matter as it does a role page's.
    ```

    becomes:

    ```text
      The index and the match of F12 read them; composition drops the front matter as it does a role page's.
    ```

10. **F12.**

    ```text
    - **F12 `guides:` and `skills:` in a plan** (UC1, UC5; AC9, AC11, AC12, AC19). A plan's front matter may hold two lists, which together hold at most three names:

      - `guides:`, guide names. The planner names a guide when a path the work will change or create matches one of the guide's `covers:` patterns. It judges that from the plan's `files:` and steps: both lists are globs, and koryph matches nothing at planning;
      - `skills:`, the names of the installed skills the work needs, each a folder `.agents/skills/<name>/` of the project ([skills](skills.md) F1).

      Both are part of the plan the owner reads and approves, and change as a plan's scope does.

      - Where more are wanted than the three allow, the plan names three at most: which, or a narrower plan, is the planner's to argue and the owner's to approve.
      - A project's own page is not named in `guides:`; it loads as F17 says.
      - Why three: one to three pages chosen for the task gave the whole gain, and a fourth lost most of it (length report).
    ```

    becomes:

    ```text
    - **F12 A plan's guides and `skills:`** (UC1, UC5, UC9; AC9, AC11, AC12, AC19, AC40, AC41). A plan's guides follow from its `files:`, and its front matter may hold `skills:`:

      - the plan's guides are every installed guide that is on (F24) and has a `covers:` pattern that matches one of the plan's `files:` entries read as a path, or a file tracked on the main branch that an entry matches. koryph matches them each time the implementer or the reviewer is started with the plan. The planner names no guide, a plan has no `guides:`, and no plan turns a guide on or off for itself alone;
      - `skills:`, at most three names of the installed skills the work needs, each a folder `.agents/skills/<name>/` of the project ([skills](skills.md) F1).

      Both lists are part of the plan the owner reads and approves, and change as a plan's scope does.

      - Where more skills are wanted than the three allow, the plan names three at most: which, or a narrower plan, is the planner's to argue and the owner's to approve.
      - The plan's guides are not counted in the three, and no number of them is refused.
      - A project's own page is never matched; it loads as F17 says.
      - Known limit: a path the plan creates under an entry that names no pattern a guide covers, such as `web/*` for the first `.svelte` file, matches no guide until such a file is tracked on the main branch; the planner writes the entry so that it matches, such as `web/*.svelte` (F2).
      - Known limit: the tracked files are read at each start, so a merge between the implementer's start and the reviewer's can change the match.
      - Why three skills: one to three pages chosen for the task gave the whole gain, and a fourth lost most of it (length report).
    ```

11. **F13.**

    ```text
      - each guide the plan names once, in the order listed, after the shared rules
    ```

    becomes:

    ```text
      - each of the plan's guides once, in the order of their names, after the shared rules
    ```

    ```text
        B --> C["the plan's guides, in the order listed:<br/>implementer and reviewer, with a plan"]
    ```

    becomes:

    ```text
        B --> C["the plan's guides, by name:<br/>implementer and reviewer, with a plan"]
    ```

    ```text
    hold nothing a plan adds: no guide for its `guides:` and no skill's line (F15).
    ```

    becomes:

    ```text
    hold nothing a plan adds: none of its guides and no skill's line (F15).
    ```

    ```text
    A name with no installed guide or skill, or more than three names in the two lists together, is refused, and no harness starts.
    ```

    becomes:

    ```text
    A name in `skills:` with no installed skill, or more than three names in it, is refused, and no harness starts.
    ```

12. **F14.**

    ```text
    one line for each, holding its name, its `covers:` patterns and its summary. No guide page is composed
    ```

    becomes:

    ```text
    one line for each, holding its name, its `covers:` patterns, its summary and, for one `[guides] off` names, `off` (F24). From it the planner knows which guides the plan's `files:` load and which languages no guide covers (F2). No guide page is composed
    ```

13. **F15.**

    ```text
    Read each guide its `guides:` names, at `.koryph/docs/guides/<name>.md`, and use each skill its `skills:` names as F13's line says, before writing code or reviewing it. A guide the start holds for another reason, as one a project's page reads first, changes none of this. Known limit: read this way, a guide the project replaced is koryph's page, not the project's.
    ```

    becomes:

    ```text
    Read, at `.koryph/docs/guides/<name>.md`, each of the plan's guides by both cases of F12, a `files:` entry read as a path and a file tracked on the main branch that an entry matches, less those `off` names in `koryph.toml` as the main branch holds it (F24), and use each skill its `skills:` names as F13's line says, before writing code or reviewing it. A guide the start holds for another reason, as one a project's page reads first, changes none of this. Known limit: read this way, the agent makes the match, and a guide the project replaced is koryph's page, not the project's.
    ```

14. **F16.**

    ```text
    - **F16 Doctor** (UC6; AC13, AC18, AC36). `koryph doctor` reads every plan the main branch holds, with its `status:` there, and checks each that is not `done`.

      - It fails, naming the plan and the guide or the skill, for one the plan names that is not installed, and for a plan whose two lists name more than three.
      - It prints one line marked `info` for a plan and each guide its `guides:` does not name, where a tracked file matches both one of the plan's `files:` globs and one of the guide's `covers:` patterns. The line fails nothing and loads nothing. Known limit: a file the plan will create is not tracked, so the line does not see it.
    ```

    becomes:

    ```text
    - **F16 Doctor** (UC6, UC9; AC13, AC36, AC39). `koryph doctor` reads every plan the main branch holds, with its `status:` there, and checks each that is not `done`, and it reads `[guides]` in `koryph.toml` on the main branch.

      - It fails, naming the plan and the skill, for one the plan's `skills:` names that is not installed, and for a plan whose `skills:` names more than three.
      - It fails, naming the name, for a name in `[guides] off` that is no installed guide.
    ```

15. **F17's last sentence, and F24, new, after F17.**

    ```text
    A plan that names the same guide does not add it a second time. F13 governs only what a plan adds; koryph's own role pages read no guide first.
    ```

    becomes:

    ````text
    A plan whose files match the same guide does not add it a second time. F13 governs only what a plan adds; koryph's own role pages read no guide first.

    - **F24 A guide turned off** (UC9; AC36, AC38, AC39). Every installed guide is on. `off` in the `[guides]` table of `koryph.toml` on the main branch lists the guides the project does not use, such as:

      ```toml
      [guides]
      off = ["svelte"]
      ```

      It changes as any setting there does ([engine](engine.md) F15).

      - A guide it names is no plan's guide (F12), is marked `off` in the planner's index (F14) and is read by no role started without a plan (F15). Where `[instructions.replace]` names its page, the project's page is no plan's either (F17). A guide a project's page reads first is still composed: `off` governs only what a plan adds.
      - A language whose guide is off is the project's choice, not a gap to report (F1, F2).
      - A name that is no installed guide: doctor fails (F16).
      - Why: the owner's decision of 2026-12-15, that whether a project uses a guide is optional and that every guide for a language it uses is on until it turns it off.
    ````

16. **The budget: its diagram, F18's table, F19.**

    ```text
      W --> P["with a plan, on top and outside the ceiling:<br/>its guides and skills, three at most,<br/>a guide about 100 lines; the task"]
    ```

    becomes:

    ```text
      W --> P["with a plan, on top and outside the ceiling:<br/>the guides its files match, a guide about 100 lines;<br/>its skills, three at most; the task"]
    ```

    ```text
    | Guides and skills one plan names (F12)  
    ```

    becomes:

    ```text
    | Skills one plan names (F12)  
    ```

    ```text
    start with the longest guides koryph ships by then, three at most, composed in. That sum has no ceiling.
    ```

    becomes:

    ```text
    start with every guide koryph ships by then composed in. That sum has no ceiling.
    ```

17. **N2.**

    ```text
    | N2  | Efficiency | Guides in the start of a role whose plan names none: 0                  |
    ```

    becomes:

    ```text
    | N2 | Efficiency | Guides in the start of a role whose plan's files match none: 0 |
    ```

18. **What changes elsewhere.**

    ```text
    "koryph's engine names no language, SDK or platform; it ships guide pages, which a plan names, and no skill".
    ```

    becomes:

    ```text
    "koryph's engine names no language, SDK or platform; it ships guide pages, which load for a plan's files, and no skill".
    ```

    ```text
    - [engine](engine.md) UC9 and UC10 1d: doctor gains F16, and a plan that names a guide or a skill not installed, or more than three, starts no harness.
    ```

    becomes:

    ```text
    - [engine](engine.md) UC9 and UC10 1d: doctor gains F16, and a plan that names a skill not installed, or more than three, starts no harness.
    - The settings reference gains `[guides]` and its `off` (F24) ([settings](../docs/user/config.md)).
    ```

    ```text
    The plan format gains `guides:`, `skills:` and their three ([plans](../assets/docs/plans.md)).
    ```

    becomes:

    ```text
    The plan format gains `skills:` and its three, and says that a plan's `files:` load its guides ([plans](../assets/docs/plans.md)).
    ```

    ```text
    loaded by plan and within a budget, and still no skill.
    ```

    becomes:

    ```text
    loaded for a plan's files unless the project turns one off, within a budget, and still no skill.
    ```

19. **Order of building, row 4b.**

    ```text
    | 4b  | Loading: `guides:`, `skills:` and their three, composition and the skills' lines, the planner's index, the pages' sentences, doctor's check and `info` line, the budget test's report of the starts with the guides shipped by then, the audit's step, the decision record and the skills spec's Problem sentence unmarked as planned (F2, F4, F5, F12 to F17, F19, F23) | The planner's to argue: the spike estimated about 60 lines for an earlier form, without the index, `skills:`, the three or the `info` line |
    ```

    becomes:

    ```text
    | 4b | Loading: the plan's guides matched from its `files:`, `[guides] off`, `skills:` and its three, composition and the skills' lines, the planner's index, the rule's word and the pages' sentences, doctor's checks, the budget test's report of the starts with every guide shipped by then, the audit's step, the decision record and the skills spec's Problem sentence unmarked as planned (F1, F2, F4, F5, F12 to F17, F19, F23, F24) | The planner's to argue: the spike estimated about 60 lines for an earlier form, without the index, `skills:`, the three, the match or `[guides] off` |
    ```

20. **Acceptance criteria.**

    ```text
    - [x] AC1: the shared rules hold the rule of F1 and name no language in it.
    ```

    becomes:

    ```text
    - [ ] AC1: the shared rules hold the rule of F1, from row 4b, and name no language in it.
    ```

    ```text
    the start of a role whose plan names it holds it.
    ```

    becomes:

    ```text
    the start of a role whose plan's files match it holds it.
    ```

    ```text
    - [ ] AC36: with the same page added, `koryph doctor` accepts a plan that names it.
    ```

    becomes:

    ```text
    - [ ] AC36: with the same page added, `koryph doctor` accepts `[guides] off` naming it.
    ```

    ```text
    - [ ] AC8: no Go file and no list names a guide.
    ```

    becomes:

    ```text
    - [ ] AC8: no Go file and no list koryph ships names a guide.
    ```

    ```text
    - [ ] AC9: for a plan with `guides: [go, bash]`, `koryph brief implementer <plan>` and `koryph brief reviewer <plan>` each hold the two guides once, in that order,
    ```

    becomes:

    ```text
    - [ ] AC9: for a plan whose `files:` are `cmd/*.go` and `scripts/*.sh`, `koryph brief implementer <plan>` and `koryph brief reviewer <plan>` each hold the `bash` and `go` guides once, in that order,
    ```

    ```text
    For a plan with `guides: [go]` and `skills: [x]`,
    ```

    becomes:

    ```text
    For a plan whose `files:` match the `go` guide and with `skills: [x]`,
    ```

    ```text
    For a plan with neither list,
    ```

    becomes:

    ```text
    For a plan whose `files:` match no guide and with no `skills:`,
    ```

    ```text
    refuse and start nothing for a plan that names a guide that is not installed, for one that names a skill that is not installed, and for one whose `guides:` and `skills:` together name four.
    ```

    becomes:

    ```text
    refuse and start nothing for a plan that names a skill that is not installed and for one whose `skills:` names four.
    ```

    ```text
    - [ ] AC13: for each of those three plans,
    ```

    becomes:

    ```text
    - [ ] AC13: for each of those two plans,
    ```

    ```text
    with its name, its `covers:` patterns and its summary, and no guide's page.
    ```

    becomes:

    ```text
    with its name, its `covers:` patterns, its summary and, for one `[guides] off` names, `off`, and no guide's page.
    ```

    ```text
    in the start of a role whose plan names the guide.
    ```

    becomes:

    ```text
    in the start of a role whose plan's files match the guide.
    ```

    ```text
    and once when the plan names it too.
    ```

    becomes:

    ```text
    and once when the plan's files match it too.
    ```

    ```text
    - [ ] AC18: for a plan not yet done, where a tracked file matches both one of its `files:` globs and one of a guide's `covers:` patterns and its `guides:` does not name the guide, `koryph doctor` prints one `info` line naming the plan and the guide; its verdict, its exit status and every role's start are as without the line.
    - [ ] AC19: the plan format documents `guides:`, `skills:` and their three together.
    ```

    becomes:

    ```text
    - [ ] AC19: the plan format documents `skills:` and its three, and that a plan's `files:` load its guides.
    - [ ] AC40: for a plan with no `skills:`, the implementer's start holds the `bash` guide when its `files:` hold `scripts/*.sh` and no file under `scripts/` is tracked, and when they hold `scripts/*` and `scripts/a.sh` is tracked on the main branch; it holds no guide when they hold `scripts/*` and no file under `scripts/` matches a guide's `covers:`.
    - [ ] AC38: with `off = ["go"]` in the `[guides]` table of `koryph.toml` on the main branch, the implementer's and the reviewer's start for a plan whose `files:` match the `go` guide holds neither the guide nor a project page that `[instructions.replace]` puts in its place, and the planner's index marks `go` `off`. With `off` removed and the replacement of the `go` guide's page kept, the start holds the project's page in the guide's place (F17). In a separate setup, with `off = ["go"]` still set, no replacement of the `go` guide's page, and only the implementer's page replaced by a project page that reads the `go` guide first (AC17), the implementer's start holds koryph's `go` guide.
    - [ ] AC39: with `[guides] off` naming a name that is no installed guide, `koryph doctor` fails, naming it; with only installed names, that check fails nothing.
    - [ ] AC41: for a plan whose `files:` match four installed guides, pages added as in AC6 where koryph ships fewer, and whose `skills:` names three installed skills, `koryph brief implementer <plan>` and `koryph brief reviewer <plan>` each hold all seven entries: the four guides once each, by name, and one line for each of the three skills.
    ```

    ```text
    with the longest guides koryph ships, three at most, composed in, and those figures fail nothing.
    ```

    becomes:

    ```text
    with every guide koryph ships composed in, and those figures fail nothing.
    ```

21. **Out of scope.**

    ```text
    - Loading a guide because a file was detected, with no plan naming it, and a harness's own loader for guides: rules scoped to a path, or a skill the model chooses.
    - Naming a project's own page in `guides:`.
    ```

    becomes:

    ```text
    - Loading a guide for a file outside a plan's `files:`, and a harness's own loader for guides: rules scoped to a path, or a skill the model chooses.
    - Loading a project's own page by matching a plan's files, and turning a guide on or off for one plan.
    ```

22. **`specs/skills.md`, its Problem.**

    ```text
    it ships guide pages, which a plan names, and no skill. (**Status:** planned: the guide pages, and a plan naming them.)
    ```

    becomes:

    ```text
    it ships guide pages, which load for a plan's files, and no skill. (**Status:** planned: the guide pages, and their loading for a plan.)
    ```

23. **Format** with `koryph fmt specs/language-guides.md specs/skills.md`, which pads the
    tables.

The hash entries hash each spec as `mdformat --wrap no` prints it: how prose is wrapped and a
table padded does not change a hash, and a step left out, a word changed or an edit outside the
steps does. `make lint` checks the format.

## Expected size

1: no product line. Measured in the trial by `git diff --no-index --numstat` of each spec as
`mdformat --wrap no` prints it before and after: `specs/language-guides.md` +121 −84, most of it
tables padded again; `specs/skills.md` +1 −1 (docs, `*.md`). `koryph approve` refuses a `size:`
that is not positive, so it states 1.

## Trial

On main `dd2127c`, in a scratch clone with the primary checkout's `.koryph/` copied in (it is
not tracked, and `make lint` includes `.koryph/koryph.mk`). A script applied steps 1 to 22 to
both specs in their `mdformat --wrap no` form, each old text matching exactly once, and step 23
formatted them.

- The three verify entries parse as YAML strings (`yq '.verify[] | type'`: `!!str` each) and
  each passes `sh -n` (exit 0).
- Applied and formatted: `make lint` exit 0; both hash entries exit 0.
- The specs as main holds them: `make lint` exit 0; both hash entries exit 1.
- Applied but not formatted: `make lint` exit 2.
- The setting's example, `[guides]` and `off = ["svelte"]` on two lines, parses with Python's
  `tomllib`; the one-line form `[guides] off = ["svelte"]` is refused.
- Each of the 56 replacements left out in turn, the rest applied: the hash of its file differs
  every time (0 undetected).
- The result rewrapped at 100 columns (`mdformat --wrap 100`, then `koryph fmt`): `make lint`
  exit 0; the language-guides hash entry exit 0.

## Risks

- **Answers that differ.** An answer under [Owner answers](#owner-answers) other than the one
  recommended changes the steps it names and both hashes; the trial runs again before approval.
- **Approved guide plans.** 0136, 0137, 0140 and 0141 change only their own guide files, and
  none of their verify entries reads the spec. 0136's prose cites AC9 as loading
  `guides: [go, bash]`; AC9 still loads both, by `files:`, so its plan needs no change.
- **The shipped rule until row 4b.** The shared rules and the skills spec keep "the plan names"
  until 4b builds; AC1 is unchecked meanwhile, which is the order's normal state for a planned
  change.
- **Row 4b's estimate.** Matching and `[guides] off` add to loading's code beyond the spike's
  60 lines; the row says so and 4b's planner argues the figure.
