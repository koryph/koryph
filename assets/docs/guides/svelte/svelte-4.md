---
description: What holds only for Svelte 4, in its stores in context, reactive declarations and event directives.
versions: [svelte 4]
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Svelte 4

This page holds what differs for Svelte 4.

## Version

Written for Svelte 4.2. Among the SvelteKit majors these pages cover, a project on Svelte 4 is on
SvelteKit 2: SvelteKit 2 needs Svelte 4 or later and SvelteKit 3 needs Svelte 5.57.1 or later.

## Packages

| Pattern                                                                                                                                                                                                                                                                                                                  | Before                                                                                                                          | After                                                                                                                                                                                   |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Per-request state that the server renders and that components deeper in the tree share, beyond what props pass down, reaches them through `setContext`, holding a store where the value must stay reactive, since context alone is not, never through a store a module exports, which the server shares between requests | `export const cart = writable()` in `cart.js`, set by `$: cart.set(data.cart)` in `+layout.svelte` and imported by its children | in `+layout.svelte`, `const cart = writable(data.cart); $: cart.set(data.cart); setContext('cart', cart);`; in a child, `const cart = getContext('cart')`, read as `$cart.items.length` |
| In a component without runes, as every Svelte 4 component is, a value computed from a prop is a `$:` declaration, which runs again when the prop changes, not a `const`, which is computed once: on a navigation to another URL of the same route, SvelteKit keeps the page's component and updates only its `data`      | `const label = data.user.name.toUpperCase()`                                                                                    | `$: label = data.user.name.toUpperCase()`                                                                                                                                               |

## Output

An event listener is an `on:` directive, as `<svelte:window on:keydown={h} />`.

## Sources

1. [Svelte 4's documentation](https://v4.svelte.dev/docs/introduction): its
   [`svelte` module](https://v4.svelte.dev/docs/svelte),
   [components](https://v4.svelte.dev/docs/svelte-components),
   [element directives](https://v4.svelte.dev/docs/element-directives) and
   [special elements](https://v4.svelte.dev/docs/special-elements) pages.
2. SvelteKit 2.0's documentation: its
   [state management](https://github.com/sveltejs/kit/blob/%40sveltejs/kit%402.0.0/documentation/docs/20-core-concepts/50-state-management.md)
   page; and the [SvelteKit 2 migration](https://svelte.dev/docs/kit/migrating-to-sveltekit-2)
   and [SvelteKit 3 migration](https://svelte.dev/docs/kit/migrating-to-sveltekit-3) guides, for
   the Svelte each requires.
