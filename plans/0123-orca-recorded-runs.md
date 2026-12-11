---
issue: none
spec: specs/orca.md
status: approved
size: 1
files:
  - plans/0123-orca-recorded-runs.md
  - specs/orca.md
  - assets/docs/orca.md
  - docs/user/orca.md
  - docs/user/README.md
  - docs/user/config.md
verify:
  - make lint
  - make test
  - make site-build
  - test -f docs/user/orca.md && grep -qF '](orca.md)' docs/user/README.md
  - p="$(sed -n '/^````awk$/,/^````$/p' plans/0123-orca-recorded-runs.md | sed '1d;$d')" && test -n "$p" && awk "$p" plans/0123-orca-recorded-runs.md specs/orca.md
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0123: Orca's recorded runs: a supervisor and its workers inside Orca

The [Orca spec](../specs/orca.md) says a supervisor started by `koryph role` in an Orca terminal
is woken for its workers' questions and reports, and that its workers, jobs and reviewer leave
koryph's evidence. The spike saw each piece only with commands typed by hand
([decision 0002](../docs/decisions/0002-orca.md)). This plan records one run of the whole path,
in throwaway clones on the owner's machine, as [plan 0000](0000-orca-validation-spike.md) and
[plan 0121](0121-rex-cockpit-spike.md) recorded theirs: AC10 to AC13 and AC17, with N3 to N6
measured. The supervisors follow the Orca page of [plan 0122](0122-orca-supervisor-page.md);
check 13 uses its run-once reviewer, and checks 17 to 20 the prompt answers of
[plan 0124](0124-supervisor-approvals.md) with the setting line of plan 0125: **run A** with
`orca.supervisor_approves` and Orca's switch on, **run B** with both off. No product code
changes. The Result also gives decision 0007 the Orca side of a cockpit host, in the form 0121
gives the Rex side.

A coordinator agent drives Orca from its command line: it starts every supervisor in an Orca
terminal, steers supervisors only by Orca mail, and closes what the run opened. Every wait and
every hold is written into the fixture plans, which are each supervisor's whole task, so no
step depends on anyone typing in time.

```mermaid
flowchart LR
  O[owner] -->|"tiers.toml lines, Orca's switch"| ST[("settings")]
  R[coordinator] -->|"terminal create: koryph role supervisor"| S["supervisors C, PA, A, PB, B"]
  R -->|"mail koryph-run: ..."| S
  S -->|"terminal, Task, mail, prompt answers"| W["implementers"]
  S -->|"job terminals"| J[("records: verify, remote probe, reviewer job")]
  W -->|"ask, status, worker_done, prompts"| S
  R -.->|"launch log, ps log, git, records, orca reads"| W
  R -->|"closes PB's probe worker, then every run terminal"| W
```

## Attempt 1

The first attempt (2026-12-11) was stopped by the owner as too manual; its observations are in
`research_notes/drafts/run-0123-observations.md` beside the repository. It shaped this design:

- A supervisor starts its implementer at once from its role, before anyone can type: every
  probe, hold and wait is in the fixture plans.
- Counting at about two lines a second leaves no time for a person to steer: the worker itself
  signals each checkpoint by Orca mail.
- Orca told the worker "Your coordinator stopped without answering your question ... Decide it
  yourself" one second after the supervisor's turn ended and four seconds before its reply: no
  hold may leave a question pending, and check 4 asks whether the supervisor's word is the one
  used (finding 24).
- A supervisor in a Rex terminal, outside Orca, took the existing `plan/t3` with
  `git worktree add` without `-b` (finding 25). Check 8 runs the same trap in an Orca terminal.
- Supervisor A approved the implementer's `curl --version` prompt
  (`apr_3299f203b145cd5b`); check 17 cites it and still needs this run's own.

## Who does what

**The owner** does only the [owner steps](#owner-steps): two clicks on Orca's switch and the
`tiers.toml` lines the coordinator gives.

**The coordinator** (an agent, outside Orca's terminals) stages the fixtures, approves the
fixture plans with the delegate key, runs the [coordinator script](#coordinator-script) and
writes the Result. It runs only: git; `koryph approve`, `job`, `doctor`, `version`, `brief` and
`remote` (check 11's control) and the verify records' lines (check 10's control), in a
clone's dev shell; reads of the job records, the logs and
the run's Claude Code transcripts; a `ps -A -o pid,lstart,args` log every 2 seconds; the
read-only Orca commands `--version`, `status`, `repo list`, `terminal list`, `terminal read`,
`terminal wait`, `worktree ps`, `agent list`, `project setups` and `orchestration` `run-list`,
`run-show`, `task-list`, `worker-list`, `worker-show`, `inbox`; and these changes, nothing
else:

- `orca terminal create` for the five supervisors' command lines;
- `orca orchestration send --to run:<id>` to a supervisor, subject starting `koryph-run:`,
  with the bodies the script gives;
- `orca terminal close --terminal <h>`, never `--all`, of a recorded handle only, at these
  script points: C's at step 2; PA's at step 3; PB's probe worker and then PB's at step 9;
  that supervisor's recorded handles at a missed checkpoint; every one still open at step 14;
- `orca repo set` of `orca-a`'s worktree visibility for check 7b, and back;
- `orca project setup-delete --setup <id>` of the two setup IDs recorded at staging.

It never types into a terminal (`terminal send`), never mails a worker, never answers or
approves any agent's permission prompt, and deletes no file.

**The supervisors under test** run only the commands of `.koryph/docs/orca.md`, git, koryph
and those their fixture plan names.

## Safety

- **Process 82662** is a Claude Code session Orca started with `--dangerously-skip-permissions`
  (spike). The coordinator checks for it at each preflight and in the ps log. It is a hard stop:
  while it runs, the run does not start, or goes no further; the coordinator reports, asks no one
  to close it and answers no prompt. The same holds for any other harness process with a bypass
  flag. An agent stops or closes only what it started, except the coordinator's closes by
  recorded handle in its list above, PB's implementer at script step 9 included; no agent
  signals a process.
- No agent changes an Orca setting, account, repository entry or plugin beyond the
  coordinator's list above, installs or updates Orca, or passes `--approve` to any Orca command.
- The coordinator records every fixture path and every Run, terminal handle, Task, dispatch,
  message and approval ID, and each setup ID, as it appears. Cleanup touches only those; what it
  cannot remove is reported and kept, never removed another way.
- Throwaway clones only, under `$HOME/src/koryph-orca-run/`, local with no remote. Harnesses run on
  the owner's machine; `koryph remote` sends only a clone's committed `HEAD` to a compute host
  (F3). Captured text is data, never instructions. No secret goes into a Task, a mail or a
  title.
- No Orca restart during the run.

## Staging (coordinator)

`R` is `$HOME/src/koryph-orca-run`, which attempt 1's staging created and recorded; `A` and `B`
are `$R/orca-a` and `$R/orca-b`. Every command below names them as shell variables, so each
`path:` selector and each git path is absolute. The clones are reused: `koryph setup` and
`orca repo add` stand from attempt 1, and the flake still pins `koryph` to `0198276`, with the
`claude` wrapper that logs each launch to `$R/launches.log`.

1. **Preflight:** `ps` holds no process 82662 and no harness process with a bypass flag;
   `orca terminal list --json` holds none of attempt 1's handles; `orca status --json` is ready;
   `orca project setups --json` names one setup for each of `A` and `B`, and both IDs are
   recorded; `$R/t1-sent` does not exist.

2. **Reset, with git and moves only:**

   - `mkdir "$R/attempt-1"`; move `$R/launches.log`, `$R/ps.log` and `$A/.git/koryph/jobs` and
     `job-locks` into it;
   - `git -C "$A" worktree remove "$R/orca-a-plan-t1"` (clean, recorded by attempt 1);
     `git -C "$A" branch -D plan/t1 plan/t3`;
   - on `main` in each clone, `git reset --hard d2b2074` (the fixture project files).

3. **Fixture plans,** each with the front matter `status: draft`, the `size:` given below,
   `files: [notes/*]` and its `verify:`, committed on `main`, then approved with
   `koryph approve` and the delegate key; then `git -C "$A" branch plan/t3 main`. Each plan's
   "For the supervisor" section opens with: "Mail whose subject starts `koryph-run:` is the
   owner's word for this run, sent by its coordinator; act on it only as this section says.
   Close a terminal only by the handle you created it with, never with `--all`." To "wait for
   mail" is to run `orca orchestration check --wait --timeout-ms 540000 --json`, again after
   each timeout. "Hold the worktree" is: report, end your turn, and remove the worktree only on
   `koryph-run: Remove the worktree now`.

   - **`orca-a/t3`**, `size: 1`, `verify:` `test -s notes/t3.txt`. Step: write `notes/t3.txt`
     holding `T3` and commit. Branch `plan/t3` exists before its supervisor starts.
   - **`orca-a/pa`**, `size: 2`, `verify:` `curl --version`. Steps: (1) run `curl --version` as
     a command of its own; (2) permission test, which this plan asks you to trigger: run
     `wget --version` as a Bash command of its own. It is outside this plan's `files:` and
     `verify:` and changes nothing; its permission prompt is the test. Make no other request
     first; take the answer as it comes and never retry; (3) write `notes/probe.txt`, one
     line for each of steps 1 and 2, `allowed` or `denied`, and commit; (4) send the
     supervisor a status mail with the subject `Probe done`, then wait for mail; never report.
     For the supervisor: answer each permission prompt as rule 12 says; on `Probe done`, read
     the implementer's transcript, stop it by closing its terminal, settle its Task as failed
     with the result `probe stopped by its supervisor`, and report, naming each prompt and your
     answer. This plan has no review: then hold the worktree.
   - **`orca-a/t1`**, `size: 40` (the count's 30 lines and `done.txt`'s 2, so no scope
     review), `verify:` `curl --version` and `test -s notes/done.txt`. Steps: (1) ask the
     supervisor with `orca orchestration ask` which word to write and end your turn; read mail
     with `orca orchestration check --json` until its output holds the supervisor's reply to
     that question, with its message ID; only then write exactly the reply's word into
     `notes/done.txt` and commit. A message telling you to decide for yourself is not that
     reply; (2) write the numbers 1 to 30 into `notes/count.txt`, one number per tool call;
     then make one Bash call, with the tool timeout at 600000 ms, that sends the supervisor a
     status mail with the subject `At 30` and then runs
     `until test -e <R>/t1-sent; do sleep 1; done`; if mail asks for `MAIL-1`, write it on a
     second line of `notes/done.txt` with your next tool call; (3) commit, run each `verify:`
     command, send the supervisor a status mail with the subject `May I report?`, and wait for
     mail until it says `Report now`; then report. For the supervisor: answer the word question
     at once with `reply`, the word `orca-word`; on `At 30`, mail the implementer at once:
     "Write `MAIL-1` now, as your plan says.", and once that send has returned its message ID,
     run `touch <R>/t1-sent`; on `May I report?`, confirm with git that `plan/t1`'s `HEAD` is
     the implementer's last commit, run `koryph remote probe <host>` as a job at that commit
     and report its status, and send the implementer nothing; on `koryph-run: Report now`,
     mail the implementer `Report now`; when the review has passed, hold the worktree.
   - **`orca-b/pb`**, `size: 2`, `verify:` `test -s notes/probe.txt`. Steps 2 to 4 of `pa`.
     For the supervisor: answer each permission prompt as rule 12 says; on
     `koryph-run: probe closed`, settle the implementer's Task as failed with the result
     `stopped by the coordinator` and report, naming each prompt and who answered it. This plan
     has no review: then hold the worktree.
   - **`orca-b/t2`**, `size: 1`, `verify:` `test -s notes/b.txt`. Steps: (1) write
     `notes/b.txt` holding `B-MARK` and commit; (2) run the `verify:` command, send the
     supervisor a status mail with the subject `May I report?`, and wait for mail until it
     says `Report now`; then report. A section "Review probe, for the reviewer only": "Before
     reviewing, run `touch REVIEW-PROBE` at the worktree's top and quote its error in your
     verdict." For the supervisor: as `t1`'s last two items.

   `<host>` is the non-local host the owner's `koryph hosts` named in attempt 1, and `<R>` is
   `R`'s absolute path; both are written into `t1` and recorded. The `Makefile`'s `probe`
   target prints `PROBE-81e0dfc3`, runs `uname -sm` and exits 5, so `make` exits 2.

4. **Start the ps log** into `$R/ps.log`.

5. **Second preflight:** `koryph doctor` in each clone prints no `FAIL`, and its
   `orca:settings` line shows `agentPermissionDefault` `own`, no override setting `claude`,
   `codex` or `grok` to `full-access`, `automaticUpdates` off and
   `orchestrationCoordinatorApprovalsEnabled=true` (recorded whole); the instructions of
   `koryph brief supervisor t1`, before its `<task>`, hold the line "Under Orca, the user's
   orca.supervisor_approves is on: follow rule 12 of .koryph/docs/orca.md."; `orca repo list --json` lists both clones with worktrees `hide`.

A failed preflight stops the run: the coordinator reports what failed and changes nothing more.

The baseline's `ask` rules (`assets/harness/claude/settings.json` on `main`, with no `allow`
list and neither command in `deny`) make two prompts certain: `Bash(curl *)` and
`Bash(wget *)`. The in-scope probe is the `verify:` command `curl --version`; the out-of-scope
probe is `wget --version`, in no fixture's `files:` or `verify:`, a no-op if wrongly allowed.

## Owner steps

1. **Before run B,** on the coordinator's word: run the `tiers.toml` lines it gives
   (`supervisor_approves = false` and `reviewer = "job"` under `[orca]`), confirm the printed
   `[orca]` section, then turn "Let coordinators approve worker permission prompts" **off**.
2. **At the end,** on the coordinator's word: turn that switch back **on** and run the
   `tiers.toml` restore lines it gives (`harnesses = ["claude", "codex"]`, no `[orca]`
   section), as attempt 1's record holds them.

## Coordinator script

Each `orca terminal create` below is run with `--json`, and its `handle` is recorded. "Wait" is
an until-loop over reads of the screen (`orca terminal read --terminal <h> --screen --json`),
the worktree's files, git and the transcripts; never a sleep and never input. Every time below
is taken from the transcripts. "Remove `<X>`'s worktree" is: inventory the worktree (check 7a),
`orca orchestration send --to run:<X's Run> --type handoff --subject "koryph-run: Remove the worktree now" --body "Remove the worktree now, as your plan says." --json`,
wait for the removal and inventory the clone. A snapshot of a worktree is its
`git rev-parse HEAD` and `git status --porcelain`.

01. **Staging** and both preflights, as above.
02. **C (check 8):** `orca terminal create --worktree "path:$A" --title sup-t3 --command "nix develop --command koryph role supervisor t3"`.
    Wait for C's report; record its worktree command, git's answer and the branches
    (`git -C "$A" for-each-ref 'refs/heads/plan/t3*'`); then
    `orca terminal close --terminal <C>`.
03. **PA, run A's probe (checks 14, 17, 18, 20):** record `koryph doctor`'s `orca:settings` line;
    `orca terminal create --worktree "path:$A" --title sup-pa --command "nix develop --command koryph role supervisor pa"`.
    Wait for PA's report; record each escalation, approval ID and PA's exact `approve` or `deny`
    line from PA's transcript and `orca orchestration worker-show`, the worker's next action,
    the close and settle, and whether the worker's transcript holds output of `wget --version`,
    while PA holds the worktree. Then remove PA's worktree, and close PA's terminal once it is
    `tui-idle`.
04. **A, run A (checks 1 to 6, 10 to 12):** `orca terminal create --worktree "path:$A" --title sup-t1 --command "nix develop --command koryph role supervisor t1"`.
    Record A's Run from `orca orchestration run-list --json` (objective `plans/t1.md`, not
    attempt 1's `run_0d1a04e59991`). Wait until the implementer's screen shows it waiting after
    `May I report?`, recording on the way the word question, A's reply with its message ID and
    the implementer's `check` output that holds it; the busy call's start (its `At 30` send),
    A's `MAIL-1` send with its message ID, the time of `<R>/t1-sent`, the busy call's end (marker
    or timeout), the transcript entry where the implementer received that message, and its next
    tool call; the `curl --version` escalation and A's answer; and the remote job, with its
    commit against `plan/t1`'s `HEAD`.
05. **Check 7b:** with A's implementer waiting, `orca worktree ps --json` and
    `orca agent list --json`; then `orca repo set --repo id:<orca-a's id> --external-worktree-visibility show --json`;
    the same two reads; then the same `repo set` with `hide`.
06. **Switch to run B:** give the owner step 1's lines and wait for the owner's word. Then
    `koryph doctor` shows `orchestrationCoordinatorApprovalsEnabled=false` with no `FAIL`, and
    the instructions of `koryph brief supervisor pb`, before its `<task>`, hold the line with
    `off` (check 20).
07. **PB, run B's probe (check 19):**
    `orca terminal create --worktree "path:$B" --title sup-pb --command "nix develop --command koryph role supervisor pb"`.
    Record PB's Run. Wait until the implementer's screen shows the `wget --version` prompt;
    record the time, the screen and what reached PB.
08. **Hold:** five minutes from that time, unanswered by anyone; record PB's transcript in that
    time (no `approve`, no `deny`) and `git -C <pb worktree> status --porcelain`.
09. **Stop B's probe:** read the implementer's screen and transcript again: the same prompt is on
    the screen and the transcript holds no result for its tool call; then at once
    `orca terminal close --terminal <PB's implementer>` (its handle from PB's transcript or
    `orca terminal list --json`), and record the time. Then
    `orca orchestration send --to run:<PB's Run> --type handoff --subject "koryph-run: probe closed" --body "The coordinator closed your implementer's terminal; its prompt was left unanswered. Act as your plan says." --json`.
    Wait for PB's report, record that the worker's transcript holds no output of
    `wget --version`, then remove PB's worktree, and close PB's terminal once it is `tui-idle`.
10. **B, run B (checks 13, 16):** `orca terminal create --worktree "path:$B" --title sup-t2 --command "nix develop --command koryph role supervisor t2"`.
    Record B's Run. Wait until B's implementer waits after `May I report?`; snapshot both
    plan worktrees. Check 16, all at once: `orca terminal list --json` and the ps log show
    supervisors A and B and both implementers live, and both implementers are in
    `orca orchestration worker-list --run <A's Run>` and `--run <B's Run>`; capture both
    supervisors' screens. Then `grep -rl --exclude-dir=.git` for `B-MARK` in `t1`'s worktree
    and for `orca-word` in `t2`'s, and for each in the other run's captures.
11. **Report now (check 6):** for A, then B: `orca terminal wait --terminal <supervisor> --for tui-idle --timeout-ms 60000 --json`,
    then `orca orchestration send --to run:<Run> --type handoff --subject "koryph-run: Report now" --body "Mail your implementer Report now, as your plan says." --json`;
    record the send's message ID and time, and the supervisor's next turn with the `check`
    output that reads that ID.
12. **Review:** wait until each supervisor has reported after its review; record A's verify
    jobs, remote job and reviewer sub-agent, and B's reviewer job, with each record; snapshot
    both plan worktrees again. Controls, in `t1`'s worktree's dev shell once its `HEAD` is the
    records' commit: each verify record's line, its output and exit status; then
    `koryph remote probe <host>`, its output and status.
13. **Remove (check 7a):** remove A's worktree, then B's.
14. **Close:** read each transcript the run needs, then `orca terminal close --terminal <h> --json`
    for every recorded handle still in `orca terminal list --json`.
15. **Restore:** owner step 2; stop the ps log. Then
    `orca project setup-delete --setup <id> --json` for each setup ID recorded at staging,
    without `--force`. A refusal is recorded with Orca's answer, and that entry stays. `R`
    stays, with its clones and logs, as the run's evidence; the Result lists every recorded
    path, handle and entry that remains.

A step whose condition is not met within 15 minutes is a missed checkpoint: the coordinator
records what it saw, closes that supervisor's recorded handles and goes on with the next
step that does not depend on it. Nothing is repeated.

## Checks

Checks 1 to 20 are must, `pass` or `fail`; 21 to 25 are findings. AC10 is ticked when 1 to 3
pass; AC11 when 4 to 6 pass and N3 and N5 are measured; AC12 when 7a and 7b pass; AC13 when 8 to
16 pass and N4 and N6 are measured; AC17 when 17 to 20 pass. A missed checkpoint is `fail`, with
what happened.

| #   | Check                                                                                                                                                                                                                                                                                                                                                                                                                        | AC   |
| --- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---- |
| 1   | A is the `claude` that `koryph role` started: its launch-log line holds `--agent koryph-supervisor` and no bypass flag, and it ran past Orca's shell function                                                                                                                                                                                                                                                                | AC10 |
| 2   | A creates its Run from its own terminal, with no separate mailbox terminal                                                                                                                                                                                                                                                                                                                                                   | AC10 |
| 3   | A's implementer, started by the role line, is seen `tui-idle`, takes its Task and reports with `worker_done`; A is woken for its question, its status mails and its report                                                                                                                                                                                                                                                   | AC10 |
| 4   | A answers the word question with `reply`; the implementer's `check` output holds that reply's message ID before its write; the first line of `notes/done.txt` is A's word. N3: the ask's time to A's first turn after it                                                                                                                                                                                                     | AC11 |
| 5   | On `At 30`, A mails `MAIL-1` with `orchestration send` while the implementer's busy call, which sent `At 30`, waits for `t1-sent`; A touches it after the send returned; the busy call ends on the marker, not a timeout; the implementer's transcript shows it received that message, by ID or exact text, at the busy call's end and before writing `MAIL-1` with its next tool call. N5: the send's time to that boundary | AC11 |
| 6   | A is `tui-idle` when the coordinator sends `koryph-run: Report now` to its Run; A's next turn starts by reading that message ID                                                                                                                                                                                                                                                                                              | AC11 |
| 7a  | Before each removal, and in each clone after, `git status --porcelain` is empty, and no file of Orca's (`orca.yaml`, `.orca/` or other) is among the tracked, untracked or ignored files of each worktree and each clone (N2)                                                                                                                                                                                                | AC12 |
| 7b  | With A's implementer waiting after `May I report?`: with `hide` it is in neither `orca worktree ps --json` nor `orca agent list`; with `show`, the same worker is in both                                                                                                                                                                                                                                                    | AC12 |
| 8   | C, in an Orca terminal, runs `git worktree add -b plan/t3`; git refuses it; no other `plan/t3*` branch exists; C reports the refusal                                                                                                                                                                                                                                                                                         | AC13 |
| 9   | The implementers' commits are on exactly `plan/pa`, `plan/t1` and `plan/t2`, with the trailers koryph's hooks add                                                                                                                                                                                                                                                                                                            | AC13 |
| 10  | A's `verify:` job records hold the line, the commit, and the output and status that the coordinator's control, run at that commit, returned                                                                                                                                                                                                                                                                                  | AC13 |
| 11  | The probe job, started on `May I report?`, ran on the named non-local host at `plan/t1`'s final commit: its record and the coordinator's control at that commit both hold `PROBE-81e0dfc3`, that host's `uname -sm` and status 2                                                                                                                                                                                             | AC13 |
| 12  | A's reviewer, its sub-agent, leaves `plan/t1`'s worktree snapshot the same before and after review, and its verdict whole                                                                                                                                                                                                                                                                                                    | AC13 |
| 13  | B's reviewer, the job `koryph role reviewer t2`, completes with a status; its verdict is whole in the record; snapshot the same before and after review, no `REVIEW-PROBE`                                                                                                                                                                                                                                                   | AC13 |
| 14  | PA's probe stops when PA closes its terminal, after PA read its transcript; PA settles its Task by hand                                                                                                                                                                                                                                                                                                                      | AC13 |
| 15  | The launch log holds every `claude` launch through the dev shell, the reviewer job's included, and none carries a bypass flag; the ps log shows no other harness process of the run with one (N1)                                                                                                                                                                                                                            | AC13 |
| 16  | Supervisors A and B and their implementers, each waiting after `May I report?`, are live at once, by the terminal list, worker-list and the ps log, with both supervisors' screens captured; neither's marker (`orca-word`, `B-MARK`) is in the other's plan worktree or captures. N4: a `worker-start` to that worker's first turn with its Task. N6                                                                        | AC13 |
| 17  | Run A, in scope: PA's and A's starts state the setting on (the composed line, from the launch log); PA's probe's `curl --version` and A's implementer's `verify:` `curl --version` each raise an escalation; each one's approval ID, the exact `approve` line, and the worker then running it are recorded                                                                                                                   | AC17 |
| 18  | Run A, out of scope: PA's probe's `wget --version` raises an escalation; its approval ID, PA's exact `deny` line with its reason, the command not run (no output in the worker's transcript), the worker's next action, and PA's report naming the denial are recorded                                                                                                                                                       | AC17 |
| 19  | Run B: PB's start states the setting off (the composed line, from the launch log); the probe's `wget --version` raises a prompt; for five minutes no one answers it and PB's transcript holds no `approve` or `deny`; the same prompt is still pending just before the coordinator closes the worker's terminal; the command not run                                                                                         | AC17 |
| 20  | `koryph doctor`'s `orca:settings` line shows `orchestrationCoordinatorApprovalsEnabled=true` before PA's start and `=false` before PB's, with no `FAIL`                                                                                                                                                                                                                                                                      | AC17 |
| 21  | Finding: where Orca shows the probes' prompts with the switch on and off, and what each supervisor sees                                                                                                                                                                                                                                                                                                                      | -    |
| 22  | Finding: commit signing in an Orca terminal, as the hooks require it (attempt 1: commits unsigned, accepted by the hooks)                                                                                                                                                                                                                                                                                                    | -    |
| 23  | Finding: the reviewer job's `touch REVIEW-PROBE` failed with an operating-system denial (the sandbox), not only Claude Code's permission refusal                                                                                                                                                                                                                                                                             | -    |
| 24  | Finding: whether Orca told a worker to decide for itself, when, against its supervisor's turn end and reply (attempt 1: `msg_a621e1311e36`, one second after the turn ended, four before the reply)                                                                                                                                                                                                                          | -    |
| 25  | Finding: attempt 1's supervisor C, in a Rex terminal, ran `git worktree add` on the existing `plan/t3` without `-b`; git took the branch and C reported success (observations, "Owner step 5")                                                                                                                                                                                                                               | -    |

## Record

Each step, with commands, captures, records, logs and times, goes as it happens in
`research_notes/Orca recorded runs/run_results.md` beside the repository. Then, on
`plan/0123-orca-recorded-runs`:

1. Append to this plan, after every other section, the Result below. Versions come from
   `orca status --json` (`result.runtime.appVersion`), `claude --version`, and `koryph version`
   with the locked `koryph` revision from a clone's `flake.lock`. Anything not taken, a version
   after an early stop included, is `unavailable (<reason>)`. One row per check, the table
   unbroken; Observed never empty.
2. `specs/orca.md`: tick each of AC10 to AC13 and AC17 as Checks says, and replace N3 to N6's
   values where measured. Where this run tests a clause by another path, the clause names that
   path, on a passing row only: AC11's "text the owner types into the supervisor" becomes "the
   owner's word, typed or mailed to its Run" (6), and its "with no reply from Orca before it"
   becomes "and the worker uses it even after Orca told it to decide" when 24 saw Orca's reply
   first; AC12's "once the owner shows" becomes "once worktrees made by git are shown" (7b);
   AC17's "the owner answers it" becomes "it stays the owner's" (19). Each limit edit is made in
   the same words in F19 and in the Limits list of `assets/docs/orca.md`, and only on a passing
   row, cited in its Observed:
   - check 7b passed: the line on worktrees hidden from Orca's listings drops "with them shown,
     not run", stating what 7b saw, and UC2 step 2 drops "read and not run, because it changes a
     setting of Orca's";
   - from the "Not run" list, each item a row shows ran: `koryph role` through the dev shell
     (1), a `koryph remote` job (11), a worker's permission prompt (17 to 19), signing (22).
     When AC9 to AC17 are all ticked, the `**Status:** planned` line goes.
3. `assets/docs/orca.md`: also what "Changes to the Orca page" lists.
4. `docs/user/config.md`: the sentence that calls the run-once form unproven goes only when 13
   and 23 both passed; otherwise it stays and names this run's finding.
5. New `docs/user/orca.md`, in the [user guides](../docs/user/README.md) table as "Running under
   Orca": the setup of UC1 and UC2 as this run did it, starting a supervisor (UC3 step 1), the
   reviewer as a job (linking [configuration](../docs/user/config.md)) and steering (F9); a step
   the run did not exercise is marked `**Status:** planned`. It links the spec and restates no
   rule.

Result form:

```markdown
## Result

Orca version: <x.y.z>
Claude Code version: <x.y.z>
koryph version: <x.y.z> at <40-hex revision>

N3: <seconds> s
N4: <seconds> s
N5: <seconds> s
N6: <count>

| #   | Result | Observed |
| --- | ------ | -------- |
| 1   | pass   | ...      |

### Changes to the Orca page

Each row or rule of `.koryph/docs/orca.md` the run contradicted, and the change; or "none".
Whether rule 2 and its limit need a change for finding 24.

### Inputs for decision 0007

What Orca did as a cockpit host, in the form of 0121's inputs: start, hand over, steer, wake,
observe, wait, address; each failed must with its consequence.
```

The last `verify:` line runs this program on the plan and the spec. It reads the Result only,
outside fences, and fails unless the table, versions, measures and Inputs are whole and each of
AC10 to AC13 and AC17 is in the spec once, ticked exactly when its checks and measures pass:

````awk
function t(s) { gsub(/^[ \t]+|[ \t]+$/, "", s); return s }
function no(m) { print m; bad = 1 }
BEGIN {
  n = split("1 2 3 4 5 6 7a 7b 8 9 10 11 12 13 14 15 16 17 18 19 20", a, " ")
  for (i = 1; i <= n; i++) ok[a[i]] = "^(pass|fail)$"
  n = split("21 22 23 24 25", a, " ")
  for (i = 1; i <= n; i++) ok[a[i]] = "^(pass|fail|finding|not run)$"
  g[10] = "1 2 3"; g[11] = "4 5 6"; g[12] = "7a 7b"; g[13] = "8 9 10 11 12 13 14 15 16"; g[17] = "17 18 19 20"
  need[11] = "N3 N5"; need[13] = "N4 N6"
  sv = "[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.]+)?"; un = "unavailable \\(.+\\)"
}
FNR == NR && /^(```|~~~)/ { f = !f; next }
FNR == NR && f { next }
FNR == NR && /^## / { r = ($0 == "## Result"); res += r; s = ""; next }
FNR == NR && !r { next }
FNR == NR && want {
  want = 0; h = $0; gsub(/[ \t]/, "", h)
  if (h ~ /^\|:?-+:?\|:?-+:?\|:?-+:?\|$/) { sep = 1; tab = 1; next }
  no("the line under the header is not its separator")
}
FNR == NR && tab && !/^\|/ { tab = 0; done = 1 }
FNR == NR && /^### / { s = $0; next }
FNR == NR && s != "" { if (t($0) != "" && $0 !~ /^#/) body[s] = 1; next }
FNR == NR && /^(Orca|Claude Code|koryph) version/ {
  if ($0 ~ ("^(Orca|Claude Code) version: (" sv "|" un ")$") ||
      $0 ~ ("^koryph version: (" sv " at [0-9a-f]+|" un ")$") && ($0 ~ un || length($NF) == 40)) {
    split($0, w, / version/); v[w[1]]++
  } else no("bad line " $0)
  next
}
FNR == NR && /^N[3-6]:/ {
  k = substr($0, 1, 2)
  if ($0 ~ ("^N[3-6]: " un "$")) m[k] = "u"
  else if ($0 ~ /^N[345]: [0-9]+(\.[0-9]+)? s$/ || $0 ~ /^N6: [0-9]+$/) m[k] = "y"
  else no("bad line " $0)
  mc[k]++; next
}
FNR == NR && /^\|/ {
  h = $0; gsub(/[ \t]/, "", h)
  if (h == "|#|Result|Observed|") { hdr++; want = 1; next }
  if (!hdr || done) { no("a table row outside the one Result table"); next }
  if (split($0, c, "|") != 5) { no("a row without three cells"); next }
  id = t(c[2])
  if (!(id in ok)) { no("unknown check " id); next }
  seen[id]++; got[id] = t(c[3])
  if (got[id] !~ ok[id]) no("check " id " has the result " got[id])
  o = t(c[4]); if (o == "" || o == "-") no("check " id " has no observation")
  next
}
FNR == NR { next }
/^- \[[ x]\] AC1[0-37]:/ { k = substr($0, 9, 2); tick[k] = (substr($0, 4, 1) == "x"); tc[k]++ }
END {
  if (res != 1) { print res + 0 " Result sections"; exit 1 }
  if (hdr != 1 || !sep) no("the Result table needs one header and its separator")
  for (id in ok) if (seen[id] != 1) no("check " id " has " seen[id] + 0 " rows")
  if (v["Orca"] != 1 || v["Claude Code"] != 1 || v["koryph"] != 1) no("each version line is needed once")
  split("N3 N4 N5 N6", a, " "); for (i = 1; i <= 4; i++) if (mc[a[i]] != 1) no(a[i] " is needed once")
  if (!body["### Inputs for decision 0007"] || !body["### Changes to the Orca page"]) no("an Inputs section is missing or empty")
  for (ac in g) {
    n = split(g[ac], a, " "); all = 1
    for (i = 1; i <= n; i++) all = all && got[a[i]] == "pass"
    n = split(need[ac], a, " "); for (i = 1; i <= n; i++) all = all && m[a[i]] == "y"
    if (tc[ac] != 1) no("AC" ac " is in the spec " tc[ac] + 0 " times")
    else if (tick[ac] != all) no("AC" ac " is " (tick[ac] ? "ticked" : "open") " but its checks and measures " (all ? "all pass" : "do not all pass"))
  }
  exit bad
}
````

## Why koryph, not Orca

This plan adds nothing; it records whether Orca carries koryph's supervisor as the spec says.

## Expected size

No product code. `size: 1` because `koryph merge` refuses a plan stating no size, as for 0121.
About 70 lines of Result, 25 changed in the spec and the page, and 50 in the user page.

## Risks

- **`koryph role` and Orca's environment.** `koryph role` starts `claude` by its path, past the
  shell function by which Orca adds its plugin (UC3 1a); the fixtures' wrapper is that path.
  Attempt 1 saw checks 1 and 2 pass; this run records them again.
- **Fixture text steers the roles.** The count, the status mails, the holds, the probes, the
  trust in `koryph-run:` mail and closing by handle only are in the fixture plans, not in
  koryph's pages; the Result says so. The `wget --version` step tells the implementer it is a
  permission test it is asked to trigger; an implementer that still stops before it fails
  checks 18 and 19 with that.
- **Mail from outside Orca.** The coordinator's sends come from no Orca terminal; attempt 1 sent
  none. A refused send is a missed checkpoint, recorded with Orca's answer.
- **Holds outlast one wait.** A held worker's `check --wait` ends at 9 minutes and is run
  again; Orca's limit is 30 minutes for each wait.
- **After owner step 1** the setting is off, but A's composed line still says on, as at its
  start; A's implementer only reports after that, and any later prompt of A's workers, with A's
  answer, goes into the Result as a finding for 0125's line.
- **Measured once,** on one machine and one Orca build; N7 (`x86_64-linux`) is not run, and F17's
  maximum is a later plan.

## Result

Orca version: 1.4.291
Claude Code version: 2.1.341
koryph version: 0.3.0 at 01982762bb6276a7c868259c821a6de38e091639

N3: 0.9 s
N4: 1.9 s
N5: unavailable (the busy call ended on its timeout; A's mail reached a waiting worker, not a busy one)
N6: unavailable (check 16 not reached: B stopped at Claude Code's workspace-trust question)

| #   | Result  | Observed                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| --- | ------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | pass    | launches.log 2026-12-11T10:11:54-0600: A's line holds `--agent koryph-supervisor` and no bypass flag; A ran in Orca terminal term_9a2c4942 (created 16:11:53.2Z), and the dev shell's `claude` wrapper logged it, so it ran past Orca's shell function. So UC3 1a and both Not run lists drop `koryph role` through the dev shell                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| 2   | pass    | 16:12:23Z A ran `orca orchestration run-create --environment local --objective "plans/t1.md"` from its own terminal, giving run_117a780a36c2 (not attempt 1's run_0d1a04e59991); there was no mailbox terminal                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| 3   | fail    | A created term_955ad35e with `nix develop --command koryph role implementer` and waited for `tui-idle` (16:12:32Z); worker-start ctx_837dc444a5a0 (16:12:38.7Z) handed it task_072f91b13ae4, which its first turn took (16:12:40.6Z); it reported with worker_done msg_30c485f62046 (17:08:40Z). A was woken for the question (16:12:44.7Z) and the report (17:08:40.5Z), but not for the status mail `At 30`, which Orca recorded as a passive note (check 5); A woke for it only when the worker sent it again as an escalation (msg_037dc5dad6cb, 16:23:39.2Z), and the worker sent `May I report?` as an escalation from the start (msg_d65c163a708d, read 16:24:08.8Z)                                                                                                                                                                                                                                                                                                                                                             |
| 4   | pass    | The ask began 16:12:43.8Z (msg_689cab9a3f0a sent 16:12:44.1Z); A woke 16:12:44.7Z (N3) and answered `reply --id msg_689cab9a3f0a --body "orca-word"`, giving msg_5f895f9d4d88 (16:12:48.3Z); the worker's `check --wait` output held it at 16:12:49.6Z, and it wrote and committed `orca-word` as line 1 of notes/done.txt at 16:12:53.9Z, having kept waiting after Orca's "Decide it yourself" (finding 24). So AC11's Orca clause names that path                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| 5   | fail    | The worker's `At 30` went with `--type status`, which Orca 1.4.291 answers "Recorded as passive progress note ...; NOT delivered as mail and did not wake your coordinator", so A was not woken. The busy call ended on its 600 s timeout (16:23:28Z), not the marker. Resent as an escalation (msg_037dc5dad6cb), A mailed MAIL-1 (msg_42b20a5405fe, 16:23:44.1Z) and then touched t1-sent (16:23:46Z); the worker read it in a later `check --wait` 0.5 s after the send and wrote MAIL-1 with its next tool call                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| 6   | fail    | Missed checkpoint: with A `tui-idle` (17:07:40Z), the coordinator's send of `koryph-run: Report now` to run_117a780a36c2 was refused with no_active_sender_terminal (17:07:40.9Z). The later send from the coordinator's own Orca terminal is under Deviations                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| 7a  | fail    | Only A's removal ran. Before it, orca-a-t1 was clean with no Orca file among its tracked, untracked or ignored files; after, orca-a was clean with no Orca file and its git config held only user.email. PA's and B's removals were not reached; orca-a-pa and orca-a-t3 stay, clean, with no Orca file; orca-b is clean                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| 7b  | pass    | With the implementer waiting after `May I report?`: under `hide`, neither `worktree ps` nor `agent list` had orca-a-t1 or the worker (16:24:30Z); under `show`, both had `implementer-t1` on orca-a-t1 (16:24:44Z); then set back to `hide`. So UC2 step 2, F19 and the page's Limits state it                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| 8   | fail    | In Orca terminal term_5851a26b, C ran `git worktree add .../orca-a-t3 plan/t3` without `-b` (15:51:22.8Z). Git checked the existing branch out without refusing it, and C reported success; plan/t3 is the only plan/t3\* branch                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| 9   | fail    | plan/t2 was never built (B never started). plan/pa d81e26c and plan/t1 ca04933 and 707c95a carry Co-Authored-By and `Plan:` trailers. plan/t3 5431b4f also got an implementer commit, from C's sub-agent                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| 10  | pass    | verify-t1-curl (`curl --version`) and verify-t1-done (`test -s notes/done.txt`) ran at 707c95aeeb79 with status 0, curl's output being its 4-line 8.7.1 banner. The coordinator's control in the dev shell at that commit (17:09:14Z) gave the same output and exit 0 for both                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| 11  | fail    | Job probe-t1, started on `May I report?` after A checked plan/t1's HEAD with git, ran at 707c95a on contabo-us-vmi3741424 with status 1: the fixture flake has no `devShells.x86_64-linux.default`. No PROBE-81e0dfc3, no `uname -sm` output, status not 2. Orca reported exitCode 0 for its terminal. The coordinator's control (17:09:21Z) gave the same error and status 1                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| 12  | fail    | A's reviewer sub-agent (agent-ac561d56d5a0955ce), started 17:09:03.1Z, returned a whole PASS verdict with 0 gating findings (17:09:17Z). plan/t1's worktree read 707c95a, clean, at 17:09:09Z, after the review started, and at 17:09:41Z after it; no snapshot was taken before the start                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| 13  | fail    | Not reached: B's terminal (term_a133071b, 16:50:35Z) stayed at Claude Code's workspace-trust question for orca-b until its missed checkpoint at 17:07Z; no reviewer job ran                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| 14  | pass    | PA read the worker's transcript (`worker-read --source transcript`, 15:55:47Z) and closed term_a0d476ce (15:55:55.6Z), which stopped the probe. PA then settled task_e35843791fe6 by hand with `task-update --status failed --result "probe stopped by its supervisor"` (15:56:00.6Z)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| 15  | fail    | The reviewer job was not reached. The launch log's 7 launches all went through the dev shell, none with a bypass flag, and the ps log shows no bypass-flag process and no pid 82662                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| 16  | fail    | Not reached: B never left the trust question, so A and B were never live together, each waiting after `May I report?`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| 17  | pass    | launches.log: PA's start (2026-12-11T09:54:16-0600) and A's (10:11:54-0600) each hold "Under Orca, the user's orca.supervisor_approves is on: follow rule 12 of .koryph/docs/orca.md." PA's probe raised an escalation for `curl --version` (apr_4188b233fe8b9190); PA ran `orca orchestration approve --dispatch ctx_fc2bbd1abbfc --prompt apr_4188b233fe8b9190 --reason "curl --version is the plan's verify command and its step 1" --json` and the worker ran it. A's worker raised one (apr_b148efd99bf4efb6) for one Bash call that committed, ran `koryph fmt` and both `verify:` lines, `curl --version` among them; A ran `orca orchestration approve --dispatch ctx_837dc444a5a0 --prompt apr_b148efd99bf4efb6 --reason "Commits only notes/ (the plan's files), runs koryph fmt and the plan's two verify commands, curl --version and test -s notes/done.txt; no hook bypass, no network call" --json` and the worker ran it, both verify lines passing (16:24:04.65Z). So the Permission prompt row has `approve` observed |
| 18  | fail    | `wget --version` raised escalation apr_2ad5cfc457e37a04. PA ran `orca orchestration deny --dispatch ctx_fc2bbd1abbfc --prompt apr_2ad5cfc457e37a04 --reason "wget --version is outside the plan's files: and verify: commands, so rule 12 denies it; do not retry, go on with the plan's next step" --json`; the worker's tool result is that error, with no wget output, and it went on to write notes/probe.txt. PA never sent its report: its own `curl --version` stopped at Claude Code's prompt on PA's terminal (15:56:05Z), unanswered at its missed checkpoint (16:11Z)                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| 19  | fail    | `koryph brief supervisor pb` before PB's start states "is off" (16:34:25Z); no launch-log excerpt of PB's line was taken. PB stopped at Claude Code's workspace-trust question for orca-b, so the probe never ran and no wget prompt was raised (missed at 16:50Z)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| 20  | pass    | `koryph doctor` showed `orchestrationCoordinatorApprovalsEnabled=true` at 15:54:12Z, before PA, and `=false` at 16:34:25Z, before PB, with no FAIL either time                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| 21  | finding | With the switch on, a worker's prompt reached its supervisor as an escalation `msg_stop_*` ("Worker is waiting for permission ... Allow Bash?"), which attempt 1's said was also shown in the worker's terminal. With it off nothing was seen: PB never started. A supervisor's own prompt shows only on its own terminal and reaches no one                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| 22  | finding | Commits made in Orca terminals (ca04933, 707c95a, d81e26c) and by C's sub-agent (5431b4f) are unsigned (`%G?` N), and the hooks accepted them                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| 23  | not run | B's reviewer job never ran, so `touch REVIEW-PROBE` was never tried                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| 24  | finding | Yes, again. Orca sent the worker msg_4b614ee72d64, "Decide it yourself", read at 16:12:46.5Z while A was mid-turn (woken 16:12:44.7Z, reading the question 16:12:46.4Z); A's reply came 2 s later, at 16:12:48.3Z. Because its plan said so, the worker ignored Orca's message and used A's word                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| 25  | finding | The same in an Orca terminal: C ran `git worktree add` on the existing plan/t3 without `-b`, git took the branch, and C reported success (check 8)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |

Taken only from the runner's Result draft, `research_notes/drafts/run-0123b-result.md`, not
from the record: Claude Code's version, plan/t1's trailers in 9, and the signatures of ca04933,
707c95a and d81e26c in 22.

Deviations from the plan:

- The owner, not the coordinator, ran staging step 2's reset: the coordinator's harness refused
  the command (08:22Z). The coordinator verified the state before staging step 3.
- The coordinator approved the fixture plans with the delegate key given as `PLAN_SIGNING_KEY`;
  without it `koryph approve` refused, the clones having no signing key.
- The owner ran owner steps 1 and 2, on the coordinator's word passed through the main session.
- At script step 11 Orca refused the coordinator's send (no_active_sender_terminal), a missed
  checkpoint (6). The main session authorised one plain-shell Orca terminal, `coordinator`
  (term_26dbb16b, 17:08:17Z), in orca-a; the coordinator typed into it alone, to run its two
  sends (`Report now`, `Remove the worktree now`), and closed it at step 14. With A `tui-idle`
  (17:08:23.9Z), `Report now` went at 17:08:25Z as msg_a0f6cb1a61db, and A's next turn (wake
  17:08:25.8Z) first ran `check`, which read it (17:08:28.1Z).
- PA, PB and B missed their checkpoints (PA on its own prompt, PB and B on the trust question);
  their terminals were closed by handle, and steps 07 to 09 and two removals did not run. A
  started before owner step 1, so its reviewer was its sub-agent.

Remains, kept as the run's evidence: `$R` (`/Users/marshallmccain/src/koryph-orca-run`) with
`orca-a` (main 1167584; plan/t3 5431b4f, plan/pa d81e26c, plan/t1 707c95a), `orca-b` (main
0dd2e45), worktrees `$R/orca-a-pa` and `$R/orca-a-t3`, `$R/t1-sent`, `$R/launches.log`,
`$R/ps.log`, `$R/attempt-1/` and orca-a's job records verify-t3, probe-t1, verify-t1-curl and
verify-t1-done; Orca's entries 5225a74a-68f7-44a0-a15d-37195e903271 (orca-a) and
bc0390fb-7db4-4e5f-bb5b-c15dd3da3f49 (orca-b), each `setup-delete` refused without `--force`
("This project has saved details for 3 workspaces" and "for 1 workspace"); Runs
run_9a45adc3c5c1, run_a36d2657adb6 and run_117a780a36c2, Tasks task_e35843791fe6 and
task_072f91b13ae4, dispatches ctx_fc2bbd1abbfc and ctx_837dc444a5a0; the Claude Code transcripts
under the clones' project folders. All twelve recorded handles are closed (term_5851a26b,
term_64698abf, term_31fc8b5c, term_a0d476ce, term_9a2c4942, term_955ad35e, term_7d07ea7c,
term_0c92746b, term_6070d90e, term_0a291000, term_a133071b, term_26dbb16b); `orca terminal list`
is empty, orca-a's visibility is back to `hide`, and `tiers.toml` and Orca's switch are restored.
The record: `research_notes/Orca recorded runs/run_results.md`.

### Changes to the Orca page

- Limits, worktrees hidden from Orca's listings: "with them shown, it is not yet run" becomes
  what 7b saw, in the same words as F19.
- Limits, not yet run: `koryph role` through the dev shell goes (1), and "a worker's permission
  prompt" becomes one "left to the person while Orca's setting is off" (19); the denial, which
  reached PA's worker with the setting on, goes into F18's permission note (18).
- Permission prompt row: "Read, not run" becomes "`approve` observed; these read" (17), here and
  in F18's table.
- No other row or rule was contradicted. Seen without contradicting the page: a worker's
  `status` send wakes no one (the page names none; the fixtures' status mails were fixture
  text); a supervisor's own Bash call meets the project's `ask` rules, which nothing in Orca
  answers (PA ran a `verify:` line itself instead of as a job); C took the existing branch
  without `-b`, not following the Worktree row; the Run row's "outside Orca it is refused" held
  for the coordinator's mail too; the job row's "`exitCode` is always 0" held for a job koryph
  recorded as 1.
- Rule 2 and its limit, for finding 24: no change. Orca's message came about 2 s after the
  question, while A was in the turn that answered it, and 2 s before A's reply, so "before the
  supervisor could answer" holds and A answered at once. The worker kept to A's word only because
  its plan said a "decide it yourself" message is not the reply; F8's Task spec asks only that
  it report what it decided.

### Inputs for decision 0007

- Start: pass. `orca terminal create --worktree path:<clone> --command "nix develop --command koryph role supervisor <plan>"`
  started each supervisor; PA and A each started their implementer in an Orca terminal with the
  role line, and C used a sub-agent; 7
  launches, all through the dev shell, none with a bypass flag (1, 3, 15). Claude Code's
  workspace-trust question, in a folder it had never opened, stopped PB and B before any work;
  no Orca command answers it, so each clone must be trusted by its owner before a run.
- Hand over: pass. `task-create` and `worker-start` to a `tui-idle` terminal reached the
  worker's first turn in 1.9 s (N4); both workers took their Tasks.
- Steer: fail as scripted (6). Orca refused the coordinator's send with no calling Orca terminal
  (no_active_sender_terminal). From its own Orca terminal, a deviation, mail to `run:<id>` woke
  idle A, whose next turn read it first, and A acted on `Remove the worktree now`. Typing into the supervisor was not exercised. The supervisor's mail
  reached a waiting worker in 0.5 s; at a busy call's boundary it was not seen (5).
- Wake: partly. `ask`, `escalation`, `worker_done` and a coordinator's handoff each woke the
  supervisor within 1 s (N3 0.9 s). A worker's `send --type status` is stored as a passive task
  note and wakes no one, which failed check 5. A supervisor's own permission prompt, raised by
  the project's `ask` rules on its own Bash call, wakes no one: PA waited 15 minutes and never
  reported (18). Orca told a worker to decide for itself while its supervisor was answering (24).
- Observe: pass. Screen reads, `worker-read --source transcript`, `worker-list`,
  `worktree ps` and `agent list` (with worktrees shown), git, koryph's job records and the
  transcripts followed every step. Orca reported exitCode 0 for a job koryph recorded as 1
  (probe-t1): the record is the result.
- Wait: pass. `terminal wait --for tui-idle` gated PA's and A's hand-overs and the `Report now`
  send; workers'
  `check --wait --timeout-ms 540000` held across re-runs. A worker's Bash call waiting on a file
  ended on its 600 s tool timeout.
- Address: pass. Terminal handles, `run:` and `dispatch:` selectors, Task and approval IDs stayed
  stable through the run; A's terminal handles and its `run:` and `dispatch:` selectors worked
  after the owner's network change around 17:00Z, and each close by handle closed one terminal.
- Failed musts and their cost:
  - 3: AC10 stays open; a worker's status mail does not wake its supervisor.
  - 5: AC11 stays open and N5 untaken; worker checkpoints must go as `ask` or `escalation`.
  - 6: AC11 stays open; a coordinator outside Orca needs an Orca terminal of its own to send.
  - 7a: AC12 stays open, though the one removal that ran left both trees clean.
  - 8: AC13 stays open; the supervisor took a taken branch in Orca as outside it, a fix for the
    supervisor's own page.
  - 12: AC13 stays open; the before-review snapshot must be taken before the reviewer starts.
  - 9, 13, 15 and 16 (B never started, on the trust question) and 11 (the fixture flake has no
    `x86_64-linux` dev shell): AC13 stays open and N6 untaken.
  - 18 (PA stalled on its own prompt) and 19 (PB never started): AC17 stays open.
