---
issue: none
spec: specs/engine.md
status: draft
size: 50
files:
  - internal/engine/*
  - docs/user/config.md
  - specs/engine.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0090: a project adds to and replaces what a role is composed from

A role's instructions are koryph's pages alone ([0089](0089-role-start.md)). A project that
needs its own instructions in every workflow run, or its own version of a page, names them
in `koryph.toml` ([spec](../specs/engine.md), UC10, F25, AC28).

```toml
[instructions]
all = ["docs/dev/conventions.md"]     # every role, after the shared rules
implementer = ["docs/dev/go.md"]      # one role, after its page

[instructions.replace]                # a project page in place of an installed one
"docs/testing.md" = "docs/dev/testing.md"
"roles/auditor.md" = "docs/dev/auditor.md"
```

```mermaid
flowchart LR
  S[shared rules] --> A[all] --> F[pages read first] --> R[the role's page] --> O[the role's own] --> T[task]
  X[replace] -. swaps any installed page .-> S & F & R
```

## Steps

1. **The settings**: `[instructions]` on the main branch: `all` and each role's name are
   lists of project paths; `replace` maps an installed page's path under `.koryph/`
   (`AGENTS.md`, `roles/<role>.md`, `docs/<page>.md`) to a project path. Any other key is
   refused as unknown keys are.
2. **Composition**: the instructions of 0089 take each `all` page after the shared rules and
   each of the role's pages after its page, each in a `<page>` tag with its project path and
   read as the checkout holds it. A replaced page's text comes from its replacement, under
   the installed page's tag with a `replaced-by` attribute. A replaced role page keeps
   koryph's front matter; its `Read first:` list is the replacement's.
3. **Refusals**: `koryph brief`, `agents` and `role` refuse an entry whose project path is
   not a tracked file, or whose `replace` key is not an installed page, naming the entry.
4. **Doctor** prints one line for each addition and each replacement, and `FAIL` for an
   entry step 3 refuses.
5. **The user's page** (`docs/user/config.md`): the table, the order, what a replacement
   keeps, and that the project's `AGENTS.md` remains the place for rules every harness loads
   by itself.
6. **Tests**: with a table on the main branch a role's instructions hold each `all` page and
   its own pages once, in order, and no other role's; a replaced shared-rules page, role
   page and read-first page each give the replacement's text and not the installed text; a
   replaced role page keeps its tier and tools, and its replacement's `Read first:` list
   decides the pages; an untracked path and an unknown installed page are refused, naming
   the entry; doctor lists and fails as step 4 says; a table on the plan's branch alone
   changes nothing.
7. **The spec**: tick AC28.

## Expected size

About 50 lines of product code: the settings (10), composition (20), the refusals (10),
doctor (10).

## Risks

- **A replacement can drop a rule** of the shared rules or of a role. The guards in the hooks
  hold whatever a page says, `koryph doctor` lists every replacement, and changing
  `koryph.toml` takes an approver's key.
- **Additions count against the 120,000-byte limit** of `koryph agents` on a role that
  starts others.
- **A project page changed on a plan's branch** reaches the roles started in that worktree
  before review, as the project's `AGENTS.md` does.
