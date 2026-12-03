---
issue: none
spec: specs/engine.md
status: approved
size: 250
files:
  - internal/engine/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0049: Formatting and the docs index in Go

Follows [0048](0048-engine-refinement-settings.md): `koryph fmt` formats, `koryph lint` checks
formatting and the docs index, and the pre-commit check refuses staged files that are not
formatted ([spec](../specs/engine.md), AC3). Nothing is wired in until the cutover.

## Steps

```mermaid
flowchart TD
  F[files: the arguments, else tracked<br/>and new files; .koryph/ skipped] --> K{kind}
  K -- "*.sh or a shell shebang" --> S[shfmt]
  K -- "*.nix" --> N[nixfmt]
  K -- "*.md" --> M[mdformat]
  K -- "a [[format]] glob on main" --> P[the entry's check or write command]
  W[koryph fmt] -- write --> F
  L[koryph lint] -- check --> F
  L --> I[docs index: every page under docs/<br/>is linked from its directory's README.md]
  H[pre-commit] -- "check, on the staged content" --> F
```

1. **`[[format]]`** on `main` (`glob`, `check`, `write`; all three required) names the
   command lists a project adds; the three built-in kinds keep v0.3.0's commands and options.
2. **`koryph fmt [FILE...]`** writes; **`koryph lint`** checks every tracked and new file and
   ends with one line naming `koryph fmt` when a file is not formatted. A path under
   `.koryph/` is never checked or written. A formatter that is not on `PATH` is a refusal
   naming it.
3. **The docs index.** `koryph lint` also fails when a page under `docs/` is not linked from
   the `README.md` beside it, or a directory's `README.md` from its parent's; links inside
   code are not links. Without `docs/` there is nothing to check.
4. **Pre-commit** runs the check on the staged content of the staged files, exported to a
   temporary directory, so an unformatted index is refused whatever the working tree holds
   (next step: `koryph fmt`, then stage the result).
5. **Tests**, the suite's descriptions: format check judges what is staged, not the working
   tree; a `[[format]]` entry makes the hook refuse an unformatted file of its glob; a
   `koryph.toml` in the working tree or on a plan branch changes neither the commit rules nor
   the formatters; the check finds an unformatted project file and ignores one under
   `.koryph/`, which the write leaves as it is; lint refuses an unlisted docs page and a real
   link satisfies the index.
6. **Measurement.** The record gives the product lines added beside the shell they replace
   (`fmt.sh`, `docs-index.sh`, the format step of the pre-commit hook), and the running total.

## Expected size

About 250 lines added: product code about 130, tests about 120.

## Risks

- **The tests run the real formatters** from the pinned toolchain; a formatter upgrade that
  changes its output changes what the fixtures must hold.
