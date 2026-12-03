<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

Agent rules shared by every project: [.koryph/AGENTS.md](.koryph/AGENTS.md). Read them first.

# koryph: agent instructions

What koryph is: [README.md](README.md). The shared rules apply to every harness.

## Hard rules

- koryph is generic. Never add anything specific to one project (its name, paths, hosts,
  accounts or rules); project settings live in each user's `~/.config/koryph/`.
- Components reach each other only through their contracts ([architecture](docs/dev/architecture.md)).
- Before proposing a new tool, gate, check or orchestration feature, check it against
  [decision 0001](docs/decisions/0001-reboot.md). Reuse what Orca already does.
- Until the engine cutover the review rules in force here are `assets/docs/review.md` on `main`,
  not the installed copy.

## Delegation

Until the engine's first release the owner delegates the engine work
([decision 0004](docs/decisions/0004-engine.md)) to one coordinating session:

- The coordinator runs `make approve`, `make merge` and `make push` for the engine work's plans,
  on the planning tier. Implementation goes to the standard tier and review to a different
  harness; the loop and budgets of [review](assets/docs/review.md) apply.
- Approvals are signed with the repository's configured key; each plan's record says the
  approval was delegated.
- The shared rule against approving, merging and pushing still binds every other agent.
- The coordinator never releases, tags, changes `trust/`, this section or the harness
  permissions, and never publishes the repository.
- The plan that ships the engine's first release removes this section.

## Commands

Work comes from the tracker: `bd ready` lists open issues, `bd show <id>` reads one. The tracker
holds coordination only.

## Where things are

Load only what the task needs: start from [docs/README.md](docs/README.md) and follow the
indexes to one page ([context](docs/dev/context.md)).

The previous implementation (`koryph/koryph-old`) is a source of ideas and example code only.
Never copy from it without the plan saying which pieces to lift.
