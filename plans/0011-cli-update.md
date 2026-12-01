---
issue: none
spec: specs/project-assets.md
status: draft
files:
  - cmd/*
  - internal/*
  - upgrade/*
  - tests/workflow/*
  - docs/dev/workflow.md
  - docs/user/*
verify:
  - make lint
  - make test
  - make package
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0011: The `koryph` CLI: update

The second half of the CLI: moving a project from the version in its lock to the CLI's version.
Covers AC4, AC5, AC6 and the `koryph repair` half of AC17 of the [spec](../specs/project-assets.md). Follows
[0010](0010-cli-install.md).

## Why koryph, not Orca

`orca plugin update` updates plugins. Nothing in Orca updates files committed in a repository.

## Steps

1. **`koryph update [DIR] [--dry-run]`.**
   - Compares the lock's `SHA256SUMS` with the embedded assets for the groups in `koryph.toml`
     on disk: adds new files, replaces changed ones, removes ones the new version no longer
     has, then rewrites the lock and `SHA256SUMS`.
   - `--dry-run` prints the same list and writes nothing.
   - Refuses, writing nothing and naming the cause, when:
     - the working tree has uncommitted changes;
     - an installed file differs from `SHA256SUMS`;
     - the CLI's version is older than the lock's.
   - At the same version it reports "already at" and writes nothing.
2. **Upgrade notes.**
   - `upgrade/<version>.md` holds the steps a project must take in files it owns, each with
     the doctor check that proves it. A release with no such steps has a file that says so.
   - A plan that creates such a step adds `upgrade/pending/<plan-slug>.md`; the release plan
     gathers the pending files into the version's file. No plan edits a shared notes file.
   - The notes are embedded in the CLI.
3. **`koryph update --plan`.** Writes `plans/koryph-<version>.md` in the project and nothing
   else:
   - `files:` are the installed paths plus every project file the notes name;
   - `verify:` is `koryph check`, `make doctor` and `make lint`;
   - the body is the notes of every version after the lock's, up to the CLI's, in order;
   - it is refused when that plan file already exists.
   - `koryph init` on a project with an older lock offers it: at a terminal it asks "Write the
     upgrade plan now?" and runs `update --plan` on yes. Without a terminal it never waits; it
     prints the same step as a `Next:` line.
4. **`koryph repair [DIR] [--dry-run]`.** For a damaged installed file that git cannot supply.
   - It works only when the CLI's version equals the lock's, and says which CLI to install
     otherwise.
   - It lists each file that differs from the embedded copy with its diff, asks for
     confirmation (or `--yes` after a `--dry-run`), then rewrites those files with the same
     writer `update` uses.
   - It never commits; the result goes through a plan that lists the installed paths.
5. **Tests** (`go test`, built from fixture asset trees for two fake versions).
   - Update adds, replaces and removes files; the lock and sums match afterwards.
   - `--dry-run` writes nothing.
   - Each refusal writes nothing and names its cause.
   - Same version is a no-op.
   - `--plan` across two versions contains both notes in order, and an existing plan file is
     not overwritten.
   - A group removed from `koryph.toml` has its files removed; a group added has them
     installed.
   - Update leaves `koryph.toml`, the trust lists and every other project-owned file
     byte-for-byte unchanged.
   - `init` on an older project writes the plan on a yes, nothing on a no, and without a
     terminal exits at once with the `Next:` line.
   - Repair restores a committed edit at the lock's version, writes nothing without
     confirmation, and refuses at another version.
6. **Docs.** `docs/user/upgrade.md` (indexed): the upgrade flow and what the reviewer of an
   upgrade plan checks (the version and the three verify results). `docs/dev/workflow.md`: how
   a plan records a pending upgrade note.

## Expected size

About 340 lines of Go, 330 of Go tests, 60 of docs.

## Risks

- **Notes are prose.** An agent can apply one wrongly. Each step names the doctor check that
  proves it, and the plan's `verify:` runs doctor.
- **The CLI can be stale.** It works offline, so it cannot know a newer release exists.
  `koryph version` is shown in the generated plan for the owner to compare.
