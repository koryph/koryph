---
issue: none
spec: specs/engine.md
status: approved
size: 25
files:
  - internal/engine/*
  - assets/AGENTS.md
  - assets/docs/review.md
  - assets/docs/plans.md
  - assets/docs/workflow.md
  - assets/roles/*
  - docs/user/config.md
  - docs/user/review.md
  - docs/decisions/0004-engine.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0071: fix cycles are bound by scope, not by lines

Follows [0070](0070-size-by-product-code.md). Each fix cycle has a line budget that halves,
so an accepted finding that needs one line more than the budget stops the plan, and nothing
says a cycle may touch only its findings ([spec](../specs/engine.md), Refinement and Scope,
AC23, AC24).

## Steps

```mermaid
flowchart LR
  R[review: count open<br/>gating findings] -->|none| D[done]
  R -->|some, fewer than last review| F[fix cycle: only what the<br/>accepted findings name]
  F --> R
  R -->|not fewer| O[stop: the owner re-plans,<br/>splits or accepts limits]
  F -.->|past fix_cycles, or after none were open| W[the note states the reason;<br/>the card warns; accepted as<br/>the autonomy mode says]
```

1. **Settings.** `refinement.fix_cycles` (default 3, a whole number above 0) replaces
   `fix_share`, `fix_decay`, `fix_floor` and `audit_share`, which become unknown keys.
2. **The note states the cycles.** A merge is refused unless the note holds exactly one
   line `Fix cycles: <n>`, a whole number. When `<n>` is over `fix_cycles` the note must
   also hold a line `Past the cycles: <reason>` (the placeholder is no reason). The card
   carries a warning line whenever the note holds that reason, which is also how a reviewer
   declares work done after no finding was open, and gives both numbers when `<n>` is over.
   A `cycles` row with the allowance replaces the card's `budget` row.
3. **Proposals.** A test shows the card prints the note's `Proposed, not built` part; the
   card prints the whole note now.
4. **The shared pages.** `assets/docs/review.md`: the Refinement section and its diagram
   state the loop above (a cycle changes only what its accepted findings name and the
   reviewer checks nothing else moved; the open count falls; `fix_cycles`; the reason and
   the warning past them, and for work after no finding was open; who accepts it by autonomy
   mode; a release audit follows the same loop); the gating kinds gain a change no step or
   the spec requires and a removed test the plan does not name; tests and docs are judged on
   what they cover, with no count. `assets/docs/plans.md`: a plan that removes a test names
   it with the reason. `assets/docs/workflow.md`: the note's lines. `assets/AGENTS.md` and
   the refinement row of `docs/decisions/0004-engine.md` stop citing a line budget.
5. **The role pages**: the reviewer checks each cycle's scope, judges each added test by the
   criterion or step it covers and whether it fails without the code, and fails a removed
   test the plan does not name; the implementer writes what it would add beyond the steps
   under `Proposed, not built` and builds none of it; the supervisor counts cycles, never
   accepts a proposal, and stops for the scope review past `size_cap`; the planner names
   removed tests; the auditor follows the same loop.
6. **The user pages**: the keys in `docs/user/config.md`, the card's rows in
   `docs/user/review.md`.
7. **Tests**: a note without `Fix cycles:` is refused; at `fix_cycles` it merges without a
   reason; over it the merge is refused without `Past the cycles:` and with the placeholder,
   and merges with a reason, the card carrying the warning with both numbers; a note with
   two `Fix cycles:` lines is refused; a reason within the allowance puts the warning on the
   card; `koryph doctor` reports each removed key as unknown; the card shows the
   `Proposed, not built` part.
8. **Tests removed**, each because the line budget it tested is gone: `TestReview`'s "a plan
   small enough for the floor shows one cycle", "the card shows each fix cycle's budget" and
   "a changed fix_share changes the budgets", replaced by the `cycles` row at the default
   and at a changed `fix_cycles`; `TestDoctor`'s "a fix_decay of 1 is refused, naming the
   key", replaced by the refusal of `fix_cycles = 0`.

## Expected size

About 25 lines of product code added (the budget arithmetic goes); tests about 45 and pages
about 70, which the size does not count.

## Risks

- **Every note needs the `Fix cycles:` line**: a merge without it is refused, naming it.
- **The lines are the reviewer's claims**: the engine checks they are there, the review that
  they are true.
