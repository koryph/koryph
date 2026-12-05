---
issue: none
spec: specs/engine.md
status: approved
size: 30
files:
  - AGENTS.md
  - koryph.toml
  - .claude/settings.json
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

## Before the implementer starts, the owner

writes the deny rules for `approve`, `merge` and `push` back into `.claude/settings.json` in
this plan's worktree: the twelve of the shipped baseline, in their `koryph` and `make`
spellings, and the project's four for `make <variables> approve` and `merge`. The implementer
commits that file as the owner left it and never edits it.

## Steps

```mermaid
flowchart LR
  A[clean audit of main] --> P[this plan: version, delegation ends]
  P --> O[owner: koryph release 0.1.0<br/>signed tag, pushed]
  O --> N[next plan: the dev shell takes<br/>koryph at the tag, AC10]
```

1. **`VERSION`** is `0.1.0` already ([0077](0077-first-version.md)): koryph has no earlier
   release.

2. **`AGENTS.md`** loses its Delegation section and the rule about the review rules in force
   until the cutover: every agent is again bound by the shared rule on approving, merging
   and pushing.

3. **`koryph.toml`** loses its `[autonomy]` table: `approve`, `merge` and `push` are the
   owner's again, and `koryph doctor` requires their deny rules, which the owner's change to
   `.claude/settings.json` holds.

4. **`README.md`**'s status says `v0.1.0` is the engine's first release: the page ships in
   the tag, where "no release exists" would be false.

5. **`specs/engine.md`** drops `**Status:** planned` from its first line and ticks each
   criterion the audit recorded as met; a criterion it did not record as met stays open with
   one line saying what is missing.

6. **Release evidence**, recorded in the review note, for the criteria only the package
   can show. `nix build --no-link --rebuild .#koryph` rebuilds the package and compares it
   with the first build (N7). The owner runs the fresh-project check, since `koryph setup`
   is the owner's: a scratch clone holds this branch rebased onto `main`, as the merge
   rebases it; a throwaway project's flake takes that commit as its input; and in a fresh
   clone of the project the first dev-shell entry writes `.koryph/`, `koryph setup` enables
   the hooks, `git status` is clean and a second run of either changes nothing (AC1). The
   note names the branch commit, `main`'s and the rebased tree. The merge adds the done
   commit, so the provenance of the released commit (AC18) is the owner's check below. AC5
   needs a second release tag and AC10 the plan after this tag.

## After the merge, the owner

1. runs `koryph doctor`: with the steps the owner's again, it checks the restored rules;
2. runs `koryph push`: a release refuses while `origin` is behind `main`;
3. builds the package from `main`'s tip and keeps what its `koryph version` prints: every
   field AC18 names, with that commit;
4. runs `koryph release 0.1.0`: a released tag is never moved;
5. checks that the tag on `origin` is signed and names that commit, and that the package
   built from the tag prints the same `koryph version`. The plan after the tag records both
   outputs.

### The published history

The owner rewrote the history on 2026-12-04, so that no commit names a consuming project,
and removed the three tags of the shell version: koryph's first release is `v0.1.0`.

- In every file, commit message and tag message the names were replaced and each cited
  commit id re-pointed. The 118 signed commits, approvals and done commits, were signed
  again by the owner. Authors, dates and subjects are unchanged.
- Checked afterwards: no object reachable from `origin`'s `main` names it, the same commits
  are signed by the same key, and `origin` holds `main` and nothing else.
- The owner deleted the repository at the hosting service and created it again, and `main`
  went to it as a first push through the hook: the old commits are no longer served by
  their ids.

A mirror backup outside the repository keeps the old history, its review notes and every
branch. Unmerged branches are rebuilt on the rewritten `main`.

The plan after the tag sets the flake input to it, removes the planned mark from the install
page and checks AC10.

## Expected size

About 30 lines added, 16 of them the restored rules; about 20 removed.

## Risks

- **A tag on an unaudited tree.** The third audit, of the self-hosted `main`, found five
  gating findings: two in this plan's steps, the package's shell launcher, and two stale
  pages. Its verification passed with none open at `79f34e3`. This plan's own verify then
  found the compiled wrapper that replaced the launcher not reproducible;
  [0080](0080-linked-tool-path.md) removed it, with its own review. The owner reads this
  before approving.
