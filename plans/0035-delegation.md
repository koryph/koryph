---
issue: none
spec: specs/engine.md
status: draft
size: 20
files:
  - .claude/settings.json
  - AGENTS.md
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0035: Delegate approval, merge and push until the engine ships

The owner has delegated the engine work ([decision 0004](../docs/decisions/0004-engine.md)) to
a coordinating session, so that plans need no owner step. The engine will make that a project
setting (AC14 of the [spec](../specs/engine.md)); until it exists, the harness permissions and
koryph's own rules hold the delegation. The coordinating session approves and merges this plan too, on the owner's
instruction of 2026-12-03.

## Steps

```mermaid
flowchart LR
  O[owner's instruction<br/>of 2026-12-03] --> C[coordinator, planning tier:<br/>drafts, approves, merges, pushes]
  C --> I[implementer, standard tier]
  I --> R[reviewer on a different harness]
  R --> C
  C -->|engine's first release| E[delegation removed,<br/>deny rules restored]
```

1. **Permissions.** In `.claude/settings.json` the eight deny rules for `make approve` and
   `make merge` are removed, and allow rules are added for the three commands as the session
   runs them: `nix develop --command make approve *`, `nix develop --command make merge *` and
   `nix develop --command make push *`. Every other deny rule stays, including `git push`,
   `git tag`, `make release`, `git update-ref`, `git config` and `make setup`.
2. **The rule.** koryph's own `AGENTS.md` gains a Delegation section:
   - until the engine's first release, the coordinating session approves, merges and pushes
     plans for the engine work, on the planning tier; implementation goes to the standard tier
     and review to a different harness; the loop and budgets of
     `assets/docs/review.md` apply;
   - approvals are signed with the repository's configured key, and each plan's record says the
     approval was delegated;
   - the shared rule still binds every other agent;
   - the coordinator never releases, tags, changes `trust/`, this section or the harness
     permissions, and never publishes the repository;
   - the plan that ships the engine's first release removes the section and restores the deny
     rules.

## Expected size

About 20 lines added, 8 removed.

## Risks

- **A harness may refuse to let an agent edit its own permission file.** Then the owner makes
  step 1's change on the branch.
- **Delegated approvals carry the owner's signature.** The section's dates and each plan's
  record tell them apart. A separate delegate key waits for AC14.
