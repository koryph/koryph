---
issue: none
spec: specs/engine.md
status: approved
size: 90
files:
  - internal/engine/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0061: Grok Build as a harness; a missing harness is a warning

Follows [0060](0060-main-branch-name.md) and precedes the [cutover](0052-engine-cutover.md):
a user may list `grok` beside `claude` and `codex`, and koryph falls back to a harness the
user has instead of refusing a role ([spec](../specs/engine.md), Harnesses are the user's,
AC11).

## Steps

```mermaid
flowchart LR
  S[user's settings:<br/>harnesses lists grok,<br/>a grok table, roles] --> R[koryph role ROLE]
  R -->|write: false| A[grok --sandbox read-only<br/>--model M --single PROMPT]
  R -->|write: true| B[grok --sandbox workspace<br/>--model M --single PROMPT]
  R -->|the role's harness is missing| W[warning on stderr;<br/>the first harness the user lists]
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
4. **A missing harness is a warning, never a refusal.** A role runs in the harness `[roles]`
   gives it when the user lists that harness. With several harnesses and no entry, or an
   entry naming a harness the user does not list, it runs in the first harness the user
   lists, and one line on standard error names the role, the reason and the harness used.
   A name in `harnesses` that koryph does not know is left out with a warning naming the
   three, and a table of that name is not a key koryph does not read. `koryph role` still
   prints exactly one line on standard output. Only a user who lists no known harness is
   refused, naming the file and the key.
5. **Doctor and the level** follow what would run: the `harnesses` check stays `ok` and
   states each warning after the names, and a review's level is derived from the harnesses
   the two roles fall back to.
6. **Tests**: with only `grok` listed every role's command is a `grok` line, the reviewer's
   and auditor's with the read-only sandbox and the implementer's with `workspace`, and no
   file is written; a role's own model reaches the line; the reviewer in `grok` and the
   implementer in `claude` give `harness`; with two harnesses and no entry the role runs in
   the first with the warning, and its command is the only line on standard output; an entry
   naming an unlisted harness and a listed name koryph does not know each warn and fall
   back, in `koryph role`, doctor and the merge; a user listing none is refused; a misspelt
   table that names no listed harness is still refused.
7. **Measurement.** The record gives the product lines added and removed and the running
   total.

## Expected size

About 90 lines added: product code about 30 net of the refusals removed, tests about 60.

## Risks

- **A typing mistake in `harnesses` or `[roles]` now warns** where it refused: the role
  still starts, in a harness the user has, and doctor shows the warning.
- **Grok goes on without its sandbox** when the operating system cannot apply a built-in
  profile, with a warning: a known limit of that harness, stated in the record.
- **Grok's project files** (`.grok/agents/`) could carry a role as Claude Code's do; its
  documented keys set no model and no write limit, so the command line carries both.
