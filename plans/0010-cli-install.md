---
issue: none
spec: specs/project-assets.md
status: approved
size: 500
files:
  - go.mod
  - go.sum
  - cmd/*
  - internal/*
  - assets/*
  - VERSION
  - ORCA_MIN
  - koryph.toml
  - flake.nix
  - flake.lock
  - Makefile
  - tests/workflow/*
  - docs/dev/*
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

# 0010: The `koryph` CLI, first release

The least that puts koryph's assets into a project as read-only installed files with a recorded
version. `update`, the pin, the new-release notice and `make repair` act only once a second
version exists, so they follow in [0025](0025-cli-update.md), before that release. This plan
covers AC2, AC3, AC7, AC14 and AC18 of the spec; cut and deferred pieces are listed there.

## Why koryph, not Orca

Orca does not install or upgrade files committed in a repository.

## Steps

1. **Go module and package.**
   - `cmd/koryph/` holds the entry point, with assets embedded from `assets/`.
   - One dependency, a TOML parser.
   - The flake builds a static `packages.<system>.koryph` for `aarch64-darwin`, `x86_64-linux`
     and `aarch64-linux`; `make package` runs `nix build .#koryph`.
   - `make test` adds `go test ./...`; `make lint` adds `go vet`.
   - `koryph.toml` gains a `[[format]]` entry for `*.go`.
2. **Version.** `VERSION` holds the version and `ORCA_MIN` holds `none`. `koryph version` prints
   both and the commit.
3. **`koryph init [DIR] [--dry-run]`.**
   - It installs `assets/` into `.koryph/` with exact bytes and modes, and writes
     `.koryph/lock.toml` (version, commit, minimum Orca) and `.koryph/SHA256SUMS`.
   - It creates no other file. It prints the steps the project takes itself:
     - include `.koryph/workflow.mk`;
     - import `.koryph/nix/tools.nix`;
     - `trust/` lists;
     - `make setup`.
   - On a project that already has `.koryph/` it writes nothing, prints the installed version
     and names `koryph check` as the next step.
   - `--dry-run` prints exactly what would be written and writes nothing.
4. **`koryph check [DIR]`.** Installed files match `SHA256SUMS`, with none missing or extra. At
   the lock's version, they also match the embedded copy byte for byte.
5. **Merge checks installed files.** `plan.sh merge` refuses a branch whose `.koryph/` files do
   not match its `SHA256SUMS`, naming each file.
6. **Tests.**
   - `go test` in temporary directories, with no network:
     - init on a new project, on an installed one, and with `--dry-run`;
     - check on an edited, missing and extra file, and on a file edited together with
       `SHA256SUMS` at the same version.
   - Workflow suite:
     - the clone is installed by the CLI;
     - with `koryph` absent from `PATH`, lint, doctor and a guarded commit still work;
     - merge refuses a drifted installed file.
7. **Docs.**
   - `docs/user/install.md` (indexed): install the CLI from a signed tag, `init`, `check`.
   - The README status line.
8. **The first release.** The last commit sets `VERSION` to `0.1.0`. After the merge the owner
   signs and pushes the tag `v0.1.0` by hand (`docs/user/install.md` gives the commands); the
   release automation is deferred.

## Expected size

About 500 added lines: Go about 250, Go tests about 150, shell, Make and Nix about 60, docs
about 40.

## Risks

- **First dependency.** The TOML parser is pinned by `go.sum` and the Nix vendor hash.
- **Release by hand until a second release exists.** The owner checks `VERSION` against the
  tag; the release plan returns with that trigger.
