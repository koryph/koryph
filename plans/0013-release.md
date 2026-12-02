---
issue: none
spec: specs/project-assets.md
status: draft
files:
  - VERSION
  - upgrade/*
  - assets/workflow.mk
  - assets/scripts/plan.sh
  - Makefile
  - .claude/settings.json
  - assets/harness/*
  - tests/workflow/*
  - docs/dev/workflow.md
  - docs/user/*
verify:
  - make lint
  - make test
  - make package
  - make remote T=test PLATFORM=x86_64-linux
  - make remote T=package PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0013: Release koryph

**Deferred (owner, 2026-12-02).** Trigger: a second koryph release. Until then the owner tags by hand, as plan 0010's last step describes.

How a vetted koryph becomes a version projects can install. Covers AC8 of the
[spec](../specs/project-assets.md). Follows [0012](0012-governance-assets.md). When it merges,
the owner releases `v0.1.0`.

## Why koryph, not Orca

Releasing koryph is koryph's own business.

## Steps

1. **`make release V=x.y.z`** (owner only; a koryph target, not an installed one). It refuses
   unless:

   - the checkout is `main`, clean, and equal to `origin/main`;
   - `VERSION` is exactly `x.y.z`;
   - `upgrade/x.y.z.md` exists and `upgrade/pending/` is empty;
   - `make lint`, `make test` and `make package` pass here and, through `make remote`, on one
     enabled host of each other platform in the owner's pool.

   It then creates an SSH-signed tag `vx.y.z`, shows it, asks for confirmation as `make push`
   does, and pushes only that tag.

2. **Version discipline.** A test fails when `assets/`, `seeds/` or `upgrade/` differ from the
   latest tag while `VERSION` still equals that tag's version. The first plan after a release
   sets the next version with a `-dev` suffix; the release plan removes the suffix.

3. **This release.**

   - `VERSION` becomes `0.1.0`.
   - `upgrade/0.1.0.md` gathers the pending notes into "Adopting koryph from a hand-copied
     workflow":
     - split `allowed_signers` into `trust/`;
     - delete the copied scripts, hooks and their tests;
     - include `.koryph/workflow.mk` and import `.koryph/nix/tools.nix`;
     - point `AGENTS.md` at the shared rules;
     - replace an own compute runner with the `compute` group, and move the pool file (owner);
     - set `user.signingkey` and run `make setup` (owner).

4. **Permissions.** Deny `make release` and `git tag` to agents, in koryph's settings and in
   the harness baseline.

5. **Tests.**

   - `make release` refuses each unmet precondition and names it.
   - The version-discipline test fails on a changed asset with an unchanged `VERSION`.
   - A release from a throwaway clone creates a tag that verifies against `trust/approvers`.

6. **Docs.** `docs/user/install.md`: installing a release
   (`nix profile install git+ssh://git@github.com/koryph/koryph?ref=refs/tags/vx.y.z#koryph`).
   `docs/dev/workflow.md`: the release steps.

## Expected size

About 150 lines added and 10 removed.

## Risks

- A tag is hard to take back once projects install it. A bad release is fixed by the next
  version, never by moving the tag.
- Contributors need read access to this private repository to install the CLI. Checking out,
  building and committing in a project do not need it.
