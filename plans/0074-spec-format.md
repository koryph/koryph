---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - assets/docs/specs.md
  - assets/docs/plans.md
  - assets/docs/review.md
  - assets/docs/testing.md
  - assets/docs/workflow.md
  - assets/AGENTS.md
  - assets/roles/designer.md
  - assets/roles/planner.md
  - assets/roles/implementer.md
  - assets/roles/reviewer.md
  - assets/roles/auditor.md
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0074: a spec names actors, use cases and grouped requirements

A spec today is a flat Behaviour list and a list of criteria: who needs what is hidden, every
criterion reads as a gate, and a requirement shared by the whole project is restated in each
spec or missing. The owner set the form below. Every file this plan changes is under
`assets/`, which the binary embeds and writes into each project's `.koryph/`, so the form
and the roles' duties govern every project koryph serves, koryph's own included.

## Steps

```mermaid
flowchart TB
  PR[specs/project.md<br/>actors, project-wide requirements,<br/>a section per component or deployment unit] -->|Inherits| S
  subgraph S[specs/slug.md]
    A[Actors] --> U[Use cases:<br/>actor, goal, preconditions,<br/>main flow, extensions]
    U --> F[Functional requirements,<br/>grouped, each naming its use case]
    F --> C[Acceptance criteria:<br/>a plan's tests, which gate its merge]
    N[Non-functional requirements,<br/>only the categories that apply:<br/>a target, measured and reported;<br/>a gate only when the owner marks it]
    Q[Open questions:<br/>what nobody knows, with a suggested default]
  end
  S --> P[plan: cites requirement ids,<br/>restates none]
```

1. **`assets/docs/specs.md`**: the spec's form becomes Problem, Actors, Use cases (each with
   actor, goal, preconditions, the criteria that check it, main flow and extensions),
   Functional requirements (grouped,
   each naming its use case), Non-functional requirements, Acceptance criteria, Open
   questions and Out of scope, with the template and one short worked example of a use case.
   The page states these rules, each once:
   - a requirement shared by the project, a component or a deployment unit is written once
     in `specs/project.md` (its actors, the project-wide requirements, then a section for
     each component or deployment unit); a spec names what it inherits and adds only what is
     new;
   - non-functional requirements are listed only in the categories that apply (such as
     performance, scale, availability, recovery time and point, storage, security,
     observability, portability, maintainability), each with a target;
   - nobody invents a requirement: whoever writes the spec asks the owner about each
     constraint of a use case it does not know, with a suggested default, before the spec is
     reported as ready; what is still unanswered stays under Open questions, and a
     requirement that does not apply is left out;
   - whoever writes the spec may propose complete use cases, and marks every statement the
     owner has neither given nor confirmed; nothing unconfirmed counts as approved intent;
   - a functional requirement's acceptance criteria are checked by the plan's tests; a
     non-functional requirement is a target that is measured and reported, and gates a merge
     or a release only when the owner marked it a gate in the spec's Gate column: the author
     asks whether any should, and the default is none;
   - a target nobody can know before a test exists, such as a scale limit, is written as to
     be measured, naming the test that will measure it, never guessed;
   - a use case's extensions name each refusal, failure and edge case known when the spec is
     written, so the implementation is designed for them and they are not found one by one
     in review;
   - requirements are tuned from what end-to-end and other tests show; a spec is complete in
     its cases and short in its words.
2. **Roles.** Designer: identifies the actors, writes the use cases and groups the
   requirements; must ask the owner, with a suggested default, about every constraint of
   a use case it does not know, and reports the spec as ready only when they are answered
   or listed as open; marks no gate the owner did not ask for. Planner: cites the requirement ids a plan meets and
   restates none; leaves out what does not apply to the plan. Reviewer and auditor: an
   unmet non-functional target that is not marked a gate is reported and is no gating
   finding. Auditor: the release's trim plan is bound as any plan is, by its scope and the
   reviewer's judgment, and by no line count of its own.
3. **`assets/docs/review.md`**: the gating kinds and the Correct row say the same about
   targets, and the Concise row says that a clear form is kept over a shorter one that is
   harder to read. `assets/docs/plans.md`, `assets/docs/testing.md`,
   `assets/docs/workflow.md`, `assets/AGENTS.md` and `assets/roles/implementer.md`: the
   sentences that describe a spec or its criteria follow the new form, and the implementer
   prefers the readable form.

## Expected size

No product code; pages about 110 lines added. `size:` is 1 because a plan must state one.

## Risks

- **The engine reads no part of a spec**, so the form is checked by the review alone.
- **Existing specs keep the old form** until the owner or a planning session rewrites them;
  the page says a spec written before it need not be converted to be valid.
