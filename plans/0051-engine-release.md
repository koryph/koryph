---
issue: none
spec: specs/engine.md
status: approved
size: 200
files:
  - internal/engine/*
  - assets/harness/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0051: Releasing any project, by its owner

Follows [0050](0050-engine-remote.md): `koryph release <version>` signs and pushes the
release tag of `main` in any project koryph manages, and only the project's owner can
([spec](../specs/engine.md), Release, Platform permissions, AC7, AC15). It replaces
`scripts/release.sh` at the cutover.

## Steps

```mermaid
flowchart TD
  R["koryph release VERSION<br/>the project's owner"] --> C{main clean, equal to origin/main,<br/>VERSION file, if any, equal to the argument,<br/>no such tag here or on origin?}
  C -- no --> X[refused, no tag left here]
  C -- yes --> S[signed tag vVERSION on main]
  S --> V{signature counts for<br/>trust/approvers on main?}
  V -- no --> X
  V -- yes --> Q{the owner confirms<br/>the commit?}
  Q -- no --> X
  Q -- yes --> P[git push origin the tag]
  P -- the remote refuses:<br/>its permissions decide --> X
  P -- accepted --> D[released]
```

1. **`koryph release <version>`** keeps the script's checks, order and wording, made generic:
   the version is `MAJOR.MINOR.PATCH` with an optional pre-release suffix; on `main` with a
   clean tree; `origin` reachable and `main` equal to `origin/main`; when the project has a
   `VERSION` file at its top, the argument equals it; the tag `v<version>` neither here nor on
   `origin`; a readable signing key; the tag's signature verified against `trust/approvers`
   on `main`; the confirmation `koryph push` uses. The tag's message is the version. Nothing
   names koryph.
2. **Only the owner.** `[autonomy]` has no key for a release and a key in `trust/delegates`
   does not count. The harness baseline gains the deny rules for `koryph release`, which no
   setting lifts.
3. **The remote decides too.** When `origin` refuses the tag (a protected tag the user may
   not create), the command ends as a refusal carrying git's output, and the local tag is
   deleted, as after any refusal or unconfirmed run.
4. **Tests**, the suite's descriptions where one exists, in a project that is not koryph:
   release refuses off main; a change in the working tree; main ahead of origin/main; a
   version that is not `VERSION`; a project without a `VERSION` file releases the version
   given; a wrong `CONFIRM` is refused and leaves no tag; with its token it pushes the tag;
   the tag as origin holds it verifies against `trust/approvers`; a tag only origin has,
   making no local tag; a tag only here; a tag signed by a delegate's key is refused; a remote
   that refuses the tag (a `pre-receive` hook in the test's bare origin) is a refusal that
   leaves no tag here; doctor fails a project whose settings lack the release deny rules even
   with every step delegated.
5. **Measurement.** The record gives the product lines added beside the shell they replace
   (`scripts/release.sh`), and the running total.

## Expected size

About 200 lines added: product code about 60, tests about 135, the baseline 2.

## Risks

- **koryph cannot see the platform's roles.** It holds no network client, so who may release
  is the trust list here and the tag protection there; the user docs written at the cutover
  say to protect `main` and `v*` tags on the platform.
