---
issue: none
spec: specs/engine.md
status: approved
size: 150
files:
  - internal/engine/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0060: The main branch has the project's name for it

Follows [0058](0058-review-independence.md) and precedes the [cutover](0052-engine-cutover.md):
the engine stops assuming the main branch is called `main`
([spec](../specs/engine.md), The main branch, AC19).

## Steps

```mermaid
flowchart TD
  Q{the clone's git config<br/>has koryph.main?} -- yes --> N[that name]
  Q -- no --> O{origin/HEAD recorded?}
  O -- yes --> H[the branch it names]
  O -- no --> M[main]
  N & H & M --> U[settings are read from it;<br/>guards, messages, origin refs<br/>and the job's bundle use it]
```

1. **One lookup** replaces the constant: the clone's `koryph.main`, else the branch
   `refs/remotes/origin/HEAD` names, else `main`. It asks no remote and no platform.
2. **`koryph setup <name>`** records `koryph.main` in the clone's git config when the owner
   gives a name, and refuses a name with no such branch here. Without a name it records
   nothing.
3. **Every use** takes the name from the lookup: the settings and trust lists, the branch a
   commit may be made on directly, the merge's target, `origin/<name>` in push, release and
   the pre-push hook, and the bundle a job is sent. Messages say the name.
4. **Doctor** has a `main` check that prints the name and whether it came from the clone's
   setting, `origin/HEAD` or the default.
5. **Tests**: in a project whose origin's default branch is `trunk`, approve, a guarded
   commit, merge and push work on `trunk` and a direct commit of code on `trunk` is refused;
   `koryph setup other` makes `other` the main branch over `origin/HEAD`; a clone with
   neither uses `main`; a refusal names `trunk`, not `main`.
6. **Measurement.** The record gives the product lines added and removed and the running
   total.

## Expected size

About 150 lines added: product code about 50 net of the literals removed, tests about 100.

## Risks

- **A wrong name points every guard at another branch.** The name comes only from the
  clone's own git state, which agents may not change, and doctor shows it.
- **Pages still say `main`** as the usual name; the docs plan says once that the name is the
  project's.
