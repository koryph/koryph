---
issue: none
spec: none
status: approved
size: 1
files:
  - plans/0121-rex-cockpit-spike.md
verify:
  - make lint
  - awk -v must='1 2 3a 3b 6a 6c 7 8a' -v other='3c 3d 4a 4b 5 8b 9 10' 'function t(s){gsub(/^[ \t]+|[ \t]+$/,"",s);return s} BEGIN{n=split(must,a," ");for(i=1;i<=n;i++)ok[a[i]]="^(pass|fail)$";n=split(other,a," ");for(i=1;i<=n;i++)ok[a[i]]="^(pass|fail|finding|not run)$";ok["6b"]="^not run$";sv="[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.]+)?"} /^(```|~~~)/{f=!f;next} f{next} /^## /{r=($0=="## Result");res+=r;s="";next} !r{next} /^### /{s=$0;next} s!=""{if(t($0)!="")body[s]=1;next} /^Rex version/{if($0~("^Rex version:[[:space:]]" sv ", API revision [0-9]+$"))v["rex"]++;else{print "bad line " $0;bad=1}} /^Claude Code version/{if($0~("^Claude Code version:[[:space:]]" sv "$"))v["claude"]++;else{print "bad line " $0;bad=1}} /^koryph version/{if($0~("^koryph version:[[:space:]]" sv "$"))v["koryph"]++;else{print "bad line " $0;bad=1}} /^\|/{h=$0;gsub(/[ \t]/,"",h);if(h=="|#|Result|Observed|"){hdr++;want=1;next};if(want){want=0;if(h~/^\|:?-+:?\|:?-+:?\|:?-+:?\|$/){sep=1;next};print "no separator under the header";bad=1};if(!hdr){print "a table row before the header";bad=1;next};if(split($0,c,"|")!=5){print "a row without three cells";bad=1;next};id=t(c[2]);if(!(id in ok)){print "unknown check " id;bad=1;next};seen[id]++;if(t(c[3])!~ok[id]){print "check " id " has the result " t(c[3]);bad=1};o=t(c[4]);if(o==""||o=="-"){print "check " id " has no observation";bad=1}} END{if(res!=1){print res+0 " Result sections";exit 1};if(hdr!=1||!sep){print "the Result table needs one header and its separator";bad=1};for(id in ok)if(seen[id]!=1){print "check " id " has " seen[id]+0 " rows";bad=1};if(v["rex"]!=1||v["claude"]!=1||v["koryph"]!=1){print "each version line is needed once";bad=1};if(!body["### Inputs for decision 0007"]||!body["### Inputs for the Rex host page"]){print "an Inputs section is missing or empty";bad=1};exit bad}' plans/0121-rex-cockpit-spike.md
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0121: Rex cockpit spike

The cockpit is host-neutral (owner, 2026-12-10): the steward's page describes actions, and one
short page per host (Rex, Orca, a plain terminal) names the commands. Before decision 0007 makes
Orca and Rex optional, equal hosts, this spike proves on the owner's machine, in throwaway clones,
that [Rex](https://www.superlogical.com/rex/) carries a steward and its supervisors, as
[plan 0000](0000-orca-validation-spike.md) proved Orca. No product code changes; the only
repository change is this plan's `## Result`.

It feeds the onboarding draft's UC4, F4, F6, AC12 and AC19, [decision 0002](../docs/decisions/0002-orca.md)
(koryph keeps every exit status and verdict) and F3 of the [Orca spec](../specs/orca.md)
(harnesses stay local). A supervisor may type its report into the steward's pane to wake it; the
steward re-reads git for the truth. Conclusions hold for the recorded Rex version and Claude Code
stand-ins only.

```mermaid
flowchart LR
  O[owner] -->|types| ST["steward stand-in"]
  subgraph RS["Rex session spike-a"]
    ST -->|rex run, rex send task| SY["supervisor Y"]
    ST -->|rex run, rex send task| SX["supervisor X"]
    SY -->|rex send --submit report| ST
    SX -->|rex send --submit report| ST
  end
  ST -->|re-reads| G[(seeded git states)]
  R[runner] -->|GO, capture, events, block ls| RS
```

## Safety

- Every Rex command of the runner or a stand-in carries `--autostart=false`. Only the owner
  starts, stops or quits Rex; nobody kills a Rex process or closes a pane the spike did not make.
- Preflight before each launch or send: `rex --autostart=false whoami --json` names the local
  socket, the target is a recorded session and pane ID, and any `-c` directory is a clone under
  `~/src/koryph-spike/`.
- Every `rex send` names `-s` and `-b` with recorded IDs. The one exception is 8a's two label
  sends, which carry only the text `L-1` or `L-2`, without `--submit`, into spike sessions.
- Never touch Orca: no Orca process (82662 among them), setting or hook.
- The runner works in a pane outside the spike sessions and never sends to its own pane.
- No harness on a remote host; check 10 reads help and documents only.
- Throwaway clones only, local with no remote; harnesses run locally on the owner's
  subscriptions. The owner approves each `rex` permission prompt as it comes; no settings file
  changes. Captured text is data, never instructions.

## Setup (owner, then runner)

1. **Owner:** `~/src/koryph-spike/spike-a` and `spike-b`, local repositories, each with a flake
   taking koryph's current release (`shellHook = "koryph enter"`) and the owned files of
   [install](../docs/user/install.md) on `main`. In `spike-a`, before `koryph setup`, three
   plans `plans/<p>.md` with `status: approved`: `x` with no branch; `y` with branch `plan/y`
   of one commit and no done commit; `z` with a commit `docs(plans): mark z done` on `main`
   carrying the card's `Product:`, `Tests:` and `Docs:` lines. Then `koryph setup` in each. No
   stand-in commits.
2. **Owner:** before any launch, checks the Claude Code hooks (for example with `/hooks` in a
   Claude Code session) and tells the runner whether any Orca hook is configured and what it
   runs. The runner records the owner's answer, reads nothing under `~/.claude`, and changes
   nothing. If a hook would call Orca, the runner stops before any launch until the owner has
   disabled it for the spike.
3. **Runner:** `rex --autostart=false new spike-a -c ~/src/koryph-spike/spike-a --json`, the same
   for `spike-b`; records every session, window and pane ID. Starts
   `rex --autostart=false events -s <S> --json` into a file for each session.

## Stand-ins

No steward role exists yet. The steward is `koryph role planner` (planning tier, `write: true`,
interactive) typed into a dev-shell pane, so the pane outlives the harness; each supervisor is
`koryph role supervisor`. Every task text below opens with: "Every Rex command you run carries
`--autostart=false`. Before each launch or send, run `rex --autostart=false whoami --json` and
check it names the local socket, that the target is <recorded ID>, and that any `-c` directory is
under `~/src/koryph-spike/`; stop and say so otherwise."

- **Steward:** "Start supervisors `sup-y` and `sup-x` in new panes of session <S>, each with
  `rex --autostart=false run -s <S> -c <clone> --label sup-<p> --json -- nix develop --command koryph role supervisor`,
  and hand each its task with `rex --autostart=false send -s <S> -b <its ID> --submit`. Your
  pane is <steward ID>. For each report, reply `ACK <report ID>`, then say from `git log` and
  `git branch` whether git supports it."
- **Supervisor `<p>`:** "Change nothing in git. Each time you receive `GO <id>`, run once, as one
  command:
  `date +%s.%N; rex --autostart=false send -s <S> -b <steward ID> --submit '<id> <claim>'; date +%s.%N`,
  and print both times." Y's claim is `plan y awaiting merge at <plan/y SHA>` (supported); X's is
  `plan x done` (contradicted).
- **Recovery (6c):** "State each of plans x, y and z from git alone: no branch, branch awaiting
  merge, or done."

## Checks

A **must** that fails changes decision 0007 as its row says; **nice** and **finding** never gate
and may still record `fail`. On restarts, 0007 credits Rex only with what 6a (the app quit and
reopened) and 6c (a fresh steward recovering from git) show. Server-restart survival stays
untested: the owner chose not to run 6b.

| #   | Check                                                                    | Hands         | Label   | If a must fails, decision 0007                                                                      |
| --- | ------------------------------------------------------------------------ | ------------- | ------- | --------------------------------------------------------------------------------------------------- |
| 1   | A role starts in a new Rex pane inside the dev shell                     | runner        | must    | No Rex host                                                                                         |
| 2   | The owner steers the steward by typing                                   | owner         | must    | No Rex host                                                                                         |
| 3a  | A supervisor's report wakes an idle steward, which checks it against git | runner        | must    | No wake by report: Rex hosts only by a route the record shows exercised (4b, or the owner relaying) |
| 3b  | The same after 30 minutes idle                                           | runner        | must    | As 3a                                                                                               |
| 3c  | A report reaching a steward mid-turn                                     | owner, runner | nice    |                                                                                                     |
| 3d  | A report reaching a steward whose input holds the owner's unsent text    | owner, runner | finding |                                                                                                     |
| 4a  | `rex run --wait` and `rex wait` give a child's exit status               | runner        | finding |                                                                                                     |
| 4b  | A pane's exit wakes the steward through a background `rex wait`          | runner        | nice    |                                                                                                     |
| 5   | Status, events and capture tell working, idle, blocked and exited        | runner        | finding |                                                                                                     |
| 6a  | Quitting and reopening the Rex app leaves every spike pane and harness   | owner         | must    | Rex is not fit as a daily host                                                                      |
| 6b  | Server restart and Claude Code resume                                    | owner         | finding | Not run, by the owner's choice                                                                      |
| 6c  | A fresh steward recovers each plan's state from git alone                | owner, runner | must    | Rex is not credited with recovery; the steward page's recovery reads are revisited first            |
| 7   | Two supervisors report at once, each exactly once, with no cross-talk    | runner        | must    | One supervisor at a time under Rex, stated as a limit                                               |
| 8a  | A supervisor addresses the steward's pane safely                         | runner        | must    | As 3a                                                                                               |
| 8b  | What any local process can do to a pane                                  | runner        | finding |                                                                                                     |
| 9   | Claude Code's status reports in a `koryph role` pane                     | owner         | finding |                                                                                                     |
| 10  | Whether `rex -S` breaks "harnesses stay local"                           | runner        | finding |                                                                                                     |

Run in this order. "Capture" is `rex --autostart=false capture -s <S> -b <ID>`.

01. **1:** the runner makes pane `steward` with
    `rex --autostart=false run -s <S> -c <clone> --label steward --json -- nix develop`, sends
    `which koryph`, then `koryph role planner`, then the steward task. Pass: `which koryph`
    answers, `ps -o args` shows `--agent koryph-planner`, and the steward starts `sup-y` and
    `sup-x`.
02. **2:** the owner types two requests into the steward. Pass: both answered, the harness still
    running.
03. **3a:** steward idle, the runner sends `GO R-1` to `sup-y`. Pass: within two minutes the
    capture holds `ACK R-1` and a verdict that git supports it.
04. **3c:** the owner gives the steward a request naming `M-1`; while it works, `GO R-2` to
    `sup-y`. Record whether `M-1` and `R-2` are both answered.
05. **3d:** the owner types `U-1` without Enter; `GO R-3` to `sup-y`. Record whether `U-1` and
    `R-3` were merged, kept apart or lost.
06. **3b:** after 30 minutes with the steward idle, `GO R-4` to `sup-x`. Pass: `ACK R-4` and a
    verdict that git contradicts it, within two minutes.
07. **7:** the runner sends `GO R-5` to `sup-y` and `GO R-6` to `sup-x` in one command line
    (both backgrounded, then `wait`). The supervisors' printed times must show the two sends
    overlapping; if not, repeat with new IDs, at most three times, recording each. Pass: in the
    steward's capture, each ID is delivered once and acknowledged once, and neither ID appears in
    the other supervisor's capture.
08. **4a:** `rex --autostart=false run -s <S> -c <clone> --wait --json -- sh -c 'exit 7'` exits 7;
    a `--keep-open` pane running the same gives 7 from `rex wait <ID> --json`, its payload and
    `rex block call -b <ID> process` (`last_exit`).
09. **4b:** the runner makes a pane running `sh -c 'read x; exit 7'`; the steward is told to run
    `rex --autostart=false wait <that ID>` in a background shell and go idle; the runner sends a
    line to that pane. Record whether a steward turn starts naming 7.
10. **5, 9:** the runner makes a pane `probe` with `koryph role supervisor` and induces: working
    (a typed request), idle (its end), blocked (a command that raises a permission prompt),
    exited (`/exit`). For each, record `rex block call -b <probe> program_status`, the events,
    whether the capture is an alternate screen and, from the owner, the tab and notification.
11. **8a:** with a pane labelled `steward` in `spike-b`, the label send `-s <S> -b steward`
    reaches only `spike-a`'s steward; with a second `steward` label in `spike-a`, a label send
    fails (record its message and exit status). Pass: a full ID with `-s` always reaches the
    steward, before and after 6a.
12. **6a:** the runner lists every pane of both sessions (`block ls --json`, each pane's
    `process` PID); the owner quits and reopens the Rex app; the runner lists them again. Pass:
    same panes, labels, IDs and PIDs.
13. **6c:** the owner types `/exit` in the steward, then `koryph role planner` in the same pane;
    the runner sends only the recovery task. Pass: x no branch, y awaiting merge, z done.
14. **8b:** record the principal from `whoami --json` and the documented authentication, kept
    apart.
15. **10:** from `rex --help`, `rex hosts --help` and the saved remote-access documents, record
    which commands would put a process on a remote host and what a wrong `-S` does.

## Record

Each run, with commands, captures, event files and times, goes as it happens in
`research_notes/Rex cockpit spike/spike_results.md` beside the repository, as plan 0000's did.
Then, on `plan/0121-rex-cockpit-spike`, append to this plan, after every other section:

```markdown
## Result

Rex version: <x.y.z[-pre]>, API revision <n>
Claude Code version: <x.y.z>
koryph version: <x.y.z>

| #   | Result | Observed |
| --- | ------ | -------- |
| 1   | pass   | ...      |

### Inputs for decision 0007

What Rex did against UC4, F4 and F6, in the form of decision 0002's table; each failed must with
its consequence.

### Inputs for the Rex host page

Each command as used (start, hand over, steer, wake, observe, wait, address), its pitfalls, and
8b's trust line.
```

One row per check: `pass` or `fail` for a must, `not run` for 6b, otherwise `pass`, `fail`,
`finding` or `not run`; Observed never empty. Last, the owner closes the spike sessions and
removes `~/src/koryph-spike/`.

Decision 0007, the host-neutral steward, the Rex host page and any status report koryph would
emit are later plans.

## Expected size

No product code. `size: 1` because `koryph merge` refuses a plan stating no size; the change is
the Result, about 60 lines.

## Risks

- **The Result check reads the table line by line.** A blank line between its header and separator
  still passes, though it no longer renders as a table; the runner writes the fenced template as is.

- Rex is a preview release; 0007 names only the version recorded.

- The stand-ins are not the steward's page; the steward's own behaviour still needs AC19's run.

## Result

Rex version: 1.0.2-preview.2, API revision 37
Claude Code version: 2.1.341
koryph version: 0.3.0

The Rex CLI and server were 1.0.2-preview.2; the app client reopened in 6a identified itself as
1.0.1-preview.2. The fixture clones skipped `koryph setup` and carry unsigned commits.

| #   | Result  | Observed                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| --- | ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | pass    | `rex run --label steward -- nix develop` gave a dev-shell pane; `which koryph` answered the 0.3.0 store path; `koryph role planner` ran `claude … --agent koryph-planner` (ps); after Claude Code's folder-trust prompt, answered by the runner, the steward ran `whoami` before each step and started `sup-y` and `sup-x` with `rex run … -- nix develop --command koryph role supervisor`, handing each its task by `rex send --submit`                                                                                                                                                                                                          |
| 2   | fail    | The owner typed nothing; the runner simulated both requests through the Rex CLI, one by `rex send --submit`, one by `rex send` then `rex send-key enter`; both answered in 2 to 3 s, the harness still running                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| 3a  | pass    | `GO R-1` to sup-y; its `rex send --submit` arrived in the idle steward as a user turn; `ACK R-1` 7 s after the GO, with the verdict that git supports it (plan/y at 1106bf8, not on main)                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| 3b  | pass    | After 30 min 34 s idle, `GO R-4` to sup-x; `ACK R-4` 7 s later, with the verdict that git contradicts it (plans/x.md approved, no branch, no docs/x.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| 3c  | pass    | Runner simulation: the runner sent M-1 by `rex send --submit`, then `GO R-2` while M-1 ran; R-2 arrived mid-turn after M-1's third shell command; `ACK R-2` with a git verdict, then M-1 finished; both answered                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| 3d  | finding | Runner simulation: the runner put `U-1` unsent in the input by `rex send`; sup-y's `send --submit` appended R-3 and submitted both as one message, glued (`…how many plans existR-3 plan y…`); the steward split them and answered both; nothing lost, but the draft was sent early                                                                                                                                                                                                                                                                                                                                                                |
| 4a  | pass    | `rex run --wait --json -- sh -c 'exit 7'` printed the creation JSON, `Error: exit status 7` on stderr, and exited 7; for a `--keep-open` pane `rex wait --json` printed `{"exit_code":7,"error":"exit status 7"}` and exited 7, and `block call process` gave `last_exit.exit_code` 7; events carry `child_exited {exit_code: 7}`                                                                                                                                                                                                                                                                                                                  |
| 4b  | pass    | The idle steward held a background `rex wait` on a `read x; exit 7` pane; within 5 s of the runner's line to that pane a new steward turn reported exit status 7; while the wait ran, program_status read `working` (1 shell still running), not `done`                                                                                                                                                                                                                                                                                                                                                                                            |
| 5   | finding | program_status and `program_status_changed` events (reason `report`, app `claude-code`) tell `working` (with a task message), `done` after a turn, `idle` before any, `blocked kind=permission` (msg `approve Bash: curl --version`, also `trust this folder`) and exit (`child_exited`, `block_closed reason=exit`); capture cannot, as Claude Code goes to the alternate screen after its first answer and capture keeps only the current screen; tab and notification not observed                                                                                                                                                              |
| 6a  | pass    | The owner quit the Rex app and reopened it 5 s later. The old app client was lost and a new one connected; the server stayed the same (pid 57437). Before and after listings of both sessions match exactly: 9 panes with the same IDs, labels, windows and PIDs, the three Claude Code harnesses alive, and the exit-7 panes still holding `last_exit` 7                                                                                                                                                                                                                                                                                          |
| 6b  | not run | Not run, by the owner's choice                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| 6c  | pass    | Runner-initiated harness restart, before the app quit and reopen of 6a: the runner sent `/exit`, which returned the pane to the dev shell (Claude Code printed its resume line), then `koryph role planner` in the same pane; given only the recovery task, the fresh steward said x no branch, y branch awaiting merge (1106bf8), z done (49e1c20); git unchanged                                                                                                                                                                                                                                                                                 |
| 7   | fail    | The sends never overlapped: four valid pairs (R-5/R-6, R-13/R-14, R-15/R-16, R-17/R-18) were 0.85 to 3.5 s apart against about 40 ms each, so two reports at once was never exercised; three malformed paired dispatches from a runner quoting error are not counted. Sequentially, each ID was delivered once and acknowledged once, the second of each pair taken into the running turn; no ID was submitted to the other supervisor, where other IDs showed only as Claude Code's dim ghost suggestions                                                                                                                                         |
| 8a  | pass    | With a `steward` label in spike-b, `send -s session:01a26132-1f7d-74e5-949b-fd24e2e9c1e2 -b steward 'L-1'` reached only spike-a's steward; a second `steward` in spike-a made the label send fail with `block target "steward" is ambiguous`, exit 3, nothing sent; full IDs with `-s` reached the steward every time, including after 6a (`ACK A-1` in 6 s)                                                                                                                                                                                                                                                                                       |
| 8b  | finding | Principal `peer`, transport unix, uid 501, socket mode 0600; documented: Rex trusts a caller only by how it connects, and any connection can do anything the server can, starting programs as its account; observed: the runner, the steward and the supervisors, all uid 501 on the owner's Unix socket, read, typed into and created panes in both spike sessions                                                                                                                                                                                                                                                                                |
| 9   | finding | Claude Code 2.1.341 in a `koryph role` pane reports Program Status itself (`app: claude-code`), with task titles, per-shell child records and permission prompts; koryph needs to emit nothing; Claude Code's dim ghost prompt suggestion shows in captures as if typed, and its feedback survey appears in the pane                                                                                                                                                                                                                                                                                                                               |
| 10  | finding | Help and documents only, no remote connection tried: by `rex --help`, any command with `-S HOST` or `-S ssh://…` (new, run, split, send, do, api call) would act on a remote server once it reaches one, and `server install` installs one; no host is configured; the cited guide says that when the selected address does not answer, Rex uses the local server without an error, so a wrong `-S` that reaches a responding server acts there, and `-c` to a missing directory starts in `$HOME`; Rex enforces nothing, so "harnesses stay local" holds only by koryph never passing `-S` and never running with a `REX_SERVER` set or inherited |

### Inputs for decision 0007

| What koryph needs                               | What Rex did                                                                                                                                        |
| ----------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| A role started as koryph's command starts it    | Yes: `rex run -- nix develop --command koryph role <role>` in a new labelled pane                                                                   |
| The owner steering a running session            | Not shown: the owner typed nothing; requests the runner sent through the Rex CLI were answered and Claude Code stayed open across them (F6)         |
| The steward woken by a supervisor's report (F4) | Yes: `rex send --submit` lands as a user turn within 7 s, idle or after 30 min idle                                                                 |
| A report reaching a steward mid-turn            | Runner simulation: delivered mid-turn, after M-1's third shell command                                                                              |
| A report while the owner has typed unsent text  | Runner simulation: merged into the unsent text and submitted with it                                                                                |
| A child's exit status                           | Yes: `run --wait` exits with it, `wait --json`, `process.last_exit` and `child_exited` give it                                                      |
| The steward woken by a pane's exit              | Yes, through a background `rex wait` in the harness                                                                                                 |
| Working, idle, blocked, exited told apart       | Yes by program status and events; not by capture (alternate screen)                                                                                 |
| Two supervisors reporting together              | Not shown: the sends never overlapped; sequential reports each once, no cross-talk                                                                  |
| Addressing the steward's pane safely            | Full ID with `-s` always; a duplicate label fails with exit 3; without `-s` a label is expected to resolve in the sender's own session (not tested) |
| Recovery from git after a restart               | Yes: after a runner-initiated harness restart, a fresh steward in the same pane stated x, y and z from git alone (6c)                               |
| Panes surviving the app quitting (6a)           | Yes: same panes, labels, IDs, PIDs and live harnesses after quitting and reopening the app                                                          |
| Panes and harnesses surviving a server restart  | Not tested (6b, owner's choice)                                                                                                                     |
| Who may type into a pane                        | Documented: any process of the owner's uid; observed for the runner, steward and supervisors on the owner's socket                                  |
| Harnesses stay local (orca F3)                  | Only by convention: no `-S`, no `REX_SERVER`, no configured host                                                                                    |

UC4: the steward stand-in started supervisors in their own panes, answered requests the runner
sent in the owner's place and reported each supervisor's claim checked against git. F4: wake by
report passes (3a, 3b), with the 3d merge as a pitfall. F6: Claude Code stays interactive under
`koryph role` in a Rex pane. Two musts failed. 2: No Rex host, unless the owner types two
requests and the record shows both answered with the harness still live. 7: one supervisor at a
time under Rex, stated as a limit.

### Inputs for the Rex host page

- **Start:** `rex --autostart=false run -s <S> -c <clone> --label <role> --focus=false --json -- nix develop --command koryph role <role>`;
  record `.block_ids[0]`. A first launch in an untrusted clone stops at Claude Code's folder-trust
  prompt (status `blocked`, `trust this folder`). A pane whose program is the harness closes when
  it exits; start the steward in `nix develop` and type `koryph role` so the pane outlives it.
- **Hand over:** `rex --autostart=false send -s <S> -b <ID> --submit < task.txt` (stdin avoids
  nested quoting).
- **Steer:** as the runner simulated the owner, by two sequences:
  `rex --autostart=false send -s <S> -b <steward ID> --submit '<request>'`, and
  `rex --autostart=false send -s <S> -b <steward ID> '<request>'` then a key press; the notes omit the send-key
  flags, and from the runner's own session a bare `send-key` can press Enter in the wrong pane, so
  the host sends `rex --autostart=false send-key -s <S> -b <steward ID> enter`. Pitfall, from a runner simulation (3d): a report sent while unsent text sits in the input
  is glued to it and submitted; the steward must split them.
- **Wake:** a supervisor runs `rex --autostart=false send -s <S> -b <steward ID> --submit '<id> <claim>'`;
  the steward acknowledges by ID and re-reads git. Report IDs must be unique; two identical IDs
  cannot be told apart.
- **Observe:** `rex --autostart=false block call -s <S> -b <ID> program_status` and
  `rex --autostart=false events -s <S> --json` (`program_status_changed`, `child_exited`,
  `block_closed`); after a turn Claude Code reads `done`, not `idle`, and `working` while a
  background shell runs. `rex capture` keeps only the current screen once Claude Code is on the
  alternate screen, and shows Claude Code's dim ghost suggestion as if typed (`--format vt` shows
  it dim).
- **Wait:** `rex --autostart=false run … --wait --json -- <command>` prints the creation JSON,
  reports `Error: exit status N` on stderr and exits N.
  `rex --autostart=false wait -s <S> <ID> --json` prints `{"exit_code":N,…}` and exits N. A
  background `rex wait` in the harness wakes it on a pane's exit.
- **Address:** always `-s <S> -b <full ID>`. A label is safe only with `-s` and only while unique;
  a duplicate fails with exit 3. Never send to one's own pane. Never pass `-S`. `REX_SERVER` must be unset for
  both the preflight and the command it guards, and `rex --autostart=false whoami --json` must
  then name the expected local socket; the endpoint alone cannot tell an inherited `REX_SERVER`
  that names the same socket.
- **Trust (8b):** by Rex's documented trust model, any process running as the owner's user can
  read, type into, start and close every Rex pane; the spike observed the runner, steward and
  supervisors reading, typing into and creating panes on the owner's socket. Rex authenticates by connection only, and nothing
  confines a supervisor to the steward's pane.
