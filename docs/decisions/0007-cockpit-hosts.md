<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0007: Cockpit hosts: the steward acts, a host page names the commands

**Date:** 2026-12-10 · **Status:** accepted (owner, 2026-12-10; amended 2026-12-11 and 2026-12-18).

## Context

The cockpit (the steward the owner types into, and the sessions it starts) needs seven actions of
its host: start a role, hand over a task, steer, wake, observe, wait for an exit, address a
session. The onboarding draft wrote them as Orca commands; the Rex spike
([0121](../../plans/0121-rex-cockpit-spike.md)) and Orca's recorded runs
([0123](../../plans/0123-orca-recorded-runs.md)) recorded each host's side. The steward role came
later, with plan [0188](../../plans/0188-onboarder-steward-roles.md).

```mermaid
flowchart LR
  SP["the steward's page: actions"] --> A{"its host"}
  A -->|Orca terminal| O[".koryph/docs/orca-steward.md"]
  A -->|Rex pane| R[".koryph/docs/rex.md"]
  A -->|plain terminal| T[".koryph/docs/terminal.md"]
  D["decision 0007"] -.->|"what each run showed"| O & R & T
```

## Decided by the owner

| Choice                                                                           | Instead of                      | Why                                                                                                                      |
| -------------------------------------------------------------------------------- | ------------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| The steward's page describes actions; one short page per host names the commands | a steward page written for Orca | one role page serves every host; a host changes only its page                                                            |
| No host is required; every host is optional and none is preferred                | Orca as the cockpit             | koryph already works without Orca ([0002](0002-orca.md)); supporting several keeps koryph generic while none is required |

The owner's answers of 2026-12-11: Rex is a host on the record of the owner's two typed requests
([0127](../../plans/0127-cockpit-hosts.md)'s Precondition, recorded in
`research_notes/Rex cockpit spike/check_2_owner.md`); one supervisor at a time is a limit on both
Rex and Orca until a recorded run shows two; under Rex, a supervisor wakes the steward by typing
its report into the steward's pane, and the steward re-reads git and never trusts the report.

## What each recorded run showed

| Host           | Recorded run                                                                                                                                                                                                                        | Passed                                  | Failed or not run                                                                                                                                                                                                                                                                                                                                                                                                  | Consequence                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| -------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Rex            | [0121](../../plans/0121-rex-cockpit-spike.md); Rex 1.0.2-preview.2 (API 37), Claude Code 2.1.341, koryph 0.3.0; stand-ins (`koryph role planner` as the steward, `koryph role supervisor`), the owner's requests sent by the runner | musts 1, 3a, 3b, 6a, 6c, 8a; 3c, 4a, 4b | Of its musts, checks 2 and 7 failed: the owner typed nothing (2), and two reports were never sent at once (7); 6b not run, by the owner's choice. Observed: a supervisor's report sent with `--submit` woke an idle steward stand-in as a user turn within 7 s, idle or after 30 min idle (3a, 3b); in a runner simulation a report sent over unsent text was glued to it and submitted (3d); recorded as evidence | Check 2 is met by the owner's two requests typed into the steward stand-in's pane, recorded in `research_notes/Rex cockpit spike/check_2_owner.md` ([0127](../../plans/0127-cockpit-hosts.md)'s Precondition) with Rex 1.0.2-preview.2 (API 37), Claude Code 2.1.341 and koryph 0.3.0, and its outcome as recorded there: both answered, the harness still live, each request's `program_status` after it `done` (after the first, read from the pane's turn marker, the record's stated gap); so Rex is a host; for 7, one supervisor at a time, as for Orca. Nothing more                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| Orca           | [0123](../../plans/0123-orca-recorded-runs.md); Orca 1.4.291, Claude Code 2.1.341, koryph 0.3.0 at `0198276`; a supervisor, not the steward, driven by a coordinator agent                                                          | 1, 2, 4, 7b, 10, 14, 17, 20             | 3, 5, 6, 7a, 8, 9, 11, 12, 13, 15, 16, 18, 19. It ticked no criterion; [0181](../../plans/0181-orca-third-run.md) later ticked orca AC10 to AC13 and AC17, with evidence carried from [0128](../../plans/0128-orca-rerun.md)                                                                                                                                                                                       | start: `orca terminal create … --command "nix develop --command koryph role supervisor <plan>"`, 7 launches; hand over: `task-create` and `worker-start` reached a worker's first turn in 1.9 s; steer (check 6 failed): a send from outside Orca was refused, mail to `run:<id>` from the coordinator's own Orca terminal woke idle A, which acted on it, and typing into the supervisor was not exercised; wake: `ask`, `escalation`, `worker_done` and a handoff woke the supervisor within 1 s, a worker's `status` mail and a supervisor's own permission prompt woke no one; observe: screen and transcript reads, `worker-list`, git and koryph's job records followed every step, and Orca's `exitCode` 0 for a job recorded as 1 makes the record the result; wait: only readiness (`terminal wait --for tui-idle`) and worker-mail waits (`check --wait`) ran, no wait for an exit; address: handles and `run:`/`dispatch:` selectors stayed stable. Two supervisors live at once were not reached (16), so one supervisor at a time |
| Plain terminal | No recorded run.                                                                                                                                                                                                                    |                                         |                                                                                                                                                                                                                                                                                                                                                                                                                    | Its page names only what koryph does without a host (`koryph role`, `koryph job`, git); nothing wakes the steward, and the owner relays each report                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |

## Consequences

- A new claim about how a host carries a cockpit action states only what a recorded run showed;
  an action no run showed is marked `**Status:** planned` on that page's row. The plain-terminal
  page names existing koryph commands and the owner's manual handoffs, which claim no host
  behaviour. Orca has two host pages, so that each role loads only its own:
  `.koryph/docs/orca-steward.md` for the steward, planned until its recorded run, and
  `.koryph/docs/orca.md`, unchanged, for the supervisor.
- A report is never evidence: the steward re-reads git and koryph's job records, as the
  supervisor does under 0002, and never trusts the report.
- One supervisor at a time is a limit on both Rex and Orca until a recorded run shows two.
  Plan 0128's check 16 then showed two on Orca, each in its own project; on Rex the limit stands.
- "Harnesses stay local" (orca F3) holds for every host. Under Rex only by convention: no `-S`,
  no `REX_SERVER`; Rex enforces nothing (0121 check 10).
- Any process of the owner's user can type into a Rex pane (0121 8b), as any caller can into an
  Orca worker (`.koryph/docs/orca.md` rule 07): the same limit on both hosts.
- Claude Code stops at its folder-trust question in a clone it never opened, in both hosts (0121
  check 1, 0123 checks 13 and 19): the owner trusts each clone before a run.
- 0002 stands for the supervisor under Orca; Orca is now one optional cockpit host.

## Revisit when

A recorded run of the steward itself, on any host, fails an action its page claims; Rex leaves
preview or changes a command its page names; 0121's checks 2 or 7 are run again.
