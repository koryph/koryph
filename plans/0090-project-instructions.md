---
issue: none
spec: specs/engine.md
status: approved
size: 90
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

1. **The settings**, on the main branch: under `[instructions]`, `all` and each role's name
   are lists of project paths, and `replace` maps an installed page a role is composed from, by its path under
   `.koryph/`, to a project path: the shared rules (`AGENTS.md`), a role's page
   (`roles/<role>.md`) or a page some role's `Read first:` list links to. A
   project path is the exact path of one tracked file, never a pattern.
2. **One check of the table**, used by `brief`, `role` and `koryph doctor`: it names every
   entry that is wrong: a key that is not `all`, a role or `replace`; a project path that is
   not a tracked file, or that the checkout cannot read; a `replace` key that is no such
   page.
3. **Composition**: the instructions of 0089 take each `all` page after the shared rules and
   each of the role's pages after its page, each in a `<page>` tag with its project path. A
   replaced page's text comes from its replacement, under the installed page's tag with a
   `replaced-by` attribute. An added page that is listed twice, in `all`, in the role's list or in both, is added
   once, at its first place; a project page that replaces two installed pages stands under
   each.
   - Project pages are read as the checkout holds them, so a role started in a plan's
     worktree gets that worktree's.
   - A relative link in a project page becomes the path from the project's top of what it
     points to.
   - A replaced role page keeps koryph's front matter; its `Read first:` list is the
     replacement's.
4. **Refusals**: `koryph brief` and `koryph role` refuse while the check of step 2 names an
   entry, and start nothing.
5. **Doctor** prints one line for each addition and each replacement, and `FAIL` naming each
   entry the check names, also for a user with no harness.
6. **The user's page** (`docs/user/config.md`): the table, the order, what a replacement
   keeps, and that the project's `AGENTS.md` remains the place for rules every harness loads
   by itself.
7. **Tests**, through `koryph role` with the stand-in harness of 0089 as well as `brief`:
   - with a table on the main branch a role's text holds each `all` page and its own pages
     once, in order, and no other role's; a page listed twice is there once;
   - a replaced shared-rules page, role page and read-first page each give the replacement's
     text and not the installed text;
   - a replaced role page keeps its tier and tools, and its replacement's `Read first:` list
     decides the pages;
   - a replacement edited in a linked worktree is what a role started there receives;
   - an unknown key, an untracked path, a pattern, a `replace` key that is no page a role is
     composed from and a tracked page deleted from the checkout are each refused, naming the entry, and no stand-in
     starts;
   - doctor lists and fails as step 5 says;
   - a table on the plan's branch alone changes nothing.
8. **The spec**: tick AC28.

## Why koryph, not Orca

Orca and the harnesses know nothing of the pages a koryph role is composed from; which project
pages join them is a setting of the project.

## Expected size

About 90 added lines of product code: the settings and their check (35), composition (30),
the refusals (10), doctor (15).

## Risks

- **A replacement can drop a rule** of the shared rules or of a role. The guards in the hooks
  hold whatever a page says, `koryph doctor` lists every replacement, and changing
  `koryph.toml` takes an approver's key.
- **Additions count against the 120,000-byte limit** of Claude Code's JSON on a role that
  starts others.
- **A project page changed on a plan's branch** reaches the roles started in that worktree
  before review, as the project's `AGENTS.md` does.
