---
description: What holds only for SvelteKit 3, in refreshAll, shallow routing, responses and external redirects.
versions: [kit 3]
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# SvelteKit 3

This page holds what differs for SvelteKit 3.

## Version

Written for SvelteKit 3.5. svelte-check reports an import from `$app/stores`, which SvelteKit 3
removed, from `$app/environment`, which it deprecates for `$app/env` and its types no longer
declare, from the `$env` modules, which it deprecates for `$app/env/private` and `$app/env/public`
and its types no longer declare, and from `$lib`, an alias it no longer generates, so this page
lists none of them.

## Errors

| Pattern                                                                                                 | Before                  | After                                       |
| ------------------------------------------------------------------------------------------------------- | ----------------------- | ------------------------------------------- |
| A redirect to another site passes the `external` option, which SvelteKit 3 requires for an external URL | `redirect(303, payUrl)` | `redirect(303, payUrl, { external: true })` |

## Output

| Pattern                                                                                                                                                                                 | Before                                          | After                                                                |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------- | -------------------------------------------------------------------- |
| `refreshAll()` reruns the active page's `load` functions and refreshes its active remote functions, and keeps `page.state`; `invalidateAll()`, which resets `page.state`, is deprecated | `invalidateAll()`                               | `refreshAll()`                                                       |
| A history entry without a navigation, as a filter drawer the back button closes, comes from `goto` with `shallow: true`; `pushState` and `replaceState` are deprecated                  | `pushState(resolve('/shop'), { drawer: true })` | `goto(resolve('/shop'), { shallow: true, state: { drawer: true } })` |
| Where a `+server.js` handler would call the deprecated `json()` or `text()` helper of `@sveltejs/kit`, it builds the response with `Response.json()` or `new Response(text)`            | `return json({ ok: true })`                     | `return Response.json({ ok: true })`                                 |

## Sources

1. [SvelteKit's documentation for models](https://svelte.dev/docs/kit/llms.txt): its
   [`$app/navigation`](https://svelte.dev/docs/kit/$app-navigation),
   [shallow routing](https://svelte.dev/docs/kit/shallow-routing) and
   [SvelteKit 3 migration](https://svelte.dev/docs/kit/migrating-to-sveltekit-3) pages.
