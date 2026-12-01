<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# koryph: agent instructions

Read this whole file before doing anything. It applies to every harness (Claude Code, Codex, Grok
Build, and any other). koryph lets one person run several AI coding harnesses across several
projects: it extends the [Orca](https://github.com/stablyai/orca) orchestrator with a plugin,
configures projects to work with it, and runs build and test jobs on SSH compute hosts. It is
being rebuilt from scratch in small, reviewed steps; only the development scaffold exists.

## How work happens

Every change follows one loop, described in [docs/dev/workflow.md](docs/dev/workflow.md):

1. **Spec** (`specs/<slug>.md`): what and why, with acceptance criteria.
2. **Plan** (`plans/<slug>.md`): the exact `files:` that may change and the `verify:` commands
   that prove it. The owner approves it with a signed commit on `main`.
3. **Implement** on branch `plan/<slug>` in its own worktree. Touch only the plan's files.
4. **Verify** by running every `verify:` command. Report the real output.
5. **Review** by a different harness. The owner merges (fast-forward only) and approves the
   push; an agent may prepare it with `make push`.

If the task needs a file the plan does not list, stop and say so. Do not work around it.

Implementers and reviewers follow [agents/roles/](agents/roles/); every review applies
[docs/dev/review.md](docs/dev/review.md), whose runaway checks exist because the previous
koryph grew to 400 thousand lines.

## Hard rules

- koryph is generic. Never add anything specific to one project (its name, paths, hosts,
  accounts or rules); project settings live in each user's `~/.config/koryph/`.
- Never approve plans, merge, rebase `main`, push other than through `make push`, or change
  git config. The owner does those.
- Never bypass hooks (`--no-verify`, `core.hooksPath` changes, `-c` overrides).
- Never edit files outside the approved plan. The pre-commit hook refuses it anyway.
- Stay inside the plan's component. Reach other components only through their contracts,
  never their internals or their data ([architecture](docs/dev/architecture.md)).
- Never add a list, registry or configuration file that every feature must edit; let each
  component register itself.
- Before proposing a new tool, gate, check or orchestration feature, check it against
  [decision 0001](docs/decisions/0001-reboot.md). Reuse what Orca already does.
- After working on a branch, return the primary checkout to `main`.
- Never run `pass-cli`, read `~/.ssh`, or create `.env` files. Secrets reach a process only
  through an owner-run `pass-cli run` with a `pass://` reference the owner gives.
- Never run harnesses or model calls on remote hosts. Remote hosts are compute only.
- Format only with `make fmt`. Never format by hand and never `npx <tool>`.
- Tests are deterministic: inject clocks, never sleep on real time, no host-dependent
  outcomes. A flaky test is a bug to fix, never a rerun.
- Name capability tiers (planning, standard, fast), never vendor model names, in repo files.
- Every new source file starts with the SPDX header used in this file (Apache-2.0).
- Commit subjects follow Conventional Commits (`type(scope): subject`); hooks add `Plan:` and
  `Issue:` trailers. Docs and code never cite tracker issue ids.
- Comment code only where a casual reader would not follow it: why a check exists or what its
  result implies. Never restate obvious code.
- Write Markdown tersely: no history, hedging or repetition of another page. Every line costs
  every agent's context.

## Commands

| Command                  | What it does                                                                                |
| ------------------------ | ------------------------------------------------------------------------------------------- |
| (enter the directory)    | direnv loads the pinned toolchain; otherwise `nix develop`. Every command below assumes it. |
| `make help`              | List targets.                                                                               |
| `make fmt` / `make lint` | Format / check everything.                                                                  |
| `make test`              | All local tests.                                                                            |
| `make plan-check`        | Show whether the staged files fit the approved plan.                                        |
| `make push`              | Propose pushing `main`; the owner approves.                                                 |

## Where things are

Load only what the task needs ([how context is organised](docs/dev/context.md)). Start from
[docs/README.md](docs/README.md), an index of indexes, and follow it to one page. The plan you
are working on and its spec are always relevant.

The previous implementation (`koryph/koryph-old`) is a source of ideas and example code only.
Never copy from it without the plan saying which pieces to lift.
