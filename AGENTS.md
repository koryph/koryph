<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# koryph: agent instructions

Read this whole file first. It applies to every harness. What koryph is: [README.md](README.md).

## How work happens

Every change follows one loop, described in [docs/dev/workflow.md](docs/dev/workflow.md):

1. **Spec** (`specs/<slug>.md`): what and why, with acceptance criteria.
2. **Plan** (`plans/<slug>.md`): the exact `files:` that may change and the `verify:` commands
   that prove it. The owner approves it with a signed commit on `main`.
3. **Implement** on branch `plan/<slug>` in its own worktree. Touch only the plan's files; if the
   task needs another, stop and say so, never work around it.
4. **Verify** by running every `verify:` command. Report the real output.
5. **Review** by a different harness. The owner merges (fast-forward only) and approves the
   push; an agent may prepare it with `make push`.

Implementers and reviewers follow [agents/roles/](agents/roles/); every review applies
[docs/dev/review.md](docs/dev/review.md).

## Hard rules

- koryph is generic. Never add anything specific to one project (its name, paths, hosts,
  accounts or rules); project settings live in each user's `~/.config/koryph/`.
- Never approve plans, merge, rebase `main`, push other than through `make push`, or change
  git config. The owner does those.
- Never bypass hooks (`--no-verify`, `core.hooksPath` changes, `-c` overrides).
- Stay inside the plan's component. Reach other components only through their contracts,
  never their internals or their data ([architecture](docs/dev/architecture.md)).
- Never add a list, registry or configuration file that every feature must edit; let each
  component register itself.
- Before proposing a new tool, gate, check or orchestration feature, check it against
  [decision 0001](docs/decisions/0001-reboot.md). Reuse what Orca already does.
- Build only what the plan's steps name: no new file, make target, option, environment variable,
  configuration key, fallback or test beyond them. If one is needed, stop and say so.
- No compatibility, migration or fallback path for anything no release has shipped.
- A plan's `size:` is its target in added lines. Any session coordinating work follows the
  Supervising section of [docs/dev/review.md](docs/dev/review.md).
- Guards stop an honest agent's mistake in a default setup. Unusual configuration, odd paths or
  a hostile local user get one line under known limits, never code or a test.
- No error handling, retry, logging, guard or single-use helper unless a step or the spec asks
  for it or the input is untrusted. No refactoring of code no step names.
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
- Write Markdown tersely: no history, hedging or repetition; one page owns each fact. Mark
  unbuilt things `**Status:** planned`. Prose that describes a process, graph or relationship
  comes with a Mermaid diagram.

## Commands

Commands assume the pinned toolchain (direnv, else `nix develop`). `make help` lists targets.
Work comes from the tracker: `bd ready` lists open issues, `bd show <id>` reads one. The tracker
holds coordination only.

## Where things are

Load only what the task needs: start from [docs/README.md](docs/README.md) and follow the
indexes to one page ([context](docs/dev/context.md)).

The previous implementation (`koryph/koryph-old`) is a source of ideas and example code only.
Never copy from it without the plan saying which pieces to lift.
