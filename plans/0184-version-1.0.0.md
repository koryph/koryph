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
  - test "$(cat VERSION)" = 1.0.0 && grep -Fqx 'koryph 1.0.0' docs/user/install.md
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0184: the version is 1.0.0

`VERSION` is `0.4.0`, which was never released: GitHub refused the push of its tag, saying that
creating it is restricted, though neither the repository nor the organization has a ruleset. The
likely cause is that an earlier repository under the same name used that tag for an immutable
release, and GitHub never frees such a name. This is not proven: those releases can no longer be
seen. The numbers after `0.4.0` may be reserved too, so the next release takes a number clear of
them. The owner chose `1.0.0` on 2026-12-18.

`koryph release` refuses a version that is not `VERSION` ([spec](../specs/engine.md), UC8 1b).

## Steps

1. **`VERSION`** is `1.0.0`.
2. **`docs/user/install.md`**: the sample output of `koryph version` says `koryph 1.0.0`.

No other file states 0.4.0 as the running version. `flake.nix` and `flake.lock` pin the last
release, `v0.3.0`, until the owner tags; moving them to `v1.0.0` is a later plan (UC15 step 2).

The full suite is not a `verify:` line: no code changes, and plan 0180's merge recorded it.

## Expected size

One line of product code, in `VERSION`, and one in the install page.

## Risks

- **GitHub may refuse `v1.0.0` too**, if the earlier repository used it or the cause is another.
  Then the question goes to GitHub's support; nothing in this plan has to be undone.
- **The tag is the owner's**, with `koryph release 1.0.0` (UC8), once the release's audit has no
  open gating finding (UC16).
