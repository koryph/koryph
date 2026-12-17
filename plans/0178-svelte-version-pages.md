---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - assets/docs/guides/svelte.md
  - assets/docs/guides/svelte/svelte-4.md
  - assets/docs/guides/svelte/svelte-5.md
  - assets/docs/guides/svelte/kit-2.md
  - assets/docs/guides/svelte/kit-3.md
  - specs/language-guides.md
verify:
  - make lint
  - out=$(go test -count=1 -v -run '^(TestGuides|TestVersionPages)$' ./internal/plan 2>&1) || { printf '%s\n' "$out"; exit 1; }; for t in TestGuides/docs/guides/svelte.md TestVersionPages/docs/guides/svelte/svelte-4.md TestVersionPages/docs/guides/svelte/svelte-5.md TestVersionPages/docs/guides/svelte/kit-2.md TestVersionPages/docs/guides/svelte/kit-3.md; do printf '%s\n' "$out" | grep -F -- '--- PASS' | grep -qF -- " $t (" || { printf '%s\n' "$out"; exit 1; }; done
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0178: the Svelte version pages

The Svelte guide holds rows that are true for one major only: runes, `createContext`,
`$effect`, callback props and `flushSync()` need Svelte 5, and `invalidateAll()`'s deprecation is
SvelteKit 3's. A project on Svelte 4 or SvelteKit 2 is told to write what its version does not
have. This plan is row 8 of the language guides'
[order of building](../specs/language-guides.md#order-of-building): it gives the `svelte` guide
the `versions:` sources `svelte` and `kit`, read from `package.json`, writes a page for each of
Svelte 4 and 5 and SvelteKit 2 and 3, and moves each row that holds for one major off the guide's
page onto that major's (F11, F25; AC48). A difference within a major stays on the guide's page,
tagged with the version that needs it (F7, F25). It ticks AC48, which only this row builds, and
touches no code, no setting and no other page.

**Precondition for approval**: row 7, plan 0179 (version pages: loading and doctor), is merged,
so that `docs/guides/<guide>/*.md` is embedded as version pages, found apart from guides and
tested by their own schema (F4, F5, F25; AC42), and the pages below load for a plan's files
(F26). The pages follow 0179's contract: a version page's summary key is `description:`, beside
`versions:` and never `covers:`, under `docs/guides/svelte/`, named `<source>-<major>.md`; and
0179's `TestVersionPages` checks each page in a subtest named
`TestVersionPages/docs/guides/svelte/<file>.md`, which verify line 2 requires, literally, for all
four, so the line fails if any version page is not found. 0179 is not merged when this draft is
written (main at `8bce85a`); every verify line and review check is rerun on the `main` that holds
it before approval.

```mermaid
flowchart LR
  G["svelte.md: rows true for every major,<br/>minor-version patterns tagged;<br/>versions: svelte, kit in package.json"] --> S4["svelte/svelte-4.md<br/>versions: [svelte 4]"]
  G --> S5["svelte/svelte-5.md<br/>versions: [svelte 5]"]
  G --> K2["svelte/kit-2.md<br/>versions: [kit 2]"]
  G --> K3["svelte/kit-3.md<br/>versions: [kit 3]"]
  D["Svelte 4 and 5, SvelteKit 2 and 3 docs<br/>and migration guides, read"] --> S4 & S5 & K2 & K3
  M["measured: svelte-check, eslint-plugin-svelte,<br/>prettier-plugin-svelte at each major"] --> S4 & S5 & K2 & K3
  R7["row 7, 0179: loading, TestVersionPages (AC42)"] -.->|merged first| G
```

## What each page holds

SvelteKit 3 is stable: npm's `latest` for `@sveltejs/kit` is 3.5.3 (3.0.0 published on
2026-10-01) and its `version-2` tag is 2.70.4; Svelte's `latest` is 5.61.1, its last 4.x 4.2.20,
and no Svelte 6 is published. So the current and previous majors are Svelte 5 and 4 and SvelteKit
3 and 2, the four pages F11 names. Among those SvelteKit majors, Svelte 4 pairs only with
SvelteKit 2: SvelteKit 2 needs Svelte 4 or later and SvelteKit 3 needs Svelte 5.57.1 (their
migration guides). Runes mode, not the major alone, decides some syntax: a Svelte 5 component
without runes is in legacy mode and keeps `$:` and `on:`, so those rows say "in runes mode" or
"without runes".

| Page                 | Rows (part: pattern)                                                                                                                                                                                                                                                                          | From                                                                                                                                                                |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `svelte.md`          | Packages: a `load` returns its data and never writes module state                                                                                                                                                                                                                             | the version-neutral half of the old first row                                                                                                                       |
|                      | Errors: `error()` and `redirect()` without `throw`; no `redirect()` in `try`; `fail()` with the fields                                                                                                                                                                                        | unchanged                                                                                                                                                           |
|                      | Names: universal `load` against `+page.server.js`                                                                                                                                                                                                                                             | unchanged                                                                                                                                                           |
|                      | Comments: `@component`                                                                                                                                                                                                                                                                        | scoped to editors that use Svelte's language server, the FAQ cited                                                                                                  |
|                      | Output: listeners declared on `<svelte:window>` or `<svelte:document>`, the syntax on the major's page; a stable `{#each}` key; a shareable view in the URL, read by a `load` from `url`; in runes mode, `page` from `$app/state` (SvelteKit 2.12) read in markup or `$derived`; form actions | the listener and URL rules kept, version-neutral; the 2.12 switch a tagged pattern; two unchanged                                                                   |
|                      | Tests: logic tested apart from its component                                                                                                                                                                                                                                                  | its After made "a module of its own"                                                                                                                                |
| `svelte/svelte-5.md` | Packages: `createContext` for state shared down the tree beyond props; a class with `$state` fields, not a store; `$state` only for what changes                                                                                                                                              | the old first row's other half, scoped; the class row with a new example; one moved unchanged                                                                       |
|                      | Names: rune modules named `.svelte.js` or `.svelte.ts`                                                                                                                                                                                                                                        | moved unchanged                                                                                                                                                     |
|                      | Output: listeners as attributes in runes mode (a sentence); callback props; the handler, not `$effect`; `on` from `svelte/events` for a touch listener that calls `preventDefault()`; no `browser` in `$effect`                                                                               | the listener syntax and the touch exception from the old listener row; three moved unchanged                                                                        |
|                      | Tests: `.svelte.test.js` names; `$effect.root` where no parent effect runs, cleanup in `finally`; `flushSync()`                                                                                                                                                                               | moved; the `$effect.root` row scoped                                                                                                                                |
| `svelte/svelte-4.md` | Packages: `setContext` for state shared down the tree beyond props, a store where it must stay reactive; in a component without runes, `$:` for a value computed from a prop                                                                                                                  | new, Svelte 4's and SvelteKit 2.0's docs                                                                                                                            |
|                      | Output: listeners as `on:` directives (a sentence)                                                                                                                                                                                                                                            | the Svelte 4 syntax for the guide's listener row                                                                                                                    |
| `svelte/kit-2.md`    | Names: a module is server-only when its name has the `.server.` infix or it lies in `src/lib/server/`; a `server` directory elsewhere is ordinary in SvelteKit 2                                                                                                                              | new, SvelteKit 2's server-only modules page and SvelteKit 3's note on it                                                                                            |
| `svelte/kit-3.md`    | Errors: `redirect()` to another site with `{ external: true }`; Output: `refreshAll()`, which also refreshes active remote functions, not `invalidateAll()`; `goto` with `shallow: true`, not `pushState`; `Response.json()` or `new Response(text)` where the deprecated helpers were        | `refreshAll()` moved and rescoped; three new; the Version sentence on what svelte-check reports moved here from the guide, with the `$env` modules added (measured) |

Against `8bce85a`'s page (review check C7), 15 rows leave or change on the guide's page, and 7
of them land unchanged on `svelte-5.md`; the others are reworded as the table says. Every example
that is new or rewritten is koryph's own: no variable, expression or scenario of a source's
example is reused (the label, the theme, the cart route check, the touch listener, the filter
drawer and the `server` directory are this plan's).

## Steps

1. **Read the sources** (UC7 precondition, F11's "read first"). Done for this draft; the
   implementer rereads each page a row cites:

   - Svelte 5: Svelte's documentation for models: best practices, context, stores, `.svelte.js`
     files, basic markup (`ontouchstart` and `ontouchmove` handlers are passive; use `on` to
     prevent their default), `svelte/events`, runtime errors (`effect_orphan`: an effect needs a
     running parent effect), testing, the FAQ (component comments, in editors that use the
     Svelte language server), and the Svelte 5 migration guide; SvelteKit's state management.
   - Svelte 4: <https://v4.svelte.dev/docs>: the `svelte` module (`setContext`: context is not
     reactive by itself, a store in context is), components (`$:` reruns when what it reads
     changes), element directives (`on:`) and special elements (`<svelte:window>` and
     `<svelte:document>`).
   - SvelteKit 2: its documentation at the kit repository's tag `@sveltejs/kit@2.0.0` (state
     management: no side effects in `load`, stores with context, components reused across
     navigation) and at the `version-2` branch (server-only modules: the `.server.` infix and
     `$lib/server`); the SvelteKit 2 migration guide (`throw` dropped; requires Svelte 4; 2.12
     deprecates `$app/stores`).
   - SvelteKit 3: SvelteKit's documentation for models, now SvelteKit 3's: the SvelteKit 3
     migration guide (minimum Svelte 5.57.1; `$lib`, `$app/environment`, `$app/stores`, `$env`;
     `invalidateAll`, `pushState` and `replaceState` deprecated; `json` and `text` deprecated;
     external redirects need `external`), `$app/navigation` (`refreshAll` reruns active `load`
     functions and refreshes active remote functions), `$app/state` (changes to `page` reach only
     runes; a legacy `$:` read never updates), shallow routing, server-only modules (its note that
     SvelteKit 2 recognised `server` directories only in `src/lib`), and state management (URL
     search parameters read in `load` from `url`).
     A row no source states is dropped, never kept on a note's word.

2. **Measure which befores the tools report** (F6, AC5). Done and recorded in [Trial](#trial):
   each new or rewritten row's Before and After was run through svelte-check, ESLint with
   eslint-plugin-svelte's `recommended` and Prettier with prettier-plugin-svelte, at Svelte 4 with
   SvelteKit 2, Svelte 5 with SvelteKit 2, and Svelte 5 with SvelteKit 3. A row whose before a
   tool reports is left to the tool: this dropped a `$env` row, now part of `kit-3.md`'s Version
   sentence. The rows moved unchanged keep 0141's measures. The implementer reruns the probes
   only if a tool's or a framework's version moves before the build, and drops a row from the page
   and from [Trial pages](#trial-pages) alike.

3. **`assets/docs/guides/svelte.md`** (F5, F7, F25). Front matter gains, after `description:`,
   the `versions:` block of F25 as the spec gives it (review check C2); `description:` says
   "Svelte components" for "Svelte 5 components". The Version part names the four majors and links
   each page; the rows change as [What each page holds](#what-each-page-holds) says; the Tests
   part's opening keeps only its first clause; Sources keeps the pages its rows rest on, adds the
   FAQ, `$app/state` and the SvelteKit 2 migration guide, and says each version page cites its
   own. Authority, Checks, For reviewers and the skill's paragraph are unchanged. The page is the
   trial's byte for byte (review check C1).

4. **The four version pages** under `assets/docs/guides/svelte/` (F10, F25). Each: front matter
   of a one-line `description:` and `versions: [<source> <major>]`, no `covers:`; the Apache-2.0
   header; `# Svelte 4` (or 5, or `# SvelteKit 2`, 3); one sentence naming its major; a Version
   part with the release it was written for; then only the guide's parts where something differs,
   in the guide's order and names; then its Sources. Nothing on a version page repeats the guide
   (F10). Each page is the trial's byte for byte.

5. **`specs/language-guides.md`**: AC48 ticked, nothing else (review check C11).

## Expected size

0 added product lines; `size: 1` because approve takes a positive number (the spec's order of
building). Docs: the guide's page goes from 145 to 139 lines; the version pages are 41
(`svelte-4.md`), 68 (`svelte-5.md`), 31 (`kit-2.md`) and 41 (`kit-3.md`), 181 lines. Pattern
rows: 12 on the guide's page, then 2, 11, 1 and 4 on the version pages, 30 in all against 21
before.

## Trial

This draft, 2026-12-17, after plan review round 1. Every line ran in a scratch clone of `main` at
`8bce85a`, under `mktemp -d` in the session's scratchpad, with the five pages below and AC48
ticked, each run with `sh` from the clone's top; the Go and `make` lines in `nix develop`, with
the clone's `.koryph/koryph.mk` copied from `assets/koryph.mk`, since `.koryph/` is not tracked.
0179 is not merged, so the clone has no `TestVersionPages`.

**Verify lines** (the owner's rule of 2026-12-17: `make lint`, named tests, the suite). All three
parse as plain YAML strings (Ruby's Psych), each equal to its source line, and pass `sh -n`.

| Line | With the pages                                             | Without them (`main`)            |
| ---- | ---------------------------------------------------------- | -------------------------------- |
| 1    | 0, `koryph lint`                                           | not run: the line names no page  |
| 2    | see below                                                  | 1: no `TestVersionPages` subtest |
| 3    | 0, `go test -timeout 30m ./...`, `internal/engine` in 398s | not run: the line names no page  |

- Line 2 on the clone: `go test` exits 0, `TestGuides/docs/guides/svelte.md` passes, and the line
  exits 1 because `TestVersionPages` does not exist before 0179, as it should.
- Line 2's matching, against a stand-in `go` that prints recorded `go test -v` output and exits
  with a chosen status: with `TestGuides/docs/guides/svelte.md` and the four
  `TestVersionPages/docs/guides/svelte/*.md` subtests passing it exits 0; with any one of the five
  missing, 1 each; with `kit-3Xmd` in place of `kit-3.md`, 1 (each name is matched as a fixed
  string, so `.` is no wildcard); with `go` exiting 1 and a `--- FAIL` line, 1, and the output is
  printed.

**Review checks.** Eleven finer checks, for the implementer and the reviewer to run; none is a
verify line. C1 pins the pages' Git blobs, C2 the guide's `versions:` and description, C3 its
parts and its links to the four pages, C4 each version page's front matter, opening sentence and
licence header, C5 their parts, C6 the tables' rows (12, 2, 11, 1, 4), C7 the rows that leave the
guide's page against `8bce85a` (15, 7 of them unchanged on `svelte-5.md`) and no runes-only API in
the guide's rows, C8 no test runner in a Tests part, C9 the source URLs and no `adapt` or `CC BY`,
C10 the site build with a page per version page, C11 AC48 ticked.

```text
C1: test "$(git hash-object assets/docs/guides/svelte.md assets/docs/guides/svelte/svelte-4.md assets/docs/guides/svelte/svelte-5.md assets/docs/guides/svelte/kit-2.md assets/docs/guides/svelte/kit-3.md | tr '\n' ' ')" = '2e5159e2111157d546c78e3354a56dda5c37997e d3974e89c6672e91b6e2dd83632d5347be641a51 d3865450a3c88cc99ea91cc2dc9145b5debee4eb 1efb6e5137aec7319cc4a416655572398ec8a787 0e83385ec615bb468eb1cc857084b37fde798248 '
C2: test "$(sed -n 4,11p assets/docs/guides/svelte.md | tr ':' '#' | tr '\n' /)" = 'versions#/  - name# svelte/    file# package.json/    fields# [dependencies.svelte, devDependencies.svelte, peerDependencies.svelte]/  - name# kit/    file# package.json/    fields# [dependencies.@sveltejs/kit, devDependencies.@sveltejs/kit, peerDependencies.@sveltejs/kit]/---/' && sed -n 3p assets/docs/guides/svelte.md | grep -q '^description[:] How to write Svelte components and '
C3: test "$(grep '^## ' assets/docs/guides/svelte.md | tr '\n' /)" = '## Authority/## Version/## Packages/## Errors/## Names/## Comments/## Output/## Tests/## Checks/## For reviewers/## Sources/' && grep -qF '[Svelte 4](svelte/svelte-4.md), [Svelte 5](svelte/svelte-5.md),' assets/docs/guides/svelte.md && grep -qF '[SvelteKit 2](svelte/kit-2.md) and [SvelteKit 3](svelte/kit-3.md).' assets/docs/guides/svelte.md
C4: for f in svelte-4 svelte-5 kit-2 kit-3; do p=assets/docs/guides/svelte/$f.md; test "$(sed -n 1p $p)$(sed -n 4p $p)" = ------ && sed -n 2p $p | grep -Eq '^description[:] What holds only for [^,]+, in .+\.$' && sed -n 3p $p | grep -Eqx "versions[:] \[$(printf %s $f | tr - ' ')\]" && ! grep -q '^covers' $p && grep -qx "This page holds what differs for $(sed -n 's/^# //p' $p)." $p && grep -q '^<!-- SPDX-License-Identifier[:] Apache-2.0 -->$' $p || exit 1; done
C5: test "$(for f in svelte-4 svelte-5 kit-2 kit-3; do grep '^#' assets/docs/guides/svelte/$f.md | tr '\n' /; done)" = '# Svelte 4/## Version/## Packages/## Output/## Sources/# Svelte 5/## Version/## Packages/## Names/## Output/## Tests/## Sources/# SvelteKit 2/## Version/## Names/## Sources/# SvelteKit 3/## Version/## Errors/## Output/## Sources/'
C6: test "$(awk -F'|' 'FNR==1{s=""} /^## /{s=$0; next} s ~ /^## (Packages|Errors|Names|Comments|Output|Tests)$/ && /^\|/ && !/^\| *-/ && !/^\| Pattern /{n[FILENAME]++; if (NF != 5) bad=1; for (i=2; i<=4; i++) if ($i ~ /^ *$/) bad=1} END{if (bad) exit 1; for (f in n) print f, n[f]}' assets/docs/guides/svelte.md assets/docs/guides/svelte/*.md | sort | tr '\n' /)" = 'assets/docs/guides/svelte.md 12/assets/docs/guides/svelte/kit-2.md 1/assets/docs/guides/svelte/kit-3.md 4/assets/docs/guides/svelte/svelte-4.md 2/assets/docs/guides/svelte/svelte-5.md 11/'
C7: git show 8bce85a:assets/docs/guides/svelte.md | grep '^| [^-P]' | sed 's/  */ /g' | { m=0; f5=0; while IFS= read -r r; do sed 's/  */ /g' assets/docs/guides/svelte.md | grep -qxF -- "$r" && continue; m=$((m+1)); sed 's/  */ /g' assets/docs/guides/svelte/svelte-5.md | grep -qxF -- "$r" && f5=$((f5+1)); done; test "$m $f5" = '15 7'; } && ! grep -E '^\|' assets/docs/guides/svelte.md | grep -qE 'runes are|\$state|\$effect|\$props|createContext|createEventDispatcher|flushSync|refreshAll|invalidateAll|onkeydown|on[:]keydown'
C8: for p in assets/docs/guides/svelte.md assets/docs/guides/svelte/svelte-5.md; do t=$(sed -n '/^## Tests$/,/^## [CS]/p' $p) && printf '%s\n' "$t" | grep -qF "project's own page" && ! printf '%s\n' "$t" | grep -qiE 'vitest|jest|playwright|mocha|jasmine|uvu|testing-library|node[:]test|chai|expect\(' || exit 1; done
C9: test "$(for p in assets/docs/guides/svelte.md assets/docs/guides/svelte/svelte-4.md assets/docs/guides/svelte/svelte-5.md assets/docs/guides/svelte/kit-2.md assets/docs/guides/svelte/kit-3.md; do sed -n '/^## Sources/,$p' $p | grep -oE '\(https[:]//[^)]*\)' | tr -d '()' | tr '\n' ' '; done)" = 'https://svelte.dev/docs/svelte/llms.txt https://svelte.dev/docs/svelte/best-practices https://svelte.dev/docs/svelte/faq https://svelte.dev/docs/svelte/testing https://svelte.dev/docs/kit/llms.txt https://svelte.dev/docs/kit/load https://svelte.dev/docs/kit/form-actions https://svelte.dev/docs/kit/state-management https://svelte.dev/docs/kit/$app-state https://svelte.dev/docs/kit/migrating-to-sveltekit-2 https://github.com/sveltejs/ai-tools/tree/main/tools/skills/svelte-core-bestpractices https://v4.svelte.dev/docs/introduction https://v4.svelte.dev/docs/svelte https://v4.svelte.dev/docs/svelte-components https://v4.svelte.dev/docs/element-directives https://v4.svelte.dev/docs/special-elements https://github.com/sveltejs/kit/blob/%40sveltejs/kit%402.0.0/documentation/docs/20-core-concepts/50-state-management.md https://svelte.dev/docs/kit/migrating-to-sveltekit-2 https://svelte.dev/docs/kit/migrating-to-sveltekit-3 https://svelte.dev/docs/svelte/llms.txt https://svelte.dev/docs/svelte/best-practices https://svelte.dev/docs/svelte/context https://svelte.dev/docs/svelte/stores https://svelte.dev/docs/svelte/svelte-js-files https://svelte.dev/docs/svelte/basic-markup https://svelte.dev/docs/svelte/svelte-events https://svelte.dev/docs/svelte/runtime-errors https://svelte.dev/docs/svelte/testing https://svelte.dev/docs/svelte/v5-migration-guide https://svelte.dev/docs/kit/llms.txt https://svelte.dev/docs/kit/state-management https://github.com/sveltejs/kit/blob/version-2/documentation/docs/30-advanced/50-server-only-modules.md https://svelte.dev/docs/kit/llms.txt https://svelte.dev/docs/kit/server-only-modules https://svelte.dev/docs/kit/llms.txt https://svelte.dev/docs/kit/$app-navigation https://svelte.dev/docs/kit/shallow-routing https://svelte.dev/docs/kit/migrating-to-sveltekit-3 ' && ! grep -qE '[Aa]dapt|CC BY' assets/docs/guides/svelte.md assets/docs/guides/svelte/*.md
C10: make site-build && for f in svelte svelte/svelte-4 svelte/svelte-5 svelte/kit-2 svelte/kit-3; do test -f site/dist/workflow/guides/$f/index.html || exit 1; done
C11: grep -q '^- \[x\] AC48[:] ' specs/language-guides.md
```

Each passes `sh -n`. With the pages, C1 to C9 and C11 exit 0, and C10 exits 0, 41 pages built; with `main`'s
page and no version pages, C1 to C9 and C11 exit 1. Mutations, each exit 1 and each undone after:
C1 with `kit-3.md`'s "filter drawer" made "filter panel"; C5 with `kit-2.md`'s `## Names`
renamed; C6 with a Before cell of `svelte-4.md` emptied; C7 with the guide's listener row given
`<svelte:window onkeydown={h} />` as its After; C9 with the FAQ link changed. After the second round's
fixes, C1 also fails with `kit-2.md`'s `.server.` infix made `.server`. Those fixes changed
prose cells only, the guide's 2.12 row and `kit-2.md`'s row; every Before and After snippet is
unchanged, so the probes below stand.

**Tools**, at exact versions, installed with `npm install --ignore-scripts` into three fixtures in
the scratchpad: Svelte 4.2.20 with SvelteKit 2.70.4, Svelte's Vite plugin 3.1.2, Vite 5.4.21,
TypeScript 5.9.3 and prettier-plugin-svelte 3.5.2 (4.x needs Svelte 5); Svelte 5.61.1 with
SvelteKit 2.70.4, Vite plugin 6.2.4, Vite 7.3.8, TypeScript 5.9.3; Svelte 5.61.1 with SvelteKit
3.5.3, Vite plugin 7.3.1, Vite 8.3.8, TypeScript 6.0.3. All three: svelte-check 4.8.0, ESLint
10.17.0 with `@eslint/js` 10.0.1, eslint-plugin-svelte 3.24.1 and `globals` 17.14.0, Prettier
3.10.3 with prettier-plugin-svelte; Node 26.15.0. Each fixture is a SvelteKit app in JavaScript
with `checkJs` and `strict`, `eslint.config.js` of `js.configs.recommended`,
`svelte.configs.recommended` and browser and node globals, and `prettier.config.js` loading
prettier-plugin-svelte; each is clean (0, 0, 0) before the probes. A sanity probe, an import of a
name `$app/stores` does not export, exits 1 in svelte-check.

**Probes**, one per new or rewritten row's Before and After, each formatted by Prettier first and
placed in the clean fixture alone; ESLint and Prettier take the probe's paths where the
`*.svelte*` glob does (`-` where it takes none). Exits are svelte-check, ESLint, Prettier:

| Fixture         | Probe                                                                                                | Exits   | Diagnostics                                                   |
| --------------- | ---------------------------------------------------------------------------------------------------- | ------- | ------------------------------------------------------------- |
| Svelte 4, Kit 2 | guide: `cart.items = ...` in `+layout.js`'s `load`, `cart` from `cart.js`                            | 0, -, - |                                                               |
| Svelte 4, Kit 2 | guide: `return { view: url.searchParams.get('view') ?? 'list' }` in `+page.js`                       | 0, -, - |                                                               |
| Svelte 4, Kit 2 | before: `export const cart = writable()`, `$: cart.set(data.cart)` in the layout, `$cart` in a child | 0, 0, 0 |                                                               |
| Svelte 4, Kit 2 | after: `writable(data.cart)`, `$: cart.set`, `setContext`; `getContext` and `$cart` in a child       | 0, 0, 0 |                                                               |
| Svelte 4, Kit 2 | before: `const label = data.user.name.toUpperCase()`                                                 | 0, 0, 0 |                                                               |
| Svelte 4, Kit 2 | after: `$: label = data.user.name.toUpperCase()`                                                     | 0, 0, 0 |                                                               |
| Svelte 4, Kit 2 | before: `onMount` adding a `keydown` listener to `window`                                            | 0, 0, 0 |                                                               |
| Svelte 4, Kit 2 | after: `<svelte:window on:keydown={h} />`                                                            | 0, 0, 0 |                                                               |
| Svelte 4, Kit 2 | `$: onCart = $page.route.id === '/cart'`, `$app/stores`, no runes                                    | 0, 0, 0 |                                                               |
| Svelte 5, Kit 2 | guide 2.12 row, before: `$page.route.id === '/cart'` from `$app/stores` in a runes component         | 0, 0, 0 |                                                               |
| Svelte 5, Kit 2 | guide 2.12 row, after: `const onCart = $derived(page.route.id === '/cart')` from `$app/state`        | 0, 0, 0 |                                                               |
| Svelte 5, Kit 2 | kit-2 before: `src/lib/data/server/db.js` imported by a universal `+page.js`                         | 0, -, - | SvelteKit 2 does not treat it as server-only                  |
| Svelte 5, Kit 2 | guide: the URL `load`                                                                                | 0, -, - |                                                               |
| Svelte 5, Kit 3 | guide: `cart.items = ...` in `+layout.js`'s `load`, `cart` a `$state` of `cart.svelte.js`            | 0, 0, 0 |                                                               |
| Svelte 5, Kit 3 | guide: the URL `load`                                                                                | 0, -, - |                                                               |
| Svelte 5, Kit 3 | guide 2.12 row, before                                                                               | 1, 0, 0 | `Cannot find module '$app/stores'`: SvelteKit 3 removed it    |
| Svelte 5, Kit 3 | guide 2.12 row, after                                                                                | 0, 0, 0 |                                                               |
| Svelte 5, Kit 3 | svelte-5 before: module `$state` set from `data.cart` in the layout, read by a child                 | 0, 0, 0 |                                                               |
| Svelte 5, Kit 3 | svelte-5 before: `export const theme = writable('light')`                                            | 0, -, - |                                                               |
| Svelte 5, Kit 3 | svelte-5 after: `class Theme { mode = $state('light') }` in `theme.svelte.js`                        | 0, 0, 0 |                                                               |
| Svelte 5, Kit 3 | svelte-5 before: `<svelte:window ontouchmove={stop} />`, `stop` calling `preventDefault()`           | 0, 0, 0 |                                                               |
| Svelte 5, Kit 3 | svelte-5 after: `$effect(() => on(window, 'touchmove', stop, { passive: false }))`                   | 0, 0, 0 |                                                               |
| Svelte 5, Kit 3 | kit-3 before: `redirect(307, 'https://example.com')`                                                 | 0, -, - |                                                               |
| Svelte 5, Kit 3 | kit-3 after: the same with `{ external: true }`                                                      | 0, -, - |                                                               |
| Svelte 5, Kit 3 | kit-3 before: `pushState(resolve('/shop'), { drawer: true })`, `App.PageState` declared              | 0, 0, 0 |                                                               |
| Svelte 5, Kit 3 | kit-3 after: `goto(resolve('/shop'), { shallow: true, state: { drawer: true } })`                    | 0, 0, 0 |                                                               |
| Svelte 5, Kit 3 | kit-3 before: `return json({ ok: true })` in `+server.js`                                            | 0, -, - |                                                               |
| Svelte 5, Kit 3 | kit-3 after: `return Response.json({ ok: true })`                                                    | 0, -, - |                                                               |
| Svelte 5, Kit 3 | `invalidateAll()` (0141's probe, rerun)                                                              | 0, 0, 0 |                                                               |
| Svelte 5, Kit 3 | `$env/dynamic/private`, `$env/static/private`, `$env/dynamic/public`, `$env/static/public`           | 1, -, - | `Cannot find module`: no `$env` row; named in kit-3's Version |

First runs that failed on the fixture, not the pattern, were rerun as follows: the 2.12 probes in
a route page compared `page.route.id` with a route the fixture lacked and passed `children` to a
page (`svelte/valid-prop-names-in-kit-pages`), so they ran in `src/lib/Nav.svelte` with a
`/cart` route added; the shallow-routing probes needed an `App.PageState` and `resolve()`
(`svelte/no-navigation-without-resolve`); a `cart.svelte.ts` probe failed ESLint's parse in a
fixture without typescript-eslint's parser, so it ran as `cart.svelte.js`. SvelteKit 3.5.3's
generated types declare no `$env` module, while SvelteKit 2.70.4's `.svelte-kit/ambient.d.ts`
does. The probes and fixtures are in the scratchpad, not in the repository.

## Risks

- **0179 is not merged.** The pages follow its stated contract (`description:`, the subtest
  names); if 0179 changes either before it merges, the pages' front matter, review check C4 and
  verify line 2 change before approval.
- **The guide's 2.12 row is scoped to SvelteKit 2.12 through 2.x.** Its Before is reported by
  svelte-check on SvelteKit 3, where `$app/stores` is gone, and by no tool on SvelteKit 2
  (measured); the row and its Before name SvelteKit 2.12 through 2.x in runes mode, so AC5 holds
  where the row applies. It stays on the guide's page as F25 asks of a minor-version change, and
  the SvelteKit 3 page's Version part covers the removal.
- **No verify line runs the framework tools**, as 0141's: they are npm packages fetched from the
  registry. AC5's measure for the new rows is the trial above; review check C1 holds the pages to
  the bytes it measured.
- **SvelteKit 2's documentation is no longer on svelte.dev**, which serves SvelteKit 3's; the
  pages link the kit repository's own copies, at the tag `@sveltejs/kit@2.0.0` and the branch
  `version-2`. A branch moves; the release audit (F23) reads them again.
- **`$env` in SvelteKit 3**: the migration guide calls the modules deprecated, but 3.5.3's types
  do not declare them, so svelte-check reports them (measured). If a later 3.x declares them again,
  the audit restores a row.
- **Review check C7 reads `8bce85a`**: it compares the rows that leave the guide's page with that
  commit's page, which stays in history.

## For the owner

1. **Ticking AC48 here.** Only row 8 builds AC48, so this plan ticks it and lists the spec under
   `files:`; review check C11 holds it, as the verify lines are the three the owner's rule names.
   Recommendation: keep.
2. **The guide's Checks part** still speaks of rune modules and their tests (which files ESLint
   and Prettier take, the runes as globals in test files). It is setup, no pattern row, and is
   harmless in a Svelte 4 project, which has no such files, so AC48 does not move it.
   prettier-plugin-svelte 4 needs Svelte 5 (its peer dependency), so a Svelte 4 project uses 3.x;
   the page names no plugin version. Recommendation: leave both as they are.

## Trial pages

The five pages as the trial ran them, each passing `mdformat --wrap keep --number --check`, with
the Git blobs review check C1 gives. Each carries its own Apache-2.0 header.

### `assets/docs/guides/svelte.md`

````markdown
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
````

### `assets/docs/guides/svelte/svelte-4.md`

```markdown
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
```

### `assets/docs/guides/svelte/svelte-5.md`

```markdown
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
```

### `assets/docs/guides/svelte/kit-2.md`

```markdown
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
```

### `assets/docs/guides/svelte/kit-3.md`

```markdown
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

| Pattern                                                                                                 | Before                                 | After                                                      |
| ------------------------------------------------------------------------------------------------------- | -------------------------------------- | ---------------------------------------------------------- |
| A redirect to another site passes the `external` option, which SvelteKit 3 requires for an external URL | `redirect(307, 'https://example.com')` | `redirect(307, 'https://example.com', { external: true })` |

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
```
