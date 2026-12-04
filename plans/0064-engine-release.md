---
issue: none
spec: specs/engine.md
status: draft
size: 30
files:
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
  H[owner: an origin that holds<br/>only the rewritten history] --> O[owner: koryph release 0.1.0<br/>signed tag, pushed]
  P --> H
  O --> N[next plan: the dev shell takes<br/>koryph at the tag, AC10]
```

1. **`VERSION`** is `0.1.0` already ([0077](0077-first-version.md)): koryph has no earlier
   release.

2. **`AGENTS.md`** loses its Delegation section and the rule about the review rules in force
   until the cutover: every agent is again bound by the shared rule on approving, merging
   and pushing.

3. **`koryph.toml`** loses its `[autonomy]` table: `approve`, `merge` and `push` are the
   owner's again, and `koryph doctor` requires their deny rules.

4. **`README.md`**'s status says the engine is released at `v0.1.0`.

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
- makes `origin` hold only the rewritten history, as below (AC13);
- runs `koryph release 0.1.0` there: a released tag is never moved.

### The published history

The owner rewrote the history on 2026-12-04, so that no commit names a consuming project,
and removed the three tags of the shell version: koryph's first release is `v0.1.0`.

- In every file, commit message and tag message the names were replaced and each cited
  commit id re-pointed. The 118 signed commits, approvals and done commits, were signed
  again by the owner. Authors, dates and subjects are unchanged.
- Checked afterwards: no object reachable from `origin`'s `main` names it, the same commits
  are signed by the same key, and `origin` holds `main` and nothing else.
- **Open:** the hosting service still serves the old commits by their ids until it collects
  them. Deleting the repository and creating it again, followed by a first `koryph push`,
  ends that.

A mirror backup outside the repository keeps the old history, its review notes and every
branch. Unmerged branches are rebuilt on the rewritten `main`.

The plan after the tag sets the flake input to it, removes the planned mark from the install
page and checks AC10.

## Expected size

About 30 lines added; about 20 removed.

## Risks

- **A tag on an unaudited tree.** The audit's verdict is in the done commit of its last fix
  plan; the owner reads it before approving this one.
