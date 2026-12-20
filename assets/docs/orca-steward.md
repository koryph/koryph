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
| Answer    | `orca orchestration send --to run:<supervisor's Run> --type handoff --subject 'steward: answer to <message>' --body '<answer>' --json`. The supervisor's mail names its Run; `<message>` is that mail's id.                                                                                                                                                                | **Status:** planned. Do not use `reply`: its mail has the type `status`, which is not meant to wake. Tell the owner that you sent it, not that it arrived: when the supervisor does not go on, the owner types the answer in its terminal                                                                                                  |
| Close     | `orca terminal close --terminal <handle> --json`, on the owner's word and only for a terminal you started. When a designer ended without a steering commit, first have the owner keep its report: step 8 of your role page needs the list in it.                                                                                                                           | It ends the session and drops its transcript                                                                                                                                                                                                                                                                                               |

`<clone>` is the clone's absolute path.

## Take up the Run

**Status:** planned.

1. `orca orchestration run-use --id <run> --json`, then `orca orchestration check --run <run> --json` for the
   unread mail. It returns one batch: run it again until it returns none.
2. The steward before you may have read a question and not answered it. Read
   `orca orchestration inbox --terminal run:<run> --limit 50 --full --json`, and for each question the mailbox of
   the Run it names, `--terminal run:<supervisor's Run>`, for a mail with the subject
   `steward: answer to <message>`, the question's id. It shows only that an answer was sent.
3. Put each question to the owner that has no such mail, or where it is unclear that the supervisor got it: they
   may have answered in its terminal.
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
is answered, ignore a later mail that answers it, unless it corrects who typed the answer: then the
question may be open again. When a send is refused, tell the owner here.
```

## Limits

- You start no worker: never run `task-create`, `worker-start`, `dispatch` or `agent launch`, and never
  type into another session's terminal.
- One supervisor at a time in a project until a recorded run shows two.
- A supervisor's own permission prompt wakes nobody: the owner answers it in that terminal.
- After an Orca restart every handle is stale: list again and take up your Run again.
- Any program of the owner's user can read and send this mail. Put no secret into it.
