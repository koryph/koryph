---
issue: none
spec: specs/project-assets.md
status: approved
size: 120
files:
  - scripts/release.sh
  - Makefile
  - .claude/settings.json
  - assets/harness/claude/settings.json
  - specs/project-assets.md
  - tests/workflow/*
  - docs/user/install.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0013: Release koryph

The owner tags releases by hand (v0.1.0 and v0.2.0 so far): nothing checks that `main` is pushed,
that `VERSION` was bumped, or that the tag is signed by a listed key. Covers AC8 of the
[spec](../specs/project-assets.md). Comes before [0014](0014-self-host.md) and the next release.

## Why koryph, not Orca

Releasing koryph is koryph's own business.

## Steps

```mermaid
flowchart LR
  O[owner: make release V=x.y.z] --> C{main clean, equal to origin/main,<br/>VERSION = x.y.z,<br/>no tag vx.y.z yet}
  C -->|no| R[refused, names the check]
  C -->|yes| T[signed tag vx.y.z<br/>shown, confirmed]
  T --> V[verified against trust/approvers] --> P[push the tag only]
```

1. **`make release V=x.y.z`** (owner only), in koryph's `Makefile`, running `scripts/release.sh`.
   The script sources `assets/scripts/plan.sh` for its checks and confirmation, as `make push`
   uses them. It refuses, naming the check, unless:

   - `require_clean_main` passes and `main` equals `origin/main` after a fetch;
   - `VERSION` is exactly `x.y.z`;
   - no tag `vx.y.z` exists, locally or on `origin`. With the previous check, this is AC8: an
     unchanged `VERSION` names a release that already exists.

   No tests run: `make merge` ran every `verify:` on the commit `main` points at.

   It then creates an SSH-signed annotated tag `vx.y.z` on `main` ("koryph x.y.z") and verifies it
   against `trust/approvers` on `main`. It shows the tag and asks for confirmation as `make push`
   does (`confirmed`, with `CONFIRM=` and the tag's commit). It pushes only that tag. A refused
   or unconfirmed run deletes the local tag it made.

2. **Permissions.** Agents are denied `make release` and `git tag` in `.claude/settings.json`;
   `git tag` also in the harness baseline.

3. **Spec.** "Releases and self-hosting" and the first-release table say what is built:
   no `-dev` suffix, no upgrade notes, no test run at release. AC8 loses its "deferred" mark.

4. **Tests**, in a throwaway clone with a local bare `origin`:

   - each unmet condition refuses and names it: off `main`, a change in the working tree,
     `main` ahead of `origin/main`, `V` other than `VERSION`, an existing tag;
   - without a terminal and `CONFIRM` it refuses and leaves no tag; with the printed `CONFIRM`
     the tag reaches `origin` and `git tag -v` passes against `trust/approvers`.

5. **Docs.** `docs/user/install.md`: "Release (owner)" replaces the hand-tagging commands with
   `make release V=x.y.z` after the plan that sets `VERSION` is merged and pushed.

## Expected size

About 120 lines added: script about 40, tests about 50, spec and docs about 20, settings and
Makefile about 10.

## Risks

- A tag is hard to take back once projects install it. A bad release is fixed by the next
  version, never by moving the tag.
- Contributors need read access to this private repository to install the CLI.
