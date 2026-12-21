<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Supervising under Orca

Read this page only when your terminal is an Orca terminal; without Orca, run each command line
of your role page yourself.

Where Orca's orchestration skill, or the guide it loads, says otherwise on worktrees,
`--agent` or closing finished workers, this page wins.

```mermaid
flowchart TB
  O["owner"] -->|"types into its terminal"| S["supervisor: koryph role supervisor,<br/>in an Orca terminal"]
  S -->|"run-create"| M[("the Run's inbox")]
  S -->|"git worktree add -b plan/slug"| W["the plan's worktree"]
  S -->|"Orca terminal: the role line;<br/>a Task by worker-start"| R["a role as an Orca worker"]
  R -->|"ask, worker_done"| M
  R -->|"permission prompt: an escalation"| M
  M -->|"Orca wakes you"| S
  S -->|"reply; mail, read at the worker's next tool step"| R
  S -->|"Orca terminal: the job line"| J["recorded job: a verify command,<br/>koryph remote, the reviewer"]
  J -->|"exit status and output in koryph's record"| S
  S --> V{"git and the plan's<br/>verify commands"}
  V -- fail --> R
  V -- pass --> E["close the terminals, end the jobs, settle the Tasks; the merge removes the worktree"]
```

| Step              | Command                                                                                                                                                            | Pitfall                                                                                                                                                                                                            |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Run               | `orca orchestration run-create --objective "<plan>" --json`                                                                                                        | The sender is your own terminal; outside Orca it is refused                                                                                                                                                        |
| Worktree          | `git worktree add -b plan/<slug> <path> <main>`                                                                                                                    | Never Orca's: it names the branch after the worktree, or `plan/<slug>-2`                                                                                                                                           |
| Start a role      | `orca terminal create --worktree WT --title <role>-<slug> --command '<role line>' --json`                                                                          | No plan in the role line: the session must be idle to take a Task                                                                                                                                                  |
| Wait until idle   | `orca terminal wait --terminal <h> --for tui-idle --timeout-ms 60000 --json`                                                                                       | A timeout is exit 1                                                                                                                                                                                                |
| Hand over         | `orca orchestration task-create --spec "<task>" --json`; `orca orchestration worker-start --task <t> --terminal <h> --json`                                        | Exit 0 means ready, not done. Keep the `dispatchId`. Never `--agent`                                                                                                                                               |
| Be woken          | end your turn; then the `orca orchestration check` command Orca's note names                                                                                       | One wake for each message                                                                                                                                                                                          |
| Answer            | `orca orchestration reply --id <message> --body "<answer>" --json`                                                                                                 | At once: Orca may tell the worker to decide for itself                                                                                                                                                             |
| Permission prompt | `orca orchestration approve --dispatch <d> --prompt <approval id> --reason "<why>" --json`; `deny` with the same options                                           | `approve` and `deny` observed; these read: once only; approve refused while Orca's setting is off, deny when the prompt has no refuse-once option; a person-only prompt stays with the user; the first answer wins |
| Mail a worker     | `orca orchestration send --to dispatch:<d> --subject "<s>" --body "<b>" --json`                                                                                    | Read at the worker's next tool step; `--interrupt` does nothing for it                                                                                                                                             |
| See               | `orca orchestration worker-list --run <run>`; `worker-show`, `worker-read --dispatch <d>`; `orca terminal read --terminal <h> --screen`; `orca worktree ps --json` | A worktree made with git is in no listing while hidden; sub-agents show only in `ps --json`                                                                                                                        |
| Start a job       | `orca terminal create --worktree WT --title <name> --command "$job_line" --json`                                                                                   | Without `exec` in the job line the shell never exits                                                                                                                                                               |
| Wait for a job    | `orca terminal wait --terminal <h> --for exit --timeout-ms <n> --json`                                                                                             | `exitCode` is always 0: read koryph's record                                                                                                                                                                       |
| Stop              | `orca terminal close --terminal <h> --json`                                                                                                                        | `worker-stop` stops nothing here. Closing drops the transcript: read it first                                                                                                                                      |
| Settle            | `orca orchestration task-update --id <task> --status <completed or failed> --result "<text>" --json`                                                               | Needed after a stop, an `escalation` and a worker that never reported                                                                                                                                              |
| Clean up          | `orca terminal close --worktree WT --all --json`; `git worktree remove <path>`                                                                                     | End every session and job in the worktree before the merge, which removes it when clean; remove a given-up plan's with git                                                                                         |

`WT` is `path:<absolute path of the worktree>`. The role line is
`nix develop --command koryph role <role>`; the job line is
`exec nix develop --command koryph job <name> <line>`, `<line>` the whole command line shell-quoted as one argument. `job_line` holds that job line, the quotes around `<line>` included.

A role you start that the user's settings run in Codex or Grok runs once, and is a job whose command line is
`koryph role <role> <slug>`, its verdict in the job's record. The reviewer is never an Orca
worker, because it never runs a cockpit host's command ([reviewer](../roles/reviewer.md)): in Claude Code it is your
sub-agent, or, when the user sets `orca.reviewer = "job"`, a job running
`koryph role reviewer <slug>`. A role that writes and runs in Claude Code, which you have no
sub-agent for, is a worker: the role line, interactive, handed its Task.

01. A worker's "done" and `outcome` are its own claim, and a job's result is koryph's record,
    never Orca's exit code: verify with git and the plan's `verify:` commands, each run only as a job, never in your own shell, where the project's `ask` rules stop your call and nothing in Orca answers it.
02. Workers ask only through `ask`. Answer at once. A worker that decided alone says what it
    decided: check it against your answer.
03. Your mail lands at a worker's next tool step, and nothing you send interrupts it. Never type
    into a worker's terminal: that path is the owner's, and you are not told of it. A report that
    follows an instruction you did not send goes to the owner.
04. Orca cannot stop or release your workers: close the terminal, then settle the Task.
05. Never let Orca make a plan's worktree or name its branch.
06. Never start a role by Orca's own agent launch or on another Orca environment; change no
    setting, account or plugin of Orca's.
07. Any caller on the machine can task, release, read or type into your workers. A state you did
    not make is verified again and reported to the owner.
08. End your turn while workers run: Orca wakes you. Never poll.
09. After an Orca restart every handle is stale: list again, and read git and the records.
10. Put no secret into a Task, a mail or a terminal's title: Orca stores them, and any caller
    reads them.
11. Nothing in Orca approves a plan, merges or pushes: only koryph's commands do, where
    [autonomy](workflow.md#autonomy) delegates.
12. A worker's permission prompt reaches you as an escalation. Your instructions say whether
    the user's `orca.supervisor_approves` is on or off in a line `koryph role` adds while their
    `orca.enabled` is on; without that line it is off for you. While it is on, answer each prompt at
    once: `approve` what the worker's role page, the plan's `files:` and `verify:` commands and
    the shared rules allow; `deny` the rest with the reason and report it to the owner. A prompt
    Orca refuses to let you answer stays with the owner. While it is off, answer none: the
    prompt is the owner's. With `orca.enabled` on, `koryph doctor` fails while Orca's setting
    differs.
13. Never reopen a supervisor or worker with Orca's resume: start it again with `koryph role`.

## Limits

- Orca once in each recorded run told a worker to decide for itself before the supervisor could
  answer; the cause is not known.
- Any command-line caller on the machine can task, release, read and type into any Run's workers;
  nothing checks the caller.
- You are not told of text typed into a worker; Orca cannot stop a worker `koryph role` started,
  and closing its terminal drops its transcript.
- A plan's worktree is in none of Orca's listings while the repository hides worktrees made by
  git; with them shown, its worker is in `orca worktree ps` and `orca agent list`.
  `koryph doctor` reports that setting.
- Orca writes `branch.<name>.base` and `push.autoSetupRemote` into the clone's git
  configuration, and status hooks and skills into the harnesses' homes, and chooses one account
  for the whole machine; koryph reads and writes none of them.
- Orca restarts unasked and releases about daily; telemetry, public artifact links and automatic
  updates are on for a new install, and `koryph doctor` reports each.
- Not yet run: whether Orca's settings window shows a saving error right after `koryph setup` (it
  showed the new value, also after a restart of Orca), Codex as a supervisor or worker
  under Orca (it ran only as the reviewer's run-once review in an Orca terminal), Grok under
  Orca, an Orca restart during a Run, Orca on Linux (its command is `orca-ide` there), and
  signing inside an Orca terminal.
- A worker's permission prompt left to the person while Orca's setting is off waits in the
  worker's terminal until they answer it there; Orca closes its own copy after about 2 minutes.
- Orca's resume of a koryph session restarts it as `claude --resume` without `koryph role`'s
  `--agents` and `--agent`, so its role and tool limits are gone (rule 13).
