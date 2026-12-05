<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Skills: one committed place, authorised sources, approved bytes

**Status:** planned

Inherits: the Owner, Delegate, Contributor, Agent and Project actors, P1 to P3, N1, N2 and N5
of [project](project.md); the trust lists, signed steps and autonomy (F14, F15), the network rule
(F9, N6), roles and review independence (F10, F13, UC10) and `koryph doctor` (UC9) of
[engine](engine.md). It changes requirements of [engine](engine.md);
[what changes elsewhere](#what-changes-elsewhere) lists each.

A statement marked `(unconfirmed)` is a proposal the owner has not confirmed
([rules](../assets/docs/specs.md#rules)). A mark covers its list item and every item nested
under it. Command names other than `koryph skill check` are proposals wherever they appear (F22).

## Problem

A project is written in several languages, SDKs and platforms, and a harness writes each better
with a skill for it: a folder of instructions and references the harness loads when the work
calls for it. koryph is agnostic of every language, SDK and platform and ships no skill.

- Each harness reads its own directory, so a skill committed for one is invisible to another.
- A skill is instructions a model follows with the user's authority. One from an unknown
  publisher, or one that changed after it was read, is a prompt injection, and its description
  reaches every session from the moment its folder sits where a harness scans.
- Nothing records where a project's skill came from or at which bytes it was read.
- A skill falls behind the technology it describes, and nothing says when.

### Why a person reads every skill

No harness scans a skill's content when it is installed or loaded: sandboxes, permission rules,
action classifiers and the model's own resistance bound what a loaded skill can make a session
do, and decide nothing about the skill. A model that screens skills misses the ones written to
pass it and can be steered by what it reads, and no mechanical check sees an attack written as
plain prose. So an approver reads every fetched skill before any harness can load it, and the
checks and the screen only assist; how often a person catches a malicious skill is not measured
either.

### What exists already

"Read" is a vendor's or author's page read directly; "second-hand" was relayed by a research
agent and not read again. Figures were read through a fetch that summarises pages: a plan reads
each again at its source before it tests against it.

| What                  | What it does, or does not                                                                                                                                                                                       | How known                                                      |
| --------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| Claude Code 2.1.337   | Reads `.claude/skills/` in a project and not `.agents/skills/`; follows a link in place of that directory, in a linked worktree and non-interactively                                                           | observed                                                       |
| Codex CLI 0.174.0     | Reads `.agents/skills/` in a project and not `.claude/skills/`; follows a linked directory                                                                                                                      | observed                                                       |
| grok 1.0.100          | Reads `.grok/skills/` and, by a setting on by default, Claude Code's skills; its page does not name `.claude/skills/`. Whether it follows the link was not tested                                               | read                                                           |
| grok, corrected       | Loads project skills only in a folder its user trusted; a headless start needs `--trust` or an earlier grant. An earlier finding was that no trust step existed                                                 | its repository's guide, not its pages; second-hand             |
| Codex, corrected      | Loads project skills in a folder its user has not trusted. An earlier finding was that this was not known                                                                                                       | a third party quoting Codex's warning; second-hand             |
| All three harnesses   | None scans a skill's content when it is installed or loaded                                                                                                                                                     | not documented by any; Codex and grok second-hand              |
| Claude Code           | Honours a project skill's `allowed-tools`, inline shell and hooks without a prompt, also non-interactively in a folder never trusted; `disableSkillShellExecution` turns inline shell off                       | read; the hooks second-hand                                    |
| Codex and grok        | Do not honour `allowed-tools`                                                                                                                                                                                   | grok: read. Codex: inferred from its parser, second-hand       |
| Sandboxes             | Codex: on by default, network off, `.git` and `.agents` read-only. Claude Code: off by default, shell commands only. grok: off by default, its read-only profile not enforced on macOS                          | read; Codex and grok second-hand                               |
| A model as the screen | Reports 67% to 98% of benchmark malicious skills and none of the instruction-only ones tested; flags 6% to 37% of harmless ones; an attacker who knows it passes 63% to 97%; it can be steered by what it reads | third-party and vendor measurements, older models; second-hand |
| Mechanical checks     | Match hidden characters, HTML comments, self-granted tools and crude droppers; see no attack in plain prose                                                                                                     | third-party cases; the match is inferred                       |
| git 2.56.1            | Keeps a relative directory link as one entry that survives clone and worktree; with `core.symlinks` off it checks the link out as a plain file                                                                  | observed                                                       |

## Actors

| Actor       | What they want from this feature                                                               |
| ----------- | ---------------------------------------------------------------------------------------------- |
| Owner       | To decide which sources the project trusts, and to read every skill before a harness loads it  |
| Contributor | To get the project's skills in whichever harness they use, with no setup, and to add their own |
| Agent       | To find a skill that fits the work, and to know what to do when none does                      |
| Delegate    | Nothing: no approval of a skill takes a delegate's key                                         |
| Publisher   | Secondary: publishes skills in a git repository; koryph reads from it and asks nothing of it   |

The add-and-approve flow of UC2.

```mermaid
flowchart TB
  N[agent or contributor proposes:<br/>koryph skill fetch source skill] --> S
  S{source listed in the settings<br/>on the main branch?}
  S -- no --> X1[refused: an approver lists<br/>the source by a plan, UC1]
  S -- yes --> W[git fetches the skill into the clone's<br/>object store, where no harness scans]
  W --> C{mechanical checks pass?}
  C -- no --> X2[refused outright, naming each finding;<br/>nothing is placed]
  C -- yes --> P[pin printed: source, path, commit,<br/>tree id; and the git command to read it]
  P --> D[plan drafted, carrying the pin]
  D --> K
  K[screen: a reviewer in another harness, read-only,<br/>no network, reads the content as data]
  K --> R[an approver reads it with that<br/>git command, with the report]
  R --> A{koryph approve with the<br/>approver's own key?}
  A -- no --> Q[content stays in the object store;<br/>no harness sees it]
  A -- yes --> I[on plan/slug: koryph skill apply<br/>places the tree the pin names]
  I --> T[.agents/skills/name, the lock entry<br/>and the link, in one commit]
  T --> M[review; merge with an approver's key]
  M --> H[the harnesses list the skill, UC6]
```

## Use cases

### UC1 Authorise a source or an exception

- **Actor:** owner.
- **Goal:** the settings on the main branch name the sources the project fetches skills from,
  and each skill allowed more than instructions and references.
- **Preconditions:** [engine](engine.md) UC1.
- **Criteria:** AC1, AC5.
- **Main flow:**
  1. A plan changes `koryph.toml`: it lists a source (F4), or names a skill and what it is
     allowed (F11).
  2. An approver's key approves and merges the plan ([engine](engine.md) F15), and koryph
     reads both from the main branch from then on.
- **Extensions:**
  - No source is listed, as in every project at first: every fetch is refused, and skills
    written by hand (UC3) still work. koryph ships no source, so there is no list to switch
    off.
  - An exception gives no reason: `koryph doctor` reports it.
  - Proposed (unconfirmed): a source removed while a skill from it is installed leaves the
    skill in place; its fetch is refused and UC4 says so. An exception lands by its own plan
    before the skill it names, because settings are read from the main branch.

### UC2 Add or update a skill from an authorised source

- **Actor:** an agent or a contributor proposes; an approver approves.
- **Goal:** the skill is in `.agents/skills/<name>/` on the main branch, as the bytes an
  approver read.
- **Preconditions:** the source is listed (UC1).
- **Criteria:** AC1 to AC7, AC9, AC12, AC16, AC20, AC21.
- **Main flow:**
  1. The proposer runs `koryph skill fetch <source> <skill>` for a new skill, or
     `koryph skill fetch <skill>` for an installed one, whose source, path and ref come from
     the lock.
  2. koryph checks the source against the settings on the main branch, and `git` fetches the
     skill's folder to where it waits and no harness scans (F6).
  3. koryph runs the mechanical checks (F10, F12, F13), which refuse outright, and prints the
     pin (F7) and the command that reads the content (F8).
  4. The proposer writes a plan that carries the pin. Its `files:` are the skill's folder, the
     lock and, where it is missing, the link.
  5. The screen: a reviewer in another harness than the proposer's, read-only and with no
     network, reads the waiting content as data and reports on it (F9).
  6. An approver reads the waiting content with that report: the whole of a new skill, or for
     an update every file added, removed or changed against the installed copy. The approver
     approves the plan with their own key, in every autonomy mode.
  7. On the plan's branch `koryph skill apply` places exactly the content the pin names,
     writes the lock entry or gives it the new pin, makes the link when it is missing and
     commits those paths alone.
  8. The plan is reviewed and merged with an approver's key, and every harness lists the skill
     (UC6).
- **Extensions:**
  - 1a. An update is asked for a skill written by hand: refused; it has no source.
  - 2a. The source is not listed on the main branch, or only on a plan's branch: refused,
    naming UC1; nothing is fetched.
  - 3a. A check refuses: each finding is named and nothing is placed.
  - 6a. A delegate's key signs: refused ([engine](engine.md) UC4 1b). A plan never approved
    leaves the content waiting, where no harness sees it.
  - 7a. On the main branch, or under a plan that is not approved or carries no pin: refused;
    nothing is placed. What is placed is never other than what the pin names.
  - One plan may carry several pins.
  - An agent may run step 1 and prepares the plan. It never reads the waiting content and
    never approves (F21).
  - Proposed (unconfirmed):
    - The fetch of a new skill takes the commit the source's default branch names, or a ref
      given as a third argument.
    - An update whose folder has the same tree at the source is reported as unchanged; commits
      elsewhere in the source do not count.
    - Refused, saying which: a source that cannot be reached, redirects to another address,
      lacks the skill or no longer holds a pinned commit, and an installed copy that differs
      from its lock entry.
    - Where a clone's object store lacks the pinned tree, the approver's included or after git
      pruned it, a fetch with the pinned commit as its ref brings the same objects.
      `koryph skill apply` fetches nothing and refuses, saying so.

### UC3 Add, change or remove a skill by hand

- **Actor:** contributor or owner.
- **Goal:** a skill the project wrote, or took on its own judgment, is loaded by every harness
  and checked by koryph, with no command needed to register it.
- **Preconditions:** none.
- **Criteria:** AC4, AC8.
- **Main flow:**
  1. A plan lists `.agents/skills/<name>/`, and an approver's own key approves it (F5).
  2. On the plan's branch the contributor writes the folder: `SKILL.md` and its references.
  3. `koryph doctor` applies F10 to it, as to every skill; the plan is merged with an
     approver's key, and every harness lists the skill (UC6).
- **Extensions:**
  - A removal is a plan under the same rule: it deletes the folder and, for a fetched skill,
    its lock entry.
  - Proposed (unconfirmed):
    - The skill has no lock entry: koryph treats it as the project's own, compares it with no
      source and fetches nothing for it. Where it was copied from is recorded nowhere.
    - Nothing of it waits and no screen reads it: the approver reads the bytes in the merge's
      diff. A folder in the working tree is loaded at once by a harness started there, which
      koryph does not prevent.

### UC4 Check which skills to look at again

- **Actor:** contributor or owner; the supervisor when it starts a plan.
- **Goal:** to know which skills changed at their source, and which describe something the
  project has since changed.
- **Preconditions:** none.
- **Criteria:** AC10, AC11, AC17, AC19.
- **Main flow:**
  1. The actor runs `koryph skill check`.
  2. Without the network, koryph reports each skill whose watched project value differs from
     the one recorded.
  3. For each fetched skill it asks the source, through `git`, and reports a skill that
     changed there.
  4. It prints one line for each skill, changes nothing and exits 0.
  5. For a watched value that changed, the user accepts the change, which records the value
     seen now, or asks for an update of the skill (UC2).
- **Extensions:**
  - Whether a skill's content is outdated, koryph never decides; the user does.
  - The supervisor reports what the check finds to the owner and stops no plan.
  - Proposed (unconfirmed):
    - A watch is a tracked file and a pattern that captures one value in it (F18). A file
      that is gone, or a pattern that matches nothing, is reported as a change.
    - "Changed at its source" compares the skill's folder, so commits elsewhere do not count.
      A skill gone from its source, and a source that cannot be reached or is no longer
      listed, are each one line.

### UC5 An agent needs a skill that is not installed

- **Actor:** agent.
- **Goal:** the work goes on and the owner learns which skill is missing. Nothing is fetched
  outside koryph.
- **Preconditions:** the agent was told where skills are and what to do without one (F20).
- **Criteria:** AC12.
- **Main flow:**
  1. The agent uses a skill that fits, among those its harness lists.
  2. None fits: the agent goes on without one and reports the gap, with the source and name
     of a skill when a listed source has one.
  3. An agent, or the session the owner runs, prepares the skill's plan by UC2.
- **Extensions:**
  - The agent fetches, copies or writes a skill from outside the project other than by UC2:
    forbidden (F21).
  - Proposed (unconfirmed): the planner prepares the plan of step 3; an implementer reports
    the gap under `Proposed, not built`; with no fitting skill in a listed source, the agent
    may name a source for the owner to consider.

### UC6 Load the project's skills in any harness

- **Actor:** contributor or agent.
- **Goal:** the harness lists every skill of the project, from one committed copy.
- **Preconditions:** a checkout with symbolic links. No dev shell and no command is needed.
- **Criteria:** AC13.
- **Main flow:**
  1. A clone or a new worktree holds `.agents/skills/` and the link `.claude/skills`.
  2. Codex reads `.agents/skills/`, Claude Code reads it through the link, and grok reads
     Claude Code's skills ([what exists already](#what-exists-already)).
- **Extensions:**
  - 1a. The checkout has no symbolic links: `.claude/skills` is a plain file and Claude Code
    finds no skill. Not served; `koryph doctor` says so.
  - 2a. grok does not follow the link, or does not read `.claude/skills/`: not known until the
    owner runs `grok inspect --json` in such a project ([open questions](#open-questions)).
  - 2b. The descriptions exceed a harness's listing budget: the harness shortens or drops
    some. F13 warns first.

## Functional requirements

### Location

- **F1 One committed directory** (UC2, UC3, UC6; AC13). A project's skills are the folders
  `.agents/skills/<name>/`, tracked. No skill is copied to a second place in the project.
  - Proposed (unconfirmed): only `.agents/skills/` at the top of the project is managed.
- **F2 The link** (UC2, UC3, UC6; AC13, AC18). `.claude/skills` is a tracked relative symbolic
  link to `../.agents/skills`. A checkout without symbolic links is not served.
  - Proposed (unconfirmed): `koryph skill apply` makes the link when it is missing; for a
    project with hand-written skills only, the finding of F15 gives the command. Where
    `.claude/skills` is a real directory, `koryph skill apply` refuses and says to move its
    skills into `.agents/skills/` in a plan; koryph moves nothing itself.
- **F3 Picked up** (UC3; AC8). A skill written into `.agents/skills/` by hand is loaded by
  every harness with no registration, and `koryph doctor` applies F10 to it.

### Trust and approval

- **F4 Authorised sources only** (UC1, UC2; AC1, AC14). koryph ships no source. It
  fetches a skill only from a source that `skill.sources` lists on the main branch, and refuses
  any other. A source is one git repository's exact address; any other entry is refused by
  every command that reads the settings. The list is empty by default.
- **F5 An approver's key** (UC1 to UC3; AC4). Any change under `.agents/skills/` is a plan that
  an approver's own key approves, in every autonomy mode, as a plan that changes `koryph.toml`
  or `trust/` is ([engine](engine.md) F15): a fetched skill, its update, a skill written by
  hand and a removal.
  - Proposed (unconfirmed): the rule also selects a plan whose `files:` could match the lock
    or `.claude/skills`, and none of the three paths can be allowed directly on the main
    branch.
- **F6 Waiting** (UC2; AC2, AC3, AC21). Fetched content waits outside every directory a harness
  scans until its plan is approved.
  - Proposed (unconfirmed): it waits as git objects. `git` fetches from the source, and the
    skill folder's tree and files are kept in the clone's object store, which every worktree
    shares, with no ref a checkout uses and no file in any working tree. There is no waiting
    directory to clean. A fetch leaves the clone's git configuration as it was and does not
    make the clone shallow.
- **F7 The pin** (UC2; AC3). An approval covers exact bytes: the plan carries each skill's
  pin, and koryph places only the content it names. A pin is the source, the folder's path in
  it, the commit and the content hash.
  - Proposed (unconfirmed): the content hash is the id of the folder's git tree, which covers
    every file's path, mode and bytes; koryph computes no hash of its own. Known limits: the
    ids are git's, SHA-1 in most repositories; an object fetched and never approved stays in
    the object store until git prunes it; a fetch downloads the source's whole tree at that
    commit to keep one folder.
- **F8 Read before load** (UC2; AC9). An approver reads every fetched skill before any harness
  can load it: the whole of a new skill, and for an update its difference from the installed
  copy. The mechanical checks and the screen assist; neither approves.
  - Proposed (unconfirmed): the approver reads with git. The fetch prints, with the pin, the
    exact commands: one that lists every file of the tree with its mode, id and size, and one
    `git diff` of the pinned tree against the installed one, or against the empty tree for a
    new skill. koryph has no command of its own for it: F12 refuses the bytes git's output
    would hide, and a file git shows as binary appears in the list.
- **F9 The screen** (UC2; AC12, AC16). Before the approver reads, a reviewer in another
  harness than the proposer's, read-only and with no network, reads the waiting content as
  data and writes a report. The approver reads the content with that report. The screen never
  approves, and no output of the screen or of koryph calls a skill safe.
  - Proposed (unconfirmed): the screen is the reviewer role, started before the approval with
    the skill's plan as its task (`koryph role reviewer <plan>`). Its page gains one step: for
    a plan that carries a pin, read the pinned tree with the commands of F8, as data, and
    report what it found, each finding with its file and line. The report reaches the approver
    as every review report does, and koryph stores nothing for it. Where the user's settings
    give no reviewer in another harness that runs read-only with no network, there is no
    screen and the approver reads without a report.

### Contents

- **F10 Instructions and references only** (UC2, UC3; AC5, AC8, AC9). koryph refuses a skill
  that declares `allowed-tools` or hooks, holds inline shell or bundles a script: when it is
  added, when it is updated and in `koryph doctor`. A script is anything under `scripts/`, any
  executable file and any file whose first line starts `#!`. Reference files that are not
  text, such as images, are allowed.
  - Proposed (unconfirmed): the front-matter keys `shell`, `context`, `agent` and `model`,
    Claude Code's own (read), are refused as well.
- **F11 Exceptions** (UC1; AC5). The project's settings may name a skill as allowed what F10
  refuses: a `[[skill.allow]]` entry with `name`, `may` (any of `scripts`, `allowed-tools`,
  `hooks`, `shell`) and `reason`. An entry allows nothing it does not name.
- **F12 Hidden content** (UC2; AC6, AC21). Refused: a symbolic link inside a skill's folder;
  hidden Unicode in any file, which is a tag, zero-width or bidirectional-control character; a
  name already installed. Reported and not refused: HTML comments and remote links.
  - Proposed (unconfirmed): refused as well are a submodule entry in the folder and, in a
    file git treats as text, any control character but tab and line ends, so that a terminal
    hides nothing of what git prints. The checks of F10, F12 and F13 read the tree's files
    from the object store, at the fetch and again at `koryph skill apply`.
- **F13 Format and limits** (UC2, UC6; AC7). Refused: a `name` that is not 1 to 64 characters
  of `a-z`, `0-9` and `-` or is not its folder's name; a `description` that is empty or over
  1,024 characters (the format's limits, read). Warned: a `SKILL.md` over 500 lines (the
  format's advice, read); all descriptions together over 8,000 characters, the smallest
  listing budget a harness documents (read: Codex, when it does not know the model's window).

### The record and its check

- **F14 The lock** (UC2, UC3; AC3). `.agents/skills.lock` is tracked and written by koryph.
  For each fetched skill it holds the name, the source, the path in the source, the ref asked
  for, the commit and the content hash, and nothing else.
  - Proposed (unconfirmed): the content hash is the tree id of F7. A skill written by hand
    has no entry.
- **F15 Doctor** (UC3, UC4, UC6; AC8, AC10, AC13, AC18). `koryph doctor` checks every skill in
  `.agents/skills/`, makes no network call and changes nothing: `FAIL`, naming the skill, for
  what F10 refuses and for a checkout without symbolic links; a warning for a watched value
  that changed and for the limits of F13.
  - Proposed (unconfirmed): `FAIL` as well for a fetched skill whose tree, as committed, is
    not the one its lock entry names, which a plan restores or makes the project's own by
    dropping the entry; for a lock entry without a folder; for hidden content (F12) and a
    broken format (F13); and, while a skill exists, for `.claude/skills` missing, a real
    directory or a link elsewhere, with the command that makes the link.

### Keeping current

- **F16 Update** (UC2; AC9). An update is new bytes, read as a diff against the installed copy
  and approved as an addition is (F5 to F10). Nothing updates itself: without the approved
  plan nothing under `.agents/skills/` changes.
- **F17 Two signals** (UC4; AC10). `koryph skill check` reports a fetched skill that changed
  at its source and a skill whose watched project value changed, and nothing else. Neither
  disables or fails a skill.
- **F18 Watches** (UC4; AC10, AC17). A skill may watch values of the project. For a value that
  changed, the user accepts the change, which records the value seen now, or asks for an
  update of the skill (UC2).
  - Proposed (unconfirmed): `koryph skill watch <skill> <file> <pattern>` records a watch with
    the value seen now, and `koryph skill watch <skill>` records again the values of that
    skill's watches, which is how a change is accepted. koryph reads no manifest format: the
    project gives the file and the pattern. The record is `.agents/skills.watch`, tracked and
    apart from the lock, so F5 does not cover it: a watch changes no instruction a harness
    loads. The command writes that file and commits nothing; the file changes as any file of
    the project does.
- **F19 When it runs** (UC4; AC10, AC11). Dev-shell entry never runs the check.
  `koryph doctor` runs the watch part, without the network. `koryph skill check` adds the
  source part and exits 0 whatever it reports. The supervisor runs it when it starts a plan.

### Agents

- **F20 Told once** (UC5; AC12). Every agent is told to use a fitting skill of the project,
  and without one to go on and report the gap.
  - Proposed (unconfirmed): the shared rules own the rule; the planner's, the implementer's,
    the supervisor's and the reviewer's pages each gain one step.
- **F21 Fetch and propose; never read, never place** (UC2, UC5; AC12, AC20). An agent proposes
  a skill, may run the fetch and prepares the plan. It never reads waiting content, never
  fetches a skill outside koryph and places none under `.agents/skills/` outside an approved
  plan. The reviewer that screens (F9) is the only agent that reads waiting content.
  - Proposed (unconfirmed): the fetch prints no text taken from the content.

### Commands and the rest of koryph

- **F22 Commands** (UC2, UC4; AC2, AC3, AC9, AC10, AC17). Four, every name but the last a
  proposal (unconfirmed): `koryph skill fetch <source> <skill> [<ref>]` or
  `koryph skill fetch <skill>`, which changes no tracked file; `koryph skill apply`, which
  runs on a plan's branch and commits, refuses and restores as `koryph upgrade` does
  ([releases](releases.md) UC5); `koryph skill watch <skill> [<file> <pattern>]`, which writes
  the watch record; and `koryph skill check`, which changes nothing.
- **F23 Network** (UC2, UC4; AC11, AC20). Every fetch is `git`'s: the binary still holds
  no network client ([engine](engine.md) N6).
  - Proposed (unconfirmed): only `koryph skill fetch` and `koryph skill check` run `git`
    against another machine.
- **F24 Agnostic** (UC1 to UC6; AC14). Nothing in this feature's code, assets or defaults
  names a language, an SDK, a platform, a publisher or a skill.
- **F25 Left alone by the project's tools** (UC2; AC15). A fetched skill's files go to no
  formatter, linter or `[[tool]]`, the width guard skips them, and they count as no product,
  test or doc lines.

## Non-functional requirements

Beyond those inherited. Each is a target, and none gates a merge or a release: the owner's
decision.

| Id  | Category    | Requirement                                                                                                                          | Observed by                                                   | Gate |
| --- | ----------- | ------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------- | ---- |
| N1  | Security    | Fetched files koryph puts where a harness scans before their plan is approved: 0                                                     | the tests of AC2 and AC3                                      | no   |
| N2  | Security    | Sources and skills koryph ships: 0                                                                                                   | AC14, at the release audit                                    | no   |
| N3  | Security    | Changes under `.agents/skills/` on the main branch that no approver's key approved: 0                                                | the test of AC4                                               | no   |
| N4  | Security    | Agents that read waiting content: the screening reviewer alone, read-only, with no network, in another harness than the proposer's   | the review of each plan                                       | no   |
| N5  | Security    | Outputs of koryph or of the screen that call a skill safe: 0                                                                         | the test of AC12; the review of each plan                     | no   |
| N6  | Portability | One committed directory serves Claude Code, Codex and grok on macOS and Linux. Claude Code and Codex: observed. grok: to be measured | one recorded run per harness; for grok, `grok inspect --json` | no   |

## What changes elsewhere

- [engine](engine.md) F3 and F12: a project also tracks `.agents/skills/`, the lock and the
  link `.claude/skills`, which a harness loads and dev-shell entry does not write.
- [engine](engine.md) F15, UC4 1b and AC14, and the signatures rule of
  [autonomy](../assets/docs/workflow.md#autonomy): an approver's key is also required for a plan
  whose `files:` could match `.agents/skills/`.
- [engine](engine.md) F9 and AC7: the commands of F23 also run `git` against another machine.
- [engine](engine.md) UC9: `koryph doctor` gains F15.
- [engine](engine.md) F10 and AC12: the shared rules and the role pages gain the steps of F20,
  and the reviewer's page the step of F9.
- [engine](engine.md) UC14, F16, F23 and F24: F25 here.
- The plan format carries a skill's pin (F7); the settings reference gains `skill.sources`
  and `[[skill.allow]]`.
- Proposed (unconfirmed): [project](project.md) P3 stands, because koryph ships no skill and
  the skills, the link, the lock and the watch record are the project's files, written as
  `koryph upgrade` writes `flake.nix`.

## Order of building

Three plans, each usable when it merges. Sizes are rough targets in product lines, argued from
the engine's commands today (`upgrade` 83, `outdated` 92, `doctor` 322, of 3,216 in all).

1. **Hand-written skills, in every harness and checked** (about 200): the location and the
   link (F1 to F3), the contents rule and its exceptions in `koryph doctor` (F10, F11, F15),
   the approver's key for the skills paths (F5), and the agents' instruction (F20, F21).
2. **Authorised sources** (about 280): `skill.sources`, the fetch into the object store, the
   pin, `apply` and the lock (F4, F6 to F9, F12 to F14, F16, F25), with the reviewer's step.
   git holds the waiting content, makes the hash, shows the diff and places the tree.
3. **The check** (about 130): the two signals, the watch record and when the check runs (F17
   to F19). "Changed at its source" is the fetch's tree id compared with the lock's.

## Acceptance criteria

Command, key and file names in a criterion stay unconfirmed where F18 and F22 mark them.

- [ ] AC1: a fetch from a source that `skill.sources` does not list on the main branch, one
  listed only on a plan's branch included, is refused and fetches nothing; an entry that is
  not one git repository's exact address is refused by every command that reads the settings.
- [ ] AC2: after a fetch, no file of the skill is in any working tree, `git status` is clean
  and the pin is printed.
- [ ] AC3: under an approved plan that carries the pin, `koryph skill apply` places the
  content the pin names, so that the committed folder's content hash is the pin's, writes a
  lock entry with the fields of F14 and commits those paths alone. On the main branch, and
  under a plan that is not approved or carries no pin, it is refused and nothing is placed.
- [ ] AC4: with `approve` and `merge` set to `delegate`, a plan whose `files:` could match
  `.agents/skills/` is refused a delegate's key at the approval and at the merge, and an
  approver's key completes both: for a fetched skill, a skill written by hand and a removal.
- [ ] AC5: a skill that declares `allowed-tools`, one that declares hooks, one that holds
  inline shell, one with a file under `scripts/`, one with an executable file and one with a
  file whose first line starts `#!` are each refused when fetched, naming the finding; one
  with an image passes; with a `[[skill.allow]]` entry naming the skill and that kind it
  passes, and another kind is still refused.
- [ ] AC6: a skill with a symbolic link inside its folder, with a tag, zero-width or
  bidirectional-control character, or with the name of an installed skill is refused; one with
  an HTML comment or a remote link is reported and not refused.
- [ ] AC7: a skill whose `name` is not its folder's name, or whose `description` is over
  1,024 characters, is refused when fetched; a `SKILL.md` over 500 lines and descriptions over
  8,000 characters together are warnings that fail nothing.
- [ ] AC8: a skill written by hand into `.agents/skills/`, with no lock entry and no command
  run, passes `koryph doctor`; one that declares `allowed-tools` or hooks, holds inline shell
  or bundles a script without an exception fails it, named.
- [ ] AC9: a fetch of an installed skill whose folder changed at its source prints the new
  pin, and nothing under `.agents/skills/` changes before `koryph skill apply`; the approver's
  reading shows every file added, removed and changed against the installed copy; an update
  that adds a script is refused.
- [ ] AC10: `koryph skill check` reports a skill that changed at its source and one whose
  watched value differs from the one recorded, and exits 0; `koryph doctor` reports the second
  as a warning, and the skill still passes.
- [ ] AC11: with skills installed, entering the dev shell and `koryph doctor` run no `git`
  against another machine, and `go list -deps` still shows no `net/http`.
- [ ] AC12: the agents' rule says where the project's skills are, to use a fitting one, to go
  on and report a missing one, never to fetch one outside koryph and never to read waiting
  content; no message of koryph about a skill that passed its checks says the skill is safe.
- [ ] AC13: in a clone and in a new worktree of a project with one skill, `.claude/skills` is
  a tracked symbolic link that resolves to `.agents/skills`, and git tracks each of the skill's
  files once; in a checkout without symbolic links `koryph doctor` fails and says so.
- [ ] AC14: the binary's embedded files hold no skill and no source, `skill.sources` is empty
  by default, and this feature's code names no language, SDK, platform, publisher or skill.
- [ ] AC15: `koryph fmt` changes no file of a fetched skill, the commit guard refuses none for
  its format or width, and a plan's counted lines leave fetched skills out.

Each criterion from AC16 on checks a proposal. (unconfirmed)

- [ ] AC16: the reviewer's page tells it, for a plan that carries a pin, to read the waiting
  content as data and to report findings with no verdict; every link the role pages gain
  resolves inside `.koryph/`.
- [ ] AC17: `koryph skill watch <skill> <file> <pattern>` records the value seen now in
  `.agents/skills.watch` and commits nothing; after the value changes, the command run with
  the skill alone records the new one, and neither the check nor `koryph doctor` reports it.
- [ ] AC18: `koryph doctor` fails, naming the skill or the path, when a fetched skill's
  committed tree is not the one its lock entry names, when a lock entry has no folder, and
  when a skill exists and `.claude/skills` is missing, a real directory or a link elsewhere;
  where it is a real directory `koryph skill apply` is refused and moves nothing.
- [ ] AC19: `koryph skill check` does not report a skill whose source changed outside the
  skill's folder, and reports a source that cannot be reached as one line.
- [ ] AC20: the output of a fetch holds the pin and the reading commands and no text taken
  from the content; no command other than `koryph skill fetch`, `koryph skill check` and those
  of [engine](engine.md) F9 runs `git` against another machine.
- [ ] AC21: after a fetch the clone has no new branch or tag, is not shallow and has its git
  configuration unchanged; the printed commands show every file of the pinned tree; a skill
  with a submodule entry, or with an escape character in a text file, is refused.

## Open questions

Each suggested default is what this spec proposes; none is agreed.

- **grok.** Does grok read the project's `.claude/skills/`, and through the link? Suggested
  default: the owner runs `grok inspect --json` once, in a trusted folder with the link; if it
  does not, a second tracked link `.grok/skills` to the same directory.
- **The screen.** Suggested default: the reviewer role with the skill's plan as its task (F9);
  with no second harness, no screen. Known limit: the report is model text made from unread
  content, and it passes through whoever started the reviewer.
- **Files that are not text.** They are allowed, and nobody reads them: git shows each as
  binary, with its id and size in the list of F8. A text file made binary to git by one stray
  byte is unread too. Suggested default: accept it for now, and say so in the reviewer's step.
- **Reading with git.** Suggested default: F6 to F8, with no `diff` command of koryph's. It
  holds only if control characters are refused in text files (F12).
- **Watches.** Suggested default: F18. One command fewer is possible: no `watch` command, and
  the user edits `.agents/skills.watch` by hand, copying the value the check prints.
- **Paths the key rule selects.** Suggested default: the lock and the link too, since the lock
  holds the pins and the link decides what Claude Code loads; not the watch record.
- **Hand-written skills, the link and doctor.** Suggested default: no lock entry for a
  hand-written skill; F2 and F15 as proposed.
- **Which pages carry the instruction.** Suggested default: the shared rules own it; the
  planner prepares a missing skill's plan and the implementer reports the gap.
- **Further refusals.** Are the keys `shell`, `context`, `agent` and `model` refused, and
  Codex's side file `agents/openai.yaml`, which declares tool dependencies (read)? Suggested
  default: yes to both.
- **The Claude Code baseline.** Should it set `disableSkillShellExecution`? Suggested default:
  yes, while no exception allows inline shell: the harness then enforces what koryph's check
  only detects.
- **Sandboxed harnesses.** A fetch or a placing fails inside Codex's default sandbox, which
  has no network and keeps `.git` and `.agents` read-only (read, second-hand). Suggested
  default: koryph adds nothing; a person runs the command.
- **Reviewer and auditor in Claude Code.** Their sub-agents have no Skill tool, so they load no
  skill (read). Suggested default: leave as is until a review shows the lack.
- **Edge cases and scope.** Are the proposals marked in UC1 to UC4 and under Out of scope
  agreed? Suggested default: yes.

## Out of scope

- Native Windows and any checkout without symbolic links.
- A screen, a scanner or a grade as the trust decision.
- Deciding whether a skill's content is right or current: the user does.
- Licences: koryph records and judges none.
- Proposed (unconfirmed):
  - A registry or marketplace, searching for skills, and other tools' installers.
  - Skills in a harness's home or a user's own scope ([engine](engine.md) F12), plugins and
    MCP servers.
  - What a loaded skill can do at run time: sandboxes, permission modes and action classifiers
    are each user's harness settings.
  - Signed skills, which no publisher offers (second-hand); skill directories below the top of
    the project; harnesses other than Claude Code, Codex and grok.
  - A scheduled check on the remote, and skills koryph would ship for its own workflow.
