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
What a user (or another component) observes. Diagrams welcome.

## Acceptance criteria
- [ ] AC1: a checkable statement, e.g. "a poll with 0 options is rejected with error X".
- [ ] AC2: ...

## Out of scope
What this spec deliberately does not cover.
```

Every acceptance criterion must map to a test or an explicit check named in the plan's `verify:`.
