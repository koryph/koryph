---
covers: ['*.svelte', '*.svelte.js', '*.svelte.ts', '*.svelte.*.js', '*.svelte.*.ts', '*/+*.js', '*/+*.ts']
description: How to write Svelte components and SvelteKit's load functions, form actions and $app modules where svelte-check, eslint-plugin-svelte and prettier-plugin-svelte say nothing.
versions:
  - name: svelte
    file: package.json
    fields: [dependencies.svelte, devDependencies.svelte, peerDependencies.svelte]
  - name: kit
    file: package.json
    fields: [dependencies.@sveltejs/kit, devDependencies.@sveltejs/kit, peerDependencies.@sveltejs/kit]
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Svelte

## Authority

This page states its [sources](#sources) in koryph's own words and copies none of their text.
Where they differ, prettier-plugin-svelte's output wins first, then the Svelte maintainers'
documentation, Svelte's before SvelteKit's; the project's own page wins over all of them.

## Version

Written for Svelte 4 and 5 and SvelteKit 2 and 3. A project declares its versions in
`package.json`, in the `svelte` and `@sveltejs/kit` entries of `dependencies`, `devDependencies`
or `peerDependencies`: write only what those versions allow. What holds for only one major is on
that major's page: [Svelte 4](svelte/svelte-4.md), [Svelte 5](svelte/svelte-5.md),
[SvelteKit 2](svelte/kit-2.md) and [SvelteKit 3](svelte/kit-3.md).

## Packages

| Pattern                                                                                                               | Before                                                                                                          | After                               |
| --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- | ----------------------------------- |
| A `load` function returns its data and never writes to state a module holds, which the server shares between requests | `cart.items = (await res.json()).items` in the `load` of `+layout.js`, `cart` imported from a module of the app | `return { cart: await res.json() }` |

## Errors

| Pattern                                                                                                 | Before                                         | After                                                                       |
| ------------------------------------------------------------------------------------------------------- | ---------------------------------------------- | --------------------------------------------------------------------------- |
| `error()` and `redirect()` from `@sveltejs/kit` throw by themselves (SvelteKit 2)                       | `throw error(404, 'Not found')`                | `error(404, 'Not found')`                                                   |
| `redirect()` is never called inside a `try` block, whose `catch` would take it                          | `try { redirect(303, '/') } catch (e) { ... }` | the `try` around only the call that can fail; `redirect(303, '/')` after it |
| An action whose input fails validation returns `fail()` with the fields to show again, never a password | `return { error: 'name too short' }`           | `return fail(422, { name, tooShort: true })`                                |

## Names

| Pattern                                                                                                                                                                                                                            | Before                                                | After                                |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- | ------------------------------------ |
| A `load` in `+page.js` can run on the server and in the browser, so it uses only what works in both; one that reads a database, a file or a private variable, or makes a request only the server can make, is in `+page.server.js` | `import { getPost } from '../../db.js'` in `+page.js` | the same import in `+page.server.js` |

## Comments

| Pattern                                                                                                                                                                                                                                           | Before                                 | After                                             |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------- | ------------------------------------------------- |
| A component whose callers must know something its props do not show, as a context a parent sets first, says so in an HTML comment that starts with `@component`, which editors that use Svelte's language server show where the component is used | `<!-- Needs setCart() in a parent -->` | `<!-- @component Needs setCart() in a parent -->` |

## Output

| Pattern                                                                                                                                                                                                                                                                                                                                                                                | Before                                                                                                              | After                                                                                                                                                     |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Listeners on `window` or `document` are declared on `<svelte:window>` or `<svelte:document>`, which removes them with the component and needs no check for `window` in server rendering, not added in `onMount`; the event syntax is the major's, on its page                                                                                                                          | `onMount` calling `window.addEventListener('keydown', h)`                                                           | a `keydown` listener on `<svelte:window>`, in the event syntax of the [Svelte 5](svelte/svelte-5.md#output) or [Svelte 4](svelte/svelte-4.md#output) page |
| An `{#each}` block's key is stable and unique to its item, as an id, never the item's index                                                                                                                                                                                                                                                                                            | `{#each rows as row, i (i)}`                                                                                        | `{#each rows as row (row.sku)}`                                                                                                                           |
| A view setting a user expects to keep in a shared or reopened link, as a grid or list layout, is a search parameter of the URL, which a `load` reads from its `url`, so the value follows the URL                                                                                                                                                                                      | `let view = 'list'`                                                                                                 | `return { view: url.searchParams.get('view') ?? 'list' }` in the `load` of `+page.js`                                                                     |
| On SvelteKit 2.12 through 2.x, a component in runes mode reads `page`, `navigating` and `updated` from `$app/state` in its markup or a `$derived`, which follow navigation, never in a `$:` statement, which does not; `$app/stores`, which SvelteKit 2.12 deprecates, stays only in a component without runes, and the [SvelteKit 3](svelte/kit-3.md#version) page covers its removal | `$page.route.id === '/cart'`, `page` from `$app/stores`, in a component in runes mode on SvelteKit 2.12 through 2.x | `const onCart = $derived(page.route.id === '/cart')`, `page` from `$app/state`                                                                            |
| A form posts to an action in `+page.server.js`, which runs without JavaScript; `use:enhance` from `$app/forms` is an optional enhancement that saves the page a full reload                                                                                                                                                                                                            | `onsubmit` that calls `preventDefault()` and posts with `fetch` to a `+server.js`                                   | `<form method="POST">`, the action in `+page.server.js`, `use:enhance` added where wanted                                                                 |

## Tests

The project's own page names the test runner and sets it up.

| Pattern                                                  | Before                                    | After                                                |
| -------------------------------------------------------- | ----------------------------------------- | ---------------------------------------------------- |
| Logic is tested apart from its component where it can be | a component mounted to test a computation | the computation in a module of its own, tested alone |

## Checks

`koryph fmt` has no built-in Svelte formatter, so each tool is a `[[tool]]` entry to copy into
`koryph.toml`, run from the dev shell by its bare name. Installing the packages puts their commands
in `node_modules/.bin`, which is not on `PATH` by itself, so the project's dev shell puts it there.
Each check exits nonzero on a finding, ESLint's on a warning too through `--max-warnings 0`.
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
   [FAQ](https://svelte.dev/docs/svelte/faq) and
   [testing](https://svelte.dev/docs/svelte/testing) pages.
2. [SvelteKit's documentation for models](https://svelte.dev/docs/kit/llms.txt): its
   [loading data](https://svelte.dev/docs/kit/load),
   [form actions](https://svelte.dev/docs/kit/form-actions),
   [state management](https://svelte.dev/docs/kit/state-management) and
   [`$app/state`](https://svelte.dev/docs/kit/$app-state) pages, and the
   [SvelteKit 2 migration](https://svelte.dev/docs/kit/migrating-to-sveltekit-2) guide.

Each version page cites its own sources for its major.

Svelte publishes an official skill,
[svelte-core-bestpractices](https://github.com/sveltejs/ai-tools/tree/main/tools/skills/svelte-core-bestpractices),
which a project may fetch from a source it authorises and then name under a plan's `skills:`;
koryph neither ships nor runs it.
