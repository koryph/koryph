---
issue: none
spec: specs/onboarding.md
status: approved
size: 20
files:
  - assets/docs/orca.md
  - assets/docs/rex.md
  - assets/roles/designer.md
  - assets/roles/onboarder.md
  - assets/roles/planner.md
  - assets/roles/steward.md
  - docs/decisions/0006-onboarding-steward.md
  - docs/user/config.md
  - internal/cli/roles_test.go
  - internal/roles/roles.go
  - specs/engine.md
  - specs/onboarding.md
  - specs/orca.md
skills: []
verify:
  - make lint
  - make site-build
  - git grep -n 'each runs once and cannot ask' -- docs/user/config.md; test $? -eq 1
  - git grep -n -F -e '- [ ] AC14' -- specs/onboarding.md
  - o=$(go test -count=1 -v -run '^TestRoleStart$' ./internal/cli) || { printf '%s\n' "$o"; exit 1; }; test "$(printf '%s\n' "$o" | grep -cE -e '--- PASS[:] TestRoleStart/(codex|grok)._koryph_role_(onboarder|steward|designer|planner)_')" -eq 16
  - make test
  - nix develop --command koryph doctor
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0197: the roles that talk with the owner, in Codex and Grok

The onboarder, the steward, the designer and the planner must ask the owner. In Codex and Grok `koryph role`
still starts every role once, so they cannot. This plan starts those four in each harness's interactive form.
Every other role starts as today. Spec: onboarding F6, F7 and the stand-in half of AC14; engine UC10 2d.

AC14 stays open and unticked. A later plan makes its recorded runs with the owner. Until then the user docs say
that the form starts and that no recorded run has shown a role at work in it.

## Design

| Harness | The four roles start as                                  |
| ------- | -------------------------------------------------------- |
| Codex   | `codex --sandbox workspace-write [--model M] '<prompt>'` |
| Grok    | `grok --sandbox workspace [--model M] '<prompt>'`        |

- **The first prompt carries the instructions,** as in the run-once form. It is the one way both harnesses have.
  Lost: the instructions are a user's message, not the system prompt, so they weigh less and a compaction may
  shorten them; and the first turn costs a model call. Grok's `--rules` would avoid that for Grok alone. Codex
  has only `-c`, which is deprecated. `--system-prompt` replaces the harness's own prompt.
- **Which roles: a key on the page,** `interactive: true`, beside `write:`. A project's replacement of a page does
  not change it.
- **What the prompt ends with, without a plan.** The onboarder and the steward: their `first:` line. The designer
  and the planner: a line saying that there is no request yet, to read and change nothing, to say they are ready
  and to end the turn. In Claude Code they still get no first turn (AC7). With a plan the prompt ends with the
  task, as today. `koryph brief` prints what it prints today.
- **koryph passes no approval flag.** Codex's sandbox refuses `git commit` and a host's socket. By its
  documentation the model then decides whether to ask the user, if the approval policy lets it; the default,
  `on-request`, does. Passing that flag would override a user's own choice, and in a folder they marked untrusted
  Codex would ask less than they set. So the user's policy stands, and the user page says what `never` costs.
- **Grok.** That its sandbox lets a role commit is inferred from the paths it may write; no run showed it. Its
  own permission mode decides what it asks.
- **Sub-agents.** Both harnesses have them, on by default, and the user can turn them off. Two pages get one
  sentence each for that case. The designer's and the planner's pages name no sub-agent.

## Facts

codex 0.179.0, grok 2.0.21, macOS, 2026-12-19. "Measured" is `codex sandbox -P :workspace <command>`, with an empty
`CODEX_HOME`, in a throwaway repository; no model was called. That this profile equals `--sandbox workspace-write` is
from Codex's documentation, which lists the same protected paths. Grok has no command that runs its sandbox without
a model, so its rows are documentation and source. The public source (1.0.45) is older than the installed program.

| Fact                                                                                                                                            | Source                                                                                                                             |
| ----------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| `codex [OPTIONS] [PROMPT]` and `grok [OPTIONS] [PROMPT]...` are interactive; both take `--model` and `--sandbox`                                | `--help`                                                                                                                           |
| Codex marks `-c` deprecated. `--ask-for-approval` takes `on-request` or `never`; another value is an error                                      | `codex --help`; tried with `--help` after it                                                                                       |
| Without a terminal Grok's interactive form runs once, as with `-p`                                                                              | `grok help`                                                                                                                        |
| Codex's sandbox: a write to a tracked file works; `koryph fmt` exits 0; `koryph doctor` prints the same lines as outside it                     | Measured                                                                                                                           |
| Codex's sandbox: `git commit` fails, `.git/index.lock: Operation not permitted`                                                                 | Measured; [approvals](https://developers.openai.com/codex/agent-approvals-security): `.git` is read-only, in a linked worktree too |
| Codex's sandbox: connecting to a Unix socket is refused; so is `nix develop`, which needs the daemon's socket                                   | Measured                                                                                                                           |
| Under `on-request` the model decides when to ask the user; under `never` it never asks and the failure goes back to it                          | `codex --help`; same page; source `protocol.rs` at `rust-v0.179.0`, where `on-request` is the default                              |
| An explicit `on-request` overrides the stricter policy of a folder the user marked untrusted                                                    | Same page                                                                                                                          |
| Grok's `workspace`: reads everywhere, writes the working directory, `~/.grok` and temp, child network allowed. No protection of `.git` is named | [Grok sandbox](https://docs.x.ai/build/features/sandbox); user guide `18-sandbox.md`                                               |
| Grok's sandbox holds the whole process and cannot be lifted for one command. It goes on with a warning when it cannot apply a built-in profile  | User guide `18-sandbox.md`                                                                                                         |
| On macOS that profile allows all outbound network, Unix sockets included                                                                        | Source: `profiles.rs`; the `nono` 0.53.0 library it uses, `sandbox/macos.rs`                                                       |
| Grok's interactive default asks before a command that is not read-only; `dontAsk` denies it                                                     | User guide `22-permissions-and-safety.md`                                                                                          |
| Under Grok's sandbox an accepted folder trust lasts for that session only                                                                       | User guide `18-sandbox.md`                                                                                                         |
| Codex sub-agents are on by default (`agents.enabled`), start when asked directly and inherit the sandbox                                        | [Codex sub-agents](https://developers.openai.com/codex/subagents)                                                                  |
| Grok sub-agents are on by default; `--no-subagents` turns them off                                                                              | `grok --help`; user guide `16-subagents.md`                                                                                        |

## Steps

Steps 1 and 2 are one commit, steps 3 and 4 one each. Run `koryph fmt` on each changed file.

1. **The start.** In `internal/roles/roles.go`:

   - `rolePage` gains a field; the comment on `First` drops "Claude Code":

     ```go
     	// The turn a session of the role begins with when it is started without a plan.
     	First string
     	// Whether the role talks with the owner, so that Codex and Grok start it in their interactive form.
     	Interactive bool
     ```

   - before `argv`:

     ```go
     // noRequest ends the prompt of a role that waits for the owner's request: in Codex and Grok its instructions are a
     // turn of their own.
     const noRequest = "You have no request yet. Read nothing and change nothing. Say that you are ready and end your " +
     	"turn; the next message is the request."
     ```

   - in `argv`, after the map that gives `cmd`, and `text` in place of the expression in the `return`:

     ```go
     		text := instructions(l.name, l.src, l.s, l.guides, l.versions, l.skills) + l.work
     		if l.page.Interactive {
     			// The interactive form is the harness's own name.
     			cmd[0], cmd[2] = h, ""
     			if l.work == "" {
     				text += "\n" + cmp.Or(l.page.First, noRequest) + "\n"
     			}
     		}
     		…
     		return append(append(argv, strings.Fields(cmd[2])...), text), nil
     ```

   - In `assets/roles/`, `onboarder.md`, `steward.md`, `designer.md` and `planner.md` get `interactive: true`
     under `write: true`.

2. **The tests,** in `internal/cli/roles_test.go`. No new test function.

   - A map `firstTurns` holds the complete first turn of the four roles: the two `first:` lines, and the whole text
     of `noRequest`, written out, for the designer and the planner.
   - `TestRoleStart`: the settings and `models` give `big` to the four roles by name. The auditor and the supervisor
     stay without a model, so they still show that `--model` is left out. For the four, Codex's arguments have no
     `exec` and Grok's no `--single`. The other roles and Claude Code keep their expectations.
   - `TestRoleStart`, the subtest on `koryph brief`: for Codex and Grok it also runs without a plan. The last argument
     equals what `brief` prints and, for the four roles without a plan, a blank line and the complete first turn.
   - `TestRoleProject`, helper `composed`: the same equality, so only the planner's has the first turn after it.

3. **The pages the roles read.**

   - `assets/roles/onboarder.md`, step 4, first bullet, at its end: "Where you can start no sub-agents, read the
     areas yourself, one after another, by the same rules." Step 5 already says "Do it yourself or through one
     read-only sub-agent".

   - `assets/roles/steward.md`, step 7, at its end: "Where you can start no sub-agents, read them yourself, within
     the same limits."

   - `assets/docs/rex.md`, before `## Limits`:

     ```markdown
     ## Codex and Grok

     **Status:** planned: no recorded run has shown one of these roles in either.

     - **Hand over to a designer or a planner there** by the same commands, but not at the first `idle`. Its
       instructions are its first prompt, which tells it to say that it is ready. Hand over only once
       `rex --autostart=false capture -s <S> -b <ID>` shows its reply that it is ready. Without such a reply, or
       when the pane shows a question of the harness, hand nothing over and send the owner to the pane.
     - **When you run in Codex yourself,** its sandbox refuses Rex's socket. Ask through Codex's own approval
       prompt to run the `rex` command outside the sandbox. When Codex cannot ask, tell the owner. Never change
       the sandbox.
     ```

   - `assets/docs/orca.md`, "A role the user's settings run in Codex or Grok runs once" becomes "A role you start
     that the user's settings run in Codex or Grok runs once". `orca-steward.md` already limits its start to
     Claude Code and stays; so does `terminal.md`, where the owner starts each role and types the request.

   - `TestRoleLinks`, its table of sentences, three rows: for `docs/rex.md` "Hand over only once … shows its
     reply that it is ready"; for `roles/steward.md` "Where you can start no sub-agents, read them yourself"; for
     `roles/onboarder.md` "Where you can start no sub-agents, read the areas yourself".

4. **The specs and the user page.**

   - `specs/onboarding.md` F6, from "This holds in Claude Code first" to the end: "In Codex and Grok the
     instructions are the first prompt, so there the designer and the planner are told to wait for the request. The
     user's own approval policy decides what each harness asks. That a role asks, commits and reaches its host
     there: **Status:** planned, until AC14; until then the user docs say that the form starts and that no recorded
     run has shown it."

   - F7, from "It comes with Codex and Grok" to the end: "Codex and Grok have sub-agents unless their user turns
     them off. A run without them: **Status:** planned, until AC14."

   - "What changes elsewhere", the UC10 item: "the interactive start of F6, its use in Codex and Grok marked
     planned". AC14 does not change.

   - `specs/engine.md` UC10 2d: "The onboarder, the steward, the designer and the planner start in their harness's
     interactive form, the first two with a first turn (onboarding F6). That they work so in Codex and Grok:
     **Status:** planned, until the recorded runs of onboarding AC14", with its two links as now. AC11's last
     sentence: "The four roles of UC10 2d start in their harness's interactive form."

   - `specs/engine.md` UC10 1f: "`koryph brief <role> [<plan>]` prints the instructions and any task, not the first
     turn a start adds, and starts nothing."

   - `docs/decisions/0006-onboarding-steward.md`, lines 70 and 71: "The steward in Orca stays planned. The interactive
     starts in Codex and Grok exist; their recorded runs are planned. No page promises either until its recorded run,
     after that release."

   - `specs/orca.md` F6: "`koryph role` runs Codex and Grok once" becomes "`koryph role` runs every role that a
     supervisor starts once in Codex and Grok".

   - `docs/user/config.md`, "Starting a role". The paragraph "Started without a plan in Claude Code …" becomes:

     ```markdown
     Started without a plan, each gets a first turn at the end of its text, so the onboarder asks and the
     steward reports before the owner types.

     The onboarder, the steward, the designer and the planner talk with you, so each starts in its harness's
     interactive form:

     | Harness | `koryph role designer` starts                                                               |
     | ------- | ------------------------------------------------------------------------------------------- |
     | `codex` | `codex --sandbox workspace-write --model '<model>' '<instructions and first turn or task>'` |
     | `grok`  | `grok --sandbox workspace --model '<model>' '<instructions and first turn or task>'`        |

     In Codex and Grok this is the first prompt. Without a plan it tells the designer and the planner to say that
     they are ready and to wait for your request. `koryph brief` prints it without the first turn. koryph tests that
     this form starts; no recorded run has shown a role at work in it, so prefer Claude Code for these four. What to
     expect:

     - **Codex** keeps `.git` read-only and refuses local sockets in this sandbox, so a commit and the steward's
       commands to Rex need your approval. By its documentation the model decides when to ask under the default
       approval policy, `on-request`. With `never` it cannot ask, so these roles can neither commit nor reach Rex.
     - **Grok** applies its sandbox to the whole session and cannot lift it for one command. From its documentation
       we expect that it can commit in the clone, but not in a linked worktree, whose git directory lies outside.
       Your own permission mode decides what it asks. Without a terminal it runs once.
     ```

## What was tried

In a throwaway clone of `main` at `a403eff`, with all four steps applied, `koryph lint`, `TestRoleStart` with the 16
starts of the `verify:` line, `TestRoleProject`, `TestRoleLinks` and `TestBudget` pass. On `main`'s `roles.go` the first
two tests fail. The supervisor stays at 32717 of 32768 bytes. The whole suite ran only on an earlier version of the
change: the bash half of `TestCompletion` failed, as on `main` there, since that shell's bash has no `compgen`. Run
`make test` in the dev shell. The site was not built, and no session of either harness ran.

## Unknowns for the recorded run

1. Whether a designer and a planner stop after the first turn and wait, and invent no request.
2. Whether Codex's model, refused a commit or a Rex command, asks the owner, and the command then works.
3. Whether a Grok role commits in the clone and reaches Rex's socket, on macOS and on Linux.
4. What Rex's `program_status` shows for each harness before, during and after the first turn, and whether
   `capture` shows the answer. `rex.md` relies on `capture` because of this.
5. What each shows in a folder the user has not trusted, and whether the first prompt survives that question.
6. Whether the instructions still hold after the harness compacts a long session.
7. AC14 asks for a run in "one context". Both harnesses have sub-agents, so that run must turn them off: in Grok with
   `--no-subagents`, in Codex with the user's `agents.enabled`. Its plan says how, since `koryph role` passes neither.

## Expected size

17 added product lines, all in `roles.go`, counted on the trial: three for the field and its comments, five for
`noRequest`, nine in `argv`. The first turn in Claude Code (`f0668e4`) took 4 there; this adds a second form for two
harnesses. `size: 20`. Pages and tests do not count.

## Risks

- **A user who set `never` in Codex** gets roles that cannot commit. The user page says so, and the role sees the
  failure and can tell them.
- **Many questions.** In Codex the steward may ask before each host command. The owner may allow the `rex` prefix in
  Codex's own prompt; koryph writes no rule for it.
- **A script that runs one of the four in Codex** to get one answer stops working, since the interactive form needs a
  terminal. `koryph brief <role> | codex exec -` still does that.
- **Flags change.** The tests use stand-ins, so a renamed flag shows only in a run.
