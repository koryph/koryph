---
issue: none
spec: specs/onboarding.md
status: approved
size: 1
files:
  - assets/docs/rex.md
  - assets/roles/steward.md
  - internal/cli/roles_test.go
skills: []
verify:
  - make lint
  - make site-build
  - o=$(go test -count=1 -v -run '^(TestRoleLinks|TestBudget)$' ./internal/cli) || { printf '%s\n' "$o"; exit 1; }; test "$(printf '%s\n' "$o" | grep -cE -e '--- PASS[:] TestRoleLinks/(Rex_hands_a_designer_or_a_planner|Orca_hands_a_designer_or_a_planner|the_steward_asks_nothing_for_a_designer)')" -eq 3
  - make test
  - nix develop --command koryph doctor
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0204: hand over the owner's request word for word

In the recorded Grok runs of [0200](0200-live-runs.md), sitting G6, the owner told the steward "Start a planner for
specs/greet.md. Ask me how to check it." The steward started the planner in a Rex pane and waited as it should, then
handed over only "Plan specs/greet.md.", asked the owner "How should I check it?" itself, and, given the answer, tried to
run the check itself. In the earlier Codex run the steward passed the request whole. This plan corrects pages only, and
every sentence it replaces is quoted from `main` at `b22df8f`.

| Found                                                                          | Remedy                                                                                                                                                          | Serves                     |
| ------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------- |
| Rex's "Hand over" gives a designer or a planner "the owner's request", no more | It gets the request word for word, as Orca's row already says                                                                                                   | onboarding UC4 3, F6, AC14 |
| The steward asked the owner on the planner's behalf and acted on the answer    | The steward's page: hand over all the owner asks the role to ask; ask nothing for it, act on no answer meant for it, and send the owner to that role's terminal | onboarding UC4 3, F6, AC14 |

UC4 step 3 has the owner talk to a designer or a planner in its own terminal; F6 and AC14 have each of them ask the
owner and take an answer. No requirement says "word for word" for this handover (UC4 3g says it for a supervisor's
question), and none needs to: the pages follow from UC4 step 3. No spec changes and no mark moves.

## Design

- **The rule lives on the steward's page,** which every host shares, so a plain terminal, Rex and Orca read it once. The
  host pages keep only their commands and the words "word for word".
- **Orca has no gap.** Its "Hand over" row already reads "A designer or a planner gets the owner's request word for word,
  a supervisor the [first task](#a-supervisors-first-task)." It gains only a test, so a later edit cannot lose it.
- **Step 6 stays as it is.** It covers a supervisor's question, which the steward may answer from files; a designer's or
  a planner's question is the owner's to answer, so the new sentence goes with step 2, where those roles start.
- **Later answers go to the role's own terminal.** Each host's hand-over is a first task only: Rex hands over at the
  role's first ready reply, Orca's handoff is the role's first task and its answer command is the supervisor's, and a
  plain terminal hands over nothing. So the steward passes the first request, where its host hands over, and sends the
  owner to the role for the rest.
- **No page in the supervisor's start changes.** That start holds `.koryph/AGENTS.md`, `docs/workflow.md`,
  `docs/review.md` and `roles/supervisor.md` (32,656 of 32,768 bytes by `TestBudget` on `main`). `docs/rex.md` and
  `roles/steward.md` are read only by the steward, whose start is 10,306 bytes.

## Steps

Steps 1 and 2 are one commit each. Run `koryph fmt` on each changed file.

1. **Rex.** `assets/docs/rex.md`, the "Hand over" row: "A designer or a planner gets the owner's request, a supervisor
   the [first task](#a-supervisors-first-task)." becomes "A designer or a planner gets the owner's request word for word,
   a supervisor the [first task](#a-supervisors-first-task)."

2. **The steward.** `assets/roles/steward.md`, step 2, a paragraph after its list, which ends "a supervisor for one
   approved plan.":

   ```markdown
   Where your host's page hands over, give a designer or a planner the owner's request word for word,
   with all they ask it to ask them. Ask the owner nothing on its behalf and act on no answer meant for
   it: tell the owner to give that answer in the role's own terminal.
   ```

3. **The test,** in the commit of the step it covers: `TestRoleLinks`, its table of sentences. No new test function.

   | New subtest                                                    | Page                   | Sentences                                                                                          |
   | -------------------------------------------------------------- | ---------------------- | -------------------------------------------------------------------------------------------------- |
   | `Rex hands a designer or a planner the request word for word`  | `docs/rex.md`          | "A designer or a planner gets the owner's request word for word, a supervisor the"                 |
   | `Orca hands a designer or a planner the request word for word` | `docs/orca-steward.md` | the same words, already on `main`; in step 1's commit                                              |
   | `the steward asks nothing for a designer or a planner`         | `roles/steward.md`     | the whole new paragraph, from "Where your host's page hands over" to "in the role's own terminal." |

## What the tests do not show

They find sentences, not that a model follows them. 0200's Grok G6 row, run again after this plan, shows whether the
steward passes "Ask me how to check it." to the planner, the planner asks, and the steward neither asks nor runs the
check.

## Expected size

No product line; `size: 1` is the least the form allows. About 8 lines in the test and 4 in pages. `TestBudget` is
unaffected for the supervisor; the steward's start grows by about 250 bytes.

## Risks and unknowns

- **0200 is open and lists `assets/docs/rex.md`.** Nobody works on its branch while this plan runs; it then takes this
  change in. By 0200's rule that a later commit to a page a row rests on means running that row again, its rows where the
  steward hands a designer or a planner over, C5, C6, G5, G6 and O2, run again after this plan.
