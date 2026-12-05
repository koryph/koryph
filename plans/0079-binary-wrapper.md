---
issue: none
spec: specs/engine.md
status: approved
size: 2
files:
  - flake.nix
verify:
  - make lint
  - make test
  - make package
  - out=$(nix build --no-link --print-out-paths .#koryph) && two=$(head -c 2 "$out/bin/koryph") && test -n "$two" && test "$two" != '#!'
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0079: the package ships no shell launcher

The package's `bin/koryph` is a shell script that sets `PATH` and starts the Go binary, so a
shell script ships that is not the remote job script ([spec](../specs/engine.md), F1, AC9;
found by the release audit).

## Steps

1. **`flake.nix`** wraps the binary with nixpkgs' binary wrapper instead of its shell one:
   the same `PATH` prefix, and `bin/koryph` is a compiled program.

## Expected size

One line changed.

## Risks

- **The verify line reads only the first two bytes** of `bin/koryph`: enough to tell a script
  from a program. It fails when the build or the read fails.
