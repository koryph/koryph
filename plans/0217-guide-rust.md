---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - assets/docs/guides/rust.md
skills: []
verify:
  - make lint
  - go test -count=1 -run '^TestGuides$' ./internal/plan
  - go test -count=1 -run '^TestBudget$' -v ./internal/cli
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0217: the Rust guide at Rust 1.100

The Rust guide is written for 1.99; stable Rust is 1.100. This plan edits that one guide
([language guides](../specs/language-guides.md) UC7, F6 to F8, F23). It ticks no criterion.

## Steps

1. **Version.** "Written for Rust 1.99" becomes "Written for Rust 1.100".

2. **Errors gains two rows**, each tagged `(Rust 1.100)`, so a project whose `rust-version` is older
   keeps its form:

   - a cleanup one function owes when its scope ends is a `DropGuard`, not a type made only to implement
     `Drop`;
   - an error type that a trait or a generic asks for, where no error can happen, is `!`, not
     `Infallible`.

3. **Sources** gains the standard library's documentation, ranked last, which both rows rest on.

No existing row is outdated by 1.100, so none is removed.

## What the sources say

Read on 2026-12-22:

- [Rust 1.100.0](https://blog.rust-lang.org/2026/11/12/Rust-1.100.0/), 2026-11-12: `!` may be written
  as any type, `Infallible` is now an alias of it, and `DropGuard` is stable.
  [1.100.1](https://blog.rust-lang.org/2026/11/27/Rust-1.100.1/), 2026-11-27, is the current stable
  release and fixes a regression only.
- [`Infallible`](https://doc.rust-lang.org/std/convert/type.Infallible.html): `!` is preferred unless
  older Rust is targeted.
- [`DropGuard`](https://doc.rust-lang.org/std/mem/struct.DropGuard.html): for a destructor written
  inline, with `dismiss` to skip it.

Both patterns, before and after, were built with Rust 1.100.1: clippy with `-D warnings` reports neither
form, so no listed tool covers them (F6). The `DropGuard` example on the page was written afterwards and
run with Rust 1.99.1 and its `drop_guard` feature: it removes the file on an error and keeps the renamed
one.

Left out: `let Ok(v) = result` for a `Result<T, Infallible>`, which holds since an earlier release; `TryFrom`
with an error that cannot happen, which clippy reports (`infallible_try_from`); custom allocators and
`conjure_zst`, which few projects write; Cargo's unused-dependency warning and `min-publish-age`,
which are a tool's report and a project's setting.

F11's table gains the standard library's documentation as the Rust guide's third source, in the commit that
adds this plan.

## Expected size

No product code. The guide gains 3 lines and changes 1, before the formatter widens the table.

## Risks

- nixpkgs still holds Rust 1.99.1, so no check of koryph's compiles the rows at 1.100.
