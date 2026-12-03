<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Development workflow

Every change, by a person or an agent, goes through this loop, so the owner knows before any code
is written which files change and how the result is proven. `koryph` alone lists its commands.

```mermaid
flowchart LR
  P[owner and planning session<br/>write spec, then plan] -->|koryph approve, signed| A[owner or delegate approves]
  A --> W[supervisor assigns worktree<br/>plan/slug]
  W --> I[implementer<br/>hooks guard commits, local verify]
  I --> V[supervisor runs verify]
  V --> R[independent reviewer]
  R --> M[owner or delegate: koryph review, koryph merge<br/>fast-forward, re-verifies if main moved,<br/>plan marked done]
  M -->|koryph push, owner or delegate| O[origin/main]
```

1. **Spec.** The owner and a planning session write `specs/<slug>.md`: the behaviour and its
   acceptance criteria ([format](specs.md)).
2. **Plan.** The same session writes `plans/<slug>.md`: the files that may change, the order of
   work and the `verify:` commands ([format](plans.md)), normally inside one
   component; a change that crosses components becomes a contract plan plus one plan per
   component. It commits each on `main` as `draft`. The approver reads it and runs
   `koryph approve <slug>`, which commits `status: approved` signed with their key; the scope
   guard accepts no other approval. When the project has a tracker, an issue points at the plan.
3. **Implement.** The supervisor claims the issue and assigns an implementer in a fresh
   worktree on branch `plan/<slug>`, started from `main`; no stacking. The implementer changes only the
   plan's files and runs the local verify commands.
4. **Verify.** The supervisor runs every `verify:` command, locally or on a compute host
   (`koryph remote`, [compute](compute.md)).
5. **Review.** A reviewer as [independent](review.md#independence) as the project requires
   applies [review.md](review.md).
6. **Merge.** `koryph review <slug> [<note>]` prints the review card; `koryph merge <slug> <note>`
   merges, `<note>` being the reviewer's note as a Markdown file. It checks the scope, the signed
   approval, the author and `Plan:` trailer of every commit, not only the net diff, and the
   review's independence. If `main` has moved, it rebases a detached copy in a temporary
   worktree, re-runs `verify:` there without the merge's own variables or make's, and checks
   the rewritten commits again; a failing command or conflict stops it with `main` unchanged. It
   prints the card, asks for confirmation when the merge is the owner's, fast-forwards `main` to exactly
   the confirmed commit (never a merge commit) and commits the plan `done`, signed, with the
   note and the `Added:`, `Size:`, `Base:` and `Independence:` trailers. It deletes
   `plan/<slug>` unless a worktree has it checked out or it has moved since. It refuses a branch
   that adds more than `size_cap` (default 2) times the plan's `size:` unless `OVERSIZE=<reason>`
   is set, which goes into the done commit.
7. **Push.** `koryph push` lists the commits that would reach `origin/main` with their
   signatures, asks for confirmation when the push is the owner's, and pushes exactly the
   commit it listed.

Only the owner (and planning sessions the owner runs) commits `specs/`, `plans/` and `docs/`
directly on `main`.

Without a terminal (for example `!` inside a harness), confirm a merge, push or release with
`CONFIRM=<id>`: at least the first 12 characters of the commit it prints, the one `main` moves
to or that is pushed, so a change after you looked is refused.

## Autonomy

`[autonomy]` in `koryph.toml` on `main` sets `approve`, `merge` and `push` each to `owner` (the
default) or `delegate`. Three combinations have names:

| Step    | guided | batched  | autonomous |
| ------- | ------ | -------- | ---------- |
| approve | owner  | delegate | delegate   |
| merge   | owner  | delegate | delegate   |
| push    | owner  | owner    | delegate   |
| release | owner  | owner    | owner      |

A release is the owner's in every mode: `koryph release <version>` signs a tag that must verify
against `trust/approvers` alone, and `[autonomy]` has no key for it.

**Guided** (`approve`, `merge` and `push` all `"owner"`, the default): the owner approves each
plan, reviews each change before its merge, and pushes.

```mermaid
flowchart LR
  A[approve<br/>owner] --> I[implement, verify, review<br/>agents] --> M[merge<br/>owner reviews each change] --> P[push<br/>owner] --> R[release<br/>owner]
```

**Batched** (`approve = "delegate"`, `merge = "delegate"`, `push = "owner"`): agents approve and
merge plan after plan; the owner reviews the accumulated changes at the push and at every
release.

```mermaid
flowchart LR
  A[approve<br/>delegate] --> I[implement, verify, review<br/>agents] --> M[merge<br/>delegate]
  M -->|next plan| A
  M --> P[push<br/>owner reviews the batch] --> R[release<br/>owner]
```

**Autonomous** (`approve`, `merge` and `push` all `"delegate"`): agents approve, merge and push;
the owner releases.

```mermaid
flowchart LR
  A[approve<br/>delegate] --> I[implement, verify, review<br/>agents] --> M[merge<br/>delegate] --> P[push<br/>delegate]
  P -->|next plan| A
  P --> R[release<br/>owner]
```

A delegated step changes three things:

- **Signatures.** An approval or a done commit signed by a key in `trust/delegates` on `main`
  counts, and the commit gets a `Delegated: <step>` trailer. A key in `trust/approvers` counts in
  every mode. An approver's key is still required for a plan whose `files:` could match
  `koryph.toml` or a path under `trust/`, and for a merge with `OVERSIZE`. Push signs nothing.
- **Confirmation.** A delegated merge or push asks for none.
- **Harness rules.** `koryph doctor` stops requiring the deny rules for that step's `koryph`
  command ([guard rails](#guard-rails)).

Each check reads `[autonomy]` and the trust lists as `main` has them when it runs.

## Guard rails

Each hook is a one-line call, `koryph hook <name>`, that `koryph setup` writes into the clone's
git directory once per clone, so every worktree runs it.

| Guard               | Hook or command                                | What it stops                                                                                                                                                              |
| ------------------- | ---------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Scope guard         | `pre-commit`, `pre-applypatch`; `koryph merge` | Committing a file the approved plan does not list (both paths of a rename); on `main`, a file outside `workflow.direct_on_main`; any other branch; a path under `.koryph/` |
| Secret scan         | `pre-commit`, `pre-push`                       | Credentials in a commit or a pushed range                                                                                                                                  |
| Format check        | `pre-commit`, `pre-applypatch`; `koryph lint`  | Unformatted staged content (what is committed, not the working tree)                                                                                                       |
| Commit messages     | `commit-msg`, `applypatch-msg`                 | Subjects that are not Conventional Commits (`type(scope)!: subject`, 72 characters by default); adds `Plan:` and `Issue:` (when set) on plan branches                      |
| Author identity     | `pre-commit`, `pre-applypatch`; `koryph merge` | Commits whose author email is not in `trust/authors` or `trust/approvers` (for example a global work address)                                                              |
| Signed approval     | `pre-commit`; `koryph merge`                   | Implementing or merging a plan whose approval is not signed by a key that counts ([autonomy](#autonomy))                                                                   |
| Size gate           | `koryph merge`                                 | A branch adding more than `size_cap` times the plan's `size:`, `plans/` left out                                                                                           |
| Independence        | `koryph merge`                                 | A review below `review.independence` ([review](review.md#independence))                                                                                                    |
| Linear history      | `pre-push`; `koryph merge`                     | Merge commits on `main`; pushes to `main` that are not fast-forwards; deleting `main` on the remote                                                                        |
| Merge record        | `pre-push`                                     | A commit outside `workflow.direct_on_main` that reaches `main` without being followed by its plan's signed done commit (a `git cherry-pick` or `git revert`)               |
| Harness permissions | `.claude/settings.json`; `koryph doctor`       | Approve, merge, push, release, setup, raw push, git config, hook bypass, vault access                                                                                      |

What may change directly on `main`, the commit rules and extra formatters are project settings
in `koryph.toml`, read from `main`. The harness rules are the baseline in
`.koryph/harness/claude/settings.json`, which `koryph doctor` compares with the project's own.
Hooks never run tests. Tests run where the plan's `verify:` says, so a commit stays fast. Every
refusal names its next step. Where the platform cannot protect branches, these local checks are
the enforcement.

## Adding a check

Checks accumulate silently; that is how the previous codebase ended up with validation
dominating every change. So:

- Add a check only to prevent a failure that has happened or would be costly or irreversible,
  and only when the cause cannot be removed instead (delete the duplicate, change the design).
- A check runs where its trigger is: in the `verify:` of plans whose `files:` touch what it
  guards. Only checks that any commit can trip (secrets, scope, identity) run in hooks, within
  the 2-second budget.
- The plan is the selector: the planner lists the relevant checks, the owner reviews them when
  signing. No automatic selection layer.
- A check names the paths it guards in a comment, so planners know when to list it.

## Changing the rules

A project's `AGENTS.md`, `koryph.toml`, `trust/` and harness settings change through the same
loop, in a plan that lists them; the guard rails and the shared rules change with the koryph
version the project takes. Agent permissions ask the owner before editing them.
