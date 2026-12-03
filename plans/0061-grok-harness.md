---
issue: none
spec: specs/engine.md
status: draft
size: 45
files:
  - internal/engine/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0061: Grok Build as a harness

Follows [0060](0060-main-branch-name.md) and precedes the [cutover](0052-engine-cutover.md):
a user may list `grok` beside `claude` and `codex` ([spec](../specs/engine.md), Harnesses are
the user's, AC11).

## Steps

```mermaid
flowchart LR
  S[user's settings:<br/>harnesses lists grok,<br/>a grok table, roles] --> R[koryph role ROLE]
  R -->|write: false| A[grok --sandbox read-only<br/>--model M --single PROMPT]
  R -->|write: true| B[grok --sandbox workspace<br/>--model M --single PROMPT]
```

1. **`grok` is a known harness**: the `harnesses` list accepts it, a `[grok]` table gives its
   tiers' and roles' models like the other two, and `[roles]` may name it. The refusal of an
   unknown name lists the three.
2. **`koryph role <role>`** for a role in `grok` prints `grok --sandbox read-only` for a role
   that may not write and `grok --sandbox workspace` for one that may, `--model <model>` when
   the settings name one, then `--single` and the same quoted prompt as Codex. The sandbox
   is Grok's own, enforced by the operating system.
3. **Nothing is written** for Grok, at entry or in its home, and doctor has no check of its
   own for it; the level of a review counts it like any harness.
4. **Tests**: with only `grok` listed every role's command is a `grok` line, the reviewer's
   and auditor's with the read-only sandbox and the implementer's with `workspace`, and no
   file is written; a role's own model reaches the line; the reviewer in `grok` and the
   implementer in `claude` give `harness`; an unknown harness is refused naming the three.
5. **Measurement.** The record gives the product lines added and the running total.

## Expected size

About 45 lines added: product code about 15, tests about 30.

## Risks

- **Grok goes on without its sandbox** when the operating system cannot apply a built-in
  profile, with a warning: a known limit of that harness, stated in the record.
- **Grok's project files** (`.grok/agents/`) could carry a role as Claude Code's do; its
  documented keys set no model and no write limit, so the command line carries both.
