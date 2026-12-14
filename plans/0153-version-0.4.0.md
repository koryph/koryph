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
  - test "$(cat VERSION)" = 0.4.0 && grep -Fqx 'koryph 0.4.0' docs/user/install.md
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0153: the version is 0.4.0

`koryph release` refuses a version that is not `VERSION` ([spec](../specs/engine.md), UC8 1b),
and `koryph release next` gives `0.4.0`. This plan sets it for the next release.

## Steps

1. **`VERSION`** is `0.4.0`.
2. **`docs/user/install.md`**: the sample output of `koryph version` says `koryph 0.4.0`.

No other file states 0.3.0 as the running version, so none is added. `flake.nix` and
`flake.lock` pin the last release, `v0.3.0`, until the owner tags; the decision and plan records
that name koryph 0.3.0 record what ran then.

Left to a later plan: moving the flake input to `v0.4.0` once the tag exists (UC15 step 2).

## Expected size

One line of product code, as [0112](0112-version-0.3.0.md): one line in `VERSION`, one in the
install page.

## Risks

- **The tag is the owner's.** After this plan is merged and pushed the owner tags with
  `koryph release 0.4.0` (UC8), once the release's audit has no open gating finding (UC16):
  audit 4 found none at `bdefcde`; since then only plan 0132 merged.
