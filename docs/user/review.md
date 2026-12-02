<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Review and merge a plan

**Status:** implemented: the card, the terminal and worktree views, the note and the one-step
merge. Editor bindings are planned.

## The card

`make review P=<slug>` prints one card for `plan/<slug>` against `main`. It changes nothing.

| Line      | Shows                                                                                                   |
| --------- | ------------------------------------------------------------------------------------------------------- |
| `size`    | Lines added plus removed, against the plan's `size:`; installed `.koryph/` files are left out           |
| `files`   | Every changed file, `in` or `OUT` of the plan's `files:` on `main`                                      |
| `commits` | The branch's commits                                                                                    |
| `limits`  | Lines the branch adds under a `Known limits` heading in any file; limits written elsewhere are not seen |
| `rebase`  | Whether the branch is on top of `main`, or `make merge` will rebase it first                            |
| `claims`  | The implementer's note, not checked by koryph, or that there is none                                    |
| `approve` | The plan, the short id of the tip the card was made for, and the command that merges it                 |

Every line except `claims` comes from git.

## Seeing the change

Each view shows the branch against its merge base with `main`: `git diff main...plan/<slug>`. When
`main` has moved, the merge rebases the branch and verifies the rebased result.

| Command                              | View                                                                                                                      |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------- |
| `make review P=<slug> OPEN=term`     | The card, then a side-by-side diff through `delta`; without `delta` (outside the dev shell) a plain `git diff`, saying so |
| `make review P=<slug> OPEN=worktree` | The card, then a detached review worktree under the git directory's `koryph-review/<slug>`, with the change staged        |
| `make review-done P=<slug>`          | Removes the review worktree                                                                                               |

Open the review worktree in an editor and use its staged-changes view. Only another review of the
same plan replaces it. Neither view moves the branch or `main`.

## The note

The implementer or supervisor writes verify results, review rounds and surprises in a Markdown
file and attaches it to the branch tip:

```sh
make review-note P=<slug> FILE=<path>
```

A new note replaces the old one. Notes live under `refs/notes/koryph` in the local clone:
`make push` pushes only `main`, never notes. Once the rebased tip passes its verify commands,
`make merge` copies the note to it, headed with the commit it was written for; a commit added
later has none until a new note is attached.

## Merging

`make merge P=<slug>` (owner only, inside the dev shell) runs the sequence in
[workflow](../dev/workflow.md) step 6. It refuses while `plan/<slug>` is checked out or mid-rebase
in any worktree: finish or abort a rebase there, then detach it
(`git -C <worktree> switch --detach`) or remove the worktree. A rebase
changes the tip's id, so a `CONFIRM=<id>` from an earlier card is refused: answer `y` on the terminal, or re-run with the id the merge prints.
