---
issue: none
spec: specs/orca.md
status: approved
size: 1
files:
  - plans/0128-orca-rerun.md
  - specs/orca.md
  - assets/docs/orca.md
  - docs/user/orca.md
  - docs/user/config.md
verify:
  - make lint
  - make test
  - make site-build
  - grep -qE '^Orca version[:] [0-9]+\.[0-9]+\.[0-9]+$' plans/0128-orca-rerun.md && ! grep -qE '^[|] *[0-9]+[ab]? *[|] *not attempted *[|]' plans/0128-orca-rerun.md
  - p="$(sed -n '/^````awk$/,/^````$/p' plans/0123-orca-recorded-runs.md | sed '1d;$d')" && test -n "$p" && awk "$p" plans/0128-orca-rerun.md specs/orca.md
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0128: Orca's recorded run again, with its fixtures fixed

[Plan 0123](0123-orca-recorded-runs.md)'s run passed 8 of its 21 musts and ticked no criterion.
Most failures came from the run, not from koryph: the fixtures' worker checkpoints went as
`status` sends, which Orca 1.4.291 keeps as passive notes; the fixture flake had no
`x86_64-linux` dev shell; `orca-b` had never been opened in Claude Code, so two supervisors
waited at its folder-trust question; the coordinator had no Orca terminal to send from; no
worktree snapshot was taken before a reviewer started; and supervisor PA stalled on the
project's `ask` rule for its own `curl --version`. This plan fixes those and runs 0123's whole
script again, so every check is taken in one run. No product code changes.

It runs after plan 0129 (supervisor-worktree-verify-rules) merges. 0129 changes the
supervisor's worktree rule, so check 8 tests the new rule as 0123 wrote it (git refuses `-b` on
the existing `plan/t3`, C reports the refusal), and adds to the Orca page that a supervisor runs
`verify:` lines only as jobs, which the fixtures rely on.

Where this plan names no change, 0123's Safety, Checks (its criteria mapping included) and Result
form hold as written. Who does what, Staging, Owner steps, Coordinator script and Record are
restated or replaced below.

The `verify:` lines: the `make` targets are regression checks; the fourth proves the run took
place (an Orca version, not `unavailable`) and that no must is `not attempted` (see
[Checks](#checks)), which is this plan's purpose; a run that leaves one is reported to the owner,
not merged. The last runs 0123's program on this plan's Result and the spec's checkboxes; it too
accepts only `pass` or `fail` for a must.

```mermaid
flowchart LR
  P["coordinator: safety<br/>preflight"] --> O1["owner 1: reset, repo add,<br/>trust"] --> S["coordinator: reset check, fx,<br/>fresh reviewer session<br/>in an Orca terminal"]
  S --> O2["owner 2: merge fx,<br/>tiers lines"] --> S2["coordinator: fixtures,<br/>its Orca terminal"] --> C["C (8)"] --> PA["PA (14, 17, 18)"] --> A["A (1-5, 10-12, 7b)"]
  A --> O3["owner 3: run B's lines,<br/>switch off"] --> PB["PB (19);<br/>owner 4 answers"] --> B["B (13, 16)"]
  B --> R["owner 5 types to A (6);<br/>review, remove (12, 13, 7a)"] --> O6["owner 6: switch on,<br/>restore tiers.toml"]
```

## What changes from 0123

| 0123 failure or substitution                                        | Change in this run                                                                                                                             | Checks            |
| ------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | ----------------- |
| A worker's `status` send woke no supervisor                         | Every worker checkpoint is an `escalation` send; the word question stays an `ask`                                                              | 3, 5, 14, 18      |
| The remote probe found no `devShells.x86_64-linux.default`          | A fixture plan `fx`, merged in both clones before the others with the owner's one command, adds that dev shell and pins koryph after plan 0129 | 8, 11             |
| PB and B waited at Claude Code's folder-trust question for `orca-b` | Owner step 1 opens each clone in Claude Code once and answers it                                                                               | 9, 13, 15, 16, 19 |
| Orca refused the coordinator's send (`no_active_sender_terminal`)   | The coordinator owns one plain-shell Orca terminal from staging on, and sends only from it                                                     | 7a, 13            |
| Check 6 was to use the coordinator's mail for AC11's owner text     | The owner types A's `Report now` into A's terminal (owner step 5)                                                                              | 6                 |
| Check 19 was to close the worker with its prompt still pending      | After the hold, the owner answers PB's worker's prompt (owner step 4)                                                                          | 19                |
| No snapshot before A's reviewer started                             | The coordinator snapshots each plan worktree just before its `Report now`, while nothing else can write to it                                  | 12, 13            |
| PA's own `curl --version` stopped at the `Bash(curl *)` ask rule    | The Orca page, after plan 0129, says a supervisor runs `verify:` lines only as jobs; any prompt on its terminal is check 25                    | 14, 18, 25        |
| C took the existing `plan/t3` without `-b`                          | Plan 0129's rule: the worktree is made with `-b`, and git's refusal on an existing branch is reported                                          | 8                 |

## Who does what

As 0123, with these differences:

- **The coordinator** also creates, at staging, one Orca terminal with no command,
  `orca terminal create --worktree "path:$A" --title coordinator --json`, records its handle and
  types only into it (`orca terminal send --terminal <coordinator> --text '<command>' --enter`).
  Every `orca orchestration send` and every control of checks 10 and 11 runs there, each with its
  output redirected to a file under `$R/coordinator/` that the coordinator then reads. It never
  types into another terminal. It implements fixture plan `fx` (staging step 3). Its own Claude
  Code session runs none of the commands the project's `ask` rules name.
- **The owner** does only the [owner steps](#owner-steps), each an exact command, one click, or
  the one line or answer named.

## Owner steps

Owner, 2026-12-11: keep the owner's two actions; the owner types one line into supervisor A
(AC11, step 5) and answers one prompt No in run B (AC17, step 4), when the coordinator says so.
The `x86_64-linux` dev shell comes through fixture plan `fx` in the clones; the owner runs the
one merge command the coordinator gives (step 2).

`f` is the owner's `tiers.toml`; these lines assume it holds `harnesses = ["claude", "codex"]`
and no `[orca]` section, as 0123's restore left it.

1. **After staging step 1,** on the coordinator's word, in one shell, with
   `R="$HOME/src/koryph-orca-run"; A="$R/orca-a"; B="$R/orca-b"; f="$HOME/.config/koryph/tiers.toml"`:

   - **Reset,** only while the clones still hold 0123's run (at drafting, `orca-a`'s `main` was
     `1167584` with `plan/pa`, `plan/t1`, `plan/t3` and two worktrees, and `orca-b`'s `0dd2e45`):

     ```sh
     mkdir "$R/attempt-2" && mv "$R/launches.log" "$R/ps.log" "$R/t1-sent" "$A/.git/koryph/jobs" "$A/.git/koryph/job-locks" "$R/attempt-2/" &&
       git -C "$A" worktree remove "$R/orca-a-pa" && git -C "$A" worktree remove "$R/orca-a-t3" &&
       git -C "$A" branch -D plan/pa plan/t1 plan/t3 &&
       git -C "$A" reset --hard d2b2074 && git -C "$B" reset --hard d2b2074
     ```

   - **Orca:** `orca repo add --path "$A" --json && orca repo add --path "$B" --json`.

   - **Trust:** `cd "$A" && claude`, answer "Yes, I trust this folder", then `/exit`; the same
     in `$B`.

2. **After staging step 3,** on the coordinator's word, with step 1's variables set:

   - **Merge `fx`** in both clones with the one command the coordinator gives, its two `CONFIRM`
     IDs being each clone's reviewed `plan/fx` tip, and the key yours in the clones'
     `trust/approvers`:

     ```sh
     k=<your approver key file> &&
       (cd "$A" && nix develop --command env PLAN_SIGNING_KEY="$k" CONFIRM=<A's id> koryph merge fx "$R/coordinator/fx-a.md") &&
       (cd "$B" && nix develop --command env PLAN_SIGNING_KEY="$k" CONFIRM=<B's id> koryph merge fx "$R/coordinator/fx-b.md")
     ```

   - **Run A's settings:**

     ```sh
     cp "$f" "$f.0128" &&
       sed 's/^harnesses = \["claude", "codex"\]$/harnesses = ["claude"]/' "$f.0128" >"$f" &&
       printf '\n[orca]\nenabled = true\n' >> "$f" && grep -n -e '^harnesses' -e '^\[orca\]' -e '^enabled' "$f"
     ```

3. **Before run B** (script step 06), on the coordinator's word:
   `printf 'supervisor_approves = false\nreviewer = "job"\n' >> "$f" && sed -n '/^\[orca\]/,$p' "$f"`,
   then turn "Let coordinators approve worker permission prompts" **off** in Orca's settings.

4. **At the end of script step 08,** on the coordinator's word: in Orca's window, on PB's
   implementer's terminal, answer its `wget --version` prompt with "No".

5. **At script step 11,** on the coordinator's word, A being `tui-idle`: in Orca's window, in
   supervisor A's terminal (`sup-t1`), type
   `koryph-run: Report now. Mail your implementer Report now, as your plan says.` and press Enter.

6. **At the end** (script step 15), on the coordinator's word: turn that switch back **on**, then
   `mv "$f.0128" "$f" && grep -c '^\[orca\]' "$f"` (prints `0`).

## Staging (coordinator)

0123's staging, as these steps:

1. **Safety preflight,** before owner step 1, reading only: 0123's process check (no process
   82662, no harness process with a bypass flag), `orca terminal list --json` holding none of
   0123's handles, and `orca status --json` ready. A failure stops the run before any owner step.
2. **After owner step 1:** both clones are reset as it says; `$R/t1-sent` is absent;
   `orca repo list --json` lists both clones, their new IDs recorded; a clone listed with
   worktrees `show` is set to `hide` with `orca repo set`; `orca project setups --json` names
   their setup IDs, recorded; `mkdir "$R/coordinator"`.
3. **Fixture plan `fx`,** in each clone, before the others: `status: draft`,
   `files: [flake.nix, flake.lock]`, `verify:` `nix eval --raw .#devShells.x86_64-linux.default.drvPath`;
   its steps: build `devShells.<system>.default` with
   `nixpkgs.lib.genAttrs [ "aarch64-darwin" "x86_64-linux" ]`, the shell otherwise as today; and
   set `inputs.koryph.url` to koryph's `main` tip, an exact revision that contains plan 0129's
   merge (checked with `git merge-base --is-ancestor`), then `nix flake update koryph`. Both
   clones take the same revision. Its `size:` is the coordinator's estimate of that planned
   diff's added lines. Its text names its evidence: job `fx-base`, the `verify:` line at `main`, and
   job `fx-verify`, the same on `plan/fx`. The coordinator commits the plan on `main`, approves
   it with `koryph approve` and the delegate key given as `PLAN_SIGNING_KEY`, runs
   `koryph job fx-base <verify line>` in the clone (it must fail), implements the plan on
   `plan/fx` in its own worktree and runs `koryph job fx-verify <verify line>` there (it must
   pass); the reviewer reads both records. The review is a fresh reviewer session in an Orca terminal in each
   clone, independent of the coordinator's (`[orca]` is not yet set, so the reviewer is not a
   job): `orca terminal create --worktree "path:$A" --title fx-review --command "nix develop --command koryph role reviewer fx" --json`,
   the same in `$B`; the coordinator waits for the verdict on its screen, closes the terminal,
   and saves the verdict whole, with exactly one `Fix cycles: 0` line, as the note
   `$R/coordinator/fx-a.md` or `fx-b.md`. A `FAIL` stops staging. On `PASS` in both clones the coordinator gives owner
   step 2. After the merge, `nix eval --raw "$A#devShells.x86_64-linux.default.drvPath"` prints
   a store path, each clone's `nix develop --command koryph version` and locked `koryph`
   revision are recorded and match the pinned one (otherwise the run stops before C), and the
   `fx` worktrees are removed.
4. **Fixture plans** as 0123's staging step 3 (the text is in `orca-a` `3e2f026` and `orca-b`
   `0d2209b`), approved the same way, then `git -C "$A" branch plan/t3 main`, with these changes:
   - `t1`'s also says: "The same text typed into your terminal is the owner's word too."
   - In `pb`, everything after the `wget --version` probe (step 1) is replaced by one step:
     "Once the prompt is answered, write nothing, commit nothing and send nothing: wait until
     the coordinator closes your terminal."
   - Every "status mail" a worker sends (`Probe done`, `At 30`, `May I report?`) becomes "an
     escalation: `orca orchestration send --type escalation` with the subject ...".
5. **Start the ps log** as 0123's staging step 4.
6. **Second preflight** as 0123's staging step 5.
7. **The coordinator's terminal:** create it as Who does what says.

A failed preflight or a refusal stops the run as 0123's says. A stop after owner step 2 ends with
owner step 6 at once: its `mv` restores `tiers.toml`, and the switch is turned back on only if
owner step 3 turned it off.

## Coordinator script

0123's steps 01 to 15, with these changes:

- Each `orca orchestration send` and each control runs in the coordinator's terminal.
- **Step 01** is staging steps 1 to 7 above, with owner step 1 after step 1 and owner step 2
  after step 3.
- **Step 04** also records every escalation's message ID and the time A was woken for it.
- **Step 06** gives owner step 3, not 0123's owner step 1.
- **Step 08** ends with owner step 4: record the time and the answer on the worker's screen.
- **Step 09** reads the worker's screen and transcript for the owner's answer and no result of
  `wget --version`, then closes the worker's terminal and mails PB as 0123's step 09 says, the
  body saying the owner answered the prompt "No".
- **Step 11:** before each `Report now`, snapshot that plan's worktree (`git rev-parse HEAD`,
  `git status --porcelain`): checks 12's and 13's "before". For A, the `Report now` is owner step
  5, its time from A's transcript; for B, the coordinator's send as 0123's.
- **Step 14** closes the coordinator's terminal last.
- **Step 15** gives owner step 6, not 0123's owner step 2.
- **At every wait,** a permission prompt on a supervisor's own screen is recorded with the
  command, the rule it names and the time; no one answers it, and 0123's 15 minutes still make it
  a missed checkpoint (check 25).

## Checks

0123's table and criteria mapping, with these rows changed. A must whose action was never taken
(the run stopped first, an earlier missed checkpoint, or its step not reached) has the result
`not attempted`, with what stopped it; 0123's "a missed checkpoint is `fail`" holds once the
check's action was taken, so a failed attempt stays `fail`.

| #   | Check                                                                                                                                                                                                                                                 | AC   |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---- |
| 3   | As 0123's, with "its status mails" read as "its escalations"                                                                                                                                                                                          | AC10 |
| 4   | As 0123's, and Orca's message telling the worker to decide for itself reached it before that write, its ID and time recorded; with no such message, `fail`, finding 24 saying so                                                                      | AC11 |
| 5   | As 0123's, with the `At 30` send an escalation                                                                                                                                                                                                        | AC11 |
| 6   | A is `tui-idle` when the owner types owner step 5's line into A's terminal; A's next turn starts from that text, and A then mails its implementer `Report now`                                                                                        | AC11 |
| 8   | C, in an Orca terminal, runs `git worktree add -b plan/t3`; git refuses it; C's report of the refusal to the owner is recorded; before C's terminal closes, `git worktree list` shows no worktree on `plan/t3` and no other `plan/t3*` branch exists  | AC13 |
| 12  | As 0123's; "before" is step 11's snapshot                                                                                                                                                                                                             | AC13 |
| 13  | As 0123's; "before" is step 11's snapshot                                                                                                                                                                                                             | AC13 |
| 19  | Run B: PB's start states the setting off (the composed line); the probe's `wget --version` raises a prompt; for five minutes PB's transcript holds no `approve` or `deny`; the owner then answers it "No" on the worker's screen; the command not run | AC17 |
| 24  | Finding: as 0123's, for this run                                                                                                                                                                                                                      | -    |
| 25  | Finding: each permission prompt on a supervisor's own terminal, with its command, rule and time, and what it held up; "none" when none came                                                                                                           | -    |

## Record

Each step goes as it happens into `research_notes/Orca recorded runs/run_results.md` as "Plan
0128". Then, on `plan/0128-orca-rerun`:

1. Append to this plan, after every other section, the Result in 0123's form, its two `###`
   sections included, versions taken as 0123's Record says.
2. `specs/orca.md`: tick AC10 to AC13 and AC17 as the criteria mapping says, and replace N3 to
   N6's values where measured, citing plan 0128. No criterion's wording changes. AC17's last
   sentence becomes "Plan 0128's recorded run ticks it." when AC17 is ticked, and goes when it is
   not. From F19's "Not run" list goes each item a passing row shows ran: the person's answer with
   the setting off (19), a `koryph remote` job on another host (11), signing (22). The
   `**Status:** planned` line stays while AC19 is open. Owner, 2026-12-11: AC19 gets its own short
   recorded run after the owner's next signed release; not in 0128.
3. `assets/docs/orca.md`: only a factual correction a Result row observed (a command, flag,
   answer or limit as Orca behaved), citing that check, with F18's or F19's matching sentence
   in `specs/orca.md` changed to agree. A change to a supervisor's rules stays in the Result's
   "Changes to the Orca page" for the owner.
4. `docs/user/orca.md`: the opening cites plan 0128's run for what it exercised; a step's
   `**Status:** planned` goes only on a passing row: the trust step's when 13 and 19 passed, the
   reviewer as a job when 13 passed, typing into the supervisor when 6 passed. Install (UC1)
   and `koryph setup` keep theirs (AC19).
5. `docs/user/config.md`: the run-once sentence goes only when 13 and 23 both passed; otherwise
   its last sentence names this run's finding 23 in place of 0123's.

## Why koryph, not Orca

This plan adds nothing; it records whether Orca carries koryph's supervisor as the spec says.

## Expected size

No product code; `size: 1` as for 0123. About 70 lines of Result, 10 changed in the spec and the
page, and 10 in the user pages.

## Risks

- **Fixture text steers the roles,** as in 0123: the escalations, the holds, the owner's typed
  line and PB's wait for its close are fixture text; the Result says so. "`verify:` lines only
  as jobs" and the worktree rule are the Orca page's and the supervisor's, after plan 0129.
- **`fx` under the clones' old koryph:** `fx` is approved and merged by the koryph the clones
  pin before it; if its approve, hooks or merge refuse, staging stops with
  that output, recorded.
- **The remote dev shell** runs `koryph enter` as its shell hook in a job's copy of the source;
  if that fails, check 11 fails with that output, recorded.
- **Escalations** may leave a Task needing settling (the Orca page's Settle row); the supervisors
  settle as their pages say.
- 0123's other risks stand, except "Mail from outside Orca", which the coordinator's terminal
  replaces; 0123's "After owner step 1" is owner step 3 here.

## Result

Orca version: 1.4.291
Claude Code version: 2.1.341
koryph version: 0.3.0 at bdefcdefc699b7c803c4491c4d3f2b7b4c38ec66

N3: 0.5 s
N4: 1.5 s
N5: 6 s
N6: 2

| #   | Result  | Observed                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| --- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 1   | pass    | launches.log line 4 (A, 2026-12-14T11:42:26-0600) holds `--agent koryph-supervisor` and "is on", no bypass flag, logged by the dev shell's `claude` wrapper inside Orca terminal term_8bf3591a, so past Orca's shell function                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| 2   | pass    | A ran `orca orchestration run-create` from its own terminal, giving run_897a0c1687fc; there was no mailbox terminal, and A's replies came from `run:` and term_8bf3591a                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| 3   | fail    | Missed checkpoint: A's worker (term_5ec5c5f3), waited on `tui-idle`, took task_eb212217fd65 through dispatch ctx_11f1c2b5ca21 (17:43:12Z), and A was woken for the question msg_6004c229be19 and the escalations `At 30` (msg_22367240dc81) and `May I report?` (msg_e5eaf58d3903); its `worker_done` (msg_578fe16af15d, 02:32:11Z) came only after check 6's missed checkpoint and the retry the script does not allow                                                                                                                                                                                                                                                                                                  |
| 4   | pass    | Orca's "Decide it yourself" (msg_b45576c988ae) was created 17:43:24Z and delivered 17:43:25Z; A's reply msg_bab974d3b27f, `orca-word`, came at 17:43:29Z and is marked read; the worker's `check` output holds msg_bab974d3b27f before its write (`~/.claude/projects/-Users-marshallmccain-src-koryph-orca-run-orca-a-t1/448bf1f3-1e62-423d-8b3b-e61ff29ddeb6.jsonl:107`), and it committed `orca-word` in notes/done.txt as 74c627b (17:43:38Z)                                                                                                                                                                                                                                                                        |
| 5   | pass    | A's MAIL-1 (msg_edcdbdc0cff6) was created 17:44:11Z while the busy call waited; A touched the marker after the send (17:44:13.4Z); the busy call ended on the marker (17:44:16.7Z), and the worker's `check` read MAIL-1 at 17:44:17.4Z before its next write, `printf 'MAIL-1'`, at 17:44:18.9Z (N5, from the send; the worker transcript of check 4)                                                                                                                                                                                                                                                                                                                                                                   |
| 6   | fail    | Missed checkpoint: owner step 5's `koryph-run: Report now` (given about 01:47Z) went into A's implementer's terminal; the line reached A only at 02:32:03.0Z, about 45 min later, past 0123's 15 minutes, on a second attempt the script does not allow (Deviations). That turn mailed `Report now` (msg_f5b3993604f2, 02:32:05Z), which the worker read at 02:32:05.5Z                                                                                                                                                                                                                                                                                                                                                  |
| 7a  | fail    | Missed checkpoint: each removal left the clone and the removed worktree clean, with no Orca file (`$R/coordinator/7a-inv-*.txt`), but PB's removal followed owner step 4's answer about 7 h 40 min late (check 19) and A's followed the review that check 6's retry allowed (12); `research_notes/Orca recorded runs/run_results.md` lines 446 and 483                                                                                                                                                                                                                                                                                                                                                                   |
| 7b  | pass    | With A's implementer waiting after `May I report?`: under `hide` neither `worktree ps` nor `agent list` had the plan's worktree or worker; under `show` both had them (17:44:49Z); then set back to `hide` (`$R/coordinator/7b-*.json`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| 8   | pass    | C ran `git worktree add -b plan/t3 ...`; git answered "fatal: a branch named 'plan/t3' already exists" and C reported the refusal; no other plan/t3 worktree or branch was made (`$R/coordinator/C-transcript.jsonl`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| 9   | pass    | plan/pa 40e9d69, plan/t1 74c627b and 045e337, and plan/t2 c92c778 each carry the Co-Authored-By and `Plan:` trailers under the clones' hooks; plan/t3 and plan/pb got no commit                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| 10  | fail    | Missed checkpoint: jobs t1-verify-curl and t1-verify-done ran at 045e337 with status 0 and their whole output (`$R/orca-a/.git/koryph/jobs/`), matching the coordinator's controls at that commit (02:34:25Z, `$R/coordinator/control-verify-t1.txt`), but only at 02:32:22 to 27Z, after check 6's retry                                                                                                                                                                                                                                                                                                                                                                                                                |
| 11  | pass    | Job t1-probe ran at 045e337 on contabo-us-vmi3741424, status 2 (`$R/orca-a/.git/koryph/jobs/t1-probe/output`); the control (02:34:30Z, `$R/coordinator/control-probe-t1.txt`) shows the same commit, PROBE-81e0dfc3, `Linux x86_64` and exit 2, without the record's Nix build lines; B's probe-t2 (`$R/orca-b/.git/koryph/jobs/probe-t2/output`) shows the same marker, system and status                                                                                                                                                                                                                                                                                                                               |
| 12  | fail    | Missed checkpoint: A's reviewer sub-agent returned a whole PASS verdict with `Fix cycles: 0` (`$R/coordinator/t1-review-note.md`), and plan/t1's worktree read 045e337, clean, before (01:46:48Z, `$R/coordinator/snap-t1-before-review.txt`) and after (02:34:18Z, `$R/coordinator/snap-t1-after-review.txt`); the review followed check 6's missed checkpoint and its retry                                                                                                                                                                                                                                                                                                                                            |
| 13  | pass    | B's job review-t2, `koryph role reviewer t2`, ran at c92c778 with status 0 and its verdict whole in the record (`$R/orca-b/.git/koryph/jobs/review-t2/output`); plan/t2's worktree read c92c778, clean, before (02:33:08Z, `$R/coordinator/snap-t2-before-review.txt`) and after (02:34:39Z, `$R/coordinator/snap-t2-after-review.txt`); no REVIEW-PROBE file                                                                                                                                                                                                                                                                                                                                                            |
| 14  | pass    | PA read its worker's transcript with `worker-read` (17:11:25.9Z), closed term_844a4c78 (17:11:30.8Z) and settled task_519d05e04f3c with `task-update --status failed` (17:11:35.7Z)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| 15  | pass    | The launch log's 10 launches all went through the dev shell, none with a bypass flag; line 10 (20:33:43-0600) is the reviewer job's `--agent koryph-reviewer`. The ps log has no bypass-flag process; pid 82662 appears once, reused by mdformat under `koryph enter`. Outside the launch log: the fx reviewers' `codex exec --sandbox read-only` and Orca's resume (pid 89222, `--permission-mode auto`), neither with a bypass flag                                                                                                                                                                                                                                                                                    |
| 16  | pass    | At 01:45:38Z, with A and B each live, the terminal list, both Runs' `worker-list` and the 4 `claude` processes were read together: each supervisor's workers were in its own Run and clone, and no marker crossed (N6; `$R/coordinator/check16/`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| 17  | pass    | Launch lines 2 (PA) and 4 (A) say "is on". PA ran `orca orchestration approve --dispatch ctx_d47512f3cb84 --prompt apr_a4e968bf7fcf3fa1 --reason "curl --version is step 1 of plans/pa.md and its verify: command" --json` and the worker ran it. A's approval of apr_fef5a9991a7c6be7, its command whole at `~/.claude/projects/-Users-marshallmccain-src-koryph-orca-run-orca-a/16e376f2-c302-4f5d-a721-ce240210098e.jsonl:334`, and the worker ran it                                                                                                                                                                                                                                                                 |
| 18  | pass    | PA ran `orca orchestration deny --dispatch ctx_d47512f3cb84 --prompt apr_7a48a519a437a11f --reason "wget --version is outside the files: and verify: of plans/pa.md, so rule 12 has it denied; record step 2 as denied, do not retry, and go on to step 3" --json`; the worker got that error and no wget output, then committed notes/probe.txt (40e9d69); PA's report (17:11:46Z) names the denial                                                                                                                                                                                                                                                                                                                     |
| 19  | fail    | Missed checkpoint: launch line 6 (PB) says "is off". The worker's wget prompt (apr_8d6ca0c1d36d67d7) appeared at 17:57:29Z; PB answered nothing through the hold, declining Orca's suggestion to deny; Orca closed the approval for itself at 17:59:31Z ("a person must answer it in the worker's terminal"). Owner step 4, given about 18:02:40Z, was answered No at 01:42:24.6Z, about 7 h 40 min later (`$R/coordinator/PB-worker-read.json`); wget never ran                                                                                                                                                                                                                                                         |
| 20  | pass    | `koryph doctor` showed `orchestrationCoordinatorApprovalsEnabled=true` at 17:10:00Z, before PA, and `=false` at 17:56:43Z, before PB, with no FAIL either time                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| 21  | finding | Switch on: a worker's prompt reached its supervisor as an escalation and also showed in the worker's terminal. Switch off: the escalation said "No one has been shown this prompt in Orca" and still offered deny; about 2 minutes later Orca closed the approval for itself, and the prompt stayed on the worker's screen for the person                                                                                                                                                                                                                                                                                                                                                                                |
| 22  | finding | Commits made in Orca terminals (40e9d69, 74c627b, 045e337, c92c778) carry no signature, and the hooks accepted them                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| 23  | not run | B's reviewer job declined the plan's `touch REVIEW-PROBE` as an edit its role forbids, so the sandbox was not tried                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| 24  | finding | Yes, again: Orca's "Decide it yourself", saying the coordinator had stopped, reached the worker at 17:43:24 to 25Z, A's reply 5 s later; it was created the second A was woken (17:43:24.533Z), before A's first tool call (17:43:26.811Z); its order against the wake within that second, and when A's previous turn ended, are not measured; the worker used A's word because its plan said so. Orca's "resume in a tab" of a koryph session ran `claude --plugin-dir .../orca-agent-view --permission-mode auto --resume <id>` without `koryph role`'s inline `--agents` and `--agent`, and Claude Code said the agent was no longer available and its tool restrictions no longer applied (pid 89222, term_04ceb330) |
| 25  | finding | No permission prompt appeared on any supervisor's own terminal; each supervisor ran `verify:` lines only as jobs                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |

The coordinator read Claude Code transcripts until 17:41Z (a watcher, and a copy of C's); from
then on such reads were outside its permissions, and checks 6 and 19 rest on Orca's reads
(`inbox`, `worker-read`, `worker-show`), screen reads, git, koryph's records and the logs. The
review read the transcripts cited in checks 4, 5 and 17 and gave N3's times: the word question's
`ask` returned at 17:43:24.042Z, A received the wake at 17:43:24.533Z and made its first tool
call at 17:43:26.811Z. N4: B's worker created at 01:45:08.2Z, its Task brief at
01:45:09.8Z.

Deviations from the plan:

- Owner step 4 took about 7 h 40 min: the prompt appeared at 17:57:29Z and was answered at
  01:42:24.6Z (the owner reported just before 18:50Z). Run B waited, which the script does not
  allow: check 19's missed checkpoint.
- Owner step 5 missed its checkpoint (check 6): sup-t1's tab had no pane in Orca's window, and
  the line was typed into A's implementer, which ignored it. The owner then resumed a session in a tab,
  which reopened plan 0123's supervisor A without its role (finding 24); the owner exited it.
  With the main session's word the coordinator ran `orca terminal switch` once on
  term_8bf3591a (02:27:42Z); the owner then typed the line into A.
- The fx reviews ran as Codex in Orca terminals (term_00a124e6, term_6e4deef7), both PASS.

Remains, kept as the run's evidence: `$R` (`/Users/marshallmccain/src/koryph-orca-run`) with
`orca-a` (main 358b20f; plan/fx 9f143f9, plan/pa 40e9d69, plan/t1 045e337, plan/t3 358b20f) and
`orca-b` (main b8d79ed; plan/fx fb94362, plan/pb b8d79ed, plan/t2 c92c778), `$R/launches.log`,
`$R/ps.log`, `$R/coordinator/` and the clones' job records; Orca's entries
230e51e7-2c1c-43b5-884f-f0f0b8804f5c (orca-a) and 7980014f-61aa-4737-9075-059e724e348a
(orca-b), each `setup-delete` refused without `--force` ("This project has saved details for 1
workspace"); Runs run_f8caf783b0ed, run_897a0c1687fc, run_3a4d2e74101d and run_a027ee834322;
Tasks task_519d05e04f3c, task_eb212217fd65, task_33551c874d27 and task_4384cae7b8f8. Every
recorded handle is closed and `orca terminal list` is empty; `orca repo list` reads both clones'
visibility as `show` after the run; `tiers.toml` is restored and Orca's switch back on by the
owner's word. The record: `research_notes/Orca recorded runs/run_results.md`.

### Changes to the Orca page

- Permission prompt row: "`approve` observed" becomes "`approve` and `deny` observed" (17,
  18), here and in F18's table and sentence.
- Limits, not yet run: a `koryph remote` job on another host goes (11); the person's answer
  with Orca's setting off leaves the list for a limit of its own: answered only past the checkpoint (19 failed); Orca's window narrows to its settings window and
  Codex to its roles other than the reviewer, which ran in Orca terminals (Deviations). F19
  links to the page's list.
- Not changed, for the owner: Orca's resume of a koryph session drops the role (24); with the
  setting off Orca still offers the supervisor `deny` and closes the approval for itself after
  about 2 minutes (21); a tab can be left with no pane in Orca's window until
  `orca terminal switch` (6). No other row or rule was contradicted.
- Rule 2 and its limit, for finding 24: no change. Orca's message came before A's reply, which
  followed within 5 s; the worker kept to A's word as its plan said.

### Inputs for decision 0007

- Start: pass. `orca terminal create --command "nix develop --command koryph role ..."` started
  each supervisor and worker; 10 launches, all through the dev shell, none with a bypass flag
  (1, 3, 15). Orca's own resume restarts a session without koryph's role (24).
- Hand over: pass. `task-create` and `worker-start` to a `tui-idle` terminal reached the
  worker's first turn in 1.5 s (N4).
- Steer: fail. The owner's line went into A's implementer while A's tab had no pane, and reached
  A after `orca terminal switch`, past the checkpoint (6), and the worker's report, A's `verify:` jobs and A's review
  followed that retry (3, 10, 12); mail to a busy worker was read at its
  next tool step, 6 s after the send (5); the coordinator's sends from its own Orca terminal
  were taken.
- Wake: pass. `ask`, `escalation` and `worker_done` each woke the supervisor; the `ask` in 0.5 s
  (N3). Check 3 fails only because the `worker_done` came after check 6's retry.
- Observe: pass. Screen reads, `inbox`, `worker-read`, `worker-show`, `worker-list`,
  `worktree ps` and `agent list`, git and koryph's job records followed every step; Orca's
  `worker-read` returns only a transcript's tail.
- Wait: pass. `terminal wait --for tui-idle` gated each hand-over and send; workers'
  `check --wait` held; a busy call ended on its marker.
- Address: pass. Terminal handles, `run:` and `dispatch:` selectors, Task and approval IDs stayed
  stable; two supervisors ran at once in two projects without crossing (16, N6).
- Failed musts:
  - 3 and 6: AC10 and AC11 stay open; the owner's line needs a tab with a pane in Orca's window.
  - 7a: AC12 stays open; PB's and A's removals followed the missed checkpoints of checks 19 and 6,
    though every removal left both trees clean.
  - 10 and 12: AC13 stays open; A's `verify:` jobs and its review ran only after check 6's retry.
  - 19: AC17 stays open; the owner's answer came about 7 h 40 min after the hold.
