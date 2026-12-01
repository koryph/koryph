---
issue: none
spec: specs/project-assets.md
status: draft
files:
  - assets/scripts/remote.sh
  - assets/compute.mk
  - assets/workflow.mk
  - assets/nix/tools.nix
  - assets/harness/*
  - assets/docs/*
  - tests/workflow/*
  - upgrade/pending/*
  - docs/user/*
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0015: The compute runner as an asset

the first project's compute runner is 113 generic lines: it runs a `make` target on an SSH host from a
pool kept outside the repository. It ships as the optional `compute` group, so every project
gets the same one and koryph tests it. Part of `v0.2.0`; follows [0014](0014-size-checks.md).

## Why koryph, not Orca

Orca's hosts and virtual machines run agents. These hosts run only build and test jobs, hold
no keys and never run a harness.

## Steps

1. **Lift** all of the first project's `scripts/remote.sh` into `assets/scripts/remote.sh`, changing
   only:
   - `FIRST_PROJECT_HOSTS` → `KORYPH_HOSTS`, default `~/.config/koryph/hosts`;
   - the job directory → `~/koryph-jobs`, the lock directory → `~/.cache/koryph/slots`;
   - messages use the refusal form;
   - when every slot is busy it waits on a lock instead of sleeping and retrying.
2. **Targets.** `assets/compute.mk` holds `remote`, `hosts` and `host`. `workflow.mk` includes
   it only when it is installed.
3. **Tools and permissions.** `tools.nix` adds `flock`. The harness baseline asks before
   `make remote` and denies `make host` and reading the host pool.
4. **Tests** (no network, no real host).
   - `make host` turns a host off and on and refuses an unknown one (lifted from the first project's
     suite).
   - A job on `local` with a stubbed `nix` receives exactly the committed `HEAD`, runs the
     target, and removes its job directory on success and on failure.
   - A bad target name is refused.
   - With every slot held, a second job starts when the first releases its lock.
5. **Docs.** `assets/docs/compute.md`: the pool file, the rules for hosts (no keys, no
   agents), and the targets. `docs/user/config.md`: the `compute` group.
6. **Upgrade note.** A project with its own runner deletes it and adds `compute` to its
   groups; the owner moves the pool file to `~/.config/koryph/hosts`.

## Expected size

About 130 lines moved in, 90 lines of tests, 50 of docs.

## Risks

- Detached jobs, warm caches and per-project host limits are not in this plan. Each needs its
  own plan when a project needs it.
- The pool file is personal and lives outside every repository; koryph only reads it.
