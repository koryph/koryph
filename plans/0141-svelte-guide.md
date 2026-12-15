---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - assets/docs/guides/svelte.md
verify:
  - test -f assets/docs/guides/svelte.md && make lint
  - out=$(go test -count=1 -v ./...) && printf '%s\n' "$out" | grep -q '^    --- PASS[:] TestGuides/docs/guides/svelte.md '
  - test "$(git hash-object assets/docs/guides/svelte.md)" = b1fb067bb643beeba4a9c56fa74caf1570115e27
  - test "$(grep '^## ' assets/docs/guides/svelte.md | tr '\n' /)" = '## Authority/## Version/## Packages/## Errors/## Names/## Comments/## Output/## Tests/## Checks/## For reviewers/## Sources/'
  - awk -F'|' '/^## /{s=$0; next} s ~ /^## (Packages|Errors|Names|Comments|Output|Tests)$/ && /^\|/ && !/^\| *-/ && !/^\| Pattern /{n[s]++; if (NF != 5) bad=1; for (i=2; i<=4; i++) if ($i ~ /^ *$/) bad=1} END{exit bad || length(n) != 6}' assets/docs/guides/svelte.md
  - t=$(sed -n '/^## Tests$/,/^## Checks$/p' assets/docs/guides/svelte.md) && printf '%s\n' "$t" | grep -qF "The project's own page names the test runner" && ! printf '%s\n' "$t" | grep -qiE 'vitest|jest|playwright|mocha|jasmine|uvu|testing-library|node[:]test|chai|expect\('
  - test "$(sed -n '/^## Sources/,$p' assets/docs/guides/svelte.md | grep -oE '\(https[:]//[^)]*\)' | tr -d '()' | tr '\n' ' ')" = 'https://svelte.dev/docs/svelte/llms.txt https://svelte.dev/docs/svelte/best-practices https://svelte.dev/docs/svelte/context https://svelte.dev/docs/svelte/stores https://svelte.dev/docs/svelte/svelte-js-files https://svelte.dev/docs/svelte/testing https://svelte.dev/docs/svelte/v5-migration-guide https://svelte.dev/docs/kit/llms.txt https://svelte.dev/docs/kit/load https://svelte.dev/docs/kit/form-actions https://svelte.dev/docs/kit/state-management https://svelte.dev/docs/kit/$app-navigation https://svelte.dev/docs/kit/migrating-to-sveltekit-3 https://github.com/sveltejs/ai-tools/tree/main/tools/skills/svelte-core-bestpractices ' && ! grep -qE '[Aa]dapt|CC BY' assets/docs/guides/svelte.md
  - make site-build && test -f site/dist/workflow/guides/svelte/index.html
  - test "$(grep -E '^[[:space:]]*- \[.\] AC(4|5|25|26|31)[:]' specs/language-guides.md | sed 's/^[[:space:]]*//' | cut -d ':' -f1 | tr '\n' ' ')" = '- [x] AC4 - [ ] AC5 - [ ] AC25 - [ ] AC26 - [ ] AC31 '
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0141: the Svelte guide

No Svelte guide ships: `assets/docs/` holds no `guides/` folder on `a2931df`. This plan is one of
row 6 of the language guides' [order of building](../specs/language-guides.md#order-of-building):
it writes `assets/docs/guides/svelte.md`, the Svelte guide of F11, which covers SvelteKit's load
functions, form actions and `$app` modules (UC7, F4 to F11, F20, F21). It builds the Svelte part
of AC5, AC25, AC26 and AC31, which stay open until every active guide holds them, and ticks
nothing. It shares no file with the other row-6 guides or with 4b, and touches no spec, no code
and not `koryph.toml`.

**Preconditions for approval**: 0154 (the spec amendments) and 0168 (F6, F10, F11, AC5 and AC25
as amended on 2026-12-15) are merged at `0aef62a`, and this plan follows the spec as they leave
it. Row 4a, plan 0134 (the Go guide and `TestGuides`, which reuses 0167's `codeFence`), is
approved, being built; merges first: the order builds row 6 once 4a has merged, and verify line
2 reads `TestGuides`' subtest for this page. Verify line 9 holds that: it passes only with AC4, which 0134 ticks, ticked, and
with AC5, AC25, AC26 and AC31 still open, at any indentation. The trial below ran on a scratch
clone of `a2931df` with 0134's trial test (`guides_test.go`, SHA-256 `ebb884d5…`, as 0134's
draft gives it) and its tick of AC4 applied; every verify line is rerun on the `main` that holds
0134 before approval.

Nothing loads the page until loading (row 4b) is built: it is installed with the other docs as
`.koryph/docs/guides/svelte.md` and shown on the site.

```mermaid
flowchart LR
  S["Svelte's and SvelteKit's docs,<br/>read and cited, none of their text copied"] --> G["assets/docs/guides/svelte.md<br/>covers:, description:"]
  K["svelte-core-bestpractices:<br/>named, never a source (F20)"] -.-> G
  M["measured at Svelte 5.61, SvelteKit 3.5:<br/>which patterns svelte-check,<br/>eslint-plugin-svelte, prettier report"] --> G
  G --> T["TestGuides (0134): every docs/guides/*.md"]
  G --> E["embedded, installed as<br/>.koryph/docs/guides/svelte.md"]
```

## Steps

1. **Read the sources.** Before writing, the implementer reads each source the page cites (UC7
   precondition): Svelte's documentation for models (best practices, context, stores,
   `.svelte.js` files, testing, the Svelte 5 migration guide), SvelteKit's documentation for
   models (loading data, form actions, state management, `$app/navigation`, the SvelteKit 3
   migration guide), the docs of svelte-check, eslint-plugin-svelte (its rules list,
   `recommended` set and TypeScript setup) and prettier-plugin-svelte, and opens the official
   `svelte-core-bestpractices` skill to name it. The spike's reading is
   `../research_notes/Go code review spike/idiom_guidance.md` ("Svelte with SvelteKit"); a
   pattern below that no source states is dropped, never kept on the note's word.

2. **Measure which patterns the tools report.** Done for this cycle and recorded in
   [Trial](#trial): each row's before, the Tests rows' included, was run through svelte-check,
   ESLint with eslint-plugin-svelte's `recommended`, and Prettier with prettier-plugin-svelte,
   each probe formatted by Prettier first so that a finding is the pattern's. A pattern whose
   before any of them reports is left to the tool (F6, AC5): this cycle that dropped the
   `$app/env` row. The implementer reruns the probes only if a tool's version moves before the
   plan is built, and drops a row from the page and from [Trial page](#trial-page) alike.

3. **`assets/docs/guides/svelte.md`** (F4 to F11). Front matter, the Apache-2.0 SPDX header as on
   every page, then a `##` heading for each part of F10, in its order and with its names, as the
   Go guide has them: Authority, Version, Packages, Errors, Names, Comments, Output, Tests,
   Checks, For reviewers, Sources (verify line 4). Every sentence and every before and after is
   koryph's own; the page cites and links each source and copies or adapts none of their text
   (F8, AC5, AC31). The page is the [Trial page](#trial-page) byte for byte, which verify line 3
   holds by its hash.

   ```yaml
   covers: ['*.svelte', '*.svelte.js', '*.svelte.ts', '*.svelte.test.js', '*.svelte.test.ts', '*/+*.js', '*/+*.ts']
   description: How to write Svelte 5 components and SvelteKit's load functions, form actions and $app modules where svelte-check, eslint-plugin-svelte and prettier-plugin-svelte say nothing.
   ```

   `covers:` holds components, rune modules, the test files with runes that the Tests part
   names, and the route files (`+page.js`, `+page.server.js`, `+layout.*`, `+server.*`); `*` in
   koryph's globs crosses `/` (`precommit.go` `matches`), so `*/+*.js` matches
   `src/routes/blog/+page.js`. Plain `*.js` and `*.ts` are left to the project's own page.

   - **Authority** (F8, F11): prettier-plugin-svelte's output first, then the maintainers' own
     docs, Svelte's before SvelteKit's as F11 lists them; Svelte has no other guide, so that
     rank is skipped (F11's skip rule). The project's own page wins over all.

   - **Version** (F7): "Written for Svelte 5.61, SvelteKit 3.5 and Svelte's Vite plugin 7.3."; a
     project declares its versions in `package.json`, in the `svelte`, `@sveltejs/kit` and
     `@sveltejs/vite-plugin-svelte` entries of `devDependencies`. svelte-check reports an import
     from `$app/stores` (removed in SvelteKit 3), from `$app/environment` (deprecated for
     `$app/env` and no longer declared in SvelteKit 3.5's types, measured) and from `$lib` (an
     alias SvelteKit 3 no longer generates), and, in runes mode, the syntax that mode deprecates
     (`on:`, `<slot>`, `<svelte:component>`, `export let`), so no pattern names them (AC5).
     Patterns that need a later version than the major name it: `createContext` (Svelte 5.40),
     `error()` and `redirect()` without `throw` (SvelteKit 2), `page` from `$app/state`
     (SvelteKit 2.12), `refreshAll()` (SvelteKit 2.27, measured; SvelteKit 3 deprecates
     `invalidateAll()`), and the `.svelte.test.js` name (Svelte's Vite plugin 4.0, the first
     stable release that compiles `.svelte.` as an infix, by the plugin's changelog).

   - **The patterns** (F6): one table a part, `| Pattern | Before | After |` (verify line 5). F10's
     names are kept and none is added.

     - Packages: a `load` returns its data and never writes to state the app shares, and
       per-request state the server renders is set by a parent through `createContext` as a
       getter typed `() => Cart`, `setCart(() => data.cart)`, which children call where they
       read it (SvelteKit's state management page), never a module's top-level `$state` that
       server rendering changes (Svelte's context page); ordinary shared reactive state a class
       with `$state` fields, not a store, which stays for complex asynchronous streams or manual
       control of subscriptions (Svelte's stores page); `$state` only for what changes. The
       cart is koryph's own example.
     - Errors: `error()` and `redirect()` without `throw`; `redirect()` outside `try`; a failed
       validation returns `fail()` with the fields, never a password. Each example is koryph's,
       none taken from the sources' own (F8, AC31).
     - Names: runes in a module of the app only in `.svelte.js` or `.svelte.ts`; a universal
       `load` in `+page.js` uses only what works on the server and in the browser, and one that
       reads a database, a file or a private variable, or makes a request only the server can
       make, is in `+page.server.js` (SvelteKit's loading page, "Universal vs server"). The
       example's import is relative, so it assumes no alias. The `$app/env` row is gone:
       svelte-check reports its before (Version).
     - Comments: an `@component` comment only on a component whose callers need what its props
       leave out, as a context a parent sets first (Svelte's FAQ: editors show it).
     - Output: callback props, not `createEventDispatcher`, an optional one called as
       `onselect?.(id)`; work answering a user's action in its handler, not an `$effect`;
       `<svelte:window>` and `<svelte:document>` for their listeners, except a `touchstart` or
       `touchmove` one that calls `preventDefault()`, which Svelte makes passive; no `browser`
       test inside an `$effect`; an `{#each}` key stable and unique to the item, never its
       index; a view setting meant to stay in a shared link (`view=grid`, koryph's example) in
       the URL's search parameters, read through `page` from `$app/state`; a form posting to an
       action in `+page.server.js`, enhanced with `use:enhance`; `refreshAll()`, not the
       deprecated `invalidateAll()`, to rerun the active page's `load` functions while keeping
       `page.state`.
     - Tests (F6 as 0168 amends it): one sentence leaving the runner and its setup to the
       project's own page and saying that a test with runes goes through Svelte's compiler and
       one running effects needs its client runtime (Svelte's testing page); a test file with
       runes has `.svelte` before `.test` in its name, which Svelte's Vite plugin compiles from
       its version 4.0 and another transform is set up to compile; an `$effect` created outside
       a component inside `$effect.root`, with `flushSync()` and the expectation before the
       cleanup; `flushSync()` before an expectation; logic tested apart from its component. No
       row names a runner or an assertion library (verify line 6); the Vite plugin is Svelte's
       compiler for Vite, which the naming convention depends on, not a runner.

     Left out because a listed tool reports the before (measured, [Trial](#trial)): `$derived`
     over a `$state` assigned in an `$effect` (`svelte/prefer-writable-derived`), a value
     computed once from a prop (svelte-check's `state_referenced_locally`), an unkeyed
     `{#each}` (`svelte/require-each-key`), `goto` or an `<a href>` without `resolve`
     (`svelte/no-navigation-without-resolve`), and everything of Version above. Left out as
     experimental in their own docs: remote functions and `await` in components.

   - **Checks** (F9, AC25, AC26): `koryph fmt` has no built-in Svelte formatter (`format.go`
     `kinds`: shfmt, nixfmt, mdformat), so each tool is a `[[tool]]` entry, ready to copy, named
     as F11 names it; ESLint's and Prettier's glob `*.svelte*` takes components, rune modules
     and their tests (`*` crosses `/`):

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

     The page says before the block that the commands run from the dev shell with the project's
     `node_modules/.bin` on `PATH` (F9: never `npx`), that each check exits nonzero on a
     finding, that svelte-check runs on the whole project with warnings included, that route
     files are left to the project's own entries, and that the project's ESLint configuration
     includes eslint-plugin-svelte's `recommended`, gives typescript-eslint's parser to
     `<script lang="ts">` and `.svelte.ts` files, as the plugin's TypeScript setup shows, and to
     `.svelte.test.ts` files, and declares the runes as globals in `.svelte.test.*` files, which
     the plugin's setup does not parse as Svelte (without the parser a type annotation in
     `counter.svelte.test.ts` is a parse error; without the globals `$state` is `no-undef`, both
     measured); its Prettier configuration loads prettier-plugin-svelte; it links each tool.
     ESLint exits 0 on warnings alone, so its check takes `--max-warnings 0`. The page adds that
     `eslint --fix` exits 1 when an error it cannot fix remains and `koryph fmt` stops there, so
     that error is fixed by hand, while a warning it leaves exits 0 and `koryph lint` reports
     it, that `koryph fmt` takes the plan's paths (`koryph fmt <paths>`), since with none it
     rewrites every matching file in the project, and that `lint.width` refuses an npm
     project's `package-lock.json` until `refinement.uncounted` names it; each measured.
     svelte-check has no glob: like `go vet`, it checks the whole project once, writes
     `.svelte-kit/` itself, so no `svelte-kit sync` comes first, and rewrites nothing, so it has
     no `write`. ESLint's entry comes before Prettier's, and `koryph fmt` runs the entries in
     order, so Prettier formats what ESLint fixed. Both writes take only the paths `koryph fmt`
     hands them, so F9's limit to the plan's paths holds with no wrapper.

   - **For reviewers** (F21): as the Go guide's, "another framework" for "another language".

   - **Sources** (F8, F11): a numbered list in the order of authority, each linked: 1. Svelte's
     documentation for models (`llms.txt`, as F11 names it) and its six pages; 2. SvelteKit's
     documentation for models and its five pages, the `$app/navigation` reference among them
     for `refreshAll()`'s scope. Then one paragraph naming the official skill
     `svelte-core-bestpractices`, linked, which a project may fetch from a source it authorises
     and name under `skills:`; koryph neither ships nor runs it. It stands outside the list: F20
     makes a named skill prose, never a source. The tools' links are in Checks. No licence is
     named, and verify line 7 holds these URLs in this order and refuses `adapt` and `CC BY`.

## Expected size

0 added product lines; `size: 1` because approve takes a positive number, as row 6 of the order
says. The page is 144 lines (docs, `*.md`), over F10's "about 100" (N1, not gating): 17 are the
`toml` block and its fences, 33 the six tables (21 pattern rows), 20 the sources and the skill's
paragraph. This cycle rewrote the Comments and URL rows in place (no line added), moved the
`package-lock.json` caveat from Risks into Checks (one line) and cut the Tests part's opening
from three lines to two. The page holds no pattern a listed tool reports, and each row names a
source's statement.

## Trial

This cycle, 2026-12-15. Node and the three tools are npm packages and are not in koryph's dev
shell (`nix develop --command sh -c 'command -v node'` finds only the host's
`/opt/homebrew/bin/node`, v26.15.0), so the trial ran them from a fixture whose `node_modules`
an earlier cycle had installed, copied with its `node_modules` into a new scratch directory;
nothing was installed in this one. typescript-eslint 8.76.0, which that fixture first lacked,
was copied from another existing local install, not fetched. koryph is an earlier cycle's build
of `0aef62a`'s `cmd/koryph` with the dev shell's Go 1.27.4; `a2931df` changes only a plan.

**Verify lines.** All nine parse as plain YAML strings (Ruby's Psych), each equal to its source
line, and each passes `sh -n`. In the scratch clone of `a2931df` with 0134's test and its tick
of AC4, the page staged, each run with `sh` from the clone's top in `nix develop`:

| Line | With the page                                                    | Without the page |
| ---- | ---------------------------------------------------------------- | ---------------- |
| 1    | 0                                                                | 1                |
| 2    | 0, in the focused form below                                     | 1, focused       |
| 3    | 0                                                                | 1                |
| 4    | 0                                                                | 1                |
| 5    | 0                                                                | 2                |
| 6    | 0                                                                | 2                |
| 7    | 0                                                                | 1                |
| 8    | 0, `npm run build` in place of `npm ci && npm run build` (below) | not run          |
| 9    | 0                                                                | 0                |

- Line 2 as written runs the whole suite, which this cycle did not run on a loaded host. Its
  focused form, `go test -count=1 -v -run 'TestGuides|TestBudget' ./internal/engine/` with the
  same `grep`, exits 0 with `    --- PASS: TestGuides/docs/guides/svelte.md (0.00s)`; 1 with the
  page's `(#tests)` made `(#test)` (a link `TestGuides` refuses); 1 without the page.
- Line 8: `make site-build` runs `npm ci`, which fetches from the registry, so this cycle ran
  `npm run build` in `nix shell --inputs-from . nixpkgs#nodejs` over a copy of the checkout's
  `site/node_modules`: exit 0, 33 pages, `site/dist/workflow/guides/svelte/index.html` present.
- Line 9 exits 1 with AC4 open (0134 not merged) and with AC26 ticked under two spaces; 0 with
  AC26 open under two spaces.
- Mutations, each exit 1: line 3 with the URL row's `view` and `'list'` put back to `sort` and
  `'price'`, and with the Comments row's old `Shows one user. Usage: <UserCard user={u} />`
  after; line 4 with `## Comments` renamed; line 5 with a before cell emptied and with the
  Comments row cut to two cells; line 6 with "Tests use Vitest:" in place of the runner
  sentence's start and with `expect(x)` added to a row; line 7 with the stores URL changed and
  with "Adapted from Svelte." added.

**Tools** (AC5, AC25, AC26), at exact versions: svelte 5.61.0, @sveltejs/kit 3.5.3,
@sveltejs/vite-plugin-svelte 7.3.1, vite 8.3.8, svelte-check 4.8.0, typescript 6.0.3, eslint
10.17.0, @eslint/js 10.0.1, eslint-plugin-svelte 3.24.1, typescript-eslint 8.76.0, globals
17.14.0, prettier 3.10.3, prettier-plugin-svelte 4.2.0; Node 26.15.0. The fixture follows
`sv create`'s minimal template for SvelteKit 3, in JavaScript with `checkJs` and `strict`, runes
forced for the app's files, and `prettier.config.js` with prettier-plugin-svelte. Its
`eslint.config.js` is set up as the page's Checks says: `js.configs.recommended`,
`svelte.configs.recommended`, browser and node globals, `parserOptions.parser: ts.parser` for
`**/*.svelte` and `**/*.svelte.ts`, `parser: ts.parser` for `**/*.svelte.test.ts`, and the seven
runes as read-only globals for `**/*.svelte.test.*`. `eslint --print-config` gives
`svelte-eslint-parser` with typescript-eslint's parser inside for components and `.svelte.ts`,
`svelte-eslint-parser` for `counter.svelte.js`, espree with the rune globals for
`counter.svelte.test.js`, and typescript-eslint's parser with them for `counter.svelte.test.ts`;
`prettier --find-config-path` gives `prettier.config.js` for each. Its `koryph.toml` is the
page's `toml` block with `uncounted = ["package-lock.json"]`, as the page's Checks says. It
holds each After of the Packages, Errors, Names, Comments and Output rows: the cart's
`createContext<() => Cart>()` in `cart.svelte.ts`, `setCart(() => data.cart)` in a layout,
`getCart()` read as `cart().items.length` in a `<script lang="ts">` child whose first line is
`<!-- @component Needs setCart() in a parent -->`; `error()`, `fail()` and `redirect()` in
`+page.server.js` files; `<svelte:window onkeydown={h} />`, a keyed `{#each}`, `onselect?.(id)`,
a `type="button"` handler, the URL's `view` through `$derived` with no `<a href>`, `use:enhance`,
`refreshAll()` and `$app/env`; and `counter.svelte.test.js` and a typed `counter.svelte.test.ts`
with `$state`, `$effect.root` and `flushSync()`. This cycle reran every command below on it.

```text
== clean, each with the paths the *.svelte* glob takes (10 files)
$ svelte-check --fail-on-warnings                exit 0
$ eslint --max-warnings 0 <paths>                exit 0
$ prettier --check <paths>                       exit 0
$ koryph lint                                    exit 0
== a value captured once from a prop (svelte-check warning)
$ koryph lint
WARNING "src/routes/x2/Box.svelte" 3:17 "This reference only captures the initial value of `n`. ..."
koryph lint: refused the check: files fail svelte-check. Next: fix what svelte-check reports (you)
exit 3
== counter.svelte.js unformatted, with $inspect
$ eslint --max-warnings 0 src/lib/counter.svelte.js
3:19  warning  Do not use $inspect directive  svelte/no-inspect
ESLint found too many warnings (maximum: 0).
exit 1
$ prettier --check src/lib/counter.svelte.js     exit 1
$ koryph lint
koryph lint: refused the check: files are not formatted by eslint-plugin-svelte; files are not
formatted by prettier-plugin-svelte. Next: run koryph fmt (you)
exit 3
== the same file formatted: a warning alone
$ eslint src/lib/counter.svelte.js               exit 0  (1 warning)
$ eslint --max-warnings 0 src/lib/counter.svelte.js   exit 1
== a fixable finding: {"x"} in Row.svelte (svelte/no-useless-mustaches, 4-space indent)
$ koryph lint                                    exit 3
$ koryph fmt src/routes/list/Row.svelte          exit 0  (Row.svelte fixed and formatted)
$ koryph lint                                    ESLint and Prettier pass
== koryph fmt <path>: Row.svelte and signup/+page.svelte both unformatted
$ koryph fmt src/routes/list/Row.svelte          exit 0
$ git status --short src                          M src/routes/signup/+page.svelte
$ koryph fmt                                     exit 0  (signup/+page.svelte formatted too)
== an unfixable finding: an unkeyed {#each}, beside an unformatted Row.svelte
$ koryph fmt src/routes/+page.svelte src/routes/list/Row.svelte
5:1  error  Each block should have a key  svelte/require-each-key
koryph fmt: eslint --fix failed: exit status 1. Next: koryph doctor
exit 4      (Row.svelte keeps its 4-space indent: Prettier's write did not run)
== the ESLint setup for rune tests
$ eslint (config without the .svelte.test.ts parser) src/lib/counter.svelte.test.ts
3:10  error  Parsing error: Unexpected token :          exit 1
$ eslint (config without the rune globals) src/lib/counter.svelte.test.js
3:13  error  '$state' is not defined  no-undef           exit 1
== koryph.toml without uncounted, committed (a disposable copy of the fixture)
$ koryph lint
koryph lint: refused the check: package-lock.json:483 is wider than lint.width 120; ... Next:
split the wide lines (you)
exit 3      (svelte-check, ESLint and Prettier pass)
```

In the fixable case `koryph fmt` printed `Row.svelte (unchanged)` though `git diff` showed the
file fixed; that wording is the engine's, outside this plan.

**Rune tests compiled and run.** `vite build` with `@sveltejs/vite-plugin-svelte` 7.3.1's
`svelte()` alone, the `browser` condition, and `counter.svelte.test.js` and
`counter.svelte.test.ts` as entries: exit 0, no rune left in the output; `node` on each output:
exit 0, the effect recording `[0, 1]`; the expectation changed to `0`: the output throws. That
the plugin compiles `.svelte.` as an infix from 4.0.0 is its changelog's ("allow infix notation
for svelte modules ... now you can also use `.svelte.test.js`"), and 7.3.1's
`DEFAULT_SVELTE_MODULE_INFIX` is `['.svelte.']`.

**Probes**, one per pattern row's before and per item left out, each formatted by Prettier
first and placed in the clean fixture alone; ESLint and Prettier given the probe's paths only
where the glob takes them (`-` where it takes none). Exits are svelte-check, ESLint, Prettier:

| Probe                                                                                  | Exits   | Diagnostics                                                                                                     |
| -------------------------------------------------------------------------------------- | ------- | --------------------------------------------------------------------------------------------------------------- |
| Packages: `cart.items = ...` in `+layout.js`, `cart` module `$state` in a `.svelte.ts` | 0, 0, 0 |                                                                                                                 |
| Packages: `export const count = writable(0)` in `count.js`                             | 0, -, - |                                                                                                                 |
| Packages: `let title = $state('Hello')`, never assigned                                | 0, 0, 0 |                                                                                                                 |
| Errors: `throw error(404, 'Not found')`                                                | 0, -, - |                                                                                                                 |
| Errors: `redirect()` inside `try`                                                      | 0, -, - |                                                                                                                 |
| Errors: `return { error: 'name too short' }`                                           | 0, -, - |                                                                                                                 |
| Names: `$state` in `counter2.js`                                                       | 0, -, - |                                                                                                                 |
| Names: `import { browser } from '$app/environment'`                                    | 1, 0, 0 | `Cannot find module '$app/environment'`: the row is dropped                                                     |
| Names: a database import in `+page.js`                                                 | 0, -, - |                                                                                                                 |
| Comments: `<!-- Needs setCart() in a parent -->`                                       | 0, 0, 0 |                                                                                                                 |
| Output: `createEventDispatcher` and `dispatch('select', id)`                           | 0, 0, 0 |                                                                                                                 |
| Output: `$effect(() => { if (submitted) save(); })`                                    | 0, 0, 0 |                                                                                                                 |
| Output: `onMount` adding a `keydown` listener to `window`                              | 0, 0, 0 |                                                                                                                 |
| Output: `if (browser)` inside an `$effect`                                             | 0, 0, 0 |                                                                                                                 |
| Output: `{#each rows as row, i (i)}`                                                   | 0, 0, 0 |                                                                                                                 |
| Output: `let view = $state('list')`                                                    | 0, 0, 0 |                                                                                                                 |
| Output: `onsubmit` with `preventDefault()` and `fetch`                                 | 0, 0, 0 |                                                                                                                 |
| Output: `invalidateAll()`                                                              | 0, 0, 0 |                                                                                                                 |
| Tests: `$state` in `counter.test.js`                                                   | 0, -, - |                                                                                                                 |
| Tests: an `$effect` in a test's body, no root                                          | 0, 0, 0 |                                                                                                                 |
| Tests: no `flushSync()` before the expectation                                         | 0, 0, 0 |                                                                                                                 |
| Tests: `Price.svelte` mounted to test a computation                                    | 0, 0, 0 |                                                                                                                 |
| Left out: a `$state` assigned in an `$effect`                                          | 0, 1, 0 | `svelte/prefer-writable-derived`                                                                                |
| Left out: a value computed once from a prop                                            | 1, 0, 0 | `state_referenced_locally`                                                                                      |
| Left out: an unkeyed `{#each}`                                                         | 0, 1, 0 | `svelte/require-each-key`                                                                                       |
| Left out: `goto('/x3')`                                                                | 0, 1, 0 | `svelte/no-navigation-without-resolve`                                                                          |
| Left out: `<a href="?view=grid">`                                                      | 0, 1, 0 | `svelte/no-navigation-without-resolve`                                                                          |
| Version: `$app/stores`; `$lib/db.js`                                                   | 1, 0, 0 | `Cannot find module`                                                                                            |
| Version: `on:click`; `<slot />`; `<svelte:component>`; `export let` with `$:`          | 1, 0, 0 | `event_directive_deprecated`; `slot_element_deprecated`; `svelte_component_deprecated`; `legacy_export_invalid` |

The first runs of the cart and two Tests probes failed svelte-check on the fixture, not on the
pattern (the clean layout read `data.cart`, which the before's `load` no longer returned;
`const seen = []` without a type under `strict`); rerun with the layout reading the module's
`cart` and `seen` typed `number[]`, each exits 0, 0, 0 as above. This cycle reran the three
probes its rewrite touched (Comments, the URL row and the `<a href>` left out); the others'
befores are unchanged and keep their earlier exits. The probes, the fixture and the transcripts
are in the scratchpad, not in the repository.

Page-independent measurements, kept from earlier cycles:

**`refreshAll`'s version**, measured on the packed `@sveltejs/kit` releases' `types/index.d.ts`:
2.20.0, 2.24.0, 2.25.0 and 2.26.0 have no `refreshAll`; 2.27.0, 2.40.0, 2.55.0, 2.60.0,
2.65.0, 2.70.0 and 3.0.0 export it from `$app/navigation`, documented in each as rerunning the
`load` functions "belonging to the currently active page" (2.x with an `includeLoadFunctions`
option, 3.0 without). 3.0.0 marks `invalidateAll` `@deprecated`.

svelte-check without `.svelte-kit/`: with `+page.js` in `src/routes/p2/[id]/` reading
`params.id` through `./$types`, it exits 0 and writes `.svelte-kit/generated` and `types`; with
the file in `src/routes/p2/` it exits 1, `Property 'id' does not exist on type 'RouteParams'`.

## Risks

- **No verify line runs the tools.** They are npm packages, fetched from the registry: koryph's
  dev shell holds none of them, and a line that installs them depends on the network and the
  registry's state. AC26's measure is the trial recorded in [Trial](#trial); line 3 holds the
  page, entries included, to the bytes that trial measured.
- **The versions move fast**: SvelteKit 3 renamed and removed modules at 3.0; the release audit
  (F23) compares "Written for" with the current releases.
- **The page is 144 lines**, over F10's "about 100" (N1, not gating); see
  [Expected size](#expected-size).
- **`write` on a linter.** The engine treats every entry with a `write` as a formatter
  (`format.go` `format`, `runFormatter`): `koryph lint` words an ESLint finding as "not
  formatted by eslint-plugin-svelte. Next: run koryph fmt", and `koryph fmt` stops at
  `eslint --fix`'s exit 1 with "Next: koryph doctor", before Prettier's write (measured). The
  page tells the reader to fix such a finding by hand; the engine's wording is engine F24's,
  outside this plan.
- Known limit: svelte-check `--fail-on-warnings` also gates accessibility warnings and unused
  CSS, which some projects keep as warnings; such a project drops the flag in its copy.
- Known limit: the `$app/environment`, `$app/stores` and `$lib` findings come from svelte-check's
  type check, so a JavaScript project without `checkJs` (which `sv create` sets) does not get
  them.

## Decisions

The owner's decisions of 2026-12-15:

1. **Part names:** F10's six parts, as 0168 allows a guide to add one; this page adds none.
2. **Svelte's version:** the `svelte`, `@sveltejs/kit` and, for the test name,
   `@sveltejs/vite-plugin-svelte` entries of `package.json`'s `devDependencies`.
3. **`--fail-on-warnings`:** kept.
4. **Runes mode:** no runes row and no setting asked of the project; svelte-check reports
   `export let` and `$:` only in a component in runes mode, which the project forces or the
   compiler infers from a rune in that component.
5. **Tests:** no runner named; the page says how tests are named and written and leaves the
   runner to the project's own page (F6 as 0168 amends it).
6. **Measured verify:** none; the recorded trial is AC26's measure (see Risks).
7. **Order of authority:** F11 as 0168 amends it: the formatter's output first, then the
   language maintainers' own guide, then the other guide F11 cites, a rank with no guide
   skipped. Here: prettier-plugin-svelte, then Svelte's and SvelteKit's docs, Svelte's first;
   Svelte has no other guide.

## Trial page

`assets/docs/guides/svelte.md` as the trial ran it (144 lines, SHA-256 `99e8bca4…5775`, Git blob
`8af67d0f…9667`, passing `mdformat --wrap keep --number --check` and `make lint`), for the review
of AC5 and of its originality; the page's own Apache-2.0 header is on its lines 6 to 8.

````markdown
---
covers: ['*.svelte', '*.svelte.js', '*.svelte.ts', '*.svelte.test.js', '*.svelte.test.ts', '*/+*.js', '*/+*.ts']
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

| Pattern                                                                                                                                                                                                                                                                                                              | Before                                                                                                       | After                                                                                                                                                                                                                               |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A `load` function returns its data and never writes to state the app shares; per-request state that the server renders reaches children through `createContext` (Svelte 5.40) as a getter, which they call where they read it, never through a module's top-level `$state`, which the server shares between requests | `cart.items = (await res.json()).items` in the `load` of `+layout.js`, `cart` imported from `cart.svelte.ts` | `return { cart: await res.json() }`; `setCart(() => data.cart)` in `+layout.svelte`; in a child, `const cart = getCart()`, read as `cart().items.length`; both from `export const [getCart, setCart] = createContext<() => Cart>()` |
| Ordinary reactive state shared between components is a class with `$state` fields, not a store; a store stays for complex asynchronous streams or manual control of subscriptions                                                                                                                                    | `export const count = writable(0)`                                                                           | `class Counter { count = $state(0) }`                                                                                                                                                                                               |
| `$state` holds only what changes and is read by the markup, a `$derived` or an `$effect`                                                                                                                                                                                                                             | `let title = $state('Hello')`, never assigned                                                                | `const title = 'Hello'`                                                                                                                                                                                                             |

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

| Pattern                                                                                                                                                                                                                                                               | Before                                                          | After                                                                |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- | -------------------------------------------------------------------- |
| A component reports to its parent through callback props, not `createEventDispatcher`; an optional one is called with `?.`                                                                                                                                            | `dispatch('select', id)`                                        | `let { onselect } = $props();`, then `onselect?.(id)`                |
| Work that answers a user's action runs in the event handler, not in an `$effect`                                                                                                                                                                                      | `$effect(() => { if (submitted) save(); })`                     | `<button type="button" onclick={save}>`                              |
| Listeners on `window` or `document` are `<svelte:window>` or `<svelte:document>` attributes, except one that calls `preventDefault()` on `touchstart` or `touchmove`, which Svelte makes passive                                                                      | `onMount` calling `window.addEventListener('keydown', h)`       | `<svelte:window onkeydown={h} />`                                    |
| An `$effect` never tests `browser`: effects do not run on the server                                                                                                                                                                                                  | `$effect(() => { if (browser) localStorage.setItem('n', n); })` | `$effect(() => { localStorage.setItem('n', n); })`                   |
| An `{#each}` block's key is stable and unique to its item, as an id, never the item's index                                                                                                                                                                           | `{#each rows as row, i (i)}`                                    | `{#each rows as row (row.sku)}`                                      |
| A view setting a user expects to keep in a shared or reopened link, as a grid or list layout, is a search parameter of the URL, which a component reads through `page` from `$app/state` (SvelteKit 2.12) in its markup or a `$derived`, so the value follows the URL | `let view = $state('list')`                                     | `const view = $derived(page.url.searchParams.get('view') ?? 'list')` |
| A form posts to an action in `+page.server.js` and `use:enhance` from `$app/forms` enhances it                                                                                                                                                                        | `onsubmit` that calls `preventDefault()` and `fetch`            | `<form method="POST" use:enhance>`, the action in `+page.server.js`  |
| `refreshAll()` (SvelteKit 2.27) reruns the active page's `load` functions and keeps `page.state`; `invalidateAll()`, which resets it, is deprecated in SvelteKit 3                                                                                                    | `invalidateAll()`                                               | `refreshAll()`                                                       |

## Tests

The project's own page names the test runner and sets it up: a test that uses runes goes through
Svelte's compiler, and one that runs effects needs Svelte's client runtime.

| Pattern                                                                                                                                                                                         | Before                                    | After                                                                                          |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------- | ---------------------------------------------------------------------------------------------- |
| A test file that uses runes has `.svelte` before `.test` in its name; Svelte's Vite plugin compiles that name from its version 4.0, and a runner with another transform is set up to compile it | `$state` in `counter.test.js`             | `$state` in `counter.svelte.test.js`                                                           |
| An `$effect` created outside a component, as a test of a `.svelte.js` module creates it, runs inside `$effect.root`, and the test calls the cleanup it returns                                  | the `$effect` created in the test's body  | `const cleanup = $effect.root(() => { ... }); flushSync();`, the expectation, then `cleanup()` |
| After a change of state, `flushSync()` runs pending effects before the expectation                                                                                                              | `count = 1;`, then the expectation        | `count = 1; flushSync();`, then the expectation                                                |
| Logic is tested apart from its component where it can be                                                                                                                                        | a component mounted to test a computation | the computation in a `.svelte.js` module, tested alone                                         |

## Checks

`koryph fmt` has no built-in Svelte formatter, so each tool is a `[[tool]]` entry to copy into
`koryph.toml`, run from the dev shell, which puts the project's `node_modules/.bin` on `PATH`.
Each check exits nonzero on a finding, ESLint's on a warning too through `--max-warnings 0`.
[svelte-check](https://svelte.dev/docs/cli/sv-check) runs on the whole project, warnings
included. ESLint and Prettier take the files whose names hold `.svelte`: components, rune
modules and their tests; route files such as `+page.js` are plain JavaScript or TypeScript,
which the project's own entries check. The project's ESLint configuration includes
[eslint-plugin-svelte](https://sveltejs.github.io/eslint-plugin-svelte/)'s `recommended`, gives
typescript-eslint's parser to `<script lang="ts">` and `.svelte.ts` files, as the plugin's
TypeScript setup shows, and to `.svelte.test.ts` files, and declares the runes as globals in
`.svelte.test.*` files: the plugin's setup does not parse those as Svelte; its Prettier
configuration loads
[prettier-plugin-svelte](https://github.com/sveltejs/prettier-plugin-svelte). `eslint --fix`
exits 1 when an error it cannot fix remains, and `koryph fmt` stops there: fix that error by
hand. A warning it leaves exits 0, and `koryph lint` reports it. Run `koryph fmt <paths>` with
the plan's paths: with no paths it rewrites every matching file in the project.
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
````

## Amendment, 2026-12-15

Code review (research_notes 0141-code-r1 to r3) found rules on the page that misstated their sources: the `PATH` prerequisite, the rune-test file names, effect-test cleanup, context getters and `use:enhance`. Verify line 3 pins the page's hash, so it now holds the fixed page's hash; the Trial page above is the page as first approved.
