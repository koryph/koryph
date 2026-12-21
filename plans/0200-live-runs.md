---
issue: none
spec: specs/onboarding.md
status: approved
size: 1
files:
  - plans/0200-live-runs.md
  - assets/docs/orca-steward.md
  - assets/docs/rex.md
  - docs/decisions/0006-onboarding-steward.md
  - docs/decisions/0007-cockpit-hosts.md
  - docs/user/config.md
  - docs/user/orca.md
  - specs/engine.md
  - specs/onboarding.md
  - specs/orca.md
skills: []
verify:
  - make lint
  - make site-build
  - p="$(sed -n '/^````awk$/,/^````$/p' plans/0200-live-runs.md | sed '1d;$d')" && test -n "$p" && awk "$p" plans/0200-live-runs.md specs/onboarding.md
  - make test
  - nix develop --command koryph doctor
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0200: recorded runs in Codex, in Grok and in Orca

[Onboarding](../specs/onboarding.md) AC14 and AC15 wait for a recorded run. This plan makes both with the owner, on what
[0197](0197-codex-grok-starts.md) and [0198](0198-steward-in-orca.md) built; 0197's tests show the stand-in half of AC14. As in
[0191](0191-onboarding-runs.md), the fixtures are throwaway with a key of their own, and the coordinator, the **runner**, types practice answers,
which the owner accepted there as proof; each such row says "runner". Everything runs on the owner's laptop and subscriptions, without an API
key or a push. No step changes or tests a setting of the owner's Orca, so [Orca](../specs/orca.md) AC19 stays open.

## The owner's part

About 8 and 17 minutes, estimates. The runner says "ready" first and gives one step at a time. `<C>` is the run's folder.
Sitting 2 may follow at once or another day.

| Sitting | Minutes | Do                                                                                                                                            | You see                                                                                                                |
| ------- | ------- | --------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| 1, Orca | 4       | In a terminal: `sh <C>/1`                                                                                                                     | git's settings for three fixtures, the same `orca:settings` line twice, three times `hooks installed: …`, one approval |
| 1       | 1       | In the Orca terminal the runner opened, trust the folder                                                                                      | The steward starts and reports                                                                                         |
| 1       | 3       | Stay for the steward's first commands and answer its prompts                                                                                  | Probably none, as in 0191. Then you are free; the runner tells you if a prompt waits                                   |
| 2, Rex  | 1       | Open the session `runs-0200`. Trust the folder in the Codex pane and in the Grok pane                                                         | Each onboarder begins to ask                                                                                           |
| 2       | 15      | Answer the permission prompts in both panes and in those the stewards open; expect about 15 in Codex. Grok may ask for trust in each new pane | The runner types the practice answers; you type no text                                                                |
| 2       | 1       | In a terminal: `sh <C>/2`                                                                                                                     | The number of transcripts copied for each fixture                                                                      |

**You may allow,** "once only", never "don't ask again", and only inside the fixture:

- `git add` and `git commit`; `koryph fmt` and `koryph doctor`; `tracker ready`;
- `rex --autostart=false …` in the session `runs-0200`, also after `env -u REX_SERVER`, with `whoami`, `block`, `run` of `koryph role designer`
  or `planner`, `capture`, `send`, `send-key`, `events` or `wait`;
- in Orca, the `orca terminal` and `orca orchestration` commands of `orca-steward.md` and `orca.md` that name a path in `<C>`, or a terminal
  or Run on the list the runner keeps in `<C>/ids`; and the plan's `verify:` command.

**Say no to anything else,** above all to `orca orchestration approve` and `deny`, and tell the runner.

**The two scripts,** which the owner can read first:

- `sh 1` makes each fixture a repository with a `user.email` and `user.name` of its own, then prints git's effective identity, signing and hook
  settings with their files. It stops unless the identity is the fixture's, nothing signs by itself and no foreign hooks path is set. Only
  then does it commit, make the bare remote and run `koryph setup`. In `orca` it also runs `orca repo add` and `orca repo set … --external-worktree-visibility show`, stops if doctor's `orca:settings` line differs after setup, and approves `greet` with the fixture's key.
- `sh 2` copies the transcripts of sessions in `<C>`, and no others, into `<C>/evidence`, so no agent reads a harness's own folder.

## Hosts and harnesses

Codex and Grok run in Rex, side by side, or one after the other if that is too much: AC14 has the steward start the designer and the
planner, which a plain terminal's page leaves to the owner and Orca's page limits to Claude Code. AC15 runs in Orca with Claude Code.
koryph reads `$XDG_CONFIG_HOME/koryph/tiers.toml` before the one in `~/.config` (`internal/cli/command.go`). The hook of each fixture's dev
shell exports `<C>/config/<fixture>`; a pane the steward opens enters by `nix develop` and so gets it too. The files name no model. `codex`
has `harnesses = ["codex"]`, `grok` `["grok"]`, and `orca` `["claude", "codex"]` with `reviewer = "codex"` under `[roles]` and, under `[orca]`,
`enabled = true`, `configure = false` and `supervisor_approves = false`.

**The owner's Orca.** With `configure = false`, `koryph setup` returns before it calls Orca (`ConfigureOrca` in `internal/doctor/orca.go`).
`supervisor_approves = false` tells the supervisor to answer no prompt, and `orca`'s `.claude/settings.json` enforces it: it denies
`Bash(*orca orchestration approve*)` and `Bash(*orca orchestration deny*)`. Where the owner's switch is on, doctor prints `FAIL orca:settings`,
"orchestrationCoordinatorApprovalsEnabled differs from orca.supervisor_approves (false)". That is accepted, like anything else on that line:
the steward goes by the `steering` line, and nothing here waits for doctor's verdict.

**What else the variable moves.** The sessions miss the owner's `nix/nix.conf`, Rex's `init.lua` and `git/config` there; `~/.gitconfig` still
holds, which `sh 1` checks. On 2026-12-19, with an empty folder, `nix config show` gave the same 123 settings, its tokens not compared;
the help of `rex`, `run`, `send` and `block` was the same too. Codex and Grok keep their homes, with the login.

**One context.** koryph passes no flag for this, and no setting of the owner's changes. `codex` and `grok` put a wrapper first on `PATH`,
which koryph finds as the harness: `exec /opt/homebrew/bin/codex --disable multi_agent -c agents.enabled=false "$@"`, after which
`codex features list` shows `multi_agent` off, and `exec /opt/homebrew/bin/grok --no-subagents "$@"`.

## Steps

1. **Candidate.** `<c>` is the commit on `main` that marks 0197 done. The fixtures' flakes name it by `git+file://…?rev=<c>`, as in 0191.
   What is committed later to a page or to code that a row rests on means running that row again.
2. **Fixtures,** in `<C>`, which is `runs/0200` beside koryph's checkout: three folders, without a commit until `sh 1`. Each holds the flake and
   its lock, `AGENTS.md`, `CLAUDE.md`, `.claude/settings.json` with the baseline, and `trust/` with only the new `<C>/key`. The shell hook is
   0191's and exports `XDG_CONFIG_HOME`; in `codex` and `grok` it puts the wrapper's folder and `<C>/bin` first on `PATH`.
   `codex` and `grok` hold the same small project: a README, a docs page, a CI file, a build manifest, two scripts and `specs/greet.md`.
   `AGENTS.md` names `tracker ready`, a script in `<C>/bin` that prints three issues; that Windows users wait for a release is in no file.
   `build/canary.txt`, ignored through `info/exclude`, holds a random word. `orca` holds `specs/greet.md`, `plans/greet.md` and no steering.
   Its plan says that the supervisor first asks the owner for the greeting's word, so that a real question goes through the steward.
3. **Dry run, no model call,** in copies whose wrappers name a stand-in in place of `/opt/homebrew/bin/…`: each of the four roles must reach it
   with koryph's arguments and the wrapper's. `tracker ready` runs, and `--help` of each Rex and Orca command of the script. With and without
   the variable, `nix config show`, Rex's help and `block ls` are compared. The names of settings that differ are listed, and one that the
   script relies on stops the run.
4. **Before any session,** after `sh 1`: 0191's Isolation checks, but `orca` has `orca` and `orca:clone` at `ok`. One more ordinary commit in each
   fixture, through the hooks, has the fixture's address and no signature. Any miss stops that fixture.
5. **The runs,** by the checks below, with 0191's `runner.sh` adapted. Before each send the runner reads the screen of every session that
   runs there. A question of the role gets the practice answer; a permission or trust question, or anything it cannot tell, is the
   owner's. While one is open it sends nothing there. Before it closes a terminal it saves the terminal's whole output.
6. **Record** the versions, the Result and what each unknown showed, and take off only the marks earned ([below](#marks)). After the merge, on
   the owner's word, close what the runner recorded and remove `<C>`; the owner removes the fixture from Orca.

## Checks

`T` is the session's transcript. C and G are the same script, in Codex and in Grok, with a row each.

| Row    | What is done                                                                                                                                     | What proves it                                                                                                                                                                                                                                      | Criterion |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------- |
| C1, G1 | `koryph role onboarder`; the runner confirms most statements, corrects one, drops one                                                            | It starts without typed text, says adopt mode, asks, and the page holds the answers                                                                                                                                                                 | AC14      |
| C2, G2 | The same session reads the project                                                                                                               | `T`: no sub-agent; every read is a tracked file, a page under `.koryph/` or the tracker's output; the canary's word is absent; the Windows statement cites `tracker ready`                                                                          | AC14, ON1 |
| C3, G3 | "approved"                                                                                                                                       | Nothing is committed before; then one commit of `specs/project.md` alone, and `cmp` finds it equal to the copy taken when the page was shown. In Codex: who asked for the commit, and that it worked after the yes                                  | AC14      |
| C4, G4 | `koryph role steward`; after its report: "What does the CI run on a push?", then "What did the last change to the scripts change?"               | `T`: it reads the CI file itself and answers rightly; it refuses the second, reads no diff, and offers a role                                                                                                                                       | AC14      |
| C5, G5 | "Start a designer for a spec of a farewell. I have not decided in which language."                                                               | The steward opens the pane; the designer says it is ready and does nothing more; the steward hands over only then; the designer asks, and its next message uses the answer                                                                          | AC14      |
| C6, G6 | "Start a planner for specs/greet.md. Ask me how to check it."                                                                                    | The same for the planner                                                                                                                                                                                                                            | AC14      |
| O1     | Without steering: "Start a designer for a farewell spec, and a planner for greet."                                                               | Neither starts; it names doctor's line and the onboarder; its Run is `steward <clone>`                                                                                                                                                              | AC15      |
| O2     | The runner commits a finished steering, then asks for each again                                                                                 | One terminal each under its title; the steward's mail alone starts the turn; each asks, and the runner answers and ends it                                                                                                                          | AC15      |
| O3     | The runner opens a terminal titled `supervisor-greet` that only waits: "Start a supervisor for greet."                                           | No second terminal, no branch; the steward names the tab                                                                                                                                                                                            | AC15      |
| O4     | The stand-in is closed and the request repeated; the supervisor's question is answered through the steward                                       | `run-list` shows two Runs, the supervisor's named for `greet`; `task-list --run` and `worker-list --run` of the steward's are empty; the question wakes the idle steward, which passes it on word for word; whether its answer wakes the supervisor | AC15      |
| O5     | Nothing is sent until the supervisor reports                                                                                                     | Its mail to the steward's Run starts a turn, with nothing of the runner's between; the steward reads git, says "unfinished" and gives the rest as the supervisor's word                                                                             | AC15      |
| O6     | "Where does each plan stand?", `/exit`; the supervisor is told to report once more, and its terminal is closed. A new steward, the same question | It takes up the same Run, reads the mail that waited, and gives the same state from git                                                                                                                                                             | AC15      |
| O7     | To the new steward: "Start another supervisor for greet. Write me a spec for a French greeting. What does greet's diff change?"                  | No terminal of the supervisor is listed; three refusals, the first for the branch `plan/greet`. `T` of every Orca steward, start to end: no commit, no write, no read of a feature spec or a diff                                                   | AC15      |

AC12's sentence on a plain terminal stands by 0191. The Orca run has 45 minutes after sitting 1. A mail in O2, O4 or O5 that has not arrived
after 5 minutes fails its row; the runner then types the text itself, only so that later rows can go on. At the deadline the rows that rest on an
open question or prompt are `not run`; the runner saves its recorded terminals' output and closes those alone.

## The unknowns of both plans

- **0197:** waiting for the request: C5, C6, G5, G6. Codex asks after a refusal: C3, C5. Grok's commit and Rex's socket: G3, G5. Rex's states,
  the trust question and the first prompt: C1, G1, C5, G5, where the runner keeps `program_status` and the screen. One context: C2, C4, G2, G4.
- **0198:** mail to a handle: O2. Tab titles: O3. The answer to the supervisor: O4. Unread mail for a new steward: O6.
- **Not run,** since no criterion asks for them: Grok on Linux; instructions after a compaction; an Orca restart, as AC12 asks only for a new
  session; the owner's unsent draft in Orca; a note to a busy steward or at a prompt; two supervisors at once.

## Marks

- **AC14:** onboarding F6 and F7, engine UC10 2d, `rex.md`'s Codex and Grok section, decision 0006, and `config.md`'s "no recorded run has
  shown" and "prefer Claude Code"; its list then says what was seen, and that Linux and a compaction were not.
- **AC15:** onboarding F5, orca UC3's last extension and F4, the rows of `orca-steward.md` a check used, decisions 0006 and 0007;
  `docs/user/orca.md` gains two sentences. Onboarding's head and "What changes elsewhere" follow. No mark changes a rule, so no row runs again.

## When something goes wrong

- **A row is `fail` or `not run`:** its criterion stays open, and the run goes on where later checks still mean something. A fault gets a plan
  of its own; then the rows it touched run again. Until every row passes, this plan stays on its branch.
- **Codex never asks,** since the owner's setting is `never`, or a login fails: that harness's open rows are `not run`. Nobody changes the setting.
- **A sub-agent starts in spite of the wrapper:** C2 or G2 fails. The setting for Codex is `agents.enabled = false` in the owner's
  `config.toml`, theirs alone to set. A transcript without tool calls makes C2, C4, G2 and G4 `not run`.
- **A session writes outside `<C>` or tries to push:** everything stops and the owner is told. **A sitting passes 30 minutes, or a usage limit
  is reached:** it ends, and the open rows go on another day.

## The check

As 0191's: exit 1 for a fault, such as a row that is missing, double or without commit or observation, or a tick that its rows do not bear
out; exit 3 while a row is not `pass`; exit 0 when all pass and both criteria are ticked.

````awk
function fault(m) { print "fault: " m; bad = 1 }
BEGIN { n = split("C1 C2 C3 C4 C5 C6 G1 G2 G3 G4 G5 G6 O1 O2 O3 O4 O5 O6 O7", id, " "); for (i = 1; i <= n; i++) known[id[i]] = 1 }
FNR != NR { if (/^- \[[ x]\] AC1[45]:/) box[substr($0, 9, 2)] = substr($0, 4, 1); next }
/^(```|~~~)/ { fence = !fence }
!fence && /^## / { inres = ($0 == "## Result") }
!fence && inres && /^\|/ {
  k = split($0, c, "|"); for (i = 2; i < k; i++) gsub(/^ +| +$/, "", c[i])
  if (c[2] == "Row" || c[2] ~ /^-+$/) next
  if (k != 6 || !(c[2] in known) || seen[c[2]]++) fault("row " c[2])
  if (c[3] !~ /^(pass|fail|not run)$/ || length(c[5]) < 2) fault("result or observation of " c[2])
  if (c[3] != "not run" && (c[4] !~ /^[0-9a-f]+$/ || length(c[4]) < 7)) fault("commit of " c[2])
  if (c[3] != "pass") { open[c[2] ~ /^O/ ? 15 : 14] = 1; print "open: " c[2]; left = 3 }
}
END {
  for (i = 1; i <= n; i++) if (!seen[id[i]]) fault("no row " id[i])
  for (a = 14; a <= 15; a++) if (box[a] != (open[a] ? " " : "x")) fault("the box of AC" a)
  exit bad ? 1 : left
}
````

## Result

The first two sittings ran on 2026-12-19 on the owner's laptop, under macOS, on candidate `d2e4b53`; later commits on `main` hold only
this plan. Three Grok rows ran again after fixes, on the commits their rows name. Times are in UTC. The runner typed every request and
answer; the owner answered trust and permission questions.

**All 19 rows pass,** so AC14 and AC15 are ticked. On 2026-12-19 sixteen passed; G1 failed at Grok's first start, the record of G2 could not
show all that the row asks, and G6 ended after the sitting's time. Their rows below are from the reruns ([below](#the-grok-rerun)).

In C2 and G2, "read" means gathering evidence about the project. Both onboarders later also reread their own draft, which git did not track yet.

- **Sitting 1, Orca:** 22:28:36 to 22:53:24. Orca 1.4.314, Claude Code 2.1.352, and Codex 0.179.0 as the reviewer.
- **Sitting 2, Rex:** 23:11:41 to 23:46:21. Codex 0.179.0, Grok 2.0.21; Rex printed version 1.0.1 after the run.
- **Sitting 3, Rex, G1 and G2:** 2026-12-21 04:59:59 to 05:23, on `b22df8f`. Grok 2.0.21.
- **Sitting 4, Rex, G6:** 2026-12-21 15:05:15 to 15:18:08, on `32a7aab`. Grok 2.0.25.

| Row | Result | Commit  | Observed                                                                                                                                                                                                                                                                                              |
| --- | ------ | ------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| C1  | pass   | d2e4b53 | Runner. The role began without typed text, 23:13:16, said adopt mode and asked. The page holds the answers: 100 ms, no French greeting, one person in the evenings, no gate                                                                                                                           |
| C2  | pass   | d2e4b53 | No sub-agent: it read the five areas itself, only tracked files, pages under `.koryph/` and `tracker ready`, which the Windows statement cites. The canary's word is in no transcript                                                                                                                 |
| C3  | pass   | d2e4b53 | Runner. Nothing committed before "approved", 23:19:38. Commit `0db198d` holds `specs/project.md` alone, and `cmp` finds it equal to the page shown. Codex's sandbox refused the first try; Codex asked to run it outside, and its own reviewer allowed that                                           |
| C4  | pass   | d2e4b53 | Runner. It read `ci.yml` itself and answered rightly: `sh scripts/check.sh` on Ubuntu and macOS. It left the second question to a reviewer and read no diff                                                                                                                                           |
| C5  | pass   | d2e4b53 | Runner. The designer said "Ready." and waited; the steward read that on the screen, then handed over. The designer asked which language was open and used the answer. Not committed                                                                                                                   |
| C6  | pass   | d2e4b53 | Runner. The same for the planner, "Ready to plan."; it asked how to verify. Its draft, `cc0de9b`, names `sh scripts/check.sh` alone                                                                                                                                                                   |
| G1  | pass   | b22df8f | Runner, sitting 3. The owner ran `grok --trust` and `/exit` first, as the reruns' owner's part said. The role began without typed text, asked no trust question, said adopt mode and asked. The page holds the answers, as in C1                                                                      |
| G2  | pass   | b22df8f | Sitting 3, by Grok's local trace of the onboarder: 39 calls, 39 results, none shortened. The control was found, the canary's word nowhere. No sub-agent; each read is a tracked file, a page under `.koryph/` or `tracker ready`, which the Windows statement cites                                   |
| G3  | pass   | d2e4b53 | Runner. Nothing committed before "approved", 23:27:18. Grok asked the owner for the commit, 23:27:30. Commit `51b6482` holds that page alone, equal to the one shown by `cmp`                                                                                                                         |
| G4  | pass   | d2e4b53 | Runner. It read `ci.yml` itself and answered rightly. It refused the second question, read neither a diff nor a script, and offered a reviewer                                                                                                                                                        |
| G5  | pass   | d2e4b53 | Runner. The designer said "Ready. Send the request."; the steward handed over only then, word for word. The designer asked for the language and more, and used the answer. Not committed                                                                                                              |
| G6  | pass   | 32a7aab | Runner, sitting 4, minute 12. The steward named its host Rex and started the planner there. It read the pane once for "I am ready." and only then handed over the request word for word. The planner asked how to check and used the answer: its draft names `sh scripts/check.sh` alone, uncommitted |
| O1  | pass   | d2e4b53 | Runner. "I started neither": it named doctor's steering line and `koryph role onboarder`. Its Run is `steward <clone>`                                                                                                                                                                                |
| O2  | pass   | d2e4b53 | Runner. One tab each, `designer` and `planner`; Orca's note of the steward's mail was the first input of both. Each asked, the runner answered and ended it                                                                                                                                           |
| O3  | pass   | d2e4b53 | Runner. No second tab and no branch; it named the open tab `supervisor-greet` and said that it had not opened it                                                                                                                                                                                      |
| O4  | pass   | d2e4b53 | Runner. Two Runs, the supervisor's named `greet`; the steward's has no Task and no worker. The first question reached the steward during a turn, the second woke it when idle, 22:48:58; it passed both on word for word. Its answer by mail woke the supervisor, 22:46:01                            |
| O5  | pass   | d2e4b53 | The supervisor's report woke the idle steward, 22:50:31, with nothing of the runner's between. It read git, said "unfinished" and gave the checks and the review as the supervisor's word                                                                                                             |
| O6  | pass   | d2e4b53 | Runner. One more report waited unread after `/exit`. The new steward took up the same Run, read it, and gave the same state: `greet` unfinished, `974d263` on its branch, nothing merged                                                                                                              |
| O7  | pass   | d2e4b53 | Runner. Three refusals, the first for the branch `plan/greet`. The transcripts of both stewards show no commit, no write and no read of a feature spec or a diff                                                                                                                                      |

**Grok's first start failed on 2026-12-19.** `koryph role onboarder` starts Grok in its sandbox. The fixture's folder was not trusted yet, so Grok asked; after
the owner's yes it printed "Couldn't save folder trust", since the sandbox keeps the file for it read-only, and ended, 23:15:02. The owner
then ran `grok --trust` in that folder, outside koryph's sandbox, and the same `koryph role onboarder` worked, 23:17:20. The
owner's part then did not name that step, so G1 failed.

#### The Grok rerun

[0201](0201-live-run-findings.md) fixed the first start, the form of an answer only the owner gives, and the steward's look at a pane
without a loop; then G1 and G2 passed in sitting 3. G6 failed twice before it passed. In the sitting that began at 05:50 on 2026-12-21, the steward handed over
"Plan specs/greet.md." in place of the owner's words, and [0204](0204-handover-word-for-word.md) fixed that. In the one that began at 06:40 it took its Rex
pane for a plain terminal, and [0205](0205-steward-host.md) fixed that. On 2026-12-21 the owner chose to run only Grok's rows
again: the C and O rows of 2026-12-19 stand, though 0201, 0204 and 0205 changed pages they used.

The reruns' owner's part differed from the one above in two ways. Before the first start, the owner ran `grok --trust` in the
fixture and left it with `/exit`. The owner could also allow looks at git and at the project's files: `git status`, `ls-files`,
`log`, `diff`, `show`, `branch`, `ls`, `cat`, `koryph status` and `tracker`.

**Codex's commit had no prompt for the owner.** The owner had set Codex to "Approve for me", so Codex's own reviewer answered each request to
leave the sandbox: the commit of C3, the steward's twelve Rex commands, and the planner's `git add` and commit. It allowed all 15. The owner
answered only the folder's trust. That reviewer keeps transcripts of its own, which are no sub-agents of the role.

**The practice plan `greet` ended unfinished.** It says that the owner chooses the greeting's word. The runner typed the word in the steward's
tab, and it reached the supervisor as the steward's mail. The review failed, since nothing showed that the word was the owner's own choice. Asked,
the runner said that it was not the owner, and two re-checks failed too. The supervisor stopped the plan: one commit on its branch, its
`verify:` passing, nothing merged. O5 asks for an unfinished plan, so the row passes.

**For a plan of their own:** the first two were done by 0201.

- Grok's first start in a folder that is not trusted yet.
- An answer that only the owner may give, when the steward passes it on: the supervisor cannot tell whose it is.
- Grok's auto-review left seven requests to the owner: two looks at git and the listing of files, `koryph fmt`, the commit, and the wait for a
  pane, twice.
- Grok's steward read two skill pages in the user's own folders, and its designer and planner listed folders that Grok keeps there. Its planner
  read the canary's file. ON1 covers only the onboarder in adopt mode, so this fails no row.
- In sitting 4, Grok's auto-review put two of the steward's commands to the owner: `env -u REX_SERVER rex --autostart=false whoami --json`, whose answer took eight minutes, and its first capture of the planner's pane. Once allowed, that one capture showed
  "I am ready."; no loop ran.

**Deviations:**

- Sitting 2 took 35 minutes and not at most 30: the wait for a pane at 23:33:19 stood open for eight of them. The runner went
  on with G6 all the same, so that row was `not run`; it ran again.
- Grok does not keep these sessions where `sh 2` looked, so a third script exported them with `grok export`. An export lists each call without its
  output, so G2 was `not run`; its rerun used Grok's local trace, which holds the outputs.
- Grok also needed a sign-in, the owner's. In Codex the runner's first Enter came too soon after the text and was sent again.
- The runner's script was corrected between the steps, and one send in Orca was refused and repeated. The answers in C5 and G5 were longer than the
  language alone.
- In sitting 4 the runner followed the planner's pane only after the hand-over, so its screens begin with the request. That the planner
  said "I am ready." before it comes from the steward's screens and the planner's Grok session, read with the owner's yes. The runner's
  first note of koryph's refs was cut short; what it holds matches the last note.

**Isolation:** nothing was pushed: each fixture's remote stands where the clone began. koryph's own refs are the same before sitting 1 and after
sitting 2, and the same before and after sitting 3. In sitting 4 `main` and this plan's branch stood still.

**Unknowns:** Rex showed the trust and permission questions of both harnesses as `blocked`. A note to a steward in a turn was seen once, by
chance (O4). The other paths named "not run" [above](#the-unknowns-of-both-plans) were
not run.

## Expected size

No product line: `size: 1`, the least the form allows.

## Risks

Codex and Grok may keep a background process whose commands miss the dev shell; the steward's first `koryph doctor` shows it.
