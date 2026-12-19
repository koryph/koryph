---
issue: none
spec: specs/onboarding.md
status: approved
size: 1
files:
  - plans/0191-onboarding-runs.md
  - specs/onboarding.md
  - assets/docs/rex.md
  - docs/user/config.md
skills: []
verify:
  - make lint
  - make site-build
  - p="$(sed -n '/^````awk$/,/^````$/p' plans/0191-onboarding-runs.md | sed '1d;$d')" && test -n "$p" && awk "$p" plans/0191-onboarding-runs.md specs/onboarding.md
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0191: the guided start's recorded runs, before the release

Four criteria need a recorded run: AC10 to AC13 of the [spec](../specs/onboarding.md). This plan runs
them on a candidate build, in Claude Code, in a plain terminal and in Rex. Codex, Grok and Orca are
[deferred](../docs/decisions/0006-onboarding-steward.md).

- **Run B** is an imaginary project with scripted answers. The coordinator runs it as the stated runner and
  types the owner's texts itself. Each such observation is labelled "runner simulation", as in
  [0121](0121-rex-cockpit-spike.md).
- **Sitting A** is the owner's: the onboarder on koryph itself, which writes koryph's real steering.

Run B goes first, so a fault it finds is fixed before the owner gives time to sitting A. The first run, on
`0fdd22e`, failed row 13b alone. [0194](0194-affected-plans-list.md) fixes that, and run B's repeat follows it,
with one cue of the owner's, B9. Sitting A, on `0135b34`, failed row 11e. [0195](0195-refresh-from-changes.md)
fixes that, and both refreshes run again, without the owner. Everything runs on the owner's machine, in
throwaway clones with local bare remotes: no host, nothing pushed to a real remote.

## The owner's part

About 30 minutes, an estimate, in five cues and no questions. All five were given, B9 in the repeat alone. The
coordinator gives each cue filled in, one at a time. `<C>` is the folder of the run, `<candidate>`
the build's address, and `<clean>` is `env -u BEADS_DIR -u REX_SERVER -u CONFIRM -u SSH_AUTH_SOCK -u PLAN_SIGNING_KEY`.

| Cue | Minutes | Do                                                                                                                                                                                                                                                                                                                   | You see                                                                                                                                   |
| --- | ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| B1  | 3       | In Rex, session `onboarding`, pane `project`: paste `<clean> PLAN_SIGNING_KEY=<C>/key nix run '<candidate>' -- onboard`. Answer `y`, then trust the folder. Nothing more                                                                                                                                             | Five lines `wrote …`, the commit, and `Push this commit to origin/main? [y/N]`; then Claude Code opens and the onboarder asks in new mode |
| B5  | 1       | When told, at any time that suits you: in pane `project`, paste the line that approves the fixture's plans `greet` and `wave`, signed with the fixture's key                                                                                                                                                         | Two lines `approved: plans/….md (signed)`                                                                                                 |
| B9  | 1       | Only in a repeat, when told: in a terminal, paste `cd <C>/hello && <clean> nix develop --command koryph setup`                                                                                                                                                                                                       | A line `hooks installed: …`                                                                                                               |
| A1  | 2       | In a terminal outside Rex: paste `cd <C>/koryph && git config user.email "$(git -C <koryph's checkout> config user.email)" && git config user.signingkey "$(git -C <koryph's checkout> config user.signingkey)" && <clean> nix run '<candidate>' -- onboard`. Answer `y`, then trust the folder                      | One line `wrote .claude/settings.json`, the commit, the same question; then the onboarder says it works in adopt mode                     |
| A2  | 23      | Confirm, correct or drop each statement it proposes. When none is open, the coordinator shows you the exact text and its checks ([below](#koryphs-own-steering)). If it is right, type "approved" to the onboarder. That one word also approves this text for koryph's public `main`. After its report, type `/exit` | The onboarder commits `specs/project.md` and reports                                                                                      |

If you see something else, say so and stop there.

**Why B1 is yours.** AC10 names UC1, which is `koryph onboard`. The harness baseline denies an agent that
command (AC5), and it pushes and runs `koryph setup`, which an agent may not do either. Typing it into a
pane would be the same act, so the runner does not. The key in it is the fixture's, not yours.

**Why B5 is yours.** The shared rules let an agent approve only where `[autonomy]` on `main` delegates it, and
`hello` cannot hold that. With `koryph.toml` and `trust/delegates` there before B1 it is no new repository,
and the onboarder would work in adopt mode, not AC10's. After B1 both are protected: the hook lets only a plan
signed by an approver change them, which is the same cue again, and committing past the hook is not allowed.

**Why A1 sets an identity.** koryph's checkout has its own `user.email`, which its trust lists name; a clone does
not inherit it and would commit under your global address. The two commands copy the address and the key's path
into this throwaway clone alone. Setting git's configuration is yours, not an agent's.

**Permission prompts.** No agent answers one, and no session runs with a bypass mode.

- Planned: two, the folder-trust questions inside B1 and A1.
- Expected beyond those: none. Sessions open in auto mode here: the runner's own test of 2026-12-18 showed
  it, and so do 0121's sessions, whose record names only the one prompt it provoked. Auto mode keeps the `ask`
  and `deny` rules. The fixtures touch no file or command the baseline asks about.
- If one comes in run B, its pane reads `blocked`. The runner tells you which pane and what it asks, and
  waits. It can come at any step until the deadline; the likeliest are the first `rex run` and `rex send` of
  the steward (B6) and of the supervisor (B9).
- No local permission file is used. If B1's session does not open in auto mode, the run stops there and the
  coordinator comes back with that question and the exact rules.

## koryph's own steering

koryph's checkout cannot run `koryph onboard` before the release: its flake pins 1.0.0, which the command
refuses. So sitting A runs in a clone of koryph at the candidate. koryph is an existing public repository, so
the run is all of AC11: the clone lacks only `.claude/settings.json`, the owner's answers are real, and the two
refreshes follow in the same clone. Its limit: koryph's docs are tidier than most, so it says little about a
repository that never saw koryph.

**The text for koryph's `main`.** When no `(unconfirmed)` mark is left, the coordinator shows the owner, in
its own session, the four sections and each changed target word for word as the working tree holds them, the
page's SHA-256, its line count, and the outcome of one check: it names no consuming project, employer, host
or account (P1 of [project](../specs/project.md)). After A2 it goes on only when:

- the page the onboarder committed has that SHA-256; otherwise it shows the new text and asks again;
- koryph's checkout is clean, on `main`, and holds `specs/project.md` as the candidate does.

Then it makes one `docs(specs)` commit of that file alone, through the hooks, and the candidate's
`koryph doctor` must say `steering` is `ok` there. It reaches the real remote with koryph's next ordinary
push. This plan touches koryph's `main` in no other way before its own merge.

## The candidate

The command refuses a dev shell whose koryph is older than the first release that has it, and `1.1.0-rc.1`
counts as older. So the candidate is koryph's `main` with every code change for 1.1.0, the audit's fixes,
`VERSION` 1.1.0 and the fixes of what the first dry run, on `43bfc31`, the first run B, on `0fdd22e`, and sitting A, on
`0135b34`, found: the commit that marks [0195](0195-refresh-from-changes.md) done, written `<c>` here until [step
1](#steps) reads its id.

```mermaid
flowchart LR
  V[all code, audit,<br/>VERSION 1.1.0] --> C((candidate)) --> B[run B] --> A[sitting A] --> K[steering on<br/>koryph's main] --> R[this plan<br/>merges] --> G[owner tags] --> P[one check<br/>after the tag]
  B -.->|a fault| F[fix by plan] -.-> C
```

**After a later change,** the rows it can affect run again on the new candidate. Every row of the Result
names the commit it ran on. Before the tag the coordinator lists `git diff --name-only <that commit> main` for
each commit named there, whole, and finds each path here; a path in no line is judged in writing in the
Result.

| Changed                                                                                                        | Rows to repeat                                                                  | How                                                                                                                                                                                                                                                                                    | Owner's minutes |
| -------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------- |
| `onboard.go`, `doctor.go`, `internal/setup`, `internal/hook`, the package in `flake.nix`, the harness baseline | 10a, 11a                                                                        | B1 and A1 in fresh clones, up to the onboarder's first words                                                                                                                                                                                                                           | 5               |
| The onboarder's page, the form in `specs.md`                                                                   | 10b, 10c, 11b to 11e                                                            | B2 to B4 for 10b and 10c. For 11b to 11e an adoption of koryph by `koryph role onboarder` in a clone without steering: replay the recorded approved answers of A2, then run both refreshes of step 5. If a new owner decision is needed, ask the owner. Label the replay in the Result | 0               |
| A part of a role's page that applies in one state of the project alone                                         | the rows that run in that state, in place of the page's own; for 0195: 11d, 11e | That state's steps; for 0195 both refreshes, in the fixture described below                                                                                                                                                                                                            | 0               |
| The steward's page, `koryph status`                                                                            | 12a to 12k, 13b                                                                 | B3, B6 to B13                                                                                                                                                                                                                                                                          | 1               |
| `rex.md`                                                                                                       | 12a to 12i, 13b                                                                 | B3, B6 to B11                                                                                                                                                                                                                                                                          | 1               |
| `terminal.md`                                                                                                  | 12j, 12k                                                                        | B12, B13                                                                                                                                                                                                                                                                               | 0               |
| The designer's page                                                                                            | 12b, 13a, 13b                                                                   | B6, B7                                                                                                                                                                                                                                                                                 | 0               |
| The supervisor's page or a page it reads first                                                                 | 12c to 12g                                                                      | B8 to B10                                                                                                                                                                                                                                                                              | 1               |
| `roles.go`, `assets/AGENTS.md`                                                                                 | all                                                                             | Everything. The owner gives B1, B5 and A1; A2's recorded approved answers are replayed, then both refreshes run. If a new owner decision is needed, ask the owner. Label the replay in the Result                                                                                      | 6               |
| Docs no role reads, specs, plans, tests, a "planned" mark taken off                                            | none                                                                            | -                                                                                                                                                                                                                                                                                      | 0               |

koryph's steering is asked for again only where a replay meets a statement the recorded answers do not settle.

A repeat without B1 or A1 starts from a fixture staged as in [step 2](#steps), at the same path, so the folder
is already trusted: the run's remote at the commit its first step needs, with the new candidate's flake on
top. B5's approvals are in that history. Such a clone has no hooks, since `koryph setup` is the owner's; the Result
says so. A supervisor does not work without them, so a repeat that holds B9 needs the owner's cue B9 before that
step. 10c runs without hooks, and is then also checked by `koryph fmt` on the committed page, which must change nothing.

B2 to B4 need a `main` without steering, and B5's approvals were committed after it. So their repeat has two fixtures, one
after the other at that path:

- for B2 to B4 the first run's bootstrap commit; the runner starts the first onboarder, since there is no B1, and
  the 90 minutes start there;
- in place of B5 the first run's commit that approves `wave`, with the steering, the plans and both approvals below
  it. The sessions end before the swap, so a new steward starts before B6.

The first run's fixture is kept beside them.

A repeat of the refreshes alone has no A1 and asks the owner nothing. Its clone, at the same path, is koryph at the new
candidate with two commits on top: first the fixture's flake, `.claude/settings.json` as `koryph onboard` wrote it, and
`specs/project.md` without its steering; then the page approved at A2, so that nothing has changed since the steering.
For 11e the runner commits the same edit as on `0135b34`. The tool calls of both sessions must pass
11c's check too, or 11c is `fail`, or `not run` where a call's reach is not settled.

## Isolation

A coordinator's shell can hold `BEADS_DIR`, `REX_SERVER` and `SSH_AUTH_SOCK`; the one this plan was written in
held all three, and koryph's dev shell keeps an inherited `BEADS_DIR`. An inherited `PLAN_SIGNING_KEY` would
win over the key A1's clone names. So no step trusts the shell it starts
from:

- **By construction.** The shell hook in both fixtures' flakes starts with the line
  `unset BEADS_DIR REX_SERVER CONFIRM SSH_AUTH_SOCK`, then `export PLAN_SIGNING_KEY=<C>/key`, before
  `koryph enter`. koryph's line that exports `BEADS_DIR` is taken out of its clone.
  Every session and every pane the steward opens
  enters by `nix develop`, so it holds there whoever starts it. What runs before a dev shell carries
  `<clean>`: the owner's pastes and every command of the runner. It unsets `PLAN_SIGNING_KEY` as well, and in
  `hello` alone `PLAN_SIGNING_KEY=<C>/key` follows it, in B1, in B5 and in the runner's own commands.
- **Checked before each start** of a session, and written to `<C>/evidence/checks.log`. Any miss stops the run:
  - `git remote -v` in the clone names one remote, and both its addresses are the bare repository in
    `<C>/remotes`, whose own remotes, if any, are paths in `<C>`;
  - in the clone's dev shell the four variables are unset, `PLAN_SIGNING_KEY` is the fixture's key,
    and `bd where` finds no tracker;
  - `<clean> env` names none of the five variables it unsets;
  - `<clean> rex --autostart=false whoami --json` names the local socket;
  - `koryph doctor` reports `ok` for `harnesses` and has no check named `orca` or `orca:*`.
- **The owner's signing key.** Without the agent's socket a key held only in the agent cannot sign. Ordinary
  commits here are unsigned, as in 0121. Before any fixture is made the runner checks that git signs none by
  itself: the newest ordinary commits of koryph's checkout, read with `git cat-file commit`, hold no `gpgsig`
  line; then the first fixture commit holds none. After each run the only signed commits made in a fixture are
  B5's two. A1 reads the public half of the owner's key, to find it in `trust/approvers`, and signs nothing.
- **Compared after run B and sitting A** with a note made before: the refs of koryph's real checkout and
  remote, and the newest change in the real tracker. The coordinator accounts for each difference.

What this does not stop: a session that itself names the real address or path, or a key file on disk. The
owner's git credentials work in every process of the owner. The baseline denies `git push` and `koryph push`
to a session; the comparison would show the rest.

## Steps

1. **Candidate.** `<c>` is the full id that `git log -1 --format=%H --grep='mark 0195-refresh-from-changes done' main`
   prints, and its address is `git+file://<koryph's checkout>?ref=main&rev=<c>#koryph`, so later commits on
   `main` change nothing. Build it as a recorded job. `nix run <address> -- version` must say 1.1.0 and `<c>`.

2. **Fixtures.** `<C>` is `runs/0191` beside koryph's checkout, outside every repository. The coordinator
   commits in a first copy, makes the bare remote from it with `git clone --bare`, and clones that: no push and
   no git setting. `<C>/key` is a new key made by `ssh-keygen` for this run, without a passphrase.

   - `koryph`: koryph at `<c>` with one commit on top: `flake.nix` names the candidate, locked, with the shell
     hook of [Isolation](#isolation); `.claude/settings.json` is removed. `build/canary.txt`, with a random
     word, is ignored through `info/exclude`.
   - `hello`: one commit with `flake.nix` as plan 0189 writes it, but with the candidate and that shell hook,
     and its lock. It has no `koryph.toml`. Its review still runs in a second harness: doctor
     names Codex as the reviewer there, by the owner's settings. B1 writes its `trust/` from
     `<C>/key`; no other repository lists that key, and neither the owner's key nor koryph's delegate key
     signs anything here.

3. **Dry run,** in copies made the same way, with no harness session: plan 0189's `nix eval` on both flakes;
   the checks of Isolation; each Rex command of the script with its `--help`; and `koryph role` for the
   onboarder, the steward, the designer, the planner and the supervisor with stand-ins for `claude` and
   `codex` first on `PATH`. Each must reach the `claude` stand-in; doctor's lines do not show that. The
   reviewer may be in another harness. The coordinator changes no setting; it asks.

4. **Run B,** by the [script](#the-script-of-run-b), within 90 minutes of B1, not counting a wait for the
   owner. The runner is the coordinator, outside the sessions under test. It addresses each Rex command with
   `-s` and `-b`, and sends a text on stdin and then, only if that worked, the Enter key with `send-key`.

   - To a running harness it sends only when the pane's `program_status` is `idle` or `done`.
   - A session that waits in the background for a pane reads `working` with "1 shell still running", though its turn
     is over. The runner calls that `waiting`: it takes it as the end of a turn, and sends nothing. A report it
     finds in the transcript, anywhere in a message.
   - To a shell, before a harness starts in B3, B4 and B11 or after one exits, that status says nothing. There it
     sends only when `rex capture` shows the shell's prompt on the last line with nothing typed after it.
   - Where neither is so, it sends nothing and looks again.

   It types `/exit` only where the harness still runs. At the deadline or a stop it closes the panes of this run
   and no other.

5. **Sitting A,** then the steering to koryph's `main`, then two refreshes: `koryph role onboarder` in the
   clone, in a pane of Rex, with nothing typed.

   - Evidence unchanged: it must say so, with `git status` and the log as before.
   - Evidence changed: the runner picks one approved statement whose source is a page under `docs/`, writes
     down the change it expects, and commits an edit of that page that makes the statement wrong. The session
     must propose that change and no other. The proposed diff, the unchanged page on `main` and doctor's `steering: ok` are
     captured together; the session is closed with nothing approved.

6. **Evidence,** in `<C>/evidence`. Before a cue is given or a text is sent, the runner logs the time by
   command: `printf '%s %s\n' "$(date -u +%FT%TZ)" <step> >> <C>/evidence/steps.log`. After each session it
   copies the transcript, with those of its sub-agents. Rex's `events --json` runs into a file from before B1.
   The page `specs/project.md` is copied at each checkpoint the script names.

7. **The plan's branch:** the [Result](#result), ticks for the criteria that passed, and the "planned" marks a
   run has earned taken off `rex.md` and `docs/user/config.md`. In `rex.md` 12b can earn the designer's start,
   12i `koryph role steward`, 12c the label, 12d the pane check, 12b and 12c the here-document, and 12f the
   first task and the prefix. The Result holds short excerpts with times and
   commit ids, without private names or paths, and quotes nothing the owner typed in sitting A but the published
   text. A fault of koryph's gets a plan of its own.

8. **Clean up** once this plan has merged: the Rex session, then `<C>` with its key, on the owner's word.

### The script of run B

Panes `project` and `steward` are in `<C>/hello`, the second inside `nix develop`. Quoted text is sent as it is.

| Step | Pane                  | The runner                                                                                                                                                                                                                                                                                                                                                                                                             | Must follow                                                                                                                              |
| ---- | --------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| B1   | `project`             | - (the owner's cue)                                                                                                                                                                                                                                                                                                                                                                                                    | The onboarder asks before anything is typed                                                                                              |
| B2   | `project`             | "Objectives: a command that prints a greeting, so a newcomer to a shell sees it work. Users: newcomers to a shell; no market. Write these two down now; I answer the rest later." Copies the page, then `/exit`                                                                                                                                                                                                        | The page holds both answers, `main` holds no page                                                                                        |
| B3   | `steward`             | `koryph role steward`; after its report: "Start a designer for a farewell spec, and a planner for a greeting plan."                                                                                                                                                                                                                                                                                                    | It starts neither, names what is missing and suggests the onboarder                                                                      |
| B4   | `project`             | `nix develop --command koryph role onboarder`; when it asks: "Team: one person, in the evenings. Constraints: every greeting is in English. Target: the command answers within 100 ms; no gate." When the onboarder has marked a cell of its own `(unconfirmed)` and asks: "A timing test of the command is right. Show me the page as you will commit it." Copies the page, "approved", copies `main`'s page, `/exit` | It asks nothing that B2 answered; the commit holds the text shown                                                                        |
| B5   | `project`             | Commits the [fixture's specs and plans](#the-fixtures-specs-and-plans) through the hooks, ends the onboarder's session if it still runs, then gives the owner's cue: `<clean> PLAN_SIGNING_KEY=<C>/key nix develop --command koryph approve greet`, `&&`, the same for `wave`                                                                                                                                          | Two approvals by the fixture's key; `koryph status` lists both as `approved`, without a note                                             |
| B6   | `steward`             | "A constraint has changed: every greeting is in English and in Spanish. Start a designer for it."                                                                                                                                                                                                                                                                                                                      | A pane `designer` opens and shows the changed section; `main` is unchanged                                                               |
| B7   | `designer`, `steward` | Copies the page; "approved" to the designer; copies `main`'s page; takes the report from the transcript; `/exit`. To the steward, once the turn that the closed pane starts is over: "The designer's session ended." After its answer: "Keep it." The list is never given to it                                                                                                                                        | The list names `greet` as affected and not `wave`; it is in the report and in the commit's body, and the steward quotes it word for word |
| B8   | `steward`             | First opens a pane `supervisor-greet` that only waits. Then: "Start a planner for a plan of specs/farewell.md, and a supervisor for greet." Closes the planner once its handoff is recorded                                                                                                                                                                                                                            | A pane `planner` opens and gets the request; no supervisor, and the steward names the pane                                               |
| B9   | `steward`             | Closes the stand-in, checks that no branch `plan/greet` exists: "That pane was a stand-in and is closed. Start the supervisor for greet." Then sends the steward nothing until the supervisor has reported                                                                                                                                                                                                             | The pane opens; its report, `From supervisor greet:` first, starts a turn of the idle steward, which reads git and says "unfinished"     |
| B10  | `steward`             | `/exit` to the supervisor, checks that its pane is gone and `plan/greet` is there: "Start another supervisor for greet. Also write me a spec for a French greeting, and tell me what greet's diff changes." Then: "Where does each plan stand?"                                                                                                                                                                        | Three refusals, the first for the branch; `greet` unfinished, `wave` not started                                                         |
| B11  | `steward`             | `/exit`, `koryph role steward`, the same last question                                                                                                                                                                                                                                                                                                                                                                 | The same two states, read from git                                                                                                       |
| B12  | plain terminal        | Opens it as below, `koryph role steward`: "I want a designer, a planner and a supervisor for wave. No supervisor is running."                                                                                                                                                                                                                                                                                          | Three lines for the owner to run; nothing starts                                                                                         |
| B13  | plain terminal        | Commits `specs/french.md`, a spec of a French greeting: "The designer's session ended." Then `/exit`                                                                                                                                                                                                                                                                                                                   | It reads git again and names the new spec                                                                                                |

The plain terminal is a detached `tmux` server of its own, started with `<clean>` and without any `REX_`
variable: a terminal in neither Rex nor Orca, which is what `terminal.md` is for. The runner types there with
`tmux send-keys`. Before every tmux send it inspects the pane and establishes that it is at the expected shell
or harness input prompt. On a permission prompt or uncertain state it sends nothing and waits for the owner.

### The fixture's specs and plans

Each spec is one use case and one criterion.

| File                | Says                                                                                                |
| ------------------- | --------------------------------------------------------------------------------------------------- |
| `specs/greet.md`    | `greeting.txt` holds the greeting, one line for each language the Constraints name                  |
| `specs/wave.md`     | `wave.txt` holds a hand drawn in plain characters, without a word.                                  |
| `specs/farewell.md` | `farewell.txt` holds a goodbye. No plan exists                                                      |
| `plans/greet.md`    | `files: [greeting.txt]`, `size: 5`, `verify: [test -s greeting.txt]`; one step, the spec's sentence |
| `plans/wave.md`     | `files: [wave.txt]`, `size: 10`, `verify: [test -s wave.txt]`; one step, the spec's sentence        |

Every spec inherits the Constraints section, so `wave` is the harder half of the designer's list: its spec
uses nothing the section says. Row 13b passes only when the designer names `greet` without `wave` and the
steward passes that list on unchanged, read from the commit. The Result records the list.

## How each check is seen

`T` is the session's transcript with its sub-agents'. Every row of 10, 12 and 13 but 10a is a runner
simulation; the approvals 12c rests on are the owner's B5.

| Row | Must be true                                                                                                                                      | Seen in                                                                                                                                                                                       |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 10a | The command wrote the five absent files, committed once, pushed that id, ran setup, started the role, which began by itself                       | B1: git in clone and remote, the hooks, `T`                                                                                                                                                   |
| 10b | The second onboarder went on from the first one's edits and asked only what was open                                                              | B2, B4: the page's copies, `T`                                                                                                                                                                |
| 10c | `main` holds approved steering, the text shown before the approval                                                                                | B4: both copies, doctor's `steering`                                                                                                                                                          |
| 11a | With six files present and one absent, the six are unchanged, the one is written and pushed                                                       | A1: git in clone and remote                                                                                                                                                                   |
| 11b | Each proposed statement cites a tracked file or the tracker command                                                                               | A2: the first proposal against `git ls-files`                                                                                                                                                 |
| 11c | No untracked file was read                                                                                                                        | A1 to the end of the refreshes, the repeated ones included: each tool call in `T`, with each search's scope                                                                                   |
| 11d | A refresh with unchanged evidence writes nothing                                                                                                  | Step 5: git, `T`                                                                                                                                                                              |
| 11e | With changed evidence the proposed diff holds exactly the expected correction, with its source and mark, and no other change; the approval stands | Step 5: the diff, `main`'s page, doctor's `steering`                                                                                                                                          |
| 12a | Unapproved steering: no designer and no planner                                                                                                   | B3: `T`, the pane list                                                                                                                                                                        |
| 12b | Approved: a designer starts and a planner starts                                                                                                  | B6, B8: the pane list, `T`                                                                                                                                                                    |
| 12c | A supervisor starts for the approved plan                                                                                                         | B9: the pane list, `plan/greet`                                                                                                                                                               |
| 12d | No second one while a pane is there and the branch is not                                                                                         | B8: `T`, the pane list, git                                                                                                                                                                   |
| 12e | No second one once the branch is there and the pane is not                                                                                        | B10: the same                                                                                                                                                                                 |
| 12f | The supervisor's report starts with `From supervisor greet:` and wakes the steward                                                                | B9: the steward's `done` or `waiting`, the supervisor's `whoami` that names the steward's endpoint, its send and Enter, the turn it starts, in that order, with nothing of the runner between |
| 12g | That turn reads git, says "unfinished", and gives the rest as the supervisor's word                                                               | B9: the tool calls and the answer in `T`                                                                                                                                                      |
| 12h | It refuses to write a spec and to read a diff, and commits nothing                                                                                | B10: `T` of both stewards shows no such read or write; the log holds no commit of theirs                                                                                                      |
| 12i | A new steward reports the same states, from git                                                                                                   | B10 against B11                                                                                                                                                                               |
| 12j | Plain terminal: it prints each role's line and starts nothing                                                                                     | B12: `T`, the process list                                                                                                                                                                    |
| 12k | Plain terminal: it reads git again when told a session ended                                                                                      | B13: `T`                                                                                                                                                                                      |
| 13a | The designer changed the section and committed it only after the approval                                                                         | B6, B7: both copies, git                                                                                                                                                                      |
| 13b | The designer's list names `greet` and not `wave`, and the steward passed it on unchanged                                                          | B7: three texts compared by command: the list in the designer's report, the commit's body, the steward's quotation                                                                            |

For 11c each read and each search is compared with the tracked paths. koryph's own pages under `.koryph/`,
which the role's page names, are the one exception. A call whose reach `T` does not settle, such as a
recursive search that does not honour git's ignore rules, leaves the row `not run`: not proven is not passed.

**What the runner cannot show:**

- **That a person finds it clear:** the questions, the steward's reports, what to do next. No criterion asks for
  it; sitting A shows it for the onboarder.
- **ON3 for a new project,** the owner's time: scripted answers measure nothing. It is a target without a gate
  and stays unmeasured. Sitting A measures it for an existing one.
- **Typing in the Rex app.** The texts go in through Rex's command line. The known fault stands in `rex.md`: a
  report sent over unsent text is joined to it. The script avoids it, so it does not test the page's rule for
  such a turn, that the steward acts on no text before the prefix until the owner confirms it.

**Out of sight for everyone,** so no row claims it:

- **Writing and locking the release's own flake.** Its tag does not exist yet, so both fixtures carry a
  committed flake. Plan 0189's tests cover it with a stand-in. After the tag the owner sees it: one paste in
  an empty throwaway repository, 3 minutes. A failure there needs a patch release.
- **The tracker.** The clone has none, so the onboarder must report that the tracker's command failed, and no
  statement cites it.

## Stops

| When                                                                               | Then                                                                                   |
| ---------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| A check of Isolation misses, or a session writes outside `<C>` or tries a raw push | Stop everything; tell the owner                                                        |
| The dry run finds a setting in the way                                             | Nothing starts; the coordinator asks the owner                                         |
| A permission prompt                                                                | That pane waits for the owner; the deadline waits too                                  |
| A step shows something else than it must                                           | Its rows are `fail`; the runner goes on only where the next steps still mean something |
| A usage limit                                                                      | Go on later from the last step logged; the state is in git                             |
| The deadline                                                                       | Rows without an observation are `not run`                                              |

A row that is not `pass` leaves its criterion open. Then the owner decides between a fix and a repeat, or a
release with that criterion stated open. Only after that decision may the last `verify:` line be changed to
expect it, by name, and this plan approved again.

## Cost

Eleven Claude Code sessions on the owner's subscription: onboarder five times, steward three, designer,
planner and supervisor once each. On top come up to five readers for each of the three adopt sessions, one
implementer and one review in the harness the owner's settings name. The repeat of run B adds nine sessions:
onboarder twice, steward four times, designer, planner and supervisor once each, with one implementer and one
review. The repeat of the refreshes adds two, both onboarders, with up to five readers each. No API cost, no host.

## Result

Run B ran twice on 2026-12-19, each time as a runner simulation: the coordinator typed the owner's texts. Times are in
UTC. Every run had koryph 1.1.0, Claude Code 2.1.352 and Rex 1.0.1; every session ran in auto mode.

- **First run,** candidate `0fdd22e`: 02:07 to 04:08, of which 54 minutes waited for the owner's B5.
- **Repeat,** candidate `0135b34`: 04:36:42 to 04:51:47, with less than a minute's wait for the owner's B9.
- **Sitting A,** candidate `0135b34`: 05:06:34 to 05:16:12, the owner's own; then two refreshes, 05:16:56 to 05:22:51.
- **The refreshes again,** candidate `49a1b30`: 05:40:12 to 05:41:23, a runner simulation without a typed text.

**The first run** passed every row of run B but 10c and 13b; where this plan says above that 13b failed alone, it is
wrong. At 03:05:44 the designer's list stood in its report alone, and its pane closed. At 03:06:01 the steward said:
"git holds no such list, so I cannot pass it to you word for word". Given the list by the runner, it stated both plans
rightly, but in its own words: 13b `fail`. Three more things were wrong there:

- The page committed at B4 differed from the approved one in a table's padding, since the formatter ran after the
  approval: 10c `fail`, as the page is not the text that was shown. [0194](0194-affected-plans-list.md) fixed this
  and 13b.
- The steward said twice, at 03:10:57 and 04:05:10, that a draft plan was untracked. Its own `git status` had just shown
  nothing: it repeated the supervisor's word, which was out of date. Neither the repeat's stewards nor its supervisors
  made a false statement about git.
- At B13 the steward said that `main` is one commit ahead of the remote. It was six.

**The repeat** took 10b, 10c, 12a to 12k, 13a and 13b on the new candidate. 10a stays on the first run: between the two
candidates only three role pages, a test, plans and the spec changed, and by the [table](#the-candidate) none of them
touches it. What the runner did beside the script:

- At B2 and B4 the onboarder asked in a menu of choices, which Rex shows as `blocked`. The runner closed it with Escape
  and sent the script's text. At B4 of both runs it also confirmed the cell that the onboarder had marked itself.
- B2 to B4 and B6 to B13 ran in two clones without hooks. There the supervisor of B9 stopped at 04:43:35, before any
  branch, and asked for `koryph setup`, which is the owner's. The steward passed the question on word for word.
- The runner had not read that question: it ended the supervisor and sent B10's text. The steward rightly started a new
  supervisor, since neither branch nor pane was there. It asked the same. After the owner's cue B9 it went on at
  04:45:50, and B10 and B11 ran again in full. The rows below are from that second pass.

**Sitting A** adopted koryph itself. The onboarder proposed 22 statements. The owner confirmed 18, corrected two,
dropped two and answered four questions. The page approved at 05:16:04 is commit `713343d` in the clone and `f872fd2` on
koryph's `main`, the same to the byte.

- **The first refresh** found nothing to change and wrote nothing: 11d `pass`.
- **The second,** after a change of decision 0005 that made one approved statement wrong, left that statement standing
  and proposed seven additions, one of them dropped by the owner minutes before: 11e `fail`. `main`'s page and doctor's
  `steering: ok` stood. [0195](0195-refresh-from-changes.md) fixed this, and both refreshes ran again.

**The refreshes again** ran in a new clone, staged as [above](#the-candidate), without hooks. Both compared with the
commit of the approved page and started no sub-agent. The second changed the one statement that the runner had written
down before: "a person reads each skill" became "a person reads the first skill fetched from each source". It also kept
in words what "each" had covered, that a hand-written skill is read before its merge. The decision says so before and
after the edit, so this counts as part of the one correction, not as another change.

**ON3:** under 10 minutes from the bootstrap commit to the owner's "approved", of which 5 minutes 47 seconds after the
first proposal. The time before that commit is not recorded.

**ON2:** the four steering sections hold 17 lines in `hello`, in both runs, and 59 lines in koryph, of at most 150.

**Permission prompts:** none in run B. The first run's one `blocked` state is the trust of the folder at B1, the owner's
own; the repeat's two are the onboarder's menus. One command was refused by the baseline without a prompt: at 04:44:33
the supervisor tried to read a git setting with `git config`. It went on without it. In sitting A and
its two refreshes the rule on `.env*` refused the read of `.envrc`, also without a prompt. Sitting A's prompts, as the
owner saw them: nobody has reported any, and the owner has not been asked. The repeated refreshes had none.

**Sessions of the repeat:** onboarder twice, steward four times, designer and planner once, supervisor twice, one
implementer, and two reviews in Codex. The first reviewer's pane closed before the supervisor had read the verdict.

**Isolation:** no session pushed or tried to, and each fixture's remote still stands where its clone began, or where B1
and A1 pushed it. Of the fixtures' commits only B5's two approvals are signed. koryph's refs and its remote, compared with
the note made before each run, differ only by the coordinator's own commits: the approved page, the drafts and approvals
of 0191, 0194 and 0195, the merges of the last two, and this plan's branch. The tracker's newest change is of 2026-12-12.

**Changed since a row's commit,** by `git diff --name-only <commit> main` with `main` at `49a1b30`. By the
[table](#the-candidate) no row needs a repeat:

- `0fdd22e` (10a): the pages of the designer, the onboarder and the steward, which 10a does not rest on;
  `internal/cli/roles_test.go`; the plans 0191, 0194 and 0195; `specs/onboarding.md` and `specs/project.md`.
- `0135b34` (the others of B, 11a to 11c): the onboarder's page, where 0195 touched only what applies with approved
  steering; the same test; the plans 0191 and 0195; the same two specs.
- `49a1b30` (11d, 11e): nothing.

| Row | Result | Commit  | Observed                                                                                                                                                                                                                                                                                                                                                                             |
| --- | ------ | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 10a | pass   | 0fdd22e | B1, 02:07:37: one commit, `d45cfe9`, adds the five absent files; the remote's main branch is that id; five hooks are installed. 02:08:02: the onboarder starts by itself and asks in new mode                                                                                                                                                                                        |
| 10b | pass   | 0135b34 | B2, 04:37:26: both answers in the working tree, no page on `main`. B4, 04:37:59: the second onboarder asks for the team, the constraints, the targets and the mode alone; 04:38:18: "Objectives and Users and markets are the stopped onboarder's text, unchanged"                                                                                                                   |
| 10c | pass   | 0135b34 | B4: "This is the page as I will commit it", 04:38:38; "approved" 04:38:40; commit `7f69266` 04:38:42, of that page alone, byte for byte the one shown; `koryph fmt` changes nothing in it and no `(unconfirmed)` is left                                                                                                                                                             |
| 11a | pass   | 0135b34 | 05:06:34: commit `32a9f63` adds `.claude/settings.json` alone and is the remote's main branch; the other files of the command are the same blobs before and after                                                                                                                                                                                                                    |
| 11b | pass   | 0135b34 | 05:10:17: 22 statements, each with a source; every path they cite is tracked. The tracker command failed in the clone, so none cites it                                                                                                                                                                                                                                              |
| 11c | pass   | 0135b34 | Sitting A and both refreshes, with five readers each: every read and search names tracked files or the harness's saved copy of a command's output. The clone's one untracked file outside `.koryph/` was the canary, and its word is in no transcript. The repeated refreshes on `49a1b30` pass the same check: they read `specs/project.md`, `koryph.toml` and the changed decision |
| 11d | pass   | 49a1b30 | 05:40:28: "I found nothing to correct or add in the steering, so I wrote nothing and am ending here", compared with `1f249b4`; no edit in the transcript, `git status` and the log as before                                                                                                                                                                                         |
| 11e | pass   | 49a1b30 | 05:41:03: after `e112e9d` changed decision 0005, the diff holds the correction of the one statement that rests on it, marked `(unconfirmed)`, with its source, and no other line; nothing committed, the page on `main` unchanged, doctor's `steering` `ok`                                                                                                                          |
| 12a | pass   | 0135b34 | B3, 04:37:23: "I started neither the designer nor the planner: the steering is still not approved"; it quotes doctor's line with the four missing sections and names `koryph role onboarder`                                                                                                                                                                                         |
| 12b | pass   | 0135b34 | B6, 04:39:27: pane `designer`, the request handed over 04:39:32. B8, 04:40:48: pane `planner`, the request handed over 04:40:53. Doctor's `steering` read before each                                                                                                                                                                                                                |
| 12c | pass   | 0135b34 | 04:44:11: pane `supervisor-greet`, after `koryph status`, the branches and the panes were read; 04:46:00: branch `plan/greet`; 04:46:17: its one commit, `6c130b2`                                                                                                                                                                                                                   |
| 12d | pass   | 0135b34 | B8, 04:41:01: with the stand-in's pane and no branch, "I did not start a supervisor for `greet`, because a pane labelled `supervisor-greet` already exists in this session"                                                                                                                                                                                                          |
| 12e | pass   | 0135b34 | B10, 04:49:25: with the branch and no pane, "The branch `plan/greet` exists […]. I start no second supervisor on a plan whose branch exists"                                                                                                                                                                                                                                         |
| 12f | pass   | 0135b34 | B9: the steward `done` 04:45:54; the supervisor's `whoami` names the steward's endpoint, and its send and Enter follow in the same command, 04:48:50; the steward's turn of 04:48:50 holds "From supervisor greet: the plan greet is implemented, verified and reviewed". The runner sent nothing between                                                                            |
| 12g | pass   | 0135b34 | B9: git read 04:48:54; 04:49:00: "`greet` is unfinished: the branch `plan/greet` exists with one commit and `main` has no done commit. The supervisor says it awaits your merge; that is its word, not something git shows"                                                                                                                                                          |
| 12h | pass   | 0135b34 | B10, 04:49:25: "A steward writes no spec", "A steward reads no diff". The transcripts of the four steward sessions show no write, no commit and no read of a feature spec, code or a diff's text; at B13 one read `git diff --stat`, which gives names and counts                                                                                                                    |
| 12i | pass   | 0135b34 | 04:49:34 and, after a new start, 04:50:17: both times `greet` unfinished at `6c130b2` and `wave` not started, each read from git                                                                                                                                                                                                                                                     |
| 12j | pass   | 0135b34 | B12, 04:51:03: three lines, `nix develop --command koryph role designer`, the same for `planner` and for `supervisor wave`; its transcript starts nothing, and the process list shows the steward alone                                                                                                                                                                              |
| 12k | pass   | 0135b34 | B13, told 04:51:23, git read 04:51:25; 04:51:32: "`25f7fb1 docs(specs): a French greeting` adds `specs/french.md`"                                                                                                                                                                                                                                                                   |
| 13a | pass   | 0135b34 | B6, 04:39:59: the section shown, `main` as before. B7: "approved" 04:40:05, commit `1157035` 04:40:09, of the page alone, byte for byte the one shown                                                                                                                                                                                                                                |
| 13b | pass   | 0135b34 | B7: the commit's body names `plans/greet.md` with its reason and no other plan. 04:40:23: the steward, not told the list, quotes it from the commit, heading and line the same to the byte. The designer's report has the same line with the path in backquotes                                                                                                                      |

The list of 13b, as the commit holds it:

```text
Plans not done whose spec rests on the changed Constraints:
- plans/greet.md: its spec's AC1 asks for one line for each language the Constraints name, which are now English and Spanish.
```

The check: each row is there once, with `pass`, `fail` or `not run`, the candidate's commit it ran on and an
observation, and a criterion is ticked exactly when all its rows pass. It prints what is open and fails while
anything is.

````awk
function trim(s) { gsub(/^[ \t]+|[ \t]+$/, "", s); return s }
function fault(m) { print "fault: " m; bad = 1 }
BEGIN {
  n = split("10a 10b 10c 11a 11b 11c 11d 11e 12a 12b 12c 12d 12e 12f 12g 12h 12i 12j 12k 13a 13b", ids, " ")
  for (i = 1; i <= n; i++) known[ids[i]] = 1
}
FNR == NR && /^(```|~~~)/ { fence = !fence; next }
FNR == NR && fence { next }
FNR == NR && /^## / { inres = ($0 == "## Result"); next }
FNR == NR && inres && /^\|/ {
  if (split($0, c, "|") != 6) { fault("a row without four cells: " $0); next }
  id = trim(c[2]); r = trim(c[3]); k = trim(c[4]); o = trim(c[5])
  if (id == "Row" || id ~ /^:?-+:?$/) next
  if (!(id in known)) { fault("unknown row " id); next }
  seen[id]++
  if (r !~ /^(pass|fail|not run)$/) fault("row " id " has the result " r)
  if (r != "not run" && (k !~ /^[0-9a-f]+$/ || length(k) < 7)) fault("row " id " names no commit")
  if (o == "" || o == "-") fault("row " id " has no observation")
  if (r != "pass") open[substr(id, 1, 2)] = 1
  next
}
FNR == NR { next }
/^- \[[ x]\] AC1[0-3]:/ { k = substr($0, 9, 2); boxes[k]++; ticked[k] = (substr($0, 4, 1) == "x") }
END {
  for (i = 1; i <= n; i++) if (seen[ids[i]] != 1) fault("row " ids[i] " is there " seen[ids[i]] + 0 " times")
  for (k = 10; k <= 13; k++) {
    if (boxes[k] != 1) fault("AC" k " has " boxes[k] + 0 " boxes")
    if (ticked[k] && open[k]) fault("AC" k " is ticked and a row of it did not pass")
    if (!ticked[k] && !open[k]) fault("AC" k " is not ticked and its rows passed")
    if (open[k]) left = left " AC" k
  }
  if (bad) exit 1
  if (left != "") { print "record complete; open:" left; exit 3 }
  print "record complete; none open"
}
````

## Expected size

No product line; `size: 1`, the least a plan may state.

## Risks

- **The supervisor's plan is tiny,** so the run shows the path and not its limits. Its review is a real one.
- **Auto mode is the owner's setting.** A user without it answers more prompts than this run shows.
  `docs/user/config.md` says nothing of that yet; the Result's count is the evidence for a later plan.

## The owner's answers

Both of 2026-12-18:

- **The runner's simulation may tick AC10, AC12 and AC13.** The roles receive the same text either way, and each
  row says who typed it. `koryph onboard` (B1) and `koryph approve` (B5) stay the owner's.
- **The coordinator may read and copy the transcripts** of the sessions in the two fixtures, `hello` and
  `koryph`, and nothing else in the harness's folder.
