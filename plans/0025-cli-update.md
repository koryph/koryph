---
issue: none
spec: specs/project-assets.md
status: approved
size: 400
files:
  - cmd/*
  - internal/*
  - assets/*
  - VERSION
  - tests/workflow/*
  - docs/dev/*
  - docs/user/*
verify:
  - make lint
  - make test
  - make package
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0025: `koryph update`, the pin, the release notice and `make repair`

What a project needs to move from one release to the next, built on [0010](0010-cli-install.md)
before the second release. This plan covers AC4, AC5, AC17, AC19 and AC20 of the spec.

## Why koryph, not Orca

Orca does not install or upgrade files committed in a repository.

## Steps

1. **`koryph update [DIR] [--dry-run]`.**
   - It adds, replaces and removes installed files to match the CLI's version, then rewrites
     the lock and sums.
   - It refuses, writing nothing and naming the cause, on any of:
     - uncommitted changes;
     - a drifted installed file;
     - a CLI older than the lock;
     - a version outside `koryph.pin`.
   - At the same version it does nothing.
   - `--dry-run` prints exactly what would be written and writes nothing.
   - `koryph init` on an older installation names `koryph update` as the next step.
2. **Pin.** `koryph.pin` in `koryph.toml` on `main`, either an exact version or a release line
   (`0.1`), limits `update`.
3. **New-release notice.**
   - At most daily, a CLI command runs `git ls-remote --tags` against the release source and
     caches the highest version under `~/.cache/koryph/`. It is silent on failure, and
     `KORYPH_NO_UPDATE_CHECK=1` turns it off.
   - The CLI prints one line when a newer version exists.
   - `make doctor` and the dev-shell notice read only the cache.
4. **`make repair`** (installed script, no CLI needed).
   - It restores edited or missing installed files from `HEAD` when that copy matches
     `SHA256SUMS`, and removes stray files under `.koryph/`.
   - It shows the diff it discards and asks for confirmation, or takes `CONFIRM=` without a
     terminal.
   - It refers a file whose committed copy is also wrong to `koryph update`.
   - The merge refusal from 0010 names `make repair` as its next step.
5. **Tests.**
   - `go test` in temporary directories, with no network and an injected clock:
     - update adds, replaces and removes;
     - each refusal;
     - same version;
     - dry-run writes nothing;
     - the pin;
     - the notice (cached and unreachable).
   - Workflow suite: `make repair` restores on confirmation and changes nothing without it.
6. **Docs.** `docs/user/install.md` gains `update`, `repair`, the pin and the notice.
7. **Version.** The last commit sets `VERSION` to `0.2.0`; the owner tags it by hand, or through
   the release plan if it has returned.

## Expected size

About 400 added lines: Go about 180, Go tests about 150, shell about 50, docs about 20.

## Risks

- **No real upgrade until 0.2.0 exists.** Tests install an older embedded tree into a temporary
  project; the first real upgrade is the first project's move to 0.2.0.
