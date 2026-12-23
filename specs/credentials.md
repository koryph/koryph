<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Credentials: named actions that use them

Inherits: the Owner, Agent, Contributor and Project actors, P1 to P3 and N1 to N5 of [project](project.md).

**Status:** built, but for UC4 and F5, which are planned; AC11 is open.

## Problem

Projects create hosts, push images, deploy and open databases. Each needs a credential, and each project would invent its
own way to hold and pass it. Agents must do this work unattended, without koryph or the model being shown a value. People
keep their credentials in different vaults, so no project may depend on one of them.

## Actors

| Actor       | What they want from this feature                                             |
| ----------- | ---------------------------------------------------------------------------- |
| Owner       | To say once what agents may do with which credentials                        |
| Contributor | To run the same actions with credentials from their own vault                |
| Agent       | To run an allowed action by its name and learn whether it worked             |
| Vault tool  | The vault's own command line, such as `pass-cli`: gives a value to a command |

```mermaid
flowchart LR
  A[agent] -->|koryph use NAME| K[koryph]
  P[koryph.toml on main:<br/>command, files,<br/>credential names] --> K
  U[the user's own file:<br/>references and allowed actions,<br/>by project] --> K
  K -->|references, no value| V[vault tool]
  V -->|value| C[the action's command,<br/>in a clean copy of main<br/>and its dev shell]
  C -->|exit status; masked output<br/>only where allowed| A
```

## Use cases

### UC1 Define an action

- **Actor:** owner.
- **Goal:** the project states a command that needs credentials, by the credentials' names only.
- **Preconditions:** none.
- **Criteria:** AC1, AC2.
- **Main flow:**
  1. A plan adds the action to `koryph.toml`: its name, its command, every file of the project the command runs or
     reads as code (its scripts, their helpers, what the flake imports) and its credentials' names. A credential's name is
     that of an environment variable: capitals, digits and `_`.
  2. An approver checks that no such file is missing, and signs the plan's approval and merge ([engine](engine.md) F15).
- **Extensions:**
  - 1a. The entry holds a vault's reference, or anything else that is no such name: refused.
  - 1b. A file it names is not on the main branch: refused by `koryph doctor` and `koryph use`.
  - 2a. A plan already approved by a delegate touches a file that an action has come to name: its merge takes an
    approver's key.

### UC2 Connect a vault

- **Actor:** owner or contributor.
- **Goal:** each of the project's credential names leads to a value in this person's vault.
- **Preconditions:** UC1; the vault's own tool is installed and signed in with access to the one vault that holds these
  credentials.
- **Criteria:** AC3, AC4.
- **Main flow:**
  1. In their own file under `~/.config/koryph/` the person gives how their vault's tool runs a command, and for this
     project a reference for each name, the actions that may run, and those whose output may be shown.
  2. `koryph doctor` says which actions are configured and what is missing.
- **Extensions:**
  - 1a. Two projects use one name: each has its own references. The project is the
    clone, by its git directory, so its worktrees share one entry; another clone needs its own.
  - 2a. A reference leads nowhere, or the vault is locked: doctor cannot know, as it asks no vault. UC3 3a.

### UC3 Run an action

- **Actor:** agent, owner or contributor.
- **Goal:** the command ran with its credentials, and koryph showed no one a value.
- **Preconditions:** UC1, UC2.
- **Criteria:** AC1, AC5 to AC10.
- **Main flow:**
  1. The actor runs `koryph use` with the action's name.
  2. koryph takes the commit this clone knows as `origin`'s main branch, without fetching: its definition, a clean copy of
     its files and its dev shell. It prepares the dev shell before any credential is read.
  3. The vault's tool gives the values to the command, which runs there. From step 2 on nothing is the caller's: not their
     arguments, input, tools, settings location or environment, but for what the vault's tool needs to find its sign-in.
  4. koryph returns the command's status and removes the copy.
- **Extensions:**
  - 1a. The project has no such action, or this user has not allowed it: refused, whoever asks, also a person at a
    terminal, whom koryph cannot tell from an agent.
  - 1b. Arguments are given: refused; another variant is another action.
  - 1c. The project is not in the user's file, or the clone knows no main branch of `origin`: refused.
  - 1d. `origin` has moved since the last fetch: the action runs from the older commit, which koryph names.
  - 2a. A credential has no reference, or the vault's tool is missing: refused before anything runs.
  - 3a. The vault is locked or refuses, or the reference leads nowhere: the action fails, naming itself, and never waits
    for an answer.
  - 3b. The vault's tool can only print a value, as those of AWS Secrets Manager and OpenBao do: a process of its own reads
    the value and becomes the command.
  - 4a. All output, errors included, is dropped, and koryph says so, unless the user's file lets it be shown and the vault's tool masks it.
    For 3b it is always dropped.
  - 4b. The action is interrupted: the command is ended and the copy removed. Not after `kill -9`.

### UC4 The uses the owner named

- **Actor:** owner, who writes the action from the page's example (F5).
- **Goal:** each use follows the one standard.
- **Preconditions:** UC1, UC2.
- **Criteria:** AC11.
- **Main flow:** the page has an example for each.
  1. **Create a host:** the provider's tool gets a token. Its output may be shown, as it names the new host.
  2. **Push an image:** log in by standard input, push and forget the login, in one action. Its login file is in the run's
     private directory, which koryph removes with the copy.
  3. **Deploy:** the main branch goes to a destination fixed in the action.
  4. **Use a database on a host:** the client runs on this machine and logs in to the database through an `ssh`
     tunnel. The host runs nothing that holds the credential, but the database itself.
- **Extensions:**
  - A tool wants a file: the action writes it in the run's private directory.

## Functional requirements

- **F1 Two halves** (UC1, UC2; AC1 to AC4). The project's half names credentials and never says where they are. The user's
  half maps the names to references, by project, and never leaves their machine.
- **F2 No value in koryph** (UC3; AC5). koryph's own process, messages and files hold no value. The one exception is output
  the user allows (UC3 4a), which koryph passes on as the vault's tool masked it.
- **F3 Any vault, by its own tool** (UC2, UC3; AC6). koryph's code names no vault. The user's file gives the tool's command,
  and the page shows it for Proton Pass, 1Password, AWS Secrets Manager and OpenBao.
- **F4 Protected files** (UC1; AC2). While a project has an action, the files its actions name, `flake.nix` and
  `flake.lock` are protected paths under the rules of [engine](engine.md) F15.
- **F5 One standard page** (UC4; AC11). An installed page says how a project defines and uses credentials, with UC4's
  examples and how `ssh` uses a key from a vault's agent. The shared rules point agents to it.

## Known limits

- **koryph is a safe path, not a wall.** An agent runs as the user, so it can start the vault's tool itself. Harness rules
  discourage it. What it could then reach is limited only by the vault: a sign-in for one vault, with an end date.
- An action can reveal its own credential, and masking misses a value that is encoded or changed. The approver who signs
  the action checks for this.
- An action's `files` are what its author lists; koryph does not find a helper that is missing there.
- Any program running as the user can read a running command's environment and its files.

## Acceptance criteria

With stand-ins for the vaults' tools, unless one says otherwise.

- [x] AC1: an action runs with the pushed main branch's definition, files and tools while the caller's branch, its unpushed
  main and its environment each hold others.
- [x] AC2: without an approver's key, a plan whose `files:` could match a file an action names, `flake.nix` or `flake.lock`
  is refused at approval; one approved before the file was named is refused at merge; a change of such a file directly on
  the main branch is refused, and so is its push.
- [x] AC3: two projects with the same action and credential names each use their own reference; a worktree uses its clone's;
  a project not in the user's file is refused.
- [x] AC4: `koryph doctor` names a missing reference, file and tool, and starts no vault tool; a reference in `koryph.toml`
  is refused.
- [x] AC5: for both kinds of vault tool, and whether the command passes or fails, it receives its value, which is in no
  argument, environment, message or file of koryph's own process.
- [x] AC6: the same action runs through a tool that runs commands and through one that prints values.
- [x] AC7: a reference in the caller's environment, their input and another settings location reach neither the vault's tool
  nor the command.
- [x] AC8: an unknown action, one not allowed and one given arguments are refused, and nothing runs.
- [x] AC9: output and errors are dropped by default, shown where allowed for a tool that masks, and always dropped for a tool
  that prints values.
- [x] AC10: no copy and no private directory is left after an action passes, fails or is ended by a signal it can handle.
- [ ] AC11: against stand-in services, the page's examples give the new host's name, push the image and leave no login,
  deploy the chosen commit to its fixed destination, and log in to a database through a tunnel.

Checked once by hand before the release, outside these criteria: an action with Proton Pass, and one with a local OpenBao.

## Open questions

None.

## Out of scope

- Sending a credential to a compute host. The owner wants it possible where configured by name; it is built when a project
  has a use that a tunnel cannot serve. It needs an account on the host that no ordinary job uses.
- Creating, rotating or copying credentials; vault administration.
- Credentials of a deployed application at run time ([containers](containers.md)).
- Running agents under an account of their own.
