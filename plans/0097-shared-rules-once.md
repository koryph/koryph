---
issue: none
spec: specs/engine.md
status: draft
size: 1
files:
  - CLAUDE.md
verify:
  - make lint
  - make test
  - make doctor
  - grep -qx '@AGENTS.md' CLAUDE.md && ! grep -q '\.koryph/AGENTS' CLAUDE.md
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0097: Claude Code roles read the shared rules once

`koryph role` composes the shared rules (`.koryph/AGENTS.md`) into every role's start and leaves
the project's own `AGENTS.md` to the harness ([engine](../specs/engine.md) F10). This
repository's `CLAUDE.md` imports both pages, so a Claude Code role reads the shared rules twice,
about 1,200 tokens. This is so from the first release that composes roles; the pinned v0.1.0
in this checkout's dev shell does not compose them.

**Order:** plan 0096 finishes first. Then the owner releases, `koryph upgrade` moves this
checkout's dev shell to that release, and the new version is used here for real (doctor clean,
a role started, a plan taken through approve and merge with it). Only then is this plan
approved. The owner chose to drop the import: `AGENTS.md` already tells a session
without a role to read `.koryph/AGENTS.md` first.

```mermaid
flowchart LR
  R[koryph role] -->|composes| S[shared rules]
  C[CLAUDE.md] -->|imports| A[AGENTS.md]
  A -->|points at| S
```

## Steps

1. **`CLAUDE.md`**: remove the line `@.koryph/AGENTS.md`; the SPDX header and `@AGENTS.md`
   stay.

## Expected size

One line removed; `*.md` counts as docs, so no product line. `size: 1` because approval
refuses 0.

## Risks

- **A session without a role** (the owner's own Claude Code session in this checkout) no
  longer has the shared rules loaded from the start; it reads them by the pointer in
  `AGENTS.md`, which it may skip. The owner accepted this.
- **Built too early**, under v0.1.0, it would leave Claude Code roles with no shared rules
  loaded: the approval waits for the upgrade.
- **Other harnesses** are unchanged: Codex and Grok read `AGENTS.md` and never imported the
  shared rules.
