---
status: done
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0000: Orca validation spike

Before koryph builds anything on [Orca](https://github.com/stablyai/orca), this spike proves
on the owner's machine that Orca can carry the division of work the owner set: koryph provides
the hooks, agents and workflow controls inside a job; Orca runs the jobs and keeps the
supervisor informed of every worker's progress and result. Nothing in any project repository
changes. If a must-pass check fails and configuration cannot fix it, koryph does not build on
Orca ([decision 0001](../docs/decisions/0001-reboot.md)).

What Orca's source shows, read at v1.4.290 and not yet run:

- Orca holds sessions, worktrees and messages and schedules nothing: the coordinating agent
  starts each worker, and Orca wakes it when a worker reports. It has no queue and no limit.
- A worker is an interactive harness session, and its result is its own statement. A plain
  command runs as a terminal, which has an exit status and output.
- Its remote modes run the agent on the remote host. Harnesses stay on the coordinating
  machine and only compute jobs run remotely, through `koryph remote`.
- By default it starts agents with their permission bypass; the setting is in its interface.

```mermaid
flowchart LR
  S[supervisor session] -->|orca worktree create,<br/>worker-start| W[implementer worker<br/>in plan/slug worktree]
  W -->|worker_done wakes| S
  S -->|orca terminal create| T[terminal job:<br/>koryph remote, or the<br/>read-only reviewer command]
  T -->|exit status, output| S
  K[koryph: hooks, roles,<br/>scope and approval checks] -.inside each job.-> W
  K -.-> T
```

## Setup (owner)

1. Install the released desktop app (`brew install --cask stablyai/orca/orca`).
2. In its settings: agent permissions off full access, telemetry off, artifact sharing off,
   automatic update off for the spike, orchestration on; no Orca sign-in and no relay.
3. Accounts with `orca account add`, where more than the harness's own login is wanted.

## Where it runs

A throwaway repository beside this one, local only, with a trivial `make test` and koryph as
its flake input, and a second one for the two-project check. The spike plugin is written
there, about a hundred lines, and loaded with `orca plugin dev`.

## Checks

| #   | Check                                                                                    | How                                                                                    | Must pass |
| --- | ---------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | --------- |
| 1   | A worktree is made on exactly `plan/<slug>`; a taken name is refused, never renamed      | `orca worktree create --branch`, twice                                                 | yes       |
| 2   | `.koryph/` is written in the new worktree before the worker starts                       | a setup script or a `workspace.create.after` hook runs `koryph enter`                  | yes       |
| 3   | The supervisor starts a worker, waits for it and reads its whole report                  | `worker-start`, `orchestration check --wait`, `worker-read --source transcript`        | yes       |
| 4   | The worker starts as the role koryph defines, not as a bare harness                      | the command `koryph role implementer` prints, or its agent definition, under Orca      | finding   |
| 5   | Two projects run a worker each at once                                                   | one worker in each repository                                                          | yes       |
| 6   | A compute job runs as a terminal and returns its exit status and output                  | `orca terminal create --command 'koryph remote …'`, `terminal wait --for exit`, `read` | yes       |
| 7   | The reviewer as a terminal job keeps its read-only sandbox and its verdict is read whole | the command `koryph role reviewer` prints, as a terminal                               | yes       |
| 8   | The reviewer as a worker stays read-only and can still report                            | a read-only worker; Orca's CLI inside the harness sandbox                              | finding   |
| 9   | No agent process carries a bypass flag                                                   | `ps -o args` on each agent process                                                     | yes       |
| 10  | A launch guard refuses a bypass flag and fails closed                                    | plugin hook `agent.launch.before` with `onError: deny`; make it throw                  | yes       |
| 11  | koryph's hooks run in an Orca worktree: scope guard, approval check, trailers            | an in-scope and an out-of-scope commit by a worker                                     | yes       |
| 12  | A worker gets the dev shell's tools with nothing of Orca's committed                     | `which koryph` in the worker; `git status` clean in the repository afterwards          | yes       |
| 13  | Each project's worker uses the account pinned to it                                      | the plugin sets the harness's home per repository; the session shows the account       | finding   |
| 14  | What Orca writes into the harnesses' own configuration                                   | the owner compares before and after                                                    | finding   |
| 15  | The steps from an empty machine to a first job, and which need a person                  | recorded as run                                                                        | finding   |
| 16  | What the supervisor must know to run, watch, stop and retry jobs                         | the commands as used, drafted as a section for the supervisor's page                   | finding   |

## Result

Run on Orca 1.4.291 with ten agent launches. Checks 1 and 6 failed in Orca itself and each has
a way round that was seen working; checks 2, 7, 10 and 12 passed only with a koryph step; the
rest passed or were findings. The owner decided to build on Orca for display and signals
([decision 0002](../docs/decisions/0002-orca.md)); the [spec](../specs/orca.md) carries what
was observed.
