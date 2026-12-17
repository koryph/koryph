---
description: What holds only for SvelteKit 2, in which of its modules are server-only.
versions: [kit 2]
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# SvelteKit 2

This page holds what differs for SvelteKit 2.

## Version

Written for SvelteKit 2.70.

## Names

| Pattern                                                                                                                                                                                                                                                                               | Before                      | After                  |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------- | ---------------------- |
| A module that must never reach the browser, as one holding a database client or a secret, is server-only when its name has the `.server.` infix, as in `db.server.js`, or when it lies in `src/lib/server/`; SvelteKit 2 treats a `server` directory anywhere else as an ordinary one | `src/lib/data/server/db.js` | `src/lib/server/db.js` |

## Sources

1. SvelteKit 2's documentation: its
   [server-only modules](https://github.com/sveltejs/kit/blob/version-2/documentation/docs/30-advanced/50-server-only-modules.md)
   page.
2. [SvelteKit's documentation for models](https://svelte.dev/docs/kit/llms.txt), now SvelteKit
   3's: its [server-only modules](https://svelte.dev/docs/kit/server-only-modules) page, on what
   SvelteKit 2 recognised.
