---
issue: none
spec: specs/engine.md
status: approved
size: 150
files:
  - internal/engine/*
  - assets/roles/supervisor.md
  - docs/user/config.md
  - docs/user/install.md
  - docs/user/troubleshooting.md
  - docs/dev/security.md
  - specs/engine.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0089: koryph role starts the harness with the role's instructions and task

Every role in every harness starts on one sentence, "Read and follow
`.koryph/roles/<role>.md`.": the shared rules, the role's page, the pages it reads first and
its task are reads the model may not make, and Codex and Grok never load the shared rules at
all. `koryph role` composes them when the role is started and starts the harness with them.
Nothing composed is written to disk ([spec](../specs/engine.md), UC10, F10, F12, AC11).

```mermaid
flowchart TD
  A[shared rules] --> C[the role's instructions]
  D[pages the role reads first] --> C
  R[the role's page] --> C
  P[the plan, from the main branch] --> T[the task]
  C --> B[koryph brief ROLE PLAN:<br/>prints the text]
  T --> B
  C --> S{koryph role ROLE PLAN:<br/>anything wrong?}
  T --> S
  S -- yes --> X[refused; no harness starts]
  S -- no --> H[koryph becomes the harness:<br/>Claude Code, Codex or Grok]
```

## Steps

01. **The instructions of a role**: one function, the only source for every harness. From the
    pages the running koryph holds, in this order and each in a tag that names it
    (`<shared-rules>`, `<page path="…">`, `<role>`): the shared rules, each page the role's
    `Read first:` list links to, once, then the role's page. A page is whole but for its front
    matter and licence lines. A relative link's target becomes the path from the project's
    top of the page it points to (`.koryph/docs/review.md#verdict`), included or not; a link
    to a place in the same page is left. One opening line says that these are the role's
    instructions in full, and that the project's own `AGENTS.md` comes from the harness.
02. **The task of a plan**, in a `<task>` tag: the plan's path, status and text as the main
    branch holds them, its spec, the branch `plan/<slug>`, the worktree that has it checked
    out or that none has, and the main branch. A plan the main branch does not hold is
    refused.
03. **`koryph brief ROLE [PLAN]`** prints the instructions and, with a plan, the task after
    them. It starts nothing, writes nothing and has no make target.
04. **The roles a role starts**: a role page's front matter may list them (`starts:`); the
    supervisor's lists the implementer and the reviewer.
05. **`koryph role ROLE [PLAN]`** composes, refuses as today or as steps 1, 2 and 6 say, and
    then replaces itself with the harness (exec), so the harness has koryph's terminal,
    environment and exit status. Its arguments, with the model and the permission mechanism
    as today:
    - Codex: `codex exec --sandbox … [--model …]` and the text `brief` prints.
    - Grok: `grok --sandbox … [--model …] --single` and that text.
    - Claude Code: `claude --agents <JSON> --agent koryph-ROLE`, the read-only roles'
      `--settings` as today, and with a plan the task as the first prompt.
06. **The JSON for Claude Code** holds ROLE and each role it starts that the user's settings
    run in Claude Code: the description, the model and the tools the sub-agent files give
    today, and the role's instructions as its prompt. Over 120,000 bytes it is refused, naming
    the size: one argument of a command is limited to 128 KiB on Linux.
07. **No sub-agent files.** Dev-shell entry writes none and removes
    `.claude/agents/koryph-*.md`; `koryph doctor` loses its `roles:claude` check; the test of
    the files and of that check goes.
08. **The supervisor's page**: it starts a role with `koryph role <role> <plan>`; a Claude
    Code sub-agent gets, as its whole task, the plan's path, its worktree and its branch, and
    in a fix cycle the accepted findings.
09. **The pages that describe it**: `docs/user/config.md` (what `role` starts in each harness,
    `brief`, and that a session started another way has no koryph role);
    `docs/user/install.md` and `docs/user/troubleshooting.md` (no role files, no
    `roles:claude`); `docs/dev/security.md` (where the read-only sandbox is set).
10. **Tests**, with a stand-in for each harness on `PATH` that records its arguments:
    - for every role the instructions hold the shared rules, the role's page and each page of
      its `Read first:` list once, and no front matter, licence line or relative link;
    - the task names the plan, its spec, the branch, the main branch and the worktree, with
      and without one checked out, and holds the plan's text from the main branch when the
      checkout's differs;
    - for each role and harness the stand-in is started with the permission flags and the
      model as today and with text that holds each page's first heading once and, with a
      plan, the plan's title; the expected arguments are written in the test, not taken from
      `brief`;
    - Claude Code's JSON gives each role its instructions, model and tools; the supervisor's
      holds the implementer and the reviewer when the settings run them in Claude Code, and
      leaves out one they run elsewhere;
    - an unknown plan, an unknown role, no harness and an oversized JSON each refuse and
      start no stand-in;
    - `brief` starts no stand-in and prints the instructions and then the task: for Codex and
      Grok the one text the stand-in received; for Claude Code the prompt of ROLE in the JSON
      and then the last argument;
    - a role whose harness the user does not list starts the first harness they list, with
      the warning; the tests of the printed line become these;
    - entry removes a sub-agent file and writes none.
11. **The spec**: tick AC11.

## Why koryph, not Orca

Orca starts an agent by its own launcher, with no option for a command line, an agent
definition or a permission mode, and a harness loads only its own files. Composing a role
from koryph's pages, with koryph's permission flags, is koryph's.

## Expected size

About 150 added lines of product code: the instructions (45), the task (30), `brief` and its
dispatch (10), starting each harness (40), the JSON and the `starts:` list (25). The
sub-agent files, their check and the printed line go: about 50 lines removed.

## Risks

- **A read-only role started as a Claude Code sub-agent** runs under its parent session's
  settings, without Edit and Write, as today. Where the settings run the reviewer in another
  harness it is no sub-agent at all.
- **Claude Code gets the shared rules twice** where the project's `CLAUDE.md` imports them:
  in the role's system prompt and from the import. The texts are the same.
- **A plain `claude` session has no koryph role or sub-agent**: the owner decided that the
  roles come from `koryph role` alone.
- **The instructions are long**: about 5,800 tokens for the supervisor, 1,500 for the
  planner. A 106,000-byte `--agents` value was accepted by Claude Code 2.1.337 on macOS, as
  the session's role and as a sub-agent; the Linux limit is from its documentation.
- **Whether Codex and Grok take a prompt this long unchanged** is shown here with a
  stand-in, not with the harnesses.
- **This repository runs the pinned release**, so its own roles start this way only after
  the next release.
- **What the pages say** is unchanged; a project's additions and replacements are the next
  plan.
