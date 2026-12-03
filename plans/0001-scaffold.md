---
issue: none
spec: none
status: done
files:
  - '*'
verify:
  - make lint
  - REPO=$PWD bash <guard-rail verification script> main
  - git clone <this repository> into an empty directory, then `env -i HOME=$HOME PATH=/nix/var/nix/profiles/default/bin:/usr/bin:/bin nix develop -c make lint`
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0001: Repository scaffold

koryph starts from an empty repository with the development workflow a pilot project uses, so it can be
developed on its own and projects can adopt it later. No product code: no Orca plugin (waits for
spike 0000) and no compute runner (plan 0002).

A bootstrap plan: its files land before the hooks exist, so it lists `*`. Every later change
goes through signed plans enforced by the hooks it installs. Approved by the owner in session
(2026-12-01), since no `make approve` exists before this plan.

## The shared workflow (koryph's copy, the reference projects adopt)

Copied from the pilot project at `850820b`, relicensed Apache-2.0, and made generic:

| Path                                                     | Change from the pilot project                                                                                                     |
| -------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| `.githooks/*`, `scripts/fmt.sh`, `scripts/docs-index.sh` | license line                                                                                                                      |
| `scripts/plan.sh`                                        | `approve` signs with git's `user.signingkey` (or `PLAN_SIGNING_KEY` for one run) instead of a pilot project variable and key path |
| `scripts/lib.sh`                                         | default message prefix `script`                                                                                                   |
| `allowed_signers`                                        | none (the owner's key); approvers and authors split later                                                                         |
| `Makefile`                                               | without the compute targets                                                                                                       |
| `flake.nix`, `flake.lock`, `.envrc`                      | without Beads, Dolt, tmux and the `BEADS_DIR` hook                                                                                |
| `.claude/settings.json`                                  | without compute and tracker rules; protects `~/.config/koryph/`                                                                   |
| `.editorconfig`, `.gitignore`                            | SPDX header added                                                                                                                 |

## koryph's own files

`AGENTS.md`, `CLAUDE.md`, `README.md`; the docs indexes; `docs/dev/workflow.md`, `context.md`,
`testing.md`, `security.md` (adapted); `docs/dev/architecture.md` and `docs/dev/review.md`
(review criteria with the runaway checks); `agents/roles/implementer.md` and `reviewer.md`;
`docs/decisions/0001-reboot.md`; `plans/README.md`, `specs/README.md`.

Not copied: the pilot project's product docs, compute runner and docs, orchestrator profiles, tracker
files.

## Expected size

About 1,500 lines added, almost all copied workflow files and docs; no product code.

## Steps

1. Owner: `git config user.email mccodeman@proton.me`, then after the files land,
   `nix develop -c make setup` and `git config user.signingkey <owner signing key>`.
2. Write the files; `make fmt`; `make lint`; bootstrap commits with hooks off.
3. Independent review by another harness against `docs/dev/review.md`; fix its document
   findings here; its workflow-script findings become plan 0003 (hardening), applied to this
   copy first and adopted by projects afterwards.
4. Owner runs the guard-rail verification here, creates the private GitHub repository, pushes
   with `make push`; this plan is marked `done`.

## Evidence

- `make lint`: passes (shellcheck, docs index, formatting).
- Fresh clone with only Nix on `PATH`: `make lint` passes.
- Every file carries an Apache-2.0 SPDX header except `.claude/settings.json` (JSON has no
  comments) and `flake.lock` (generated).
- Codex review (read-only, 2026-12-01): FAIL with 23 findings. Document findings fixed in this
  plan; workflow-script findings (rename hiding a deleted trust file, a `main` tag shadowing the
  branch, OpenPGP signatures counting as approvals, unpinned merge and push, others) go to plan
  0003, with a failing test for each.
- Guard-rail verification (owner's run, 2026-12-01): 21 passed, 0 failed; host-pool checks
  skipped (no `make host` until plan 0002).
