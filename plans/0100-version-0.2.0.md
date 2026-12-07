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

# 0100: the version is 0.2.0

`koryph release` refuses a version that is not `VERSION` ([spec](../specs/engine.md), UC8 1b).
This plan sets it for the next release.

## Steps

1. **`VERSION`** is `0.2.0`.
2. **`docs/user/install.md`**: the sample output of `koryph version` says `koryph 0.2.0`.

No other file states 0.1.0 as the running version, so none is added:

- `README.md` calls `v0.1.0` the first release, and `docs/user/install.md`, `specs/engine.md` and
  `internal/engine/setup.go` name the sub-agent files koryph 0.1.0 wrote. Both stay true.
- `site/src/pages/index.astro` names the newest release tag, not `VERSION`
  ([0102](0102-site-last-release.md)).
- `flake.nix` and `flake.lock` pin the last release, which is `v0.1.0` until the owner tags.
- `internal/engine/releasenext_test.go` uses `0.1.0` as a fixture.

Left to a later plan: moving the flake input to `v0.2.0` once the tag exists (UC15 step 2).

## Expected size

One line of product code, as [0077](0077-first-version.md) changed: one line in `VERSION`, one in
the install page.

## Risks

- **The tag is the owner's.** After this plan is merged and pushed the owner runs
  `koryph release 0.2.0`, and only once the release's audit has no open gating finding (UC16).
- **This plan is pushed only after [0102](0102-site-last-release.md) is merged and pushed.**
  Before it the landing page reads `VERSION` and would link `v0.2.0` as the last release from
  the push until the owner tags; after it the page names `v0.1.0` until the tag exists.
