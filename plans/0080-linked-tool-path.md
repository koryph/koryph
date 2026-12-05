---
issue: none
spec: specs/engine.md
status: approved
size: 8
files:
  - flake.nix
  - cmd/koryph/main.go
verify:
  - make lint
  - make test
  - make package
  - nix build --no-link --rebuild .#koryph
  - out=$(nix build --no-link --print-out-paths .#koryph) && test "$(ls -A "$out/bin")" = koryph && two=$(head -c 2 "$out/bin/koryph") && test -n "$two" && test "$two" != '#!'
  - out=$(nix build --no-link --print-out-paths .#koryph) && env -i PATH=/usr/bin:/bin HOME="$HOME" "$out/bin/koryph" doctor | grep -q '^ok *tool:gitleaks'
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0080: the tools' path is linked into the binary

The compiled wrapper of [0079](0079-binary-wrapper.md) is not reproducible on macOS: each
build gives it another identifier, so two builds of one commit differ and
`nix build --rebuild` fails ([spec](../specs/engine.md), N7, AC18; found by the release
plan's verify). The Go binary itself is identical in both builds.

## Steps

```mermaid
flowchart LR
  F[flake: the tools' directories<br/>as a linker flag] --> B[koryph binary]
  B -->|at start| P[PATH = the tools' directories,<br/>then the caller's PATH]
```

1. **`flake.nix`** drops the wrapper and passes the tools' directories to the Go linker as
   one more variable, for the package and the dev shell's build alike. `bin/` holds the one
   Go binary.
2. **`cmd/koryph/main.go`** puts those directories in front of `PATH` when the variable is
   set, before any command runs, as the wrapper did. An unset or empty `PATH` becomes the
   directories alone, with no empty entry, which would name the current directory; a `PATH`
   that already starts with them is left alone. A binary built without the flag, as
   `go test` builds it, leaves `PATH` alone.

## Expected size

About 8 lines of product code: the variable, the lines that set `PATH`, their imports and
the linker flag.

## Risks

- **`go test` does not cover the three lines**: they run only in the flake's build. The
  sixth verify line runs the package's `koryph doctor` with the system's `PATH` alone and
  requires that it finds the secret scanner, which is in no system directory.
- **A copy of the directories further back in `PATH`** is not moved to the front, as the
  wrapper moved it: the directories are added in front again.
