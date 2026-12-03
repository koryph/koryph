---
issue: none
spec: specs/engine.md
status: approved
size: 15
files:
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
koryph's own rules hold the delegation. This is the last plan the owner approves and merges by hand.

## Steps

```mermaid
flowchart LR
  O[owner approves and merges<br/>this plan] --> C[coordinator, planning tier:<br/>drafts, approves, merges, pushes]
  C --> I[implementer, standard tier]
  I --> R[reviewer on a different harness]
  R --> C
  C -->|engine's first release| E[delegation removed]
```

1. **Permissions.** Nothing tracked changes: every deny rule in `.claude/settings.json` stays.
   The owner's local, untracked harness settings allow `make approve`, `make merge` and
   `make push` for the coordinating session on the owner's machine; deleting them ends the
   delegation.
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
   - the plan that ships the engine's first release removes the section.

## Expected size

About 15 lines added.

## Risks

- **Delegated approvals carry the owner's signature.** The section's dates and each plan's
  record tell them apart. A separate delegate key waits for AC14.
