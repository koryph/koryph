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

## Expected size

No product line: `size: 1`, the least the form allows.

## Risks

Codex and Grok may keep a background process whose commands miss the dev shell; the steward's first `koryph doctor` shows it.
