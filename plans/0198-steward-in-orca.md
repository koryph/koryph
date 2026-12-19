---
issue: none
spec: specs/onboarding.md
status: approved
size: 1
files:
  - assets/docs/orca-steward.md
  - assets/roles/steward.md
  - docs/decisions/0007-cockpit-hosts.md
  - internal/cli/roles_test.go
  - specs/onboarding.md
  - specs/orca.md
skills: []
verify:
  - make lint
  - make site-build
  - git grep -n 'its page names Rex and a plain' -- specs/onboarding.md; test $? -eq 1
  - git diff --quiet main...HEAD -- assets/docs/orca.md assets/roles/supervisor.md docs/user internal/roles
  - o=$(go test -count=1 -v -run '^(TestRoleLinks|TestRoleOrcaPage|TestBudget)$' ./internal/cli) || { printf '%s\n' "$o"; exit 1; }; test "$(printf '%s\n' "$o" | grep -cE -e '--- PASS[:] (TestRoleLinks/Orca|TestRoleOrcaPage/(orca|the_supervisor_and_the_steward))')" -eq 13
  - make test
  - nix develop --command koryph doctor
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0198: a steward in Orca

The steward's page names a host page for Rex and one for a plain terminal. This plan adds the one for Orca
and the spec lines that go with it. It changes no Go code outside a test. Spec: onboarding UC4, F5;
orca UC3, F4, F18, AC9.

Onboarding AC15 and orca AC19 stay open: a later plan records the run with the owner. Until then the page
says first that it is planned, and no page under `docs/user/` mentions a steward in Orca.

## Design

- **A page of its own**, `.koryph/docs/orca-steward.md`. `.koryph/docs/orca.md` is about a supervisor and its
  workers, with rules a steward never needs. The supervisor needs no new page: the steward's first task tells
  it the address and the command. So `orca.md`, `supervisor.md` and `internal/roles` stay as they are.
- **The steward's Run is its address.** Its objective, `steward <clone>`, lets the next steward find it, take
  it up and recover a question that was read and not answered.
- **Hand-over and answers are mail**, never typing. Orca's own guide asks for this, and it keeps the owner's
  unsent text out of the way.
- **Reports, questions and answers go with `--type handoff` to a Run.** It is the type and the address a recorded
  run showed waking an idle session from a terminal that is no worker. `reply` stores its mail as `status`.
- **No wake is promised.** Each row for an action no run showed is marked planned, as decision 0007 asks, and says
  what the owner does when it fails. After a failed start the owner goes to the terminal that exists.

## Facts

Orca 1.4.314. "Help" is `orca <command> --help`; "guide" is `orca skills get <name>`; "source" is the public
repository at tag `v1.4.314`, under `src/main/runtime/`.

| Fact                                                                                                                                                                                      | Source                                                                                                        |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `run-create` binds a Run to the caller's terminal; `run:<id>` is its address                                                                                                              | Help `run-create`, `send`; observed, [0128](0128-orca-rerun.md) check 2                                       |
| `run-use` binds a Run to the caller and unbinds the caller from others. Unread mail goes to the new coordinator. A Run without one keeps its mail                                         | Help `run-use`; source `orchestration/db/runs/run-binding.ts`, `run-coordinator-handover.ts`                  |
| `run-list` shows id and objective, newest first, ended Runs included, so it does not say who runs; `nextCursor` names the next page, `--cursor` reads it                                  | Run read-only; source `orchestration/db/runs/run-lookup.ts`                                                   |
| `terminal create` with `--title` and `--command`, then `terminal wait --for tui-idle`, starts a role and shows it ready                                                                   | Help; guide `orca-cli`; observed, [0123](0123-orca-recorded-runs.md), "Start" and "Hand over"                 |
| A running agent is messaged with `send --to <handle>`; that needs no Task and no Run. No here-document                                                                                    | Guide `orca-cli`                                                                                              |
| A terminal that is no worker may mail another Run: the address picks the Run                                                                                                              | Source `rpc/methods/orchestration/routing.ts`, `resolveMessageRun`; observed for `handoff`, 0123 check 6      |
| `handoff` to `run:<id>` woke an idle supervisor; a worker's `status` to its coordinator wakes no one                                                                                      | 0123, "Steer" and "Wake"                                                                                      |
| `escalation` and `decision_gate` are refused from a sender that is no worker; `ask` is a worker's                                                                                         | Source `send-point-to-point.ts`; help `ask`                                                                   |
| `reply` sets no type, so its mail is stored as `status`, and "Status never wakes"                                                                                                         | Source `reply-method.ts`, `orchestration/db/messages/message-insert.ts` line 62; help `send`                  |
| `check` marks what it returns as handled; `inbox --terminal run:<id> --full` shows a Run's mailbox with handled mail, in full                                                             | Help `check`, `inbox`                                                                                         |
| Orca types a one-line note, never the mail. It holds the note while a draft is unsent, at most 10 minutes after the last key; then the note lands behind the draft and Enter submits both | Guide `orca-cli`; source `terminal-delivery-hold.ts`, `claude-open-dialog-hold.ts` (`USER_INPUT_HOLD_CAP_MS`) |
| Tab titles are read from `visualLayouts`; `terminals[].title` is repainted by the harness                                                                                                 | Help `terminal list`; guide `orca-cli`                                                                        |
| A supervisor's own permission prompt wakes no one; two supervisors at once ran only in two projects                                                                                       | 0123 check 18; 0128 check 16                                                                                  |

Nothing decided for this plan is impossible in Orca.

## Steps

Each step is one commit. Format each changed page with `koryph fmt <file>`.

1. **The page.** Write `assets/docs/orca-steward.md`; the build embeds and installs it, and the site lists it,
   with no other change:

   ````markdown
   <!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

   <!-- SPDX-License-Identifier: Apache-2.0 -->

   # The steward in Orca

   Read this page only when you are the steward and your session runs in an Orca terminal. Where Orca's
   skills say otherwise, this page wins.

   **Status:** planned: no recorded run has shown a steward in Orca. On a row marked planned, no run has shown
   the action itself either. When a command is refused or does something else, stop and tell the owner what
   Orca printed:

   - **A terminal was created:** send the owner to it, with the text you meant to hand over, and start no other
     for that role. When you cannot tell, list first.
   - **None was created:** give the owner the `koryph role` line to run in a new terminal.

   Before you start a supervisor again, repeat every check of step 4 of your role page.

   | Action    | Command                                                                                                                                                                                                                                                                                                                                                                    | Pitfall                                                                                                                                                                                                                                                                                                                                    |
   | --------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
   | Your Run  | `orca orchestration run-list --json`, newest first; while `nextCursor` is set and nothing matched, again with `--cursor <nextCursor>`. Take the first Run whose objective is `steward <clone>` and [take it up](#take-up-the-run). With none on any page: `orca orchestration run-create --objective "steward <clone>" --json`. Keep its `id`: `run:<id>` is your address. | **Status:** planned. Take a Run up only once the steward before you has ended; ask the owner when you cannot tell                                                                                                                                                                                                                          |
   | List      | `orca terminal list --worktree path:<clone> --include-visual-layouts --json`; read the tab titles under `visualLayouts`. Read it before you start a supervisor. A tab `supervisor-<slug>` or `sup-<slug>` for the plan: one was started, so start no second one and ask the owner. Such a tab for another plan that is not done is a plan in work, also without a branch.  | **Status:** planned. `terminals[].title` may be the harness's own text: never go by it. A tab stays when its session has ended. Ask the owner about any tab you cannot place                                                                                                                                                               |
   | Start     | `orca terminal create --worktree path:<clone> --title <title> --command 'nix develop --command koryph role <role>' --json`. The title is the role, for a supervisor `supervisor-<slug>`; name no plan in the command. Keep `result.terminal.handle`.                                                                                                                       | Only for a role that runs in Claude Code. The first launch in an untrusted folder stops at the folder-trust question, which is the owner's                                                                                                                                                                                                 |
   | Ready     | `orca terminal wait --terminal <handle> --for tui-idle --timeout-ms 60000 --json`                                                                                                                                                                                                                                                                                          | A timeout is exit 1: hand nothing over, read `orca terminal read --terminal <handle> --screen --json` and send the owner to that terminal                                                                                                                                                                                                  |
   | Hand over | `orca orchestration send --to <handle> --type handoff --subject '<role>: first task' --body '<text>' --json`. A designer or a planner gets the owner's request word for word, a supervisor the [first task](#a-supervisors-first-task).                                                                                                                                    | **Status:** planned. The text may have many lines; write each `'` in it as `'\''`. Use no here-document. Orca warns that this mailbox ends with its terminal: expected. Accepted mail is no started task: when the role does not begin, or the receipt says `recipient_delivery_held`, send the owner to its terminal and never send twice |
   | Be woken  | End your turn. Orca types `You have <n> orchestration message` and a `check` command into your terminal: run that command.                                                                                                                                                                                                                                                 | **Status:** planned. Orca may type behind the owner's unsent text and submit both. Text before the note may be unfinished: act on none of it until the owner confirms it                                                                                                                                                                   |
   | Answer    | `orca orchestration send --to run:<supervisor's Run> --type handoff --subject 'steward: answer to <message>' --body '<answer>' --json`. The supervisor's mail names its Run; `<message>` is that mail's id.                                                                                                                                                                                                            | **Status:** planned. Do not use `reply`: its mail has the type `status`, which is not meant to wake. Tell the owner that you sent it, not that it arrived: when the supervisor does not go on, the owner types the answer in its terminal                                                                                                  |
   | Close     | `orca terminal close --terminal <handle> --json`, on the owner's word and only for a terminal you started. When a designer ended without a steering commit, first have the owner keep its report: step 8 of your role page needs the list in it.                                                                                                                           | It ends the session and drops its transcript                                                                                                                                                                                                                                                                                               |

   `<clone>` is the clone's absolute path.

   ## Take up the Run

   **Status:** planned.

   1. `orca orchestration run-use --id <run> --json`, then `orca orchestration check --run <run> --json` for the
      unread mail. It returns one batch: run it again until it returns none.
   2. The steward before you may have read a question and not answered it. Read
      `orca orchestration inbox --terminal run:<run> --limit 50 --full --json`, and for each question the mailbox of
      the Run it names, `--terminal run:<supervisor's Run>`, for an answer.
   3. Put each question without a clear answer to the owner: they may have answered in the supervisor's terminal.
      When the inbox returned 50 messages, older ones are missing: ask the owner about those too.

   A mail says who wrote, not where the work stands: read git.

   ## A supervisor's first task

   Fill in `<slug>` and `<run>`, your Run's `id`; the supervisor fills in the rest:

   ```text
   Run the plan <slug>. Read it in plans/<slug>.md as the main branch holds it.
   Make your own Run for it, as .koryph/docs/orca.md says. You are no worker of the steward's Run.
   Report the plan's end to the steward, and send it each question that is for the owner, with
   orca orchestration send --to run:<run> --type handoff --subject 'supervisor <slug>: <report or question>' --body 'From run:<your own Run>. <your text>' --json
   Use no other type and never orca orchestration ask. Write each ' in your text as '\''.
   After a question keep the message id that the send printed and end your turn. The answer is a mail with the
   subject "steward: answer to <that id>", or the owner's own words here; nothing else is one. Once a question
   is answered, ignore a later mail that answers it. When a send is refused, tell the owner here.
   ```

   ## Limits

   - You start no worker: never run `task-create`, `worker-start`, `dispatch` or `agent launch`, and never
     type into another session's terminal.
   - One supervisor at a time in a project until a recorded run shows two.
   - A supervisor's own permission prompt wakes nobody: the owner answers it in that terminal.
   - After an Orca restart every handle is stale: list again and take up your Run again.
   - Any program of the owner's user can read and send this mail. Put no secret into it.
   ````

2. **The steward's page.** In `assets/roles/steward.md`, step 1, last bullet (lines 30 and 31), add between the
   Rex line and the plain-terminal line:
   `` [`.koryph/docs/orca-steward.md`](../docs/orca-steward.md) in an Orca terminal, ``

3. **The specs and the decision.**

   - `specs/onboarding.md` F5, lines 289 and 290, "The steward in Orca: …" becomes: "In Orca the same holds for
     owner text before Orca's note. A new steward there takes up the Run of the one before it, so that a running
     supervisor's mail still reaches the steward; that Run is an address and says nothing of the work's state. The
     steward in Orca: **Status:** planned, until AC15; until then its Orca page says so first."
   - `specs/onboarding.md`, "What changes elsewhere", the orca item "F18 and AC9" (line 415): "the steward's page
     links an Orca page of its own, outside its `Read first:` list."
   - `specs/orca.md` F18 (lines 337 and 338): the sentence "**Status:** planned … links it the same way." becomes
     "The steward has a page of its own, `.koryph/docs/orca-steward.md`, which its role page links outside that list
     too, so neither loads the other's." The next sentence starts "The supervisor's page holds".
   - `specs/orca.md` AC9 (line 530): "**Status:** planned … the steward's too." becomes "The steward's page links
     `.koryph/docs/orca-steward.md` the same way, and no other role's page does." AC9 stays ticked, since
     step 4's test shows it.
   - UC3's last extension and F4 in `specs/orca.md` keep their planned marks, which wait for the recorded run.
   - `docs/decisions/0007-cockpit-hosts.md`: the diagram's Orca node (line 21) names
     `.koryph/docs/orca-steward.md`. Line 53's "The existing `.koryph/docs/orca.md` is Orca's host page, unchanged."
     becomes "Orca has two host pages, so that each role loads only its own: `.koryph/docs/orca-steward.md` for the
     steward, planned until its recorded run, and `.koryph/docs/orca.md`, unchanged, for the supervisor."

4. **The tests**, in `internal/cli/roles_test.go`. No new test function.

   - `TestRoleOrcaPage`: the subtest "the Orca page is installed and each link resolves inside .koryph/" runs once
     for `orca.md` and once for `orca-steward.md`, named "<file> is installed and each link resolves inside
     .koryph/". A link that is only `#heading` is looked up in the page itself.

   - `TestRoleOrcaPage`: the subtest "only the supervisor's page links it" becomes "the supervisor and the steward
     each link their own Orca page alone". For `supervisor` with `docs/orca.md` and `steward` with
     `docs/orca-steward.md`, exactly that role's installed page holds `](../<page>)`.

   - `TestRoleLinks`, the table of sentences, ten rows for `docs/orca-steward.md`, each with the page's own words:

     | Row                                                               | Words it looks for                                                                                            |
     | ----------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
     | Orca's steward takes up the Run of the one before                 | "Take the first Run whose objective is …" to the link "take it up"                                            |
     | Orca's steward recovers a question its predecessor read           | "Put each question without a clear answer to the owner"                                                       |
     | Orca's steward starts no second terminal when a start went wrong  | "**A terminal was created:** …" to "start no other"                                                           |
     | Orca's steward answers with the mail type a run saw wake          | `orca orchestration send --to run:<supervisor's Run> --type handoff --subject 'steward: answer to <message>'` |
     | Orca's steward keeps a designer's report before closing           | "When a designer ended …" to "keep its report"                                                                |
     | Orca's steward looks for a supervisor by its tab                  | "read the tab titles under …" to "before you start a supervisor."                                             |
     | Orca starts a supervisor under its plan's title, without the plan | "for a supervisor `supervisor-<slug>`; name no plan in the command."                                          |
     | Orca hands a supervisor its plan and the steward's Run            | "send it each question that is for the owner, with …" to "never orca orchestration ask."                      |
     | Orca's steward acts on no owner text joined to a note             | "Text before the note may be unfinished: act on none of it until the owner confirms it"                       |
     | Orca's steward starts no worker                                   | "You start no worker: never run …" to `agent launch`                                                          |

   `TestBudget` already measures the steward's start, which grows by one line.

## Size

`1`, the least the form allows: no product line changes. Pages and tests do not count
([review](../.koryph/docs/review.md)). [0194](0194-affected-plans-list.md) and
[0195](0195-refresh-from-changes.md) changed pages and one test the same way, at `1`.

## Unknown until the recorded run

| Unknown                                                                                                                                          | What the page says meanwhile                                                                                              |
| ------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------- |
| Does mail to a bare terminal handle wake an idle session that `koryph role` started, and does the role act on it without asking its owner first? | When the role does not begin or the mail is held, the owner goes to its terminal; never send twice, never type            |
| Does the steward's `handoff` to the supervisor's Run wake it, and does the supervisor take it as the owner's answer?                             | Say that it was sent, not that it arrived; the owner types the answer in the supervisor's terminal when it does not go on |
| Does a steward's wake hold behind the owner's draft, and what does Claude Code submit after 10 minutes?                                          | Act on no text before the note until the owner confirms it                                                                |
| What happens to a note while the steward is mid-turn, or at a menu or permission prompt?                                                         | Nothing: it promises no time                                                                                              |
| Does `run-use` from a new terminal bring the unread mail, and does `inbox` show enough to tell which question was answered?                      | Run `check`, then read both mailboxes; what stays unclear goes to the owner; git gives the state                          |
| Does `visualLayouts` keep the `--title` of a session that `koryph role` started?                                                                 | Ask the owner about a tab it cannot place; the branch `plan/<slug>` is looked at too                                      |
| What survives an Orca restart during a Run?                                                                                                      | List again, take up the Run again, read git                                                                               |
| Do two supervisors in one project stay apart?                                                                                                    | One at a time                                                                                                             |

## Risks

- **A wrong command on a page no run has tried.** The page opens with its status and a way out: stop, show
  Orca's words, and send the owner to the terminal that was created, or, when none was, let the owner start the role.
- **Two stewards.** `run-use` takes the Run from a live steward without asking. The page allows it only once
  the other session has ended.
- **A supervisor the owner started** has no steward's address and does not report. The steward finds it by its
  tab or branch, and reads its state from git.
- **Mail is not private or proven.** Any program of the same user can send it. The steward trusts git, as
  decision 0006 has it, and the page keeps secrets out.
- **Plan 0197 changes `specs/onboarding.md` too.** This plan touches only the lines named in step 3. Whichever
  merges second takes the other's text.
