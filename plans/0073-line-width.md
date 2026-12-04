---
issue: none
spec: specs/engine.md
status: approved
size: 470
files:
  - internal/engine/*
  - cmd/koryph/*
  - flake.nix
  - koryph.toml
  - assets/koryph.mk
  - assets/docs/workflow.md
  - docs/user/config.md
  - docs/dev/testing.md
verify:
  - make lint
  - make test
  - test -z "$(golines -m 120 -t 1 --base-formatter gofmt -l internal cmd)"
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0073: lint refuses a code line over the width, and a formatter reflows the engine's

Follows [0072](0072-product-ceiling-warning.md). While size counted every line, statements
were packed onto long lines to meet it: about 250 lines of the engine and its tests are over
120 characters ([spec](../specs/engine.md), Width, AC25).

## Steps

```mermaid
flowchart LR
  F[project files] --> G{docs or uncounted glob,<br/>or under plans/?}
  G -->|yes| S[not checked]
  G -->|no: product or test code| W{a line over lint.width<br/>characters?}
  W -->|yes| R[koryph lint refuses,<br/>naming file and line]
  W -->|no| O[ok]
  M[make fmt in this repository] -->|golines at 120, then gofmt| F
```

1. **The formatter owns line breaks here.** The dev shell gains `golines`, and this
   repository's `koryph.toml` formats `*.go` with it at 120 characters, a tab counting as
   one, over `gofmt`: `write` rewrites, `check` fails when it would change a file. The first
   commit is that tool's output on the engine and its tests and nothing else, so a reviewer
   can run it on `main` and compare.
2. **What the tool leaves.** It breaks no string and no comment: the lines still over 120
   (13 of product, 35 of tests when this was planned), and the one each in `flake.nix` and
   `assets/koryph.mk`, are split by hand at a clause, in a second commit. No behaviour,
   message text, test name or assertion changes, and the formatter leaves the result as it
   is.
3. **Setting.** `lint.width`, a whole number above 0, default 120.
4. **The check.** `koryph lint` refuses when a line of a product or test file (a project
   file that no `refinement.docs` or `uncounted` glob matches, `plans/` left out) is longer
   than `lint.width` characters, a tab counting as one. The refusal names each file and
   line, with the other lint findings.
5. **This repository's `koryph.toml`** also sets `ceiling = 10000`.
6. **Pages**: the key in `docs/user/config.md`; the check in `assets/docs/workflow.md`'s
   guard rails; the Go formatter in `docs/dev/testing.md`.
7. **Tests**: a line of 121 characters in a product file and in a test file is refused,
   naming file and line; 120 passes; a tab counts as one; a doc file, an uncounted file and
   a plan are not checked; a changed `lint.width` moves the limit; a width of 0 is refused.

## Expected size

About 470 lines of product code by the gate's count, which counts each reflowed line as
added: 398 from the tool, measured on `main`, about 30 for the hand splits, about 35 for the
check and its setting, and the rest in `flake.nix`, `koryph.toml` and `assets/koryph.mk`.
The tool adds about 980 lines to the tests, which the size does not count. The product total
rises by about 360, to about 3,170.

## Risks

- **The settings in force during the work are those on `main`**, so `make fmt` and
  `make lint` use `gofmt` alone until this merges; the third `verify:` command runs the new
  formatter's check directly.
- **A hand split can change a message** where a split string gains or loses a space: the
  tests that assert each message's exact text are the check, and the reviewer reads every
  split.
- **A line that cannot be broken**, such as a long address, is met by naming its file in
  `uncounted` or raising `lint.width`.
- **A tab counts as one character**, so a deeply indented line shows wider than it counts.
