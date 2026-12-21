<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Review and merge a plan

**Status:** editor bindings are planned.

## The card

`koryph review` (`koryph help review`) prints one card for `plan/<slug>` against `main`. It
changes nothing. `koryph merge` (`koryph help merge`) prints the same card and takes the
reviewer's note into the done commit.

```text
plan/<slug> against main
size     <product> product lines added, <ratio>x of the expected <size>; tests +<tests>, docs +<docs>, removed -<removed>; the tip holds <total> product lines
cycles   <fix_cycles> allowed by refinement.fix_cycles; more need a 'Past the cycles:' line in the note
files    in: inside the files: of plans/<slug>.md on main; OUT: outside
  in   <path>
commits
  <id> <subject>
rebase   none needed: plan/<slug> is on top of main
independence <level> (implementer <harness> <model>, reviewer <harness> <model>)
claims   the reviewer's note; koryph does not check that its claims are true:
  <note>
warning  the note states <n> fix cycles, over refinement.fix_cycles: <fix_cycles>
warning  the tip holds <total> product lines, over refinement.ceiling: <ceiling>
approve  plans/<slug>.md at <id>: koryph merge <slug> <NOTE>, or in owner mode with CONFIRM=<id>
```

`size` sorts each path by the `refinement` [globs](config.md#koryphtoml); removed lines are those of
product code, tests and docs. `<total>` is the product lines of the files in the commit the card
is for: the branch's tip, or its rebased copy when `koryph merge` rebases; `plans/` is left out,
and the `refinement` settings are those on `main` when the review or merge starts.
Over a nonzero `refinement.ceiling`, a `warning` gives both numbers and refuses nothing.
`cycles` gives `refinement.fix_cycles`; its `warning` gives both numbers when the note's
`Fix cycles:` count is over it, and otherwise appears when the note holds a `Past the cycles:`
reason ([refinement](../../assets/docs/review.md#refinement)). For the rebase and confirmation
rules, see [the merge step](../../assets/docs/workflow.md#development-workflow). Without a note,
`claims` is `none: no note was given`. `claims` and the fix cycles' `warning` read the note; every
other line comes from git, `koryph.toml` and the user's settings.

## Seeing the change

`koryph diff` (`koryph help diff`) shows the branch against its merge base with `main`
(`git diff main...plan/<slug>`) side by side through `delta`. Without a slug it takes the plan of
the branch checked out, and refuses on any other branch.

## Merging

[Merge procedure](../../assets/docs/workflow.md#development-workflow), step 6. When the branch
conflicts with `main`, `koryph merge` replays it as one commit when the whole change merges cleanly;
otherwise `koryph rebase` (`koryph help rebase`) stops at each conflict for you to resolve.

### Rebasing

`koryph rebase <slug>` rebases `plan/<slug>` onto `main` in the worktree that has it checked out,
keeping each commit. Whoever may merge may run it
([autonomy](../../assets/docs/workflow.md#autonomy)); where the merge is the owner's, the run that
starts a rebase asks for confirmation. It needs the hooks enabled and a clean worktree; when no
worktree has the branch, koryph adds one at `<parent of the clone>/worktrees/<slug>` and says
where.

1. At a commit that conflicts it stops and is refused, naming the commit and each conflicted file.
2. Resolve each file in that worktree so that both sides' intent survives: what the branch's commit
   changes, as its plan states it, and what `main`'s commits changed. Never drop a side to make the
   change apply, and change nothing else. Stage each file with `git add`; do not commit.
3. Run `koryph rebase <slug>` again. It commits the resolution with the stopped commit's message and
   author, through the commit hooks, and goes on. Repeat until it prints the new tip.

`koryph rebase --abort <slug>` puts the branch back as it was. A resolution is new code: before the
merge, run `verify:` again, and a reviewer reads each resolved commit against its old form with the
`git range-diff` the rebase printed. A side whose intent the resolution lost, or a change beyond the
conflict, is a gating finding. That review is no fix cycle: the reviewer writes a new note that
names the files resolved, its `Fix cycles:` count unchanged.
