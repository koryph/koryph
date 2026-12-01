---
issue: none
spec: specs/project-assets.md
status: approved
files:
  - go.mod
  - go.sum
  - cmd/*
  - internal/*
  - assets/*
  - seeds/*
  - VERSION
  - ORCA_MIN
  - koryph.toml
  - flake.nix
  - flake.lock
  - Makefile
  - tests/workflow/*
  - docs/dev/architecture.md
  - docs/dev/testing.md
  - docs/user/*
  - README.md
verify:
  - make lint
  - make test
  - make package
  - make remote T=test PLATFORM=x86_64-linux
  - make remote T=package PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0010: The `koryph` CLI: install, check, version

The first half of the CLI: it installs the assets into a project and checks them. Updating is
[0011](0011-cli-update.md). Covers AC1, AC2, AC3, AC7, AC14, AC15 and the `make repair` half of AC17 of the
[spec](../specs/project-assets.md). Follows [0009](0009-doctor.md).

## Why koryph, not Orca

Orca registers repositories and installs plugins. It does not scaffold a repository's
governance files.

## Steps

01. **Go module** at the repository root.
    - `cmd/koryph/` is the entry point; `internal/` holds the packages.
    - `assets/embed.go` and `seeds/embed.go` export the embedded file trees.
    - One dependency: a TOML parser. Everything else is the standard library.
02. **Toolchain.** The flake adds Go and builds `packages.<system>.koryph` as a static binary
    for `aarch64-darwin`, `x86_64-linux` and `aarch64-linux`. A `package` target runs
    `nix build .#koryph`, so a compute host can build it too. Paths go through `path/filepath`. koryph's
    `koryph.toml` gains a `[[format]]` entry for `*.go` (`gofmt`). `make lint` runs `go vet`;
    `make test` is `test-workflow` plus `test-cli` (`go test ./...`).
03. **Version.** `VERSION` holds `0.1.0-dev` and `ORCA_MIN` holds `none`; both are embedded.
    `koryph version` prints the version, the commit and the minimum Orca.
04. **`koryph init [DIR] [--dry-run]`.**
    - Installs `core` and the groups listed in `koryph.toml` (all groups when there is no
      `koryph.toml` yet).
    - Writes `.koryph/lock.toml` (version, commit, minimum Orca, groups, harnesses) and
      `.koryph/SHA256SUMS`.
    - Creates each seed that is absent and lists each existing file it kept:
      - `koryph.toml`, `Makefile`, `flake.nix`, `.envrc`, `.gitignore`, `.editorconfig`;
      - `AGENTS.md`, `CLAUDE.md`;
      - `trust/approvers`, `trust/authors`;
      - `plans/README.md`, `specs/README.md` and the `docs/` indexes.
    - On a project that already has `.koryph/` it writes nothing and reports the state it
      found, each with its next step:
    - same version: already installed, run `koryph check`;
    - lock older than the CLI: `koryph update --plan`;
    - lock newer than the CLI: the CLI version to install;
    - installed files damaged: `make repair`.
    - Prints the remaining steps in order: add your key to `trust/`, set `user.email`, make the
      first commit, run `make setup`, run `make doctor`.
    - Never commits, pushes or changes git config.
05. **`koryph check [DIR]`.** Every installed file matches `SHA256SUMS`, with none missing and
    none extra. When the CLI's version equals the lock's, each file must also equal the embedded
    copy byte for byte. It says which comparison it made.
06. **`koryph doctor [DIR]`.** Runs the installed `make doctor`, then adds: lock version against
    CLI version, and the result of `check`.
07. **Repair from git.** `assets/scripts/repair.sh` and a `repair` target in `workflow.mk`.
    - For each installed file that fails its checksum or is missing, it restores the copy at
      `HEAD` when that copy matches `SHA256SUMS`. Stray files under `.koryph/` are removed.
    - It first prints the diff it will discard and a token derived from it. It proceeds on a
      `y` at a terminal, or on `CONFIRM=<token>` without one, as `make merge` does.
    - A file whose `HEAD` copy also fails its checksum is left alone and reported with
      `Next: koryph repair (owner)`.
    - It writes nothing outside the installed paths.
08. **Doctor and merge know the lock.**
    - `doctor.sh` gains: installed files match `SHA256SUMS` (a failure ends with
      `Next: make repair (owner)`); the lock names a released version (a `-dev` lock is a
      `FAIL`).
    - `plan.sh merge` refuses a branch whose installed files do not match `SHA256SUMS` at its
      tip, or whose lock is `-dev`.
09. **Tests.**
    - `go test`, in temporary directories, no network, no clock:
      - init from an empty repository;
      - init over existing seeds keeps every one;
      - init on an installed project writes nothing and names the right next step for each of
        the four states;
      - check on an edited, missing and extra file;
      - check on a file edited together with `SHA256SUMS`;
      - `--dry-run` writes nothing;
    - the embedded assets contain no symbolic link and no two paths that differ only by
      letter case;
    - installed files keep their modes (hooks and scripts executable) and exact bytes.
    - Workflow suite:
      - its clone is now created by `koryph init` from the working tree's build;
      - a run from `git init` through the printed steps reaches a commit the scope guard
        refuses for scope;
      - with `koryph` removed from `PATH`, `make lint`, `make doctor` and a guarded commit
        still work;
      - an installed-file edit is refused at commit and at merge;
      - `make repair` restores an edited and a deleted installed file and removes a stray one
        with the right `CONFIRM`, changes nothing with a wrong or missing one, and leaves a
        file outside `.koryph/` that was also edited exactly as it was;
      - a damaged file that was committed is not restored and is reported for `koryph repair`;
      - a `-dev` lock is refused at merge. The suite's own install is `-dev`, so it rewrites
        the lock to a release version for the other cases and says why.
10. **Docs.**

- `docs/user/install.md` (indexed): installing the CLI and the new-project flow.
- `docs/dev/architecture.md`: the CLI installs files and never drives Orca in this plan.
- README status.

## Expected size

About 450 lines of Go, 350 of Go tests, 120 of seeds, 150 of shell, Make and their tests, 100
of docs.

## Risks

- **First dependency.** The TOML parser is pinned by `go.sum` and the Nix vendor hash. A
  second dependency needs a reason in its plan.
- **Seeds are starting points.** Once created they are the project's. Later changes to a seed
  template reach existing projects only as upgrade notes.
- **Content that is not a release.** A `-dev` build installs, so the tests can run. Doctor and
  merge refuse its lock, so it cannot land in a project.
