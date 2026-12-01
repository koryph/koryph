---
issue: none
spec: specs/project-assets.md
status: approved
files:
  - assets/scripts/remote.sh
  - assets/compute.mk
  - assets/workflow.mk
  - assets/nix/tools.nix
  - assets/docs/*
  - Makefile
  - .claude/settings.json
  - tests/workflow/*
  - upgrade/pending/*
  - docs/dev/testing.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0006: The compute runner as an asset

koryph must work on Linux and macOS, so every plan from here on runs its tests on both. The
tool for that already exists: the first project's compute runner, 113 generic lines that run a `make`
target on an SSH host from a pool kept outside the repository. This plan brings it into koryph
as the optional `compute` group. Follows [0005](0005-asset-layout.md); covers AC18 of the
[spec](../specs/project-assets.md) together with the `verify:` lines of the later plans.

## Why koryph, not Orca

Orca's hosts and virtual machines run agents. These hosts run only build and test jobs, hold
no keys and never run a harness.

## Steps

1. **Lift** all of the first project's `scripts/remote.sh` into `assets/scripts/remote.sh`, changing
   only:
   - `FIRST_PROJECT_HOSTS` → `KORYPH_HOSTS`, default `~/.config/koryph/hosts`;
   - the job directory → `~/koryph-jobs`, the lock directory → `~/.cache/koryph/slots`;
   - when every slot is busy it waits on a lock instead of sleeping and retrying.
2. **Choose by platform.** `make remote T=<target> PLATFORM=<platform>` runs on any enabled
   host of that platform (the pool file already records each host's platform). `HOST=<alias>`
   still names one host; with neither, any enabled host.
3. **Targets.** `assets/compute.mk` holds `remote`, `hosts` and `host`. `workflow.mk` includes
   it only when it is present.
4. **Tools and permissions.** `tools.nix` adds `flock`. koryph's `.claude/settings.json` asks
   before `make remote` and denies `make host` and reading the host pool.
5. **Tests** (no network, no real host).
   - `make host` turns a host off and on and refuses an unknown one (lifted from the first project's
     suite).
   - A job on `local` with a stubbed `nix` receives exactly the committed `HEAD`, runs the
     target, and removes its job directory on success and on failure.
   - A bad target name is refused.
   - With every slot held, a second job starts when the first releases its lock.
   - `PLATFORM=` picks a host of that platform and refuses when none is enabled.
6. **Docs.** `assets/docs/compute.md`: the pool file, the rules for hosts (no keys, no
   agents), and the targets. `docs/dev/testing.md`: from this plan on, a koryph plan's
   `verify:` runs its tests on the owner's Mac and on a Linux host.
7. **Upgrade note** (`upgrade/pending/0006-compute-asset.md`, gathered at release): a project
   with its own runner deletes it and adds `compute` to its groups; the owner moves the pool
   file to `~/.config/koryph/hosts`.

## Expected size

About 140 lines moved in and changed, 100 lines of tests, 50 of docs.

## Risks

- **First Linux run.** This plan's `verify:` is the first time the trimmed suite and the new
  layout run on Linux. A failure there may belong to 0004 or 0005 and is fixed here.
- **Only the platforms in the owner's pool are proven**: `aarch64-darwin` (the laptop) and
  `x86_64-linux`. `aarch64-linux` builds but stays unproven until a host of that kind exists.
- Detached jobs, warm caches and per-project host limits are not in this plan.
- The pool file is personal and lives outside every repository; koryph only reads it.
