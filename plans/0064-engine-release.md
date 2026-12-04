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
- publishes the repository with a history that names no consuming project (AC13), in the
  order below;
- runs `koryph release 0.4.0` on the published history: a released tag is never moved.

### Publication order

The owner chose to rewrite the history (2026-12-04). Measured on `main` that day: 16 of 591
commits name a consuming project (4 in their message, 15 in their diff), the root among
them, and no file of the tree does. The tags `v0.1.0` to `v0.3.0` each point at a tree in
which 11 files name it, and `origin` holds the same commits and tags.

```mermaid
flowchart LR
  M[0054 and this plan merged,<br/>no approved plan left unmerged] --> C[a fresh clone]
  C --> W[rewrite: names replaced,<br/>cited commit ids re-pointed]
  W --> V[check: no commit, tree or tag names it]
  V --> P[koryph setup, koryph push<br/>to an empty remote]
  P --> G[koryph release 0.4.0<br/>tags the rewritten tip]
```

The rewrite is a script the owner keeps outside the repository; it takes the strings to
replace as input, so nothing here names them. It replaces them in every file, commit message
and tag message, keeps each author, committer and date, and re-points every commit id that a
message or a file cites.

Rehearsed on a throwaway clone of `main` on 2026-12-04:

- 591 commits and the three tags were rewritten in under a minute. Afterwards no commit
  message, diff, root tree or tag named it, and subjects, authors and dates were unchanged.
- The tip's tree changed in two cited commit ids only (`.koryph/lock.toml`, which this plan's
  predecessor deletes, and `plans/0020-trim-guards.md`); all 15 `Base:` trailers pointed at
  the rewritten commits.
- `koryph push` sent the result to an empty remote: a first push, its secrets scanned.
- The 118 signatures of the history do not survive. The engine reads a signature only on a
  plan's approval at its merge, on a done commit when it is pushed and on a release tag, so
  the unsigned commits stop nothing. Signing them again is the owner's choice and was not
  rehearsed: the script can sign each commit that carried a signature.

For the owner to decide:

- **The words that replace the name.**
- **The remote.** The pre-push guard refuses a `main` that is not a fast-forward, so the
  rewritten history goes to an empty remote, not to today's `origin`.
- **The older tags**: pushed as rewritten, or left behind.
- **Signing again**, as above.

Work continues from a fresh clone of that remote. The old clone keeps the old history, its
review notes (never pushed; three name the project) and any unmerged branch.

The plan after the tag sets the flake input to it, removes the planned mark from the install
page and checks AC10.

## Expected size

About 30 lines added; about 20 removed.

## Risks

- **A tag on an unaudited tree.** The audit's verdict is in the done commit of its last fix
  plan; the owner reads it before approving this one.
