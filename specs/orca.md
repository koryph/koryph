<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Orca: a supervisor the owner can watch, with workers and recorded jobs

**Status:** planned

Why each choice was made: [decision 0002](../docs/decisions/0002-orca.md).

Inherits: the Owner, Contributor, Agent and Project actors, P1 to P3, N1, N2 and N5 of
[project](project.md); `koryph doctor` (UC9), starting a role (UC10, F10 to F12), the compute
check (UC13), the network rule (F9, N6) and autonomy (F15) of [engine](engine.md). It changes
requirements of [engine](engine.md); [what changes elsewhere](#what-changes-elsewhere) lists
each.

"Observed" is what the spike saw on Orca 1.4.291 in its first run or its second
(`spike_results_2.md`), "read" is what Orca's source says at 1.4.290, "read at 1.4.291" is what
Orca 1.4.291's source and bundle say, with one read-only call sent, and "not run" was neither.

## Problem

A supervisor runs a plan's implementer, its `verify:` commands, its builds and validations on
other hosts and its reviewer, and several plans run at once in several projects. The owner
wants to watch each session, type into the supervisor, and have every worker's question and
report reach the supervisor. [Orca](https://github.com/stablyai/orca) does that, and a result
cannot rest on it:

| What         | What it does                                                                                                                                                                                                             | How known       |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------- |
| Orca 1.4.291 | Wakes a coordinating session in one of its terminals, 1 to 2 s after a worker asks or reports, by typing a note into it                                                                                                  | observed        |
| Orca 1.4.291 | Hands a task to a session a custom command started in a terminal; cannot stop or release that session                                                                                                                    | observed        |
| Orca 1.4.291 | Takes a worktree made with `git worktree add` by its path; lists nothing in it while the repository hides such worktrees                                                                                                 | observed        |
| Orca 1.4.291 | Names a branch it makes after the worktree, and a taken branch `plan/<slug>-2`, exit 0, no warning                                                                                                                       | observed        |
| Orca 1.4.291 | Reports exit status 0 for every terminal; its output is gone once the terminal exits                                                                                                                                     | observed        |
| Orca 1.4.291 | Its terminals are the person's login shell, without the dev shell; no command reads or writes its settings                                                                                                               | observed        |
| Orca 1.4.291 | Its runtime, through the socket and token its runtime file names, sets the agent permission default or one agent's as its window does, saved before it answers; no runtime call sets the approvals switch                | read at 1.4.291 |
| Orca 1.4.291 | Lets a coordinator allow a worker's permission prompt once only while the person's setting allows it, and refuse one once when the prompt offers that; a person-only prompt stays with the person; the first answer wins | read            |
| Orca 1.4.290 | A new install starts its own agents with full access; its remote modes run the harness on the host; no queue or limit                                                                                                    | read            |
| git          | `git worktree add -b` refuses a taken branch; hooks in the clone's git directory run in every worktree                                                                                                                   | observed        |
| koryph       | `koryph role <role> [<plan>]` composes a role's instructions and task and becomes the harness                                                                                                                            | planned         |
| koryph       | Nothing records the exit status and output of a command the supervisor does not run itself                                                                                                                               | missing         |

## Actors

| Actor       | What they want from this feature                                                                                                                  |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| Owner       | To watch every session, steer the supervisor by typing, and alone change Orca's settings, in its window or by running `koryph setup`              |
| Contributor | To install Orca on their own machine, or not, and work on the same project either way                                                             |
| Agent       | As supervisor: to start, answer, check, stop and settle its workers and jobs. As a worker: to start as its role, ask when it must and report once |
| Orca        | Secondary: the desktop app and its `orca` command on the coordinating machine                                                                     |

```mermaid
flowchart TB
  O["owner"] -->|"types into its terminal"| S["supervisor: koryph role supervisor,<br/>in an Orca terminal"]
  S -->|"git worktree add -b plan/slug"| W["the plan's worktree"]
  S -->|"Orca terminal: koryph role, then worker-start"| R["a role as an Orca worker"]
  R -->|"ask, worker_done"| M[("the Run's inbox")]
  M -->|"Orca wakes it in 1 to 2 s"| S
  S -->|"reply; mail, read at the worker's next tool step"| R
  S -->|"Orca terminal: koryph job"| J["recorded job: a verify command,<br/>koryph remote, the reviewer"]
  J -->|"exit status and output in koryph's record"| S
  S --> V{"git and the plan's<br/>verify commands"}
  V -- fail --> R
  V -- pass --> E["close the terminals, end the jobs, settle the Tasks;<br/>koryph merge, which removes the worktree: owner or delegate"]
  O -.->|"types into a worker: the supervisor is not told"| R
```

## Use cases

### UC1 Install Orca and check it

- **Actor:** contributor, on their own machine. No agent takes a step of it.
- **Goal:** Orca runs with settings under which none of its own launches has full access, and
  `koryph doctor` says so.
- **Preconditions:** a clone with koryph ([engine](engine.md) UC1).
- **Criteria:** AC1 to AC5, AC14, AC16, AC18, AC19.
- **Main flow:**
  1. The person installs the Orca app and launches it once. On macOS
     `brew install --cask stablyai/orca/orca` also puts `orca` on `PATH` (observed).
  2. They turn Orca on in their koryph settings (F15) and, with Orca running, run
     `koryph setup` (F21). In Orca's window they take any other agent off full access, choose
     telemetry, artifact sharing and automatic updates, and set "Let coordinators approve
     worker permission prompts" to match `orca.supervisor_approves` (F20).
  3. They install Orca's skills (`orca skills install --skill orca-cli --skill orchestration`;
     read) and register each clone (UC2).
  4. `koryph doctor` prints its lines for Orca, with each finding of F15, and changes nothing.
- **Extensions:**
  - koryph does none of steps 1 and 3, and of step 2 only what F21 names (F16). With Orca off,
    the default, setup and step 4 do nothing for Orca.
  - 2a. With `orca.configure` off, setup changes nothing of Orca's, and the person sets the
    permissions in the window too.
  - 2b. The runtime cannot be reached: setup refuses and says to start Orca and run it again
    (F21).

### UC2 Enable a project

- **Actor:** contributor, in their clone.
- **Goal:** Orca shows the clone's sessions, those in the plans' worktrees included, and
  nothing of Orca's is in the project's tree.
- **Preconditions:** UC1 steps 1 and 2.
- **Criteria:** AC4, AC12.
- **Main flow:**
  1. The person runs `orca repo add --path <clone> --json` (observed).
  2. They let Orca show worktrees made with git:
     `orca repo set --repo <selector> --external-worktree-visibility show` (observed in plan
     0123's recorded run).
  3. `git status` stays clean: no `orca.yaml`, `.orca/` or other file of Orca's, tracked or
     untracked (observed in two repositories and every worktree, in both runs).
- **Extensions:**
  - 2a. The setting stays `hide`, as Orca sets it: a worker in a plan's worktree obeys every
    control, is in none of Orca's listings and is reached only by its path or handle (observed).

### UC3 Supervise a plan inside Orca

- **Actor:** the owner starts it; an agent in the supervisor role runs it.
- **Goal:** the supervisor is a session in Orca that the owner watches and types into, and
  Orca wakes it for every question and report of its workers.
- **Preconditions:** UC2; the plan is approved ([engine](engine.md) UC4).
- **Criteria:** AC10, AC11.
- **Main flow:**
  1. The owner opens an Orca terminal on the clone and runs, inside the dev shell,
     `koryph role supervisor <plan>`.
  2. The supervisor creates one Orca Run for the plan. Its own terminal is the Run's inbox.
  3. It starts workers (UC4) and jobs (UC5), and ends its turn while workers run.
  4. When a worker asks or reports, Orca types a note into the supervisor's terminal naming
     the command that reads the message (observed: 1 to 2 s later, also after 92 s idle, once
     for each message). The supervisor reads it and acts.
  5. The owner steers by typing into the supervisor's terminal, which starts its next turn
     (observed: within 2 s when idle).
  6. When the plan's review has passed or the plan is given up, the supervisor closes every
     terminal it started, ends every job in the worktree and settles every Task. A given-up
     plan's worktree it removes with git; a merged plan's, the merge removes
     ([engine](engine.md) F27). Then it reports. The merge follows [engine](engine.md) UC6.
- **Extensions:**
  - 1a. Observed with a Claude Code session Orca's own launch started. `koryph role` starts
    the harness past the shell function by which Orca adds its own plugin: observed in plan
    0123's recorded run (AC10).
  - 4a. Orca restarts: every handle is stale and the terminals live on (observed, first run;
    during a Run, not run). The supervisor lists again and reads git and koryph's records.
  - Several plans, in one project or several: one supervisor for each, started by the owner.
    Orca neither queues nor limits (read); two ran at once without cross-talk (observed).
  - The steward may start the supervisor at step 1, on the owner's word ([onboarding](onboarding.md) F5;
    observed in plan 0200's recorded run). The supervisor then mails its report of step 6 to the steward's
    Run too; it is no worker of that Run and has no Task in it.

### UC4 Run a role as a worker

- **Actor:** agent in the supervisor role.
- **Goal:** the role worked in the plan's worktree on exactly `plan/<slug>`, its question was
  answered, and the supervisor checked its report.
- **Preconditions:** UC3 step 2.
- **Criteria:** AC11, AC13, AC17.
- **Main flow:**
  1. The supervisor makes the worktree with `git worktree add -b plan/<slug> <path> <main>`.
  2. It creates an Orca terminal on that path whose command is, inside the dev shell,
     `koryph role <role>`, and waits until the session is idle. Entering the dev shell writes
     `.koryph/` there (observed, first run). The command names no plan, so that the session
     is idle when its Task arrives.
  3. It creates an Orca Task that names the plan's path, its worktree and its branch, and
     hands it to the terminal (`worker-start --terminal`).
  4. The worker asks through `orca orchestration ask` when it must; the supervisor is woken
     and replies (observed: the answer reached the worker verbatim, 6 s after the question).
  5. The worker ends with one `worker_done`; the supervisor is woken.
  6. The supervisor verifies as without Orca: the commits on `plan/<slug>`, the diff and each
     `verify:` command as a recorded job (UC5). The worker's `outcome` decides nothing.
  7. A fix cycle is a new Task handed to the same session while it is open; a new session
     only after a stop.
- **Extensions:**
  - 1a. The branch is taken: git refuses (observed), and the supervisor picks no other (F5).
  - 2a. The user's settings run the role in Codex or Grok: it is a recorded job (F6).
  - 3a. Handed to a busy session, Orca answers `outcome_unknown` and sends an `escalation`
    40 s later (observed): the supervisor hands over only to an idle session.
  - 4a. Orca told a worker "decide it yourself" one second after it asked, before the
    supervisor could answer; seen once in each run, cause not known (F8).
  - 4b. The worker hits a permission prompt: F20.
  - 5a. The worker ends its turn without reporting: Orca sends an `escalation` with the last
    output (observed, first run). The supervisor verifies and settles the Task by hand.

### UC5 Run a recorded job

- **Actor:** agent in the supervisor role; a contributor may.
- **Goal:** one command ran, visibly, and its exit status and whole output are koryph's
  record, with or without Orca.
- **Preconditions:** a clone with koryph. The command is a plan's `verify:` command, a
  `koryph remote` build or validation, or a role that cannot be a worker.
- **Criteria:** AC6 to AC8, AC13, AC15.
- **Main flow:**
  1. The supervisor creates an Orca terminal on the worktree whose command is, inside the dev
     shell, `koryph job <name> <command>` (F12).
  2. `koryph job` runs the command, shows its output, and records the output and exit status.
  3. The supervisor waits for the terminal to exit. That is the signal and nothing more:
     Orca's own `exitCode` was 0 for a command that exited 7, and its read empty (observed).
  4. It reads the record.
- **Extensions:**
  - 1a. Without Orca the supervisor runs the same line by its harness's own means.
  - 2a. The job is killed or its terminal closed before the command ends: no exit status is
    recorded. A record without one did not finish and is never a pass.
  - 2b. The command is `koryph remote`: it waits for a slot, as today ([engine](engine.md) UC13).
  - 2c. The command is `koryph role reviewer <plan>`: F13.

## Functional requirements

### Ownership

- **F1 Who owns what** (UC3 to UC5; AC6, AC13). koryph owns the worktree and its branch, the
  dev shell, the command that starts a role and every result: each exit status, output and
  verdict. Orca shows the sessions, wakes the supervisor for questions and reports, and
  carries its answers. koryph verifies every result with git and the plan's checks.
- **F2 Without Orca** (UC1, UC5; AC1, AC8). Every command of koryph works with no Orca
  installed, and a project requires nothing of Orca's.
- **F3 Harnesses stay on the coordinating machine** (UC3 to UC5; AC13). Work for another host
  is a `koryph remote` job. Nothing is placed on an Orca SSH target, remote server or cloud
  environment: each runs the harness there (read). A harness on a capable remote host, for
  private models: **Status:** planned.

### The supervisor and its workers

- **F4 The supervisor inside Orca** (UC3; AC10, AC11). The supervisor is started by
  `koryph role supervisor <plan>` in an Orca terminal on the clone, inside the dev shell. That
  terminal is its Run's inbox: Orca wakes it, and it answers its workers' questions. A
  supervisor outside Orca needed a separate mailbox terminal, was never woken and answered no
  question in time (observed, first run). One supervisor runs one plan; the owner starts each,
  or the steward on the owner's word ([onboarding](onboarding.md) F5, AC15).
- **F5 The worktree** (UC4; AC13). A plan's worktree is made with git on exactly
  `plan/<slug>`, from the main branch, and Orca is given its path. A taken branch is refused,
  by git, and the supervisor reports it to the owner and never reuses it: in plan 0123's run a supervisor that left out `-b` took an existing branch ([Result](../plans/0123-orca-recorded-runs.md#result), check 8). No plan's worktree is made by Orca, which names the branch after the worktree or
  renames a taken one (observed).
  - It is in a folder beside the clone, not under Orca's own.
- **F6 A role as a worker** (UC4; AC11, AC13). A role is started by `koryph role <role>` in an
  Orca terminal on the plan's worktree, inside the dev shell (`nix develop --command`), and its
  task is handed over with Orca's `worker-start` on that terminal. No role is started by
  Orca's own agent launch, which starts the bare harness with what Orca's settings add
  (observed). `koryph role` runs every role that a supervisor starts once in Codex and Grok, and
  Orca hands a Task only to a session
  that stays open: a role the user's settings run in either is a recorded job (UC5), and
  under Orca the supervisor and every worker run in Claude Code.
- **F7 Reports** (UC4; AC11, AC13). A worker reports once, with `worker_done`, and its Task's
  spec tells it to send its role's whole report. The report and its `outcome` are the worker's
  own claim; the supervisor verifies with git and the plan's `verify:` commands.
- **F8 Questions** (UC4; AC11). A worker asks only through `orca orchestration ask`, and the
  supervisor answers at once. Every Task's spec tells the worker that, should Orca tell it to
  decide for itself, it reports what it decided; the supervisor checks that against its
  answer.
- **F9 Steering** (UC3; AC11). Three paths, each as observed:
  - the owner types into the supervisor's terminal: its next turn starts;
  - the supervisor mails a worker (`orchestration send`): Orca types its note at once, and a
    busy worker reads it at its next tool step (35 to 40 s here); nothing the supervisor sends
    interrupts a worker;
  - text typed into a worker's own terminal, with an interrupt, is the only immediate path. It
    is the owner's; the supervisor never uses it and is not told of it.
- **F10 Stop and settle** (UC3, UC4; AC13). Orca cannot stop or release a worker that
  `koryph role` started: `worker-stop` answers `stop_unknown` and the worker runs on, and
  `worker-release` answers `retained` (observed). The supervisor stops it by closing its
  terminal, after reading what it needs of its transcript, which the close drops, and settles
  its Task by hand from koryph's own evidence.

### Recorded jobs

- **F11 A command records its own result** (UC5; AC6, AC7). A plan's `verify:` command and a
  `koryph remote` build or validation run through koryph, which records the command, its exit
  status and its whole output where the supervisor reads them. Under Orca the command runs in
  an Orca terminal on the worktree, inside the dev shell: its exit is the signal and closing
  it stops the job.
- **F12 `koryph job`** (UC5; AC6 to AC8).
  - `koryph job <name> <command line>` runs the line as `koryph merge` runs a `verify:` line
    and exits with its status, unless its record could not be written, which is 4; `koryph job` alone lists the clone's records: running, an exit
    status, or not finished. A name that is running is refused; one that finished is replaced.
  - The record is in the clone's git directory, which every worktree shares and git never
    tracks: the command, the commit it ran at, the output and the exit status.
  - Why a command: Orca reports neither status nor output (observed); `koryph remote` returns
    them only to its caller and runs only make targets on hosts; and the spike's way round is
    shell an agent types, which [engine](engine.md) F1 does not ship.
- **F13 The reviewer** (UC5; AC13, AC15). The reviewer never runs a cockpit host's
  command, so it is never an Orca worker.
  - In Codex or Grok it is a recorded job, `koryph role reviewer <plan>` under `koryph job`;
    its verdict reaches the supervisor through the job's record (observed with Codex: the
    sandbox held, the verdict was whole).
  - In Claude Code it is by default the supervisor's own sub-agent, as without Orca
    ([engine](engine.md) UC10), shown on the supervisor's row.
  - The other option for Claude Code is a run-once form of `koryph role`: Claude Code runs
    without a prompt to type into, under the reviewer's read-only settings, prints its verdict
    and exits, so the reviewer is a recorded job like the others.
  - The user picks the run-once form with `orca.reviewer = "job"` in their settings; the
    supervisor's definition then holds no reviewer sub-agent.

### Launches

- **F14 No bypass flag** (UC1, UC4; AC5, AC13). No agent process carries a flag that lifts its
  harness's permission prompts or its sandbox. `koryph role` composes every role's command,
  and none holds one. Orca's own launches and every other process on the machine are
  `koryph doctor`'s to report (F15). What a person types into a terminal is not guarded: a
  known limit.

### Install, check and enable

- **F15 What `koryph doctor` reports** (UC1, UC2; AC1 to AC5). Whether sessions run under Orca
  is the user's setting, `orca.enabled` in their own settings file, off by default; a project
  has none. With it on, `koryph doctor` reports:
  - Orca's version, checked as F17 says, and its runtime's state (`orca status --json`).
    `FAIL` when `orca` is missing or the runtime is not `ready`.
  - Orca's settings, read with `sqlite3`, read-only, from its profile database until Orca's
    command line prints them: `profiles/local-default/profile-state.db` in Orca's data folder,
    table `profile_state_documents`, the row whose `domain` is `settings`. The keys:
    `agentPermissionDefault`, `agentPermissionOverrides`, `telemetry.optedIn`,
    `automaticUpdates`, `artifactSharingEnabled`, `orchestrationCoordinatorApprovalsEnabled`.
    It prints these and no other part of the document.
  - `FAIL` when `agentPermissionDefault` is `full-access`, when an override sets `claude`,
    `codex` or `grok` to it (the spike found `grok` and about 25 other agents set so), and
    when the settings cannot be read, or the default or one of these three overrides is none of
    Orca's choices (`own`, `ask`, `accept-edits`, `auto`, `full-access`), on every version: what
    koryph cannot read never passes; and when
    `orchestrationCoordinatorApprovalsEnabled` differs from `orca.supervisor_approves`, a
    missing or non-boolean value included; the next step names Orca's switch, and the flip of
    `orca.supervisor_approves` only when Orca's value is a boolean (F20). A `FAIL` names Orca's
    version when it is known. A warning for another agent at full access and for telemetry or
    artifact sharing on; automatic updates on is none.
  - `FAIL`, naming it, when a running process of a harness koryph knows carries a bypass
    flag. Both runs found one, started by Orca in the home folder.
  - In a clone: a warning when Orca does not list the clone, or lists it with worktrees made
    by git hidden (`externalWorktreeVisibility`, read from Orca's command line).
- **F16 A person's Orca, a project's tree** (UC1, UC2; AC3, AC12). koryph installs, starts and
  updates nothing of Orca's, sets nothing of it but what F21 names, and writes nothing to its
  store or files or to a harness's home.
  Nothing of Orca's is tracked in a project, and koryph writes no file of Orca's into the tree.
- **F17 The Orca versions a release works with** (UC1; AC14). Each koryph release states the
  lowest Orca version it works with, and no highest. The first minimum is 1.4.291, the version
  both runs of the spike used.
  - The minimum is one small file of koryph's repository, built into the binary:
    `koryph doctor` prints it beside the installed version, and a release's notes carry it.
    Its `orca` check prints `FAIL` below the minimum and passes at or above it; the other
    checks judge for themselves.

### The supervisor's page

- **F18 One page, read only under Orca** (UC3 to UC5; AC9). What
  the supervisor must know to work under Orca is one page of koryph's shared docs, installed
  as `.koryph/docs/orca.md`. The supervisor's page links to it in one line and does not list it
  under `Read first:`, so a supervisor without Orca never loads it. The
  steward has a page of its own, `.koryph/docs/orca-steward.md`, which its role page links outside that
  list too, so neither loads the other's. The supervisor's page holds this table and
  these rules. `WT` is `path:<absolute path of the worktree>`; each command but the
  permission prompt's was observed on 1.4.291, most of them typed by a caller outside the
  session; of that one, plan 0128's recorded run observed `approve` and `deny`
  ([Result](../plans/0128-orca-rerun.md#result), checks 17 and 18).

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
  | Clean up          | `orca terminal close --worktree WT --all --json`; for a given-up plan, `git worktree remove <path>`                                                                | End every session and job in the worktree before the merge, which removes it when clean                                                                                                                            |

  The role line is `nix develop --command koryph role <role>`; the job line is
  `exec nix develop --command koryph job <name> <line>`, `<line>` the whole command line shell-quoted as one argument. `job_line` holds that job line, the quotes around `<line>` included.

  01. A worker's "done" and `outcome` are its own claim, and a job's result is koryph's record,
      never Orca's exit code: verify with git and the plan's `verify:` commands, each run only as a job, never in your own shell, where the project's `ask` rules stop your call and nothing in Orca answers it.
  02. Workers ask only through `ask`. Answer at once. A worker that decided alone says what it
      decided: check it against your answer (F8).
  03. Your mail lands at a worker's next tool step, and nothing you send interrupts it. Never
      type into a worker's terminal: that path is the owner's, and you are not told of it. A
      report that follows an instruction you did not send goes to the owner.
  04. Orca cannot stop or release your workers: close the terminal, then settle the Task (F10).
  05. Never let Orca make a plan's worktree or name its branch.
  06. Never start a role by Orca's own agent launch or on another Orca environment; change no
      setting, account or plugin of Orca's.
  07. Any caller on the machine can task, release, read or type into your workers. A state you
      did not make is verified again and reported to the owner.
  08. End your turn while workers run: Orca wakes you. Never poll.
  09. After an Orca restart every handle is stale: list again, and read git and the records.
  10. Put no secret into a Task, a mail or a terminal's title: Orca stores them, and any
      caller reads them.
  11. Nothing in Orca approves a plan, merges or pushes: only koryph's commands do, where
      [autonomy](../assets/docs/workflow.md#autonomy) delegates.
  12. A worker's permission prompt reaches you as an escalation. Your instructions say whether
      the user's `orca.supervisor_approves` is on or off in a line `koryph role` adds while their
      `orca.enabled` is on; without that line it is off for you. While it is on, answer each prompt at
      once: `approve` what the worker's role page, the plan's `files:` and `verify:` commands
      and the shared rules allow; `deny` the rest with the reason and report it to the owner. A
      prompt Orca refuses to let you answer stays with the owner. While it is off, answer none:
      the prompt is the owner's. With `orca.enabled` on, `koryph doctor` fails while Orca's
      setting differs (F20).
  13. Never reopen a supervisor or worker with Orca's resume: start it again with `koryph role`.

### Limits koryph accepts or reports

- **F19 Limits** (UC2 to UC4; AC11, AC12). Each is stated on the page of F18.
  - Orca told a worker to decide for itself before the supervisor could answer, once in each
    run; cause not known. Accepted with F8.
  - Any command-line caller on the machine can task, release, read and type into any Run's
    workers; nothing checks the caller (observed). Accepted: rule 7.
  - The supervisor is not told of text typed into a worker (F9); Orca cannot stop a worker
    `koryph role` started, and closing its terminal drops its transcript (F10). Accepted.
  - A plan's worktree is in none of Orca's listings while the repository hides worktrees made
    by git (observed); with them shown, its worker is in `orca worktree ps` and
    `orca agent list` (plan 0123's recorded run). Reported: F15.
  - Orca writes `branch.<name>.base` and `push.autoSetupRemote` into the clone's git
    configuration, and status hooks and skills into the harnesses' homes; an account is
    chosen for the whole machine (observed). Accepted: koryph reads and writes none of them.
  - Orca restarts unasked and releases about daily; telemetry, public artifact links and
    automatic updates are on for a new install (observed; read). Reported: F15.
  - Orca's resume of a koryph session restarts it as `claude --resume` without `koryph role`'s
    `--agents` and `--agent`, so its role and tool limits are gone (plan 0128's recorded run).
    Accepted: rule 13.
  - Not run, so not known: the paths the page's
    [Limits](../assets/docs/orca.md#limits) lists as not yet run.

### Permission prompts

- **F20 Permission prompts** (UC1, UC4; AC16). Whether the supervisor answers a worker's
  permission prompt is the user's `orca.supervisor_approves`, on by default. On, it approves
  through `orca orchestration approve` what the worker's role, the plan's `files:` and `verify:`
  and the shared rules allow, and denies the rest with its reason, reported to the owner. Orca
  allows or refuses once only, never a standing rule; it refuses `approve` while its own switch
  is off and `deny` when the prompt has no refuse-once option; a prompt only a person may approve
  stays with the person; the first answer wins (read). A prompt Orca will not let the supervisor
  answer stays with the owner. Off, it answers none. The supervisor gets the key at launch:
  with `orca.enabled` on, `koryph role` ends its instructions with one line stating it
  ([engine](engine.md) F10); without that line it answers none. koryph never changes
  Orca's switch (F16); with `orca.enabled` on, `koryph doctor` reports a mismatch (F15).

### Setup

- **F21 Setup sets Orca's agent permissions** (UC1; AC18, AC19). With `orca.enabled` and
  `orca.configure` on ([engine](engine.md) F11), `koryph setup`, after the hooks, asks the
  running Orca for its agent permissions through the socket and token its runtime file,
  `orca-runtime.json` in its data folder, names. It moves the default and the `claude`, `codex`
  and `grok` overrides that are `full-access` to `own`, as Orca's settings window does, and
  prints one line for each change. Orca has saved a change in its store when it answers (read
  at 1.4.291). Another agent at full access stays a warning of F15. When Orca's approvals
  switch, read as F15 reads it, differs from `orca.supervisor_approves`, setup prints a line
  naming the value to set in Orca's window: no runtime call sets it.
  - The calls are Orca's internal ones, so setup makes them on F17's minimum or any later
    version and checks what Orca does. It succeeds only when Orca's runtime and Orca's store
    agree on the default and the `claude`, `codex` and `grok` overrides before the first change
    and after the last, and each change's answer shows that change and no other of the four.
  - Setup refuses, and prints no text of Orca's error:
    - when the runtime cannot be reached or is not `ready`, saying to start Orca and run
      `koryph setup` again; there is no path while Orca is stopped;
    - on a malformed version or one below the minimum, on an answer that is incomplete, holds an
      unknown choice or does not show the change alone, on a call refused or with no answer, on
      a store that cannot be read or differs from the runtime, and on a change the store does
      not show, saying to run `koryph doctor` and set in Orca's settings what it names.
  - A refusal after the version check names Orca's version. One after a change leaves the change
    made.
  - Orca restarting while setup runs is not handled: run `koryph setup` again.
  - `koryph doctor` stays the check (F15).

## Non-functional requirements

Beyond those inherited. Each is a target; none is a gate. A "recorded run" is a run on a
machine with Orca whose commands and output a plan's record keeps; it is no test
([project](project.md) N2).

| Id  | Category    | Requirement                                                                                                       | Observed by                      | Gate |
| --- | ----------- | ----------------------------------------------------------------------------------------------------------------- | -------------------------------- | ---- |
| N1  | Security    | Agent processes koryph starts that carry a bypass flag: 0. Observed: 0 of 19 launches in the two runs             | AC13's run                       | no   |
| N2  | Security    | Files of Orca's in a project's tree, tracked or untracked: 0. Observed: 0 in two repositories, both runs          | `git status` in AC12's run       | no   |
| N3  | Performance | A worker's question or report to the supervisor working on it: 0.8 s in plan 0181's recorded run                  | AC11's run                       | no   |
| N4  | Performance | A hand-over to the worker holding its task, with a role's whole instructions: 0.8 s in plan 0181's recorded run   | AC13's run                       | no   |
| N5  | Performance | The supervisor's mail to a busy worker reading it: the worker's next tool step, 2.9 s in plan 0181's recorded run | AC11's run                       | no   |
| N6  | Scale       | Supervisors at once on one machine: 2, in 2 projects, in plan 0181's recorded run; the most, to be measured       | AC13's run                       | no   |
| N7  | Portability | Under Orca on `aarch64-darwin`: observed. On `x86_64-linux`: to be measured                                       | one recorded run for each system | no   |

## What changes elsewhere

- [engine](engine.md), Out of scope: the line on launching harness sessions goes.
- [engine](engine.md) F1: `koryph job` is one more command.
- [engine](engine.md) UC9: `koryph doctor` gains the lines of F15; with Orca on it runs `orca`
  and `sqlite3`, both on this machine, and still changes nothing. F9, N6 and AC7 stand.
- [engine](engine.md) UC1: with `orca.enabled` and `orca.configure` on (engine F11), setup
  also sets Orca's agent permissions (F21).
- [engine](engine.md) F10, F11 and AC12: the user's settings gain `orca.enabled`,
  `orca.reviewer`, `orca.supervisor_approves` and `orca.configure`; `koryph role` gains the run-once form of F13 and the supervisor's line of F20; the shared docs gain the page
  of F18, and the supervisor's page one line.
- [releases](releases.md): a release's notes name the Orca minimum of F17.
- koryph's package carries `sqlite3`, as it carries `git`.
- [Decision 0002](../docs/decisions/0002-orca.md) left three runs for the first plan. The
  spike's second run did two: a supervisor inside Orca, and a worker on a worktree made with
  git. The third, a launch guard in the running app, is [out of scope](#out-of-scope).

## Order of building

1. `koryph job`: the command, the record and the list. About 70 product lines.
2. The user's setting, `koryph doctor`'s lines for Orca and the Orca minimum of F17. About 135
   product lines.
3. The run-once form of `koryph role` and its option (F13). About 30 product lines. It follows
   the [plan](../plans/0089-role-start.md) by which `koryph role` becomes the harness.
4. The supervisor's page for Orca, the one line on its role page and the user's docs, closed
   by the recorded runs of AC10 to AC13. Docs only.

## Acceptance criteria

A criterion is checked by a test with stand-ins for `orca`, `sqlite3`, `nix`, `ps` and the
harnesses on `PATH`, unless it says "recorded run".

- [x] AC1: with Orca off, `koryph doctor` prints no line for Orca and runs neither `orca` nor
  `sqlite3`.
- [x] AC2: with Orca on, `koryph doctor` prints the six keys of F15 and no other part of the
  settings; it fails when `agentPermissionDefault` is `full-access` and when an override sets
  `claude`, `codex` or `grok` to it, naming the agent; another agent at full access,
  telemetry and artifact sharing are each a warning, and automatic updates on is none.
- [x] AC3: with no database, no settings row, a permission key missing, a default or a
  `claude`, `codex` or `grok` override that is none of Orca's choices, or no `sqlite3`,
  `koryph doctor` fails on every version, names the version when it is known, and prints no
  `ok` for the settings; after any run the database's
  bytes are unchanged and nothing was written under a harness's home.
- [x] AC4: with `orca` missing or the runtime not `ready`, `koryph doctor` fails and names
  the next step; a clone Orca does not list, or lists with worktrees made by git hidden, is a
  warning that names the command.
- [x] AC5: with a process list that holds a known harness carrying a bypass flag,
  `koryph doctor` fails and names the process; with none it passes.
- [x] AC6: `koryph job` of a line that prints and exits 7 exits 7, and the record holds the
  line, the commit, that output and 7; likewise for 0.
- [x] AC7: a job killed before its command ends leaves no exit status, and `koryph job` lists
  it as not finished.
- [x] AC8: with no `orca` on `PATH`, `koryph job` runs and records; a name that is running is
  refused and one that finished is replaced.
- [x] AC9: the page of F18 is written into `.koryph/docs/`, every link in it resolves inside
  `.koryph/`, the supervisor's page links to it outside its `Read first:` list, and no other
  role's page does. The steward's page links `.koryph/docs/orca-steward.md` the same way, and no other
  role's page does.
- [x] AC10: recorded run: a supervisor and a worker are each started through
  `nix develop --command koryph role`, past Orca's shell function. The supervisor creates its
  Run with no separate mailbox and is woken by Orca for the worker's question and for its
  report; the worker is detected idle, takes its Task and reports.
- [x] AC11: recorded run: that worker's question is answered by the supervisor, and the worker
  uses it even after Orca told it to decide; the supervisor's mail is read at the worker's next
  tool step; text the owner types into the supervisor starts its next turn; N3 and N5 are
  measured.
- [x] AC12: recorded run: after UC2 and one plan, `git status` is clean in the clone and was
  clean in the worktree, no file of Orca's exists in either, and once worktrees made by
  git are shown the plan's worker is in `orca worktree ps` and `orca agent list`.
- [x] AC13: recorded run: one plan goes through UC3 to UC5. A taken branch is refused by git;
  the implementer, started by `koryph role` and handed a Task, commits on exactly
  `plan/<slug>` under koryph's hooks; a local `verify:` job and a `koryph remote` job on
  another host each leave a record with the real exit status and output; the reviewer, once
  as the supervisor's sub-agent and once as a job, leaves the branch's tip and `git status`
  unchanged and its verdict whole; a worker is stopped by closing its terminal and its Task
  settled by hand; no process carried a bypass flag; a second plan runs beside it in another
  project. N4 and N6 are measured.
- [x] AC14: a built koryph holds the Orca minimum of its repository's file; `koryph doctor`
  prints the minimum and the installed version, and its `orca` check fails below the minimum and
  passes at or above it.
- [x] AC15: with `orca.reviewer = "job"`, `koryph role reviewer <plan>` starts the Claude Code
  stand-in in its run-once form with the read-only settings and the task, and the
  supervisor's definition holds no reviewer; without the key both are as today.
- [x] AC16: with `orca.enabled` on, `orca.supervisor_approves` absent or `true` and Orca's switch
  on, or both off, `orca:settings` passes; when two booleans differ it fails naming both fixes;
  when Orca's key is missing or no boolean it fails naming only Orca's switch; a mismatch beside a
  permission that cannot be read fails naming both; a key value that
  is no boolean is refused. With `orca.enabled` on, the supervisor's instructions from
  `koryph role` and `koryph brief` end with the line of F20, `on` with the key absent or `true`
  and `off` with it `false`; no other role's has it, and without `orca.enabled` none has.
- [x] AC17: recorded run: with `orca.supervisor_approves` on and Orca's switch on, a worker's
  permission prompt within its role and plan is approved by the supervisor with
  `orca orchestration approve`, and one outside them is denied with `deny` and a reason, which
  the supervisor's report to the owner names; with the key and Orca's switch off, the supervisor
  answers no prompt and the owner answers it.
- [x] AC18: `koryph setup` against a fake runtime: with `orca.enabled` or `orca.configure` off
  it runs nothing of Orca's; with both on it moves the default and `claude`,
  `codex` and `grok` from `full-access` to `own`, one line each, and leaves another agent; it
  names Orca's approvals switch when it differs; it refuses with the runtime stopped or its
  file missing, on a version below the minimum or a malformed one, on an
  answer that is incomplete, holds an unknown choice or does not show the change alone, a
  refusal, another request's answer, a cut-off answer and none, on a store that cannot be read
  or differs from the runtime, and on a change the store does not show. After each the home
  folder is as it was, with no file
  created, changed or removed, `sqlite3` was given only a copy of Orca's database, and the
  token is absent from the output even when Orca's refusal holds it.
- [ ] AC19: recorded run: on the owner's Orca at a version F21 makes its calls on, with
  `orca:settings` failing for the default or `claude`, `codex` or `grok` at full access,
  `koryph setup` prints one line for each change. Orca's settings window shows the new values
  with no saving error and keeps them after Orca restarts. The owner then sets the approvals
  switch as any setup line names, and `koryph doctor`'s `orca:settings` names neither the
  default nor `claude`, `codex` or `grok` at full access, nor the approvals switch differing
  from `orca.supervisor_approves`; a warning for another agent may remain.

## Out of scope

- A launch-guard plugin for Orca: its hook sees only Orca's own agent launches, which koryph
  never makes, and its handler cannot be Go.
- A scheduler, queue, limit or daemon for sessions: the owner starts each supervisor, or the steward on the owner's
  word.
- A supervisor outside Orca with a mailbox terminal, and Orca's chat surface.
- Writing Orca's store or files, setting what F21 does not name, a path while Orca is stopped,
  installing or updating Orca, and a koryph command that wraps one command of Orca's or git's.
- `orca.yaml`, Orca's setup script and `direnv` (F16).
- Orca's accounts, plugins, panels, automations, decision gates and artifact sharing.
- Linux, Codex and Grok workers under Orca until a recorded run; Windows.
