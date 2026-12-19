<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Running under Orca

[Orca](https://github.com/stablyai/orca) shows a plan's supervisor, its workers and its jobs as
terminals you can watch. What koryph needs from Orca, and why: the [Orca spec](../../specs/orca.md).
What the supervisor does there is its page, `.koryph/docs/orca.md` in your project. A step that
neither plan 0128's recorded run, on Orca 1.4.291, nor plan 0181's, on Orca 1.4.314, exercised is
marked planned. The [steward](config.md#starting-a-role) may start the supervisor for you and pass its questions on. Plan
0200's recorded run, on Orca 1.4.314, showed this ([Result](../../plans/0200-live-runs.md#result)).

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
3. With Orca running, run `koryph setup` in a clone; what it changes in Orca:
   [setup](install.md#setup-owner-once-per-clone). In plan 0181's recorded run it did so, and Orca
   kept the change over a restart ([Result](../../plans/0181-orca-third-run.md#ac19-1)).
   **Status:** planned: that Orca's settings window then shows no saving error.
4. In each clone, run `koryph doctor`: no line is `FAIL`; `orca:settings` may warn as
   [F15](../../specs/orca.md#install-check-and-enable) says, for another agent at full access.

## Enable a project

`clone` holds the clone's path.

1. `orca repo add --path "$clone" --json`, [UC2](../../specs/orca.md#uc2-enable-a-project)'s
   step 1, as plan 0123's first attempt ran it.
2. Start Claude Code in the clone once and answer its workspace-trust question, a step beyond
   UC2: a supervisor waits at that question in an untrusted clone, which no Orca command answers.
3. To see the plan's worktrees and workers in Orca's listings, with `id` the clone's in
   `orca repo list --json`:
   `orca repo set --repo "id:$id" --external-worktree-visibility show --json`.

## Start a supervisor

With the plan approved on `main` and `plan` its name:

```sh
orca terminal create --worktree "path:$clone" --title "sup-$plan" \
  --command "nix develop --command koryph role supervisor $plan" --json
```

Keep the `handle` it prints. A command the supervisor runs itself that the project's settings ask about waits on its terminal for your answer.

Never reopen a supervisor or worker with Orca's resume: start it again with `koryph role`. Orca's resume restarts the session without the role and its tool limits.

## The reviewer as a job

Set `orca.reviewer` as [configuration](config.md#the-users-settings) says.

## Steering

Orca takes a send only from a terminal of its own: run these inside a live Orca terminal, or pass
`--from` with that terminal's own handle. Mail the supervisor's own Run, the ID its
`orca orchestration run-create` returned in its terminal; another Run can have the same objective.
Wait until the supervisor is idle, then send.

```sh
run="<the run_ ID from the supervisor's run-create>"
orca terminal wait --terminal "$handle" --for tui-idle --json &&
  orca orchestration send --to "run:$run" --type handoff --subject "Report progress" \
    --body "Report where the plan stands." --json
```

In plan 0123's recorded run, such mail, sent from an Orca terminal the coordinator made for it as
a deviation, woke the idle supervisor, whose next turn read it first; that supervisor's plan said
how to treat the mail ([Result](../../plans/0123-orca-recorded-runs.md#result)).

Typing into the supervisor's terminal ([F9](../../specs/orca.md#the-supervisor-and-its-workers))
starts its next turn once the line reaches it, as in plan 0181's recorded run
([Result](../../plans/0181-orca-third-run.md#result), check 6). Check that the pane in front is the
supervisor's first: in plan 0128's the line went into a worker's terminal
([Result](../../plans/0128-orca-rerun.md#result), check 6).
