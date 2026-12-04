---
issue: none
spec: specs/engine.md
status: approved
size: 3
files:
  - assets/roles/implementer.md
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0068: the implementer checks each sentence against the code

Follows [0067](0067-network-reach-test.md). The reviews of the engine's plans failed their
first round mostly on one kind of finding: a sentence in a page, a comment or a message that
states more than the code does. The [review rules](../assets/docs/review.md) gate on it, and
the implementer's page has no step that looks for it, so each plan pays a fix cycle.

## Steps

```mermaid
flowchart LR
  D[implementer re-reads the diff] --> S[each added or changed sentence<br/>that says what the code does:<br/>which code makes it true?]
  S -->|none, or less than it says| N[narrow the sentence]
  S -->|found| R[report]
  N --> R
```

1. **`assets/roles/implementer.md`, step 5**: before reporting, the implementer finds, for
   each sentence added or changed in a page, a comment or a message that says what the code
   does, the code that makes it true, narrows the sentence to that, and deletes it when no
   code does. A sentence about anything else (a process step, a reason) is not in scope.

## Expected size

About 3 lines added.

## Risks

- **An instruction is not a guard**: the reviewer's check stays the control. The record of
  the next plans' first rounds shows whether the line earns its place.
