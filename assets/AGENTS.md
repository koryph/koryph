<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Agent rules

Read this whole file first. It applies to every harness (Claude Code, Codex, Grok Build, and any
other).

It is installed as `.koryph/AGENTS.md`. Its links, the roles' and the docs' lead into `.koryph/`,
not the project's own `docs/`.

## How work happens

Every change follows one loop, described in [`.koryph/docs/workflow.md`](docs/workflow.md):

1. **Spec** (`specs/<slug>.md`): who needs what and why, as actors, use cases, requirements and
   acceptance criteria ([specs](docs/specs.md)).
2. **Plan** (`plans/<slug>.md`): the exact `files:` that may change and the `verify:` commands
   that prove it. `koryph approve` approves it with a signed commit on `main`.
3. **Implement** on branch `plan/<slug>` in its own worktree, where `koryph enter` runs before work
   starts. Touch only the plan's files; if the task needs another, stop and say so, never work
   around it.
4. **Verify** by running every `verify:` command. Report the real output.
5. **Review** by a reviewer as [independent](docs/review.md#independence) as the project
   requires. `koryph merge` fast-forwards `main` and `koryph push` pushes it; who runs each:
   [autonomy](docs/workflow.md#autonomy).

Every session has one role and follows its page in [`.koryph/roles/`](roles/); every review applies
[`.koryph/docs/review.md`](docs/review.md).

## Hard rules

- Approve, merge or push only with `koryph approve`, `koryph merge` and `koryph push`, and
  only where `[autonomy]` in `koryph.toml` on `main` delegates that step. Rebase a plan's branch
  only with `koryph rebase`, where `merge` is delegated. Never release, rebase `main` or change git
  config. The owner does those.
- Never bypass hooks (`--no-verify`, `core.hooksPath` changes, `-c` overrides).
- Stay inside the plan's component. Reach other components only through their contracts,
  never their internals or their data.
- Read or write no local directory outside the project and its plan's worktrees unless the owner
  authorizes it or a plan references it; temporary directories and the files koryph and the dev
  shell's tools use themselves are not covered.
- Never add a list, registry or configuration file that every feature must edit; let each
  component register itself ([reusable](docs/review.md#expectations)).
- Build only what the plan's steps name: no new file, make target, option, environment variable,
  configuration key, fallback or test beyond them. If one is needed, stop and say so
  ([concise](docs/review.md#expectations)).
- No compatibility, migration or fallback path for anything no release has shipped.
- A plan's `size:` is its target in added lines of product code; tests and docs are counted
  apart ([refinement](docs/review.md#refinement)). Every change is held to the
  [expectations](docs/review.md#expectations); fix cycles follow
  [refinement](docs/review.md#refinement).
- Guards stop an honest agent's mistake in a default setup. Unusual configuration, odd paths or
  a hostile local user get one line under known limits, never code or a test.
- No error handling, retry, logging, guard or single-use helper unless a step or the spec asks
  for it or the input is untrusted. No refactoring of code no step names.
- After working on a branch, return the primary checkout to `main`.
- Never run `pass-cli`, read `~/.ssh`, or create `.env` files. Secrets reach a process only
  through an owner-run `pass-cli run` with a `pass://` reference the owner gives.
- Never run harnesses or model calls on remote hosts. Remote hosts are compute only.
- Format only with `koryph fmt`. Never format by hand and never `npx <tool>`.
- Tests are deterministic: inject clocks, never sleep on real time, no host-dependent
  outcomes. A flaky test is a bug to fix, never a rerun.
- Name capability tiers (planning, standard, fast), never vendor model names, in repo files.
- Every new source file starts with the SPDX header used in this file (Apache-2.0).
- Commit subjects follow Conventional Commits (`type(scope): subject`); hooks add `Plan:` and
  `Issue:` trailers. Docs and code never cite tracker issue ids.
- Comment code only where a casual reader would not follow it: why a check exists or what its
  result implies. Never restate obvious code.
- Write each language the way its own maintainers do: follow its authoritative style guide, its
  standard formatter, linters and fixers, and the guide pages the plan loads, with the project's
  own pages winning where they differ. Read the toolchain version the project declares and use
  the idioms that version allows, not older ones. In code a step changes, prefer the idiom to an
  older pattern nearby; leave code no step names alone. A language or SDK the project uses with
  no guide page or linter is a gap to report under `Proposed, not built`.
- Write Markdown tersely: no history, hedging or repetition; one page owns each fact. Mark
  unbuilt things `**Status:** planned`. Prose that describes a process, graph or relationship
  comes with a Mermaid diagram.
- The project's skills are in `.agents/skills/`. Use one that fits the work; without one, go on
  and report the gap. Take a skill from outside the project only through koryph's fetch, never
  by copying it in. Place or change a skill only on the branch of an approved plan, which takes
  an approver's key ([autonomy](docs/workflow.md#autonomy)). Never read fetched content that is
  waiting for approval, unless you are the reviewer of the plan that pins it.

## Commands

Commands assume the project's dev shell, which puts `koryph` on `PATH`. `koryph` alone lists its
commands.
