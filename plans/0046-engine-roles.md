---
issue: none
spec: specs/engine.md
status: approved
size: 340
files:
  - internal/engine/*
  - assets/roles/*
  - assets/AGENTS.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0046: The six roles, written for each harness

Follows [0045](0045-engine-doctor.md): every SDLC role is defined once in `assets/roles/`, and
the dev-shell entry writes each one in the form a harness loads
([spec](../specs/engine.md), Agents). AC11, AC12.

## Steps

```mermaid
flowchart LR
  R[assets/roles/role.md<br/>description, tier, write] --> K[.koryph/roles/role.md<br/>the rules of the role]
  R --> E{koryph enter:<br/>each harness in koryph.harnesses}
  T[~/.config/koryph/tiers.toml<br/>tier to model, per harness] --> E
  E -- claude --> C[.claude/agents/koryph-role.md<br/>no-write roles: no edit tools,<br/>anything not allowed is denied]
  E -- codex --> X[Codex home: koryph-role.config.toml<br/>no-write roles: read-only sandbox]
  C & X --> P[each points at .koryph/roles/role.md]
  D[koryph doctor: roles:harness] -. fails when one is missing or differs .-> C & X
```

1. **Role pages.** Each `assets/roles/<role>.md` starts with front matter `description` (one
   line), `tier` (`planning`, `standard` or `fast`) and `write` (`true` or `false`), then
   gives the role's inputs, steps and output format, linking only to the shared rules and
   docs. The implementer, reviewer and auditor pages gain the front matter; three are new:

   | Role       | Tier     | Writes | Input, steps and output                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
   | ---------- | -------- | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
   | designer   | planning | yes    | From the owner's request: check what the project, a harness or git already does; write `specs/<slug>.md` as [specs](../assets/docs/specs.md) says, every acceptance criterion testable; return the spec and the decisions only the owner can make.                                                                                                                                                                                                                                                                                |
   | planner    | planning | yes    | From a spec: write the one plan that is next to be built as [plans](../assets/docs/plans.md) says, with `files:`, `verify:`, a `size:` argued from measured lines, and steps an implementer can follow without a brief; return the plan and what it leaves for later plans.                                                                                                                                                                                                                                                       |
   | supervisor | planning | yes    | From an approved plan: start an implementer in the plan's worktree and a reviewer on a different harness; read the diff and run the `verify:` commands itself; triage each finding against the three gating kinds and put a changed triage back to the reviewer; run fix cycles only within the [budget](../assets/docs/review.md#refinement); write the review record with git-measured numbers; approve, merge or push only where `[autonomy]` delegates the step; report in plain words, naming the problem, never only an id. |

   The supervisor's page also says: before a step that cannot be undone, check the state the
   step before it left (the commit, the branch, the record), never a printed or piped exit
   status.

2. **`koryph.harnesses`** on `main` lists `claude` and `codex`; any other name is refused.

3. **`koryph enter`**, after `.koryph/`, writes each role for each listed harness when the
   file is missing or differs, and lists the generated paths inside the clone in
   `info/exclude`:

   - `claude`: `.claude/agents/koryph-<role>.md`, front matter `name`, `description`, `model`
     when the tier resolves; a no-write role also gets `tools: Read, Grep, Glob, Bash`,
     `disallowedTools: Edit, Write, NotebookEdit` and `permissionMode: dontAsk`. The body is
     one line pointing at `.koryph/roles/<role>.md`.
   - `codex`: `koryph-<role>.config.toml` in `$CODEX_HOME` (else `~/.codex`):
     `approval_policy = "never"`, `sandbox_mode` `read-only` for a no-write role and
     `workspace-write` otherwise, `model` when the tier resolves.
   - A tier resolves through `[<harness>]` in `~/.config/koryph/tiers.toml`
     (`$XDG_CONFIG_HOME` first); without an entry the definition names no model.

4. **`koryph doctor`** gains `roles:<harness>` per listed harness: it fails when a definition
   is missing or differs from what the entry would write (next step: enter the dev shell).

5. **The shared rules** say that a session has one role and follows its page, in place of
   the line naming implementers and reviewers.

6. **Tests.** With both harnesses listed, the entry writes six definitions for each; the
   reviewer's and auditor's carry the no-write settings and the others do not; a tier in the
   user's file becomes the model and a missing one leaves it out; a second entry changes
   nothing; an unknown harness name is refused; doctor fails when one definition is removed;
   `git status` stays clean; every link in a role page resolves inside the embedded files.

7. **Measurement.** The record gives the product lines added and the running total; no shell
   is replaced.

## Expected size

About 340 lines added: role pages about 110, product code about 90, tests about 140.

## Risks

- **A Codex role is a file in the user's Codex home**, outside the clone: Codex loads a named
  profile from nowhere else. Two clones on different koryph versions write the same file; its
  content depends only on the role's front matter and the user's tier file.
- **A Claude no-write role keeps the shell** so it can read the diff with `git`; the
  permission mode denies whatever the project's settings do not allow. A parent session whose
  own mode overrides a sub-agent's is a known limit: start the role as its own session.
