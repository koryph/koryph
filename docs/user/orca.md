<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Running under Orca

[Orca](https://github.com/stablyai/orca) shows a plan's supervisor, its workers and its jobs as
terminals you can watch. What koryph needs from Orca, and why: the [Orca spec](../../specs/orca.md).
What the supervisor does there is its page, `.koryph/docs/orca.md` in your project. The steps below
are those plan 0123's recorded run took, on Orca 1.4.291.

```mermaid
flowchart LR
  Y[you] -->|"settings, repo add, trust"| C[clone]
  Y -->|"orca terminal create:<br/>koryph role supervisor"| S[supervisor]
  S -->|"Orca terminals"| W["workers and jobs"]
  W -->|"questions, reports"| S
  Y -->|"mail to its Run"| S
```

## Set up your machine

1. Install Orca and set it as the spec's UC1 says. In your settings, turn on `[orca]`
   ([configuration](config.md#the-users-settings)), and set Orca's switch "Let coordinators
   approve worker permission prompts" to match `supervisor_approves`.
2. In each clone, run `koryph doctor`: its `orca:settings` line is `ok` and no line is `FAIL`.

## Enable a project

1. `orca repo add --path <clone> --json`.
2. Start Claude Code in the clone once and answer its workspace-trust question. A supervisor
   started in a folder Claude Code has not trusted waits at that question, and no Orca command
   answers it.
3. To see the plan's worktrees and workers in Orca's listings:
   `orca repo set --repo id:<id> --external-worktree-visibility show --json`, where `<id>` is the
   clone's in `orca repo list --json`.

## Start a supervisor

```sh
orca terminal create --worktree "path:<clone>" --title sup-<plan> \
  --command "nix develop --command koryph role supervisor <plan>" --json
```

Keep the `handle` it prints. The supervisor starts its workers and jobs in terminals of their
own. Commands the project's settings ask about, a `verify:` line
the supervisor runs itself included, wait on its terminal for your answer.

## The reviewer as a job

**Status:** planned

With `orca.reviewer = "job"` ([configuration](config.md#the-users-settings)) the supervisor runs
the reviewer as a [recorded job](jobs.md) instead of its sub-agent.

## Steering

Mail the supervisor's Run; its next turn reads the message first. Orca takes the send only from
one of its own terminals, so run it in one:

```sh
orca orchestration run-list --json
orca orchestration send --to run:<run> --type handoff --subject "<s>" --body "<b>" --json
```

Typing into the supervisor's terminal: **Status:** planned.
