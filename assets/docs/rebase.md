<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Rebasing a plan's branch

`koryph rebase <slug>` rebases `plan/<slug>` onto `main` in the worktree that has it checked out,
keeping each commit. Whoever may merge may run it ([autonomy](workflow.md#autonomy)); where the
merge is the owner's, the run that starts a rebase asks for confirmation. It needs the hooks enabled
and a clean worktree; when no worktree has the branch, koryph adds one at
`<parent of the clone>/worktrees/<slug>` and says where. `koryph merge` removes that worktree, as any clean one that has the branch.

1. At a commit that conflicts it stops and is refused, naming the commit and each conflicted file.
2. Resolve each file in that worktree so that both sides' intent survives: what the branch's commit
   changes, as its plan states it, and what `main`'s commits changed. Never drop a side to make the
   change apply, and change nothing else. Stage each file with `git add`; do not commit.
3. Run `koryph rebase <slug>` again. It commits the resolution with the stopped commit's message and
   author, through the commit hooks, and goes on. Repeat until it prints the new tip.

`koryph rebase --abort <slug>` puts the branch back as it was. A resolution is new code: before the
merge, run `verify:` again ([workflow](workflow.md#development-workflow), step 4), and a reviewer
reads the resolved commits with the `git range-diff` the rebase printed and writes a new note naming
the files resolved; that review is no fix cycle ([review](review.md#refinement)).

## Reviewing a resolution

- After `koryph rebase` resolved a conflict, the review reads each resolved commit against its old
  form with the `git range-diff` the rebase printed. A side whose intent the resolution lost, or a
  change beyond the conflict, is a gating finding. It reviews the resolution, not the plan again,
  and is no fix cycle: the reviewer writes a new note that names the files resolved, its
  `Fix cycles:` count unchanged.

## The merge's replay

When `main` has moved and one commit of the branch conflicts while the whole change merges cleanly,
`koryph merge` replays the change as one commit on `main`, once the commit guards pass it, and says
so; that commit's body lists the branch's subjects and keeps their trailers. Only a conflict of the
whole change is refused, naming its files and `koryph rebase`.

Known limit: step 6 of [workflow](workflow.md#development-workflow) does not name this replay, to
keep the supervisor's start within its budget; this page holds it.
