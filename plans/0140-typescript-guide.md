---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - assets/docs/guides/typescript.md
verify:
  - test -f assets/docs/guides/typescript.md && make lint
  - out=$(go test -count=1 -v ./...) && printf '%s\n' "$out" | grep -q '^ *--- PASS[:] TestGuides/docs/guides/typescript[.]md '
  - test "$(grep '^## ' assets/docs/guides/typescript.md | tr '\n' /)" = '## Authority/## Version/## Packages/## Errors/## Names/## Types/## Comments/## Output/## Tests/## Checks/## For reviewers/## Sources/'
  - awk -F'|' '{gsub(/\\\|/, "")} /^## /{s=$0; p=""; next} s !~ /^## (Packages|Errors|Names|Types|Comments|Tests)$/ {next} /^\| Pattern +\| Before +\| After +\|$/ {h[s]++; p=$0; next} /^\| *-+ *\| *-+ *\| *-+ *\|$/ {if (p !~ /^\| Pattern /) bad=1; d[s]=1; p=$0; next} /^\|/ {if (!d[s]) bad=1; n[s]++; if (NF != 5) bad=1; for (i=2; i<=4; i++) if ($i ~ /^ *$/) bad=1} {p=$0} END{for (k in n) if (h[k] != 1) bad=1; exit bad || length(n) != 6}' assets/docs/guides/typescript.md && ! grep '^|' assets/docs/guides/typescript.md | grep -qwE 'any|namespace|require|ts-ignore|String|Number|Object'
  - p=$(tr '\n' ' ' <assets/docs/guides/typescript.md) && for s in 'Written for TypeScript 7[.]0[.]' 'in .package[.]json..s .devDependencies.' '.target. and .lib. differ'; do printf '%s\n' "$p" | grep -q "$s" || exit 1; done && ! grep -qiE 'modern (idiom|typescript|form|style)' assets/docs/guides/typescript.md
  - grep -qF 'The sources set no pattern for output.' assets/docs/guides/typescript.md && ! grep -oE '\]\([^)]*[.]md' assets/docs/guides/typescript.md | grep -qvF '](../review.md' && t=$(sed -n '/^```toml$/,/^```$/p' assets/docs/guides/typescript.md) && ! printf '%s\n' "$t" | grep -qE '^[[:space:]]*commit[[:space:]]*=' && test "$(printf '%s\n' "$t" | sed -n 's/^ *name *= *"\(.*\)" *$/\1/p' | tr '\n' ' ')" = 'tsc eslint prettier ' && p=$(tr '\n' ' ' <assets/docs/guides/typescript.md) && for s in "the formatter's output wins first, then the sources in the order listed" "the project's own page wins over all" "The project's own page names the test runner" "| In an xUnit-style framework, a test method's name " "| A test that expects a throw uses its framework's assertion, not a \`try\` " "| A test of how code rejects a wrongly typed value at runtime prefers a cast " "\`expectThrows\` below is this page's own helper, from no library"; do printf '%s\n' "$p" | grep -qF "$s" || exit 1; done && t=$(sed -n '/^## Tests$/,/^## Checks$/p' assets/docs/guides/typescript.md) && printf '%s\n' "$t" | grep -F '| A test that expects a throw ' | grep -qF '| `expectThrows(() => parse(""));` ' && printf '%s\n' "$t" | grep -F '| A test of how code rejects ' | grep -qF ' above `parse(42);` | `expectThrows(() => parse(42 as unknown as string)); ' && ! printf '%s\n' "$t" | grep -qiE '\b(assert|chai|jest|vitest|mocha|jasmine|sinon)\b|node[:]|\b(fail|expect)\(|\b(assert|should|expect)[.][a-z]'
  - d=$(mktemp -d) && go build -o "$d/bin/koryph" ./cmd/koryph && mkdir "$d/fx" && sed -n '/^```toml$/,/^```$/p' assets/docs/guides/typescript.md | sed '1d;$d' >"$d/fx/koryph.toml" && n=$(nix build --no-link --print-out-paths --inputs-from . nixpkgs#nodejs) && cd "$d/fx" && export PATH="$d/fx/node_modules/.bin:$n/bin:$d/bin:$PATH" GIT_CONFIG_GLOBAL=/dev/null GIT_AUTHOR_NAME=fx GIT_AUTHOR_EMAIL=fx@example.invalid GIT_COMMITTER_NAME=fx GIT_COMMITTER_EMAIL=fx@example.invalid && printf '{"private":true,"type":"module"}\n' >package.json && npm install -q --no-save --no-audit --no-fund --before=2026-12-15 eslint@10.15.0 @eslint/js@10.0.1 typescript-eslint@8.76.0 typescript@npm:@typescript/typescript6@6.0.2 prettier@3.9.10 @typescript/native@npm:typescript@7.0.2 && test "$(tsc --version)" = 'Version 7.0.2' && printf 'node_modules/\n' >.gitignore && printf '{}\n' >tsconfig.json && printf 'import js from "@eslint/js";\nimport { defineConfig } from "eslint/config";\nimport tseslint from "typescript-eslint";\n\nexport default defineConfig(js.configs.recommended, tseslint.configs.recommended);\n' >eslint.config.mjs && mkdir p && printf 'export const a = (s = "") => s.slice(0, 1);\n' >p/a.ts && git init -q -b main && git add -A && git commit -q -m fx && koryph lint && printf 'export  const c=(s="")=>(!!s?1:0)+"x".foo\n' >p/c.ts && ! o=$(koryph lint 2>&1) && for t in 'fail tsc' 'are not formatted by eslint' 'are not formatted by prettier'; do printf '%s\n' "$o" | grep -qF "files $t" || exit; done && rm p/c.ts && printf 'export  const b=(s="")=>(!!s?1:0)\n' | tee p/a.ts >p/b.ts && cp p/b.ts b.keep && koryph fmt p/a.ts && test "$(tr -d ' ' <p/a.ts)" = 'exportconstb=(s="")=>(s?1:0);' && grep -qF 'export const b = (s = "") => (s ' p/a.ts && cmp -s p/b.ts b.keep && koryph fmt p/b.ts && rm b.keep && koryph lint && printf 'export const d = 1 as any;\n' >p/d.ts && ! o=$(koryph fmt p/d.ts 2>&1) && printf '%s\n' "$o" | grep -qF 'eslint --fix failed' && printf '%s\n' "$o" | grep -qF '@typescript-eslint/no-explicit-any' && grep -qF 'as any' p/d.ts
  - test "$(sed -n '/^## Sources/,$p' assets/docs/guides/typescript.md | grep -oE '\(https[:]//[^)]*\)' | tr -d '()' | tr '\n' ' ')" = 'https://www.typescriptlang.org/docs/handbook/ https://www.typescriptlang.org/docs/handbook/declaration-files/do-s-and-don-ts.html https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/ https://google.github.io/styleguide/tsguide.html https://typescript-eslint.io/users/configs/#recommended ' && ! grep -v '^<!-- SPDX-' assets/docs/guides/typescript.md | grep -qE '[Aa]dapt|CC BY|[Ll]icen[cs]e' && sed -n 6p assets/docs/guides/typescript.md | grep -qx '<!-- SPDX-FileCopyrightText[:] 2026 .* -->' && sed -n 8p assets/docs/guides/typescript.md | grep -qx '<!-- SPDX-License-Identifier[:] Apache-2[.]0 -->'
  - make site-build && test -f site/dist/workflow/guides/typescript/index.html
  - test "$(grep -E '^[[:space:]]*- \[.\] AC(4|5|2[5-8]|31)[:]' specs/language-guides.md | sed 's/^[[:space:]]*//' | cut -d ':' -f1 | tr '\n' ' ')" = '- [x] AC4 - [ ] AC5 - [ ] AC25 - [ ] AC26 - [x] AC27 - [x] AC28 - [ ] AC31 '
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0140: the TypeScript guide

No TypeScript guide ships. This plan is one of row 6 of the language guides'
[order of building](../specs/language-guides.md#order-of-building): it writes
`assets/docs/guides/typescript.md` (UC7, F4 to F11, F21) and builds the TypeScript part of AC5,
AC25, AC26 and AC31. It touches no spec, no test and not `koryph.toml`; the one test of all
guides, `TestGuides`, comes from row 4a and covers the page by its file alone (F4, AC8). It
ticks no box: AC5, AC25, AC26 and AC31 hold for each active guide and stay open here. Verify
line 10 checks them and row 4a's ticks of AC4, AC27 and AC28 exactly, at any indentation.

**Preconditions for approval**: 0154 (the spec amendments), 0167 (the budget test) and 0168
(the guide's parts and the order of authority, which amended F6, F10, F11, AC5 and AC25) are
merged at `0aef62a`, and this plan follows the spec as they leave it. Row 4a, plan 0134 (the Go
guide and `TestGuides`), is not merged and must merge first: the order of building puts row 6
after it, line 2 needs its test and line 10 its ticks. Row 6's plans share no file and build in
parallel, so the page links no other guide. The trial ran on `0aef62a` with 0134's trial page
and test as its draft gives them and its three ticks applied; every verify line, line 2's whole
suite among them, is rerun on the `main` that holds 0134 before approval.

Nothing loads the page until loading (row 4b) is built: it is installed with the other docs as
`.koryph/docs/guides/typescript.md` and shown on the site, where `site/docs.mjs` takes any page
under `assets/docs/`.

```mermaid
flowchart LR
  S["sources, read and cited,<br/>none of their text copied"] --> G["assets/docs/guides/typescript.md<br/>covers:, description:"]
  G --> T["TestGuides (row 4a):<br/>every docs/guides/*.md"]
  G --> E["embedded, installed as<br/>.koryph/docs/guides/typescript.md"]
  M["measured through koryph lint and fmt<br/>at tsc 7.0.2, ESLint 10.15.0, Prettier 3.9.10:<br/>each check exits non-zero on a finding;<br/>each write only on the paths given"] --> G
```

## Steps

1. **Read the sources.** Before writing, the implementer reads each source the page cites (UC7
   1a, F11): Google's TypeScript Style Guide (its exports, exception handling,
   naming, type system, comments and toolchain sections), the TypeScript handbook (Everyday
   Types, Narrowing, the declaration files' Do's and Don'ts and the TSConfig reference's
   `target` and `lib`), the TypeScript 6.0 release
   notes and the 7.0 announcement, and typescript-eslint's shared configs page with the rule
   lists of `recommended`, `strict` and `stylistic` (`packages/eslint-plugin/src/configs/`),
   and ESLint's own recommended list (`packages/js/src/configs/eslint-recommended.js`), to drop
   every pattern a listed tool reports. A pattern below that no source states is dropped.

2. **`assets/docs/guides/typescript.md`** (F4 to F11). Front matter, the Apache-2.0 SPDX header
   as on every page, then a `##` heading for each part of F10 in its order, with Types, a part
   the language needs, after Names (decision 1): Authority, Version, Packages, Errors, Names,
   Types, Comments, Output, Tests, Checks, For reviewers, Sources. Every sentence and every before and after is
   koryph's own; the page cites and links each source and copies or adapts none of their text
   (F8, AC5, AC31). It links no other guide.

   ```yaml
   covers: ["*.ts", "*.tsx", "*.mts", "*.cts", "tsconfig.json"]
   description: How to write TypeScript's modules, errors, names, types, comments and tests where tsc, ESLint with typescript-eslint and Prettier say nothing.
   ```

   `koryph fmt` rewrites the list as `['*.ts', '*.tsx', '*.mts', '*.cts', tsconfig.json]`; it
   parses the same.

   - **Authority** (F8, F11): the sources in koryph's own words; where they differ, the
     formatter's output wins first, then the sources in their order, the maintainers' handbook
     before Google's guide (decision 4); the project's own page wins over all.

   - **Version** (F7): "Written for TypeScript 7.0."; a project declares its TypeScript version
     in `package.json`'s `devDependencies` (decision 2); `tsconfig.json`'s `target` sets
     the JavaScript tsc emits (code for ES2019 may still use `?.`), and `lib` only types
     built-in APIs the runtime must have (TSConfig reference). 7.0.2 is npm's `latest` and the
     pinned nixpkgs' `typescript`; it takes 6.0's defaults (`strict` on, `module` `esnext`,
     `target` the current ES year) and refuses 6.0's deprecations.

   - **The patterns** (F6): one table a part, `| Pattern | Before | After |`, each row one
     pattern with its before and after, the TypeScript version where one is needed, each from
     the sources and none that the listed tools report with the configuration the page names
     (`tsc` with 6.0's default `strict`, ESLint's and typescript-eslint's `recommended`,
     Prettier):

     - Packages (Google: exports): named exports, no default export; no exported
       `let`, a getter instead; no class of statics as a namespace; export only what other
       modules use, and every type the exports name. No import row: the right specifier
       depends on the resolver and the runtime, so none is universal.
     - Errors (Google: exception handling): throw and reject only `Error` objects, which keep a
       stack where the runtime records one (`stack` is nonstandard); `new Error`,
       not `Error()`; an exceptional case thrown, not returned in an error field, a subclass of
       `Error` where callers test it; a `try` kept to the calls that throw where that reads well
       (Google allows readable non-throwing work inside one).
     - Names (Google: naming): an abbreviation cased as a word (`orderId`, the opposite of Go's
       rule) unless a platform name requires its casing; no `I` prefix on an interface unless
       its environment's idiom uses one; no underscore on a private member; CONSTANT_CASE only
       for module-level constants and the static readonly fields and enum members of
       module-level classes and enums, a local alias keeping its target's casing.
     - Types (Google: type system and assertions; the handbook's Do's and Don'ts): an object type is
       an `interface` until it needs a feature only `type` has (the handbook); an object literal
       typed by annotation, not `as`; `as` and `!` with a comment saying why unless the reason is
       obvious, a runtime check otherwise (a `Map` lookup's `!`, not Google's cast of `x`); no `null` or `undefined` added to a union in a type
       alias; one signature with a union, not overloads that differ only in one argument's type and
       return the same type; a callback's parameter optional only when the caller may omit it.
     - Comments (Google: comments and documentation): `/** */` for what a caller reads,
       a function's description beginning with a third-person verb, `//` for the code; no types and no restated names
       in JSDoc; a comment says why.
     - Output: the sources set no pattern for output, and the page says so in one sentence;
       a project that has one says so in its own page (F17).
     - Tests (Google: test names, empty catch blocks, `@ts-ignore`): one sentence leaves the runner
       to the project's own page and introduces `expectThrows`, a helper of the page's own that
       names no library and stands for the project's check that a call throws (F6 as plan 0168
       amends it: the guide names no test tool, runner or assertion library; decision 7); an
       xUnit-style test method's name may join what it tests, the case and the outcome with `_`;
       a throw expected through that one check, not `try` around a failing call; a test of a
       runtime check on a wrongly typed value prefers a cast with a comment to a described `@ts-expect-error`, which Google also permits in tests
       (Google allows the cast to the expected type; `as unknown as` because tsc refuses the direct
       one and `no-explicit-any` the cast to `any`).

     Left to the tools, so left out: `any` (`no-explicit-any`), namespaces and `require`
     (`no-namespace`, `no-require-imports`), `@ts-ignore` (`ban-ts-comment`), wrapper types
     and `{}` (`no-wrapper-object-types`, `no-empty-object-type`), an empty `catch`
     (`no-empty`), a `@ts-expect-error` with no description (`ban-ts-comment`), an error's `cause` when rethrowing (`preserve-caught-error`), all
     `recommended`; an implicit `any` (`strict`, which also types a `catch` variable
     `unknown`); quotes and every other layout (Prettier). typescript-eslint's `stylistic` set
     would report the first Types row (its `consistent-type-assertions` default allows the
     second's `as`); the page names `recommended` only, as F11 does.

   - **Checks** (F9, AC25, AC26): `koryph fmt` has no built-in TypeScript formatter
     (`format.go` `kinds`: shfmt, nixfmt, mdformat), so each tool is a `[[tool]]` entry, ready
     to copy, none with `commit = true`:

     ```toml
     [[tool]]
     name = "tsc"
     check = ["tsc", "--noEmit"]

     [[tool]]
     name = "eslint"
     glob = "*.ts"
     check = ["eslint"]
     write = ["eslint", "--fix"]

     [[tool]]
     name = "prettier"
     glob = "*.ts"
     check = ["prettier", "--check"]
     write = ["prettier", "--write"]
     ```

     The page says before the block: run from the project's dev shell and never through
     `npx` (F9); each check exits non-zero on a finding (Prettier 1 for unformatted files, 2
     when it fails), while ESLint's warnings alone exit 0; the `tsc --noEmit` entry checks the whole
     project from `tsconfig.json` and has no glob, since that command stops on given paths; ESLint runs the project's configuration, which extends ESLint's and
     typescript-eslint's recommended rules; typescript-eslint reads TypeScript 6.0's API,
     which 7.0 does not ship, so the project installs 6.0 beside 7.0 as the 7.0 announcement
     shows; ESLint's write exits 1 while an error it cannot fix remains; Prettier writes
     last; a project that formats with another tool puts its entry in Prettier's place (F11:
     "Prettier or its equivalent"); for `.tsx`, `.mts` or `.cts`, the ESLint and Prettier
     entries are copied with that glob under names of their own (decision 5); and the
     writes run on the plan's paths, `koryph fmt <paths>`, never the whole project (F9).

     Why each entry has its shape: `tsc` has no glob, since TypeScript 6.0 and later refuse
     file arguments beside a `tsconfig.json` unless `--ignoreConfig` is given (`error TS5112`, exit 1, measured), and with no
     glob `koryph fmt <paths>` leaves it out. ESLint and Prettier take files, so their globs
     give F9's limit to the plan's paths through the tool contract: `koryph fmt <paths>`
     appends only the given files. ESLint is written before Prettier because `koryph` runs
     the entries in order, so Prettier formats what `--fix` wrote. Verify line 7 measures
     each on the entries parsed from the page.

   - **For reviewers** (F21): the Go guide's sentence, linking `../review.md#verdict`.

   - **Sources** (F8, F11): a numbered list in the order of authority after the formatter
     (decision 4), each source linked:

     1. the [TypeScript handbook](https://www.typescriptlang.org/docs/handbook/), its
        [Do's and Don'ts](https://www.typescriptlang.org/docs/handbook/declaration-files/do-s-and-don-ts.html)
        and the [TypeScript 7.0 announcement](https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/);
     2. [Google's TypeScript Style Guide](https://google.github.io/styleguide/tsguide.html).

     Then one line: typescript-eslint's
     [recommended rules](https://typescript-eslint.io/users/configs/#recommended), named
     only, run as a tool and never copied (F11 column 3). No licence is named (F8). Verify
     line 8 holds these URLs in this order, refuses `adapt`, `CC BY` and `licence` on the page
     and holds the SPDX header on the page's lines 6 and 8.

## Expected size

0 added product lines, measured; `size: 1` because approve takes a positive number, as row 6
of the order says. The one new file in the scratch clone after `koryph fmt`:
`assets/docs/guides/typescript.md`, 130 lines (docs, `*.md`).

The page is 130 lines, over F10's "about 100" (N1, not gating): 30 are the `toml` block and
the paragraph before it, 36 the six tables of patterns (24 rows, one pattern each), 8 the
sources. The Types part (decision 1) is 10 of them. The neutral-tests change kept the count:
the Tests intro is still two lines and its table three rows.

## Trial

This cycle: a scratch clone of `0aef62a` (0154, 0167 and 0168 merged) with 0134's trial page
(SHA-256 `68aeba13…6a1e`) and `TestGuides` (`ebb884d5…ef28`) copied from its draft and its
ticks of AC4, AC27 and AC28 applied, as the base; then the page of [Trial page](#trial-page),
formatted with `koryph fmt`, which realigns the Types table and changes nothing else (SHA-256
`967c10b6…78f0fb45`, 130 lines). This cycle, for review r1, deleted the Packages import row
(tsc's default already rejects its before, and no extension suits every resolver), gave the
Types assertion row an example of koryph's own (a `Map` lookup's `!`, checked or commented),
made verify line 6 require `expectThrows` at the start of both Tests rows' after cells, and gave
line 7's `npm install` `--before=2026-12-15`, so transitive versions resolve as of one date. The
previous cycle made the Tests part neutral (the page's own `expectThrows`); the other parts are
the ones fix cycles 1 to 3 left.

**Verify lines**, parsed from this front matter with Ruby's Psych (ten, each a plain string,
each passing `sh -n`) and run with `sh` from the clone's top in `nix develop`. On the base:
lines 1, 3, 5 and 8 exit 1 and lines 4 and 6 exit 2 (no page); line 2 exits 1 (`TestGuides`
passes with its `go.md` and `links` subtests, and none for `typescript.md`); line 7 exits 1
(`sed` finds no file, so the fixture's `koryph.toml` is empty and its finding passes
`koryph lint`); line 9 exits 1 (`make site-build` builds 33 pages, none
`guides/typescript/`); line 10 exits 0, as it checks that the plan changes no box. With the page
every line exits 0: line 1's `make lint` passes, line 7's fixture passes end to end, line 9
builds 34 pages. Line 2 was run with `-run 'TestGuides|TestBudget' ./internal/engine` in place of
`./...`, since the host was loaded: `--- PASS: TestGuides/docs/guides/typescript.md` printed and
the line exited 0. Its whole suite is not run here; it is rerun on `main` before approval.
After the neutral-tests change, line 1 (`make lint`, in `nix develop`) and lines 3, 4, 5, 6
and 8 (plain `sh`, as they need only grep, sed and awk) were rerun on the new page, each exit
0\. This cycle, on a scratch clone of `a2931df` with the new page: line 1 (`make lint`, in
`nix develop`) exit 0; lines 3, 4, 5, 6 and 8 (plain `sh`) each exit 0; line 7, changed, ran
end to end in `nix develop` and exited 0. Line 2 reads the page's headings and links, line 9
builds the site from it and line 10 reads the spec; this cycle changed no heading or link and
no spec, and `TestGuides` is not on `a2931df`, so they were not rerun.

**Guide checks**, each mutation of the page, rerun this cycle, exiting non-zero on the line
named, the page restored after each:

- Line 2: the `../review.md#verdict` link made `#verdicts` (exit 1: the `typescript.md`
  subtest fails, naming no heading).
- Line 3: the Types or the For reviewers heading removed.
- Line 4: a before cell emptied; a row cut to its Pattern cell; the escaped `\|` in the
  `Match` row made a bare `|`; a Types row's pattern made to name `any`; a table's header or
  separator removed.
- Line 5: "Written for TypeScript 7.0." made 6.0; "Use modern idioms." added;
  `devDependencies` dropped; `package.json`'s replaced; `target` and `lib` made `target`
  alone.
- Line 6: the Output sentence cut; a link to another guide, `[Go](go.md)`, added;
  `commit = true` added to the Prettier entry, flush or indented; the project's precedence
  cut; "in the order listed" cut; the runner sentence cut; the xUnit-style naming row made
  another pattern; either test-writing row removed; the Prettier entry moved before ESLint's.
  This cycle (each exit 1, and 0 again once restored): `assert.throws` put back in the first
  or the third Tests row's after cell; the first row's old before cell, with `fail(` and
  `assert.ok`, put back; `chai`, `vitest`, `node:assert` or `` `expect(x)` `` added to the Tests
  intro; the `expectThrows` sentence cut. Review r1's mutation, the third Tests row's after
  cell made `parse(42 as unknown as string);` with no `expectThrows`, exited 0 under the old
  line and exits 1 under the new one, with or without its trailing comment; so do the first
  row's after cell made `parse("");` and the third's cast dropped (`parse(42)`). The page
  restored, the line exits 0.
- Line 7: a `p/d.ts` that ESLint cannot parse (`1 as any +;`) in place of `1 as any;` exits 1
  on the last assertion: `koryph fmt` fails with `eslint --fix failed` and `as any` stays, but
  the output names a parsing error, not `@typescript-eslint/no-explicit-any`. Earlier cycles,
  each a change to the page's `toml` block: the `tsc`, ESLint or Prettier check made
  `["true"]` (exit 1: the finding's `koryph lint` no longer names that tool); ESLint's
  `write` removed (exit 1: the message becomes `files fail eslint`) or made `["true"]` (exit
  1: `!!` stays); Prettier's or ESLint's glob removed (exit 1: `koryph fmt p/a.ts` leaves a
  tool with no glob out, so `p/a.ts` is not rewritten); `glob = "*.ts"` added to `tsc` (exit
  3: the clean fixture's `koryph lint` fails on `TS5112`). Moving the Prettier entry before
  ESLint's passes line 7: in this fixture `--fix` leaves Prettier's format as it was, so line 6
  holds the order as text.
- Line 8: Google's link put before the handbook's; the typescript-eslint link made plain
  text; `(CC BY 3.0)` added after Google's link; `Adapted from` added before it; the SPDX
  line 6 removed; the licence identifier made `MIT`.
- Line 10, each a change to the spec: AC5 ticked under two spaces; AC4 left open. AC28 ticked
  under four spaces passes, as the line reads any indentation.

**The tools** (AC26), each check run by hand in a fixture with line 7's packages, on a clean
file and on one with a finding:

```text
$ tsc --noEmit             clean exit 0; p/c.ts(1,14): error TS2322 ..., exit 1
$ tsc --noEmit p/a.ts      error TS5112: tsconfig.json is present but will not be loaded ..., exit 1
$ eslint p/b.ts            2:14 error Unexpected any ... @typescript-eslint/no-explicit-any, exit 1
$ prettier --check p/b.ts  [warn] Code style issues found in the above file ..., exit 1
```

The changed rows' snippets (static `trim`, the narrowed `try`, both Tests rows), completed with
`declare` lines into one before and one after file: `eslint` exit 0 and
`tsc --noEmit --ignoreConfig --strict` exit 0 on both; a bare `// @ts-expect-error` added to
the before file makes `eslint` exit 1 on `@typescript-eslint/ban-ts-comment`. This cycle the
two Tests rows' new snippets, with `declare function expectThrows(f: () => unknown): void;`
in the after file, gave the same four exits 0 and the same exit 1. This cycle the new
assertion row, completed with `declare` lines (a `Map<string, Plan>` and an `id`): the before
`plans.get(id)!` and both afters, the check and the commented `!`, each `eslint` exit 0 and
`tsc --noEmit --ignoreConfig --strict` exit 0.

**The entries through `koryph`**, verify line 7's fixture: module files committed unsigned on
`main` with `GIT_CONFIG_GLOBAL=/dev/null`; `node_modules/` ignored, since `koryph lint` also
reads untracked files; the tools from npm at the versions the pinned nixpkgs holds (tsc
7.0.2, ESLint 10.15.0, Prettier 3.9.10), Node from the pinned nixpkgs as `make site-build`
takes it, typescript-eslint 8.76.0 with TypeScript 6.0 under the name `typescript`, as the
7.0 announcement lays out.

```text
$ koryph lint             exit 0 on p/a.ts alone
p/c.ts added (a type error, a redundant `!!`, unformatted):
$ koryph lint             exit 3, "files fail tsc; files are not formatted by eslint;
                          files are not formatted by prettier"
p/c.ts removed; p/a.ts and p/b.ts the same unformatted `!!` line:
$ koryph fmt p/a.ts       exit 0; p/a.ts is `export const b = (s = "") => (s ? 1 : 0);`,
                          p/b.ts unchanged
$ koryph fmt p/b.ts       exit 0; koryph lint exit 0
p/d.ts added, `1 as any`:
$ koryph fmt p/d.ts       exit 4, "koryph fmt: eslint --fix failed: exit status 1"; p/d.ts unchanged
```

`npm install` of typescript-eslint 8.76.0 beside `typescript@7.0.2` under its own name is
refused (`ERESOLVE`: typescript-eslint's peer range is `>=4.8.4 <6.1.0`), which is why the page
says to install 6.0 beside 7.0.

This cycle line 7 ran the fixture again with `--before=2026-12-15` (110 packages from npm):
`koryph lint` named the same three tools, and `koryph fmt p/d.ts` printed ESLint's
`@typescript-eslint/no-explicit-any` error before the same message. The installed TypeScript 6.0
package's own `typescript@^6` dependency resolved to 6.0.3, the newest before that date.

## Risks

- **Line 7 reaches the npm registry.** typescript-eslint is not in nixpkgs, so the fixture
  installs pinned versions from npm, as `make site-build` (line 9) already does with
  `npm ci`; transitive dependencies resolve with `--before=2026-12-15`, so a later release
  cannot change them, though a version unpublished from the registry could. A failure there
  is the registry or a dependency, not the page.
- **typescript-eslint trails TypeScript 7.** Until it reads 7.x's API (the announcement
  expects a new one in 7.1), a project runs two TypeScript versions; the page says how.
- **The page is 130 lines**, over F10's "about 100" (N1, not gating); see
  [Expected size](#expected-size).
- Known limit: the entries' globs take `*.ts` alone, since an entry has one glob and a name
  of its own (F24); `.tsx`, `.mts` and `.cts` need copies.

## Decisions

Owner decisions of 2026-12-15:

1. **A Types part**: kept after Names, a part the language adds to F10's six (plan 0168).
2. **Where the version is declared**: `package.json`'s `devDependencies`, with `target` and
   `lib` as drafted.
3. **Written for 7.0**, with 6.0 installed beside it for typescript-eslint.
4. **Order of authority**: Prettier's output (or its equivalent's), then the handbook, then
   Google's guide (plan 0168).
5. **One glob an entry**: `.tsx`, `.mts` and `.cts` take copies of the ESLint and Prettier
   entries.
6. **Line 7 needs the npm registry**: kept, with pinned versions (and, from review r1's
   advisory, transitive ones resolved as of `--before=2026-12-15`).
7. **A test framework**: none; the page says how tests are named (Google: `_` between the
   parts of an xUnit-style method name) and written, and leaves the runner to the project's own
   page. This decision's stand-in, Node's `assert.throws`, is superseded by the owner's later
   decision that tests stay neutral (F6 as plan 0168 amends it): the page's own `expectThrows`
   helper stands for the check, and verify line 6 refuses an assertion library's name or call
   in the Tests part.
8. **The Output part**: the one sentence that the sources set no pattern.
9. **The issue**: `issue: none` until one is named.

## Trial page

`assets/docs/guides/typescript.md` as the steps now describe it, formatted by `koryph fmt` (130
lines, SHA-256 `967c10b6…78f0fb45`), for the review of AC5 and of its originality; the page's own Apache-2.0 header is on its lines 6
to 8.

````markdown
---
covers: ['*.ts', '*.tsx', '*.mts', '*.cts', tsconfig.json]
description: How to write TypeScript's modules, errors, names, types, comments and tests where tsc, ESLint with typescript-eslint and Prettier say nothing.
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# TypeScript

## Authority

This page states its [sources](#sources) in koryph's own words and copies none of their text.
Where they differ, the formatter's output wins first, then the sources in the order listed; the
project's own page wins over all of them.

## Version

Written for TypeScript 7.0. A project declares its TypeScript version in `package.json`'s
`devDependencies`. In `tsconfig.json`, `target` and `lib` differ: `target` sets the JavaScript tsc
emits (code for ES2019 may still use `?.`); `lib` only types built-in APIs the runtime must have.

## Packages

| Pattern                                                                             | Before                                                                         | After                                                                       |
| ----------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ | --------------------------------------------------------------------------- |
| A module exports by name and has no default export                                  | `export default class Parser {}`                                               | `export class Parser {}`                                                    |
| No exported `let`: a value that changes is read through a function                  | `export let count = 0;`                                                        | `let count = 0;` and `export function getCount(): number { return count; }` |
| Functions and constants are exported on their own, not as static members of a class | `export class Strings { static trim(s: string): string { return s.trim(); } }` | `export function trim(s: string): string { return s.trim(); }`              |
| A module exports only what other modules use, and every type its exports name       | `export function load(o: Options)` with `interface Options` not exported       | `export interface Options` beside it                                        |

## Errors

| Pattern                                                                                                        | Before                                                                 | After                                                                            |
| -------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| Only `Error` objects are thrown or rejected, so each keeps a stack where the runtime records one               | `throw "not found";`, `Promise.reject("timeout")`                      | `throw new Error("not found");`, `Promise.reject(new Error("timeout"))`          |
| An error is made with `new`                                                                                    | `throw Error("bad id");`                                               | `throw new Error("bad id");`                                                     |
| An exceptional case is thrown, not returned in an error field; a subclass of `Error` carries what callers test | `return { error: "no user " + id };`                                   | `throw new NotFoundError(id);`, with `class NotFoundError extends Error {}`      |
| A `try` is kept to the calls that can throw where that reads well                                              | `try { const u = fetchUser(id); render(u); } catch (e) { report(e); }` | `try { u = fetchUser(id); } catch (e) { report(e); return; }`, then `render(u);` |

## Names

| Pattern                                                                                                                                                                          | Before                                   | After                                                    |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------- | -------------------------------------------------------- |
| An abbreviation is cased as one word in camelCase, unless a platform name requires its own casing                                                                                | `parseXMLFeed`, `orderID`                | `parseXmlFeed`, `orderId`                                |
| An interface is named for what it is, with no `I` prefix or `Interface` suffix unless its environment's idiom uses one                                                           | `interface IUser`, `UserInterface`       | `interface User`, `interface UserStore`                  |
| A private member has no leading or trailing underscore: `private` says it                                                                                                        | `private _count = 0;`                    | `private count = 0;`                                     |
| CONSTANT_CASE only for module-level constants and the static readonly fields and enum members of module-level classes and enums; a local alias keeps the casing of what it names | `const MAX_TRIES = 3;` inside a function | `const maxTries = 3;` there, `MAX_TRIES` at module level |

## Types

| Pattern                                                                                                                           | Before                                               | After                                                                                                           |
| --------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| An object type is an `interface` until it needs a feature only `type` has; `type` names unions, tuples and other type expressions | `type User = { name: string };`                      | `interface User { name: string }`                                                                               |
| An object literal takes its type from an annotation, not an assertion                                                             | `const u = { name: "a" } as User;`                   | `const u: User = { name: "a" };`                                                                                |
| `as` and `!` come with a comment saying why the value has that type unless the reason is obvious; a runtime check otherwise       | `const plan = plans.get(id)!;`                       | `const plan = plans.get(id); if (!plan) throw new Error(id);`, or `// ids come from plans.keys()` above the `!` |
| A type alias adds no `null` or `undefined` to a union; the use that may be absent adds it                                         | `type Match = Row \| undefined;`                     | `type Match = Row;` and `find(): Match \| undefined`                                                            |
| Overloads that differ only in one argument's type and return the same type are one signature with a union                         | `pad(n: number): string;`, `pad(s: string): string;` | `pad(v: number \| string): string;`                                                                             |
| A callback's parameter is optional only when the caller may leave it out                                                          | `done: (data: Data, ms?: number) => void`            | `done: (data: Data, ms: number) => void`                                                                        |

## Comments

| Pattern                                                                                                                                   | Before                                                     | After                                                   |
| ----------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------- | ------------------------------------------------------- |
| What a caller reads is a `/** */` comment, a function's description beginning with a verb in the third person; a note on the code is `//` | `// Parse the header.` above `export function parseHeader` | `/** Parses the header. */`                             |
| JSDoc states no type and does not repeat a name: the signature says both                                                                  | `@param {string} id The id.`                               | `@param id Must name an existing user.`, or no `@param` |
| A comment says why; the code shows what                                                                                                   | `// add one to n`                                          | `// n counts from one: zero means no limit.`            |

## Output

The sources set no pattern for output. A project that has one says so in its own page.

## Tests

The project's own page names the test runner; `expectThrows` below is this page's own helper, from no
library, and stands for the project's check that a call throws.

| Pattern                                                                                                         | Before                                                          | After                                                                                     |
| --------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| A test that expects a throw uses its framework's assertion, not a `try` around a failing call                   | `let threw = false; try { parse(""); } catch { threw = true; }` | `expectThrows(() => parse(""));`                                                          |
| In an xUnit-style framework, a test method's name may join what it tests, the case and the outcome with `_`     | `testParseThrowsOnEmptyInput()`                                 | `testParse_emptyInput_throws()`                                                           |
| A test of how code rejects a wrongly typed value at runtime prefers a cast with a comment to `@ts-expect-error` | `// @ts-expect-error: wrong type on purpose` above `parse(42);` | `expectThrows(() => parse(42 as unknown as string)); // the runtime check must reject it` |

## Checks

`koryph fmt` has no built-in TypeScript formatter, so each tool is a `[[tool]]` entry to copy into
`koryph.toml`, run from the project's dev shell and never through `npx`; each check exits non-zero
on a finding, while ESLint's warnings alone exit 0. The `tsc --noEmit` entry checks the whole
project from its `tsconfig.json` and has no glob: given paths, that command stops with `TS5112`.
ESLint runs the project's configuration, which extends ESLint's and typescript-eslint's recommended
rules; typescript-eslint reads TypeScript 6.0's API, which 7.0 does not ship, so the project
installs 6.0 beside 7.0 as the TypeScript team's 7.0 announcement shows. ESLint's write exits 1
while an error it cannot fix remains. Prettier writes last, so its format stands; a project that
formats with another tool puts that tool's entry in Prettier's place. For `.tsx`, `.mts` or `.cts`
files, copy the ESLint and Prettier entries with that glob under names of their own. Run the writes
on the paths the plan covers, `koryph fmt <paths>`, never on the whole project.

```toml
[[tool]]
name = "tsc"
check = ["tsc", "--noEmit"]

[[tool]]
name = "eslint"
glob = "*.ts"
check = ["eslint"]
write = ["eslint", "--fix"]

[[tool]]
name = "prettier"
glob = "*.ts"
check = ["prettier", "--check"]
write = ["prettier", "--write"]
```

## For reviewers

No tool above sees the patterns on this page or a habit brought over from another language: a
reviewer records a departure as a finding that does not gate ([verdict](../review.md#verdict)).

## Sources

1. The [TypeScript handbook](https://www.typescriptlang.org/docs/handbook/), its
   [Do's and Don'ts](https://www.typescriptlang.org/docs/handbook/declaration-files/do-s-and-don-ts.html)
   and the [TypeScript 7.0 announcement](https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/).
2. [Google's TypeScript Style Guide](https://google.github.io/styleguide/tsguide.html).

Named only, run as a tool and never copied: typescript-eslint's
[recommended rules](https://typescript-eslint.io/users/configs/#recommended).
````
