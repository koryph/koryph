---
issue: none
spec: specs/project-assets.md
status: approved
files:
  - cmd/*
  - internal/*
  - upgrade/*
  - assets/scripts/doctor.sh
  - assets/nix/shell-hook.sh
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
Covers AC4, AC5, AC6, AC19, AC20 and the `koryph repair` half of AC17 of the [spec](../specs/project-assets.md). Follows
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
2. **Pin.** `koryph.pin` in `koryph.toml` on `main` is an exact version (`0.1.0`) or a release
   line (`0.1`, which accepts `0.1.x`). `update` and `update --plan` refuse a version outside
   it, name the pin, and say that changing it takes a plan.
3. **New-release notice.**
   - At most once a day, a command runs `git ls-remote --tags` against the release source (an
     embedded URL; `KORYPH_RELEASES_URL` overrides it for tests) and writes the highest
     release version and the time to `~/.cache/koryph/latest`. Any failure is silent and
     leaves the command's output and exit status as they were.
   - When that version is newer than the CLI, the command ends with one line on standard
     error: the version and the install command.
   - `doctor.sh` and `shell-hook.sh` read the cache file only: one `info` line when the
     project's lock is older, saying `koryph update --plan`, or that the project is pinned.
   - `KORYPH_NO_UPDATE_CHECK=1` skips the lookup. The clock is injected in tests.
4. **Upgrade notes.**
   - `upgrade/<version>.md` holds the steps a project must take in files it owns, each with
     the doctor check that proves it. A release with no such steps has a file that says so.
   - A plan that creates such a step adds `upgrade/pending/<plan-slug>.md`; the release plan
     gathers the pending files into the version's file. No plan edits a shared notes file.
   - The notes are embedded in the CLI.
5. **`koryph update --plan`.** Writes `plans/koryph-<version>.md` in the project and nothing
   else:
   - `files:` are the installed paths plus every project file the notes name;
   - `verify:` is `koryph check`, `make doctor` and `make lint`;
   - the body is the notes of every version after the lock's, up to the CLI's, in order;
   - it is refused when that plan file already exists.
   - `koryph init` on a project with an older lock offers it: at a terminal it asks "Write the
     upgrade plan now?" and runs `update --plan` on yes. Without a terminal it never waits; it
     prints the same step as a `Next:` line.
6. **`koryph repair [DIR] [--dry-run]`.** For a damaged installed file that git cannot supply.
   - It works only when the CLI's version equals the lock's, and says which CLI to install
     otherwise.
   - It lists each file that differs from the embedded copy with its diff, asks for
     confirmation (or `--yes` after a `--dry-run`), then rewrites those files with the same
     writer `update` uses.
   - It never commits; the result goes through a plan that lists the installed paths.
7. **Tests** (`go test`, built from fixture asset trees for two fake versions).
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
   - Pin: an exact pin refuses the next version; a release-line pin accepts a patch and
     refuses the next minor; a pin edited only in the working tree changes nothing.
   - Notice, against a local bare repository as the release source:
     - a newer tag prints the line;
     - a second run inside a day makes no lookup, and one after a day does;
     - an unreachable source changes neither output nor exit status;
     - the opt-out skips the lookup;
     - doctor and the shell notice show the cached answer with the network unavailable, and
       say "pinned" for a pinned project.
   - Repair restores a committed edit at the lock's version, writes nothing without
     confirmation, and refuses at another version.
8. **Docs.** `docs/user/upgrade.md` (indexed): the upgrade flow and what the reviewer of an
   upgrade plan checks (the version and the three verify results). `docs/dev/workflow.md`: how
   a plan records a pending upgrade note.

## Expected size

About 430 lines of Go, 420 of Go tests, 30 of shell, 70 of docs.

## Risks

- **Notes are prose.** An agent can apply one wrongly. Each step names the doctor check that
  proves it, and the plan's `verify:` runs doctor.
- **The notice needs access.** While the repository is private, only people who can read it are
  told about a new release. Everyone else sees nothing, and nothing fails.
- **One network call.** The lookup is the CLI's only use of the network. It sends nothing about
  the project, runs at most daily, and can be turned off.
