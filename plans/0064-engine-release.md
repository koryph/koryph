---
issue: none
spec: specs/engine.md
status: draft
size: 30
files:
  - VERSION
  - AGENTS.md
  - koryph.toml
  - README.md
  - specs/engine.md
verify:
  - make lint
  - make test
  - make package
  - nix build --no-link --rebuild .#koryph
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0064: The engine's first release

Follows [self-hosting](0054-engine-self-hosting.md) and a clean
[release audit](../assets/docs/review.md#releases): `main` becomes the tree the owner tags as
the engine's first release ([spec](../specs/engine.md), AC10, AC13, AC15, AC18).

The owner approves and merges this plan: it removes the Delegation section of `AGENTS.md`,
which the coordinator never changes.

## Steps

```mermaid
flowchart LR
  A[clean audit of main] --> P[this plan: version, delegation ends]
  P --> O[owner: koryph release 0.4.0<br/>signed tag, pushed]
  O --> H[owner: publication<br/>history without a consuming project]
  H --> N[next plan: the dev shell takes<br/>koryph at the tag, AC10]
```

1. **`VERSION`** is `0.4.0`.

2. **`AGENTS.md`** loses its Delegation section and the rule about the review rules in force
   until the cutover: every agent is again bound by the shared rule on approving, merging
   and pushing.

3. **`koryph.toml`** loses its `[autonomy]` table: `approve`, `merge` and `push` are the
   owner's again, and `koryph doctor` requires their deny rules.

4. **`README.md`**'s status says the engine is released at `v0.4.0`.

5. **`specs/engine.md`** drops `**Status:** planned` from its first line and ticks each
   criterion the audit recorded as met; a criterion it did not record as met stays open with
   one line saying what is missing.

6. **Release evidence**, recorded in the review note, for the criteria only the package can
   show: `nix build --no-link --rebuild .#koryph` rebuilds the package and compares it with
   the first build (N7, AC18); `koryph version` of that package prints every field AC18
   names; and in a throwaway project whose flake takes this commit as its input, the first
   dev-shell entry writes `.koryph/`, `koryph setup` enables the hooks, `git status` is
   clean and a second run of either changes nothing (AC1). AC5 is checked by the plan after
   the tag, which moves a pin.

## After the merge, the owner

- adds the deny rules for `approve`, `merge` and `push` back to `.claude/settings.json`;
- runs `koryph release 0.4.0`;
- publishes the repository with a history that names no consuming project (AC13).

### Publication order

Measured on `main` on 2026-12-04: 16 of 589 commits name a consuming project (4 in their
message, 15 in their diff), the newest from 2026-12-03, and no file of the tree does. The
older tags are part of that history.

```mermaid
flowchart LR
  T[release tree on main] --> R[a new root commit of that tree,<br/>signed by the owner]
  R --> P[origin's main replaced by it:<br/>a first push, which the guard allows]
  P --> G[koryph release 0.4.0<br/>tags the new root]
```

Suggested, for the owner to decide: publish from a new root commit and tag that.
Rewriting the 16 commits in place would change the id of every later commit, so their
signatures and the `Base:` ids in the done records would no longer hold. With a new root the
approvals and review records before the release stay in the private history, and the public
record (N8) starts at the release.

The plan after the tag sets the flake input to it, removes the planned mark from the install
page and checks AC10.

## Expected size

About 30 lines added; about 20 removed.

## Risks

- **A tag on an unaudited tree.** The audit's verdict is in the done commit of its last fix
  plan; the owner reads it before approving this one.
