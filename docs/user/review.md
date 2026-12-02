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

Each view shows exactly what the merge adds to `main`: `git diff main...plan/<slug>`.

| Command                              | View                                                                                                                      |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------- |
| `make review P=<slug> OPEN=term`     | The card, then a side-by-side diff through `delta`; without `delta` (outside the dev shell) a plain `git diff`, saying so |
| `make review P=<slug> OPEN=worktree` | The card, then a detached review worktree under the git directory's `koryph-review/<slug>`, with the change staged        |
| `make review-done P=<slug>`          | Removes the review worktree                                                                                               |

Open the review worktree in an editor and use its staged-changes view. The next review of the same
plan replaces it. Neither view moves the branch or `main`.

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

`make merge P=<slug>` (owner only) merges in one run:

1. It checks every commit's files, the signed approval, the authors and that there are no merge
   commits.
2. If `main` has moved, it rebases the tip in a temporary worktree and runs each entry of the
   plan's `verify:` list there, as one shell command, showing the output. A failing command or a
   conflict stops it, naming the cause; the branch and `main` stay where they were. Only a tip
   that passed every command becomes the branch.
3. It prints the card and the diffstat for the commits it pinned, asks to fast-forward `main` to
   that tip, and refuses if `main` or the branch has moved since.

The rebase changes the tip's id, so a `CONFIRM=<id>` taken from an earlier card is refused:
answer `y` on the terminal, or re-run with the id the merge prints. Verify commands run in the
current dev shell, with the merge's own make variables removed.
