---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - VERSION
  - docs/user/install.md
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0112: the version is 0.3.0

`koryph release` refuses a version that is not `VERSION` ([spec](../specs/engine.md), UC8 1b),
and `koryph release next` gives `0.3.0`. This plan sets it for the next release.

## Steps

1. **`VERSION`** is `0.3.0`.
2. **`docs/user/install.md`**: the sample output of `koryph version` says `koryph 0.3.0`.

No other file states 0.2.0 as the running version, so none is added:

- `flake.nix` and `flake.lock` pin the last release, which is `v0.2.0` until the owner tags.
- `internal/engine/releasenext_test.go` and `internal/engine/stats_test.go` use `0.2.0` and
  `v0.2.0` as fixtures.
- `plans/0013-release.md`, `0014-self-host.md`, `0016-ci-recheck.md`, `0025-cli-update.md`,
  `0100-version-0.2.0.md`, `0101-release-fixes.md`, `0103-release-trims.md`,
  `0105-upgrade-0.2.0.md`, `0106-site-tag-deploy.md` and `0110-stats-release.md` record what
  was true when each was written.
- `plans/0031-release-0.3.0.md` predates the release tags; the 0.3.0 release it planned was
  never tagged.
- `plans/0032-update-0.3.0.md` predates the release tags; the 0.3.0 it planned an upgrade to was
  never tagged.
- `site/package-lock.json` names npm packages at their own `0.2.0`, not koryph.

Left to a later plan: moving the flake input to `v0.3.0` once the tag exists (UC15 step 2).

## Expected size

One line of product code, as [0100](0100-version-0.2.0.md) changed: one line in `VERSION`, one in
the install page.

## Risks

- **The tag is the owner's.** After this plan is merged and pushed the owner tags with
  `koryph release 0.3.0` (UC8). The owner's practice, as for 0.2.0, is to tag only once the
  release's audit has no open gating finding (UC16).
