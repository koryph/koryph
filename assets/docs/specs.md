<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Specs

A spec says **what** a feature does, **for whom** and **why**, in words the owner and a user can
read. It never says how the code is organised; that belongs in the plan.

File: `specs/<slug>.md`, where `<slug>` is short kebab-case and shared with its plan.

```mermaid
flowchart TB
  PR[specs/project.md<br/>actors, project-wide requirements,<br/>a section per component or deployment unit] -->|Inherits| S
  subgraph S[specs/slug.md]
    A[Actors] --> U[Use cases:<br/>actor, goal, preconditions,<br/>criteria, main flow, extensions]
    U --> F[Functional requirements,<br/>grouped, each naming its use case]
    F --> C[Acceptance criteria:<br/>checked by a plan's tests]
    N[Non-functional requirements,<br/>only the categories that apply:<br/>a target, measured and reported;<br/>a gate only when the owner marks it]
    Q[Open questions:<br/>what nobody knows yet,<br/>with a suggested default]
  end
  S --> P[plan: cites requirement ids,<br/>restates none]
```

## Form

```markdown
# <Feature name>

Inherits: the actors and requirement ids of [project](project.md) this spec relies on.

## Problem
Who needs this and why.

## Actors
| Actor | What they want from this feature |
| ----- | -------------------------------- |

## Use cases
### UC1 <the goal in a few words>
- **Actor:** who starts it.
- **Goal:** what is true when it succeeds.
- **Preconditions:** what must hold before it starts, citing use cases or requirements.
- **Criteria:** the acceptance criteria that check it, e.g. AC1.
- **Main flow:**
  1. One step the actor or the system takes.
- **Extensions:**
  - 1a. A refusal, failure or edge case at step 1: what happens.

## Functional requirements
### <Group>
- **F1 <Name>** (UC1; AC1). What the feature does.

## Non-functional requirements
| Id | Category | Requirement | Observed by | Gate |
| -- | -------- | ----------- | ----------- | ---- |

## Acceptance criteria
- [ ] AC1: a checkable statement, e.g. "a poll with 0 options is rejected with error X".

## Open questions
- A question the owner has not answered. Suggested default: ...

## Out of scope
What this spec deliberately does not cover.
```

## Steering

`specs/project.md` states the project's steering before its actors, in four sections with exactly
these headings:

```markdown
## Objectives
## Users and markets
## Team
## Constraints
```

Every spec inherits them once they are approved: the main branch holds all four, none is empty, and no
line of the page is marked `(unconfirmed)`. Together they hold at most 150 lines. A non-functional
target goes into the page's project-wide table, not into a section.

## Rules

- **Shared requirements are written once.** A requirement shared by the project, a component or
  a deployment unit lives in `specs/project.md`: its actors, the project-wide requirements, then
  a section for each component or deployment unit. A spec names what it inherits on its
  `Inherits:` line and adds only what is new.
- **Only the non-functional categories that apply**, such as performance, scale, availability,
  recovery time and point, storage, security, observability, portability and maintainability,
  each with a target.
- **Nobody invents a requirement.** Whoever writes the spec asks the owner about each constraint
  of a use case it does not know, each question with a suggested default, before reporting the
  spec as ready. What is still unanswered stays under Open questions with its default; a
  requirement that does not apply is left out.
- **Propose, then confirm.** Whoever writes the spec may propose complete use cases, and marks
  every statement the owner has neither given nor confirmed with `(unconfirmed)`. The mark comes
  off only when the owner confirms the statement. Nothing marked counts as approved intent.
- **Criteria are tested; targets are reported.** A functional requirement's acceptance criteria
  are checked by the plan's tests. A non-functional requirement is a target that is measured and
  reported; it gates a merge or a release only when the owner marked it `yes` in the Gate column.
  The author asks the owner whether any should; the default is `no`.
- **A target nobody can know yet is not guessed.** A target that no one can know before a test
  exists, such as a scale limit, is written as to be measured, naming the test that will
  measure it.
- **Extensions are found up front.** A use case's extensions name each refusal, failure and edge
  case known when the spec is written, so the implementation is designed for them rather than
  meeting them one by one in review.
- **Tuned from tests.** Requirements are tuned from what end-to-end and other tests show.
- **Complete in cases, short in words.** A spec covers every case it knows in as few words as
  keep it clear.

```mermaid
flowchart LR
  R[owner's request] --> D[author drafts actors and use cases;<br/>may propose whole ones,<br/>marked unconfirmed]
  D --> K{a constraint<br/>the author does not know?}
  K -- yes --> A[ask the owner,<br/>with a suggested default]
  A -->|answered or confirmed| D
  A -->|not answered| O[Open questions]
  K -- no --> G[ask whether any target gates;<br/>default none]
  O --> G
  G --> Y[spec reported ready]
```

## Example

A room-booking feature of an imaginary project, cut to one use case. Everything in it but the
marked extension is taken as given or confirmed by the owner.

```markdown
# Room booking

Inherits: the Member actor and P2 (members sign in) of this project's `specs/project.md`.

## Actors
| Actor  | What they want from this feature |
| ------ | -------------------------------- |
| Member | To hold a room for a time slot   |

## Use cases
### UC1 Book a room

- **Actor:** member.
- **Goal:** the room is held for the member for the chosen slot.
- **Preconditions:** the member is signed in (P2).
- **Criteria:** AC1, AC2.
- **Main flow:**
  1. The member picks a room and a free slot.
  2. The system holds the room and shows the booking.
- **Extensions:**
  - 1a. The slot is taken: refused, naming the next free slot.
  - 1b. The slot has started: refused.
  - 2a. Two members book the same slot at once: one booking is held; the other gets 1a.
    (unconfirmed)

## Functional requirements
### Booking
- **F1 One holder per slot** (UC1; AC2). A room has at most one booking for a slot.

## Non-functional requirements
| Id | Category | Requirement                                          | Observed by           | Gate |
| -- | -------- | ---------------------------------------------------- | --------------------- | ---- |
| N1 | Scale    | Bookings per second one server holds: to be measured | the booking load test | no   |

## Acceptance criteria
- [ ] AC1: booking a free slot holds it and shows the booking.
- [ ] AC2: booking a taken slot is refused, names the next free slot and leaves one booking.

## Open questions
- How far ahead may a member book? Suggested default: 30 days.
```

## Status

What the owner gave or confirmed in a spec ([propose, then confirm](#rules)) is the approved
intent for the plans that implement it, not documentation. While those plans are in flight it
changes only with the owner. When the work shows that a requirement or a criterion must change,
stop; the owner amends the spec and the affected plan, and the plan is approved again
([plans](plans.md)).
When the last plan merges, the Use cases, Functional requirements and Non-functional requirements
are replaced by links to the docs pages that now own each fact; Problem, Acceptance criteria and
Out of scope stay. A spec written before this form need not be converted to be valid.
