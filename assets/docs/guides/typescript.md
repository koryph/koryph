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

Written for TypeScript 7.1. A project declares its TypeScript version in `package.json`'s
`devDependencies`: under `@typescript/native` where that alias stands beside `typescript`, which is
then 6.0 for tools that need its API. In `tsconfig.json`, `target` and `lib` differ: `target` sets
the JavaScript tsc emits (code for ES2019 may still use `?.`); `lib` only types built-in APIs the
runtime must have.

## Packages

| Pattern                                                                                                                                        | Before                                                                         | After                                                                       |
| ---------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ | --------------------------------------------------------------------------- |
| A module exports by name and has no default export                                                                                             | `export default class Parser {}`                                               | `export class Parser {}`                                                    |
| No exported `let`: a value that changes is read through a function                                                                             | `export let count = 0;`                                                        | `let count = 0;` and `export function getCount(): number { return count; }` |
| Functions and constants are exported on their own, not as static members of a class made only to group them; a class's own static methods stay | `export class Strings { static trim(s: string): string { return s.trim(); } }` | `export function trim(s: string): string { return s.trim(); }`              |
| A module exports only what other modules use, and every type its exports name                                                                  | `export function load(o: Options)` with `interface Options` not exported       | `export interface Options` beside it                                        |

## Errors

| Pattern                                                                                                                                                         | Before                                                                         | After                                                                                         |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------- |
| Only `Error` objects are thrown or rejected, so each keeps a stack where the runtime records one                                                                | `throw "not found";`, `Promise.reject("timeout")`                              | `throw new Error("not found");`, `Promise.reject(new Error("timeout"))`                       |
| An error is made with `new`                                                                                                                                     | `throw Error("bad id");`                                                       | `throw new Error("bad id");`                                                                  |
| An exceptional case is preferably thrown, not returned in an error field; a subclass of `Error` is made where plain `Error` cannot carry the information needed | `return { error: "no user " + id };`                                           | `throw new NotFoundError(id);`, with `class NotFoundError extends Error {}`                   |
| A `try` is kept to the calls that can throw where that reads well                                                                                               | `try { const u = fetchUser(id); render(u); } catch (e) { report(e); return; }` | `let u: User; try { u = fetchUser(id); } catch (e) { report(e); return; }`, then `render(u);` |

## Names

| Pattern                                                                                                                                                                          | Before                                   | After                                                    |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------- | -------------------------------------------------------- |
| An abbreviation is cased as one word in camelCase, unless a platform name requires its own casing                                                                                | `parseXMLFeed`, `orderID`                | `parseXmlFeed`, `orderId`                                |
| An interface is named for what it is, with no `I` prefix or `Interface` suffix unless its environment's idiom uses one                                                           | `interface IUser`, `UserInterface`       | `interface User`, `interface UserStore`                  |
| A private member has no leading or trailing underscore: `private` says it                                                                                                        | `private _count = 0;`                    | `private count = 0;`                                     |
| CONSTANT_CASE only for module-level constants and the static readonly fields and enum members of module-level classes and enums; a local alias keeps the casing of what it names | `const MAX_TRIES = 3;` inside a function | `const maxTries = 3;` there, `MAX_TRIES` at module level |

## Types

| Pattern                                                                                                                                                                     | Before                                               | After                                                                                                           |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| As a rule of thumb, an object type is an `interface` until it needs a feature only `type` has, though either serves; `type` names unions, tuples and other type expressions | `type User = { name: string };`                      | `interface User { name: string }`                                                                               |
| An object literal given a declared type such as `User` takes it from an annotation, not an assertion; `as const` to keep its literal types is no such assertion             | `const u = { name: "a" } as User;`                   | `const u: User = { name: "a" };`                                                                                |
| `as` and `!` come with a comment saying why the value has that type unless the reason is obvious; a runtime check otherwise                                                 | `const plan = plans.get(id)!;`                       | `const plan = plans.get(id); if (!plan) throw new Error(id);`, or `// ids come from plans.keys()` above the `!` |
| A type alias adds no `null` or `undefined` to a union; the use that may be absent adds it                                                                                   | `type Match = Row \| undefined;`                     | `type Match = Row;` and `find(): Match \| undefined`                                                            |
| Overloads that differ only in one argument's type and return the same type are one signature with a union                                                                   | `pad(n: number): string;`, `pad(s: string): string;` | `pad(v: number \| string): string;`                                                                             |
| A callback's parameter is optional only when the caller may leave it out                                                                                                    | `done: (data: Data, ms?: number) => void`            | `done: (data: Data, ms: number) => void`                                                                        |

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
on a finding, while ESLint's warnings alone exit 0. The `tsc --noEmit` entry checks the one
project its `tsconfig.json` holds and has no glob: given paths, that command stops with `TS5112`. A
solution-style `tsconfig.json`, with empty `files` and its projects under `references`, leaves that
command nothing to check, so such a project puts a type-check command of its own that writes no
file in `check` instead, and not `tsc -b`, which writes its output.
ESLint runs the project's configuration, which extends ESLint's and typescript-eslint's recommended
rules; typescript-eslint's classic backend reads TypeScript 6.0's API, which 7.1's own does not
replace, so the project installs 6.0 beside 7.1 under the aliases the 7.0 announcement shows. On
that backend, a rule that needs types refuses a `tsconfig.json` whose `target` or `lib` is `es2026`.
Import attributes on an ambient module and `import source`, both new in 7.1, wait until the
project's ESLint and Prettier parse them. ESLint's write exits 1 while an error it cannot fix
remains. Prettier writes last, so its format stands; a project that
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
   and the announcements of [7.0](https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/)
   and [7.1](https://devblogs.microsoft.com/typescript/announcing-typescript-7-1/).
2. [Google's TypeScript Style Guide](https://google.github.io/styleguide/tsguide.html).

Named only, run as a tool and never copied: typescript-eslint's
[recommended rules](https://typescript-eslint.io/users/configs/#recommended).
