---
issue: none
spec: specs/project-assets.md
status: draft
size: 900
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

The least that puts koryph's assets into the first project as read-only installed files with a recorded
version, and lets the owner update them later. It replaces the earlier install, update and
release plans (0010, 0011, 0013), cut by a review on 2026-12-02. On top of the minimum, the
owner kept:

- `--dry-run`, so agents can test what a command would do;
- version pinning;
- the new-release notice;
- `make repair` from git.

What was cut or deferred, and the trigger for each, is in [specs/project-assets.md](../specs/project-assets.md).

## Why koryph, not Orca

Orca does not install or upgrade files committed in a repository.

## Steps

01. **Go module and package.**
    - `cmd/koryph/` holds the entry point, with assets embedded from `assets/`.
    - One dependency, a TOML parser.
    - The flake builds a static `packages.<system>.koryph` for `aarch64-darwin`, `x86_64-linux`
      and `aarch64-linux`; `make package` runs `nix build .#koryph`.
    - `make test` adds `go test ./...`; `make lint` adds `go vet`.
    - `koryph.toml` gains a `[[format]]` entry for `*.go`.
02. **Version.** `VERSION` holds the version and `ORCA_MIN` holds `none`. `koryph version` prints
    both and the commit.
03. **`koryph init [DIR] [--dry-run]`.**
    - It installs `assets/` into `.koryph/` with exact bytes and modes, and writes
      `.koryph/lock.toml` (version, commit, minimum Orca) and `.koryph/SHA256SUMS`.
    - It creates no other file. It prints the steps the project takes itself:
      - include `.koryph/workflow.mk`;
      - import `.koryph/nix/tools.nix`;
      - `trust/` lists;
      - `make setup`.
    - On a project that already has `.koryph/` it writes nothing and names the next step:
      - already at this version;
      - `koryph update`;
      - a newer CLI is needed;
      - `make repair`.
04. **`koryph check [DIR]`.** Installed files match `SHA256SUMS`, with none missing or extra. At
    the lock's version, they also match the embedded copy byte for byte.
05. **`koryph update [DIR] [--dry-run]`.**
    - It adds, replaces and removes installed files to match the CLI's version, then rewrites
      the lock and sums.
    - It refuses, writing nothing and naming the cause, on any of:
      - uncommitted changes;
      - a drifted installed file;
      - a CLI older than the lock;
      - a version outside `koryph.pin`.
    - At the same version it does nothing.
    - `--dry-run` on `init` and `update` prints exactly what would be written and writes nothing.
06. **Pin.** `koryph.pin` in `koryph.toml` on `main`, either an exact version or a release line
    (`0.1`), limits `update`.
07. **New-release notice.**
    - At most daily, a CLI command runs `git ls-remote --tags` against the release source and
      caches the highest version under `~/.cache/koryph/`. It is silent on failure, and
      `KORYPH_NO_UPDATE_CHECK=1` turns it off.
    - The CLI prints one line when a newer version exists.
    - `make doctor` and the dev-shell notice read only the cache.
08. **Merge checks installed files.** `plan.sh merge` refuses a branch whose `.koryph/` files do
    not match its `SHA256SUMS`.
09. **`make repair`** (installed script, no CLI needed).
    - It restores edited or missing installed files from `HEAD` when that copy matches
      `SHA256SUMS`, and removes stray files under `.koryph/`.
    - It shows the diff it discards and asks for confirmation, or takes `CONFIRM=` without a
      terminal.
    - It refers a file whose committed copy is also wrong to `koryph update`.
10. **Tests.**
    - `go test` in temporary directories, with no network and an injected clock:
      - init and its four states;
      - check on an edited, missing and extra file;
      - update adds, replaces and removes;
      - each refusal;
      - same version;
      - dry-run writes nothing;
      - the pin;
      - the notice (cached and unreachable).
    - Workflow suite:
      - the clone is installed by the CLI;
      - with `koryph` absent from `PATH`, lint, doctor and a guarded commit still work;
      - merge refuses a drifted installed file;
      - `make repair` restores on confirmation and changes nothing without it.
11. **Docs.**
    - `docs/user/install.md` (indexed): install the CLI from a signed tag, `init`, `update`,
      `check`, `repair`, the pin and the notice.
    - The README status line.
12. **The first release.** The last commit sets `VERSION` to `0.1.0`. After the merge the owner
    signs and pushes the tag `v0.1.0` by hand (`docs/user/install.md` gives the commands); the
    release automation is deferred.

## Expected size

About 900 added lines: Go about 450, Go tests about 300, shell and Make about 80, docs about 70.

## Risks

- **First dependency.** The TOML parser is pinned by `go.sum` and the Nix vendor hash.
- **Release by hand until a second release exists.** The owner checks `VERSION` against the
  tag; the release plan returns with that trigger.
