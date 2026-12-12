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
