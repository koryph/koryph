---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - assets/docs/guides/svelte.md
  - assets/docs/guides/svelte/svelte-5.md
skills: []
verify:
  - make lint
  - |-
    o=$(go test -count=1 -v -run '^(TestGuides|TestVersionPages|TestBudget)$' ./internal/plan ./internal/cli 2>&1) || { printf '%s\n' "$o"; exit 1; }
    printf '%s\n' "$o"
    for t in TestGuides/docs/guides/svelte.md TestVersionPages/docs/guides/svelte/svelte-5.md TestBudget
    do printf '%s\n' "$o" | grep -F -e "--- PASS: $t (" >/dev/null || { echo "not passed: $t"; exit 1; }; done
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0219: the Svelte 5 page follows Svelte 5.63

The release audit (F23) found the Svelte 5 page behind: it states Svelte 5.61 and the Vite plugin 7.3. This plan
edits it and one row of `svelte.md`. UC7 has a plan edit one file; this one departs from it because the shared row and
the version page must not contradict each other.

## What the sources say

Read on 2026-12-22:

| Release                                                                                                                   | Date       | What bears on the page                                                                                      |
| ------------------------------------------------------------------------------------------------------------------------- | ---------- | ----------------------------------------------------------------------------------------------------------- |
| [Svelte 5.62.0](https://github.com/sveltejs/svelte/releases/tag/svelte%405.62.0)                                          | 2026-12-19 | deprecates `use:` and legacy mode; the compiler warns of deprecated syntax in a component without runes too |
| [Svelte 5.63.0](https://github.com/sveltejs/svelte/releases/tag/svelte%405.63.0)                                          | 2026-12-20 | adds `$state.deep` and `$derived.deep`                                                                      |
| [Vite plugin 7.4.0](https://github.com/sveltejs/vite-plugin-svelte/releases/tag/%40sveltejs%2Fvite-plugin-svelte%407.4.0) | 2026-12-21 | adds a `compiler` option, which replaces `svelte/compiler` with another module                              |

The audit ties the plugin's `compiler` option to the two runes. It has nothing to do with them, needs no idiom, and the
page does not mention it.

The audit missed `use:`. The guide recommends `use:enhance` and runs `svelte-check --fail-on-warnings`, so from Svelte
5.62 its advice fails its own check. SvelteKit's
[form actions](https://svelte.dev/docs/kit/form-actions) page still shows `use:enhance`;
[a proposal](https://github.com/sveltejs/kit/pull/18090) to let `enhance` be an attachment itself is not merged. Until
it is released, Svelte's `fromAction` is the way, and the callback needs a function around it, as
[a reply in the issue](https://github.com/sveltejs/kit/issues/18086) shows.

## Steps

1. `svelte-5.md`, Version: Svelte 5.63 and the plugin 7.4; svelte-check's reports of deprecated syntax are no longer
   said to be for runes mode only.
2. `svelte-5.md`, Packages: a row for `$state.deep` where a function returns a reactive object, and one for
   `$derived.deep` for a draft that is meant to reset when its source changes. Both are tagged Svelte 5.63 (F7).
3. `svelte.md`, Output: `use:enhance` is scoped to Svelte before 5.62. `svelte-5.md`, Output: a row for the function
   around the submit callback, the one part the compiler's warning does not say of `enhance` (F6).
4. `svelte-5.md`, Sources: the four pages of Svelte's documentation the changes rest on (F8).

The first verify line and the reviewer's reading serve AC5 and AC31; the second serves AC4, AC42 and AC20 to AC24, and
prints the budget report.

## Expected size

No product line; two documentation pages.

## Risks

- When SvelteKit releases an `enhance` that is an attachment, the submit callback's row is out of date; the next release audit
  reads it again.
- None of the three new rows was run. They rest on Svelte's documentation, the compiler's source at 5.63.0 and, for the
  submit callback, the reply in the issue; that svelte-check fails on `use:enhance` is read there too, not measured.
