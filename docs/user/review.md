<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Review and merge a plan

**Status:** implemented: the card, the terminal and worktree views, the note and the one-step
merge. Editor bindings are planned.

## The card

`make review P=<slug>` prints one card for `plan/<slug>` against `main`. It changes nothing.

The card labels its lines: `size` (added and removed lines; added lines against the plan's `size:`;
installed `.koryph/` files left out), `files` (each `in` or `OUT` of the plan's `files:`), `commits`,
`limits` (lines added under a `Known limits` heading; limits written elsewhere are not seen),
`rebase`, `claims` and `approve` (the tip's short id and the merge command). Every line except
`claims`, the implementer's unchecked note, comes from git.

## Seeing the change

Each view shows the branch against its merge base with `main`: `git diff main...plan/<slug>`. When
`main` has moved, the merge rebases the branch and verifies the rebased result.

| Command                              | View                                                                                                               |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------ |
| `make review P=<slug> OPEN=term`     | The card, then a side-by-side diff through `delta`, which the dev shell provides                                   |
| `make review P=<slug> OPEN=worktree` | The card, then a detached review worktree under the git directory's `koryph-review/<slug>`, with the change staged |
| `make review-done P=<slug>`          | Removes the review worktree                                                                                        |

Open the review worktree in an editor and use its staged-changes view. Only another review of the
same plan replaces it. Neither view moves the branch or `main`.

## The note

The implementer or supervisor writes verify results, review rounds and surprises in a Markdown
file and attaches it to the branch tip:

```sh
make review-note P=<slug> FILE=<path>
```

A new note replaces the old one. Notes live under `refs/notes/koryph` in the local clone;
`make push` never pushes them. `make merge`'s rebase copies each note to the rebased commit; a
commit added later has none until a new note is attached.

## Merging

`make merge P=<slug>` (owner only, inside the dev shell) runs the sequence in
[workflow](../../assets/docs/workflow.md) step 6. A rebase changes the tip's id, so a `CONFIRM=<id>` from an earlier card is refused: answer `y` on the terminal, or re-run with the id the merge prints.
