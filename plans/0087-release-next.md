---
issue: none
spec: specs/releases.md
status: approved
size: 100
files:
  - internal/engine/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0087: `koryph release next`

koryph calculates a project's next version and its release notes from the commit subjects,
or checks the version the owner names, and changes nothing
([spec](../specs/releases.md), UC1 steps 1 and 2 with 1a, 2a and 2b, F1, AC2, AC5). First of
the release workflow's plans: `koryph release publish`, then `koryph release init` with the
workflow file, then the pages a consumer reads.

## Steps

```mermaid
flowchart TD
  N[koryph release next, version optional] --> T[release tags merged into HEAD]
  T --> G{version named?}
  G -- yes --> C{a semantic version, greater than<br/>every release tag, not tagged?}
  G -- no --> L{a release that is<br/>not a pre-release?}
  L -- none --> R[refused: name a version]
  L -- yes --> S[commit subjects since it:<br/>breaking, feat, fix]
  S -- none of them --> R
  S --> C
  C -- no --> R
  C -- yes --> P[prints the version and the notes]
```

1. **Version order.** Versions compare by semantic versioning's order: the three numbers,
   then a pre-release before its release, and pre-releases by their dot-separated parts
   (numbers by value and before words, words by character, fewer parts first).
   `koryph outdated` and `koryph upgrade` still read plain releases only.
2. **`koryph release next [VERSION]`** reads the tags `v<version>` merged into `HEAD` and
   the commits since the last release that is not a pre-release.
   - Without a version it calculates one from that release by the commit subjects: a
     breaking change (`!` after the type or scope, or a body line starting
     `BREAKING CHANGE:` or `BREAKING-CHANGE:`) gives the next major version, or the next
     minor one while the major number is 0; a `feat` the next minor; a `fix` the next patch;
     the largest of them counts. No such commit, or no such release: refused, saying to name
     a version.
   - A named version must be `MAJOR.MINOR.PATCH` with an optional `-pre.release` part.
   - Named or calculated, the version must be greater than every release tag, pre-releases
     included, and have no tag of its own; otherwise refused.
   - It prints `version <version>`, an empty line, and the notes in Markdown: the breaking
     changes, the features and the fixes since that release, each a list of the commits'
     descriptions with their scope and short id; other commits are left out, and with none
     to list the notes say so.
   - It writes nothing and reaches no other machine.
3. **The usage listing** names the command under `release`.
4. **Tests**, in a repository with commits made for each case: each rule of the
   calculation, alone and with a larger one beside it, below 1.0.0 and from 1.0.0; a
   repository with no release and one with no releasing commit are refused; a named version
   is taken when greater, a pre-release and the release after its own pre-release included,
   and refused when malformed, not greater or already tagged; a pre-release tag is not
   counted from, and a calculated version it exceeds is refused; the notes list each kind
   under its heading with scope and id and leave other commits out; the order of versions,
   as a table.

## Expected size

About 100 lines of product code: the order of versions (20), reading tags and commits (25),
the calculation and the checks (30), the notes (20), the listing and dispatch (5).

## Risks

- **A subject that is not a Conventional Commit**, such as a merge's, counts as no release
  and is left out of the notes.
- **This repository runs the pinned release**, so the command is exercised here by the
  tests alone until the next release.
