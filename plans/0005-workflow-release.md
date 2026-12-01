---
issue: none
spec: none
status: draft
files:
  - workflow.mk
  - versions.toml
  - Makefile
  - scripts/plan.sh
  - scripts/install.sh
  - .githooks/*
  - tests/workflow/*
  - .claude/settings.json
  - docs/dev/workflow.md
  - docs/dev/testing.md
  - docs/decisions/*
  - docs/user/*
verify:
  - make lint
  - make test-workflow
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0005: Release the shared workflow and install it into projects

Projects copy koryph's workflow by hand and run its tests on every change. The owner decided
(2026-12-01):

- koryph alone changes and tests the workflow.
- The owner releases vetted versions.
- koryph installs a release into a project, and the project records which koryph and Orca
  versions it uses.
- A project has no build or run-time dependency on koryph, and does not test the installed
  files.

## Why koryph, not Orca

Orca has no git policy to install. When koryph's Orca layer exists, the same release carries
the Orca version it was tested with.

## Steps

1. **Self-locating files.** The hooks find `scripts/` relative to their own path
   (`$(dirname "$0")/../scripts`), not the repository root. A new `workflow.mk` holds the
   workflow targets (`help`, `setup`, `fmt`, `lint-format`, `lint-docs`, `plan-check`,
   `plan-status`, `approve`, `merge`, `push`) and finds its scripts from its own path.
   koryph's `Makefile` includes it and keeps only koryph's own targets.
2. **Versions.** `versions.toml` holds the Orca version koryph is tested with
   (`orca = "none"` until the Orca layer pins one).
   - `make release V=x.y.z` (owner only, from a clean `main` that matches `origin/main`) runs
     `make lint` and `make test-workflow`, then creates an SSH-signed tag `vx.y.z`.
   - The owner pushes the tag with `make push`.
   - Deny `make release` and `git tag` to agents in `.claude/settings.json`.
3. **Install.** `make install DEST=<project checkout> V=x.y.z` runs `scripts/install.sh`.
   - **Source:** it takes the files from tag `vx.y.z`, never the working tree, and refuses a
     tag whose signature does not verify against `allowed_signers` on `main`.
   - **What it writes:**
     - `.koryph/scripts/{plan,lib,fmt,docs-index}.sh`, `.koryph/.githooks/*` and
       `.koryph/workflow.mk`;
     - three forwarding hooks in `.githooks/` that `exec` the matching
       `.koryph/.githooks/` hook, so a project's `core.hooksPath` never changes;
     - `.koryph/release.toml`: koryph version and commit, Orca version, and a SHA-256 for
       every file written.
   - **Drift:** if a file listed in an existing `.koryph/release.toml` no longer matches its
     hash, it refuses and names the file. Project edits are never silently overwritten.
   - **Commits:** none. The project commits the result on a branch under its own signed plan.
4. **Tests** (`tests/workflow/`):
   - The throwaway clone becomes a project with a release installed from a throwaway signed
     tag, so the suite proves the installed layout.
   - New cases: a fresh install, an update, a refusal on a drifted file, a refusal on an
     unsigned or untrusted tag.
5. **Docs.**
   - `docs/decisions/0003-workflow-release.md`: koryph is a scaffolding tool. It installs a
     signed release into a project, new or existing, and updates that scaffolding when a new
     release comes out. koryph owns every change and test of these files. The number 0002 stays reserved for the Orca
     decision.
   - Replace "The shared workflow is a reference copy" in `docs/dev/workflow.md`.
   - `docs/user/workflow.md` (indexed) covers:
     - install and update;
     - the project's `Makefile` line `include .koryph/workflow.mk`;
     - "never edit `.koryph/`";
     - the interface projects may use: `workflow.mk` targets and `lib.sh`'s `die` and
       `require`.
   - `docs/dev/testing.md`: what `make test-workflow` covers.

## Expected size

About 200 lines added and 40 removed; `install.sh` under 100 lines.

## Risks

- The `workflow.mk` targets, the hook arguments and `lib.sh` become an interface. A change
  that breaks it is called out in the release and in the project plan that installs it.
- The tools the scripts need (git, gitleaks, yq-go, shfmt, nixfmt, mdformat) stay in each
  project's dev shell. The user guide lists them, and a missing one fails with `require`'s
  message.
