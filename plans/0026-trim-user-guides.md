---
issue: none
spec: none
status: approved
size: 30
files:
  - assets/docs/compute.md
  - docs/user/README.md
  - docs/user/install.md
  - docs/user/review.md
  - docs/user/troubleshooting.md
verify:
  - make lint
  - make test-workflow
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0026: Trim the user guides

From the v0.1.0 audit. Keep every command, prerequisite and recovery step; cut prose that
repeats the tool's own output or another page. Fixes the release signing commands.

## Steps

1. **`docs/user/install.md`:** the tag commands work with an SSH signing key and git's default
   signing format: `git -c gpg.format=ssh tag -s …` to sign, and
   `git -c gpg.ssh.allowedSignersFile=trust/approvers tag -v …` to verify. Drop the setup prose
   that `koryph init` already prints.
2. **`docs/user/review.md`:** summarise the card (it labels its own lines); shorten the note and
   editor instructions. Keep the size exclusions, how long notes live, and each view's command.
3. **`docs/user/troubleshooting.md`:** condense doctor output and refusal instructions; drop the
   claim of a primary-checkout rebase check, which 0020 removed.
4. **`assets/docs/compute.md`:** drop the diagram that repeats the bundle description; shorten
   the prose and known limits. Keep the pool format, targets, host rules and lock behaviour.
5. **`docs/user/README.md`:** drop the introductory sentence.

## Expected size

About 30 lines added, 87 removed.

## Risks

None; docs only, plus the installed compute guide.
