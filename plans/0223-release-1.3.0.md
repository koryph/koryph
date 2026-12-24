---
issue: none
spec: specs/credentials.md
status: approved
size: 8
files:
  - VERSION
  - assets/docs/credentials.md
  - docs/user/install.md
  - internal/job/use.go
  - internal/cli/use_test.go
skills: []
verify:
  - make lint
  - make site-build
  - v=$(cat VERSION) && test "$v" = 1.3.0 && grep -Fqx "koryph $v" docs/user/install.md
  - go test -count=1 -run 'TestUse|TestBudget|TestRole|TestVersion|TestRelease|TestNoSkillShipped' ./internal/cli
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
3. **`internal/job/use.go`**, found by the release audit: with a `read` vault, the tool runs with the action's credential
   names in its environment, first as references, then as the values read so far. AWS's tool then takes
   `AWS_ACCESS_KEY_ID` for its own sign-in and fails. `readScript` takes every such name out of the environment before
   the first read and exports them all after the last. `TestUseValue` checks that the reader sees none of them.
4. **`docs/user/install.md`**, "Update": from 1.3.0 the shared rules send agents to `koryph use` for every credential, so
   an owner whose agents were given another way defines an action first.

## Sources

Proton Pass CLI's pages on personal access tokens, login and configuration, and 1Password's on service accounts, read on
2026-12-24. The owner has used limited vault access before and reports that it works.

## Expected size

One product line in `VERSION`, about seven in `internal/job/use.go`.

## Risks

- The review of this plan's branch is also the release audit of what `main` gained since `v1.2.0`.
