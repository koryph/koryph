---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - CLAUDE.md
  - specs/project-assets.md
verify:
  - test "$(grep '^[[:blank:]]*@' CLAUDE.md)" = '@AGENTS.md'
  - tr -s '\n' ' ' <specs/project-assets.md | grep -qF '`CLAUDE.md` imports `AGENTS.md`'
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0097: Claude Code roles read the shared rules once

`koryph role` composes the shared rules (`.koryph/AGENTS.md`) into every role's start and leaves
the project's own `AGENTS.md` to the harness ([engine](../specs/engine.md) F10, AC11). This
repository's `CLAUDE.md` imports both pages, so a Claude Code role reads the shared rules, 797
words, twice. Every release since v0.2.0 composes roles, and this checkout's dev shell runs
v0.3.0: `koryph brief implementer` prints the shared rules as its first block,
`<shared-rules path=".koryph/AGENTS.md">`.

**Order:** none left. Plan 0096 is done, the dev shell moved to v0.3.0, and plans have been
approved and merged with it, with `make doctor` reporting the installation OK. The owner chose
to drop the import: `AGENTS.md` already tells a session without a role to read
`.koryph/AGENTS.md` first, and [install](../docs/user/install.md) already gives a project's
`CLAUDE.md` as `@AGENTS.md` alone.

```mermaid
flowchart LR
  R[koryph role] -->|composes| S[shared rules]
  C[CLAUDE.md] -->|imports| A[AGENTS.md]
  A -->|points at| S
```

## Steps

1. **`CLAUDE.md`**: remove the line `@.koryph/AGENTS.md`; the SPDX header and `@AGENTS.md`
   stay.
2. **`specs/project-assets.md`**: "`CLAUDE.md` imports both" becomes "`CLAUDE.md` imports
   `AGENTS.md`", matching install.

## Expected size

One line removed; `*.md` counts as docs, so no product line. `size: 1` because approval
refuses 0.

## Risks

- **A session without a role** (the owner's own Claude Code session in this checkout) no
  longer has the shared rules loaded from the start; it reads them by the pointer in
  `AGENTS.md`, which it may skip. The owner accepted this.
- **Other harnesses** are unchanged: Codex and Grok read `AGENTS.md` and never imported the
  shared rules.
