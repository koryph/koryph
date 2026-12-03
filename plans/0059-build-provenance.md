---
issue: none
spec: specs/engine.md
status: approved
size: 70
files:
  - flake.nix
  - cmd/koryph/main.go
  - internal/engine/*
verify:
  - make lint
  - make test
  - make package
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0059: Where a binary came from

Follows [0056](0056-engine-on-path.md) and precedes [0057](0057-user-harnesses.md):
`koryph version` identifies the build exactly ([spec](../specs/engine.md), Provenance, AC18).

## Steps

```mermaid
flowchart LR
  F[flake: VERSION, commit and its date,<br/>source hash, nixpkgs revision] -->|linker flags| B[koryph binary]
  G[Go runtime: Go version,<br/>system] --> B
  B --> V[koryph version]
  B --> S[the stamp koryph enter compares:<br/>version and source hash]
```

1. **The flake** links in the version, the commit (`-dirty` when the tree had changes), the
   commit's date in UTC, the hash of the filtered source and the nixpkgs revision. The dev
   shell's build gets the version and the source hash only, so a commit still rebuilds
   nothing there; the comment on it says exactly that.
2. **`koryph version`** prints one line per fact, in a fixed order, with the Go version and
   the system from the runtime; a fact the build did not link in prints as `development build` for the commit and is left out otherwise. Nothing is read from the clone or the
   clock.
3. **The stamp** `koryph enter` and `koryph doctor` compare is the version and the source
   hash for every build, so `.koryph/` is rewritten exactly when the embedded files or the
   code could differ.
4. **Tests**: the version output of a binary built with every flag set lists each fact; one
   built with only version and source hash says `development build`; the stamp written to
   `.koryph/VERSION` is the version and the source hash.
5. **Measurement.** The record gives the lines added by file and `koryph version` of the
   package built from the merged commit.

## Expected size

About 70 lines added: `flake.nix` about 15, `main.go` about 20, the engine about 5, tests
about 30.

## Risks

- **No branch and no build time.** A flake build sees a revision, not a branch, and a clock
  would make two builds of one commit differ; the commit and its date stand in.
