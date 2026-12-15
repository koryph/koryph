---
covers: ['*.svelte', '*.svelte.js', '*.svelte.ts', '*.svelte.*.js', '*.svelte.*.ts', '*/+*.js', '*/+*.ts']
description: How to write Svelte 5 components and SvelteKit's load functions, form actions and $app modules where svelte-check, eslint-plugin-svelte and prettier-plugin-svelte say nothing.
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Svelte

## Authority

This page states its [sources](#sources) in koryph's own words and copies none of their text.
Where they differ, prettier-plugin-svelte's output wins first, then the Svelte maintainers'
documentation, Svelte's before SvelteKit's; the project's own page wins over all of them.

## Version

Written for Svelte 5.61, SvelteKit 3.5 and Svelte's Vite plugin 7.3. A project declares its
versions in `package.json`, in the `svelte`, `@sveltejs/kit` and `@sveltejs/vite-plugin-svelte`
entries of `devDependencies`: write only what those versions allow. svelte-check reports an
import from `$app/stores`, which SvelteKit 3 removed, from `$app/environment`, which it
deprecates for `$app/env` and its types no longer declare, and from `$lib`, an alias it no
longer generates, and in a component in runes mode the syntax that mode deprecates, so this page
lists none of them.

## Packages

| Pattern                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Before                                                                                                       | After                                                                                                                                                                                                                               |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A `load` function returns its data and never writes to state the app shares; per-request state that the server renders reaches children through `createContext` (Svelte 5.40), as a getter that they call where they read it when the parent can replace the value, as a `load` replaces `data.cart`, or as the reactive object itself when the parent only changes its fields, never through a module's top-level `$state`, which the server shares between requests | `cart.items = (await res.json()).items` in the `load` of `+layout.js`, `cart` imported from `cart.svelte.ts` | `return { cart: await res.json() }`; `setCart(() => data.cart)` in `+layout.svelte`; in a child, `const cart = getCart()`, read as `cart().items.length`; both from `export const [getCart, setCart] = createContext<() => Cart>()` |
| Ordinary reactive state shared between components is a class with `$state` fields, not a store; a store stays for complex asynchronous streams or manual control of subscriptions                                                                                                                                                                                                                                                                                     | `export const count = writable(0)`                                                                           | `class Counter { count = $state(0) }`                                                                                                                                                                                               |
| `$state` holds only what changes and is read by the markup, a `$derived` or an `$effect`                                                                                                                                                                                                                                                                                                                                                                              | `let title = $state('Hello')`, never assigned                                                                | `const title = 'Hello'`                                                                                                                                                                                                             |

## Errors

| Pattern                                                                                                 | Before                                         | After                                                                       |
| ------------------------------------------------------------------------------------------------------- | ---------------------------------------------- | --------------------------------------------------------------------------- |
| `error()` and `redirect()` from `@sveltejs/kit` throw by themselves (SvelteKit 2)                       | `throw error(404, 'Not found')`                | `error(404, 'Not found')`                                                   |
| `redirect()` is never called inside a `try` block, whose `catch` would take it                          | `try { redirect(303, '/') } catch (e) { ... }` | the `try` around only the call that can fail; `redirect(303, '/')` after it |
| An action whose input fails validation returns `fail()` with the fields to show again, never a password | `return { error: 'name too short' }`           | `return fail(422, { name, tooShort: true })`                                |

## Names

| Pattern                                                                                                                                                                                                                            | Before                                                | After                                |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- | ------------------------------------ |
| A module of the app that uses runes is named `.svelte.js` or `.svelte.ts`; a test's name is in [Tests](#tests)                                                                                                                     | `$state` in `counter.js`                              | `$state` in `counter.svelte.js`      |
| A `load` in `+page.js` can run on the server and in the browser, so it uses only what works in both; one that reads a database, a file or a private variable, or makes a request only the server can make, is in `+page.server.js` | `import { getPost } from '../../db.js'` in `+page.js` | the same import in `+page.server.js` |

## Comments

| Pattern                                                                                                                                                                                                         | Before                                 | After                                             |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------- | ------------------------------------------------- |
| A component whose callers must know something its props do not show, as a context a parent sets first, says so in an HTML comment that starts with `@component`, which editors show where the component is used | `<!-- Needs setCart() in a parent -->` | `<!-- @component Needs setCart() in a parent -->` |

## Output

| Pattern                                                                                                                                                                                                                                                               | Before                                                                            | After                                                                                     |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| A component reports to its parent through callback props, not `createEventDispatcher`; an optional one is called with `?.`                                                                                                                                            | `dispatch('select', id)`                                                          | `let { onselect } = $props();`, then `onselect?.(id)`                                     |
| Work that answers a user's action runs in the event handler, not in an `$effect`                                                                                                                                                                                      | `$effect(() => { if (submitted) save(); })`                                       | `<button type="button" onclick={save}>`                                                   |
| Listeners on `window` or `document` are `<svelte:window>` or `<svelte:document>` attributes, except one that calls `preventDefault()` on `touchstart` or `touchmove`, which Svelte makes passive                                                                      | `onMount` calling `window.addEventListener('keydown', h)`                         | `<svelte:window onkeydown={h} />`                                                         |
| An `$effect` never tests `browser`: effects do not run on the server                                                                                                                                                                                                  | `$effect(() => { if (browser) localStorage.setItem('n', n); })`                   | `$effect(() => { localStorage.setItem('n', n); })`                                        |
| An `{#each}` block's key is stable and unique to its item, as an id, never the item's index                                                                                                                                                                           | `{#each rows as row, i (i)}`                                                      | `{#each rows as row (row.sku)}`                                                           |
| A view setting a user expects to keep in a shared or reopened link, as a grid or list layout, is a search parameter of the URL, which a component reads through `page` from `$app/state` (SvelteKit 2.12) in its markup or a `$derived`, so the value follows the URL | `let view = $state('list')`                                                       | `const view = $derived(page.url.searchParams.get('view') ?? 'list')`                      |
| A form posts to an action in `+page.server.js`, which runs without JavaScript; `use:enhance` from `$app/forms` is an optional enhancement that saves the page a full reload                                                                                           | `onsubmit` that calls `preventDefault()` and posts with `fetch` to a `+server.js` | `<form method="POST">`, the action in `+page.server.js`, `use:enhance` added where wanted |
| `refreshAll()` (SvelteKit 2.27) reruns the active page's `load` functions and keeps `page.state`; `invalidateAll()`, which resets it, is deprecated in SvelteKit 3                                                                                                    | `invalidateAll()`                                                                 | `refreshAll()`                                                                            |

## Tests

The project's own page names the test runner and sets it up: a test that uses runes goes through
Svelte's compiler, and one that runs effects needs Svelte's client runtime.

| Pattern                                                                                                                                                                                                                                                                   | Before                                    | After                                                                                                                  |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| A test file that uses runes has `.svelte` before the suffix its runner looks for, as `.test` or `.spec`; Svelte's Vite plugin compiles a name with `.svelte.` before its last extension from its version 4.0, and a runner with another transform is set up to compile it | `$state` in `counter.test.js`             | `$state` in `counter.svelte.test.js`                                                                                   |
| An `$effect` created outside a component, as a test of a `.svelte.js` module creates it, runs inside `$effect.root`, and the test calls the cleanup it returns in a `finally`, so a failed expectation still runs it                                                      | the `$effect` created in the test's body  | `const cleanup = $effect.root(() => { ... });`, then `try { flushSync();`, the expectation, `} finally { cleanup(); }` |
| After a change of state, `flushSync()` runs pending effects before the expectation                                                                                                                                                                                        | `count = 1;`, then the expectation        | `count = 1; flushSync();`, then the expectation                                                                        |
| Logic is tested apart from its component where it can be                                                                                                                                                                                                                  | a component mounted to test a computation | the computation in a `.svelte.js` module, tested alone                                                                 |

## Checks

`koryph fmt` has no built-in Svelte formatter, so each tool is a `[[tool]]` entry to copy into
`koryph.toml`, run from the dev shell by its bare name. Installing the packages puts their commands
in `node_modules/.bin`, which only `npm run` adds to `PATH`, so the project's dev shell puts it on
`PATH`. Each check exits nonzero on a finding, ESLint's on a warning too through `--max-warnings 0`.
[svelte-check](https://svelte.dev/docs/cli/sv-check) runs on the whole project, warnings included.
ESLint and Prettier take the files whose names hold `.svelte`: components, rune modules and their
tests; route files such as `+page.js` are plain JavaScript or TypeScript, which the project's own
entries check. The project's ESLint configuration includes
[eslint-plugin-svelte](https://sveltejs.github.io/eslint-plugin-svelte/)'s `recommended`, gives
typescript-eslint's parser to `<script lang="ts">` and `.svelte.ts` files, as the plugin's
TypeScript setup shows, and to test files with runes in TypeScript, as `counter.svelte.test.ts` or
`counter.svelte.spec.ts`, and declares the runes as globals in every test file with runes: the
plugin's setup does not parse those as Svelte; its Prettier configuration loads
[prettier-plugin-svelte](https://github.com/sveltejs/prettier-plugin-svelte). `eslint --fix` exits 1
when an error it cannot fix remains, and `koryph fmt` stops there: fix that error by hand. A warning
it leaves exits 0, and `koryph lint` reports it. Run `koryph fmt <paths>` with the plan's paths:
with no paths it rewrites every matching file in the project.
`lint.width` refuses an npm project's `package-lock.json` until `refinement.uncounted` names it.

```toml
[[tool]]
name = "svelte-check"
check = ["svelte-check", "--fail-on-warnings"]

[[tool]]
name = "eslint-plugin-svelte"
glob = "*.svelte*"
check = ["eslint", "--max-warnings", "0"]
write = ["eslint", "--fix"]

[[tool]]
name = "prettier-plugin-svelte"
glob = "*.svelte*"
check = ["prettier", "--check"]
write = ["prettier", "--write"]
```

## For reviewers

No tool above sees the patterns on this page, or a habit brought over from another framework: a
reviewer records a departure as a finding that does not gate ([verdict](../review.md#verdict)).

## Sources

1. [Svelte's documentation for models](https://svelte.dev/docs/svelte/llms.txt): its
   [best practices](https://svelte.dev/docs/svelte/best-practices),
   [context](https://svelte.dev/docs/svelte/context),
   [stores](https://svelte.dev/docs/svelte/stores),
   [`.svelte.js` files](https://svelte.dev/docs/svelte/svelte-js-files),
   [testing](https://svelte.dev/docs/svelte/testing) and
   [Svelte 5 migration](https://svelte.dev/docs/svelte/v5-migration-guide) pages.
2. [SvelteKit's documentation for models](https://svelte.dev/docs/kit/llms.txt): its
   [loading data](https://svelte.dev/docs/kit/load),
   [form actions](https://svelte.dev/docs/kit/form-actions),
   [state management](https://svelte.dev/docs/kit/state-management),
   [`$app/navigation`](https://svelte.dev/docs/kit/$app-navigation) and
   [SvelteKit 3 migration](https://svelte.dev/docs/kit/migrating-to-sveltekit-3) pages.

Svelte publishes an official skill,
[svelte-core-bestpractices](https://github.com/sveltejs/ai-tools/tree/main/tools/skills/svelte-core-bestpractices),
which a project may fetch from a source it authorises and then name under a plan's `skills:`;
koryph neither ships nor runs it.
