<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Development workflow

Every change, by a person or an agent, goes through the same loop. It exists so that the owner
knows, before any code is written, exactly which files will change and how the result is
proven.

```mermaid
flowchart LR
  S[Spec<br/>specs/slug.md] --> P[Plan<br/>plans/slug.md<br/>files + verify]
  P -->|owner signs<br/>make approve| I[Tracker issue<br/>becomes ready]
  I -->|supervisor claims,<br/>assigns worktree| W[Implementer<br/>branch plan/slug]
  W -->|hooks: scope, secrets,<br/>format, message; under 2 s| W
  W --> V[Supervisor runs<br/>verify commands]
  V --> R[Reviewer on a<br/>different harness]
  R --> H[Owner reviews diff,<br/>make merge: fast-forward]
  H -->|make push,<br/>owner approves| M[origin/main]
```

## Steps

1. **Spec.** The owner and a planning session write `specs/<slug>.md`: the behaviour and its
   acceptance criteria ([format](../../specs/README.md)).
2. **Plan.** The same session writes `plans/<slug>.md`: the files that may change, the order of
   work and the `verify:` commands ([format](../../plans/README.md)), normally inside one
   component; a change that crosses components becomes a contract plan plus one plan per
   component ([architecture](architecture.md)). It commits each on `main`
   as `draft`. The owner reads it and runs `make approve P=<slug>`, which commits
   `status: approved` signed with the owner's key; the scope guard accepts no other approval.
   When the project has a tracker, an issue points at the plan.
3. **Implement.** The supervisor claims the issue and assigns an implementer in a fresh
   worktree on branch `plan/<slug>`. The implementer changes only the
   plan's files and runs the local verify commands.
4. **Verify.** The supervisor runs every `verify:` command, locally or on compute hosts once
   koryph's compute runner exists (plan 0002).
5. **Review.** A reviewer on a different harness applies [review.md](review.md).
6. **Merge.** The owner reviews the change with `make review P=<slug>` ([review](../user/review.md))
   and runs `make merge P=<slug>`. It checks the scope, the signed approval and the author of
   every commit on the branch, not only the net diff. If `main` has moved, it rebases the tip in a
   temporary worktree, runs the plan's `verify:` commands there without the merge's make
   variables, and checks the rewritten commits again; a failing command or a rebase conflict
   stops it with the branch and `main` unchanged. The branch must not be checked out or
   mid-rebase in any worktree: finish or abort a rebase there, then detach it
   (`git -C <worktree> switch --detach`) or remove the
   worktree first. It then prints
   the review card, asks for confirmation and fast-forwards `main` to exactly the confirmed
   commit, then marks the plan `done`. `main` never gets merge commits.
7. **Push.** `make push` (an agent may start it; Claude asks the owner first) shows the
   commits that would reach `origin/main` and pushes only a fast-forward with no merge
   commits. A diverged `origin/main` stops for the owner.

`make approve`, `make merge` and `make push` refuse outside the dev shell. Without a terminal
(for example `!` inside a harness), confirm `make merge` and `make push`
with `CONFIRM=<commit>`: the short id of the commit they print, so a branch or `main` that moves
after you looked is refused.

## Guard rails

| Guard               | Where                                             | What it stops                                                                                                                                         |
| ------------------- | ------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| Scope guard         | `hooks/pre-commit` → `scripts/plan.sh check`      | Committing a file the approved plan does not list (both paths of a rename); committing code directly on `main`; committing on any other branch        |
| Secret scan         | `hooks/pre-commit`, `hooks/pre-push`              | Credentials in a commit or a push                                                                                                                     |
| Format check        | `hooks/pre-commit` → `scripts/fmt.sh`             | Unformatted staged content (what is committed, not the working tree)                                                                                  |
| Commit messages     | `hooks/commit-msg`                                | Subjects that are not Conventional Commits (`type(scope)!: subject`, 72 characters by default); adds `Plan:` and `Issue:` (when set) on plan branches |
| Author identity     | `hooks/pre-commit`                                | Commits whose author email is not in `trust/authors` or `trust/approvers` (for example a global work address)                                         |
| Signed approval     | `scripts/plan.sh`, `trust/approvers`              | Implementing or merging a plan whose approval is not signed by a key in `trust/approvers` on `main`                                                   |
| Linear history      | `scripts/plan.sh merge`/`push`, `hooks/pre-push`  | Merge commits on `main`; pushes to `main` that are not fast-forwards; deleting `main` on the remote                                                   |
| Harness permissions | `.claude/settings.json` (Claude and Grok read it) | Approve, merge, raw push, git config, hook bypass, vault access                                                                                       |

What may change directly on `main`, the commit rules and extra formatters are project settings
in [`koryph.toml`](../user/config.md), read from `main`.
`hooks/` and `scripts/` are under `assets/` here and under `.koryph/` in a project.
Hooks never run tests. Tests run where the plan's `verify:` says, so a commit stays fast.
`make setup` enables the hooks once per clone. Every refusal names its next step; when a guard
stops you, see [troubleshooting](../user/troubleshooting.md). GitHub cannot protect branches on this free
private repository, so these local checks and the owner's confirmation are the enforcement
([decision 0001](../decisions/0001-reboot.md)).

## Adding a check

Checks accumulate silently; that is how the previous codebase ended up with validation
dominating every change ([decision 0001](../decisions/0001-reboot.md)). So:

- Add a check only to prevent a failure that has happened or would be costly or irreversible,
  and only when the cause cannot be removed instead (delete the duplicate, change the design).
- A check runs where its trigger is: in the `verify:` of plans whose `files:` touch what it
  guards. Only checks that any commit can trip (secrets, scope, identity) run in hooks, within
  the 2-second budget.
- The plan is the selector: the planner lists the relevant checks, the owner reviews them when
  signing. No automatic selection layer.
- A check's script names the paths it guards in a comment, so planners know when to list it.

## The shared workflow is a reference copy

`assets/` holds the shared workflow exactly as a project installs it in `.koryph/`; the
installed layout and how a project overrides it are in the
[project assets spec](../../specs/project-assets.md). koryph's `Makefile` includes
`assets/workflow.mk` and sets `KORYPH_HOOKS` so `make setup` keeps `core.hooksPath` at
`.githooks/`, which forwards to `assets/hooks/`; `flake.nix` imports `assets/nix/tools.nix`.
Keep these files generic.

## Changing the rules

The guard rails, `AGENTS.md` and the harness settings change through the same loop, in a plan
that lists them. Agent permissions ask the owner before editing them.
