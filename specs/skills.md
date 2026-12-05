<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Skills: one committed place, authorised sources, approved bytes

**Status:** planned

Inherits: the Owner, Delegate, Contributor, Agent and Project actors, P1 to P3, N1, N2 and N5
of [project](project.md); the trust lists, signed steps and autonomy (F14, F15), the network rule
(F9, N6) and `koryph doctor` (UC9) of [engine](engine.md); the check and the move of a pinned
thing in [releases](releases.md) UC4 and UC5. It changes requirements of [engine](engine.md);
[what changes elsewhere](#what-changes-elsewhere) lists each.

A statement marked `(unconfirmed)` is a proposal the owner has not confirmed
([rules](../assets/docs/specs.md#rules)). A mark at the end of a list item covers that item and
the items nested under it; a mark that names a part covers that part.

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

### What exists already

| What                    | What it does                                                                                                                                          | How known   |
| ----------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | ----------- |
| Claude Code 2.1.337     | Reads `.claude/skills/` in a project and not `.agents/skills/`; follows a link in place of that directory, in a linked worktree and non-interactively | observed    |
| Codex CLI 0.174.0       | Reads `.agents/skills/` in a project and not `.claude/skills/`; follows a linked directory                                                            | observed    |
| grok 1.0.100            | Reads `.grok/skills/` and, by a setting on by default, Claude Code's skills; its page does not name `.claude/skills/`                                 | read        |
| grok 1.0.100            | Whether it follows the link                                                                                                                           | not tested  |
| git 2.56.1              | Keeps a relative directory link as one entry that survives clone and worktree; with `core.symlinks` off it checks the link out as a plain file        | observed    |
| The skill format        | `SKILL.md` with a `name` and a `description`; no field for a version, a source or a digest                                                            | read        |
| Other tools' installers | Fetch from a git repository and record the commit and a content hash; none signs, and their audits are advisory                                       | second-hand |
| Skill scanners          | Every published one has been bypassed, model-assisted ones included                                                                                   | second-hand |
| Publishers              | Some languages have no skill from the language's own project                                                                                          | second-hand |

Figures this spec takes from a harness's documentation were read through a fetch that summarises
pages: a plan reads each again at its source before it tests against it.

## Actors

| Actor       | What they want from this feature                                                               |
| ----------- | ---------------------------------------------------------------------------------------------- |
| Owner       | To decide which sources the project trusts, and to read every skill before a harness loads it  |
| Contributor | To get the project's skills in whichever harness they use, with no setup, and to add their own |
| Agent       | To find a skill that fits the work, and to know what to do when none does                      |
| Delegate    | Nothing: no approval of a skill takes a delegate's key                                         |
| Publisher   | Secondary: publishes skills in a git repository; koryph reads from it and asks nothing of it   |

The add-and-approve flow of UC2; its command names and the waiting area are proposals (F6, F18).

```mermaid
flowchart TB
  N[agent or contributor proposes:<br/>koryph skill add source skill] --> S
  S{source listed in the settings<br/>on the main branch?}
  S -- no --> X1[refused: an approver lists<br/>the source by a plan, UC1]
  S -- yes --> W[git fetches the skill into the<br/>waiting area, where no harness scans]
  W --> C{instructions and<br/>references only?}
  C -- no --> X2[refused, naming each finding;<br/>nothing is placed]
  C -- yes --> P[pin printed: source, path,<br/>commit, content hash]
  P --> D[plan drafted, carrying the pin]
  D --> R[an approver reads the waiting<br/>content: koryph skill diff]
  R --> A{koryph approve with the<br/>approver's own key?}
  A -- no --> Q[content stays waiting;<br/>no harness sees it]
  A -- yes --> I[on plan/slug: koryph skill apply places<br/>the bytes whose hash equals the pin]
  I --> T[.agents/skills/name, the lock entry<br/>and the link, in one commit]
  T --> M[review; merge with an approver's key]
  M --> H[the harnesses list the skill, UC7]
```

## Use cases

### UC1 Authorise a source or an exception

- **Actor:** owner.
- **Goal:** the settings on the main branch name the sources the project fetches skills from,
  and each skill allowed more than instructions and references.
- **Preconditions:** [engine](engine.md) UC1.
- **Criteria:** AC1 to AC3, AC8.
- **Main flow:**
  1. A plan changes `koryph.toml`: it lists a source, or names a skill and what it is allowed.
  2. An approver's key approves and merges the plan ([engine](engine.md) F15).
  3. koryph reads both from the main branch from then on.
- **Extensions:**
  - 1a. No source is listed, as in every project at first: every fetch is refused, and skills
    added by hand (UC3) still work.
  - 1b. A source is one repository's address, as `git` takes it. An entry that would match
    several repositories is refused by every command that reads the settings. (unconfirmed)
  - 1c. An exception names what it allows: scripts, tool pre-approvals, hooks or inline shell.
    It allows nothing it does not name. (unconfirmed)
  - 1d. An exception gives no reason: `koryph doctor` reports it, as it reports a waived
    harness rule without one. (unconfirmed)
  - 3a. The change is not on the main branch: it changes nothing.
  - 3b. A source is removed while a skill from it is installed: the skill stays, its update is
    refused and UC5 reports it. (unconfirmed)
  - koryph ships no source, so there is no default list to switch off: authorised sources only
    is the one mode.

### UC2 Add a skill from an authorised source

- **Actor:** an agent or a contributor proposes; an approver approves.
- **Goal:** the skill is in `.agents/skills/<name>/` on the main branch, as the bytes an
  approver read.
- **Preconditions:** the source is listed (UC1).
- **Criteria:** AC1, AC2, AC4 to AC9.
- **Main flow:**
  01. The proposer runs `koryph skill add <source> <skill>`. (unconfirmed)
  02. koryph checks the source against the settings on the main branch.
  03. `git` fetches the skill's folder into a waiting area that no harness scans.
  04. koryph checks the content (F8 to F11) and prints the pin: the source, the folder's path in
      it, the commit and a hash of the content. It prints no other text taken from the content.
      (unconfirmed)
  05. The proposer writes a plan that carries the pin. Its `files:` are the skill's folder, the
      lock and, where it is missing, the link. (unconfirmed)
  06. An approver reads the waiting content with `koryph skill diff <skill>`. (unconfirmed)
  07. The approver approves the plan with their own key, in every autonomy mode.
  08. On the plan's branch `koryph skill apply` places the waiting content whose hash equals the
      pin under `.agents/skills/<name>/`, writes the lock entry (F12), makes the link when it is
      missing (F2) and commits those paths alone. (unconfirmed)
  09. The plan is reviewed, and merged with an approver's key (F5).
  10. Every harness lists the skill (UC7).
- **Extensions:**
  - 1a. No skill is named: koryph lists the names of the source's skills and fetches none.
    (unconfirmed)
  - 2a. The source is not listed on the main branch, or only on a plan's branch: refused,
    naming UC1; nothing is fetched.
  - 3a. The waiting area is inside the clone's git directory, shared by its worktrees and
    never tracked. (unconfirmed)
  - 3b. The commit is the one the source's default branch names, or the ref given as a third
    argument. (unconfirmed)
  - 3c. The source cannot be reached, answers with a redirect to another address, or holds no
    such skill: refused; nothing waits. (unconfirmed)
  - 3d. Content already waits under that name: the new fetch replaces it. (unconfirmed)
  - 4a. The skill declares `allowed-tools` or hooks, holds inline shell or bundles scripts, and
    the settings do not name it as allowed that: refused, naming each finding and UC1.
  - 4b. The exception of 4a is a setting, so it lands by its own plan before this one.
    (unconfirmed)
  - 4c. The content fails another check of F10 or F11: refused, naming it. (unconfirmed)
  - 4d. A skill of that name is installed, from any source or by hand: refused, naming it; UC4
    updates a skill. (unconfirmed)
  - 6a. The approver's clone holds no waiting content: `koryph skill add` with the pinned
    commit as its ref fetches it there and prints the same pin, or the content is not what the
    plan pins. (unconfirmed)
  - 7a. A delegate's key signs: refused, as for a plan that changes `koryph.toml`
    ([engine](engine.md) UC4 1b).
  - 7b. The plan is never approved: the content stays waiting and no harness sees it.
  - 8a. On the main branch, or under a plan that is not approved: refused. (unconfirmed)
  - 8b. The hash of the waiting content differs from the pin, or the plan carries no pin:
    refused, naming both hashes; nothing is placed. (unconfirmed)
  - 8c. Nothing waits in this clone: koryph fetches the pinned commit from the source, which
    must still be listed, and 8b applies. (unconfirmed)
  - 8d. The pinned commit is gone from the source: refused. (unconfirmed)
  - 8e. The content checks run again here, by the settings now on the main branch: 4a, 4c.
    (unconfirmed)
  - 8f. `.claude/skills` is a real directory, or the checkout has no symbolic links: F2.
  - 8g. The skill's folder or the lock has uncommitted changes: refused. (unconfirmed)
  - 8h. The commit is refused: the paths are put back as they were. (unconfirmed)
  - One plan may carry several pins. (unconfirmed)
  - An agent proposes the skill and prepares the plan. It never approves.
  - An agent may run step 1 and never reads the waiting content (F17). (unconfirmed)

### UC3 Add a skill by hand

- **Actor:** contributor or owner.
- **Goal:** a skill the project wrote, or took on its own judgment, is loaded by every harness
  and checked by koryph, with no command needed to register it.
- **Preconditions:** none.
- **Criteria:** AC7, AC10, AC11.
- **Main flow:**
  1. A plan lists `.agents/skills/<name>/`, and an approver's key approves it (F5).
     (unconfirmed: that F5 covers a skill written by hand)
  2. On the plan's branch the contributor writes the folder: `SKILL.md` and its references.
  3. `koryph doctor` applies F8 to it, as to every skill (UC8).
  4. The plan is merged with an approver's key; the approver reads the bytes in the merge's
     diff. (unconfirmed)
  5. Every harness lists the skill (UC7).
- **Extensions:**
  - 2a. The link is missing: `koryph skill apply` makes it, with nothing to place.
    (unconfirmed)
  - 2b. The folder is in the working tree and not committed: a harness started there loads it
    at once, which koryph does not prevent; `koryph doctor` checks it there too. (unconfirmed)
  - 3a. It declares `allowed-tools` or hooks, holds inline shell or bundles scripts: `FAIL`
    unless the settings name it (UC1).
  - 3b. Its name is not its folder's name, or its name or description breaks the format:
    `FAIL` (F11). (unconfirmed)
  - The skill has no lock entry: koryph treats it as the project's own, compares it with no
    source and offers no update. (unconfirmed)
  - The content was copied from a third party: nothing records it, and the approver's reading
    is the only control. (unconfirmed)
  - A fetched skill is edited by hand: its content no longer matches its lock entry (UC8 1b).
    (unconfirmed)

### UC4 Update a skill and read its diff

- **Actor:** an agent or a contributor proposes; an approver approves.
- **Goal:** the installed skill is the newer bytes, which an approver read as a diff.
- **Preconditions:** the skill was added by UC2 and its source is still listed.
- **Criteria:** AC12, AC13.
- **Main flow:**
  1. The proposer runs `koryph skill update [<skill>]`. (unconfirmed)
  2. For the named skill, or each fetched one, `git` fetches the folder at the ref its lock
     entry records into the waiting area, and koryph checks it as in UC2 step 4. (unconfirmed)
  3. koryph prints the new pin of each skill whose folder changed. (unconfirmed)
  4. An approver reads `koryph skill diff <skill>`: every file added, removed or changed
     against the installed copy. (unconfirmed)
  5. The plan, the approval, `koryph skill apply` and the merge follow UC2 steps 5 to 9, and
     the lock entry takes the new pin. (unconfirmed)
- **Extensions:**
  - 2a. The folder is unchanged at the source: koryph says so and nothing waits. Commits
    elsewhere in the source do not count. (unconfirmed)
  - 2b. The source cannot be reached or is no longer listed: refused for that skill; the others
    go on. (unconfirmed)
  - 2c. The skill is gone from the source, or renamed there: reported; nothing waits.
    (unconfirmed)
  - 2d. The update adds `allowed-tools`, hooks, inline shell or a script: refused as UC2 4a.
  - 2e. The installed copy no longer matches its lock entry: refused until UC8 1b is resolved.
    (unconfirmed)
  - 2f. The skill was added by hand: refused; it has no source. (unconfirmed)
  - 4a. The diff shows bytes a terminal would hide as escapes. (unconfirmed)
  - 5a. An update never applies itself: without the approved plan nothing under
    `.agents/skills/` changes.
  - A ref that names an older commit is allowed. (unconfirmed)

### UC5 Check staleness and relevance

- **Actor:** contributor or owner; an agent in the supervisor role. (unconfirmed: the agent)
- **Goal:** to know which skills a person should read again.
- **Preconditions:** none.
- **Criteria:** AC14 to AC16.
- **Main flow:**
  1. The actor runs `koryph skill check`. (unconfirmed)
  2. Without the network, koryph reports for each skill: an age over the project's threshold, a
     watched value that changed since the skill was last reviewed, and a watched file that is
     gone. (unconfirmed)
  3. For each fetched skill it asks the source, through `git`, and reports a folder that
     changed there, a skill that is gone and a source that is no longer listed. (unconfirmed)
  4. It prints one line for each skill and changes nothing. (unconfirmed)
- **Extensions:**
  - 2a. A skill has no watch: only its age is reported. (unconfirmed)
  - 2b. A watch is recorded by `koryph skill watch <skill> <file> <pattern>` on a plan's
    branch: a tracked file, a pattern that captures one value, and the value seen now. Run
    again after a review, it records the value seen then. (unconfirmed)
  - 3a. A source cannot be reached: its line says so and the others go on. (unconfirmed)
  - 4a. It exits 0 whatever it reports. (unconfirmed)
  - Whether a skill's content is outdated for a new release of what it describes: koryph never
    decides it; a person reads the skill the check names. (unconfirmed)
  - Entering the dev shell never runs this check, and `koryph doctor` runs step 2 alone.
    (unconfirmed)
  - The supervisor runs it when it starts a plan and reports what it finds to the owner; it
    stops no plan. (unconfirmed)

### UC6 An agent needs a skill that is not installed

- **Actor:** agent.
- **Goal:** the work goes on and the owner learns which skill is missing. Nothing is fetched
  outside UC2.
- **Preconditions:** the agent was told where skills are and what to do without one (F16).
- **Criteria:** AC17, AC18.
- **Main flow:**
  1. The agent looks for a fitting skill among those its harness lists.
  2. None fits. The agent continues without one. (unconfirmed)
  3. It reports the gap: the technology, and the source and name of a skill when a listed
     source has one. (unconfirmed)
  4. An agent in the planner role, or the session the owner runs, prepares the skill's plan by
     UC2. (unconfirmed: which role)
- **Extensions:**
  - 1a. A skill fits: the agent uses it.
  - 3a. No listed source has a fitting skill: the agent names the gap and may name a source
    for the owner to consider (UC1) or propose a skill written by hand (UC3). It never lists a
    source itself. (unconfirmed)
  - 3b. An implementer reports the gap under `Proposed, not built`. (unconfirmed)
  - The agent fetches, copies or writes a skill from outside the project other than by UC2:
    forbidden (F17).

### UC7 Load the project's skills in any harness

- **Actor:** contributor or agent.
- **Goal:** the harness lists every skill of the project, from one committed copy.
- **Preconditions:** a checkout with symbolic links. No dev shell and no command is needed.
- **Criteria:** AC19, AC20.
- **Main flow:**
  1. A clone or a new worktree holds `.agents/skills/` and the link `.claude/skills`.
  2. Codex reads `.agents/skills/`, Claude Code reads it through the link, and grok reads
     Claude Code's skills ([what exists already](#what-exists-already)).
- **Extensions:**
  - 1a. The checkout has no symbolic links: `.claude/skills` is a plain file and Claude Code
    finds no skill. Not served; `koryph doctor` says so (UC8 1d).
  - 2a. grok does not follow the link, or does not read `.claude/skills/`: not known until the
    owner runs `grok inspect --json` in such a project ([open questions](#open-questions)).
  - 2b. The skills' descriptions exceed a harness's listing budget: the harness shortens or
    drops some. F11 warns first. (unconfirmed)
  - A contributor's own skills, in their harness's home, load beside the project's: out of
    scope.

### UC8 Check the project's skills

- **Actor:** anyone working in the clone ([engine](engine.md) UC9).
- **Goal:** to know whether the skills are what was approved and what koryph allows.
- **Preconditions:** none.
- **Criteria:** AC11, AC16, AC20 to AC23.
- **Main flow:**
  1. `koryph doctor` prints a line for the skills: how many were fetched and how many are the
     project's own. (unconfirmed)
  2. It makes no network call and changes nothing ([engine](engine.md) F9, UC9).
- **Extensions:** each `FAIL` names the skill.
  - 1a. A skill declares `allowed-tools` or hooks, holds inline shell or bundles scripts, and
    the settings do not name it: `FAIL`.
  - 1b. A fetched skill's content differs from its lock entry: `FAIL`. A plan restores the
    content, or drops the entry, which makes the skill the project's own. (unconfirmed)
  - 1c. A lock entry has no folder: `FAIL`. (unconfirmed)
  - 1d. `.agents/skills/` holds a skill and `.claude/skills` is missing, a real directory, a
    link to another place or a plain file: `FAIL` (F2). (unconfirmed)
  - 1e. A skill fails a check of F10 or breaks the format (F11): `FAIL`. (unconfirmed)
  - 1f. An exception in the settings names a skill that is not installed: reported.
    (unconfirmed)
  - 1g. The findings of UC5 step 2 and the limits of F11 are warnings that fail nothing.
    (unconfirmed)
  - A project with no skill and no source: one line says so, and nothing else of this spec
    applies. (unconfirmed)

### UC9 Remove a skill

- **Actor:** contributor or owner, through a plan.
- **Goal:** no harness lists the skill.
- **Preconditions:** the skill is installed.
- **Criteria:** AC27.
- **Main flow:**
  1. A plan deletes the skill's folder and its lock entry; an approver's key approves and
     merges it (F5). (unconfirmed)
- **Extensions:**
  - 1a. The folder is deleted and the entry kept: UC8 1c. (unconfirmed)
  - 1b. The last skill is removed: the link may stay; `koryph doctor` asks for it only while a
    skill exists. (unconfirmed)

## Functional requirements

### Location

- **F1 One committed directory** (UC2, UC3, UC7; AC19). A project's skills are the folders
  `.agents/skills/<name>/`, tracked. No skill is copied to a second place in the project.
  - Only `.agents/skills/` at the top of the project is managed. (unconfirmed)
- **F2 The link** (UC2, UC3, UC7, UC8; AC19 to AC22). `.claude/skills` is a tracked relative
  symbolic link to `../.agents/skills`. A checkout without symbolic links is not served.
  - `koryph skill apply` makes the link when it is missing, and refuses in a checkout without
    symbolic links. (unconfirmed)
  - Where `.claude/skills` is a real directory, `koryph skill apply` refuses and says to move
    its skills into `.agents/skills/` and replace the directory by the link, in a plan. koryph
    moves nothing itself. (unconfirmed)
- **F3 Picked up** (UC3; AC10). A skill written into `.agents/skills/` by hand is loaded by
  every harness, with no registration.
  - Every check of koryph that reads skills covers it, also with no registration.
    (unconfirmed)

### Trust and approval

- **F4 Authorised sources only** (UC1, UC2, UC4; AC1 to AC3, AC25). koryph ships no source. It
  fetches a skill only from a source the project's settings list on the main branch, and
  refuses any other.
  - The key is `skill.sources`, a list of repository addresses, empty by default.
    (unconfirmed)
- **F5 An approver's key** (UC1 to UC4, UC9; AC7). Every addition and every update of a skill
  is a plan that an approver's own key approves, in every autonomy mode, as a plan that changes
  `koryph.toml` or `trust/` is ([engine](engine.md) F15).
  - The rule holds for every plan whose `files:` could match `.agents/skills/`,
    `.claude/skills` or the lock, so it also covers a skill written by hand and a removal.
    (unconfirmed)
  - Those paths can never be allowed directly on the main branch. (unconfirmed)
- **F6 Waiting** (UC2, UC4; AC4, AC5). Fetched content waits outside every directory a harness
  scans until its plan is approved.
  - The waiting area is inside the clone's git directory. (unconfirmed)
- **F7 The pin** (UC2, UC4; AC5, AC6). An approval covers exact bytes: the plan carries each
  skill's pin, and koryph places only content whose hash equals it. A pin is the source, the
  folder's path in it, the full commit id and a hash over every file's path and bytes.
  (unconfirmed)

### Contents

- **F8 Instructions and references only** (UC2 to UC4, UC8; AC8, AC11, AC13). koryph refuses a
  skill that declares `allowed-tools` or hooks, holds inline shell or bundles scripts: when it
  is added, when it is updated and in `koryph doctor`.
  - A script is any file under `scripts/`, any file with executable permission or a first line
    starting `#!`, and any file that is not text. No list of languages decides it.
    (unconfirmed)
  - The front-matter keys `shell`, `context`, `agent` and `model`, Claude Code's own (read),
    are refused as well. (unconfirmed)
- **F9 Exceptions** (UC1; AC8). The project's settings may name a skill as allowed what F8
  refuses.
  - Each is a `[[skill.allow]]` entry: `name`, `may` (any of `scripts`, `allowed-tools`,
    `hooks`, `shell`) and `reason`. (unconfirmed)
- **F10 Hidden content** (UC2, UC4, UC8; AC9). Also refused: a symbolic link inside a skill's
  folder; a Unicode tag, zero-width or bidirectional-control character in any file; a name
  already installed. Reported and not refused: HTML comments, and each address a file links to.
  (unconfirmed)
- **F11 Format and limits** (UC3, UC7, UC8; AC23). (unconfirmed)
  - Refused: a `name` that is not 1 to 64 characters of `a-z`, `0-9` and `-` or is not its
    folder's name; a `description` that is empty or over 1,024 characters. These are the
    format's limits (read).
  - Warned: a `SKILL.md` over 500 lines, the format's advice (read); all descriptions together
    over 8,000 characters, the smallest listing budget a harness documents (read: Codex, when
    it does not know the model's window; Claude Code gives 1% of the window and cuts an entry
    at 1,536 characters; grok documents none).

### The record

- **F12 The lock** (UC2, UC4, UC5, UC8, UC9; AC5, AC22). `.agents/skills.lock` is tracked and
  written by koryph. (unconfirmed)
  - For a fetched skill: its name, source, path in the source, the ref asked for, the commit
    and the content hash. (unconfirmed)
  - For a watched skill: each watch's file, pattern and the value last seen. (unconfirmed)
  - No date: a skill's age is read from the git history of its folder. (unconfirmed)
  - A skill written by hand has an entry only when it has a watch. (unconfirmed)

### Keeping current

- **F13 Update** (UC4; AC12, AC13). An update is new bytes approved as an addition is (F5 to
  F8). Nothing updates itself.
  - The approver reads it as a diff against the installed copy. (unconfirmed)
- **F14 Staleness and relevance** (UC5; AC14, AC15). A check names the skills a person should
  read again.
  - Age: the days since the last commit that changed the skill's folder, over `skill.max_age`
    (default 180). (unconfirmed)
  - Watch: the value a pattern captures in a tracked file differs from the one recorded, or
    the file is gone. koryph reads no manifest format: the project gives the file and the
    pattern. (unconfirmed)
  - Source: the skill's folder differs at the source, the skill is gone there, or the source
    is no longer listed. (unconfirmed)
- **F15 When it runs** (UC5, UC8; AC16). Dev-shell entry runs no skill check. `koryph doctor`
  runs the age and watch checks. `koryph skill check` adds the source checks. The supervisor
  runs it at the start of each plan. (unconfirmed)

### Agents

- **F16 Told once** (UC6; AC17). Every agent is told to use a fitting skill of the project
  and what to do when none fits.
  - The shared rules own the rule; the planner's, the implementer's and the supervisor's pages
    each gain one step. (unconfirmed)
- **F17 Propose, never place** (UC2, UC6; AC4, AC18). An agent proposes a skill and prepares
  its plan. It places no content under `.agents/skills/` outside an approved plan, and takes
  a skill from outside the project by no other way.
  - An agent may run `koryph skill add` and `koryph skill update`: they enforce F4 and place
    nothing a harness scans. (unconfirmed)
  - An agent never reads waiting content. The Claude Code baseline denies it
    `koryph skill diff` and reading the waiting area. (unconfirmed)
  - The Claude Code baseline sets `disableSkillShellExecution` while no exception allows
    inline shell. (unconfirmed)

### Commands and the rest of koryph

- **F18 Commands** (UC2, UC4, UC5; AC4, AC5, AC12, AC14). (unconfirmed)
  - `koryph skill add <source> [<skill>] [<ref>]`, `koryph skill update [<skill>]` and
    `koryph skill check` change no tracked file.
  - `koryph skill diff <skill>` prints the waiting content against the installed copy.
  - `koryph skill apply` and `koryph skill watch <skill> <file> <pattern>` run on a plan's
    branch and commit what they write, as `koryph upgrade` does ([releases](releases.md) F8).
- **F19 Network** (UC2, UC4, UC5; AC16, AC24). Every fetch is `git`'s: the binary still holds
  no network client ([engine](engine.md) N6).
  - Only `koryph skill add`, `update`, `check`, and `apply` when nothing waits, run `git`
    against another machine. (unconfirmed)
- **F20 Agnostic** (UC1 to UC9; AC25). Nothing in this feature's code, assets or defaults
  names a language, an SDK, a platform, a publisher or a skill.
- **F21 Left alone by the project's tools** (UC2, UC4; AC26). A fetched skill's files go to no
  formatter, linter or `[[tool]]`, and the width guard skips them. Nothing under
  `.agents/skills/` counts as product, test or doc lines. (unconfirmed)

## Non-functional requirements

Beyond those inherited. Each is a target; none is marked a gate, and the owner has not been
asked whether any should be ([open questions](#open-questions)).

| Id  | Category      | Requirement                                                                                                                          | Observed by                                                   | Gate |
| --- | ------------- | ------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------- | ---- |
| N1  | Security      | Fetched files koryph puts where a harness scans before their plan is approved: 0                                                     | the tests of AC4 to AC6                                       | no   |
| N2  | Security      | Sources and skills koryph ships: 0                                                                                                   | AC25, at the release audit                                    | no   |
| N3  | Security      | Skill changes on the main branch that no approver's key approved: 0                                                                  | the test of AC7                                               | no   |
| N4  | Security      | Text of unapproved content that koryph prints outside `koryph skill diff`: validated names only (unconfirmed)                        | the test of AC4                                               | no   |
| N5  | Security      | No output of koryph calls a skill safe: a passed check is no trust decision (unconfirmed)                                            | the review of each plan                                       | no   |
| N6  | Portability   | One committed directory serves Claude Code, Codex and grok on macOS and Linux. Claude Code and Codex: observed. grok: to be measured | one recorded run per harness; for grok, `grok inspect --json` | no   |
| N7  | Performance   | Time `koryph doctor` adds for a project's skills: to be measured (unconfirmed)                                                       | the doctor test over a fixture of skills                      | no   |
| N8  | Scale         | Skills a project holds before a harness shortens or drops a description: to be measured (unconfirmed)                                | the listing-budget warning of F11 against a project's skills  | no   |
| N9  | Reliability   | `koryph skill apply` and `watch` complete or leave the tracked files as they were ([engine](engine.md) N9) (unconfirmed)             | the tests of UC2 8h                                           | no   |
| N10 | Observability | Who approved which bytes of a skill is read from git history and the lock alone ([engine](engine.md) N8) (unconfirmed)               | the review of each plan                                       | no   |

## What changes elsewhere

- [project](project.md) P3 stands: koryph ships no skill, and the skills, the link and the lock
  are the project's files, written as `koryph upgrade` writes `flake.nix`. (unconfirmed)
- [engine](engine.md) F3: a project also tracks `.agents/skills/` and the link `.claude/skills`,
  and the lock. (unconfirmed: the lock)
- [engine](engine.md) F12: `.claude/skills` is a file a harness loads that is tracked, not
  written at dev-shell entry.
- [engine](engine.md) F15, UC4 1b and AC14, and the signatures rule of
  [autonomy](../assets/docs/workflow.md#autonomy): an approver's key is also required for a plan
  that adds or updates a skill. (unconfirmed: the paths that select such a plan, F5)
- [engine](engine.md) F9 and AC7: the commands of F19 also run `git` against another machine.
  (unconfirmed)
- [engine](engine.md) UC9: `koryph doctor` gains the skills line and the findings of UC8.
  (unconfirmed)
- [engine](engine.md) F10 and AC12: the shared rules and three role pages gain the instruction
  of F16. (unconfirmed: which pages)
- [engine](engine.md) UC14, F16, F23 and F24: F21. (unconfirmed)
- The Claude Code baseline and its page ([guard rails](../assets/docs/workflow.md#guard-rails)):
  the rules of F17. (unconfirmed)
- The plan format: a plan carries a skill's pin (F7). (unconfirmed)
- The settings reference: `skill.sources`, `skill.max_age`, `[[skill.allow]]`, and the paths
  `workflow.direct_on_main` never allows (F5). (unconfirmed)

## Acceptance criteria

Command, key and file names in a criterion are the proposals of F4, F9, F12 and F18, and stay
unconfirmed with them.

- [ ] AC1: with no source listed, `koryph skill add` is refused for any source, names the
  setting and fetches nothing.
- [ ] AC2: a source listed only on a plan's branch is refused; listed on the main branch, its
  skill is fetched.
- [ ] AC3: a source entry that would match several repositories is refused by every command
  that reads the settings. (unconfirmed)
- [ ] AC4: after `koryph skill add`, no file of the skill is in the working tree, `git status`
  is clean, the pin is printed, and the output holds no text of the content but validated
  names. (unconfirmed)
- [ ] AC5: under an approved plan that carries the pin, `koryph skill apply` places the
  content, writes the lock entry and commits those paths alone; on the main branch and under a
  plan that is not approved it is refused. (unconfirmed)
- [ ] AC6: waiting content whose hash differs from the plan's pin is refused, naming both
  hashes, and nothing is placed. (unconfirmed)
- [ ] AC7: with `approve` and `merge` set to `delegate`, a plan whose `files:` could match
  `.agents/skills/`, `.claude/skills` or the lock is refused a delegate's key at the approval
  and at the merge, and an approver's key completes both. (unconfirmed: the paths)
- [ ] AC8: a skill that declares `allowed-tools`, one that declares hooks, one that holds
  inline shell and one that bundles a script are each refused when added, naming the finding;
  with a `[[skill.allow]]` entry naming the skill and that kind it passes, and another kind is
  still refused. (unconfirmed: the entry)
- [ ] AC9: a skill with a symbolic link inside its folder, with a Unicode tag, zero-width or
  bidirectional-control character, or with the name of an installed skill is refused.
  (unconfirmed)
- [ ] AC10: a skill written by hand into `.agents/skills/`, with no lock entry and no command
  run, passes `koryph doctor` and is counted as the project's own.
- [ ] AC11: `koryph doctor` fails, naming the skill, for any skill in `.agents/skills/` that
  declares `allowed-tools` or hooks, holds inline shell or bundles a script without an
  exception.
- [ ] AC12: `koryph skill update` with the folder unchanged at the source says so and leaves
  nothing waiting, whatever else changed in the source; with the folder changed it prints the
  new pin, and nothing under `.agents/skills/` changes before `koryph skill apply`.
  (unconfirmed)
- [ ] AC13: `koryph skill diff` shows every file added, removed and changed against the
  installed copy; an update that adds a script is refused. (unconfirmed: the diff)
- [ ] AC14: by an injected clock, `koryph skill check` reports a skill older than
  `skill.max_age`, a watched value that changed and a watched file that is gone, and reports
  nothing for a skill with none of these. (unconfirmed)
- [ ] AC15: `koryph skill check` reports a skill whose folder changed at the source and not
  one whose source changed elsewhere; a source that cannot be reached is one line; it exits 0.
  (unconfirmed)
- [ ] AC16: with skills installed, entering the dev shell and `koryph doctor` run no `git`
  against another machine. (unconfirmed)
- [ ] AC17: the shared rules say where the project's skills are, to use a fitting one and to
  report a missing one; every link they and the role pages gain resolves inside `.koryph/`.
  (unconfirmed: the pages)
- [ ] AC18: the Claude Code baseline denies `koryph skill diff` and reading the waiting area,
  and `koryph doctor` requires both rules. (unconfirmed)
- [ ] AC19: in a clone and in a new worktree of a project with one skill, `.claude/skills` is
  a tracked symbolic link that resolves to `.agents/skills`, and git tracks each of the skill's
  files once.
- [ ] AC20: in a checkout without symbolic links `koryph doctor` fails and says so, and
  `koryph skill apply` is refused. (unconfirmed: the refusal by `apply`)
- [ ] AC21: where `.claude/skills` is a real directory, `koryph skill apply` is refused with
  the instruction of F2 and moves nothing. (unconfirmed)
- [ ] AC22: `koryph doctor` fails, naming the skill, when a fetched skill's content differs
  from its lock entry, when a lock entry has no folder, and when a skill exists and
  `.claude/skills` is missing or links elsewhere. (unconfirmed)
- [ ] AC23: a skill whose `name` is not its folder's name, or whose `description` is over
  1,024 characters, fails `koryph doctor`; descriptions over 8,000 characters together are a
  warning that fails nothing. (unconfirmed)
- [ ] AC24: `go list -deps` still shows no `net/http`, and no command other than those of F19
  and of [engine](engine.md) F9 runs `git` against another machine. (unconfirmed: the list)
- [ ] AC25: the binary's embedded files hold no skill and no source, `skill.sources` is empty
  by default, and this feature's code names no language, SDK, platform, publisher or skill.
- [ ] AC26: `koryph fmt` changes no file of a fetched skill, the commit guard refuses none for
  its format or width, and a plan's counted lines leave `.agents/skills/` out. (unconfirmed)
- [ ] AC27: a plan that deletes a skill's folder and its lock entry passes `koryph doctor`;
  one that deletes the folder alone fails it. (unconfirmed)

## Open questions

Each suggested default is what this spec proposes; none is agreed.

- **grok.** Does grok read the project's `.claude/skills/`, and through the link? Suggested
  default: the owner runs `grok inspect --json` once in a project with the link; if it does
  not, a second tracked link `.grok/skills` to the same directory. Reason: its page says it
  reads Claude Code's skills without naming the directory, and no session was run.
- **Hand-written skills and approval.** Does "every skill addition" cover a skill written by
  hand, and a removal? Suggested default: yes, by the paths of F5. Reason: a description is
  instructions to every session whoever wrote it, and one rule by path cannot be stepped
  around by copying a fetched skill in by hand.
- **Hand-written skills and the record.** Recorded, or only checked? Suggested default: only
  checked; an entry exists only when the skill has a watch. Reason: "picked up" means no
  registration, and a hash of the project's own text protects nothing a signed plan does not.
- **Commands.** Suggested default: the six of F18. `add` and `update` fetch and propose,
  `diff` is the approver's reading, `apply` places what was approved. Reason: `koryph outdated`
  and `koryph upgrade` split looking from moving the same way, and a fetch that must wait for
  an approval cannot also be the command that places.
- **The lock.** Where, and what per skill? Suggested default: `.agents/skills.lock`, with the
  fields of F12 and no date. Reason: it sits beside what it describes and outside the folder
  harnesses scan; a date in a tracked file makes merge conflicts and git history already has
  it.
- **The waiting area.** Suggested default: inside the clone's git directory. Reason: no harness
  scans it, a search of the working tree does not reach it, every worktree of the clone shares
  it, and `.koryph/` is rewritten at dev-shell entry.
- **What a source is.** One repository, or a whole organisation or host? Suggested default: one
  git repository's exact address, no pattern. Reason: a new repository under a trusted name is
  still unread; and `git` is the only fetcher koryph has, so a web address of a single file or
  an archive is not a source.
- **Agents and the fetch.** May an agent run `koryph skill add` itself, and may it read the
  waiting content? Suggested default: it may run `add` and `update`, and never reads what
  waits. Reason: the plan needs the pin, the command enforces the source list and places
  nothing a harness scans; a model that reads unapproved instructions is itself exposed.
- **When none fits.** Does the agent stop or go on? Suggested default: it goes on and reports
  the gap. Reason: a missing skill lowers quality but blocks nothing, and stopping would halt
  every plan in a new technology until an approver acts.
- **Which pages carry the instruction.** Suggested default: the shared rules own it; the
  planner prepares a missing skill's plan, the implementer reports the gap, the supervisor
  runs the check. Reason: one page owns each fact, and every harness reads the shared rules.
- **Staleness signals.** Suggested default: age, watch and source, as F14. Reason: each is
  mechanical and names no language; whether content is outdated needs a reader.
- **The age threshold.** Suggested default: 180 days, set by `skill.max_age`. Reason: a crude
  signal should be rare; no measurement backs the number.
- **Watches.** Who records what a skill watches, and is re-recording a value after a review a
  change that needs an approver's key? Suggested default: whoever adds the skill, with
  `koryph skill watch`; yes. Reason: the lock holds the pins, so one rule guards the file.
- **When the check runs.** Suggested default: never at dev-shell entry; the age and watch
  checks in `koryph doctor`; the source checks only in `koryph skill check`, which the
  supervisor runs when it starts a plan. Reason: entry and doctor make no network call today,
  and koryph is no daemon. A scheduled job on the remote is left out.
- **The check's exit status.** Suggested default: 0 whatever it reports, as `koryph outdated`.
  Reason: a stale skill is a prompt to read, not a failure. A scheduled job would want
  otherwise.
- **The link.** Who makes it, and what of a project that already has a real `.claude/skills/`?
  Suggested default: `koryph skill apply` makes it; `koryph doctor` fails when it is missing,
  a directory, a plain file or points elsewhere; a real directory is moved by hand in a plan.
  Reason: a tool that moves a project's files unasked is a migration path.
- **What a script is.** Suggested default: F8's definition. Reason: it needs no list of
  languages. It also refuses images and other binary assets, which the format allows.
- **Further refusals.** Suggested default: the keys of F8 and the hidden content of F10
  refused; HTML comments and addresses reported. Is Codex's side file `agents/openai.yaml`,
  which declares tool dependencies (read), refused too? Suggested default: yes, as a tool
  pre-approval.
- **Exceptions.** Must one give a reason? Suggested default: yes, as `[[harness.waive]]` does.
- **Limits.** Suggested default: F11. Reason: the format's limits decide whether a harness
  loads a skill at all; the budget figure is the smallest one documented.
- **The Claude Code baseline.** Should it set `disableSkillShellExecution` and deny an agent
  the waiting content? Suggested default: yes to both. Reason: the harness then enforces what
  koryph's checks can only detect.
- **Reviewer and auditor in Claude Code.** Their sub-agents have no Skill tool, so they cannot
  load a skill (read). Suggested default: leave as is until a review shows the lack.
- **Formatting and counting.** Suggested default: F21. Reason: a formatter that rewrites a
  fetched file breaks its hash, and a skill is not the project's product code.
- **Several skills in one plan.** Suggested default: allowed. Reason: each addition and update
  needs an approver, and one lock file means skill plans cannot run side by side.
- **Licences.** Fetched content keeps its publisher's licence. Suggested default: koryph
  records and judges nothing; the approver reads it in the diff.
- **Gates.** Should any target of this spec gate a merge or a release? Suggested default: none.

## Out of scope

- Native Windows and any checkout without symbolic links.
- A registry or marketplace, and searching for skills. (unconfirmed)
- Scanning as a trust decision: scanners, grades and a model that judges a skill.
  (unconfirmed)
- Deciding whether a skill's content is right or current. (unconfirmed)
- Skills in a harness's home or a user's own scope; koryph writes nothing there
  ([engine](engine.md) F12). (unconfirmed)
- Plugins, plugin marketplaces and MCP servers. (unconfirmed)
- Other tools' installers and their lock files. (unconfirmed)
- Signed skills: no publisher offers a signature (second-hand). (unconfirmed)
- Skill directories below the top of the project. (unconfirmed)
- Harnesses other than Claude Code, Codex and grok: several document `.agents/skills/` as a
  path they read, and none was run. (unconfirmed)
- A scheduled check on the remote. (unconfirmed)
- Skills koryph would ship for its own workflow. (unconfirmed)
- Licence compliance of fetched content. (unconfirmed)
