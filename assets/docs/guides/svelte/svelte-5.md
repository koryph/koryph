---
description: What holds only for Svelte 5, in its runes, context, events, effects and tests of runes.
versions: [svelte 5]
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Svelte 5

This page holds what differs for Svelte 5.

## Version

Written for Svelte 5.61 and Svelte's Vite plugin 7.3, which a project declares in the
`@sveltejs/vite-plugin-svelte` entry of `devDependencies`. svelte-check reports, in a component in
runes mode, the syntax that mode deprecates, so this page lists none of it.

## Packages

| Pattern                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Before                                                                                                                 | After                                                                                                                                                                                          |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Per-request state that the server renders and that components deeper in the tree share, beyond what props pass down, reaches them through `createContext` (Svelte 5.40), as a getter that they call where they read it when the parent can replace the value, as a `load` replaces `data.cart`, or as the reactive object itself when the parent only changes its fields, never through a module's top-level `$state`, which the server shares between requests | `cart` a top-level `$state` of `cart.svelte.ts`, set from `data.cart` in `+layout.svelte` and imported by its children | `setCart(() => data.cart)` in `+layout.svelte`; in a child, `const cart = getCart()`, read as `cart().items.length`; both from `export const [getCart, setCart] = createContext<() => Cart>()` |
| Ordinary reactive state shared between components is a class with `$state` fields, not a store; a store stays for complex asynchronous streams or manual control of subscriptions                                                                                                                                                                                                                                                                               | `export const theme = writable('light')`                                                                               | `class Theme { mode = $state('light') }`                                                                                                                                                       |
| `$state` holds only what changes and is read by the markup, a `$derived` or an `$effect`                                                                                                                                                                                                                                                                                                                                                                        | `let title = $state('Hello')`, never assigned                                                                          | `const title = 'Hello'`                                                                                                                                                                        |

## Names

| Pattern                                                                                                        | Before                   | After                           |
| -------------------------------------------------------------------------------------------------------------- | ------------------------ | ------------------------------- |
| A module of the app that uses runes is named `.svelte.js` or `.svelte.ts`; a test's name is in [Tests](#tests) | `$state` in `counter.js` | `$state` in `counter.svelte.js` |

## Output

In runes mode an event listener is an attribute, as `<svelte:window onkeydown={h} />`.

| Pattern                                                                                                                                                                                               | Before                                                                      | After                                                              |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| A component reports to its parent through callback props, not `createEventDispatcher`; an optional one is called with `?.`                                                                            | `dispatch('select', id)`                                                    | `let { onselect } = $props();`, then `onselect?.(id)`              |
| Work that answers a user's action runs in the event handler, not in an `$effect`                                                                                                                      | `$effect(() => { if (submitted) save(); })`                                 | `<button type="button" onclick={save}>`                            |
| A `touchstart` or `touchmove` listener that calls `preventDefault()` is added with `on` from `svelte/events`, not as an `ontouchstart` or `ontouchmove` attribute, whose handler Svelte makes passive | `<svelte:window ontouchmove={stop} />`, `stop` calling `e.preventDefault()` | `$effect(() => on(window, 'touchmove', stop, { passive: false }))` |
| An `$effect` never tests `browser`: effects do not run on the server                                                                                                                                  | `$effect(() => { if (browser) localStorage.setItem('n', n); })`             | `$effect(() => { localStorage.setItem('n', n); })`                 |

## Tests

A test that uses runes goes through Svelte's compiler, and one that runs effects needs Svelte's
client runtime; the project's own page sets up its runner for both.

| Pattern                                                                                                                                                                                                                                                       | Before                                   | After                                                                                                                  |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| A test file that uses runes has `.svelte` before the suffix its runner looks for, as `.test` or `.spec`; Svelte's Vite plugin compiles such a name ending in `.js` or `.ts` from its version 4.0, and a runner with another transform is set up to compile it | `$state` in `counter.test.js`            | `$state` in `counter.svelte.test.js`                                                                                   |
| An `$effect` created where no parent effect is active, as a test of a `.svelte.js` module creates it outside any component, runs inside `$effect.root`, and the test calls the cleanup it returns in a `finally`, so a failed expectation still runs it       | the `$effect` created in the test's body | `const cleanup = $effect.root(() => { ... });`, then `try { flushSync();`, the expectation, `} finally { cleanup(); }` |
| After a change of state, `flushSync()` runs pending effects before the expectation                                                                                                                                                                            | `count = 1;`, then the expectation       | `count = 1; flushSync();`, then the expectation                                                                        |

## Sources

1. [Svelte's documentation for models](https://svelte.dev/docs/svelte/llms.txt): its
   [best practices](https://svelte.dev/docs/svelte/best-practices),
   [context](https://svelte.dev/docs/svelte/context),
   [stores](https://svelte.dev/docs/svelte/stores),
   [`.svelte.js` files](https://svelte.dev/docs/svelte/svelte-js-files),
   [basic markup](https://svelte.dev/docs/svelte/basic-markup),
   [`svelte/events`](https://svelte.dev/docs/svelte/svelte-events),
   [runtime errors](https://svelte.dev/docs/svelte/runtime-errors),
   [testing](https://svelte.dev/docs/svelte/testing) and
   [Svelte 5 migration](https://svelte.dev/docs/svelte/v5-migration-guide) pages.
2. [SvelteKit's documentation for models](https://svelte.dev/docs/kit/llms.txt): its
   [state management](https://svelte.dev/docs/kit/state-management) page.
