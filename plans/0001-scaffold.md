---
issue: none
spec: none
status: approved
files:
  - '*'
verify:
  - make lint
  - the guard-rail verification script, run against this repository, passes all checks
  - a fresh clone builds its dev shell and passes make lint with nothing else installed
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0001: Repository scaffold

koryph is rebuilt from an empty repository (`koryph/koryph`; the old code stays in
`koryph/koryph-old`). Its first goal is the same development discipline the first project now has, so
koryph can be developed on its own, and the first project can adopt koryph once it is ready. No product
code: no Orca plugin (that waits for spike 0000) and no compute runner (plan 0002).

This is a bootstrap plan: its files are committed before the hooks exist, so it lists `*`. Every
later change goes through signed plans enforced by the hooks this plan installs.

## The shared workflow: koryph's copy

Copied from the first project at `850820b`, changed only where noted. koryph keeps the reference copy;
projects own their copies and update them through their own plans (owner decision 2026-12-01).

| Path                                                                           | Change from the first project                                                                                                                         |
| ------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `.githooks/pre-commit`, `commit-msg`, `pre-push`                               | license line only                                                                                                                            |
| `scripts/plan.sh`, `scripts/lib.sh`, `scripts/fmt.sh`, `scripts/docs-index.sh` | license line only                                                                                                                            |
| `allowed_signers`                                                              | none (the owner's key); the split into approvers and authors is a later plan                                                                 |
| `Makefile`                                                                     | without `remote`, `hosts`, `host` (the compute runner arrives with plan 0002)                                                                |
| `flake.nix`, `flake.lock`, `.envrc`                                            | without Beads, Dolt and tmux; `BEADS_DIR` hook dropped until koryph has a tracker. Node and TypeScript arrive with the first TypeScript plan |
| `.claude/settings.json`                                                        | without the `remote.sh host` and `make host` rules                                                                                           |
| `.editorconfig`, `.gitignore`                                                  | none                                                                                                                                         |

Every copied file carries `SPDX-License-Identifier: Apache-2.0` instead of the first project's
proprietary identifier; `LICENSE` is the Apache-2.0 text.

## koryph's own files

| Path                                                                                      | Content                                                                                                                                                                                                             |
| ----------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `AGENTS.md`, `CLAUDE.md`                                                                  | the first project's rules, adapted: what koryph is; the plan loop; hard rules; plus "koryph is generic: never add anything specific to one project"                                                                          |
| `README.md`                                                                               | what koryph is (a layer over Orca: plugin, project configurator, compute runner), status (scaffold only), quick start                                                                                               |
| `docs/README.md`, `docs/dev/README.md`, `docs/user/README.md`, `docs/decisions/README.md` | the index scheme                                                                                                                                                                                                    |
| `docs/dev/workflow.md`, `context.md`, `testing.md`, `security.md`                         | adapted from the first project; `workflow.md` adds that the shared-workflow files are the reference copy projects adopt                                                                                                      |
| `docs/dev/architecture.md`                                                                | the koryph principles: thin layer over Orca, deterministic code with judgment left to the coordinating agent, no project specifics, configuration outside project repositories, agents only on the owner's machines |
| `docs/decisions/0001-reboot.md`                                                           | why koryph restarts: koryph-old's size (about 408 thousand lines of Rust, a 106-thousand-line CLI), its lessons (as in the first project's decision 0001), and the direction (a thin layer, spike before building on Orca)   |
| `plans/README.md`, `specs/README.md`                                                      | as in the first project                                                                                                                                                                                                      |
| `plans/0000-…`, `plans/0002-…`                                                            | already written (spike, Orca layer outline)                                                                                                                                                                         |

Not copied: the first project's product docs, compute docs and runner, CAO profiles, tracker files.

## Steps

1. Owner, once: in the new checkout, `git config user.email mccodeman@proton.me`.
2. Write the files above; `nix develop -c make fmt`; `make lint`.
3. Bootstrap commit (hooks not yet enabled), then `make setup`.
4. Adapt the guard-rail verification script to take the repository path, and run it here.
5. Owner: create the private GitHub repository `koryph/koryph`, add it as `origin`, and push with
   `make push`.
6. Mark this plan `done`.

## Verify

As in the frontmatter. In addition: every file carries an Apache-2.0 SPDX header; nothing
names the first project except decision 0001's history and links.

## Deviations found while building

- "License line only" was not enough for three shared files, which named the first project. To keep the
  reference copy generic: `scripts/plan.sh approve` signs with git's `user.signingkey` (or
  `PLAN_SIGNING_KEY` for one run) instead of `FIRST_PROJECT_SIGNING_KEY` and a fixed key path;
  `scripts/lib.sh` prefixes messages `script:` by default; `.claude/settings.json` protects
  `~/.config/koryph/`. the first project can take these when it adopts koryph's copy.
- `.claude/settings.json` also dropped `make remote` and `make hosts`, which go with the compute
  targets.
- Docs that linked to the first project-only pages (compute, harnesses, tracking, its decision 0004) now
  point at koryph's architecture and decision 0001, which records the inherited workflow.
- The owner signs with `user.signingkey` set in this repository: run
  `git config user.signingkey ~/.ssh/first-project_git_signing` once.
- Added after an owner review of the scaffold against koryph-old's failure modes:
  `docs/dev/review.md` (evidence over claims, five runaway checks, quality criteria, verdict
  format), harness-neutral `agents/roles/implementer.md` and `reviewer.md`, the parallel-work
  principle in `docs/dev/architecture.md`, and "Why koryph, not Orca" and "Expected size"
  sections in the plan format.
