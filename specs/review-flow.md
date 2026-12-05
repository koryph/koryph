<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Review and merge a plan from the editor

This spec describes the shell version (commit `bf21750`); the [engine spec](engine.md) has
replaced it.

## Problem

Merging a finished plan takes a manual sequence:

1. `make merge`, which rebases and stops;
2. re-running the plan's checks by hand;
3. `make merge` again;
4. `make push`.

Reviewing the change means assembling diffs, sizes and the implementer's notes from several
places. The owner wants to look at each plan's result in their editor's diff view or the
terminal, send feedback to the chat, and approve with one key or one short message. Every guard
rail stays: only the owner's own action moves `main`.

## Behaviour

### The review card

`make review P=<slug>` prints one card. It reads only, and every number comes from git except
the implementer's notes:

- the plan's expected size and the branch's actual lines added and removed, with the ratio
  (installed files excluded);
- the changed files, each marked as inside or outside the plan's `files:`;
- the commits;
- the known limits the branch adds;
- whether the branch is on top of `main`, or the merge will rebase it first;
- the implementer's report, labelled as claims: verify results, review rounds and surprises.
  It is read from a git note on the branch tip (`refs/notes/koryph`). That note is never part
  of a commit, never pushed by default, and its absence is shown, not an error.
- the approval line: the plan, the short commit id the card was made for, and how to approve.

### Seeing the change

The card offers three views of exactly what the merge adds to `main`:

| Where              | How                                                                                                                                                                                                                                                  |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| VS Code or Cursor  | `make review P=<slug> OPEN=code` or `OPEN=cursor` creates a throwaway review worktree in which the branch's change is staged, opens it in the editor, and binds a key to Git: Open Staged Changes, the multi-file diff view. No extension is needed. |
| Terminal or Rex    | `make review P=<slug> OPEN=term` shows a side-by-side diff in the terminal (`delta`). With Rex, a Rex tab holds the card and the diff in two panes.                                                                                                  |
| GitLens (optional) | The card prints a GitLens comparison link for editors that have GitLens.                                                                                                                                                                             |

The review worktree is detached and removed by `make review-done` or the next review. The plan
branch and `main` never change.

### Feedback

The owner selects lines in the review worktree and sends them to the chat with the Claude Code
extension (the selection is attached; Option+K inserts `@file#lines`), or types in the Claude
Code pane in Rex. The agent fixes the plan branch. A new review shows the new commit id, and
approval is accepted only for the commit id the owner last saw.

### Approving

| Way                                             | What happens                                                                                                                                                                                                                                                                                                        |
| ----------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Key or task in VS Code or Cursor                | runs `make merge P=<slug>` in the editor's terminal; it shows the commits and the owner presses `y`                                                                                                                                                                                                                 |
| Key in Rex                                      | the same, in a Rex pane                                                                                                                                                                                                                                                                                             |
| A typed chat message: `merge <slug> <short id>` | a Claude Code hook, run by the harness on the owner's typed text and never by the model, runs `make merge` with that commit id and hides the message from the model. It refuses unless the message was typed by the owner in this session. Shipped only if the harness proves a prompt's origin (see out of scope). |

`make merge` itself changes in one way. When the branch is behind `main`, it still rebases, but
then runs the plan's local `verify:` commands itself and, if they pass, continues to the
confirmation. It stops as today when they fail or the rebase conflicts. Commands that start with
`make remote` run too, with the output shown. One approval therefore takes a plan from review to
`main`. `make push` gets the same key and message forms.

### Guard rails unchanged

- Agents still cannot run `make merge`, `make push`, `make approve` or `make release`.
- The task, key binding and hook run only on the owner's keystroke or typed message.
- `make merge` merges only the commit the owner confirmed. A branch that moved after the card
  was shown is refused.

## Acceptance criteria

- [ ] AC1: `make review` prints the expected and actual sizes, the ratio, every changed file
  marked against `files:`, the commits, added limits, rebase state and the approval line; it
  changes no branch, ref or file outside the review worktree.
- [ ] AC2: without a note the card says so; with one it shows the note under "claims".
- [ ] AC3: in the review worktree, the staged changes equal `git diff main...plan/<slug>`,
  even when `main` has moved since the branch point.
- [ ] AC4: `make review-done` removes the review worktree and leaves the plan branch as it was.
- [ ] AC5: `make merge` on a branch behind `main` rebases, runs the plan's `verify:`, and asks
  for confirmation only when every command passed; a failing command stops it with the output.
- [ ] AC6: `make merge` refuses a branch whose tip differs from the confirmed commit id.
- [ ] AC7: the editor task and key binding run `make merge` for the plan under review in
  VS Code and in Cursor, from the review worktree's window.
- [ ] AC8: the Rex binding opens the review layout and runs the merge in a pane.
- [ ] AC9 (only if shipped): the chat hook merges on a typed `merge <slug> <id>` with the
  current tip, refuses a stale id, refuses a message that did not come from the owner's typing,
  and the model never sees the message.

## Out of scope

- An editor extension of koryph's own.
- Approval from a message whose origin the harness cannot prove. If Claude Code's hook input
  does not distinguish a typed prompt from a message sent by another session, a scheduled task
  or a subagent, the chat form is not shipped and the key binding is the only one.
- Pushing the git notes, or showing them anywhere but the card.
