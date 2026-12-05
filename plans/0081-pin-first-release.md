---
issue: none
spec: specs/engine.md
status: approved
size: 4
files:
  - flake.nix
  - flake.lock
  - docs/user/install.md
  - docs/dev/architecture.md
  - specs/engine.md
verify:
  - make lint
  - make test
  - make package
  - nix develop --command koryph version | grep -q '^commit   87c27c577f11ff8a0d760134a9c8097571690fa2$'
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0081: koryph runs on its first release

koryph's dev shell takes `v0.1.0` as a flake input, so a change to the engine guards nothing
until it is released ([spec](../specs/engine.md), F7, UC15, AC10). Until now the shell ran
the `koryph` built from the tree under change.

## Before approval, the owner

makes the repository public: the input is `github:koryph/koryph/v0.1.0`, which every
contributor's machine and compute host fetches without credentials (F2).

## Steps

```mermaid
flowchart LR
  T[tag v0.1.0] -->|flake input,<br/>pinned by flake.lock| D[koryph's dev shell:<br/>released koryph on PATH]
  D --> G[hooks, make include,<br/>.koryph/ from the release]
  S[tree under change] -->|go test, make package| B[the build being changed]
```

1. **`flake.nix`** gains the input `github:koryph/koryph/v0.1.0` and puts its package in the
   dev shell in place of the build from the tree. The input keeps its own locked nixpkgs:
   the release runs as it was released. `go` still reads modules from the tree's module
   copy. **`flake.lock`** pins the input.
2. **`docs/user/install.md`**: the flake section loses `**Status:** planned`, and the
   development build's example is a build from the tree linked with only the version and
   the source hash, no longer the dev shell's.
3. **`docs/dev/architecture.md`**: koryph's repository runs on its last release; a plan
   moves the input after each release.
4. **`specs/engine.md`** ticks AC10, and AC18 with the record below, and drops their
   `Missing:` lines. Two wordings the release made false change as the owner confirmed:
   AC18's clause on the dev shell's build becomes "a development build linked with a source
   hash prints that hash and that it is a development build", and the out-of-scope line on
   package managers becomes "Package-manager builds outside Nix."

## The release's provenance (AC18)

The owner built the package at `main`'s tip before tagging, and it printed:

```text
koryph 0.1.0
commit   87c27c577f11ff8a0d760134a9c8097571690fa2
date     2026-12-05T02:31:30Z
source   nazgdhb7a76p
go       go1.27.4
system   darwin/arm64
nixpkgs  e713fda5ec9fad59317d86214b1ee646a11896ea
```

The tag `v0.1.0` on `origin` names that commit, and the package built from the tag is the
same store path and prints the same.

## Expected size

About 4 lines of product code in `flake.nix`.

## Risks

- **A change to the engine or to `assets/` takes effect here only after the next release**
  and the plan that moves the input: that is the point (UC15). `go test` and `make package`
  still build the tree.
- **A plan whose `verify:` needs an engine feature newer than the pinned release** cannot
  pass until that feature is released.
- **AC1 and AC5 stay open**: no audit has read the fresh-project record, and a second tag
  does not exist yet.
