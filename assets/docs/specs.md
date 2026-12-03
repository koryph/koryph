<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Specs

A spec says **what** a feature does and **why**, in words the owner and a user can read. It never
says how the code is organised; that belongs in the plan.

File: `specs/<slug>.md`, where `<slug>` is short kebab-case and shared with its plan.

```markdown
# <Feature name>

## Problem
Who needs this and why.

## Behaviour
What a user (or another component) observes, with a Mermaid diagram for any flow or relationship.

## Acceptance criteria
- [ ] AC1: a checkable statement, e.g. "a poll with 0 options is rejected with error X".
- [ ] AC2: ...

## Out of scope
What this spec deliberately does not cover.
```

Every acceptance criterion must map to a test or an explicit check named in the plan's `verify:`.

A spec is the approved intent for the plans that implement it, not documentation. While those
plans are in flight it is frozen: behaviour that changes during implementation is changed in the
docs page that owns it. When the last plan merges, the Behaviour section is replaced by links to
the docs pages that now own each fact; Problem, Acceptance criteria and Out of scope stay.
