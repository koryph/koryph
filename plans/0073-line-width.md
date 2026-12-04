---
issue: none
spec: specs/engine.md
status: draft
size: 220
files:
  - internal/engine/*
  - cmd/koryph/*
  - flake.nix
  - assets/koryph.mk
  - assets/docs/workflow.md
  - docs/user/config.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0073: lint refuses a code line over the width, and the engine's long lines are reflowed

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
```

1. **Setting.** `lint.width`, a whole number above 0, default 120.
2. **The check.** `koryph lint` refuses when a line of a product or test file (a project
   file that no `refinement.docs` or `uncounted` glob matches, `plans/` left out) is longer
   than `lint.width` characters, a tab counting as one. The refusal names each file and
   line, with the other lint findings.
3. **Reflow.** Every line of the engine, its tests, `flake.nix` and `assets/koryph.mk` over
   120 characters is broken at a natural point: one argument, operand or case per line, a
   long message split at a clause. No behaviour, message text, test name or assertion
   changes, and `make fmt` leaves the result as it is.
4. **Pages**: the key in `docs/user/config.md`; the check in `assets/docs/workflow.md`'s
   guard rails.
5. **Tests**: a line of 121 characters in a product file and in a test file is refused,
   naming file and line; 120 passes; a tab counts as one; a doc file, an uncounted file and
   a plan are not checked; a changed `lint.width` moves the limit; a width of 0 is refused.

## Expected size

About 220 lines of product code by the gate's count, which counts each reflowed line as
added: about 15 for the check and about 85 long product lines becoming about 200. The tests'
165 long lines and the new tests are not counted.

## Risks

- **A reflow can change behaviour** where a split string gains or loses a space: the tests
  that assert each message's exact text are the check, and the reviewer reads every split.
- **A line that cannot be broken**, such as a long address, is met by naming its file in
  `uncounted` or raising `lint.width`.
- **A tab counts as one character**, so a deeply indented line shows wider than it counts.
