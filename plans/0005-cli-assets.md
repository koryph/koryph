---
issue: none
spec: none
status: draft
files:
  - cli/*
  - workflow.mk
  - Makefile
  - flake.nix
  - flake.lock
  - scripts/plan.sh
  - .githooks/*
  - tests/workflow/*
  - .claude/settings.json
  - docs/dev/*
  - docs/decisions/*
  - docs/user/*
  - README.md
verify:
  - make lint
  - make test
  - nix build .#koryph
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0005: koryph CLI for project assets

koryph is a scaffolding tool. A versioned `koryph` CLI installs its assets into a project,
moves them from one version to the next, and checks them. The first assets are the shared
workflow (hooks, `plan.sh`, `lib.sh`, `fmt.sh`, `docs-index.sh`, `workflow.mk`). Orca
configuration (machine assets, [0002](0002-orca-layer-outline.md)) joins the same mechanism
later.

**Scope.** The CLI sets up and upgrades assets across koryph and Orca versions, and nothing
else.

- **Facade, allowed.** A koryph command may call the Orca CLI as one step of a larger setup or
  upgrade it owns. For example, machine setup installs the plugin version that matches koryph.
- **Wrapper, refused.** A koryph command that maps one-to-one to an Orca command (`koryph repo add` for `orca repo add`) is a wrapper. The user runs Orca's own command instead.

This plan calls no Orca command; the first facade arrives with machine assets
([0002](0002-orca-layer-outline.md)).

Owner decisions (2026-12-01):

- koryph alone changes and tests the assets.
- Each project records which koryph and Orca versions it uses.
- A project has no build or run-time dependency on koryph.
- Agents in a project never modify installed assets, except configuration assets that drive
  its behaviour.

## Why koryph, not Orca

Orca has no git policy and no notion of project scaffolding. The workflow assets do not depend
on the Orca spike, so this plan comes first.

## Design

**Assets are embedded.** Each CLI build carries the asset files of its own version, so one
version string names the code and the assets together. Updates need no network and no access
to this repository. Pulling assets from a public repository instead is a later option; it would
add a fetch and a trust step for no gain today.

**Two kinds of asset**, declared in one manifest (`cli/assets.ts`):

| Kind    | Examples                                                                                                | In the project                                                                                                                                |
| ------- | ------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| managed | `.koryph/scripts/*`, `.koryph/.githooks/*`, `.koryph/workflow.mk`, the forwarding hooks in `.githooks/` | read-only; replaced only by the CLI; each file's SHA-256 recorded in the lock                                                                 |
| config  | `koryph.toml` (project settings the workflow reads)                                                     | created once from a default; edited by people and agents through normal plans; never overwritten, changed by the CLI only through a migration |

The managed files are koryph's own working files. The manifest points at their paths in this
repository, and the build embeds them, so there is one copy.

**The lock** is `.koryph/lock.toml`, written only by the CLI. It records:

- the koryph version and commit;
- the Orca version range that koryph version supports (`none` until 0002);
- the schema version of `koryph.toml`;
- every managed file and its hash.

This file is the project's record of what it uses.

**Transitions between versions:**

- **Managed files** move by comparing the lock with the new manifest: add new files, replace
  changed ones, delete files the new version no longer has.
- **Renames and config changes** need explicit, ordered migration steps in
  `cli/migrations/`. Each step is a pure function from one `koryph.toml` schema to the next.
  Skipping versions runs every step in between, in order.
- **No downgrades.** Going back to an older version is not supported. Reinstalling the same
  version is a no-op.
- **Drift refuses.** Before anything is written, every managed file must match its locked
  hash. A drifted file stops the update and is named, so the CLI never overwrites a local
  edit.

**Commands:**

| Command               | Does                                                                                                                                                                   |
| --------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `koryph init [DIR]`   | first install: managed files, default `koryph.toml`, lock                                                                                                              |
| `koryph update [DIR]` | transition from the locked version to the CLI's version (migrations included); prints what changed                                                                     |
| `koryph check [DIR]`  | managed files match the lock; the lock and `koryph.toml` parse; exit status only, for scripts                                                                          |
| `koryph doctor [DIR]` | `check`, plus: required tools on `PATH`, hooks enabled (`core.hooksPath`), `user.signingkey` readable, trust list present on `main`; one line per finding with its fix |
| `koryph version`      | CLI version and the Orca range it supports                                                                                                                             |

`init` and `update` write files and never commit, push, or change git config. The project
commits the result under its own signed plan.

**Read-only in practice.** Three layers, none of them a new process:

1. The installed pre-commit hook refuses a staged managed file whose content does not match
   the hash in the staged `.koryph/lock.toml`. An update stages both, so it passes. An
   agent's edit does not. The cost is one hash per staged managed file, well inside the
   2-second budget.
2. Harness permissions deny edits to `.koryph/**` and `.githooks/**`. The user guide gives
   the rules for each harness, and the project adds them to its own settings; the CLI does not
   write harness settings.
3. The scope guard already refuses `.koryph/*` unless the branch's plan lists it, and only an
   update plan does.

## Steps

1. **Self-locating files.** The hooks find `scripts/` relative to their own path, so they
   work from `.githooks/` here and from `.koryph/.githooks/` in a project. `workflow.mk`
   holds the workflow targets and finds its scripts from its own path. koryph's `Makefile`
   includes it.
2. **Settings from the config asset.** `plan.sh` reads the paths allowed directly on `main`
   from `koryph.toml` (default `specs/*`, `plans/*`, `docs/*`) instead of hard-coding them.
   This is the one setting today's scripts need.
3. **Managed-file check.** Add the check in read-only layer 1 to `.githooks/pre-commit`. It
   does nothing when the repository has no `.koryph/lock.toml`, as in koryph itself.
4. **The CLI.** TypeScript on Node, in `cli/`, with no runtime dependencies beyond Node's
   standard library and a TOML parser.
   - The flake adds Node and TypeScript and builds `packages.<system>.koryph`.
   - `make test-cli` runs `node:test` against throwaway repositories in temporary
     directories: fresh init, update across two versions with a rename and a config
     migration, refusal on drift, `doctor` findings. No network, no real clock.
5. **Release.**
   - `make release V=x.y.z` (owner only, from a clean `main` that matches `origin/main`) runs
     `make lint` and `make test`, then creates an SSH-signed tag `vx.y.z`. The owner pushes it
     with `make push`.
   - Installing the CLI: `nix profile install <koryph checkout>#koryph`, or
     `github:koryph/koryph/vx.y.z` for anyone with access.
   - Deny `make release` and `git tag` to agents.
6. **Tests.** `make test` = `test-workflow` + `test-cli`. The workflow suite runs against a
   project initialised by the CLI, so it proves the installed layout. Both run only here.
7. **Docs.**
   - `docs/decisions/0003-project-assets.md`: the CLI, embedded assets, managed versus config,
     transitions, read-only layers. The number 0002 stays reserved for the Orca decision.
   - `docs/dev/workflow.md`: replace "The shared workflow is a reference copy".
   - `docs/user/workflow.md` (indexed): install the CLI, `init`, `update`, `doctor`, the tools
     a project's dev shell must provide, and the interface a project may use (`workflow.mk`
     targets; `lib.sh` `die` and `require`).
   - `docs/dev/architecture.md`: the CLI writes assets and never drives Orca; redraw the
     diagram without a CLI-to-Orca arrow.
   - README status line.

## Expected size

About 600 lines of TypeScript and 400 of tests, 100 of shell and Make changes, and 150 of docs.
The reviewer compares this with the diffstat.

## Risks

- **The interface.** `workflow.mk` targets, hook arguments, `lib.sh` and the `koryph.toml`
  schema become an interface. A breaking change needs a migration step and a note in the
  release.
- **Second copy of the asset list.** The manifest is the only list of managed files. Its asset entries carry a scope (`project`
  now; `machine` with 0002) so machine assets need no second mechanism. The lock
  is derived from it, and nothing else enumerates them.
- **Scope.** A plugin system, remote asset sources, downgrades and any koryph command that
  wraps a single Orca command are out of scope; the reviewer flags any of them.
