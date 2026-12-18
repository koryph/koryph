---
issue: none
spec: specs/onboarding.md
status: approved
size: 10
files:
  - assets/roles/onboarder.md
  - assets/roles/steward.md
  - assets/roles/designer.md
  - assets/docs/specs.md
  - assets/docs/rex.md
  - assets/docs/terminal.md
  - internal/roles/roles.go
  - internal/cli/roles_test.go
  - docs/user/config.md
skills: []
verify:
  - make lint
  - go test -count=1 -v -run '^(TestRole.*|TestBudget|TestOperands)$' ./internal/cli
  - go test -count=1 ./internal/roles ./internal/plan
  - make site-build
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0188: the onboarder and the steward

Two role pages, the form of a project's steering, and a first turn in Claude Code, so that the
onboarder asks and the steward reports before the owner types. Spec: UC2 to UC5, F4 to F9; AC6 and
AC7. Why: [decision 0006](../docs/decisions/0006-onboarding-steward.md).

**Parallel with [0189](0189-onboard-command.md),** which shares no file with this plan. Neither needs
the other to pass its checks. Both must merge before the recorded runs of AC10 to AC13.

## Steps

1. **The steering's form,** in `assets/docs/specs.md`. `specs/project.md` gains four sections before
   its actors, each a `##` heading: `Objectives`, `Users and markets`, `Team`, `Constraints`. The page
   says that every spec inherits them, when they are approved (F8), that they hold at most 150 lines
   together (ON2), and that targets go into the project-wide table, not into them. Plan 0189's doctor
   check reads these four headings and the mark `(unconfirmed)`, spelt exactly so.

2. **`assets/roles/onboarder.md`:** `tier: planning`, `write: true`, no `starts:`. It reads first the
   project's `AGENTS.md`, the shared rules and `specs.md`. Its numbered steps state:

   - how it finds its mode: new when git tracks nothing but the owned files (F3, listed by path), else
     adopt; it says which, and the owner may switch;
   - first, whether `specs/project.md` in the working tree holds a stopped onboarder's edits, and then
     UC2 1b;
   - new mode: UC2 steps 1 to 4 with 1a and 3a;
   - adopt mode: UC3 steps 2 to 4 with 2b, 2c and 3a to 3c, the five areas, the 40 lines of each
     sub-agent, and ON1: only files git tracks and the read-only tracker command the project names;
   - UC2 4a, where `specs/*` may not change directly on the main branch;
   - that it writes `specs/project.md` and no other file, and starts no role. Asked for a feature spec or
     a plan, it refuses and names the steward, whose session starts the role that writes one (UC2);
   - that it ends with the owner's approval, and what its report holds.

3. **`assets/roles/steward.md`:** `tier: planning`, `write: true`, no `starts:`. It reads first the
   project's `AGENTS.md` and the shared rules, nothing else. Its steps state:

   - the reads of UC4 step 2, and that it reads nothing else to start; without a tracker command in the
     project it works from the open plans alone (2a);
   - the steering's state is doctor's `steering` line and nothing else. It reads that line before it starts
     a designer or a planner. Only `ok` is approved: at `warn`, `skip` or with no such line it
     starts neither, says what the line names and suggests the onboarder (3a);
   - its host: in a Rex pane it reads [`rex.md`](../assets/docs/rex.md), in a plain terminal
     [`terminal.md`](../assets/docs/terminal.md), linked outside the `Read first:` list; it names no
     other host;
   - UC4 steps 3 to 5 with 3b to 3g, 4a and 5a, the three states of a plan and how git shows each;
   - UC5 steps 1 and 4;
   - what it never does: write or commit anything, read a feature spec, a diff or code, compact its
     context, or approve, merge or push, whatever `[autonomy]` delegates.

   It does not name `orca.md`, Codex or Grok: `TestRoleOrcaPage` allows only the supervisor's page to
   link the Orca page, and the steward in Orca is planned (F5).

4. **`assets/roles/designer.md`:** one step more. When the request is to change the steering, it edits
   the four sections of `specs/project.md` in the working tree only, commits that page once the owner
   approves, and reports each plan not `done` whose spec rests on a changed section. UC2 4a holds for
   it too. Its opening sentence still promises one spec; it names this case.

5. **The host pages.** In both, `Start` and `Hand over` name every role the steward starts.

   - `rex.md`, for the steward. The supervisor's own page does not change
     ([budget](#start-budget)), so what it must know comes in the handoff.
     - `Start`: the row's first command serves a designer and a planner, labelled with the role, and a
       supervisor, labelled `supervisor-<slug>` and ended `koryph role supervisor`, without the plan: a plan given there is Claude Code's
       first prompt, and its work would begin before the handoff. The label is
       what names the plan before its branch exists.
     - `Observe`: `rex --autostart=false block ls -s <S> --json` lists each pane's `block_id` and `label`.
       Before it starts a supervisor the steward reads it. A `supervisor-<slug>` pane for the plan means
       one was started: it starts no second one and asks the owner (3e). Any other `supervisor-` pane is a
       plan in work, also without a branch: it counts for the overlap of `files:` and for the one
       supervisor at a time of the page's Limits (3f).
     - `Hand over`: the text goes in on stdin from a here-document with a quoted delimiter, so the steward
       writes no file; the row's `< task.txt` goes. It is sent once `program_status` shows the harness
       ready: for a supervisor, Claude Code's first `idle`. The supervisor's first task is that text, with
       `<S>` and the steward's `block_id` filled in from `whoami --json`: the plan's slug; read the plan
       from `main`; report the plan's end, and ask each question that is for the owner, by
       `rex --autostart=false send -s <S> -b <steward ID> --submit` with the text on stdin; the answer
       comes back as typed text in the supervisor's pane.
     - What no recorded run has shown is marked `**Status:** planned` in its row, as
       [0007](../docs/decisions/0007-cockpit-hosts.md) asks.
   - `terminal.md`: nothing lists sessions, so the steward asks the owner whether a supervisor for the
     plan already runs (UC4 3e).

6. **The first turn,** in `internal/roles/roles.go`. `rolePage` gains `First string`, read from the
   page's front matter key `first:`. In `argv`, for Claude Code, a role started without a plan whose
   page has one gets it as the last argument, where a task would stand. The two new pages carry
   `first: Begin with step 1 of your page.` Codex and Grok start as today (F6, planned).
   `koryph brief` prints what it prints today: the first turn is no instruction.

7. **User page,** `docs/user/config.md`, under Starting a role: the two roles and what each is for, the
   first turn, and that the onboarder, the steward, the designer and the planner are to be run in Claude
   Code, since in Codex and Grok each still runs once without asking. It says that no recorded run shows
   the way of UC2 4a.

8. **Tests,** in `internal/cli/roles_test.go`, by adding to the tables that exist:

   - `roleNames` and `reads` gain the two roles, which brings them under every table that runs over
     them: instructions, links, installed paths, starts in each harness, the Orca link.
   - `TestRoleStart`: for Claude Code without a plan, the two roles' last argument is the first turn,
     and every other role's arguments are as before. With a plan it is the task alone.
   - `TestRoleClaudeAgents`: the model row of each, tier planning.
   - One table of what the pages must state, as the planner's and the shared rules' sentences are
     checked today, one row for each:
     - the onboarder: its two modes, its one file, its end, and the refusal of a feature spec or a plan
       that names the steward;
     - the steward: its reads, its never-list, its milestones, and each refusal: steering not approved by
       doctor's line (3a), writing or reading what another role does (3b), a plan not approved (3d), a
       supervisor that may already run (3e), overlapping `files:` or the host's limit (3f);
     - `rex.md`: the label `supervisor-<slug>`, the listing, the start without a plan, and the handoff with the
       slug and both IDs;
     - the designer: its step.
   - `TestRoles`: the case with two harnesses and no entry compares the whole warning, which lists every
     role without one. Its expected text gains `roles.onboarder` and `roles.steward`, in order; the
     comparison stays exact.
   - `TestBudget` measures both by itself, since it runs over every page in `assets/roles/`.

No generated page changes: koryph's help and command list come from the command table, which this plan
does not touch. No path here needs an approver's key beyond the plan's own approval.

## Why koryph, not Orca

Orca and Rex start and show sessions; neither knows a project's steering, its plans' states or what a
role may read. The pages use each host's own commands and add no queue or daemon
([0001](../docs/decisions/0001-reboot.md), [0006](../docs/decisions/0006-onboarding-steward.md)).

## Expected size

About 10 added product lines, all in `roles.go`: the field with its comment (3) and the argument with
its condition (4 to 6). Pages and tests are not counted. Expect about 60 lines of onboarder, 60 of
steward, 15 in `specs.md`, 40 across the other pages, and 80 in the test.

## Start budget

The ceilings are 500 lines and 32,768 bytes ([language guides](../specs/language-guides.md) F18).
Measured with `koryph brief` of koryph 1.0.0: the designer starts at 279 lines and 14,260 bytes, the
planner at 182 and 12,386, the supervisor at 448 and 32,687. The supervisor has 81 bytes left and reads
none of the pages changed here. The designer and the onboarder take what `specs.md` gains and stay
under 20 KB. Nothing goes into the shared rules, `workflow.md` or `review.md`.

## Risks

- **The roles' limits are instructions.** The steward may write (F5), so only its page stops it. AC12's
  recorded run looks for it.
- **The first turn is seen with a stand-in only,** until AC10's run. If Claude Code treated the argument
  otherwise with `--agent`, the task of `koryph role <role> <plan>`, passed the same way, would fail too.
- **A change of the steering stops approvals meanwhile.** `koryph approve`, `merge` and `push` refuse a
  tracked change in the main checkout. That holds for every spec edited there today; the designer's step
  says to commit or restore before it ends.
- **`specs.md` is also the designer's page for every other spec.** Step 1 adds a section and changes no
  rule there.
