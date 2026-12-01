---
issue: none
spec: specs/project-assets.md
status: approved
files:
  - assets/*
  - scripts/*
  - .githooks/*
  - Makefile
  - flake.nix
  - tests/workflow/*
  - .claude/settings.json
  - docs/dev/workflow.md
  - docs/dev/security.md
  - docs/dev/testing.md
verify:
  - make lint
  - make test-workflow
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0005: Move the workflow into the installed layout

The workflow files move to `assets/`, arranged exactly as they will be installed in a
project's `.koryph/`. After this plan one layout exists, and the test suite already runs
against it. Follows [0004](0004-workflow-trim.md).

## Why koryph, not Orca

Orca has no git policy to install.

## Steps

1. **Move.**
   - `scripts/{plan,lib,fmt,docs-index}.sh` → `assets/scripts/`.
   - `.githooks/*` → `assets/hooks/`.
   - Each hook finds `scripts/` relative to its own path (`$(dirname "$0")/../scripts`), not
     the repository root.
2. **`assets/workflow.mk`.** It holds the workflow targets (`help`, `setup`, `fmt`,
   `lint-format`, `lint-docs`, `plan-check`, `plan-status`, `approve`, `merge`, `push`) and
   finds its scripts from its own path. `setup` sets `core.hooksPath` to the hooks directory
   beside it. `fmt` and `lint` are double-colon targets so a project can add recipes.
3. **`assets/nix/tools.nix`.** A function from `pkgs` to the list of tools the scripts need.
   koryph's `flake.nix` imports it, so the list exists once.
   - It is complete: bash, the GNU core utilities, sed, grep, awk, find, diff, git, OpenSSH
     and make, beside the tools already listed. A script never meets the host's own versions,
     which differ between macOS and Linux.
   - `lib.sh` stops with one line when bash is older than 4 or a required tool is missing:
     the script was started outside the dev shell.
   - `assets/.gitattributes` marks every installed file `-text`, so git never converts line
     endings and checksums hold on every platform.
4. **koryph keeps working.**
   - `Makefile` includes `assets/workflow.mk` and keeps only koryph's own targets.
   - `.githooks/*` become three-line forwarders to `assets/hooks/*`, so `core.hooksPath` does
     not change in this plan. [0014](0014-self-host.md) removes them.
5. **`fmt.sh` skips `.koryph/`.** A project's formatter versions never fail on files it may
   not edit.
6. **Tests.** The suite builds its throwaway clone as a project: `assets/` copied to
   `.koryph/`, a `Makefile` that includes `.koryph/workflow.mk`, and `core.hooksPath` set to
   `.koryph/hooks`. It runs with `PATH` reduced to the dev shell's own entries (those under
   `/nix/store`), so a script that reaches for a host tool fails the same way on every
   machine. New cases:
   - `fmt.sh check` ignores an unformatted file under `.koryph/`;
   - hooks run correctly from `.koryph/hooks`;
   - a script run under bash 3 stops with the dev-shell message.
7. **Permissions and docs.**
   - `.claude/settings.json`: the ask rules name `assets/scripts/plan.sh` and
     `assets/hooks/**`.
   - `docs/dev/workflow.md`, `security.md` and `testing.md` name the new paths.

## Expected size

Mostly renames. About 180 lines added (`workflow.mk`, `tools.nix`, forwarders, test setup) and
70 removed.

## Risks

- Until [0014](0014-self-host.md), koryph's hooks still run from the working copy being
  edited. `make test-workflow` runs before the commit that changes a hook, as today.
- A project sees `workflow.mk`'s target names from now on. They are listed in step 2 and
  become part of the interface.
