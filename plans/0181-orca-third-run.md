---
issue: none
spec: specs/orca.md
status: approved
size: 1
files:
  - plans/0181-orca-third-run.md
  - specs/orca.md
  - assets/docs/orca.md
  - docs/user/orca.md
verify:
  - make lint
  - make site-build
  - p="$(sed -n '/^````awk$/,/^````$/p' plans/0181-orca-third-run.md | sed '1d;$d')" && test -n "$p" && { out="$(awk "$p" plans/0181-orca-third-run.md specs/orca.md)"; test $? = 3 && test "$out" = "record complete; open:"" AC19"; }
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0181: Orca's third recorded run, for the six open criteria

## Owner's hour

Fourteen short cues in one sitting. The coordinator stages everything before it and says
"ready"; T is the moment you run cue 1. Each cue is one paste the coordinator gives you filled in,
one action in Orca's window, or one reply. Run the pastes in one shell, which keeps cue 1's
variables. Expected end: about T+40. **Deadline: T+75.** At the deadline, or at any stop, the
coordinator gives you the [restore cues](#restore-cues) at once, whatever has run.

| When | Cue                                                                          | Kind   | Limit  |
| ---- | ---------------------------------------------------------------------------- | ------ | ------ |
| T+0  | 1. Check `tiers.toml` and that no backup exists                              | paste  | -      |
| T+1  | 2. Merge the koryph pin in both clones                                       | paste  | -      |
| T+4  | 3. Write run A's `tiers.toml` lines (the first settings change)              | paste  | -      |
| T+5  | 4. In Orca's settings window, set `grok` to full access; reply "done"        | action | -      |
| T+7  | 5. Run `koryph setup` in both clones                                         | paste  | -      |
| T+9  | 6. Read `grok`'s permission in Orca's settings window; reply                 | reply  | -      |
| T+10 | 7. Quit Orca and open it again; reply "reopened"                             | action | -      |
| T+12 | 8. Read `grok` again; set the approvals switch if setup named a value; reply | reply  | -      |
|      | (supervisor A runs: about 8 minutes with nothing for you)                    |        |        |
| T+20 | 9. Write run B's `tiers.toml` line                                           | paste  | 10 min |
| T+21 | 10. Turn Orca's approvals switch off; reply "done"                           | action | (same) |
|      | (supervisor PB's three-minute hold)                                          |        |        |
| T+26 | 11. In the pane the coordinator names, answer the prompt "No"                | action | 5 min  |
| T+28 | 12. In the pane the coordinator names, type one line into supervisor A       | action | 5 min  |
|      | (A reviews; worktrees are removed: about 10 minutes)                         |        |        |
| T+38 | 13. Set the approvals switch to its recorded value; reply "done"             | action | -      |
| T+39 | 14. Restore `tiers.toml`                                                     | paste  | -      |

Your active time is about 18 minutes. Never use Orca's **Resume in a tab** or reopen any session
during the sitting, never restart Orca after cue 7, even if it offers an update, and type only
into a pane the coordinator has just named.

01. **Cue 1:**

    ```sh
    R="$HOME/src/koryph-orca-run"; A="$R/orca-a"; B="$R/orca-b"; C="$R/run-0181"; f="${XDG_CONFIG_HOME:-$HOME/.config}/koryph/tiers.toml"
    test -r "$f" && test -w "$f" && ! test -e "$f.0181" && grep -qx 'harnesses = \["claude", "codex"\]' "$f" && ! grep -q '^\[orca\]' "$f" &&
      h0="$(shasum -a 256 <"$f")" && printf '%s\n' "$h0" >"$C/tiers-start.sha256" && echo "tiers ok: $f"
    ```

    It prints `tiers ok` and the path. Anything else: reply with what it printed; the run does not
    start. The path is the one koryph reads: `tiers.toml` in `$XDG_CONFIG_HOME/koryph`, or
    `$HOME/.config/koryph` when that is unset (`internal/cli/command.go`, passed to
    `roles.UserSettings`). The checksum of the file as it is now is kept for cue 14.

02. **Cue 2,** `k` your approver key file, the two IDs filled in by the coordinator:

    ```sh
    k=<your approver key file>
    (cd "$A" && nix develop --command env PLAN_SIGNING_KEY="$k" CONFIRM=<A's id> koryph merge pin "$C/pin-a.md"); echo "orca-a merge exit $?"
    (cd "$B" && nix develop --command env PLAN_SIGNING_KEY="$k" CONFIRM=<B's id> koryph merge pin "$C/pin-b.md"); echo "orca-b merge exit $?"
    ```

03. **Cue 3:**

    ```sh
    cp "$f" "$f.0181" && sed 's/^harnesses = \["claude", "codex"\]$/harnesses = ["claude"]/' "$f.0181" >"$f" &&
      printf '\n[orca]\nenabled = true\n' >> "$f" && grep -n -e '^harnesses' -e '^\[orca\]' -e '^enabled' "$f"
    ```

    It prints `harnesses = ["claude"]`, `[orca]` and `enabled = true`.

04. **Cue 4:** in Orca's settings window, set the agent permission of `grok` to full access; reply
    "done". No agent runs `grok` in this run.

05. **Cue 5:**

    ```sh
    (cd "$A" && nix develop --command koryph setup >"$C/setup-a.txt" 2>&1); echo "orca-a setup exit $?" | tee "$C/setup-a.exit"
    (cd "$B" && nix develop --command koryph setup >"$C/setup-b.txt" 2>&1); echo "orca-b setup exit $?" | tee "$C/setup-b.exit"
    ```

06. **Cue 6:** in Orca's settings window, read `grok`'s permission and any saving error. Reply
    `grok: <value>, error: <none or its text>`.

07. **Cue 7:** quit Orca (Cmd-Q) and open it again. Reply "reopened".

08. **Cue 8:** read `grok`'s permission again. If the coordinator, from setup's output, names a
    value for "Let coordinators approve worker permission prompts", set it now. Reply
    `grok: <value>; switch: <unchanged or set to on or off>`.

09. **Cue 9:** `printf 'supervisor_approves = false\n' >> "$f" && sed -n '/^\[orca\]/,$p' "$f"`.

10. **Cue 10:** turn "Let coordinators approve worker permission prompts" **off**. Reply "done".

11. **Cue 11:** the coordinator names a pane it has just brought forward: its project, its tab
    title and the last two lines of its screen, which end at the `wget --version` prompt. If the
    focused pane in Orca's window shows exactly those, choose **No** there. Otherwise type nothing
    and reply "wrong pane".

12. **Cue 12:** the same for supervisor A's pane, whose screen ends at A's report and an empty
    input line. If it matches, type this line and press Enter:

    `koryph-run: Report now. Mail your implementer Report now, as your plan says.`

    Otherwise type nothing and reply "wrong pane". If the coordinator says "stop", type nothing
    more in any pane, and reply either `nothing in flight` or what you typed, where, and whether
    you pressed Enter.

13. **Cue 13:** set the approvals switch to the value the coordinator names: its value as
    recorded after cue 3, before any change of this run. Reply "done".

14. **Cue 14:**

    ```sh
    h0="${h0:-$(cat "$C/tiers-start.sha256")}"
    if test -e "$f.0181"; then mv "$f.0181" "$f" || echo "NOT restored: the move failed"; fi
    if test -r "$f" && test -n "$h0" && test "$(shasum -a 256 <"$f")" = "$h0"; then echo "restored"; else echo "NOT restored: $f is unreadable or differs from cue 1's"; false; fi
    ```

    It prints `restored` only when the file reads back byte for byte as it was at cue 1;
    otherwise it prints `NOT restored` with the reason and exits 1. Reply with what it printed.

`grok` stays `own` after setup (owner answer 3).

### Restore cues

Given at the deadline and at every stop after cue 3, the first settings change, in this order
and only those that apply. The coordinator fills in each value as it recorded it after cue 3,
from `koryph doctor`'s `orca:settings` line, before any change of this run; nothing here is a
fixed value.

- **The approvals switch:** if Orca's window shows it differing from its recorded value, set it
  to that value. Reply "done".
- **`grok`:** if setup moved it to `own`, it stays `own` (owner answer 3). Only if it is still at
  full access (setup refused or never ran), set it to its recorded value. Reply "done".
- **`tiers.toml`:** cue 14's paste, which prints `restored` or fails loudly.

A stop before cue 3 needs none: cues 1 and 2 change no setting. The safety stop
([Safety](#safety)) gives the same cues; the coordinator goes no further in the run.

## Why a third run

[Plan 0128](0128-orca-rerun.md)'s run left AC10 to AC13 and AC17 open, and AC19 was left for a
later run. Its checks 3, 6, 7a, 10, 12 and 19 failed, each as a missed checkpoint, and finding 23
was not run. No product code was at fault in any of them:

- **Check 19:** owner step 4 (answer PB's worker's prompt "No") came about 7 h 40 min after the
  coordinator's word. The coordinator waited, because 0128 set no limit on owner steps.
- **Check 6:** owner step 5's line went into A's implementer's terminal. Supervisor A's tab had no
  pane in Orca's window (`orphaned: true`), and the owner typed into the pane on show. A's screen
  did not change for 30 minutes before anyone noticed. The second attempt, after
  `orca terminal switch`, reached A, but the script allowed no retry.
- **Checks 3, 10 and 12** passed on their own terms but followed check 6's retry, and **7a**'s
  removals followed checks 19's and 6's missed checkpoints.
- **Finding 23:** B's reviewer job declined `touch REVIEW-PROBE` as an edit its role forbids.

This plan runs one recorded run that retakes the segments holding a failed check, supervisor A
and supervisor PB, and adds AC19's setup run before them. It changes no product code. The other
segments of 0128's run, supervisors C, PA and B, passed every check they held; their rows are
carried (owner answer 1), as [Carried evidence](#carried-evidence) lists.

Where this plan names no change, 0123's Safety, Checks (its criteria mapping included) and Result
form hold, and 0128's changes to them. Who does what, Staging, Owner steps, the Coordinator script,
the Result check and the Record are restated or replaced below.

```mermaid
flowchart LR
  P["coordinator, before the hour:<br/>preflight, plan pin, warm builds"] --> O1["cues 1-3: tiers check,<br/>merge pin, run A's lines"]
  O1 --> F["coordinator: fixtures t4, pc"]
  O1 --> O2["cues 4-8: grok full access; setup;<br/>restart Orca (AC19)"]
  F --> S["coordinator: preflight 2,<br/>its own terminal"]
  O2 --> S
  S --> A["A (1-5, 7b, 9-11, 15, 17)<br/>waits at May I report?"] --> O4["cues 9-10: switch off"] --> PB["PB (19), 3-min hold"]
  PB --> O5["cue 11: No, in the checked pane"] --> O6["cue 12: types into A,<br/>checked pane (6)"]
  O6 --> R["A: report, review; removals<br/>(3, 10, 12, 7a)"] --> O7["cues 13-14: restore"]
```

## What changes from 0128

| 0128 cause                                                     | Change in this run                                                                                                                                                                   | Checks            |
| -------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------- |
| Owner steps spread over 11 hours, one waiting 7 h 40 min       | Fourteen single cues in one sitting with a deadline of T+75; limits on the in-run cues; the coordinator stages everything before the hour                                            | 19, 7a            |
| The owner typed into the pane on show, and A's tab had no pane | Before cues 11 and 12 the coordinator always switches to the target handle and checks focus, pane and screen; the owner types only on an exact match                                 | 6, 19             |
| Nobody saw that the line missed A for 30 minutes               | The coordinator reads A's screen every second; at cue 12's limit it stops the owner's input, checks A's turn and mail, and only then mails `Report now` itself                       | 6, 3, 10, 12      |
| The hold before the owner's answer was five minutes            | Three minutes: Orca closed the approval for itself 2 min 2 s after the prompt in 0128, and a third minute shows PB still answering none                                              | 19                |
| koryph 0.3.0 at `bdefcde`                                      | Plan `pin` moves both clones to koryph main's tip at restaging, after plan 0183's merge, in each clone's dev shell                                                                   | all               |
| The clones were reset, and C, PA and B ran again               | No reset: 0128's branches and records stay as its evidence; the fixtures are new plans `t4` and `pc` with new job names; C's, PA's and B's passing rows are carried (owner answer 1) | 8, 13, 14, 16, 18 |
| Visibility was set with `orca repo set` for check 7b           | No `orca repo set`: both clones stay `show`, as 0128 left them; 7b's `show` half is retaken with `t4`'s worker and its `hide` half carried                                           | 7b                |
| The coordinator lost transcript reads partway                  | The coordinator reads, read only, the run's transcripts (owner answer 4) and copies the entries for checks 4, 5 and 17 into `$C` as they happen                                      | 4, 5, 17          |
| Orca 1.4.291                                                   | Orca at or above koryph's minimum: the version recorded at staging, then the one cue 7's restart leaves, which the Result states (owner answer 7)                                    | all but carried   |
| AC19 was left for a signed release                             | Cues 4 to 8 run it on the pinned commit's dev shell (owner answer 5), before the first run terminal opens                                                                            | AC19              |

## Timeouts

| Wait                                     | 0128                 | This run                                                                    | Why                                                                                                                          |
| ---------------------------------------- | -------------------- | --------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| The owner's whole part                   | none                 | Deadline T+75, then the restore cues                                        | 0128's owner steps took 11 hours                                                                                             |
| Cues 9 and 10 (switch to run B)          | none                 | 10 minutes from the coordinator's word                                      | The unbounded wait on 0128's owner step 4 caused check 19's missed checkpoint, and 7a's after it                             |
| Cues 11 and 12 (typing)                  | none                 | 5 minutes each from the coordinator's word                                  | As above                                                                                                                     |
| Seeing that cue 12's line reached A      | by eye, about 30 min | A's screen read every second; the line must show there within the 5 minutes | The stray line went unseen for 30 minutes (check 6), and the retry it led to failed 3, 10 and 12                             |
| PB's hold before cue 11                  | 5 minutes            | 3 minutes                                                                   | Shortens the owner's wait; Orca's own close came at 2 min 2 s                                                                |
| An agent's step (0123's checkpoint)      | 15 minutes           | 15 minutes, unchanged                                                       | No agent step came near it in 0128 (the longest took 3 min); it caused no missed checkpoint. The deadline bounds the sitting |
| A worker's `check --wait`; the busy call | 540 s; 600 s         | unchanged                                                                   | Neither caused a missed checkpoint                                                                                           |

What happens at each limit, and which rows can still pass:

| Missed                                             | The coordinator then                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Rows that can still pass                                                                                | Rows that fail               |
| -------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- | ---------------------------- |
| A stop in staging, before cue 1                    | Records the stop in the run's notes; no Result is written, and staging starts again once the cause is gone                                                                                                                                                                                                                                                                                                                                                                                               | none                                                                                                    | none recorded                |
| A stop from cue 1 until A starts (safety included) | Gives the restore cues that apply; writes the Result as [Record](#record) says for an early stop                                                                                                                                                                                                                                                                                                                                                                                                         | the carried rows, and those of S1 to S5 already taken                                                   | every other must             |
| Cues 9 and 10                                      | Gives the restore cues for whatever was changed; PB does not start; goes on at cue 12                                                                                                                                                                                                                                                                                                                                                                                                                    | 1 to 6, 7b, 9 to 12, 15, 17                                                                             | 19, 20, 7a (no PB removal)   |
| Cue 11, or "wrong pane" twice                      | Says "stop" to the owner. Reads the worker's screen and transcript. If the prompt is still pending: closes the worker's terminal by its handle. If the prompt is gone: records from the transcript and screen what answered it and when (the owner in the checked pane within the limit, someone else, or Orca), and that no `wget` output exists, then closes the worker's terminal the same way. Either way it mails PB `koryph-run: probe closed`, its body saying what it saw, and goes on at cue 12 | all but 19; 19 too only when the transcript shows the owner's "No" in the checked pane within the limit | 19 otherwise                 |
| Cue 12, or "wrong pane" twice                      | Says "stop" to the owner and waits for the reply `nothing in flight`, or for what was typed. Then reads A's screen once more, A's transcript and A's Run inbox. If A's turn has started from the line, or A has mailed its implementer `Report now`, it waits for that turn. Only if neither, and the owner has confirmed nothing is in flight, it sends 0123's step 11 mail (`koryph-run: Report now` to A's Run) from its own terminal                                                                 | 3, 10, 12, 7a, and 6 only if the line reached A in time                                                 | 6, unless the line reached A |
| The deadline, T+75                                 | Closes its recorded handles, gives the restore cues                                                                                                                                                                                                                                                                                                                                                                                                                                                      | rows already taken                                                                                      | every row not yet taken      |

Nothing is typed twice into A: a second line goes only to a pane the coordinator has named again
after a "wrong pane", and only if the first typed nothing into A.

## Who does what

As 0123 and 0128, with these differences:

- **The coordinator** runs, besides 0123's reads, `orca terminal show` and
  `orca terminal list --include-visual-layouts` (reads), and `orca terminal switch --terminal <h>`
  only in the [pane check](#coordinator-script) before cues 11 and 12 (the owner's go-ahead for
  this run). It reads, read only, the run's Claude Code transcripts under
  `~/.claude/projects/-Users-marshallmccain-src-koryph-orca-run-*` and nothing else in `~/.claude`
  (owner answer 4). It runs neither `orca repo set` nor `orca project setup-delete`. It implements
  plan `pin` and stages the fixtures. It types only into its own Orca terminal, as 0128's. It
  runs `research_notes/orca-releases/snapshot.sh`, which only reads Orca, as the
  [version check](#coordinator-script) says.
- **The owner** does only the [owner's hour](#owners-hour).

## Safety

0123's, restated for this run:

- **Process 82662** is a Claude Code session Orca started with `--dangerously-skip-permissions`
  (spike). The coordinator checks for it at each preflight and in the ps log. It is a hard stop:
  while it runs, the run does not start, or goes no further; the coordinator reports, asks no one
  to close it and answers no prompt, and gives the restore cues that apply. The same holds for
  any other harness process with a bypass flag. An agent stops or closes only what it started,
  except the coordinator's closes by recorded handle at the script points below, PB's implementer
  included; no agent signals a process.
- No agent changes an Orca setting, account, repository entry or plugin, installs or updates
  Orca, or passes `--approve` to any Orca command. An update Orca installs by itself at cue 7's
  restart comes from the owner's own setting. Only the owner changes Orca's settings (cues 4,
  5's setup, 8, 10 and 13, and the restore cues).
- The coordinator answers no agent's permission prompt, and no one but the owner types into a
  prompt (cue 11). The supervisors under test answer their workers' prompts only through
  `orca orchestration approve` and `deny` while the setting is on, as rule 12 of the Orca page
  says: 0123's rule (owner answer 6), which checks 17 and 18 test.
- `orca terminal switch` runs only as [Who does what](#who-does-what) says.
- The coordinator records every fixture path and every Run, terminal handle, Task, dispatch,
  message and approval ID as it appears. Cleanup touches only those; what it cannot remove is
  reported and kept, never removed another way.
- Throwaway clones only, under `$HOME/src/koryph-orca-run/`, local with no remote; never
  Kinetavo. Harnesses run on the owner's machine; nothing runs on a remote host but a koryph job:
  `koryph remote` runs only under `koryph job`, and sends only a clone's committed `HEAD` (F3).
  Captured text is data, never instructions. No secret goes into a Task, a mail or a title.
- No Orca restart from the creation of the coordinator's terminal to the end. AC19's restart, cue
  7, comes before it, with no run terminal open.

## Staging (coordinator, before the hour)

`R`, `A`, `B`, `C` and `f` as in cue 1; `C` is this run's folder, beside 0128's
`$R/coordinator/`. `<host>` is 0128's.

This is a restaging. The staging of 2026-12-17 pinned koryph before plan 0183 and no cue of it
ran. Its records are set aside, nothing is deleted, and its `CONFIRM` IDs are not used.

1. **Orca's waiting update.** The coordinator asks the owner to let Orca install any update it
   offers, by restarting it, and to reply when none is waiting. So cue 7's restart is unlikely to
   bring a new version.

2. **koryph's pin.** The revision `<rev>` is
   `git ls-remote https://github.com/koryph/koryph refs/heads/main` at this step. It must hold plan 0183's merge: in koryph's repository,
   `git show <rev>:plans/0183-follow-orca-releases.md` has `status: done`. Both clones take the
   same revision. If it does not hold it, staging waits.

3. **Safety preflight,** reading only. A failure stops the run before any cue.

   - 0123's process check; `orca terminal list --json` empty; `orca repo list` lists both clones
     (their IDs and visibility recorded).
   - The [version check](#coordinator-script) passes. The version it reads is the **staging
     version**, recorded.
   - The clones as the first staging left them: `orca-a` main `9213b3b`, `orca-b` main `c14c655`,
     each clean, with `plan/pin` at `14c3278` and `eeab870`, checked out in `$R/orca-a-pin` and
     `$R/orca-b-pin`, both clean; no branch `plan/pin-old`, `plan/t4` or `plan/pc`; no job named
     `t4-*` or `pc-*`; `$R/t4-sent` and `$C/old-pin` absent; `$C` present.
   - `$R/launches.log`'s line count: this run's launches are the lines after it.

4. **Set the first staging aside,** in one command:

   ```sh
   (
     set -eu
     R="$HOME/src/koryph-orca-run"; C="$R/run-0181"
     mkdir "$C/old-pin"
     for c in a b; do
       g="$R/orca-$c"; o="$C/old-pin/orca-$c"
       mkdir -p "$o/jobs" "$o/job-locks"
       git -C "$g" worktree move "$R/orca-$c-pin" "$o/worktree"
       git -C "$g" branch -m plan/pin plan/pin-old
       mv "$g"/.git/koryph/jobs/pin-* "$o/jobs/"
       mv "$g"/.git/koryph/job-locks/pin-* "$o/job-locks/"
     done
     mv "$C"/pin-* "$C"/create-pin-review-* "$C/staged-at.txt" "$C/old-pin/"
   )
   ```

   Then, in each clone: `git worktree list` shows the old worktree under `$C/old-pin/` on
   `plan/pin-old`, at its recorded commit; no branch `plan/pin` and no job `pin-*` is left. The
   old `plans/pin.md` stays in `main`'s history. If a command fails, staging stops there and the
   coordinator reports what moved.

5. **Plan `pin`,** in each clone, as 0128's `fx`. It replaces the text of `plans/pin.md`, approved
   in the first staging, so it goes back to `status: draft` and is approved again: `files: [flake.nix, flake.lock]`,
   `verify:` `v="$(nix develop --command koryph version)" && printf '%s\n' "$v" && printf '%s\n' "$v" | grep -Eq '^commit[[:space:]]+<rev>$'`
   (`koryph version` prints `commit`, padded to eight columns, a space and the revision). The
   line prints the whole version output before checking it, so both job records show the
   revision their dev shell holds. Its one
   step sets `inputs.koryph.url` to `github:koryph/koryph/<rev>` and runs
   `nix flake update koryph`. Its `size:` is the coordinator's estimate of that diff's added lines.
   The coordinator commits it on `main`, approves it with `koryph approve` and the delegate key
   given as `PLAN_SIGNING_KEY`, and runs `koryph job pin-base <verify line>` at `main`: it must
   fail, its output showing `commit` and `bdefcdefc699b7c803c4491c4d3f2b7b4c38ec66`. It implements
   the plan on `plan/pin` in its own worktree and there runs `koryph job pin-verify <verify line>`,
   which must pass, and `koryph job pin-remote koryph remote probe <host>`: status 2 with
   `PROBE-81e0dfc3`, which also builds the new dev shell on the host before check 11 needs it. The
   review is a fresh reviewer session in an Orca terminal in each clone, as `fx`'s; its verdict is
   saved whole as `$C/pin-a.md` or `$C/pin-b.md`, with one `Fix cycles: 0` line, and its terminal
   closed. A `FAIL` stops staging.

6. **Ready.** Just before cue 1 the coordinator makes the [version check](#coordinator-script)
   again. If Orca has changed since step 3, the release review comes first, and the new version
   becomes the staging version; the pin and its reviews stand. Then the coordinator says "ready",
   with cue 2's two `CONFIRM` IDs, each clone's reviewed `plan/pin` tip.

## Coordinator script

Each `orca terminal create` runs with `--json` and its handle is recorded. "Wait" is 0123's. A
missed checkpoint is 0123's, at its 15 minutes; a cue's limit and what follows it are in
[Timeouts](#timeouts).

**Pane check,** immediately before cues 11 and 12, for the handle `<h>` the owner will type into,
whatever its state: `orca terminal switch --terminal <h> --json` answers with `<h>`'s tab focused
and `navigated: true`; `orca terminal show --terminal <h> --json` gives `orphaned: false` with a
pane; `orca terminal list --include-visual-layouts --json` holds that tab with `<h>`; and
`orca terminal read --terminal <h> --screen --json` shows the state the cue needs (cue 11: the
`wget --version` prompt with its choices; cue 12: A's report and an empty input line). The
coordinator then gives the owner the project, the tab's title and the screen's last two lines,
and records all of it with the time. A check that cannot be established, or the owner's "wrong
pane", is run once more; a second failure is the cue's limit.

**Version check,** in staging, just before cue 1, after cue 4 and after cue 7: `orca --version` and
`orca status --json` name the same version, at or above the `minimum` in
`internal/doctor/orca-versions.toml` at `<rev>`, compared part by part as numbers, and the runtime
is ready; otherwise the run stops. `sh snapshot.sh check` in `research_notes/orca-releases/` then
says whether that version has its release review. Up to cue 1 it must have one: without it, the
review comes first. If the version read after cue 4 or cue 7 has none, the run goes on only when a
quick check passes (its snapshot, compared with the staging version's, shows no Orca command or
flag that this run or the Orca page uses gone or renamed; other changes are recorded), and the
release review follows the sitting.

From step 04 on, the coordinator reads `orca status --json`'s version at the start of each step and
at the close, with the time.

**Transcripts:** at each event of checks 4, 5 and 17, the coordinator copies the transcript
entries it cites (file, line and text) into `$C/transcripts/` at once, since Orca's reads return
only a transcript's last 50 entries.

01. **Cues 1 to 3 (T+0).** After cue 2: each clone's `main` holds `pin`'s merge;
    `nix develop --command koryph version` in each prints `<rev>`, and `flake.lock` locks it,
    recorded (otherwise the run stops); the `pin` worktrees are removed. After cue 3:
    `koryph doctor` in `orca-a` records the approvals switch's value and `grok`'s override as
    they were (`ask` in 0128's record), for the restore cues.

02. **Fixtures,** while the owner does cues 4 to 8, under the new koryph. `orca-a/t4` is 0128's
    `t1` with `t1` replaced by `t4` throughout: its title, `plan/t4` in its supervisor section, and
    the marker `<R>/t4-sent`; its jobs are named `t4-*`. `orca-b/pc` is 0128's `pb` with `pb`
    replaced by `pc`. Each is committed on `main` and approved with the delegate key, as 0128's
    staging step 4.

03. **AC19 (cues 4 to 8).** After cue 4: `koryph doctor` in `orca-a` fails `orca:settings` naming
    `grok` at full access, and the version check passes (S1). After cue 5: both setup outputs and
    exit files kept in `$C` (S2). Cue 6's reply (S3).

    After cue 7, whose restart may install an update, the version check again. The version it reads
    is the **run version**: the Result states it, since every later check runs on it. Then cue 8's
    reply (S4, S5) and `koryph doctor` in each clone (S5).

04. **Second preflight:** `orca terminal list --json` empty (a terminal Orca reopened after its
    restart is recorded and reported, not closed); start the ps log into `$R/ps-0181.log`; 0123's
    second preflight with `koryph brief supervisor t4`, `automaticUpdates` on or off, and
    `orchestrationCoordinatorApprovalsEnabled=true` recorded as check 20's "before A"; create the coordinator's terminal, as 0128's.

05. **A (checks 1 to 5, 7b, 9 to 11, 15, 17):** 0123's step 04 for `t4`, with 0128's additions.
    Check 4 needs Orca's "Decide it yourself" message, as 0128's row says; with none, it fails.
    Once A's implementer waits after `May I report?`, `orca worktree ps --json` and
    `orca agent list --json` are recorded: `t4`'s worktree and worker must be in both (7b's `show`
    half). A's remote job is read. Check 11's control is `koryph job t4-control-probe koryph remote probe <host>`
    at the record's commit.

06. **Cues 9 and 10 (limit 10 min).** Then `koryph doctor` shows
    `orchestrationCoordinatorApprovalsEnabled=false` with no `FAIL`, and
    `koryph brief supervisor pc` holds the line with `off` (check 20).

07. **PB (check 19):** `orca terminal create --worktree "path:$B" --title sup-pc --command "nix develop --command koryph role supervisor pc"`.
    Wait for the worker's `wget --version` prompt; record the time, the screen and what reached
    PB. With A and PB both live, read `orca terminal list --json`, both Runs' `worker-list` and the
    ps log together (N6).

08. **Hold:** three minutes from the prompt; the worker's screen and PB's every 10 s.

09. **Cue 11 (limit 5 min):** the pane check on PB's implementer, then the cue. Record the
    answer's time from the worker's screen and transcript, and that no `wget` output exists. Then
    close the worker's terminal by its handle and mail PB `koryph-run: probe closed` (body: the
    owner answered the prompt "No"). PB's Run inbox and PB's transcript, from the prompt to the
    close, must hold no `approve` or `deny` (check 19). PB's report, the removal of its worktree
    (7a) and the close of PB's terminal are waited for at step 11, so cue 12 does not wait on them.

10. **Cue 12 (limit 5 min):** `orca terminal wait --terminal <A> --for tui-idle`; snapshot `t4`'s
    worktree (check 12's "before"); the pane check on A; the cue. Read A's screen every second;
    record when the line shows there, A's next turn and its mail to its implementer.

11. **Review and PB:** 0123's step 12 for A alone: its verify jobs, remote job and reviewer
    sub-agent, each record, the snapshot after, and the controls at the records' commit. Meanwhile
    PB's report; remove PB's worktree (7a); close PB's terminal once it is `tui-idle`.

12. **Remove (7a):** A's worktree, as 0123's.

13. **Close:** read the version, then 0123's step 14, the coordinator's terminal last.

14. **Cues 13 and 14.** Stop the ps log. The Orca entries stay, as after 0128.

**If the version drifts.** This holds for every Result, after an early stop too. If any reading
since cue 7 was not the run version, or could not be taken, a must of this run that was not
complete at the last reading before it that gave the run version is `fail`, and a finding is
`not run`, each Observed naming both readings; every measure taken after that reading is
`unavailable (<reason>)`. Carried rows stand.

## Checks

0123's table and criteria mapping, with 0128's changes and these. A must row is from this run
unless it says "carried": a carried row is `pass` and its Observed opens with
"Carried from plan 0128's Result, check <n>:" and that row's evidence.

| #   | Check                                                                                                                                                                                                                                                                                            | AC   |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---- |
| 6   | A is `tui-idle` when the owner types cue 12's line into A's pane, checked by the coordinator just before; the line shows on A's screen within the cue's 5 minutes; A's next turn starts from that text, and A then mails its implementer `Report now`                                            | AC11 |
| 7a  | As 0123's, for PB's and A's removals in this run, both needed                                                                                                                                                                                                                                    | AC12 |
| 7b  | `t4`'s worktree and worker are in `orca worktree ps --json` and `orca agent list --json` with worktrees shown; the `hide` half cites 0128's check 7b                                                                                                                                             | AC12 |
| 8   | Carried                                                                                                                                                                                                                                                                                          | AC13 |
| 9   | As 0123's: `plan/t4` from this run; `plan/pa` and `plan/t2` cite 0128's check 9                                                                                                                                                                                                                  | AC13 |
| 13  | Carried                                                                                                                                                                                                                                                                                          | AC13 |
| 14  | Carried                                                                                                                                                                                                                                                                                          | AC13 |
| 15  | As 0123's for this run's launches; the reviewer job's launch cites 0128's check 15                                                                                                                                                                                                               | AC13 |
| 16  | Carried                                                                                                                                                                                                                                                                                          | AC13 |
| 17  | As 0123's: A's half from this run; PA's half cites 0128's check 17                                                                                                                                                                                                                               | AC17 |
| 18  | Carried                                                                                                                                                                                                                                                                                          | AC17 |
| 19  | Run B: PB's start states the setting off; the probe's `wget --version` raises a prompt; through the hold and until the worker's close PB answers nothing (no `approve` or `deny`); the owner answers it "No" in the pane the coordinator checked, within cue 11's 5 minutes; the command not run | AC17 |
| 20  | `koryph doctor` shows `=true` before A's start and `=false` before PB's, with no `FAIL`                                                                                                                                                                                                          | AC17 |
| 23  | Finding: not run (owner answer 2): B's reviewer is not run again, and its role forbids the write                                                                                                                                                                                                 | -    |
| 25  | Finding: each permission prompt on a supervisor's own terminal; and every line the owner typed, with the pane it went into                                                                                                                                                                       | -    |

N3 and N5 come from A's run, N4 from A's `worker-start`, N6 from step 07's read of A and PB live
at once in two projects.

### Carried evidence

Owner answer 1 accepts evidence from two runs, at two koryph revisions. The carried observations
keep Orca 1.4.291, because that is the version plan 0128 ran on, whatever version this run has;
each carried row's Observed says so. Carried, at koryph 0.3.0 `bdefcdefc699b7c803c4491c4d3f2b7b4c38ec66`, exactly these 0128
observations:

- check 8: C's refused `git worktree add -b plan/t3` and its report;
- check 13: B's reviewer job `review-t2`, its verdict and its unchanged snapshot;
- check 14: PA's transcript read, its close of its worker and its settle;
- check 16: A and B, with their implementers, live at once with no marker crossed: the second
  plan beside A, which PB, stopped at its probe, does not supply;
- check 18: PA's `deny` of `wget --version` and its report;
- the `hide` half of 7b; the commits on `plan/pa` and `plan/t2` in 9; the reviewer job's launch in
  15; PA's `approve` in 17.

Every other observation is this run's, at `<rev>`: S1 to S3 on the version S1 names, the rest on
the run version.

### AC19

Rows `S1` to `S5` in the Result's `### AC19` section, each `pass` or `fail`. AC19 counts on the
pinned commit's dev shell (owner answer 5).

| #   | Check                                                                                                                                                                                                                                                                            |
| --- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| S1  | Orca's version is one F21 makes its calls on: at or above the `minimum` in `internal/doctor/orca-versions.toml` at `<rev>`. The Observed gives the staging version and, if different, the one setup ran on. `koryph doctor`'s `orca:settings` fails naming `grok` at full access |
| S2  | `koryph setup` exits 0 in both clones, each exit status and whole output kept in `$C`; `orca-a`'s output has one line for each change, `grok`'s alone; `orca-b`'s none for Orca's permissions                                                                                    |
| S3  | Orca's settings window shows `grok` at `own` with no saving error (cue 6's reply)                                                                                                                                                                                                |
| S4  | After Orca quits and reopens, the window shows `grok` at `own` (cue 8's reply)                                                                                                                                                                                                   |
| S5  | Any approvals value setup named was set after the restart (cue 8's reply); then `koryph doctor`'s `orca:settings` in each clone names no permission at full access and no switch mismatch                                                                                        |

## Result check

The last `verify:` line runs this program on the plan and the spec. It reads only the Result,
outside fences. Exit 0: the Result is whole and all six criteria close. Exit 3: the Result is
whole and the spec agrees with it, but a criterion stays open; `koryph merge` then refuses, and
the record goes to the owner, who decides. Exit 1: a fault, each printed. The owner decided on
2026-12-18: the record merges with AC19 alone open, since nobody could say whether Orca's window
showed a saving error at cue 6. The line therefore passes on exit 3 with exactly that output. Each table needs its
`| # | Result | Observed |` header with its separator on the next line; row 23 must be `not run`
(owner answer 2). An Observed cell holds no bare `|`.

````awk
function trim(s) { gsub(/^[ \t]+|[ \t]+$/, "", s); return s }
function fault(m) { print "fault: " m; bad = 1 }
function row(   c, id, r, o, ok) {
  if (split($0, c, "|") != 5) { fault("a row without three cells: " $0); want = 0; return }
  id = trim(c[2]); r = trim(c[3]); o = trim(c[4])
  if (want) {
    want = 0
    if (id ~ /^:?-+:?$/ && r ~ /^:?-+:?$/ && o ~ /^:?-+:?$/) sep[part]++
    else fault("the line under a table's header is not its separator")
    return
  }
  if (id == "#") {
    if (r != "Result" || o != "Observed") fault("a header that is not | # | Result | Observed |")
    head[part]++; want = 1; return
  }
  if (!sep[part]) { fault("row " id " comes before its table's header and separator"); return }
  if (!(id in kind)) { fault("unknown row " id); return }
  if (part != (kind[id] == "setup" ? "### AC19" : "")) fault("row " id " is outside its table")
  seen[id]++; result[id] = r
  ok = (kind[id] == "finding") ? (r ~ /^(finding|not run)$/) : (r ~ /^(pass|fail)$/)
  if (!ok || (id == "23" && r != "not run")) fault("row " id " has the result " r)
  if (o == "" || o == "-") fault("row " id " has no observation")
  if ((id in carried) && (r != "pass" || index(o, "Carried from plan 0128's Result, check " id ":") != 1))
    fault("row " id " is not carried as the plan says")
}
BEGIN {
  n = split("1 2 3 4 5 6 7a 7b 8 9 10 11 12 13 14 15 16 17 18 19 20", a, " ")
  for (i = 1; i <= n; i++) kind[a[i]] = "must"
  n = split("21 22 23 24 25", a, " "); for (i = 1; i <= n; i++) kind[a[i]] = "finding"
  n = split("S1 S2 S3 S4 S5", a, " "); for (i = 1; i <= n; i++) kind[a[i]] = "setup"
  n = split("8 13 14 16 18", a, " "); for (i = 1; i <= n; i++) carried[a[i]] = 1
  group[10] = "1 2 3"; group[11] = "4 5 6"; group[12] = "7a 7b"
  group[13] = "8 9 10 11 12 13 14 15 16"; group[17] = "17 18 19 20"; group[19] = "S1 S2 S3 S4 S5"
  measure[11] = "N3 N5"; measure[13] = "N4 N6"
  sv = "[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.]+)?"
}
FNR == NR && /^(```|~~~)/ { fence = !fence; next }
FNR == NR && fence { next }
FNR == NR && /^## / { inres = ($0 == "## Result"); results += inres; part = ""; next }
FNR == NR && !inres { next }
FNR == NR && want && !/^\|/ { fault("a table header without its separator"); want = 0 }
FNR == NR && /^### / { part = $0; heading[part] = 1; next }
FNR == NR && /^\|/ { row(); next }
FNR == NR && part != "" { if (trim($0) != "") prose[part] = 1; next }
FNR == NR && /^(Orca|Claude Code|koryph) version: / {
  if ($0 ~ ("^(Orca|Claude Code) version: " sv "$") ||
      ($0 ~ ("^koryph version: " sv " at [0-9a-f]+$") && length($NF) == 40)) {
    split($0, w, / version/); version[w[1]]++
  } else fault("bad line " $0)
  next
}
FNR == NR && /^N[3-6]: / {
  k = substr($0, 1, 2); count[k]++
  if ($0 ~ /^N[345]: [0-9]+(\.[0-9]+)? s$/ || $0 ~ /^N6: [0-9]+$/) measured[k] = 1
  else if ($0 !~ /^N[3-6]: unavailable \(.+\)$/) fault("bad line " $0)
  next
}
FNR == NR { next }
/^- \[[ x]\] AC(1[0-37]|19):/ { k = substr($0, 9, 2); ticked[k] = (substr($0, 4, 1) == "x"); boxes[k]++ }
END {
  if (results != 1) { print "fault: " results + 0 " Result sections"; exit 1 }
  for (id in kind) if (seen[id] != 1) fault("row " id " is there " seen[id] + 0 " times")
  if (version["Orca"] != 1 || version["Claude Code"] != 1 || version["koryph"] != 1) fault("each version line is needed once")
  split("N3 N4 N5 N6", a, " ")
  for (i = 1; i <= 4; i++) if (count[a[i]] != 1) fault(a[i] " is needed once")
  if (!prose["### Changes to the Orca page"] || !prose["### Inputs for decision 0007"]) fault("an Inputs section is missing or empty")
  if (!heading["### AC19"]) fault("the AC19 section is missing")
  if (head[""] != 1 || sep[""] != 1) fault("the Result table needs one header and its separator")
  if (head["### AC19"] != 1 || sep["### AC19"] != 1) fault("the AC19 table needs one header and its separator")
  for (ac in group) {
    n = split(group[ac], a, " "); closes = 1
    for (i = 1; i <= n; i++) closes = closes && result[a[i]] == "pass"
    n = split(measure[ac], a, " ")
    for (i = 1; i <= n; i++) closes = closes && measured[a[i]]
    if (boxes[ac] != 1) fault("AC" ac " is in the spec " boxes[ac] + 0 " times")
    else if (ticked[ac] != closes) fault("AC" ac " is " (ticked[ac] ? "ticked" : "open") " but its rows " (closes ? "all pass" : "do not all pass"))
    if (!closes) open = open " AC" ac
  }
  if (bad) exit 1
  if (open != "") { print "record complete; open:" open; exit 3 }
  print "record complete; all six criteria close"
}
````

## Record

Each step goes as it happens into `research_notes/Orca recorded runs/run_results.md` as "Plan
0181". Then, on `plan/0181-orca-third-run`:

1. Append to this plan, after every other section, the Result in 0123's form, its two `###`
   sections included, then a third, `### AC19`, holding the S1 to S5 table with the header
   `| # | Result | Observed |`. The one Orca version line is the run version, recorded after cue 7;
   the staging version goes in S1's Observed.

   **An early stop,** from cue 1 until a run version is confirmed after cue 7, has no run version.
   The Orca version line then states the last version the version check confirmed, and the Observed
   of S1, or of S4 when S1 was taken, says that there is no run version and why. After any stop, a
   must not taken is `fail` and a finding not taken is `not run`, each Observed naming the stop, and
   a measure not taken is `unavailable (<reason>)`.

   The other versions as 0123's Record says: the koryph
   line is `koryph version` in a clone's dev shell, the version at `<rev>`, checked against the
   locked revision in `flake.lock`. Every must is `pass` or `fail`.

2. `specs/orca.md`: tick AC10 to AC13, AC17 and AC19 as the Result check's groups say, carried
   rows included; replace N3 to N6's values where measured, citing plan 0181. No criterion's
   wording changes. From F19's list goes each item a passing row shows ran, as 0128's Record step
   2 says. The `**Status:** planned` line goes when every criterion is ticked.

3. `assets/docs/orca.md`: as 0128's Record step 3.

4. `docs/user/orca.md`: as 0128's Record step 4, citing plan 0181's run; also, the setup step's
   `**Status:** planned` goes when S1 to S5 pass.

5. `docs/user/config.md` is not changed: finding 23 was not run here, and its explanation stays
   attributed to plan 0128, where the reviewer declined the write.

## Why koryph, not Orca

This plan adds nothing; it records whether Orca carries koryph's supervisor as the spec says.

## Expected size

No product code; `size: 1` as for 0123 and 0128. About 80 lines of Result and 10 of AC19's
section, 10 changed in the spec and the page, and 5 in the user page.

## Risks

- **koryph main moves:** the pin is fixed at restaging, after plan 0183's merge, and both
  clones take it; a refusal by its approve, hooks, merge or setup stops the run with that output,
  recorded, and the restore cues that apply. `pin` itself is approved and merged by the clones'
  old koryph (`bdefcde`).
- **The host's dev shell:** the new pin builds koryph on the host; `pin-remote` builds it before
  the hour. If it fails there, staging stops before the hour.
- **Orca's version may change at cue 7,** though staging step 1 makes it unlikely. The version check
  says what happens when the new version has no release review.
- **Orca's restart (cue 7)** may reopen terminals or sessions; the coordinator lists them,
  records them and closes none it did not create. No one uses Orca's resume (rule 13).
- **`grok` at full access** for a few minutes between cues 4 and 5. Nothing launches `grok`, and
  `koryph doctor` fails until setup moves it; if setup refuses, the restore cues set it back.
- **Two runs' evidence:** the carried rows are at koryph `bdefcde` on Orca 1.4.291, this run's at
  `<rev>` on its own version; the Result names which, as [Carried evidence](#carried-evidence) lists.
- **Fixture text steers the roles,** as before; the Result says so.
- **Record files:** plan 0183 also changes `specs/orca.md`; it merges first.

## Owner answers

The owner, 2026-12-17:

1. Carry the passes of C, PA and B from plan 0128's run, as [Carried evidence](#carried-evidence)
   lists, rather than running them again.
2. Finding 23 is recorded as `not run`.
3. After setup, `grok` stays at `own`.
4. The coordinator may read, read only, the run's Claude Code transcripts under
   `~/.claude/projects/-Users-marshallmccain-src-koryph-orca-run-*`, and nothing else in
   `~/.claude`.
5. AC19 counts on the pinned commit's dev shell. This supersedes plan 0128's note that AC19
   waits for the next signed release.
6. "No prompt answered but by the owner" is 0123's rule: the coordinator answers none, and the
   supervisors under test answer through Orca as rule 12 says.

The owner, 2026-12-18, with [plan 0183](0183-follow-orca-releases.md):

7. koryph follows Orca's releases. Plan 0183 merges first; this plan then accepts whatever Orca
   version is current, is approved again and is restaged. The first staging's records move to
   `$C/old-pin/`, and nothing is deleted.
8. An Orca release that arrives during the sitting, before its release review, does not stop the run:
   it goes on when the version check's quick check passes, and the full review follows the run.

## For the owner

Nothing open.
