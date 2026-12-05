---
issue: none
spec: specs/site.md
status: approved
size: 2
files:
  - site/astro.config.mjs
  - site/public/CNAME
verify:
  - make lint
  - make site-build
  - test "$(cat site/dist/CNAME)" = koryph.build && grep -q 'https://koryph.build/' site/dist/sitemap-index.xml && ! grep -rqF 'koryph.ai' site/dist
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0086: the site's address is koryph.build

The owner changed the project's canonical address ([spec](../specs/site.md), F7).

## The owner, on the remote

Settings, Pages: source "GitHub Actions" and custom domain `koryph.build`. The domain's
records already point at the remote's Pages.

## Steps

1. **`site/astro.config.mjs`**: the site's address is `https://koryph.build`.
2. **`site/public/CNAME`** holds `koryph.build`.

## Expected size

Two lines.

## Risks

- **None known.** No page or other file names the old address.
