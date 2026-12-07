---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - assets/AGENTS.md
  - assets/roles/implementer.md
  - assets/docs/review.md
  - internal/engine/roles_test.go
  - specs/language-guides.md
  - specs/skills.md
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0099: the rule on a language's idiom

An agent writes each language in the style most common in its training data, and no page koryph
installs says otherwise. This plan writes the general rule in the shared rules, the
implementer's sentence and the review's phrase ([spec](../specs/language-guides.md), UC2, F1,
F3, the implementer's sentence of F2; AC1 to AC3), and the sentence of
[skills](../specs/skills.md) the spec changes. It is row 1 of the spec's order of building.

Left to later plans: measuring every role's start (row 2); the budget test (row 3); `guides:`
and `skills:` in a plan, their loading, the planner's step of F2 (AC35), the sentences of F15,
the Go guide and the removal of step 5's marker (row 4); koryph's own checks (row 5); the other
guides (row 6).

```mermaid
flowchart LR
  A[shared rules:<br/>the rule, F1] --> I[implementer: idiom over habit,<br/>the guides' fixers and checks run, F2]
  A --> R[review, Understandable:<br/>idiom as the plan's guides state it, F3]
  R --> N[a finding of idiom:<br/>recorded, not gating]
```

## Steps

1. **The failing test** (`TestRoleLinks` in `internal/engine/roles_test.go`): one subtest,
   written as the one on skills is, white space folded: the embedded `AGENTS.md` holds F1's
   rule, `roles/implementer.md` step 3's sentence, and the line of `docs/review.md` that starts
   `| Understandable` step 4's phrase. Run `go test ./internal/engine -run TestRoleLinks` before
   editing any page and keep its failing output for the report.

2. **The shared rules** (`assets/AGENTS.md`). Hard rules gain one item, directly after the one
   on comments: the rule F1 quotes, word for word.

3. **The implementer's page** (`assets/roles/implementer.md`). Step 7 gains a second sentence:

   > Prefer the language's idiom to a habit from another language, and run the fixers and checks
   > the plan's guides name before reporting.

4. **The review** (`assets/docs/review.md`). The Measured cell of the Understandable row gains,
   at its end:

   > ; the code follows its language's idiom as the plan's guide pages state it, beyond what
   > its tools already check

   Verdict does not change: idiom is none of its five gating kinds, so a finding of idiom is
   one of "every other finding" there (F3).

5. **The skills spec** (`specs/skills.md`). The sentence of its Problem is replaced as
   [what changes elsewhere](../specs/language-guides.md#what-changes-elsewhere) gives it. No
   guide page ships and no plan names one before row 4, so the new sentence is directly
   followed by a marker of that claim alone:

   > (**Status:** planned: the guide pages, and a plan naming them.)

   Row 4's plan removes the marker.

6. **The spec**: tick AC1, AC2 and AC3.

## Expected size

No product line: the pages and the specs are Markdown and the check is a test. About 12 lines
of pages and 20 of test. `size:` is 1 because approval refuses 0.

## Risks

- **The rule, the sentence and the phrase name a plan's guides before a plan can name one**:
  `guides:` and the first guide come with row 4. Until then those clauses apply to nothing;
  the rest of the rule applies from this plan on. The skills spec's sentence carries step 5's
  marker until then.
- **Every role's start grows by the rule**, about 7 lines of the shared rules, 79 lines today
  against the 200 of F18; row 2 measures it.
- **This repository runs the pinned release**, so its own `.koryph/` pages gain the rule only
  after the next release and `koryph upgrade`.
- **0098 changes `assets/docs/review.md` and `roles_test.go` too**: the two plans are built
  one after the other, in either order ([plans](../assets/docs/plans.md)).
