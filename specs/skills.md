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
under it.

## Problem

A project is written in several languages, SDKs and platforms, and a harness writes each better with
a skill for it: a folder of instructions and references the harness loads when the work calls for
it. koryph's engine names no language, SDK or platform; it ships guide pages, which load for a
plan's files, and no skill.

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
  C -- yes --> P[pin printed: source, path, commit,<br/>tree id; and the git commands that read it]
  P --> D[plan drafted, carrying the pin]
  D --> K
  K[screen, if a second harness exists: a reviewer,<br/>read-only, no network, reads the content]
  K --> R[an approver reads it with those<br/>git commands, with the report]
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
  - A source removed while a skill from it is installed leaves the
    skill in place; its fetch is refused and UC4 says so. An exception lands by its own plan
    before the skill it names, because settings are read from the main branch.

### UC2 Add or update a skill from an authorised source

- **Actor:** an agent or a contributor proposes; an approver approves.
- **Goal:** the skill is in `.agents/skills/<name>/` on the main branch, as the bytes an
  approver read.
- **Preconditions:** the source is listed (UC1).
- **Criteria:** AC1 to AC7, AC9, AC12, AC16, AC19, AC22, AC23.
- **Main flow:**
  1. The proposer runs `koryph skill fetch <source> <skill>` for a new skill, or
     `koryph skill fetch <skill>` for an installed one, whose source, path and ref come from
     the lock.
  2. koryph checks the source against the settings on the main branch, and `git` fetches the
     skill's folder to where it waits and no harness scans (F6).
  3. koryph runs the mechanical checks (F10, F12, F13), which refuse outright, and prints the
     pin (F7) and the commands that read the content (F8).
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
  - 1b. Inside Codex's default sandbox, which has no network and keeps `.git` and `.agents`
    read-only, the fetch and the apply fail. koryph adds nothing for it: a person or another
    harness runs them.
  - 2a. The source is not listed on the main branch, or only on a plan's branch: refused,
    naming UC1; nothing is fetched.
  - 3a. A check refuses: each finding is named and nothing is placed.
  - 5a. The user's settings give no reviewer in another harness: there is no screen, and the
    approver reads without a report (F9).
  - 6a. A delegate's key signs: refused ([engine](engine.md) UC4 1b). A plan never approved
    leaves the content waiting, where no harness sees it.
  - 7a. On the main branch, or under a plan that is not approved or carries no pin: refused;
    nothing is placed. What is placed is never other than what the pin names.
  - One plan may carry several pins.
  - An agent may run step 1 and prepares the plan. It never reads the waiting content and
    never approves (F21).
  - The fetch of a new skill takes the commit the source's default branch names, or a ref
    given as a third argument.
  - An update whose folder has the same tree at the source is reported as unchanged; commits
    elsewhere in the source do not count.
  - Refused, saying which: a source that cannot be reached, redirects to another address,
    lacks the skill or no longer holds a pinned commit, and an installed copy that differs
    from its lock entry.
  - A fetch leaves the clone's git configuration as it was and does not make the clone
    shallow.
  - `koryph skill apply` runs the checks of F10, F12 and F13 again, on the pinned tree.
  - Where a clone's object store lacks the pinned tree, the approver's included or after git
    pruned it, a fetch with the pinned commit as its ref brings the same objects.
    `koryph skill apply` fetches nothing and refuses, saying so.

### UC3 Add, change or remove a skill by hand

- **Actor:** contributor or owner.
- **Goal:** a skill the project wrote, or took on its own judgment, is loaded by every harness
  and checked by koryph, with no command needed to register it.
- **Preconditions:** none.
- **Criteria:** AC4, AC8, AC18, AC20.
- **Main flow:**
  1. A plan lists `.agents/skills/<name>/`, and an approver's own key approves it (F5).
  2. On the plan's branch the contributor writes the folder: `SKILL.md` and its references.
  3. `koryph doctor` checks it, as it does every skill (F15); the plan is merged with an
     approver's key, and every harness lists the skill (UC6).
- **Extensions:**
  - A removal is a plan under the same rule: it deletes the folder and, for a fetched skill,
    its lock entry.
  - The skill has no lock entry: koryph treats it as the project's own, compares it with no
    source and fetches nothing for it. Where it was copied from is recorded nowhere.
  - Nothing of it waits and no screen reads it: the approver reads the bytes in the merge's
    diff. A folder in the working tree is loaded at once by a harness started there, which
    koryph does not prevent.
  - A fetched skill changed by hand fails `koryph doctor` (F15) until a plan restores it or
    drops its lock entry, which makes it the project's own.

### UC4 Check which skills to look at again

- **Actor:** contributor or owner; the supervisor when it starts a plan.
- **Goal:** to know which skills changed at their source, and which describe something the
  project has since changed.
- **Preconditions:** none.
- **Criteria:** AC10, AC11, AC17, AC21.
- **Main flow:**
  1. The actor runs `koryph skill check`.
  2. Without the network, koryph reports each skill whose watched project value differs from
     the one recorded.
  3. For each fetched skill it asks the source, through `git`, and reports a skill that
     changed there.
  4. It prints one line for each skill, changes nothing and exits 0.
  5. For a watched value that changed, the user accepts the change, which records the value
     seen now (F18), or asks for an update of the skill (UC2).
- **Extensions:**
  - Whether a skill's content is outdated, koryph never decides; the user does.
  - The supervisor reports what the check finds to the owner and stops no plan.
  - A watched file that is gone, or a pattern that matches nothing, is reported as a change.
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
  3. The planner, or the session the owner runs, prepares the skill's plan by UC2.
- **Extensions:**
  - The agent fetches, copies or writes a skill from outside the project other than by UC2:
    forbidden (F21).
    - An implementer reports the gap under `Proposed, not built`.
  - With no fitting skill in a listed source, the agent may name a
    source for the owner to consider.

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
  - Only `.agents/skills/` at the top of the project is managed.
- **F2 The link** (UC2, UC3, UC6; AC13, AC18, AC23). `.claude/skills` is a tracked relative
  symbolic link to `../.agents/skills`. A checkout without symbolic links is not served.
  - `koryph skill apply` makes the link when it is missing; for a
    project with hand-written skills only, the finding of F15 gives the command. Where
    `.claude/skills` is a real directory, `koryph skill apply` refuses and says to move its
    skills into `.agents/skills/` in a plan; koryph moves nothing itself.
- **F3 Picked up** (UC3; AC8). A skill written into `.agents/skills/` by hand is loaded by
  every harness with no registration, and `koryph doctor` checks it (F15).

### Trust and approval

- **F4 Authorised sources only** (UC1, UC2; AC1, AC14). koryph ships no source. It
  fetches a skill only from a source that `skill.sources` lists on the main branch, and refuses
  any other. A source is one git repository's exact address; any other entry is refused by
  every command that reads the settings. The list is empty by default. A source is an
  absolute `https`, `ssh` or `file` URL, with a host for `https` and `ssh`; an scp-like
  address, a relative path, `http`, `git://` and `ext::` are refused.
- **F5 An approver's key** (UC1 to UC3; AC4). Any change to `.agents/skills` itself or under `.agents/skills/`, to the lock
  to the link `.claude/skills`, or to a `.gitattributes` at the root or in `.agents/`, which
  can change how git shows a skill's files, is a plan that an approver's own key approves, in every
  autonomy mode, as a plan that changes `koryph.toml` or `trust/` is ([engine](engine.md)
  F15): a fetched skill, its update, a skill written by hand and a removal. The rule selects a
  plan whose `files:` could match any of these paths. The watch record is not among them
  (F18). None of them can be allowed directly on the main branch.
- **F6 Waiting** (UC2; AC2, AC3, AC19, AC22). Fetched content waits as git objects until its
  plan is approved. `git` fetches from the source, and the skill folder's tree and files are
  kept in the clone's object store, which every worktree shares, with no ref a checkout uses
  and no file in any working tree, so no harness scans them. There is no waiting directory to
  clean.
- **F7 The pin** (UC2; AC3). An approval covers exact bytes: the plan carries each skill's
  pin, and koryph places only the content it names. A pin is the source, the folder's path in
  it, the commit and the id of the folder's git tree, which covers every file's path, mode and
  bytes; koryph computes no hash of its own. In a plan, a pin also carries the name of the
  skill and the ref asked for, which the lock records (F14). Known limits: the ids are git's,
  SHA-1 in most repositories; an object fetched and never approved stays in the object store
  until git prunes it; a fetch, never shallow, downloads every object of the ref's history the
  clone lacks to keep one folder.
- **F8 Read before load** (UC2; AC9, AC19). An approver reads every fetched skill before any
  harness can load it: the whole of a new skill, and for an update its difference from the
  installed copy. The approver reads with git. The fetch prints, with the pin, two commands:
  one that lists every file of the tree with its mode, id and size, and one `git diff` of the
  pinned tree against the installed one, or against the empty tree for a new skill, read with
  the attributes of the installed tree on the main branch, never the pinned tree's. koryph has
  no diff command of its own: F12 refuses the bytes git's output would hide, and a file git
  shows as binary appears in the list by its size and id and is read by nobody, a text file
  that one stray byte makes binary to git included. The mechanical checks and the screen assist; neither
  approves.
- **F9 The screen** (UC2; AC12, AC16). Before the approver reads, a reviewer in another
  harness than the proposer's, read-only and with no network, reads the waiting content as
  data and writes a report. The approver reads the content with that report. The screen never
  approves, and no output of the screen or of koryph calls a skill safe. The screen is the
  reviewer role: `koryph role reviewer <plan>` starts it before the approval, with the skill's
  plan as its task. Its page gains one step: for a plan that carries a pin, read the pinned
  tree with the commands of F8, as data, and report what it found, each finding with its file
  and line, and name every file git shows as binary. It builds the commands of F8 from the
  pin's name and tree and the main branch, never taking a command from the plan or the fetch's
  output. The report reaches the approver as every review report does, and koryph stores
  nothing for it. Where the user's settings give no reviewer in another harness that runs
  read-only with no network, there is no screen and the approver reads without a report. Known
  limit: the report is model text about content no person has read yet.

### Contents

- **F10 Instructions and references only** (UC2, UC3; AC5, AC8, AC9, AC19, AC20). koryph
  refuses a skill that declares `allowed-tools` or hooks, holds inline shell or bundles a
  script: when it is added, when it is updated and in `koryph doctor`. A script is anything
  under `scripts/`, any executable file and any file whose first line starts `#!`. Refused as
  well are the front-matter keys `shell`, `context`, `agent` and `model`, Claude Code's own
  (read). Reference files that are not text, such as images, are allowed. The `claude` harness
  baseline sets `disableSkillShellExecution`, so Claude Code runs no skill's inline shell,
  whatever koryph's check missed.
- **F11 Exceptions** (UC1; AC5). The project's settings may name a skill as allowed what F10
  refuses: a `[[skill.allow]]` entry with `name`, `may` (any of `scripts`, `allowed-tools`,
  `hooks`, `shell`) and `reason`. An entry allows nothing it does not name. A project that allows a skill `shell` also
  waives the baseline setting of F10 with a reasoned `[[harness.waive]]`; without that the
  exception has no effect in Claude Code.
- **F12 Hidden content** (UC2; AC6, AC19). Refused: a symbolic link or a submodule entry
  at `.agents/skills` itself or anywhere under it; a `.gitattributes` anywhere inside a skill; in a file git treats as text, hidden Unicode, which is a tag,
  zero-width or bidirectional-control character, and any control character but tab and line
  ends, so that a terminal hides nothing of what git prints; a name already
  installed; Codex's side file `agents/openai.yaml`, which declares tool dependencies (read),
  unless an exception allows the skill `allowed-tools`. Reported and not refused: HTML comments and remote links.
- **F13 Format and limits** (UC2, UC6; AC7). Refused: a `name` that is not 1 to 64 characters
  of `a-z`, `0-9` and `-` or is not its folder's name; a `description` that is empty or over
  1,024 characters (the format's limits, read). Warned: a `SKILL.md` over 500 lines (the
  format's advice, read); all descriptions together over 8,000 characters, the smallest
  listing budget a harness documents (read: Codex, when it does not know the model's window).

### The record and its check

- **F14 The lock** (UC2, UC3; AC3). `.agents/skills.lock` is tracked and written by koryph.
  For each fetched skill it holds the name, the source, the path in the source, the ref asked
  for, the commit and the tree id of F7, and nothing else.
- **F15 Doctor** (UC3, UC4, UC6; AC8, AC10, AC13, AC18). `koryph doctor` checks every skill in
  `.agents/skills/`, makes no network call and changes nothing. `FAIL`, naming the skill or
  the path: what F10 refuses; hidden content (F12); a broken format (F13); a fetched skill
  whose tree, as committed, is not the one its lock entry names; a lock entry without a
  folder; while a skill exists, `.claude/skills` missing, a real directory or a link
  elsewhere; a checkout without symbolic links. A warning: a watched value that changed, and
  the limits of F13.

### Keeping current

- **F16 Update** (UC2; AC9). An update is new bytes, read as a diff against the installed copy
  and approved as an addition is (F5 to F10). Nothing updates itself: without the approved
  plan nothing under `.agents/skills/` changes.
- **F17 Two signals** (UC4; AC10, AC21). `koryph skill check` reports a fetched skill that
  changed at its source and a skill whose watched project value changed, and nothing else.
  Neither disables or fails a skill.
- **F18 Watches** (UC4; AC10, AC17). A skill may watch values of the project. A watch is a
  tracked file and a pattern that captures one value in it; koryph reads no manifest format.
  `koryph skill watch <skill> <file> <pattern>` records a watch with the value seen now. For a
  value that changed, the user asks for an update of the skill (UC2) or accepts the change:
  `koryph skill watch <skill>` records again the values of that skill's watches. The record is
  `.agents/skills.watch`, tracked and apart from the lock, so F5 does not cover it and
  accepting needs no approver's key: a watch changes no instruction a harness loads. The
  command writes that file and commits nothing; the file changes as any file of the project
  does.
- **F19 When it runs** (UC4; AC10, AC11). Dev-shell entry never runs the check.
  `koryph doctor` runs the watch part, without the network. `koryph skill check` adds the
  source part and exits 0 whatever it reports. The supervisor runs it when it starts a plan.

### Agents

- **F20 Told once** (UC5; AC12). Every agent is told to use a fitting skill of the project,
  and without one to go on and report the gap. The shared rules own the rule, and four role
  pages each gain one step: the planner's, to prepare a missing skill's plan (UC2); the
  implementer's, to report the gap; the supervisor's, to run the check when it starts a plan
  (F19); the reviewer's, to screen (F9).
- **F21 Fetch and propose; never read, never place** (UC2, UC5; AC12, AC22). An agent proposes
  a skill, may run the fetch and prepares the plan. It never reads waiting content, never
  fetches a skill outside koryph and places none under `.agents/skills/` outside an approved
  plan. The reviewer that screens (F9) is the only agent that reads waiting content.
  - The fetch prints no text taken from the content. The fetch and the apply name a file in a
    finding by its blob id, never by its path.

### Commands and the rest of koryph

- **F22 Commands** (UC2, UC4; AC2, AC3, AC9, AC10, AC17). Four.
  `koryph skill fetch <source> <skill>`, or `koryph skill fetch <skill>` for an installed
  skill, changes no tracked file. In `koryph skill fetch <source> <skill>`, `<skill>` is the
  path of the folder in the source, its last element the name of the skill. `koryph skill apply` runs on a plan's branch and commits,
  refuses and restores as `koryph upgrade` does ([releases](releases.md) UC5).
  `koryph skill watch <skill> [<file> <pattern>]` writes the watch record.
  `koryph skill check` changes nothing.
- **F23 Network** (UC2, UC4; AC11, AC22). Every fetch is `git`'s: the binary still holds
  no network client ([engine](engine.md) N6).
  - Only `koryph skill fetch` and `koryph skill check` run `git`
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

- [engine](engine.md) F3 and F12: a project also tracks `.agents/skills/`, the lock, the watch
  record and the link `.claude/skills`, which a harness loads and dev-shell entry does not
  write.
- [engine](engine.md) F15, UC4 1b and AC14, and the signatures rule of
  [autonomy](../assets/docs/workflow.md#autonomy): an approver's key is also required for a plan
  whose `files:` could match `.agents/skills/`, the lock or the link.
- [engine](engine.md) F15 and UC9: the `claude` harness baseline gains
  `disableSkillShellExecution` (F10), and `koryph doctor` gains F15 here.
- [engine](engine.md) F9 and AC7: `koryph skill fetch` and `koryph skill check` also run `git`
  against another machine.
- [engine](engine.md) F10 and AC12: the shared rules gain the rule of F20, and four role pages
  its steps.
- [engine](engine.md) UC14, F16, F23 and F24: F25 here.
- The plan format carries each fetched skill's pin in `pins:`, with its name, source, path,
  ref, commit and tree (F7); the settings reference gains `skill.sources`
  and `[[skill.allow]]`.
- [project](project.md) P3 stands, because koryph ships no skill and
  the skills, the link, the lock and the watch record are the project's files, written as
  `koryph upgrade` writes `flake.nix`.

## Order of building

Four plans, each usable when it merges and drafted after the one before it merges. Sizes are
rough targets in product lines; an independent review put the first two together at 305 to
395\.

1. **The place and the key** (about 120): the location and the link (F1, F2), the approver's
   key for the three paths and their refusal on the main branch (F5), the exceptions (F11),
   the baseline setting (F10), and the agents' rule with the planner's and the implementer's
   steps (F20, F21).
2. **Doctor's check of every skill** (about 280), with the two `.gitattributes` paths added to
   the approver's key (F5): the contents rule, hidden content, the
   format, the warnings and the link (F3, F10, F12, F13, F15).
3. **Authorised sources** (about 250): `skill.sources`, the fetch into the object store, the
   pin, `apply`, the lock and doctor's checks of it (F4, F6 to F9, F14 to F16, F25), with the
   reviewer's step.
4. **The check** (about 130): the two signals, the watch record and when the check runs (F17
   to F19), with the supervisor's step.

## Acceptance criteria

- [x] AC1: a fetch from a source that `skill.sources` does not list on the main branch, one
  listed only on a plan's branch included, is refused and fetches nothing; an entry that is
  not one git repository's exact address is refused by every command that reads the settings.

- [x] AC2: after a fetch, no file of the skill is in any working tree, `git status` is clean
  and the pin is printed.

- [x] AC3: under an approved plan that carries the pin, `koryph skill apply` places the
  content the pin names, so that the committed folder's tree id is the pin's, writes a lock
  entry with the fields of F14 and commits those paths alone. On the main branch, and under a
  plan that is not approved or carries no pin, it is refused and nothing is placed.

- [x] AC4: with `approve` and `merge` set to `delegate`, a plan whose `files:` could match
  `.agents/skills` itself, `.agents/skills/`, the lock, `.claude/skills`, `.gitattributes` or `.agents/.gitattributes`
  is refused a delegate's key at the approval
  and at the merge, and an approver's key completes both: for a fetched skill, a skill written
  by hand and a removal.

- [x] AC5: a skill that declares `allowed-tools`, one that declares hooks, one that holds
  inline shell, one with a file under `scripts/`, one with an executable file and one with a
  file whose first line starts `#!` are each refused when fetched, naming the finding; one
  with an image passes; with a `[[skill.allow]]` entry naming the skill and that kind it
  passes, and another kind is still refused.

- [x] AC6: a skill with a symbolic link or a `.gitattributes` inside its folder, with a tag, zero-width or
  bidirectional-control character in a text file, or with the name of an installed skill is refused; one with
  an HTML comment or a remote link is reported and not refused, and a file git treats as binary
  holding such a sequence is not refused.

- [x] AC7: a skill whose `name` is not its folder's name, or whose `description` is over
  1,024 characters, is refused when fetched; a `SKILL.md` over 500 lines and descriptions over
  8,000 characters together are warnings that fail nothing.

- [x] AC8: a skill written by hand into `.agents/skills/`, with no lock entry and no command
  run, passes `koryph doctor`; one that declares `allowed-tools` or hooks, holds inline shell
  or bundles a script without an exception fails it, named.

- [x] AC9: a fetch of an installed skill whose folder changed at its source prints the new
  pin, and nothing under `.agents/skills/` changes before `koryph skill apply`; the approver's
  reading shows every file added, removed and changed against the installed copy; an update
  that adds a script is refused.

- [ ] AC10: `koryph skill check` reports a skill that changed at its source and one whose
  watched value differs from the one recorded, and exits 0; `koryph doctor` reports the second
  as a warning, and the skill still passes.

- [ ] AC11: with skills installed, entering the dev shell and `koryph doctor` run no `git`
  against another machine, and `go list -deps` still shows no `net/http`.

- [x] AC12: the agents' rule says where the project's skills are, to use a fitting one, to go
  on and report a missing one, never to fetch one outside koryph and never to read waiting
  content, unless it is the reviewer of the plan that pins it; no message of koryph about a skill that passed its checks says the skill is safe.

- [x] AC13: in a clone and in a new worktree of a project with one skill, `.claude/skills` is
  a tracked symbolic link that resolves to `.agents/skills`, and git tracks each of the skill's
  files once; in a checkout without symbolic links `koryph doctor` fails and says so.

- [x] AC14: the binary's embedded files hold no skill and no source, `skill.sources` is empty
  by default, and this feature's code names no language, SDK, platform, publisher or skill.

- [x] AC15: `koryph fmt` changes no file of a fetched skill, the commit guard refuses none for
  its format or width, and a plan's counted lines leave fetched skills out.

- [x] AC16: the reviewer's page tells it, for a plan that carries a pin, to read the waiting
  content as data and to report findings with no verdict; every link the role pages gain
  resolves inside `.koryph/`.

- [ ] AC17: `koryph skill watch <skill> <file> <pattern>` records the value seen now in
  `.agents/skills.watch` and commits nothing; after the value changes, the command run with
  the skill alone records the new one, and neither the check nor `koryph doctor` reports it.

- [x] AC18: `koryph doctor` fails, naming the skill or the path, when a fetched skill's
  committed tree is not the one its lock entry names, when a lock entry has no folder, when a
  skill holds hidden content (F12) or breaks the format (F13), when `.agents/skills` itself is a submodule entry, and when a skill exists and
  `.claude/skills` is missing, a real directory or a link elsewhere.

- [x] AC19: after a fetch the clone has no new branch or tag, and the two printed commands
  show every file of the pinned tree and its difference from the installed copy; a skill with
  a submodule entry, with a control character other than tab and line ends in a text file, or
  with the front-matter key `shell`, `context`, `agent` or `model` is refused.

- [x] AC20: the `claude` harness baseline sets `disableSkillShellExecution`.

- [ ] AC21: `koryph skill check` does not report a skill whose source changed outside the
  skill's folder, and reports a source that cannot be reached as one line.

- [x] AC22: the output of a fetch holds no text taken from the content; after a fetch the
  clone is not shallow and its git configuration is unchanged; no command other than
  `koryph skill fetch`, `koryph skill check` and those of [engine](engine.md) F9 runs `git`
  against another machine.

- [x] AC23: where `.claude/skills` is a real directory, `koryph skill apply` is refused and
  moves nothing.

## Open questions

- **grok.** Does grok read the project's skills through the link `.claude/skills`? The owner
  runs `grok inspect --json` once, in a trusted folder with the link. If grok does not list
  them, a second tracked link `.grok/skills` to the same directory.

## Out of scope

- Native Windows and any checkout without symbolic links.
- A screen, a scanner or a grade as the trust decision.
- Deciding whether a skill's content is right or current: the user does.
- Licences: koryph records and judges none.
- A registry or marketplace, searching for skills, and other tools' installers.
- Skills in a harness's home or a user's own scope ([engine](engine.md) F12), plugins and
  MCP servers.
- What a loaded skill can do at run time: sandboxes, permission modes and action classifiers
  are each user's harness settings.
- Signed skills, which no publisher offers (second-hand); skill directories below the top of
  the project; harnesses other than Claude Code, Codex and grok.
- A scheduled check on the remote, and skills koryph would ship for its own workflow.
- **Status:** planned. Vetted skills: koryph may carry a record per skill (source, commit,
  tree id, licence, vetter) so a skill is vetted during koryph's development and a project
  gets exactly that tree; built when a candidate passes vetting and beats koryph's own guide
  page. JetBrains' use-modern-go was read and did not pass.
