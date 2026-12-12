---
issue: none
spec: none
status: approved
size: 1
files:
  - docs/decisions/0007-cockpit-hosts.md
  - docs/decisions/README.md
  - docs/decisions/0002-orca.md
  - assets/docs/rex.md
  - assets/docs/terminal.md
verify:
  - d=docs/decisions/0007-cockpit-hosts.md && grep -qF '](../../plans/0121-rex-cockpit-spike.md)' "$d" && grep -qF '](../../plans/0123-orca-recorded-runs.md)' "$d" && grep -qF '](0007-cockpit-hosts.md)' docs/decisions/README.md && grep -qF '](0007-cockpit-hosts.md)' docs/decisions/0002-orca.md && make lint
  - grep -qF -- '-- nix develop --command koryph role <role>`' assets/docs/rex.md && grep -qF -- '--label steward --focus=false --json -- nix develop`' assets/docs/rex.md && tr -s '\n' ' ' <assets/docs/rex.md | grep -qF 'The owner types into the steward' && grep -qF '`nix develop --command koryph role <role>`' assets/docs/terminal.md && grep -qF '`nix develop --command koryph role <role> <slug>`' assets/docs/terminal.md && tr -s '\n' ' ' <assets/docs/terminal.md | grep -qF 'with the same name' && make site-build
  - d=docs/decisions/0007-cockpit-hosts.md && grep -qF '](../../plans/0127-cockpit-hosts.md)' "$d" && grep -qF 'research_notes/Rex cockpit spike/check_2_owner.md' "$d" && tr -s '\n' ' ' <"$d" | grep -qF 'One supervisor at a time is a limit on both Rex and Orca until a recorded run shows two' && tr -s '\n' ' ' <assets/docs/rex.md | grep -qiF 'One supervisor at a time until a recorded run shows two' && grep -qF -- "--submit '<report>'" assets/docs/rex.md && ! tr -s '\n' ' ' <"$d" | grep -qiF 'open question' && ! tr -s '\n' ' ' <assets/docs/rex.md | grep -qiF 'open question'
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0127: Decision 0007, cockpit hosts

The owner decided on 2026-12-10 that the cockpit is host-neutral: the steward's page describes
actions, and one short page per host (Rex, Orca, a plain terminal) names the commands; no host
is required. This plan records the policy as decision 0007, with what each host's recorded run
showed and what it did not, and writes the installed host pages for Rex and a plain terminal.
The existing `.koryph/docs/orca.md` is Orca's host page; this plan changes nothing in it.
No product code changes. The steward's page is not on main (`**Status:** planned`); this plan
changes no role page.

Owner, 2026-12-11: 0007 lands first, naming the steward as planned and linking neither decision
0006 nor `specs/onboarding.md`. Rewriting the onboarding draft's UC4 and F4 as host-neutral
actions is its own later plan.

Evidence, both on main: [plan 0121](0121-rex-cockpit-spike.md)'s Result (Rex, stand-ins for the
steward and its supervisors) and [plan 0123](0123-orca-recorded-runs.md)'s Result (a supervisor
and its workers inside Orca). Neither ran the steward itself.

```mermaid
flowchart LR
  SP["the steward's page: actions<br/>(planned)"] --> A{"its host"}
  A -->|Orca terminal| O[".koryph/docs/orca.md"]
  A -->|Rex pane| R[".koryph/docs/rex.md"]
  A -->|plain terminal| T[".koryph/docs/terminal.md"]
  D["decision 0007"] -.->|"what each run showed"| O & R & T
```

## Precondition (owner, before approval)

0121's check 2 failed: the owner typed nothing, and its row reads "No Rex host, unless the owner
types two requests and the record shows both answered with the harness still live". Owner,
2026-12-11: before 0127 is approved, the owner types two requests into a recorded Rex steward
stand-in (set up as in 0121's Setup and Stand-ins); if both are answered with the harness still
live, Rex is a full host. The record goes in `research_notes/Rex cockpit spike/check_2_owner.md`
beside the repository: the Rex, Claude Code and koryph versions, the two requests as typed, each
answer, and the pane's `program_status` after each. Decision 0007's Rex row names that path and
states the recorded outcome.
If either request goes unanswered or the harness exits, this plan returns to the owner before
approval.

## Steps

1. **`docs/decisions/0007-cockpit-hosts.md`**, in the form of 0005, titled
   `# 0007: Cockpit hosts: the steward acts, a host page names the commands`, dated 2026-12-10,
   status `accepted (owner, 2026-12-10; amended 2026-12-11)`. Sections:

   - **Context:** the cockpit (the steward the owner types into, and the sessions it starts)
     needs seven actions of its host: start a role, hand over a task, steer, wake, observe, wait
     for an exit, address a session. The onboarding draft wrote them as Orca commands; the Rex
     spike ([0121](../../plans/0121-rex-cockpit-spike.md)) and Orca's recorded runs
     ([0123](../../plans/0123-orca-recorded-runs.md)) recorded each host's side. The steward
     role is `**Status:** planned`.

   - **Decided by the owner:** the table form of 0005, two rows only:
     | Choice | Instead of | Why |
     | The steward's page describes actions; one short page per host names the commands | a steward page written for Orca | one role page serves every host; a host changes only its page |
     | No host is required; every host is optional and none is preferred | Orca as the cockpit | koryph already works without Orca ([0002](0002-orca.md)); supporting several keeps koryph generic while none is required |

     Then, as the owner's 2026-12-11 answers: Rex is a host on the record of the owner's two
     typed requests ([0127](../../plans/0127-cockpit-hosts.md)'s Precondition, recorded in
     `research_notes/Rex cockpit spike/check_2_owner.md`); one supervisor
     at a time is a limit on both Rex and Orca until a recorded run shows two; under Rex, a
     supervisor wakes the steward by typing its report into the steward's pane, and the steward
     re-reads git and never trusts the report.

   - **What each recorded run showed**, one table, a row per host, each cell on one line:

     | Host | Recorded run | Passed | Failed or not run | Consequence |

     - **Rex**: [0121](../../plans/0121-rex-cockpit-spike.md); Rex 1.0.2-preview.2 (API 37),
       Claude Code 2.1.341, koryph 0.3.0; stand-ins (`koryph role planner` as the steward,
       `koryph role supervisor`), the owner's requests sent by the runner. Passed: musts 1, 3a,
       3b, 6a, 6c, 8a; 3c, 4a, 4b. Failed or not run: "Of its musts, checks 2 and 7 failed: the
       owner typed nothing (2), and two reports were never sent at once (7); 6b not run, by the
       owner's choice." Observed: a supervisor's `rex send --submit` report woke an idle steward
       stand-in as a user turn within 7 s, idle or after 30 min idle (3a, 3b); in a runner
       simulation a report sent over unsent text was glued to it and submitted (3d); recorded
       as evidence. Consequence: check 2 is met by the owner's two requests typed into the
       steward stand-in's pane, recorded in `research_notes/Rex cockpit spike/check_2_owner.md`
       ([0127](../../plans/0127-cockpit-hosts.md)'s Precondition) with the Rex, Claude Code and
       koryph versions and its outcome as recorded there: both answered, the harness still live,
       each request's `program_status` after it; so Rex is a host; for 7, one supervisor at a time, as for Orca. Nothing more.
     - **Orca**: [0123](../../plans/0123-orca-recorded-runs.md); Orca 1.4.291, Claude Code
       2.1.341, koryph 0.3.0 at `0198276`; a supervisor, not the steward, driven by a
       coordinator agent. Passed: 1, 2, 4, 7b, 10, 14, 17, 20. Failed: 3, 5, 6, 7a, 8, 9, 11,
       12, 13, 15, 16, 18, 19. "It ticked no criterion: orca AC10 to AC13 and AC17 stay open."
       Consequence, the observations of 0123's "Inputs for decision 0007", one clause each:
       start: `orca terminal create … --command "nix develop --command koryph role supervisor <plan>"`, 7 launches; hand over: `task-create` and `worker-start` reached a worker's first
       turn in 1.9 s; steer (check 6 failed): a send from outside Orca was refused, mail to
       `run:<id>` from the coordinator's own Orca terminal woke idle A, which acted on it, and
       typing into the supervisor was not exercised; wake: `ask`, `escalation`, `worker_done`
       and a handoff woke the supervisor within 1 s, a worker's `status` mail and a supervisor's
       own permission prompt woke no one; observe: screen and transcript reads, `worker-list`,
       git and koryph's job records followed every step, and Orca's `exitCode` 0 for a job
       recorded as 1 makes the record the result; wait: only readiness (`terminal wait --for tui-idle`) and worker-mail waits (`check --wait`) ran, no wait for an exit; address:
       handles and `run:`/`dispatch:` selectors stayed stable. Two supervisors live at once
       were not reached (16), so one supervisor at a time. orca AC10 to AC13 and AC17 stay
       open.
     - **Plain terminal**: "No recorded run." Its page names only what koryph does without a
       host (`koryph role`, `koryph job`, git); nothing wakes the steward, and the owner relays
       each report.

   - **Consequences:**

     - A new claim about how a host carries a cockpit action states only what a recorded run
       showed; an action no run showed is marked `**Status:** planned` on that page's row. The
       plain-terminal page names existing koryph commands and the owner's manual handoffs,
       which claim no host behaviour. The existing `.koryph/docs/orca.md` is Orca's host page,
       unchanged.
     - A report is never evidence: the steward re-reads git and koryph's job records, as the
       supervisor does under 0002, and never trusts the report.
     - One supervisor at a time is a limit on both Rex and Orca until a recorded run shows two.
     - "Harnesses stay local" (orca F3) holds for every host. Under Rex only by convention:
       no `-S`, no `REX_SERVER`; Rex enforces nothing (0121 check 10).
     - Any process of the owner's user can type into a Rex pane (0121 8b), as any caller can
       into an Orca worker (`.koryph/docs/orca.md` rule 07): the same limit on both hosts.
     - Claude Code stops at its folder-trust question in a clone it never opened, in both
       hosts (0121 check 1, 0123 checks 13 and 19): the owner trusts each clone before a run.
     - 0002 stands for the supervisor under Orca; Orca is now one optional cockpit host.

   - **Revisit when:** a recorded run of the steward itself, on any host, fails an action its
     page claims; Rex leaves preview or changes a command its page names; 0121's checks 2 or 7
     are run again; orca AC10 to AC13 or AC17 are ticked.

   It carries the diagram above.

2. **`docs/decisions/README.md`**: one row after 0005:
   `[0007-cockpit-hosts.md](0007-cockpit-hosts.md)` | "The cockpit is host-neutral: the
   steward's page describes actions, a short page per host names the commands; no host is
   required. Read before changing how the steward or a supervisor
   starts, steers or is woken." | `accepted`.

3. **`docs/decisions/0002-orca.md`**: the status line gains `; amended 2026-12-10: Orca is one optional cockpit host ([0007](0007-cockpit-hosts.md))`. Nothing else changes.

4. **`assets/docs/rex.md`**, `# Hosting in Rex`, installed as `.koryph/docs/rex.md`. Opens:
   "Read this page only when your session runs in a Rex pane." Then one table,
   `| Action | Command | Pitfall |`, a row each, taken from 0121's "Inputs for the Rex host
   page" with every `rex` command carrying `--autostart=false` and `-s <S>`. Each command sits
   in its own code span:

   | Action    | Command (from 0121)                                                                                                                                                                                                                                                                                                                                                                                 | Pitfall (from 0121)                                                                                                                                         |
   | --------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
   | Start     | A supervisor: `rex --autostart=false run -s <S> -c <clone> --label <role> --focus=false --json -- nix develop --command koryph role <role>`. The steward, so its pane outlives the harness: `rex --autostart=false run -s <S> -c <clone> --label steward --focus=false --json -- nix develop`, then `rex --autostart=false send -s <S> -b <ID> --submit 'koryph role <role>'`. Keep `.block_ids[0]` | The first launch in an untrusted clone stops at the folder-trust question; trust each clone first. A pane whose program is the harness closes when it exits |
   | Hand over | `rex --autostart=false send -s <S> -b <ID> --submit < task.txt`                                                                                                                                                                                                                                                                                                                                     | stdin avoids nested quoting                                                                                                                                 |
   | Steer     | The owner types into the steward's pane in the Rex app                                                                                                                                                                                                                                                                                                                                              | A supervisor's report arriving while the owner has unsent text is glued to it and submitted                                                                 |
   | Wake      | A supervisor's report: the supervisor runs `rex --autostart=false send -s <S> -b <steward ID> --submit '<report>'`. On a pane's exit: a background `rex --autostart=false wait -s <S> <ID> --json` in the harness                                                                                                                                                                                   | A report sent over unsent text is glued to it and submitted. Re-read git after any wake; never trust the report                                             |
   | Observe   | `rex --autostart=false block call -s <S> -b <ID> program_status`; `rex --autostart=false events -s <S> --json`                                                                                                                                                                                                                                                                                      | After a turn Claude Code reads `done`, not `idle`; Rex's capture keeps only the current screen and shows ghost suggestions as typed                         |
   | Wait      | `rex --autostart=false wait -s <S> <ID> --json`, in the background to be woken                                                                                                                                                                                                                                                                                                                      | It exits with the child's status                                                                                                                            |
   | Address   | always `-s <S> -b <full ID>`                                                                                                                                                                                                                                                                                                                                                                        | A label only with `-s` and while unique (a duplicate exits 3); never your own pane                                                                          |

   Then `## Limits`, three bullets: never pass `-S`; `REX_SERVER` is unset for the preflight
   `rex --autostart=false whoami --json` and for every Rex command after it, and `whoami` then
   names the expected local socket (an inherited `REX_SERVER` naming that same socket looks
   identical, so `whoami` confirms the socket, not the unset variable); any process of the owner's
   user can read, type into, start and close every pane; one supervisor at a time until a
   recorded run shows two. The page cites no plan or research note.

5. **`assets/docs/terminal.md`**, `# Hosting in a plain terminal`, installed as
   `.koryph/docs/terminal.md`. Opens: "Read this page when your session runs in neither Orca
   nor Rex." One table, `| Action | How |`:

   - Start: print `nix develop --command koryph role <role>` for the owner to run in a new
     terminal, for an interactive role; `nix develop --command koryph role <role> <slug>` hands
     the session plan `<slug>` as its task.
   - Hand over: the plan a supplied slug names is the task; without one, the owner types it.
   - Steer: the owner types into the session.
   - Wake: nothing wakes you; the owner tells you a session ended, and you re-read git.
   - Observe: `git log`, `git branch`, and `koryph job` alone, which lists every recorded job
     with `running`, `exit N` or `not finished`.
   - Wait: nothing waits for an exit; the owner says when a session or job ended, and you read
     its record under Observe. Never run `koryph job` again with the same name to learn a
     result: once the job has ended, that replaces its record; read the existing record.
   - Address: none; the owner is the only channel.

   No recorded run; the page says nothing beyond these commands' documented behaviour.

## Why koryph, not the hosts

No host knows koryph's roles, plans or evidence rules, and neither Orca nor Rex is required of a
project. A page per host keeps each host's commands where only its users read them.

## Expected size

No product code. `size: 1` because `koryph merge` refuses a plan stating no size, as for 0121
and 0123. About 70 lines of decision, 2 of index and status, 30 for the Rex page and 20 for the
terminal page.

## Risks

- **The steward does not exist yet.** Nothing links the new pages until a steward page does;
  they are read only by the site and by whoever opens them. Owner, 2026-12-11: the supervisor's
  page does not link them; they are linked when the steward's page is written.
- **The precondition is outside the repository.** Its record sits in research_notes; the
  reviewer reads it against the decision's Rex row.
- **Stand-ins, one run each.** 0121's steward was the planner role; 0123's cockpit was a
  coordinator agent driving a supervisor. Neither run is the steward's; the decision says so.
- **Rex is a preview release**, and Orca changes about daily; each page names commands from one
  recorded version.
- **The checks prove presence, not fidelity.** Each page's agreement with 0121's and 0123's
  Results is for the reviewer to read against them.
