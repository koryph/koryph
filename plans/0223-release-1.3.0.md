---
issue: none
spec: specs/credentials.md
status: approved
size: 1
files:
  - VERSION
  - assets/docs/credentials.md
  - docs/user/install.md
skills: []
verify:
  - make lint
  - make site-build
  - v=$(cat VERSION) && test "$v" = 1.3.0 && grep -Fqx "koryph $v" docs/user/install.md
  - go test -count=1 -run 'TestUseExamples|TestBudget|TestRole|TestVersion|TestRelease|TestNoSkillShipped' ./internal/cli
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0223: the release 1.3.0

The release brings `koryph use` and the credentials page. Before it, the page says how to give an agent's vault tool
limited access. Spec: credentials F5, and its known limit that only the vault bounds what an agent could reach.

## Steps

1. **`assets/docs/credentials.md`**: after "Connecting a vault", a short part on limited access for Proton Pass:
   - a personal access token with the viewer role on one vault and an end date, with the two commands that make it; the
     block is `text`, as `TestUseExamples` runs each `sh` block;
   - the token is shown once and belongs in the system's keychain;
   - a sign-in with it lasts two hours, so `run` may name a script of the user's that signs in again when needed, with
     a session directory of its own, and then runs the vault's tool. koryph's own project has not tried that script,
     and the page says so.
     One line names 1Password's service accounts for the same purpose.
2. **`VERSION`** is 1.3.0, and so is the example of a development build in `docs/user/install.md`.

## Sources

Proton Pass CLI's pages on personal access tokens, login and configuration, and 1Password's on service accounts, read on
2026-12-24. The owner has used limited vault access before and reports that it works.

## Expected size

One product line, in `VERSION`.

## Risks

- The review of this plan's branch is also the release audit of what `main` gained since `v1.2.0`.
