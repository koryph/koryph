---
issue: none
spec: specs/orca.md
status: approved
size: 17
files:
  - internal/engine/roles.go
  - internal/engine/roles_test.go
  - assets/docs/orca.md
  - assets/roles/supervisor.md
  - docs/user/config.md
  - specs/engine.md
  - specs/orca.md
verify:
  - make lint
  - test "$(go test -list '^TestRoleOrca(Reviewer|Page)$' ./internal/engine | grep -c '^TestRoleOrca')" = 2
  - go test -count=1 -run '^TestRoleOrca(Reviewer|Page)$' -v ./internal/engine
  - make test
  - make remote T=test PLATFORM=x86_64-linux
  - make site-build
  - grep -qE '^- \[x\] AC9:' specs/orca.md && grep -qE '^- \[x\] AC15:' specs/orca.md && grep -qF 'reviewer = "job"' docs/user/config.md && grep -qF '](../docs/orca.md)' assets/roles/supervisor.md
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0122: The supervisor's Orca page and a run-once reviewer

A supervisor in an Orca terminal has no instructions for Orca's commands or their pitfalls, and
a reviewer in Claude Code, as the supervisor's sub-agent or started alone by `koryph role`, runs
interactive and never exits by itself, so its verdict cannot be a
[recorded job](../docs/user/jobs.md)'s output. This plan builds the two parts of the
[Orca spec](../specs/orca.md) an agent can build and test without Orca: the page of F18 and F19
(AC9) and the run-once reviewer of F13 (AC15). Orca's recorded runs (AC10 to AC13) are
[plan 0123](0123-orca-recorded-runs.md), which needs this plan merged.

The page is a host page: it names Orca's commands for the actions the supervisor's page already
states, and the supervisor's page links to it in one line outside `Read first:`. This plan
names no other host.

```mermaid
flowchart TD
  K["koryph role supervisor PLAN"] --> C["composed: shared rules, Read first pages, supervisor page"]
  C -.->|"a link, not composed"| O[".koryph/docs/orca.md:<br/>read only in an Orca terminal"]
  K --> A{"orca.reviewer = job?"}
  A -- no --> SA["sub-agents: koryph-implementer, koryph-reviewer"]
  A -- yes --> SB["sub-agents: koryph-implementer only"]
  R["koryph role reviewer PLAN"] --> B{"orca.reviewer = job?"}
  B -- no --> I["Claude Code, interactive, read-only sandbox"]
  B -- yes --> P["Claude Code --print, read-only sandbox:<br/>prints its verdict and exits;<br/>run under koryph job"]
```

## Steps

0. **Tests first** (step 6 says what they hold): write `TestRoleOrcaReviewer` and
   `TestRoleOrcaPage` before any other change, run
   `go test -count=1 -run '^TestRoleOrca(Reviewer|Page)$' -v ./internal/engine` against main's
   code, and keep its output, which must show both tests failing, for the report. After steps 1
   to 5 the same command passes; keep that output too.

1. **The setting** (F13, AC15): `settings.Orca` in `roles.go` gains `Reviewer string`, read
   from `reviewer` under `[orca]` in the user's `tiers.toml`. Empty means absent. Any value but
   `job` is refused where the unread keys are refused, with the same `refuse` shape:
   what `to use <file>`, why `orca.reviewer is '<value>'; it takes only "job"`, next
   `correct it in <file>`, who `you`. The early return for a user with no known harness keeps
   `Orca` whole, as today.

2. **The supervisor's sub-agents** (F13, AC15): in `role`'s Claude Code branch, the loop over
   `append([]string{name}, r.Starts...)` skips `reviewer` when it is not the role being started
   and `s.Orca.Reviewer` is `job`. A one-line comment says why: the reviewer then runs once, as
   a recorded job. Every other role and every case without the key are as today.

3. **The run-once form** (F13, AC15): in the same branch, when the role is `reviewer`,
   `s.Orca.Reviewer` is `job` and a plan is named, `--print` is the argument immediately before
   the task, which stays last. Everything else is as today: `--agents`, `--agent koryph-reviewer` (whose definition keeps
   its tools, its disallowed tools and `permissionMode` `dontAsk`), the read-only
   `--settings` sandbox, then the task. Without a plan the reviewer starts interactive, as
   today: `--print` with no prompt has nothing to answer. Codex and Grok are unchanged: they
   already run once.

4. **The Orca page** (F18, F19, AC9): new `assets/docs/orca.md`, installed as
   `.koryph/docs/orca.md`, with the SPDX header of the other pages:

   - A title, then one sentence: read this page only when your terminal is an Orca terminal;
     without Orca, run each command line of your role page yourself.
   - The table of F18 as the spec gives it (Step, Command, Pitfall), the definition of `WT`,
     the role line `nix develop --command koryph role <role>` and the job line
     `exec nix develop --command koryph job <name> <command line>`.
   - Three sentences on which line a role takes. A role the user's settings run in Codex or
     Grok runs once, and is a job whose command line is `koryph role <role> <slug>`, its verdict
     in the job's record (F6). The reviewer is never an Orca worker, because its read-only
     sandbox cannot reach Orca's command line (F13): in Claude Code it is your sub-agent, or,
     when the user sets `orca.reviewer = "job"`, a job running `koryph role reviewer <slug>`.
     A role that writes and runs in Claude Code, which you have no sub-agent for, is a worker:
     the role line, interactive, handed its Task (F6).
   - The eleven rules of F18, numbered as there, without the spec's `(F8)` and `(F10)`
     references; rule 11 links to [`workflow.md#autonomy`](../assets/docs/workflow.md#autonomy)
     as `workflow.md#autonomy`.
   - A `## Limits` section: each limit of F19 in one line, without the spec's ids.
   - A Mermaid diagram of the supervisor's flow under Orca (Run, worktree by git, role
     terminal, Task, wake, job terminal and record, verify, close and settle), from the spec's
     UC3 to UC5 diagram without the owner-only edge.
   - Every link is relative and resolves inside `.koryph/`; no URL.

5. **The supervisor's page** (F18, AC9): `assets/roles/supervisor.md` gains, after its
   numbered list, one line: `In an Orca terminal, also follow [`.koryph/docs/orca.md`](../docs/orca.md).` It is not in `Read first:`, so a supervisor
   without Orca never loads the page (engine F10). No other role page links to it.

6. **Tests** in `roles_test.go`, written in step 0:

   - `TestRoleOrcaReviewer`, with stand-ins as the other role tests use (`roled`, `started`):
     - with `[orca]` `reviewer = "job"` and one harness `claude`,
       `koryph role reviewer <plan>` starts the Claude Code stand-in with
       `--agent koryph-reviewer` and the read-only `--settings` sandbox, `--print` as the
       second-to-last argument and the task last, and the agent definition keeps the read-only
       tools and `dontAsk`;
     - with the key, `koryph role reviewer` without a plan carries no `--print`;
     - with the key, `koryph role supervisor`'s `--agents` hold `koryph-supervisor` and
       `koryph-implementer` and no `koryph-reviewer`;
     - `reviewer = "agent"` is refused with the message of step 1 and starts no stand-in.
       Without the key, `TestRoleStart` (the reviewer's exact arguments) and
       `TestRoleClaudeAgents` (the supervisor's agents) already cover today's behaviour; no row
       repeats them.
   - `TestRoleOrcaPage`, for AC9, on the `doctored` fixture, so the page is checked as
     `koryph enter` installs it: `.koryph/docs/orca.md` exists in the clone; each of its links
     has no scheme and resolves, with its heading, from `.koryph/docs/` to a file under
     `.koryph/`; the installed `.koryph/roles/supervisor.md` links `../docs/orca.md` and
     `readFirst` of it does not hold `.koryph/docs/orca.md`; no other installed role page names
     `docs/orca.md`.
   - No test is removed.

7. **Docs and specs**:

   - `docs/user/config.md`: the `[orca]` example gains `reviewer = "job"` with a comment, and
     the paragraph that says `[orca]` holds only `enabled` states both keys: `reviewer = "job"`
     runs a Claude Code reviewer once, as a recorded job (`koryph job <name> koryph role reviewer <plan>`), printing its verdict, and the supervisor gets no reviewer sub-agent;
     without a plan the reviewer starts as before. Under "Starting a role", the `claude` row
     of the launch table and the sentence on the supervisor's agents ("the implementer and
     the reviewer") each name their condition, as steps 2 and 3 give them: with
     `orca.reviewer = "job"` and a plan the row ends `--settings '<sandbox>' --print '<task>'`,
     and with `orca.reviewer = "job"`, plan or not, the supervisor's agents leave out the
     reviewer. One sentence there says the run-once form is unproven: Claude Code's help says
     `--print` silently ignores settings that fail validation, so that its read-only sandbox
     holds is not shown until the recorded run of plan 0123 (check 13).
   - `specs/engine.md`: F11 names `orca.reviewer` beside `orca.enabled`; UC10 gains extension
     2c, one sentence: with `orca.reviewer = "job"`, a session gets no reviewer sub-agent, and
     with a plan as well the reviewer in Claude Code starts in its run-once form
     ([orca](orca.md) F13).
   - `specs/orca.md`: tick AC9 and AC15. The spec's `Status:` stays `planned` until plan 0123.

## Why koryph, not Orca

Orca's own orchestration skill teaches its commands, not koryph's ways round them: worktrees by
git, roles by `koryph role`, results from koryph's record, workers stopped by closing their
terminal (spec F5, F6, F10 to F12). A reviewer whose verdict a supervisor reads from a record
needs a harness that exits; Orca can carry neither a read-only reviewer's report (F13) nor a
command's exit status.

## Expected size

17 added product lines, all in `roles.go`, from a count of the change written out against the
current file, before `koryph fmt`: the anonymous `Orca` struct on four lines with both braces
and the new field 4 (one line removed), the refusal of a wrong value 5, the sub-agent skip 1
changed line and its comment 1, the run-once condition, its comment and the append 4, and 2 for
the formatter's line breaks. The spec's Order of building estimated about 30. Comparable:
[0116](../plans/0116-role-files-inside.md) (`size: 14`), a conditional in the same function,
landed +14 −5 in `roles.go` for its first fix and about +17 −5 through completion. Tests about
70 lines; docs about 115, 80 of them the new page; neither counts.

## Risks

- **Claude Code's `--print` and the sandbox.** Its help (2.1.341) says settings that fail
  validation are silently ignored with `--print`, and reads `--agents` with `--print` as JSON or
  a file path. The stand-in proves only the arguments. Plan 0123's check 13 is the evidence that
  the reviewer job wrote nothing; until it passes, `docs/user/config.md` names the run-once form
  unproven (step 7).
- **The onboarding draft.** Its steward page would also link the Orca page; AC9's "no other
  role's page does" then changes with that spec, not here.
