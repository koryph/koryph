---
issue: none
spec: specs/project-assets.md
status: draft
files:
  - assets/ci/*
  - assets/scripts/plan.sh
  - assets/scripts/lib.sh
  - assets/workflow.mk
  - internal/*
  - tests/workflow/*
  - upgrade/pending/*
  - docs/dev/security.md
  - docs/user/*
  - specs/project-assets.md
  - docs/decisions/0003-project-assets.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0016: Re-check the guard rails on GitHub

**Deferred (owner, 2026-12-02).** Trigger: the first contributor with push access. Its steps
predate [decision 0004](../docs/decisions/0004-engine.md); re-plan against the engine then.

Every guard today runs on the pusher's machine, where hooks can be off. Once contributors push,
a second check that does not depend on local setup is needed. It detects; it cannot prevent,
because the free private plan has no branch protection. Last plan of `v0.2.0`; follows
[0015](0015-size-checks.md).

## Why koryph, not Orca

Orca does not see what reaches a repository's `main`.

## Steps

1. **`plan.sh verify-range FROM TO`.** For the commits `FROM..TO` on `main`:
   - history is linear and `TO` descends from `FROM`;
   - a commit with a `Plan:` trailer touches only files its plan listed, and that plan's
     approval at that point was signed by a key in `trust/approvers`;
   - a commit without one touches only `workflow.direct_on_main` paths;
   - installed files match `SHA256SUMS` at `TO`, and the lock is not `-dev`.
2. **`make ci-check`** in `workflow.mk`: `verify-range` for a push to `main`; for a pull
   request from `plan/<slug>`, the scope check of its commits against that plan. Then the
   secret scan of the same range and `make lint`.
3. **The workflow.** `assets/ci/github.yml`, installed by the `ci` group to
   `.github/workflows/koryph.yml` (the one installed file outside `.koryph/`; the lock lists
   it). It:
   - runs on pushes to `main` and on pull requests;
   - has read-only permissions and uses no secrets;
   - runs on a Linux runner and enters the project's dev shell through a Nix installer action
     pinned to a commit hash;
   - runs `make ci-check`.
4. **CLI.** `init`, `update` and `check` handle an installed path outside `.koryph/`.
5. **Tests** (local, in the workflow suite; nothing calls GitHub).
   - `verify-range` passes a range of properly merged plans and direct docs commits.
   - It fails, naming the commit, on: a merge commit; a commit outside its plan's files; a plan
     whose approval was unsigned; a non-docs commit with no `Plan:` trailer; an edited
     installed file.
   - The CLI installs, updates and checks the workflow file at its GitHub path.
6. **Docs.** `docs/dev/security.md`: what the re-check proves and what it cannot (someone who
   can push can also change the trust lists; this catches mistakes and bypassed hooks, not a
   determined owner of the repository). `docs/user/config.md`: the `ci` group.
7. **Upgrade note.** Add `ci` to the groups.
8. **Close the spec.** This is the last plan of `specs/project-assets.md`, so its Behaviour
   section becomes links to the docs pages that own each fact (`specs/README.md`). Before
   deleting a fact from the spec, confirm the owning page states it, and add it there if not.
   Problem, Acceptance criteria and Out of scope stay. Trim `docs/decisions/0003-project-assets.md`
   to the why and the rejected alternatives; the what lives in the docs.

## Expected size

About 200 lines added (`verify-range` about 70, tests about 90) and 20 removed, plus the spec
and decision trimmed by about 150 lines.

## Risks

- **Minutes.** A private repository has a monthly allowance of GitHub Actions minutes;
  entering a Nix dev shell costs one to two minutes a run.
- **A third-party action.** The Nix installer action is pinned by commit hash and changes only
  through a koryph release.
- **Detection only.** A failed re-check is a red mark on a commit already on `main`.
