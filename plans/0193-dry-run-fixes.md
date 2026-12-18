---
issue: none
spec: specs/onboarding.md
status: approved
size: 10
files:
  - assets/docs/rex.md
  - docs/user/install.md
  - internal/cli/onboard_test.go
  - internal/cli/roles_test.go
  - internal/doctor/onboard.go
  - specs/onboarding.md
skills: []
verify:
  - make lint
  - make site-build
  - git grep -n -e '--submit' -- assets internal; test $? -eq 1
  - test "$(grep -oE '&& (env -u REX_SERVER )?rex --autostart=false send-key -s <S> -b <(steward )?ID> enter' assets/docs/rex.md | wc -l)" -eq 3
  - git grep -n 'requireTrusted' -- internal; test $? -eq 1
  - grep -q '^  | `trust/authors` ' specs/onboarding.md && grep -q '^| `trust/authors` ' docs/user/install.md
  - o=$(go test -count=1 -v -run '^(TestOnboardPresent|TestRoleLinks|TestBudget)$' ./internal/cli) || { printf '%s\n' "$o"; exit 1; }; printf '%s\n' "$o" | grep -cE '^ +--- PASS[:] (TestOnboardPresent/also_with_trust/authors_naming_nobody|TestRoleLinks/Rex_submits_a_text|TestRoleLinks/Rex_submits_the_steward.s_start|TestRoleLinks/Rex_checks_that_a_sent_text)' | grep -qx 4
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0193: two faults the dry run found

The dry run of [0191](0191-onboarding-runs.md) found two faults that would stop its runs. This plan fixes
both, and its merge is 0191's next candidate. Spec: F3 and F5; AC2, AC3 and AC12. `VERSION` stays 1.1.0,
which is not released.

| Fault                                                                                                                                                                                                                                                                   | Here   |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| `rex send` of the released Rex 1.0.1 has no `--submit`: "unknown flag". The flag came from the preview [0121](0121-rex-cockpit-spike.md) ran on. The Rex page uses it to start the steward, to hand over and for a supervisor's report                                  | Step 1 |
| `koryph onboard` refuses a present `trust/authors` that does not name the owner, though approvers may author too ([trust lists](../docs/dev/security.md#trust-lists)) and `trust/approvers` must name the owner. koryph's own list names nobody, so it would be refused | Step 2 |

## Steps

Each step is one commit.

1. **The Rex page** submits with the Enter key, in two commands that both versions have, joined by `&&`. An Enter
   after a send that failed would submit what the owner left in the input, as if it were a request.

   - **Start**, the steward: `rex --autostart=false send -s <S> -b <ID> 'koryph role steward' && rex --autostart=false send-key -s <S> -b <ID> enter`.

   - **Hand over:** `rex --autostart=false send -s <S> -b <ID> <<'TASK' && rex --autostart=false send-key -s <S> -b <ID> enter`, then the text and a line `TASK`. Its pitfall gains: "The Enter follows only a send that
     worked, since alone it would submit what the owner left in the input. Text without it stays there: check that
     the turn started".

   - **The first task** has the whole form, so a supervisor assembles nothing. Its delimiter differs from the
     hand-over's, which carries it:

     ```text
     Report the plan's end to the steward, and send it each question that is for the owner, with
     env -u REX_SERVER rex --autostart=false send -s <S> -b <steward ID> <<'REPORT' && env -u REX_SERVER rex --autostart=false send-key -s <S> -b <steward ID> enter
     From supervisor <slug>: <your text, on as many lines as it needs>
     REPORT
     Never pass -S, never run the send-key alone, and start each text with "From supervisor <slug>:".
     ```

     The rest of it stays.

   Every planned mark stays: only 0191's run can earn them. In `TestRoleLinks` the rows of the first task and of
   the supervisor's server follow, and three rows are new: the steward's start, the hand-over and its pitfall.

2. **A present `trust/authors`** passes without an entry for the owner. In `internal/doctor/onboard.go` its row
   has no check. What is left of `requireTrusted` reads one file for one key, so it loses both parameters and
   becomes `approver`, used like the other checks of the table. What the command writes stays as it is, and
   doctor's `trust` still judges whether each entry reads.

   - **F3's table** gets a row for each list: `trust/approvers` passes when "an entry names that `user.email`
     with that key"; `trust/authors` "always: an approver may author too, so it need not name the owner". The
     text above the table still holds for both: an uncommitted edit does not pass. AC3 names no
     trust list and stays. `docs/user/install.md` gets the same two rows.
   - **Tests** in `TestOnboardPresent`: a `trust/authors` with only a comment, where the command goes on to its
     end; the row that expected the old refusal has `trust/approvers` without the owner's email instead.

## What was tried

On 2026-12-18 the coordinator tested the two commands on Rex 1.0.1 (API 31), in a pane of its own with Claude
Code: a here-document of three lines, then `send-key … enter`. The lines stood whole in the input, nothing was
submitted before the Enter, and the text became one turn of the user's. This is the runner's own test, no
recorded run, so it earns no mark. 0121's check 2 recorded the same pair for one line on 1.0.2-preview.2.

With a stand-in for `rex` that logs its calls, in bash and in zsh: the first task arrived unchanged through the
hand-over's here-document; the report's form, taken from that task, sent a text of two lines with quotes, `$` and
backquotes as it was, then the Enter; and where the send failed, no Enter followed, in either.

With the tests alone, without the fixes, the four new rows failed, and so did those of the first task and of the
supervisor's server.

## Expected size

10 added product lines in `onboard.go`, and 12 removed. About 15 in tests; the pages are documentation.

## Risks

- **Two commands are not one act.** What the owner types between the text and the Enter joins the turn. The page
  already has the rule for a joined turn: the prefix, and the owner's word for the rest.
- **An Enter that fails after its send** leaves the report in the steward's input, and nothing wakes the steward.
  The command then fails in the supervisor's own session. 0191's row 12f shows whether a supervisor uses the form.
- **`trust/authors` with an entry that cannot be read** passes this command once the bootstrap is published, as
  for an entry of any other person before. `koryph doctor` fails for it.
