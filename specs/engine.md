<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Engine: one Go tool that projects consume

Why each choice was made: [decision 0004](../docs/decisions/0004-engine.md).

Inherits: the actors, P1 to P3 and N1 to N5 of [project](project.md).

## Problem

The shell version of koryph (commit `bf21750`) copies its hooks, scripts and rules into every project and then needs a lock, checksums
and five commands to keep the copies honest. Its guards are shell, its CLI is Go, and some logic
exists in both. A project can edit what governs it, and a review found the copy machinery held
most of the defects.

## Actors

| Actor       | What they want from the engine                                                  |
| ----------- | ------------------------------------------------------------------------------- |
| Owner       | To decide what is built, merged and released, and to delegate steps safely      |
| Delegate    | To complete the steps the owner delegated, and no others                        |
| Contributor | To work in a clone with their own harnesses, guarded with no setup of their own |
| Agent       | To start in one role with everything it must know                               |
| Maintainer  | To change the engine without affecting a project until a release                |

```mermaid
flowchart LR
  K[koryph repository<br/>Go engine, signed release tag] -->|flake input,<br/>pinned by flake.lock| D[project dev shell<br/>koryph on PATH]
  D -->|each shell entry| G[.koryph/ generated, git-ignored<br/>rules, roles, docs]
  D -->|koryph setup, once| H[hook calls in the<br/>clone's git directory]
  H -->|git hooks call koryph hook| C[commit guards]
  D -->|koryph approve, merge,<br/>push, review, doctor| W[the workflow]
  P[project, tracked:<br/>koryph.toml, trust/, plans/,<br/>specs/, AGENTS.md pointer] --> C & W
  E[enhancement request<br/>in koryph's tracker] --> K
```

## Use cases

An extension that cites a requirement is stated there, once. **Criteria** names the
acceptance criteria that check the use case.

### UC1 Take koryph into a project

- **Actor:** each contributor; the owner for setup.
- **Goal:** `koryph` guards the clone, and nothing of koryph's is committed.
- **Preconditions:** the project's flake takes koryph at a release tag (F2).
- **Criteria:** AC1, AC2, AC21.
- **Main flow:**
  1. The contributor enters the dev shell, which has `koryph` on `PATH`. Entry writes
     `.koryph/` from the binary's embedded files and ignores it through the clone's
     `.git/info/exclude`.
  2. The owner runs `koryph setup` once in the clone. It writes the one-line hook calls
     into the clone's git directory, where every worktree runs them. With the owner's
     `orca.enabled` and `orca.configure` on, it then sets Orca's agent permissions
     ([orca](orca.md) F21).
  3. `git status` is clean.
- **Extensions:**
  - 1a. `.koryph/` is missing, another version wrote it or a file in it differs: entry
    rewrites it.
  - 1b. The hooks are not enabled: entry says so.
  - 2a. `core.hooksPath` points elsewhere: setup refuses.
  - 2b. The owner names the main branch to setup: F5.
  - 2c. Entry or setup runs again, after one that succeeded, with the same settings: nothing
    changes.
  - A harness must load a file: F12.

### UC2 Update koryph in a project

- **Actor:** contributor, through a plan.
- **Goal:** the project runs a newer release.
- **Preconditions:** UC1.
- **Criteria:** AC5.
- **Main flow:**
  1. A plan runs `koryph upgrade`, which moves the flake input to the newer tag (F2).
  2. The next dev-shell entry rewrites `.koryph/`.
  3. `koryph doctor` reports the new version. Nothing else is needed, unless the release adds a rule
     to the Claude baseline. Where users have Claude, the plan of step 1 then also adds that rule to
     the project's `.claude/settings.json`, on the owner's word, or waives it with a reason in
     `koryph.toml`. Until then doctor fails for them, naming it.
- **Extensions:** none known.

### UC3 Commit under the guards

- **Actor:** contributor or agent.
- **Goal:** only a change the workflow allows becomes a commit.
- **Preconditions:** the hooks are enabled (UC1).
- **Criteria:** AC2, AC3.
- **Main flow:**
  1. Git runs a hook (F1).
  2. The engine applies the guard rails (F8).
  3. The commit is made.
- **Extensions:**
  - 2a. A guard refuses: no commit is made, and the refusal has the form of N5.
  - 2b. The change adds or edits a file under `.koryph/`: refused.

### UC4 Approve a plan

- **Actor:** owner, or a delegate where `autonomy.approve` is `delegate`.
- **Goal:** the plan may be built.
- **Preconditions:** the plan is on the main branch.
- **Criteria:** AC14, AC29.
- **Main flow:**
  1. `koryph approve <slug>` makes a signed commit on the main branch that marks the plan
     approved (F14).
- **Extensions:**
  - 1a. The key that signs is a delegate's and the step is `owner`: refused (F15).
  - 1b. The plan's `files:` could match a protected path (F15): an approver's key in either
    mode.
  - 1c. The step fails or is interrupted: N9.
  - 1d. The plan's `verify:` is absent or is not a list of commands, each one string (an unquoted entry holding `: ` reads as a mapping): refused before anything is signed.
  - 1e. The plan's status is not `draft`: refused.

### UC5 Read a change before it merges

- **Actor:** anyone working in the clone.
- **Goal:** to see what a plan's branch would land, and its record so far.
- **Preconditions:** the branch `plan/<slug>` exists.
- **Criteria:** AC16, AC22, AC24.
- **Main flow:**
  1. `koryph review <slug>` prints the review card: the product, test and doc lines
     against the plan's size (F16), the product total (F23), the review's independence
     level (F13) and the note when one is given (F19).
  2. `koryph diff <slug>` shows the plan's change against the main branch side by side.
- **Extensions:**
  - 2a. No slug, on `plan/<slug>`: that plan's change and nothing else.
  - 2b. No slug, on the main branch: refused, naming the argument.

### UC6 Merge a plan

- **Actor:** owner, or a delegate where `autonomy.merge` is `delegate`.
- **Goal:** the reviewed change is on the main branch with its record.
- **Preconditions:** the plan is approved, its branch holds the change, and a review note is
  written by a reviewer of at least the project's independence level (F13); for 1k, only that the
  plan is done and its branch is left over.
- **Criteria:** AC14, AC17, AC22, AC23, AC24, AC29, AC30, AC32.
- **Main flow:**
  1. `koryph merge <slug> <note>` prints the review card (UC5).
  2. In owner mode the owner confirms.
  3. The main branch fast-forwards to the change, and a signed commit marks the plan done
     and carries the review record (F8, F14).
  4. The branch is deleted at the tip the merge read, and the worktree that has it checked out is
     removed first when it has no changes (F27).
- **Extensions:**
  - 1a. The product lines are over the plan's size: F16.
  - 1b. The product lines are over `refinement.size_cap` times the size: F17.
  - 1c. The note states no count of fix cycles, or more than `refinement.fix_cycles`: F18.
  - 1d. The review's independence is below the project's: refused (F13).
  - 1e. The note has a `Proposed, not built` part: F19.
  - 1f. The product total is over `refinement.ceiling`: F23.
  - 1g. The plan already has `status: done`, and its branch was deleted or its done commit records
    no `Branch:` that counts: refused, saying it is merged; with a branch left, the refusal names its
    deletion as the owner's (F27).
  - 1h. The branch is behind the main branch and its rebase stops at a commit that conflicts, but the
    whole change merges cleanly with the main branch: it is replayed as one commit, once that passes
    the commit guards; the merge says so on standard error and goes on, verifying that commit (F26).
  - 1i. The whole change conflicts too: refused, naming the conflicted files and `koryph rebase`
    (UC17). A rebase that fails without stopping at a conflict is refused in git's own words.
  - 1j. A rebase of the branch is in progress, or the branch moved since the merge read it: refused,
    checked again just before the main branch moves.
  - 1k. The plan already has `status: done`, and its branch is still at the tip its done commit
    records as `Branch:`: no note is needed, nothing is asked, and the branch is deleted as in 4,
    nothing else done. What keeps it, as in 4a and 4b or a rebase in progress, is refused, saying
    the plan is merged and why the branch is kept (F27).
  - 3a. The step fails or is interrupted: N9.
  - 4a. The worktree that has the branch has uncommitted or untracked changes, is the clone's own
    checkout, or git will not remove it, or a rebase of the branch is in progress: the worktree and
    the branch are kept, and a line on standard output names the worktree and why; the merge has
    landed and exits 0. `koryph merge <slug>` run again finishes once that is cleared (1k).
  - 4b. The branch moved after the merge read it: the branch and its worktree are kept, and the line
    says so; deleting it is the owner's.

### UC7 Push the main branch

- **Actor:** owner, or a delegate where `autonomy.push` is `delegate`.
- **Goal:** `origin` holds the main branch.
- **Preconditions:** the hooks are enabled.
- **Criteria:** AC4, AC14, AC29.
- **Main flow:**
  1. `koryph push` checks the range to be pushed (F8).
  2. It pushes the main branch.
- **Extensions:**
  - 1a. A commit in the range touches a file outside `workflow.direct_on_main` and is not
    followed by the signed done commit of the plan its `Plan:` trailer names: refused. That
    closes `git cherry-pick` and `git revert`. The commit is judged by the settings at its parent, so a later plan
    neither lifts nor adds protection for it.
  - 1b. A done commit in the range is signed by no approver or allowed delegate of the main
    branch at its `Base:`, where its merge checked it: refused. A key or a delegated step removed
    later leaves the records before it eligible; the owner resets the main branch before pushing
    to drop them.
  - 1c. `origin` cannot be fetched: refused below git's own output, which tells an unreachable origin from a rejected key.
  - 2a. The remote refuses: F21.
  - 2b. The step fails or is interrupted: N9.
  - The bootstrap commit is pushed by `koryph onboard`, before any hook exists, and by no
    `koryph push` ([onboarding](onboarding.md) F2).

### UC8 Release a project

- **Actor:** owner only.
- **Goal:** a signed tag for the version is on the remote.
- **Preconditions:** none.
- **Criteria:** AC15.
- **Main flow:**
  1. `koryph release <version>` signs the tag `v<version>` on the main branch.
  2. It pushes the tag.
- **Extensions:**
  - 1a. The signing key is not in `trust/approvers`, a delegate's included: refused (F20).
  - 1b. The project has a `VERSION` file and the version disagrees with it: refused.
  - 2a. The remote refuses the tag: F21, with no tag left here.
  - 2b. The step fails or is interrupted: N9.
  - An agent runs it: the harness baseline denies the command.

### UC9 Check an installation

- **Actor:** anyone working in the clone.
- **Goal:** to know whether the clone is set up correctly, and which koryph it runs.
- **Preconditions:** none.
- **Criteria:** AC6, AC11, AC14, AC17, AC18, AC19, AC21, AC26.
- **Main flow:**
  1. `koryph doctor` prints one status line for each check: the version in use, the hooks, the
     main branch and where its name came from (F5), the trust lists, `koryph.toml`, the
     project's skills ([skills](skills.md) F15), the skills of the plans not done and `[guides] off`
     ([language guides](language-guides.md) F16), the project's pointer to the shared rules, the
     harness baseline rules (F15), the review level the user reaches (F13), the product total
     (F23) and, with `orca.enabled` on, the user's Orca ([orca](orca.md) F15).
  2. Its verdict and exit status agree. It changes nothing; with Orca on it runs `orca`,
     `sqlite3` and `ps`, all on this machine.
  3. `koryph version` says where the binary came from (F4).
- **Extensions:**
  - 1a. A check crashes: its line is `FAIL` and the others still run.
  - 1b. A file under `.koryph/` was edited, deleted or added by hand: `FAIL`, naming it;
    the next dev-shell entry restores the directory.
  - 1c. The product total is over `refinement.ceiling`: F23.
  - 1d. A harness lacks a baseline rule a step set to `owner`
    needs (F15): `FAIL`, with the count of each kind; the missing rules the check still requires
    are listed above that line, one per line.
  - 1e. The project's steering is not approved: a warning naming what is missing or unconfirmed;
    the verdict is unchanged ([onboarding](onboarding.md) F10).

### UC10 Start a role in a harness

- **Actor:** contributor or agent.
- **Goal:** a session in the right harness and model, with that role's permissions, that
  starts with its instructions and its task in context.
- **Preconditions:** the user's settings list a harness (F11).
- **Criteria:** AC11, AC12, AC28.
- **Main flow:**
  1. `koryph role <role> [<plan>]` composes the role's instructions at that moment (F10, F25).
  2. It starts the role's harness in its place, as the settings give it: the model, that
     harness's own permission mechanism, and the instructions as text the harness loads
     itself.
- **Extensions:**
  - 1a. The user lacks the role's harness: the first harness they list, with a warning.
  - 1b. The user lists no harness: refused.
  - 1c. The role is reviewer or auditor: its harness is started so that it cannot write to the
    project, by that harness's own mechanism ([known limits](../docs/dev/security.md#known-limits)).
  - 1d. The plan does not exist, a project page of F25 cannot be read, or, for the implementer or
    the reviewer, a plan names a skill not installed or more than three
    ([language guides](language-guides.md) F13): refused, and no harness starts.
  - 1e. A plan is named: the text ends with the task: the plan's path, status and text as the
    main branch holds them, its spec, its branch, the worktree that holds the branch and the
    main branch.
  - 1f. `koryph brief <role> [<plan>]` prints the instructions and any task, not the first turn a
    start adds, and starts nothing.
  - 2a. The harness is Claude Code: the session also gets the roles this role starts that the
    settings run in Claude Code, each with its own composed instructions, as sub-agents. A
    role the settings run in another harness is started by its own `koryph role`. A read-only
    role started as a sub-agent runs under its parent session's settings, without the tools
    that edit.
  - 2b. A session started another way has no koryph role.
  - 2c. With `orca.reviewer = "job"`, a session gets no reviewer sub-agent, and with a plan as
    well the reviewer in Claude Code starts in its run-once form ([orca](orca.md) F13).
  - 2d. The onboarder, the steward, the designer and the planner start in their harness's
    interactive form, the first two with a first turn ([onboarding](onboarding.md) F6). That they
    work so in Codex and Grok was seen in the recorded runs of [onboarding](onboarding.md) AC14.

### UC11 Delegate steps

- **Actor:** owner.
- **Goal:** a delegate completes `approve`, `merge` or `push` without the owner at each one.
- **Preconditions:** none.
- **Criteria:** AC14.
- **Main flow:**
  1. The step is set to `delegate` under `[autonomy]` in `koryph.toml`, and the delegate's
     key is listed in `trust/delegates`, each through a plan an approver's key approves
     and merges (F15).
  2. From then on the delegate completes that step; an approval or a merge is signed with
     the delegate's key, and its commit says it was delegated (F14).
- **Extensions:**
  - 1a. The setting is not on the main branch: it changes nothing.
  - 2a. The step is still `owner`: `koryph doctor` requires the harness baseline's deny
    rule for it (F15).

### UC12 Run the engine's actions from make

- **Actor:** contributor.
- **Goal:** the project's SDLC actions sit beside its build targets.
- **Preconditions:** the project uses make.
- **Criteria:** AC20.
- **Main flow:**
  1. The project's `Makefile` includes the generated `.koryph/koryph.mk` (F6).
  2. Each workflow step is a make target, and the project extends `fmt` and `lint` with
     its own steps.
- **Extensions:**
  - 1a. The project does not include it: it has none of the targets, and every `koryph`
    command still works.
  - An agent runs the include's `approve`, `merge`, `push`, `release` or `setup` target:
    the harness baseline denies it as it denies the command (F15).

### UC13 Run a check on a compute host

- **Actor:** contributor or agent.
- **Goal:** a plan's check runs on one of the user's own hosts, for a platform they name.
- **Preconditions:** the user's settings name their hosts.
- **Criteria:** AC9, AC33.
- **Main flow:**
  1. `koryph remote` sends the committed work to a host and runs the named check there
     through its job script (F1).
  2. It returns the check's output and exit status.
  3. Given a directory the check writes, it brings that directory's files back, whether the check passed or failed,
     into the worktree's own git directory, where git tracks none and removing the worktree removes them.
- **Extensions:**
  - 1a. The host cannot be reached: refused, and nothing in the clone changes.
  - 1b. The history that would be sent holds a possible secret: refused, and nothing is sent.
  - 3a. The check wrote no such directory: the files of the last such run are replaced with none.
  - 3b. The directory is not one of the project's, cannot be read, or a link leads it out: refused, and the files of
    the last such run stay.
  - 3c. The files do not all arrive: those of the last such run stay, and the command fails.
  - Nothing on a host is relied on between runs: a run works on a fresh host and leaves
    nothing a later run needs.
  - No harness, model call or secret goes to a host.

### UC14 Keep code formatted and within the width

- **Actor:** contributor or agent.
- **Goal:** files are formatted and checked by the project's own tools, and no code line is
  too wide.
- **Preconditions:** `koryph.toml` names the project's tools (F24).
- **Criteria:** AC25, AC27.
- **Main flow:**
  1. `koryph fmt` runs the write command of each tool that has one, on the files its glob
     matches.
  2. `koryph lint` runs each tool's check command without writing, and checks the width of
     each code line (F22).
- **Extensions:**
  - 2a. A check fails, or a code line is too wide: refused, naming it.
  - 2b. A tool's command is not on `PATH`: refused, naming the tool.
  - 1a. `koryph fmt` is given paths: only the tools whose glob matches one of them run, and a
    tool without a glob is left out.
  - A file matches the glob of several tools: each gets it, in the order the entries are
    written.
  - An entry is malformed (F24): every command that reads the settings refuses, naming it.
  - A commit is made: the commit guard runs only the tools the project set to run there.
  - A fetched skill's files go to no tool, and the width check skips them
    ([skills](skills.md) F25).

### UC15 Change koryph itself

- **Actor:** maintainer.
- **Goal:** a change to the engine guards nothing until it is released.
- **Preconditions:** koryph's repository takes its own last release as a flake input (F7).
- **Criteria:** AC10.
- **Main flow:**
  1. The change is planned, built, reviewed and merged under the last release's guards.
  2. The maintainer releases (UC8), and a plan moves the flake input to the new tag (UC2).
- **Extensions:** none known.

### UC16 Audit a release

- **Actor:** agent in the auditor role.
- **Goal:** an independent read of the whole project before a release is adopted.
- **Preconditions:** the auditor runs read-only, in a different harness from the one that
  built the release.
- **Criteria:** none yet.
- **Main flow:**
  1. The auditor reviews the whole project and replies in the review's verdict format.
  2. Its gating findings start the release's fix cycles, each bound as a plan's are (F18).
  3. It returns what to delete or merge as the release's trim plan, which is bound as any
     plan is (F16, F19) and by no line count of its own.
  4. A project adopts the release when no gating finding is open beyond known limits the
     owner accepted.
- **Extensions:**
  - 2a. A fix of the audit is reviewed: the review belongs to the audit.

### UC17 Rebase a plan's branch

- **Actor:** owner, or a delegate where `autonomy.merge` is `delegate`.
- **Goal:** the plan's branch is on top of the main branch, each of its commits kept.
- **Preconditions:** the plan is approved and not done, its branch's commits pass the merge's
  commit checks, and the hooks are enabled in the clone.
- **Criteria:** AC31.
- **Main flow:**
  1. `koryph rebase <slug>` rebases the branch onto the main branch in the worktree that has it,
     commit by commit (F26).
  2. It prints the branch's new tip and the command that shows each commit against its old form.
- **Extensions:**
  - 1a. A commit conflicts: the rebase stops there and is refused, naming the commit and each
    conflicted file. The actor resolves each file, keeping both sides' intent, stages it, and runs
    `koryph rebase <slug>` again, which commits the resolution through the commit hooks with the
    commit's message and author and goes on; repeated until done.
  - 1b. A file is still unmerged, a change is not staged, or the index differs from a resolution koryph
    committed: refused, naming it, with the index and the files left as they are. A state koryph did
    not record when the rebase stopped, such as a commit made by hand, is refused, naming it, with
    `--abort` as the way out.
  - 1c. A resolution leaves its commit empty: the commit is dropped and a line on standard error
    says so. git itself drops a commit only when it becomes empty on top of the main branch, not one
    the main branch merely holds a copy of; no other commit is dropped.
  - 1d. `koryph rebase --abort <slug>`: the branch is as before the rebase; it needs neither the
    hooks nor a confirmation.
  - 1e. No worktree has the branch checked out: koryph adds one at
    `<parent of the clone>/worktrees/<slug>`, says where on standard error, and rebases there; a path
    already there is refused.
  - 1f. The worktree that has the branch has uncommitted changes: refused.
  - 1g. The branch is on top of the main branch already: nothing changes.
  - 1h. In owner mode the run that starts a rebase asks the owner to confirm, as a merge does
    (F15), before any worktree is made; a refusal changes nothing. A run that continues or aborts
    asks nothing.
  - 1i. The branch moved after the confirmation: refused, nothing rebased.
  - 1j. git fails without stopping at a conflict: refused in git's own words, with `--abort` as the
    way out.
  - 2a. Before the merge, the plan's `verify:` runs again and a reviewer reads each resolved commit
    and writes a new note naming the resolved files; that review is no fix cycle
    ([rebasing](../assets/docs/rebase.md)).

## Functional requirements

### Distribution

- **F1 One binary** (UC3, UC13; AC9). Every guard, check and workflow step is a `koryph` command
  written in Go. Git hooks are one-line calls to `koryph hook <name>`. `koryph help` prints every
  command, or one command's help, `koryph completion` a shell's completion script, and every
  command takes `-h` ([go structure](go-structure.md) F12 to F16). No shell or make logic
  ships, but for the completion scripts, the job script `koryph remote` runs on a compute
  host, which has no `koryph`, and the shell inside the Nix functions of the flake's lib
  ([containers](containers.md), [test tiers](test-tiers.md)), which run where a project's own
  build and tests do. `koryph onboard` bootstraps a repository
  ([onboarding](onboarding.md) F1).
- **F2 Distribution** (UC1, UC2; AC1, AC5). koryph is public. A project's flake takes it at a release
  tag (`github:koryph/koryph/<tag>`) and puts the package in its dev shell; `flake.lock`
  pins it. Updating koryph is updating that input, through a plan like any other change.
  Homebrew, apt and other package managers: **Status:** planned, for bootstrapping a project
  that has no flake yet.
- **F3 What a project tracks** (UC1; AC2). Only what it owns: `koryph.toml`, `trust/`, its plans
  and specs, its `AGENTS.md` (which points at the shared rules), its harness settings, and its
  skills in `.agents/skills/`, their lock `.agents/skills.lock` and the link `.claude/skills`,
  which a harness loads and dev-shell entry does not write ([skills](skills.md)).
- **F4 Provenance** (UC9; AC18). `koryph version` gives the version, the commit and its date, the
  hash of the source it was built from, the Go version, the system and the pinned nixpkgs
  revision. A build of uncommitted or unreleased source says so. It names no branch and no
  wall-clock time: a flake build sees neither.
- **F5 The main branch** (UC1, UC9; AC19) is the name the owner gave `koryph setup`, else the one
  `origin/HEAD` names in the clone, else `main`. Settings are read from it, and every guard,
  message and remote ref uses its name.
- **F6 Make include** (UC12; AC20). The generated `.koryph/koryph.mk` has one target for
  each command a person runs as a workflow step, and one for `koryph stats`, each a one-line call
  to `koryph`; `enter`,
  `role` and `hook`, which the dev shell, a harness and git run, have none. It is optional
  and holds no build target of any project. When a merge runs a plan's `verify:`
  commands in a worktree of its own, it writes `.koryph/` there first, as entry does, so a
  command that uses the include finds it. `koryph onboard` has no target, since it runs before the
  include exists.
- **F7 Self-hosting** (UC15; AC10). koryph's own repository takes its last release as a
  flake input, and its lock holds no release before that one. Its own
  `Makefile` has only the build targets the engine does not provide, beside the make include.

### Guards and the workflow

- **F8 Guard rails** (UC3, UC6, UC7; AC3, AC4). The guard rails keep the behaviour
  [workflow](../assets/docs/workflow.md) lists. One is added: `koryph merge` ends with a
  signed commit that marks the plan done and carries its review record (the note, the
  product, test and doc lines, the product total and the independence level), and
  `koryph push` checks each range for it. The one push `koryph push` does not make is
  `koryph onboard`'s, of the bootstrap commit ([onboarding](onboarding.md) F2).
- **F9 Network** (UC7, UC8, UC13; AC7). Only `koryph push`, `koryph release`,
  `koryph remote`, `koryph outdated`, `koryph upgrade`, `koryph stats`, `koryph skill fetch` and
  `koryph onboard` run `git` or `ssh` against another machine (N6); `koryph upgrade` and
  `koryph onboard` also run `nix`, which fetches the release, and `koryph use` runs it for the action's
  dev shell.

### Roles and harnesses

- **F10 Agents** (UC10; AC12). Each SDLC role is defined once in koryph: designer, planner,
  implementer, reviewer, auditor and supervisor, with more added by plan. A definition
  gives the role's purpose, capability tier, permissions, inputs, steps and output format,
  and links only to the shared rules and docs. It opens with what the role reads before it
  starts, each page by its installed path.
  - koryph composes a role's instructions when the role is started, from the pages the
    running koryph holds, in this order: the shared rules, the pages the role reads first,
    the role's page, then, for the supervisor of a user with `orca.enabled` on, one line
    stating `orca.supervisor_approves` ([orca](orca.md) F20); for the implementer and the reviewer
    started with a plan, the plan's guides after the shared rules and a line for each skill it
    names; for the planner, an index of the guides ([language guides](language-guides.md) F13,
    F14). Each page is there once, whole but for its front matter and licence
    lines, under its installed path; a relative link reads as the path from the project's
    top of the page it points to.
  - Nothing composed is written to disk, and no file repeats a page.
  - Two roles serve the owner directly: the onboarder and the steward
    ([onboarding](onboarding.md) F4, F5).
- **F11 Harnesses are the user's** (UC10; AC11). Which harnesses a user has (`claude`, `codex`,
  `grok`), the model each tier means in each, and which harness runs each role are that
  user's settings; a project lists none, so two contributors with different harnesses work
  on the same project. So are `orca.enabled`, off by default, which turns on `koryph doctor`'s
  lines for Orca ([orca](orca.md) F15), and `orca.reviewer`, which picks the reviewer's
  run-once form ([orca](orca.md) F13), and `orca.supervisor_approves`, on by default, which lets
  the supervisor answer its Orca workers' permission prompts ([orca](orca.md) F20), and
  `orca.configure`, on by default, which lets `koryph setup` set Orca's agent permissions
  ([orca](orca.md) F21).
- **F12 Harness files** (UC1, UC9, UC10; AC11). koryph writes no file for a harness, in the
  clone or in a harness's home: what a role needs in context reaches its harness in the
  arguments `koryph role` starts it with. The one exception is the project's own `CLAUDE.md` and
  `.claude/settings.json`, which `koryph onboard` writes once, when absent
  ([onboarding](onboarding.md) F3).
- **F13 Review independence** (UC5, UC6, UC9; AC17). A review has one of three levels, strongest
  first: `harness` (the reviewer runs in another harness than the implementer), `model`
  (the same harness, another model) and `session` (the same model, in a session that did
  not see the implementation). koryph derives the level from the user's settings.
  `review.independence` in `koryph.toml` on the main branch is the least a project accepts
  (default `session`): `koryph doctor` and the review card state the level a user reaches,
  the done commit records it, and `koryph merge` refuses a level below the project's.

### Trust and autonomy

- **F14 Signed steps** (UC4, UC6, UC11; AC14). An approval and a merge are signed commits. A key in
  `trust/approvers` always signs them; a key in `trust/delegates` only when the step is set
  to `delegate`, and the commit then says it was delegated.
- **F15 Autonomy** (UC4, UC6, UC7, UC9, UC11, UC12; AC14, AC20). `[autonomy]` in `koryph.toml` on the main branch sets
  `approve`, `merge` and `push` to `owner` (the default) or `delegate`. `koryph rebase` follows `merge`'s mode. A plan whose `files:`
  could match a protected path takes an approver's key in either mode: `koryph.toml`,
  `.agents/skills` itself, `.agents/skills.lock`, `.claude/skills`, `.gitattributes`, `.agents/.gitattributes` and the
  paths under `trust/` and `.agents/skills/`; in a project with an action, the files its actions name, `flake.nix` and
  `flake.lock` too ([credentials](credentials.md) F4). No
  protected path may change directly on the main branch, whatever `workflow.direct_on_main`
  lists. The harness baseline
  denies an agent `koryph approve`, `merge`, `rebase` and `push` and the make include's targets for
  them; `koryph doctor` requires each rule while its step is `owner`. The baseline denies an agent
  `koryph onboard` too ([onboarding](onboarding.md) F1), and `koryph host` with its make
  target, whatever `[autonomy]` delegates: the host pool is the owner's.

### Size, refinement and scope

- **F16 Size** (UC5, UC6; AC22). A plan's `size:` is its target in added lines of product code.
  The effective refinement settings ([defaults](../docs/user/config.md#koryphtoml)) name the globs of the project's tests, of its docs and of files that are
  not counted (lock and generated files); every other path a change touches is product.
  The card and the done commit give the three numbers. Tests and docs have no target: the
  reviewer judges each on what it covers. A change over its target merges only when the
  review note says what the extra product lines are for, which the reviewer has judged. No
  count alone refuses a test, a doc line or a needed fix. A fetched skill's files count as no
  product, test or doc lines ([skills](skills.md) F25).
- **F17 Over the cap** (UC6; AC22). Over `refinement.size_cap` times the target (default 2) the
  reviewer judges in its review whether each line over the cap is needed, and the change merges
  only with the owner's reason and an approver's key, never a delegate's.
- **F18 Refinement** (UC6, UC16; AC23). A fix cycle changes only what the accepted findings name, and
  the open findings fall with each cycle. A plan has `refinement.fix_cycles` cycles
  (default 3). The note states the cycles used; past the allowance, or for work after the
  findings reached none, it states the reason, the card warns, and the merge is accepted as
  the autonomy mode says. The audit of a release follows the same rules.
- **F19 Scope** (UC5, UC6; AC24). A change holds what its plan's steps and the spec require and
  nothing else. An idea beyond them is written in the note's `Proposed, not built` part,
  which the card shows and the done commit keeps for the owner; no agent builds or accepts
  it. A plan that removes a test names it with the reason.

### Release and the remote

- **F20 Release** (UC8; AC15). `koryph release <version>` works in any project koryph
  manages. Only the project's owner releases: the tag's signature must count for
  `trust/approvers` on the main branch, and `[autonomy]` has no key for it.
- **F21 Platform permissions** (UC7, UC8; AC15). Where an action ends on the project's remote,
  the remote's own permissions decide with koryph's: a branch or tag the platform protects
  is written only by a user it allows, and its refusal is koryph's refusal, leaving nothing
  half-done here. When the remote refuses the push of `koryph onboard`, the bootstrap commit stays
  here, and running the command again is safe ([onboarding](onboarding.md) F2).
  koryph asks the platform nothing itself. **Status:** planned: reading a
  user's platform role to decide an action that does not end on the remote.

### Width and the product total

- **F22 Width** (UC14; AC25). `koryph lint` refuses a line of product or test code wider
  than `lint.width` characters (default 120), so a count of lines cannot be met by packing
  them.
- **F23 Product total** (UC5, UC6, UC9; AC9, AC26). A project's product code is expected
  within `refinement.ceiling` lines, measured by git: the tracked files that no `refinement`
  glob names as tests, docs or uncounted, `plans/` and a fetched skill's files
  ([skills](skills.md) F25) left out. The review card, each merge
  record and `koryph doctor` report the total, as a warning past the ceiling; it refuses
  nothing.

### Project tools

- **F24 Pluggable tools** (UC14; AC27). A project plugs in its own formatters, linters and
  other tools for its languages and SDKs, each as one `[[tool]]` entry in `koryph.toml`: a
  name, a check command, and optionally a glob, a write command and whether it runs in the
  commit guard.
  - With a glob, koryph appends the matching files to the command and skips the tool when
    none match. Without one, it runs the command once, as written, at the top of the
    project.
  - `koryph fmt` runs the write commands. `koryph lint` runs every check command. The
    commit guard runs a tool only when its entry says so; by default a tool runs on
    `koryph lint` alone.
  - The project provides each tool in its own dev shell. koryph ships only its built-in
    formatters for shell, Nix and Markdown, and refuses, naming the tool, when a command is
    not on `PATH`.
  - A file goes to every tool whose glob matches it, in the order the entries are written.
  - A fetched skill's files go to no tool ([skills](skills.md) F25).
    The built-in formatters keep their own files and their place in the commit guard.
  - Refused, naming the entry: no name or no check command; two entries with one name; a
    glob with brackets; an entry set to run in the commit guard without a glob, because the
    guard holds only the staged files.
  - `[[tool]]` replaces `[[format]]`, which becomes an unknown key that `koryph doctor`
    reports.

### Project instructions

- **F25 Project instructions** (UC10; AC28). A project extends or replaces what a role is
  composed from, in `[instructions]` of `koryph.toml` on the main branch. With no table a
  role is composed from koryph's pages alone.
  - `all` lists project pages added for every role, after the shared rules. A role's name
    lists pages added for that role, after its page.
  - `replace` names a project page to use in place of an installed one: the shared rules, a
    role's page, a page a role reads first, or a guide's page
    ([language guides](language-guides.md) F17). A replaced role page keeps koryph's tier and
    permissions; the pages read first are those the replacement lists.
  - Each page is a tracked file of the project, read as the checkout holds it; what is read is a
    regular file inside the checkout, reached directly or through relative links that stay inside.
  - `koryph doctor` lists each addition and replacement, and fails for an entry that names no
    tracked file or no installed page; `koryph role` and `koryph brief` refuse while one does,
    or while a listed page cannot be read in the checkout.

### Rebasing

- **F26 Rebasing** (UC6, UC17; AC30, AC31). A branch behind the main branch is rebased commit by
  commit, so each commit reaches the main branch.
  - When that rebase stops at a commit that conflicts, but the branch's whole change merges cleanly
    with the main branch, three-way from their merge base, `koryph merge` replays it as one commit
    whose parent is the main branch's tip and whose tree is that merge's. Before the commit is
    made, the commit guards check it as on `plan/<slug>`: scope, author, secrets, format and the
    message. Its subject is the branch's first commit's; its body says why and lists the branch's
    subjects, oldest first; it carries each distinct trailer line of the branch's commits once,
    `Plan:` among them. Its author and dates are the tip's, so the same branch and main give the
    same commit and an owner's `CONFIRM` holds.
  - Otherwise `koryph rebase` rebases the branch in the worktree that holds it and keeps each
    commit, dropping only a commit that becomes empty. It commits a resolution through the commit
    hooks, with the stopped commit's message, author and trailers, and goes on only from a stop it
    recorded itself. Before the commit it records an attempt, a new id and the tree the index holds,
    and git writes that id into HEAD's reflog entry for the commit. A run that ended before it recorded
    the commit is continued by the next: while no resolution is recorded, it takes the commit at HEAD
    for its own when HEAD's last reflog entry moved HEAD from the stop to it under that id, its one
    parent is the stop and its tree the recorded one. A commit that fails with HEAD still at the stop
    voids its attempt; without a reflog no commit is taken for koryph's. Before it continues from a
    committed resolution, the index must equal that commit's tree.
  - Neither skips a commit guard, and neither signs anything. Neither locks: each checks the
    branch's tip again just before it changes a ref.

### Merged branches

- **F27 Merged branches** (UC6; AC29, AC32). The done commit records, as `Branch:`, the full id of
  the commit the branch pointed at when the merge read it, before any rebase. The merge deletes the
  branch only while it still points there and no rebase of it is in progress.
  - A worktree that has the branch checked out is removed first, by `git worktree remove` and never
    by force, when it has no uncommitted or untracked changes; files git ignores go with it, as git
    removes them. The clone's own checkout, and a worktree that holds the directory the command runs
    in, are never removed. Whatever keeps the worktree keeps the branch, and the line that says so
    names the worktree and what keeps it.
  - Run on a done plan, `koryph merge <slug>` needs no note and no key, asks nothing, signs nothing
    and leaves the main branch as it is. It reads the newest commit on the main branch's first-parent
    history that marked the plan done, changing its status line alone. That commit counts when the
    merge's own rules at its `Base:` accept its signature, as `koryph push` checks it, and a key in
    `trust/approvers` or `trust/delegates` on the main branch signed it. When it counts and records
    one `Branch:`, and the branch still points there, the branch is deleted as above; otherwise the
    run refuses, saying the plan is merged. With no `Branch:` that counts, the refusal names
    deleting the branch as the owner's step.
  - No lock: the rebase state, the worktree's checkout and the branch's tip are checked again just
    before each change. A change by another session in the moment after is a known limit; the done
    commit's `Branch:` keeps the tip.

## Non-functional requirements

Beyond those of [project](project.md). Each is a target. It gates only where the Gate column
says so.

| Id  | Category        | Requirement                                                                                                                                                                                                                                                                                                                                                            | Observed by                                                               | Gate |
| --- | --------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- | ---- |
| N6  | Security        | The binary holds no network client                                                                                                                                                                                                                                                                                                                                     | AC7, at the release audit                                                 | yes  |
| N7  | Reproducibility | Two builds of one commit are identical                                                                                                                                                                                                                                                                                                                                 | AC18, at the release audit                                                | yes  |
| N8  | Observability   | The record of who approved, merged and released is git history alone: the signed approval commit, the signed done commit with its review record, and the signed tag. No log is kept. koryph writes no log file: its progress and diagnostics go to standard error while a command runs and are kept nowhere. A job's record is that job's output, not a log of koryph. | not yet measured                                                          | no   |
| N9  | Reliability     | A step that changes the main branch, a tag or the remote either completes or leaves them as they were, and running it again is safe; but a refused push of `koryph onboard` (F21) leaves its commit here                                                                                                                                                               | tests of the cases found so far; not yet measured for an interrupted step | no   |

## Open questions

- UC16 has no acceptance criterion: nothing in the engine takes part in an audit.

## Acceptance criteria

- [x] AC1: a project whose flake takes koryph as an input has `koryph` in its dev shell; in a
  fresh clone the first shell entry writes `.koryph/`, `koryph setup` enables the hooks, and a
  second run of either, after one that succeeded with the same settings, changes nothing.
  Recorded run: [0132's Result](../plans/0132-fresh-project-findings.md#result).

- [x] AC2: after setup `git status` is clean, and no path under `.koryph/` can be committed.

- [x] AC3: every assertion of the shell version's workflow suite has a Go test of the same behaviour,
  but for the [assertions the engine drops](#assertions-the-engine-drops), and the tests pass
  on `aarch64-darwin` and `x86_64-linux`. **Status:** planned: `aarch64-linux`.

- [x] AC4: `koryph push` refuses a cherry-picked or reverted commit on `main` that touches a
  file outside `workflow.direct_on_main`, and a done commit no approver or allowed delegate of
  `main` at its `Base:` signed; a plan that replaces the key that signed its own done commit still
  pushes.

- [x] AC5: with the flake input moved to a newer tag, the next dev-shell entry rewrites
  `.koryph/` and `koryph doctor` reports the new version; nothing else is needed to update,
  but for a new rule of the Claude baseline where users have Claude (UC2).

- [x] AC6: `koryph doctor` changes nothing, reports a crashing check as `FAIL`, and its verdict
  and exit status agree.

- [x] AC7: the binary links no network client (`go list -deps` shows no `net/http`), and no
  command other than `push`, `release`, `remote`, `outdated`, `upgrade`, `stats`, `skill fetch` and `onboard` runs `git`
  or `ssh` against another machine; `upgrade` and `onboard` also run `nix`, which fetches the release.

- [x] AC8: the tests need no terminal, no network and no host configuration, and every clock
  they read is injected.

- [x] AC9: at the cutover no shell script or hook script ships but the job script
  `koryph remote` runs on a compute host, the only make file shipped is the optional include
  of one-line `koryph` calls, and the record states the product code's total.

- [x] AC10: koryph's repository runs on its own last release through its flake input, and its
  `flake.lock` holds no other release of koryph.

- [x] AC11: for each role and each harness in the user's settings, `koryph role <role> [<plan>]` starts that harness: a stand-in for it receives the shared rules, each page the
  role reads first and the role's page, each once, and with a plan the task of UC10 1e;
  `koryph brief` prints that text and starts nothing; a refusal starts no harness; the reviewer's and auditor's are started read-only by that harness's own permission
  mechanism; koryph writes no file for a
  harness in the clone or in a harness's home, but for the two `koryph onboard` writes once (F12); a role whose harness the user does not list runs in
  the first
  they list, with a warning. The four roles of UC10 2d start in their harness's interactive form.

- [x] AC12: every link in a role definition resolves inside `.koryph/`, and no role or shared
  rule tells an agent to use its memory for a rule. Each role's page names the project's
  `AGENTS.md`, `.koryph/AGENTS.md` and each page it works by, by installed path, before its
  first step; no link's text in a role or the shared rules is a path outside `.koryph/`.

- [x] AC13: neither the tree nor any commit reachable from the public `main` names a consuming
  project.

- [x] AC14: with `approve` or `merge` set to `delegate`, a key in `trust/delegates` completes
  the step and the commit records it; set to `owner`, that key is refused; a plan whose `files:`
  could match a protected path (F15) takes an approver's key in either mode; a setting that is not on
  `main` changes nothing; with `push` set to `owner`, doctor fails a harness that lacks the deny
  rule.

- [x] AC15: in a project that is not koryph, `koryph release <version>` pushes a tag signed by
  a key in `trust/approvers`; a delegate's key, a version that disagrees with the project's
  `VERSION` file, or a remote that refuses the tag ends in a refusal with no tag left here.

- [x] AC16: on `plan/<slug>`, `koryph diff` with no argument shows that plan's change against
  `main` and nothing else; on `main` it is refused, naming the argument.

- [x] AC17: a user with one harness who names different models there for the reviewer and
  the implementer reaches `model`, with the same model or one unnamed `session`, and with
  the reviewer in another harness `harness`; the card and the done commit state it; a project whose `review.independence` is
  above the user's level refuses the merge and `koryph doctor` fails, naming what is missing.

- [x] AC18: `koryph version` of the released package prints the version, commit, commit date,
  source hash, Go version, system and nixpkgs revision; a development build linked with a
  source hash prints that hash and that it is a development build; two builds of one commit
  are identical.

- [x] AC19: in a clone whose `origin/HEAD` names `trunk`, every command guards `trunk` and
  reads its settings there; a name given to `koryph setup` wins; with neither, `main` is used;
  `koryph doctor` shows the name and where it came from.

- [x] AC20: a project whose `Makefile` includes `.koryph/koryph.mk` runs each workflow step
  and `koryph stats` as a make target and extends `fmt` and `lint` with its own steps; a project that does not
  include it has none of the targets and every `koryph` command still works; the harness
  baseline denies an agent the include's `approve`, `merge`, `push`, `release`, `setup` and `host`
  targets as it denies the commands. `koryph onboard` has no target.

- [x] AC21: a file under `.koryph/` that was edited, deleted or added by hand makes
  `koryph doctor` fail naming it, and the next dev-shell entry restores the directory.

- [x] AC22: lines a change adds to paths under the tests, docs and uncounted globs never
  count against `size:`. A change whose product lines exceed `size:` is refused without the
  note's reason and merges with it; over `size_cap` times `size:` a delegate's merge is
  refused, and an approver's merges with a reason. The card and the done commit give
  product, test and doc lines.

- [x] AC23: a note stating more fix cycles than `fix_cycles` without a reason is refused; with
  one the card carries a warning and the merge follows the autonomy mode.

- [x] AC24: the card shows the note's `Proposed, not built` part, and a plan that removes a
  test without naming it fails review.

- [x] AC25: `koryph lint` refuses a code line wider than `lint.width`, and no line of the
  engine is wider.

- [x] AC26: `koryph doctor` reports the product total against `refinement.ceiling` as a
  warning that fails nothing.

### Assertions the engine drops

Each tested behaviour of the shell version that the engine does not have, so no Go test repeats
it.

| What the shell version tested                                                           | Assertions | Why the engine has none                                                                |
| --------------------------------------------------------------------------------------- | ---------- | -------------------------------------------------------------------------------------- |
| The review note stored as a git note that follows the rebase                            | 2          | The note is the done commit's body                                                     |
| The card's row of lines a change adds under a Known limits heading                      | 1          | Limits are stated in the review note                                                   |
| `make review OPEN=worktree`: a checkout with the merge's change staged, and its removal | 4          | `koryph diff` shows the change; no checkout is made                                    |
| `make setup` pointing `core.hooksPath` at `.koryph/hooks`                               | 1          | The hooks are installed in the git directory                                           |
| The shell helper that read path lists                                                   | 2          | The helper is gone                                                                     |
| `make merge` refusing outside the dev shell                                             | 2          | The binary needs no tool whose options differ by platform                              |
| The installed scripts working without the CLI                                           | 5          | Every action is the binary                                                             |
| `make repair` restoring the committed copy of `.koryph/`                                | 5          | `.koryph/` is generated and never committed                                            |
| The notice of a newer release, in doctor and at dev-shell entry                         | 4          | The engine makes no network call; the version is the flake pin                         |
| Doctor failing when `Makefile` or `flake.nix` no longer pulls in `.koryph/`             | 2          | The make include is optional and the flake imports nothing from `.koryph/`             |
| `make merge` refusing a plan that edits an installed file, with no ref moved            | 2          | A file under `.koryph/` cannot be committed, and `koryph doctor` reports a changed one |
| Doctor failing when `flock` is not on `PATH`, and the skip of that check                | 2          | The engine locks a slot itself and runs no `flock`                                     |

- [x] AC27: a `[[tool]]` entry's check runs on `koryph lint` and its write on `koryph fmt`,
  on the files its glob matches or once without a glob; the commit guard runs only a tool set
  to run there; a failing check and a command not on `PATH` are each refused, naming the
  tool; and `koryph doctor` reports a `[[format]]` entry as an unknown key.

- [x] AC28: with `[instructions]` on the main branch, the text a role starts with holds each
  page listed for every role and each listed for that role, once, and a replacement in the
  place of the installed page it replaces; pages listed for another role are absent;
  `koryph doctor` lists each addition and replacement and fails for an entry that names no
  tracked file or no installed page; a table on a plan's branch alone changes nothing.

- [x] AC29: `koryph approve` refuses a plan whose `verify:` is absent, a single string or a list holding an entry that is not a string, with the main branch unchanged, and approves one whose entry holding `: ` is quoted; `koryph merge` of a plan with `status: done` is refused saying it is merged, with its branch deleted, or checked out where its done commit records no Branch:, while a slug with neither plan nor branch still gets the missing-branch refusal, as does a draft plan with no branch; and a `koryph push` whose fetch of `origin` fails shows git's output above its refusal.

- [x] AC30: a merge of a branch behind the main branch, of three commits whose middle one conflicts
  when rebased while the whole change merges cleanly, says on standard error that it replays the
  change as one commit, runs `verify:` on that commit's tree, and leaves on the main branch that
  commit, with F26's subject, body and trailers, then the done commit; a second run with `CONFIRM`
  set to the id the first printed merges in owner mode. The same replay whose merged content fails a
  commit guard, which none of the branch's commits fails, is refused. A rebase that fails without a
  conflict is refused in git's words, with no replay. A branch whose whole change conflicts is
  refused naming the file and `koryph rebase`, with the main branch and the branch unchanged; a
  merge while the branch is being rebased is refused.

- [x] AC31: `koryph rebase` refuses an unapproved plan or a branch commit the merge would refuse,
  and, without the hooks, every run but `--abort`; it refuses a worktree with uncommitted changes;
  in owner mode a refused confirmation leaves every ref and worktree unchanged; with no worktree
  holding the branch it adds one at `<parent of the clone>/worktrees/<slug>` and says so. At a
  conflicting commit it stops with status 3, naming the commit and the file; run again it refuses a file
  unmerged, a change not staged, or a change staged after a resolution koryph committed, naming it and
  leaving it as it is, and a staged path outside `files:` is refused by
  the commit guard as on `plan/<slug>`; a staged resolution is committed with the commit's message,
  author and `Plan:` trailer and the rebase goes on to the next conflict; a resolution koryph committed
  before a run was interrupted, also before it recorded the commit, is continued and kept once as made;
  a commit made by hand during the rebase, also one matching an attempt koryph recorded or made under an
  attempt the hooks refused,
  and a git failure that is no conflict, are refused naming the state, with `--abort` as the way
  out; a resolution that empties its commit drops it with a
  line on standard error; at the end each other commit is kept on top of the main branch and the
  `git range-diff` command is printed; `--abort` puts the branch back at its tip. `koryph doctor`
  requires the baseline's four rules for `koryph rebase` and `make rebase` while `merge` is
  `owner`, and none of them while it is `delegate`; the baseline holds all four.

- [x] AC32: a merge whose branch is checked out in a worktree with no changes removes that worktree
  and deletes the branch, and its done commit records the branch's tip before the rebase as
  `Branch:`; with an untracked file in that worktree the merge lands with status 0, and the worktree
  and the branch are kept, the line on standard output naming the worktree and the file; a branch
  checked out in the clone's own checkout is kept, the line naming it. Run again on that done plan
  once the worktree is clean, `koryph merge <slug>` without a note removes the worktree and deletes
  the branch, the main branch unchanged; a leftover that moved from its recorded tip, or that is
  being rebased, is refused with status 3 and kept; a done commit without `Branch:`, one unsigned,
  and one signed by a delegate the merge did not allow, each keep the refusal that the plan is
  merged, naming `git branch -D plan/<slug>` as the owner's.

- [x] AC33: `koryph remote` given a directory brings its files back from a host when the target fails and returns the
  target's status; they replace the last such run's only once all have arrived; a directory outside the project, by its
  name or through a link, is refused, and a name in the returned archive that leaves the destination is not written.

## Out of scope

- Package-manager builds outside Nix.
- Running jobs under Orca, which has its own spec; queueing or scheduling harness sessions.
- Containers and test tiers ([containers](containers.md), [test tiers](test-tiers.md)).
- Windows, a later goal ([project](project.md)).
