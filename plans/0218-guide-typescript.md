---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - assets/docs/guides/typescript.md
skills: []
verify:
  - make lint
  - go test -count=1 -v -run '^(TestGuides|TestBudget)$' ./internal/plan ./internal/cli
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0218: the TypeScript guide at 7.1

The release audit found the guide written for TypeScript 7.0; 7.1 is stable since 2026-12-17 (npm `latest` is 7.1.2).
Serves [language guides](../specs/language-guides.md) UC7, F7, F8, F19 and F23; it keeps AC4, AC5, AC20 to AC24 and AC31.

## What 7.1 changes for the guide

| New in 7.1                                                              | On the page                                                                                                                                                                                                                     |
| ----------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Ambient modules matched by import attribute, and `import source`        | Not yet to be used: the linter and the formatter the page lists cannot parse either (Measured)                                                                                                                                  |
| `es2026` as a stable `target` and `lib`                                 | Lint rules that need types refuse it through 6.0's API (Measured). No row for its library methods: the announcement lists them and advises no pattern, and the page already says that `lib` follows the runtime                 |
| A compiler API, new and not 6.0's                                       | The reason to install 6.0 beside it changes: 7.0 had no API, 7.1's is another one. typescript-eslint 8.77.0 supports TypeScript below 6.1.0; its native 7.1 backends are experimental options. Using the API itself is no idiom |
| Content mappers, stricter distributive conditional types, faster builds | Nothing: `tsc` reports the second, and the others are configuration or need none                                                                                                                                                |

## Steps

One commit, `koryph fmt` on the page. `assets/docs/guides/typescript.md`:

1. **Version**: "Written for TypeScript 7.1", and where the project's own compiler is declared:

   ```markdown
   A project declares its TypeScript version in `package.json`'s
   `devDependencies`: under `@typescript/native` where that alias stands beside `typescript`, which is
   then 6.0 for tools that need its API.
   ```

2. **Checks**: the clause on typescript-eslint and TypeScript 6.0 becomes:

   ```markdown
   typescript-eslint's classic backend reads TypeScript 6.0's API, which 7.1's own does not
   replace, so the project installs 6.0 beside 7.1 under the aliases the 7.0 announcement shows. On
   that backend, a rule that needs types refuses a `tsconfig.json` whose `target` or `lib` is `es2026`.
   Import attributes on an ambient module and `import source`, both new in 7.1, wait until the
   project's ESLint and Prettier parse them.
   ```

3. **Sources**: the 7.1 announcement joins the 7.0 one, which stays because it shows the side-by-side install.

## Measured

2026-12-22, in a scratch project: TypeScript 7.1.2 as `@typescript/native` beside `@typescript/typescript6` 6.0.2,
typescript-eslint 8.77.0, ESLint 10.17.0, Prettier 3.10.3.

| Input                                                          | `tsc` 7.1.2                              | ESLint                      | Prettier     |
| -------------------------------------------------------------- | ---------------------------------------- | --------------------------- | ------------ |
| `declare module "*" with { type: "text" }`                     | accepted; an import without it: `TS2307` | parsing error               | syntax error |
| `import source M from "./x.wasm"`                              | not run                                  | parsing error               | syntax error |
| `declare module "*.md"`, imported with `with { type: "text" }` | 0                                        | 0                           | 0            |
| `target` or `lib` `es2026`, a rule that needs types            | 0                                        | `TS6046` on `tsconfig.json` | not affected |
| `target` `es2025`, or `lib` `esnext`, the same rule            | 0                                        | 0                           | not affected |

ESLint ran on typescript-eslint's default, classic backend. The third row passes, but the page does not offer it as a
replacement: a type declared by path neither requires the attribute nor tells two attributes on one file apart.

Two claims already on the page hold on 7.1.2: `tsc --noEmit <path>` stops with `TS5112`, and on a solution-style
`tsconfig.json` it exits 0 over a project with a type error.

The implementer measures the first two rows again if a tool has a new release, and drops what no longer holds.

## Expected size

No product code; `size: 1` because approve takes a positive number. The page gains 6 lines net, in a guide that loads only
with a plan and so counts toward no role's ceiling.

## Risks

- The tools gain 7.1's syntax soon. The page's sentence is conditional on the project's own tools, so it does not become wrong.
