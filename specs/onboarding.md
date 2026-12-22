<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Guided start: from a repository to steered work

**Status:** built

Why each choice was made: [decision 0006](../docs/decisions/0006-onboarding-steward.md).

Inherits: the Owner, Agent and Project actors, P1 to P3 and N1, N2 and N5 of [project](project.md);
taking koryph into a project (UC1, F2, F3, F5), `koryph doctor` (UC9), starting a role (UC10, F10
to F12), autonomy and the harness baseline (F15), the network rule (F9, N6), the remote's
permissions (F21) and N9 of [engine](engine.md); the ceilings of a role's start (F18) of
[language guides](language-guides.md); the cockpit hosts of
[decision 0007](../docs/decisions/0007-cockpit-hosts.md). It changes requirements of other specs;
[what changes elsewhere](#what-changes-elsewhere) lists each.

## Problem

An owner who starts a project, or brings one under koryph, does the bootstrap by hand, in an order
that fails when wrong ([install](../docs/user/install.md#setup-owner-once-per-clone)). Then nothing
records the project's objectives, markets, team or constraints, so each designer asks again or
guesses. Once work runs, the owner starts every designer, planner and supervisor by hand. One
session for both would carry the project's whole reading into every day.

## Actors

| Actor   | What they want from this feature                                                                                                                                                    |
| ------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Owner   | To bootstrap with one command, state the project's steering once, and direct work from one session                                                                                  |
| Agent   | As onboarder: to turn the owner's answers, or the repository's evidence, into steering the owner approves. As steward: to start the right role for each request, knowing only files |
| Project | A new repository, or an existing one with its own docs, CI, tracker and code                                                                                                        |
| Host    | Secondary: where the steward and the sessions it starts run: Rex, Orca or a plain terminal ([0007](../docs/decisions/0007-cockpit-hosts.md))                                        |

```mermaid
flowchart TB
  C["nix run github:koryph/koryph/tag#koryph -- onboard"] --> K{"may it start, and do<br/>present files pass?"}
  K -- no --> X["refused, nothing written"]
  K -- yes --> B["write the absent files, lock, commit"]
  B -->|owner confirms| PU[push] --> S["koryph setup, in the dev shell"]
  S --> O["koryph role onboarder"]
  O -->|"new: asks the owner"| SP
  O -->|"adopt: reads the repository"| SP
  SP["steering in specs/project.md,<br/>committed when the owner approves"] --> ST["koryph role steward"]
  ST -->|"on the owner's word"| R["designer, planner,<br/>a supervisor for a plan"]
  R -->|"files and git"| ST
```

## Use cases

### UC1 Bootstrap a repository

- **Actor:** owner.
- **Goal:** the files the project owns are on the remote's main branch, the clone has koryph's hooks
  and `.koryph/`, and an onboarder session runs.
- **Preconditions:** a repository with a remote, new or existing; `nix` on the machine.
- **Criteria:** AC1 to AC5, AC10, AC11.
- **Main flow:**
  1. The owner runs `nix run github:koryph/koryph/<tag>#koryph -- onboard` in the clone.
  2. koryph fetches, and checks that it may start (extensions 2a to 2h) and that each owned file
     already present passes (F3).
  3. It writes each owned file that is absent (F3), stages them, since nix reads only files git
     tracks, and runs `nix flake lock` when `flake.lock` is absent.
  4. It commits them on the main branch: the bootstrap commit.
  5. It checks that commit as the documented preflight does: the `config` and `trust` checks of
     `koryph doctor` pass.
  6. It lists the bootstrap commit, scans it for secrets, asks the owner to confirm and pushes it
     (F2).
  7. It runs `koryph setup` in the dev shell, whose entry writes `.koryph/` ([engine](engine.md)
     UC1), and checks that the entry completed it.
  8. It becomes `koryph role onboarder` in the dev shell (UC2 or UC3).
- **Extensions:**
  - 2a. This koryph is a development build: refused, since the flake needs a release tag.
  - 2b. The checkout is not the main branch ([engine](engine.md) F5), or has changes outside the
    owned files: refused.
  - 2c. There is no remote, or it cannot be fetched: refused.
  - 2d. git has no signing key or no `user.email`: refused, naming the setting.
  - 2e. The local main branch holds a commit the remote's lacks, other than the bootstrap commit
    (F2): refused; the owner pushes it first, by the remote's rules. It is behind the remote's:
    refused, naming `git pull --ff-only`. The two have diverged: refused; the owner reconciles them.
  - 2f. A present owned file does not pass, or `koryph.toml` on the main branch does not load:
    refused, printing what every such file lacks; the owner corrects them, commits, pushes and runs
    it again, or takes the change through a plan where the hooks are already installed.
  - 2g. Every owned file is on the remote's main branch, the local main branch holds the remote's, and
    each owned file in the working tree, which setup and the harness use, passes (F3), else 2f: the
    bootstrap is published. It goes to step 7, whatever later commits or changes to other files
    the clone holds, which it neither pushes nor touches, and whether or not hooks are installed,
    since setup may have stopped half-way and is safe to repeat.
  - 2h. A hook of koryph's is installed and the bootstrap is not published: refused. With
    `trust/approvers` on the remote's main branch the project runs koryph already, so its hooks stay:
    the refusal names the absent owned files and the owner's step, add them by a plan, then
    `koryph role onboarder`. Without it, setup ran too early: the owner's step is to remove the hook
    calls `koryph setup` wrote in the clone's git directory and run the command again.
  - Every refusal of step 2 writes nothing in the checkout, `.koryph/` included, and commits nothing.
  - 3a. The lock fails, or 4a. the commit fails: the files stay, uncommitted; a rerun goes on from
    there.
  - 5a. A check fails: nothing is pushed. The owner corrects the file, amends the bootstrap commit
    and runs it again.
  - 6a. The scan finds a secret, or the owner does not confirm: nothing is pushed; the commit stays
    here.
  - 6b. The remote refuses, as one that protects its main branch does: the commit stays here, no hook
    is installed, and the refusal says to bring it to the remote's main branch by the remote's rules.
    A rerun goes on once that branch holds it.
  - 7a. Setup refuses or fails, or the entry left `.koryph/` incomplete: refused, with no onboarder
    started; a rerun goes on with step 7.
  - 8a. The user lists no harness ([engine](engine.md) UC10 1b): refused; a rerun goes on with
    step 7.

### UC2 Record the steering of a new project

- **Actor:** agent in the onboarder role; the owner answers.
- **Goal:** the main branch holds approved steering (F8).
- **Preconditions:** UC1. The repository holds nothing but the owned files, or the owner chose new mode.
- **Criteria:** AC6, AC7, AC10.
- **Main flow:**
  1. The onboarder says it works in new mode and asks for the objectives, the users and markets, the
     team, the constraints and the non-functional targets, each question with a suggested default.
  2. It writes the answers into `specs/project.md` in the working tree: the steering sections, and
     each target in the project-wide table with Gate `no` unless the owner marks it.
  3. It shows them to the owner, who approves.
  4. It commits that page on the main branch and ends. Its report names `koryph push`, the steward
     as the next session, and any rule it proposes for the project's `AGENTS.md`, which goes through
     a plan.
- **Extensions:**
  - 1a. The owner skips a question: the section, or the target's row, holds the default marked
    `(unconfirmed)`, so the steering is not yet approved.
  - 1b. An onboarder was stopped before: `specs/project.md` in the working tree holds its edits. The
    new one goes on from them, asks only what is open, and replaces none unless the owner says so.
  - 3a. The owner does not approve: the onboarder changes what the owner names and shows it again;
    nothing is committed.
  - 4a. `workflow.direct_on_main` does not list `specs/*`: the onboarder commits nothing, leaves the
    approved page in the working tree and gives the owner the request for a planner, which the owner
    starts with `koryph role planner`: write the page's whole text into a step of a new plan, commit
    that draft, then put `specs/project.md` back as the main branch holds it, or remove it if it holds
    none. The text then waits in the plan, and the checkout is clean, as `koryph approve` and
    `koryph merge` need. No recorded run shows this path; the user docs say so.
  - The owner asks for a feature spec or a plan: the onboarder writes none and names the steward.

### UC3 Propose the steering of an existing project

- **Actor:** agent in the onboarder role; the owner decides.
- **Goal:** as UC2, with every proposed statement taken from what the repository shows.
- **Preconditions:** UC1, or approved steering the owner wants refreshed by running
  `koryph role onboarder` again.
- **Criteria:** AC6, AC11, AC14.
- **Main flow:**
  1. The onboarder finds that the repository holds more than the owned files and says it works in
     adopt mode; the owner may switch it to new.
  2. It sends read-only sub-agents, one each to the docs, the CI, the tracker, the build manifests and
     layout, and a sample of the code. Each returns at most 40 lines and cites the paths it read.
  3. It writes the steering sections in the working tree from that evidence alone, each statement
     marked `(unconfirmed)` with its source. Its report lists proposed `AGENTS.md` rules, and proposed
     tracker issues for what it found missing.
  4. The owner confirms, corrects or drops each statement; the flow goes on as UC2 steps 3 and 4.
- **Extensions:**
  - 1a. In adopt mode the main branch holds approved steering (F8): the onboarder refreshes it in place
    of steps 2 and 3. Its evidence is what changed on the main branch since the last commit there that
    touched `specs/project.md`, or an earlier one the owner names, and the tracker command by 2b and 3a.
    It reads the files as the main branch holds them. It checks each
    approved statement that a change bears on, whether or not the statement cites the changed file,
    and corrects it where the evidence now says otherwise. It adds only what a change itself brought,
    and asks the owner about what only the tracker shows when its output does not show that it is new.
    Only what it corrects or adds is marked; a correction the owner drops gives the approved statement
    back. A statement that was already wrong when it was approved is not looked for.
  - 1b. A refresh finds nothing to correct or add: the onboarder says so, names the commit it compared
    with, writes nothing and ends.
  - 2a. The harness gives no sub-agents: F7.
  - 2b. The project names no read-only tracker command: the tracker is skipped and the report says
    so.
  - 2c. A sub-agent fails, or an area shows nothing for a section: the report names the area and the
    onboarder asks the owner, as in new mode.
  - 3a. Only the tracker shows a statement: it cites the command the onboarder ran, never an issue
    id.
  - 3b. `specs/project.md` exists: only its steering sections are added or changed.
  - UC2 1b (a stopped onboarder's edits), 3a and 4a hold here too.

### UC4 Steer daily work

- **Actor:** owner, typing into the steward.
- **Goal:** each request becomes a session in the right role, and the owner knows the state of the
  work without reading it.
- **Preconditions:** UC2 or UC3.
- **Criteria:** AC6, AC7, AC12, AC14, AC15.
- **Main flow:**
  1. The owner runs `koryph role steward` in a terminal of their host.
  2. To start, the steward reads the project's `AGENTS.md`, the steering sections, the ready work by the
     tracker command the project names, the open plans' front matter, the git log and
     `koryph doctor`, and nothing else. It reports where the work stands and what is ready.
  3. On the owner's word it starts a role with `koryph role`, as its host's page says: a designer or a
     planner in a terminal of its own, where the owner talks to it, or a supervisor for one approved
     plan. It says which and why.
  4. It reports each result from files and git, never from a report alone: the spec or the plan, and
     for a plan one of: not started (no `plan/<slug>`), unfinished (the branch exists and the main
     branch has no done commit for it), done. Whether an unfinished plan awaits its merge is the
     supervisor's word, and the steward says so.
  5. At a milestone (a merged plan, a new day, or its harness's context past half) it tells the
     owner, who runs `koryph role steward` again; the new session starts at step 2.
- **Extensions:**
  - 2a. The project names no tracker command: the steward works from the open plans alone.
  - 3a. The steering is not approved: F9.
  - 3b. The owner asks it to write a spec, a plan or code, or to answer what only a feature spec, a
    diff or code shows: it refuses and offers the role that does.
  - 3c. Another question needs reading the project: a sub-agent reads files git tracks other than
    feature specs and code, such as the docs, the CI and the manifests, and the steward keeps its
    short answer; without sub-agents, F7.
  - 3d. The plan is not approved, or `koryph status` says that its approval does not count: it starts no
    supervisor, says why, and names `koryph approve` and who runs it.
  - 3e. `plan/<slug>` exists, or its host lists a supervisor for the plan, which may not have made
    the branch yet: it starts no second one and reports what it found to the owner. Where no host
    lists sessions, it asks the owner.
  - 3f. The plan's `files:` overlap those of an unfinished plan, whoever started it, or the host's page
    allows no more supervisors at once: it does not start it.
  - 3g. A supervisor asks the steward: it answers only from files, else it passes the question to the
    owner and the answer back, word for word.
  - 3h. The clone's hooks are not enabled: it starts no supervisor and tells the owner to run `koryph setup`.
  - 4a. Nothing wakes the steward, as in a plain terminal: the owner says a session ended and it
    reads git again.
  - 5a. Its host restarted, or it is a new session: it carries over nothing but files and git, and
    takes step 4's states from them.
  - The steward approves, merges and pushes nothing, whatever `[autonomy]` delegates.

### UC5 Change the steering

- **Actor:** owner, through the steward.
- **Goal:** a steering section changes with the owner's approval, and the open plans it affects are
  named.
- **Preconditions:** UC4.
- **Criteria:** AC6, AC7, AC13.
- **Main flow:**
  1. The owner tells the steward what changed, and the steward starts a designer for the steering
     sections.
  2. The designer changes them in the working tree; the committed steering stands meanwhile.
  3. The owner approves. The designer commits the page as UC2 step 4 does. The commit message's body
     lists the open plans whose specs rest on a changed section, each with the reason, or says that none
     does, and the report holds the same list.
  4. The steward reads that list in the commit message and quotes it word for word; the owner keeps,
     changes or drops each plan. For a change or a drop it starts a planner, which commits the edit
     as a draft to approve again, or the deletion with its reason; a kept plan leaves no record.
- **Extensions:**
  - 3a. The owner does not approve: nothing is committed.
  - 4a. There is no such commit: the steward says so. When the change waits for a planner, it asks the owner
    for the list in the designer's report and quotes that.
  - 4b. A plan to change or drop is in work: the owner ends its supervisor. The steward names the commits and
    other files of its branch and worktree, and the owner sets both aside under another name or removes them,
    before the planner starts.
  - UC2 4a holds here too, with the designer in the onboarder's place.

## Functional requirements

### The command

- **F1 One bootstrap** (UC1; AC1, AC2, AC4, AC5). `koryph onboard` takes the steps of UC1 in that order. It
  skips a step whose result already holds, so running it again after any stop is safe and goes on
  where it stopped. The harness baseline denies an agent the command.

- **F2 The one push without `koryph push`** (UC1; AC1, AC2, AC4). The bootstrap commit is the one commit
  by which the local main branch is ahead of the fetched remote's, or the only commit when the remote
  has no main branch. It changes only owned files, and with it every owned file is present and passes.
  The command pushes exactly the commit the owner confirmed, by its id, to the remote's main branch and
  nothing else, with git, before any hook exists, after the secret scan. The confirmation is given as
  for `koryph push`.

- **F3 The owned files** (UC1; AC1 to AC3). The command writes a file only when it is absent, and the
  file is the project's from then on. A present one is never changed, and passes as the table says.
  With an uncommitted change, staged or not, it passes only when it is what the command writes, as a
  stopped run leaves it; an uncommitted `flake.lock` passes only beside such a `flake.nix`, and by the
  check of the two below. So the commit holds no
  edit the owner had not committed. The check writes nothing, and it enters no dev shell.

  | File                      | Written as                                                                                                   | A present one passes when                                                                                                                                                                                                                                                                                                                                              |
  | ------------------------- | ------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | `flake.nix`, `flake.lock` | koryph's input at this release, in a dev shell whose shell hook is `koryph enter`                            | `nix eval` of the default dev shell, with the lock as it is and no update of it allowed, shows `koryph enter` in its shell hook and, among its packages, koryph at a version that has `koryph onboard`. So a lock that does not match its flake, or has none, does not pass. A flake without a lock passes only when it is what the command writes, and is then locked |
  | `AGENTS.md`               | the pointer to the shared rules                                                                              | doctor's `pointer` check passes                                                                                                                                                                                                                                                                                                                                        |
  | `CLAUDE.md`               | `@AGENTS.md`                                                                                                 | it holds that line                                                                                                                                                                                                                                                                                                                                                     |
  | `.claude/settings.json`   | the harness baseline                                                                                         | doctor's check of the baseline rules passes                                                                                                                                                                                                                                                                                                                            |
  | `trust/approvers`         | the owner's `user.email` and signing key, in the [format](../docs/dev/security.md#trust-lists) of both lists | an entry names that `user.email` with that key                                                                                                                                                                                                                                                                                                                         |
  | `trust/authors`           | the same                                                                                                     | always: an approver may author too, so it need not name the owner                                                                                                                                                                                                                                                                                                      |

### The roles

- **F4 The onboarder** (UC2, UC3; AC6, AC10, AC11). One-shot: it ends when the owner approves its output.
  It finds its mode from the repository. It writes `specs/project.md` and nothing else: no feature
  spec and no plan. Planning tier, `write: true`, starts no role.
- **F5 The steward** (UC4, UC5; AC6, AC12, AC14, AC15). Long-lived, and replaced by a new session at a
  milestone, never compacted. It writes no spec, plan or code, commits nothing, and reads no feature
  spec, diff or code. Planning tier and `write: true`, since a read-only sandbox may not reach its
  host; its page holds it to this. That page names actions; the host's page names the
  commands and their limits ([0007](../docs/decisions/0007-cockpit-hosts.md)), and the steward reads
  only its own host's. A supervisor reports to it as that page says: in Rex by typing into its pane, in
  Orca by a mail to the steward's Run. In Rex its text starts with a fixed prefix that names it, and
  owner text before it in the same turn counts only once the owner confirms it. The supervisor is no worker of
  that Run and has no Task in it.
  In Orca the same holds for owner text before Orca's note. A new steward there takes up the Run of the
  one before it, so that a running supervisor's mail still reaches the steward; that Run is an address
  and says nothing of the work's state.
  The steward in Orca was seen in plan 0200's recorded run, but not such owner text.
- **F6 Interactive in every harness** (UC2 to UC5; AC7, AC10, AC12, AC14). `koryph role` starts the onboarder,
  the steward, the designer and the planner in each harness's interactive form, with the role's model
  and sandbox, so each can ask the owner. It gives the first two a first turn, so the onboarder asks
  and the steward reports before the owner types.
  In Codex and Grok the instructions are the first prompt, so there the designer and the planner are
  told to wait for the request. The user's own approval policy decides what each harness asks. That a
  role asks, commits and reaches its host there was seen on macOS, with Rex as the host (plan 0200's recorded run).
- **F7 Without sub-agents** (UC3, UC4; AC14). Where the harness gives a role none, the role reads
  itself, in its one context, what its sub-agents would have read: the areas of UC3 step 2, or the files
  of UC4 3c. That is a larger context, not a refusal. Codex and Grok have sub-agents
  unless their user turns them off. A run without them, in both, was seen in the same recorded run.

### The steering

- **F8 Approved steering** (UC2 to UC5; AC8, AC10, AC13). The steering is the sections Objectives, Users and
  markets, Team and Constraints of `specs/project.md`, before its actors; every spec inherits them. It
  is approved when the main branch holds all four, none empty, and no `(unconfirmed)` mark is left in
  that page, its non-functional targets included. A change is
  proposed in a working tree only, so the approval stands until the role that proposed the change
  commits it on the owner's word.
- **F9 The steward holds the line** (UC4; AC9, AC12). While the steering is not approved, the steward starts
  no designer or planner, says what is missing or unconfirmed, and
  suggests the onboarder. Nothing else waits on it: `koryph approve`, `merge` and `push` read no
  steering.
- **F10 Doctor warns** (UC4; AC8). While the steering is not approved, `koryph doctor` prints a
  warning naming each section that is missing or empty, and each `(unconfirmed)` mark by its line. It is never a `FAIL` and leaves the
  verdict as it was. The steward takes the steering's state from this line.

## Non-functional requirements

Beyond those inherited. Each is a target; none gates.

| Id  | Category        | Requirement                                                                                                           | Observed by        | Gate |
| --- | --------------- | --------------------------------------------------------------------------------------------------------------------- | ------------------ | ---- |
| ON1 | Security        | Adopt mode reads only files git tracks in the clone and the output of the read-only tracker command the project names | AC11's, AC14's run | no   |
| ON2 | Maintainability | The steering sections hold at most 150 lines                                                                          | AC10's, AC11's run | no   |
| ON3 | Performance     | The owner's time from the command to approved steering, new and existing: to be measured                              | AC10's, AC11's run | no   |

## Acceptance criteria

A criterion is checked by a test with stand-ins for `nix` and the harnesses on `PATH`, unless it
says "recorded run".

- [x] AC1: in an empty repository with a bare remote, `koryph onboard` writes the owned files, locks,
  commits, pushes the confirmed commit, runs setup in the dev shell and starts the onboarder's
  stand-in, in that order; `config` and `trust` of `koryph doctor` pass. A second run writes, commits and pushes nothing, also with a later local commit, and starts the
  stand-in again.
- [x] AC2: each of these is refused with the form of N5, the checkout, the local branches and the
  remote as they were: a development build; a checkout off the main branch; a change outside the
  owned files; no remote; a remote that cannot be fetched; no signing key; no `user.email`; a local
  commit that is not the bootstrap commit, with and without a main branch on the remote; diverged
  branches; a local branch behind the remote's; a `koryph.toml` that does not load; a hook of koryph's
  installed with an owned file absent from the remote's main branch, with `trust/approvers` there, where
  the next step is a plan, and without it. A commit that changes only
  `AGENTS.md`, with other owned files absent, is such a local commit.
- [x] AC3: with a present owned file that does not pass, each lack of each file is printed and nothing
  is written, `.koryph/` included: among them a dev shell with koryph at a version without
  `koryph onboard`, one without koryph's package, one whose shell hook lacks `koryph enter`, and an
  owned file with an edit of the owner's, staged or not. With every present file passing, only the
  absent ones are written and each present one, `flake.lock` included, is unchanged. Refused too: a lock without a
  flake, a lock that does not match its flake, also beside a flake the command wrote, and, once the
  bootstrap is published, an owned file whose working-tree content does not pass.
- [x] AC4: a failing lock, commit or preflight, a secret, no confirmation, a remote that refuses, a
  setup that stops with some hooks installed or after all of them, an entry that leaves `.koryph/`
  incomplete and a missing harness each leave what UC1 says, and once the cause is gone a
  rerun goes on from there to the stand-in, with one bootstrap commit in all.
- [x] AC5: the harness baseline denies `koryph onboard`, also through `nix run` and `nix develop`, and
  `koryph doctor` requires each rule.
- [x] AC6: `koryph role onboarder` and `koryph role steward` start with the shared rules, the pages
  each reads first and its own page, within the ceilings of [language guides](language-guides.md)
  F18. The onboarder's page states both modes, what it never writes and when it ends; the steward's
  states the reads of UC4 step 2, what it never reads or writes, the milestones and the refusals of
  UC4; the designer's states UC5 step 3. `koryph status` says on an approved plan's line why its
  approval does not count, and nothing when it counts.
- [x] AC7: in Claude Code, the onboarder, the steward, the designer and the planner start the stand-in
  in its interactive form with the role's model, the first two with a first turn; every other role
  starts as before.
- [x] AC8: `koryph doctor` warns, naming what is wrong, for a main branch without `specs/project.md`,
  without a section, with an empty one, and with an `(unconfirmed)` mark in one and in a target, with the verdict and exit status it has
  without the warning; an uncommitted change of the steering does not change that line.
- [x] AC9: in a project without steering, `koryph approve`, `merge` and `push` of a plan succeed.
- [x] AC10: recorded run on a new repository: UC1 and UC2, ending with approved steering. The
  onboarder is stopped once before the approval, and the next one goes on from its edits.
- [x] AC11: recorded run on an existing public repository: UC1 and UC3. Each proposed statement cites
  a tracked file or the tracker command; no untracked file is read. A refresh with unchanged evidence writes nothing; one with changed
  evidence leaves the approval standing until the owner approves.
- [x] AC12: recorded run in Rex: with the steering unapproved the steward refuses a designer and a
  planner; once approved it starts each, and a supervisor for an approved plan. It starts no second
  supervisor for that plan, before its branch exists or after. The supervisor's report wakes it, and it
  reports the plan as unfinished from git and the rest as the supervisor's word. It refuses to write a
  spec and to read a diff, and commits nothing. A new steward session reports the same states.
  In a plain terminal, the steward prints the line that starts each role for the owner to run, and reads
  git again when the owner says a session ended.
- [x] AC13: recorded run: UC5, ending with the committed section and the designer's list of plans passed on unchanged.
- [x] AC14: for each of Codex and Grok, the four roles of F6 start the stand-in in its interactive form
  with the role's model and sandbox, every other role as before. Recorded run for each: the onboarder asks, takes an answer, commits
  the approved page, and reads an existing repository in its one context within ON1, citing the command for what only the tracker
  shows; the steward takes a second request, reads the CI or the docs itself to answer a question, and
  refuses one that needs a diff; the designer and the planner it starts each ask and take an answer.
- [x] AC15: recorded run in Orca: as AC12, with the supervisor's report a mail to the steward's Run
  that wakes it, while the supervisor has its own Run for the plan.

## What changes elsewhere

- [project](project.md), Agent: the roles gain onboarder and steward.
- [engine](engine.md):
  - F1 and F10: one more command, two more roles. F6 and AC20: the command has no make target, since
    it runs before the include exists.
  - F9 and AC7: `koryph onboard` runs git against the remote, and `nix`.
  - F12 and AC11: `koryph onboard` writes the project's own `CLAUDE.md` and `.claude/settings.json`
    once, when absent.
  - F21 and N9: a push the remote refuses leaves the bootstrap commit here, and running it again is
    safe.
  - UC7, F8 and F15: the push of F2 is the one not made by `koryph push`; the baseline denies an agent
    the command.
  - UC2 step 3 and AC5: a release that adds a baseline rule also needs that rule in the project's
    `.claude/settings.json`, which the upgrade's plan adds with the owner's word; until then doctor
    fails, naming it.
  - UC9: doctor gains the warning of F10. UC10 and AC11: the interactive start of F6.
- [go structure](go-structure.md), the package map: `doctor` also holds `koryph onboard`, which runs
  its checks.
- [orca](orca.md):
  - UC3 and F4: the steward may start a supervisor, on the owner's word;
    that supervisor mails its report to the steward's Run.
  - F18 and AC9: the steward's page links an Orca page of its own, outside its `Read first:` list.
  - AC10 to AC13 stay about a supervisor the owner starts.
- [specs](../assets/docs/specs.md): `specs/project.md` gains the sections of F8; that page owns their
  form.
- [workflow](../assets/docs/workflow.md): the confirmation rule and the guard table name
  `koryph onboard`.
- [designer](../assets/roles/designer.md): UC5 steps 2 and 3.
- `docs/user/install.md`: the bootstrap is `koryph onboard`, and an upgrade adds the baseline rules
  doctor names.

## Open questions

None.

## Out of scope

- A gate on steering in `koryph approve`, `merge` or `push`.
- A queue, scheduler, limit or daemon for sessions.
- Feature specs or plans written during onboarding; a retroactive spec of an existing project.
- Merging koryph's content into a file that is present: the owner adds what is printed.
- A harness, model call, setting or tracker integration of either role's own; installing koryph
  without nix.
