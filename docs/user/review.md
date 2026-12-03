<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Review and merge a plan

**Status:** editor bindings are planned.

## The card

`koryph review <slug> [<note>]` prints one card for `plan/<slug>` against `main`. It changes
nothing. `<note>` is the reviewer's note, a Markdown file; `koryph merge` prints the same card
and takes the note into the done commit.

```text
plan/<slug> against main
size     <n> lines (+<added> -<removed>), <ratio>x of the expected <size>
budget   fix cycles of at most <b1>, <b2>, ... lines
files    in: inside the files: of plans/<slug>.md on main; OUT: outside
  in   <path>
commits
  <id> <subject>
rebase   none needed: plan/<slug> is on top of main
independence <level> (implementer <harness> <model>, reviewer <harness> <model>)
claims   the reviewer's note, not checked by koryph:
  <note>
approve  plans/<slug>.md at <id>: koryph merge <slug>, or with CONFIRM=<id>
```

Lines are counted with `plans/` left out. `budget` appears when the plan states a `size:`
([refinement](../../assets/docs/review.md#refinement)). When `main` has moved, `rebase` says the
merge rebases the branch and runs the plan's verify commands first, and `approve` that the rebase
gives a new id to confirm. Without a note, `claims` is `none: no note was given`. Every line
except `claims` comes from git, `koryph.toml` and the user's settings.

## Seeing the change

`koryph diff [<slug>]` shows the branch against its merge base with `main`
(`git diff main...plan/<slug>`) side by side through `delta`. Without a slug it takes the plan of
the branch checked out, and refuses on any other branch.

## Merging

`koryph merge <slug> <note>` runs the sequence in [workflow](../../assets/docs/workflow.md) step
6\. A rebase changes the tip's id, so a `CONFIRM=<id>` from an earlier card is refused: answer `y`
on the terminal, or re-run with the id the merge prints.
