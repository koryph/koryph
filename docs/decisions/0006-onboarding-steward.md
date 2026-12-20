<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0006: An onboarder and a steward, steering in `specs/project.md`, one bootstrap command

**Date:** 2026-12-18 · **Status:** accepted (owner, 2026-12-18). The choices
below are the owner's, of 2026-12-10, 2026-12-11 and 2026-12-18. Behaviour is in the
[onboarding spec](../../specs/onboarding.md).

## Context

A project comes under koryph by a bootstrap done by hand, whose order matters
([install](../user/install.md#setup-owner-once-per-clone)): the owned files are committed, checked
and pushed before `koryph setup`, because the hooks then refuse such a commit. After it, nothing
records the project's objectives, markets, team or constraints, so each designer asks again or
guesses, and the owner starts every designer, planner and supervisor by hand.

Research of current tools found that onboarding is everywhere a one-shot step whose only output is
files the owner reviews; that later sessions start fresh and read them; that a session holding
unrelated context gets worse; and that for existing code a few rules taken from evidence beat a
retroactive specification.

```mermaid
flowchart LR
  C[koryph onboard] --> O[onboarder] -->|owner approves| P[steering in specs/project.md]
  P -->|read at each start| S[steward] -->|koryph role| R[designer, planner,<br/>supervisor of a plan]
  S -.->|milestone: a new session| S
```

## Decided by the owner

| Choice                                                                                                                                                                       | Instead of                                                     | Why                                                                                              |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| Two roles in the same harness: a one-shot **onboarder**, for a new or an existing project, and a long-lived **steward** the owner types into                                 | one role for both; neither                                     | Onboarding reads a lot once; a cockpit that keeps it starts each day with stale context          |
| The steward starts designers, planners and supervisors, writes no spec, plan or code, reads no feature spec, diff or code, and restarts at milestones                        | a cockpit that designs or reviews                              | Its context stays small and its state stays in files any session can read                        |
| Steering lives in `specs/project.md`                                                                                                                                         | a steering file or directory of its own                        | Every spec already inherits that page                                                            |
| One command writes the owned files, commits and pushes them, runs setup and starts the onboarder                                                                             | the documented order done by hand                              | The order fails when wrong, and a stop half-way must be resumable                                |
| The command may lock the flake, push the bootstrap commit, and write `CLAUDE.md` and `.claude/settings.json` once, when absent                                               | the owner doing each by hand                                   | Each is part of the safe order, and each file is the project's own                               |
| The steward refuses design and planning until the steering is approved; doctor warns; approve, merge and push have no gate                                                   | a hard gate; no check                                          | Work starts in the cockpit, so it holds the line; a gate would block projects that never onboard |
| The steward's page names actions; each host's page names the commands ([0007](0007-cockpit-hosts.md))                                                                        | a steward written for one host                                 | One page serves every host                                                                       |
| Under Orca a supervisor mails its report to the steward's Run (2026-12-18; it replaces the choice of 2026-12-10)                                                             | a supervisor as a worker of the steward's Run, with a fallback | No untested nesting and one path; Rex works the same way                                         |
| The steward is `write: true`, held by its page                                                                                                                               | a read-only steward                                            | A read-only sandbox may not reach its host                                                       |
| Both roles run in every harness, interactively; without sub-agents the role reads for itself. A designer and a planner start interactively in every harness too (2026-12-18) | one harness only; the run-once start of Codex and Grok         | A larger context is better than a refusal, and all four talk with the owner                      |

## Alternatives considered

| Alternative                               | Why not                                                                                                            |
| ----------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| One router role for setup and every day   | One live session carries the reading of an existing project into every day                                         |
| An onboarder only                         | The owner still starts every session, and none reads the state of the work for them                                |
| The supervisor steers                     | It reads its plan's diff; a cockpit over many plans would hold the code of all                                     |
| A bootstrap script or template repository | It copies koryph's content into projects, which [0004](0004-engine.md) ended, and cannot check an existing project |

## Consequences

- The engine gains one command, two role pages, an interactive start and one doctor warning. The
  [spec](../../specs/onboarding.md#what-changes-elsewhere) lists each change to another spec.
- One push is not made by `koryph push`. It carries one commit, which changes only owned files, before
  any hook exists, after the scan and the confirmation the later ones get. A remote that refuses it
  leaves that commit here, and running the command again goes on from there.
- Nothing of koryph's is committed, so this is not the `koryph init` that [0004](0004-engine.md)
  retired: it leaves no copy to keep in step.
- The steward's limits are instructions, not a sandbox, and an owner who starts a designer directly
  is not stopped.
- The baseline gains rules against `koryph onboard`, so `koryph doctor` fails in each project already
  under koryph until its upgrade's plan adds them to `.claude/settings.json`. Engine AC5 changes to
  say so.
- The first release with the guided start claims it with Claude Code, in a plain terminal and in Rex.
  The recorded runs of [0200](../../plans/0200-live-runs.md#result), after that release, showed the
  steward in Orca and the four interactive roles in Codex, on macOS. The interactive start in Grok exists; its
  recorded run is planned, and no page promises that a role works there until it has passed.

## Checked against 0001

- **Reuse.** Terminals, waking and display are the host's, the harness's sub-agents read, git holds the
  state, and `koryph doctor` says whether steering is approved. No queue, scheduler, daemon or panel.
- **Every new mechanism needs a plan and a record.** This is the record; the plans follow.
- **Utilisation is not the goal.** The steward starts work only on the owner's word, and never a plan
  whose `files:` overlap one in work.
- **Generic.** The steering is each project's own; koryph ships the names of its sections and the role
  pages.

## Revisit when

- A recorded run shows that the steward is not woken on a host whose page says so, or that its context
  does not stay small between milestones.
- Designers of an onboarded project still ask what its steering should answer.
- A host or a harness offers onboarding or a cockpit koryph can reuse.
