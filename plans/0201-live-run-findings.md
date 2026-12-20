---
issue: none
spec: specs/onboarding.md
status: approved
size: 1
files:
  - assets/docs/orca-steward.md
  - assets/docs/plans.md
  - assets/docs/rex.md
  - assets/roles/reviewer.md
  - assets/roles/steward.md
  - assets/roles/supervisor.md
  - docs/user/config.md
  - docs/user/install.md
  - internal/cli/roles_test.go
skills: []
verify:
  - make lint
  - make site-build
  - o=$(go test -count=1 -v -run '^(TestRoleLinks|TestBudget)$' ./internal/cli) || { printf '%s\n' "$o"; exit 1; }; test "$(printf '%s\n' "$o" | grep -cE -e '--- PASS[:] TestRoleLinks/(an_owner-only_answer|Rex_looks_at_a_new_pane)')" -eq 7
  - has() { tr '\n' ' ' < "$1" | tr -s ' ' | grep -F -e "$2" > /dev/null; }; has docs/user/install.md 'in Grok, first run `grok --trust` in the clone once and leave it with `/exit`' && has docs/user/install.md 'has already ended after its trust question, do the same, then run `koryph role onboarder` in the dev shell.' && has docs/user/config.md 'Before the first such start in a folder, run `grok --trust` there once and leave it with `/exit`.' && has assets/docs/rex.md 'Ask the owner to run `grok --trust` in that folder once and to leave it with `/exit`, then start the role again.'
  - make test
  - nix develop --command koryph doctor
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0201: what the live runs found

In the recorded runs of [0200](0200-live-runs.md), not yet merged, Grok's first start failed, and its rows run again
after this plan. The same runs showed two more faults. This plan corrects pages only. It goes before 0200, and every
sentence it replaces is quoted from `main` at `a59da0b`.

| Found                                                                                    | Remedy                                                                             | Serves                                 |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | -------------------------------------- |
| A role's first start in Grok, in a folder not yet trusted, ends after the trust question | The install page says what to run before it; the Rex page tells a steward the same | onboarding F6, AC14                    |
| The owner's answer, passed on by the steward, did not count as the owner's               | It is sent with who typed it and when, in one form the reviewer accepts            | onboarding UC4 3g, F5, AC6, AC12, AC15 |
| Grok's auto-review put the steward's wait for a new pane to the owner                    | The Rex page asks for its one `capture` command alone, repeated, never in a loop   | onboarding F6, AC14                    |

No spec changes and no mark moves: the "planned" status lines stay until 0200 earns them.

## Decided before this plan

- **By the owner:** an answer only the owner may give counts when the steward passes on the exact words, says that the
  owner typed them in its session, and gives the time.
- By the planner, and open to the owner's change: no recorded run is made for this rule.
- By the planner too: Grok's other questions, for `koryph fmt` and for looks at git, are accepted as they are.
  `docs/user/config.md` already says that the user's own permission mode decides what Grok asks.

## Design

- **No hint printed by koryph.** Grok's own message names the remedy. koryph cannot tell whether a folder is trusted
  without reading Grok's files, so it would print the hint at every start. What was missing is the advice before it.
- **One source for the owner's answers:** a section of `assets/docs/plans.md`, since a plan is what leaves an answer to
  the owner. The role pages link to it and do not repeat it. A page of its own would be one more file. The shared
  review page would put it into the supervisor's start, which has no room ([size](#expected-size)).
- **The steward marks every answer it passes on.** It reads no plan's text, so it cannot tell which answers only the
  owner may give.
- **A job's line redirects for itself.** `koryph job` gives its line no standard input (`internal/job/job.go` leaves the
  command's unset), so a redirection outside the line is lost.

## Steps

Steps 1 to 3 are one commit each. Run `koryph fmt` on each changed file.

1. **Grok's first start.** Three additions:

   - `docs/user/install.md`, "The bootstrap", after the diagram:

     ```markdown
     If your settings run the onboarder in Grok, first run `grok --trust` in the clone once and leave it with
     `/exit` ([why](config.md#starting-a-role)). If Grok has already ended after its trust question, do the same,
     then run `koryph role onboarder` in the dev shell.
     ```

   - `docs/user/config.md`, the bullet on Grok in the list for the four interactive roles, before "Your own permission
     mode decides what it asks.":

     ```markdown
     Before the first such start in a folder, run `grok --trust` there once and leave it with `/exit`.
     Otherwise Grok asks whether to trust the folder, cannot save your answer under this sandbox, and ends.
     ```

   - `assets/docs/rex.md`, "Codex and Grok", a last bullet:

     ```markdown
     - **When Grok asks whether to trust the folder** at the start of a designer or a planner, it cannot save the
       answer and ends; a pane whose program is the harness closes with it. Ask the owner to run `grok --trust` in
       that folder once and to leave it with `/exit`, then start the role again.
     ```

2. **An answer only the owner may give.**

   - `assets/docs/plans.md`, a section at its end:

     ```markdown
     ## The owner's answers

     An answer only the owner may give counts in this form, written by the session it was typed into, which
     is the steward's or the supervisor's:

     `The owner typed in the <role>'s session at <time>: <their exact words>`

     The time is what `date` printed as soon as the answer came. Ask for no other proof. When the user says,
     then or later, that they are not the owner, the answer does not count. The form then begins
     `A user who is not the owner typed`, and what they said about it follows.

     The supervisor gives the reviewer each such answer in this form: in a sub-agent's task, else on standard
     input. A recorded job passes none on, so the redirection stands inside the job's own line:
     `koryph job <name> 'koryph role reviewer <slug> < <file>'`.
     ```

   - `assets/roles/reviewer.md`, a paragraph of its own before "For a plan whose front matter holds `pins:`":

     ```markdown
     Judge an answer only the owner may give by
     [the owner's answers](../docs/plans.md#the-owners-answers); read that section first.
     ```

   - `assets/roles/steward.md`, step 6, after "Otherwise pass its question to the owner, and the answer back, word for
     word.":

     ```markdown
     Run `date` as soon as an answer comes and send it in the form of
     [the owner's answers](../docs/plans.md#the-owners-answers); read that section first. When the user says
     only later that they are not the owner, send that too. Never suggest a sentence in which the user claims
     to be the owner.
     ```

   - `assets/roles/supervisor.md`:

     - step 1: "the plan's path, its worktree and its branch, and in a fix cycle the accepted findings" becomes "the
       plan's path, its worktree and its branch, the owner's answers, and in a fix cycle the accepted findings".

     - a paragraph of its own before "In an Orca terminal, also follow":

       ```markdown
       Before acting on an answer only the owner may give, read and apply
       [the owner's answers](../docs/plans.md#the-owners-answers). One that does not count leaves the question
       open: start no work that rests on it.
       ```

     - step 4 loses its last sentence, from "Over `size_cap` times `size:` in product lines" to "the `OVERSIZE` reason
       ([refinement](../docs/review.md#refinement)).", to make room. `docs/review.md`, which the supervisor's start
       holds, states the same rule.

   - `assets/docs/orca-steward.md`, the supervisor's first task: "Once a question is answered, ignore a later mail that
     answers it." becomes "Once a question is answered, ignore a later mail that answers it, unless it corrects who
     typed the answer: then the question may be open again."

3. **The look at a new pane.** `assets/docs/rex.md`, "Codex and Grok", first bullet: "Without such a reply, or when the
   pane shows a question of the harness, hand nothing over and send the owner to the pane." becomes:

   ```markdown
   While the role is still starting, run that command again, alone and never in a shell loop, which Grok's
   auto-review puts to the owner. When the start has ended without that reply, or the pane shows a question of
   the harness, hand nothing over and send the owner to the pane.
   ```

4. **The test,** in the commit of the step it covers: `TestRoleLinks`, its table of sentences. No new test function.

   | New subtest                                               | Page                   | Sentences                                                  |
   | --------------------------------------------------------- | ---------------------- | ---------------------------------------------------------- |
   | `an owner-only answer counts in one form`                 | `docs/plans.md`        | the whole section below its heading                        |
   | `an owner-only answer is judged by that form`             | `roles/reviewer.md`    | the new paragraph                                          |
   | `an owner-only answer is sent in that form`               | `roles/steward.md`     | all that step 6 gains                                      |
   | `an owner-only answer is checked before work rests on it` | `roles/supervisor.md`  | the new paragraph                                          |
   | `an owner-only answer goes with a sub-agent's task`       | `roles/supervisor.md`  | "its worktree and its branch, the owner's answers, and in" |
   | `an owner-only answer can be corrected later in Orca`     | `docs/orca-steward.md` | "unless it corrects … may be open again."                  |
   | `Rex looks at a new pane without a loop`                  | `docs/rex.md`          | the new text of step 3                                     |

   The existing row "Orca hands a supervisor its plan and the steward's Run" ends with "ignore a later mail that answers
   it", without the full stop. The `verify:` line with `has` finds the three additions of step 1, however they wrap.

## What the tests do not show

They find sentences, not that a model follows them. 0200's Grok rows will show the last two:

1. That the steward runs `date` at once and sends the form, and that the supervisor waits when an answer does not count.
2. That a reviewer passes such an answer in its first review.
3. That Grok's auto-review asks nothing when the steward looks without a loop.
4. That `grok --trust` before the very first start suffices: in the run it followed a failed one.

## Expected size

No product line; `size: 1` is the least the form allows. About 35 lines in the test and 45 in pages.

The supervisor's start is 32,717 of 32,768 bytes on `main`, by `TestBudget`. With step 2 it is 32,738 by count:
nothing was applied, so no test ran with these changes. If `TestBudget` fails, shorten the new sentences and cut no other
rule.

## Risks and unknowns

- **0200 is open and lists three of these files:** `orca-steward.md`, `rex.md` and `config.md`. Nobody works on its
  branch while this plan runs. It then takes these changes in, and its own edits of the same sentences give way.
- **The steward's word is trusted.** Any program of the owner's user can type into its session, as both host pages say
  under their limits, and a user who claims nothing is taken for the owner. That follows from the owner's decision.
- **Standard input.** Whether a reviewer that runs once in Grok reads it is not known. If it does not, the review fails
  for want of the answer; nothing passes wrongly.
- **A project that replaces `docs/plans.md`** loses the section unless its own page has it. The links still lead to
  koryph's page.
- **Trust and worktrees.** Whether Grok's trust of the clone covers a plan's worktree, and whether a role that runs once
  needs it, is not known. No page claims either.
- **More looks, more questions in Codex.** A user whose Codex asks them for each `rex` command may see one per look.
