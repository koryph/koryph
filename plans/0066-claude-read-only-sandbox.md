---
issue: none
spec: specs/engine.md
status: approved
size: 35
files:
  - internal/engine/*
  - docs/user/config.md
  - docs/dev/security.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0066: Claude's read-only roles cannot write to the project

Follows [0065](0065-conformance-fixes.md): the reviewer and the auditor in Claude Code have
no edit tools but keep the shell, which can write, so AC11 of the
[spec](../specs/engine.md) is met for Codex and Grok and not for Claude.

## Steps

```mermaid
flowchart LR
  R[koryph role reviewer<br/>or auditor, harness claude] --> C[claude --agent koryph-role<br/>--settings: sandbox on, no unsandboxed commands,<br/>writes denied in the clone]
  C --> S[shell commands read, diff and test;<br/>a write or a commit in the clone fails]
```

1. **The command `koryph role` prints** for a role that does not write, in Claude Code,
   carries `--settings` with the session sandbox enabled, failing when the sandbox is
   unavailable, no unsandboxed commands, and writes denied to the clone's top directory and
   its git directory (a worktree's commits land in the common git directory). Roles that
   write get the command as now.
2. **The pages**: the config page shows the command; the security page's known limit about
   Claude's read-only roles keeping the shell goes, replaced by what remains (the sandbox is
   the session's: a reviewer started as a sub-agent of a writing session is not sandboxed).
3. **Tests**: the reviewer's and the auditor's command for Claude carries the settings with
   both paths, in a clone and in a worktree; the implementer's does not.
4. **Measurement.** The record gives the product lines added and the running total, and the
   result of one run of the printed command in a throwaway clone: a write and a commit there
   fail, a read, `git status` and a write to the temporary directory succeed.

## Expected size

About 35 lines added: product code about 8, tests about 20, pages about 7.

## Risks

- **The settings are Claude Code's**: a release of it that renames a key leaves the command
  failing closed, since the sandbox must be available. Measured with Claude Code 2.1 on
  aarch64-darwin: an absolute path in `sandbox.filesystem.denyWrite` denies `touch` and
  `git commit` in the clone and leaves reads, `git status` and temporary files working.
