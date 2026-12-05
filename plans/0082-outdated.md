---
issue: none
spec: specs/releases.md
status: approved
size: 45
files:
  - internal/engine/*
  - cmd/koryph/main.go
  - flake.nix
  - assets/koryph.mk
  - docs/user/install.md
  - specs/engine.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0082: `koryph outdated`

A contributor learns whether a newer koryph exists ([spec](../specs/releases.md), UC4, F7,
AC10, AC11). First of the plans for that spec.

## Steps

```mermaid
flowchart LR
  C[koryph outdated] -->|git ls-remote --tags| R[koryph's repository,<br/>the address linked at build]
  R --> T[tags v&lt;semantic version&gt;,<br/>pre-releases dropped]
  T --> P[running version, newest release,<br/>whether a newer one exists]
```

1. **`flake.nix`** links koryph's repository address into the binary as one more variable,
   and **`cmd/koryph/main.go`** hands it and the build's commit to the engine.
2. **`koryph outdated`** lists the repository's tags through `git`, keeps those of the form
   `v<MAJOR.MINOR.PATCH>`, and prints the running version, the newest release and whether a
   newer one exists. It exits 0 either way. It takes no argument and reads no project file,
   so it runs outside a repository too.
   - The repository cannot be reached: refused, saying so.
   - No address or no commit is linked, as in a build from the tree: it prints the newest
     release and that this build has no release to compare; with no address it is refused,
     saying the build names no repository.
3. **The usage listing** names the command, and **`assets/koryph.mk`** gains its target, as
   every command a person runs has one.
4. **`docs/user/install.md`**'s Update section says how to check for a newer release and its
   table of targets gains the row; **`specs/engine.md`** F9 and AC7 list the command among
   those that reach another machine.
5. **Tests**, against a local repository the test binary is linked to: a newer release is
   reported; the newest release is reported as current; pre-release and other tags are
   ignored; versions compare by number, so `v0.10.0` is newer than `v0.9.0`; an unreachable
   repository is refused; a build with no commit prints the newest release only. A
   test finds no `net/http` among the binary's dependencies.

## Expected size

About 45 lines of product code: the command, the version comparison and the two linker
variables.

## Risks

- **This repository runs the pinned release**, so `koryph outdated` is not on `PATH` here
  until the next release: the tests build the tree's binary.
- **`git ls-remote` needs no credentials for a public repository**; a private fork's build
  asks for whatever its address needs.
