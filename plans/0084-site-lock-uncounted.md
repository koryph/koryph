---
issue: none
spec: specs/site.md
status: approved
size: 1
files:
  - koryph.toml
verify:
  - make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0084: the site's dependency lock is not counted

The site ([spec](../specs/site.md), F5) pins its tools with a lock of several thousand
generated lines. koryph reads a project's settings from `main`, so the plan that adds the
lock cannot also be the one that leaves it out of the size count and the width rule: the
setting has to be on `main` first.

## Steps

1. **`koryph.toml`**: `uncounted` gains `site/package-lock.json`.

## Expected size

One line.

## Risks

- **The file does not exist yet**, so the setting changes nothing until
  [0083](0083-site.md) merges.
