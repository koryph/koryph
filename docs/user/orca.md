<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Running under Orca

[Orca](https://github.com/stablyai/orca) shows a plan's supervisor, its workers and its jobs as
terminals you can watch. What koryph needs from Orca, and why: the [Orca spec](../../specs/orca.md).
What the supervisor does there is its page, `.koryph/docs/orca.md` in your project. A step plan
0123's recorded run, on Orca 1.4.291, did not exercise is marked planned.

```mermaid
flowchart LR
  Y[you] -->|"settings, repo add, trust"| C[clone]
  Y -->|"orca terminal create:<br/>koryph role supervisor"| S[supervisor]
  S -->|"Orca terminals"| W["workers and jobs"]
  W -->|"questions, reports"| S
  Y -->|"mail to its Run"| S
```

## Set up your machine

1. Install Orca and its skills as [UC1](../../specs/orca.md#uc1-install-orca-and-check-it) says.
   **Status:** planned.
2. Set Orca and your `[orca]` settings as [configuration](config.md#the-users-settings) says.
3. In each clone, run `koryph doctor`: its `orca:settings` line is `ok` and no line is `FAIL`.

## Enable a project

Each step is [UC2](../../specs/orca.md#uc2-enable-a-project)'s; `clone` holds the clone's path.

1. `orca repo add --path "$clone" --json`.
2. Start Claude Code in the clone once and answer its workspace-trust question. **Status:**
   planned: the run saw a supervisor wait at that question in an untrusted clone, which no Orca
   command answers.
3. To see the plan's worktrees and workers in Orca's listings, with `id` the clone's in
   `orca repo list --json`:
   `orca repo set --repo "id:$id" --external-worktree-visibility show --json`.

## Start a supervisor

With the plan approved on `main` and `plan` its name:

```sh
orca terminal create --worktree "path:$clone" --title "sup-$plan" \
  --command "nix develop --command koryph role supervisor $plan" --json
```

Keep the `handle` it prints. The supervisor starts its workers and jobs in terminals of their
own. Commands the project's settings ask about, a `verify:` line the supervisor runs itself
included, wait on its terminal for your answer.

## The reviewer as a job

**Status:** planned. Set `orca.reviewer` as [configuration](config.md#the-users-settings) says.

## Steering

Orca takes a send only from a terminal of its own: run these inside a live Orca terminal, or pass
`--from` with that terminal's own handle. Wait until the supervisor is idle, then mail its Run,
the one in `run-list` whose objective is the plan's path; its next turn reads the message first.

```sh
orca terminal wait --terminal "$handle" --for tui-idle --json
orca orchestration run-list --json
orca orchestration send --to "run:$run" --type handoff --subject "$subject" --body "$body" --json
```

Typing into the supervisor's terminal: **Status:** planned.
