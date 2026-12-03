---
issue: none
spec: specs/engine.md
status: draft
size: 170
files:
  - internal/engine/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0051: The release tag in Go

Follows [0050](0050-engine-remote.md): `koryph release VERSION` signs and pushes the release
tag of `main`, as `scripts/release.sh` does, so the cutover leaves no shell behind
([spec](../specs/engine.md), Network, AC3, AC7). Nothing is wired in until the cutover.

## Steps

```mermaid
flowchart TD
  R[koryph release VERSION<br/>the owner] --> C{main clean, equal to origin/main,<br/>VERSION file equal to the argument,<br/>no such tag here or on origin?}
  C -- no --> X[refused, no tag left behind]
  C -- yes --> S[signed tag vVERSION on main]
  S --> V{signature counts<br/>for trust/approvers on main?}
  V -- no --> X
  V -- yes --> Q{the owner confirms<br/>the commit?}
  Q -- no --> X
  Q -- yes --> P[git push origin the tag]
```

1. **`koryph release VERSION`** keeps the script's checks, order and wording: on `main` with a
   clean tree; `origin` reachable and `main` equal to `origin/main`; the argument equal to the
   `VERSION` file; the tag `v<VERSION>` neither here nor on `origin`; a readable signing key;
   the tag's signature verified against `trust/approvers` on `main`; the confirmation `koryph push` uses. A run that is refused or not confirmed deletes the tag it made. The tag's
   message is the version.
2. **Always the owner.** `[autonomy]` has no key for it, and a key in `trust/delegates` does
   not count.
3. **The spec** names `release` beside `push` and `remote` as a command that reaches another
   machine: the coordinator changes that sentence and AC7 on `main` before this plan is
   approved.
4. **Tests**, the suite's descriptions: release refuses off main; a change in the working
   tree; main ahead of origin/main; a version that is not `VERSION`; a wrong `CONFIRM` is
   refused and leaves no tag; with its token it pushes the tag; the tag as origin holds it
   verifies against `trust/approvers`; a tag only origin has, making no local tag; a tag only
   here; and a tag signed by a delegate's key is refused.
5. **Measurement.** The record gives the product lines added beside the shell they replace
   (`scripts/release.sh`), and the running total.

## Expected size

About 170 lines added: product code about 50, tests about 120.

## Risks

- **A release is the one step no agent may take.** The command exists for the owner; the
  harness baseline denies it in the plan that wires the engine in.
