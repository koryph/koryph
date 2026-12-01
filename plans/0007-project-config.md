---
issue: none
spec: specs/project-assets.md
status: approved
files:
  - assets/scripts/*
  - assets/hooks/*
  - koryph.toml
  - tests/workflow/*
  - docs/dev/workflow.md
  - docs/user/*
verify:
  - make lint
  - make test-workflow
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0007: Project configuration in `koryph.toml`

Projects override workflow behaviour by declaring settings in `koryph.toml`, never by editing
installed files. This plan adds the file and the settings today's scripts need. Covers AC11 and
AC16 of the [spec](../specs/project-assets.md). Follows [0006](0006-compute-asset.md).

## Why koryph, not Orca

Orca's settings describe Orca and its plugins, not a repository's git policy.

## Steps

1. **Reading.** `lib.sh` gains `config KEY DEFAULT`.
   - It reads `koryph.toml` from `refs/heads/main` with `yq` and returns the default when the
     file or key is missing.
   - First confirm that the pinned `yq` reads TOML arrays of tables. If it does not, write
     `format`, `harness.waive` and `doctor.skip` as arrays of inline tables, and say so in the
     config reference.
2. **One key list.** `lib.sh` holds the single list of known keys. `config-check` prints every
   unknown key found on `main`; doctor ([0009](0009-doctor.md)) calls it.
3. **Settings wired in.** (`koryph.pin` is only added to the key list here; the CLI enforces it
   in [0011](0011-cli-update.md).)
   - `workflow.direct_on_main` replaces the hard-coded `specs/*`, `plans/*`, `docs/*` in
     `plan.sh check`.
   - `commit.types`, `commit.scopes` and `commit.subject_max` replace the constants in
     `commit-msg`.
   - `[[format]]` entries (`glob`, `check`, `write`) extend `fmt.sh`, so `make fmt`, `make lint`
     and the pre-commit check cover a project's own languages.
4. **koryph's own `koryph.toml`.** Defaults, written out.
5. **Tests.**
   - A `koryph.toml` edited in the working tree or on a plan branch does not change what the
     scope guard allows on `main`.
   - No file gives the defaults.
   - An unknown key is listed by `config-check`.
   - A `[[format]]` entry makes the hook refuse an unformatted staged file of that glob, and
     `make fmt` fix it.
6. **Docs.** `docs/user/config.md` (indexed): every key, its default and an example.
   `docs/dev/workflow.md` links to it.

## Expected size

About 180 lines added and 30 removed.

## Risks

- `[[format]]` commands run inside the pre-commit hook. They are read from `main` only, so a
  branch cannot introduce a command; changing them takes an approved plan.
- Keys are an interface. They are added with defaults and never renamed without upgrade notes.
