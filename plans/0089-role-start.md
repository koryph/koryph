---
issue: none
spec: specs/engine.md
status: draft
size: 110
files:
  - internal/engine/*
  - assets/roles/supervisor.md
  - docs/user/config.md
  - specs/engine.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0089: a role starts with its instructions and its task, composed at launch

Every role in every harness starts on one sentence, "Read and follow
`.koryph/roles/<role>.md`.": the shared rules, the role's page, the pages it reads first and
its task are reads the model may not make, and Codex and Grok never load the shared rules at
all. koryph composes them when the role is started and hands them to the harness as text it
loads itself. Nothing composed is written to disk
([spec](../specs/engine.md), UC10, F10, F12, AC11).

```mermaid
flowchart TD
  A[shared rules] --> C[koryph brief ROLE:<br/>the role's instructions]
  D[pages the role reads first] --> C
  R[the role's page] --> C
  P[the plan] --> T[koryph brief PLAN:<br/>the task]
  C --> X[Codex, Grok: the prompt]
  T --> X
  C --> J[koryph agents ROLE: the role and the<br/>roles it starts, as Claude Code takes them]
  J --> CL[Claude Code: its agents, at launch]
  T --> CP[Claude Code: the first prompt]
```

## Steps

01. **The instructions of a role**: one function, the only source for every harness. From the
    pages the running koryph holds, in this order and each in a tag that names it
    (`<shared-rules>`, `<page path="…">`, `<role>`): the shared rules, each page the role's
    `Read first:` list links to, once and whole, then the role's page. Left out: front matter,
    the licence comments and Mermaid blocks. A relative link's target becomes its installed
    path from the project's top (`.koryph/docs/review.md#verdict`). One opening line says that
    these are the role's instructions in full, and that the project's own `AGENTS.md` comes
    from the harness.
02. **The task of a plan**, in a `<task>` tag: the plan's path and status, its spec, the branch
    `plan/<slug>`, the worktree that has it checked out or that none has, the main branch, and
    the plan's text. A plan that does not exist is refused.
03. **`koryph brief [ROLE] [PLAN]`** prints the role's instructions, the plan's task, or the
    instructions and then the task. It writes nothing and has no make target.
04. **The roles a role starts**: a role page's front matter may list them (`starts:`); the
    supervisor's lists the implementer and the reviewer.
05. **`koryph agents ROLE`** prints, as the JSON Claude Code's `--agents` takes, ROLE and each
    role it starts: the description, the model and the tools as the sub-agent files give them
    today, and the role's instructions as its prompt. It refuses over 120,000 bytes, naming
    the size: one argument of a command is limited to 128 KiB on Linux. No make target.
06. **`koryph role ROLE [PLAN]`** prints, with ROLE and PLAN quoted as the model is:
    - Claude Code: `claude --agents "$(koryph agents ROLE)" --agent koryph-ROLE`, the
      read-only roles' `--settings` as today, and with a plan `"$(koryph brief PLAN)"`.
    - Codex and Grok: the command as today with `"$(koryph brief ROLE PLAN)"` in place of the
      sentence.
07. **No sub-agent files.** Dev-shell entry writes none and removes
    `.claude/agents/koryph-*.md`; `koryph doctor` checks none.
08. **The supervisor's page**: it starts a role with the command `koryph role <role> <plan>`
    prints; a Claude Code sub-agent gets, as its whole task, the plan's path, its worktree and
    its branch, and in a fix cycle the accepted findings.
09. **The user's page** (`docs/user/config.md`): the three printed commands, `brief`,
    `agents`, and that a session started another way has no koryph role.
10. **Tests**:
    - for every role the instructions hold the shared rules, the role's page and each page of
      its `Read first:` list once, and no front matter, licence comment, Mermaid block or
      relative link;
    - the task names the plan, its spec, the branch, the main branch and the worktree, with
      and without one checked out, and an unknown plan is refused;
    - `agents` gives each role its instructions, model and tools, the supervisor's holds the
      implementer and the reviewer, and it refuses over the limit;
    - for each harness the line `koryph role` prints, run by a shell with a stand-in for the
      harness on `PATH`, hands the stand-in what `brief` and `agents` print;
    - entry removes a sub-agent file and writes none; the tests that expect the sentence or
      the files change with them.
11. **The spec**: tick AC11.

## Expected size

About 110 lines of product code: the instructions (45), the task (30), `brief` and `agents`
with their dispatch (35), the printed commands (15), the `starts:` list (5), less the
sub-agent files and their doctor check (about 20 removed).

## Risks

- **Claude Code gets the shared rules twice** where the project's `CLAUDE.md` imports them:
  in the role's system prompt and from the import. The texts are the same.
- **A plain `claude` session has no koryph role or sub-agent**: the owner decided that the
  roles come from the launch command alone.
- **The instructions are long**: about 5,800 tokens for the supervisor, 1,500 for the
  planner. A 106,000-byte `--agents` value was accepted by Claude Code 2.1.337 on macOS, as
  the session's role and as a sub-agent; the Linux limit is from its documentation.
- **Whether Codex and Grok take a prompt this long unchanged** is shown here with a
  stand-in, not with the harnesses.
- **This repository runs the pinned release**, so its own roles start this way only after
  the next release.
- **What the pages say** is unchanged; a project's additions and replacements are the next
  plan.
