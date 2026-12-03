---
issue: none
spec: none
status: approved
size: 90
files:
  - assets/docs/review.md
  - assets/roles/*
  - assets/AGENTS.md
  - AGENTS.md
verify:
  - make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0033: The quality target and the loop that converges on it

The expectations koryph holds itself and its projects to are spread over the agent rules and
the review page, and nothing says when refinement stops. [Decision
0004](../docs/decisions/0004-engine.md) fixes the target before the engine is built and bounds
refinement by a line budget that shrinks, so a complex plan gets more cycles and no plan can
grow without limit. First plan of the engine work; no code.

## Steps

```mermaid
flowchart LR
  I[implement<br/>up to size_cap x size] --> R[review:<br/>count gating findings]
  R -->|none| D[done: record the numbers]
  R -->|fewer than last review<br/>and the cycle's budget is<br/>at least fix_floor| F[fix cycle k<br/>budget = fix_share x size x fix_decay^k-1]
  F --> R
  R -->|otherwise| O[stop: the owner splits the plan,<br/>re-plans it, or accepts known limits]
```

1. **Expectations.** `assets/docs/review.md` gains one table that owns them: concise, correct,
   understandable, briefly and truthfully documented, efficient, secure, reusable,
   regression-proof. Each row says who checks it and what is measured. It replaces the page's
   Quality section; the hard rules in `assets/AGENTS.md` that restate a row link to it.
2. **Gating findings.** Only three kinds send work back: an acceptance criterion not met, a
   guard that lets the ordinary form of a mistake through, a statement in a doc that is false.
   Every other finding is recorded and queued for at most one trim plan per release.
3. **The budget.** The Supervising section is replaced by the loop above, with `S` the plan's
   `size:`:
   - implementation and every fix cycle together add at most `size_cap × S` (default 2, the
     merge gate);
   - fix cycle `k` adds at most `fix_share × S × fix_decay^(k-1)` lines (defaults 0.25 and 0.5),
     so all cycles together add under `fix_share × S ÷ (1 − fix_decay)`, half of `S` at the
     defaults;
   - a cycle runs only when the review's count of gating findings is lower than the review
     before it (the first always runs) and its budget is at least `fix_floor` (default 10
     lines). At the defaults a plan of 40 lines gets one cycle, 120 two, 400 four, 1,000 five;
   - when the loop stops with findings open, the owner splits the plan, re-plans it with a new
     `size:`, or accepts the findings as known limits. The supervisor never extends it.
4. **Releases.** The same loop runs on an independent audit of each release: `S` is the lines
   the release added since the last audited one and the first cycle's share is `audit_share`
   (default 0.10). A project adopts a release only after an audit with no gating finding.
5. **Tuning.** The four settings become `koryph.toml` keys with the engine's merge command
   (**Status:** planned); until then the defaults apply. A setting changes only through a plan
   that cites the recorded cycles, sizes and stop reasons of the plans since the last change.
6. **Roles.** The reviewer's verdict format names the three gating kinds. The implementer and
   reviewer pages link to the budget instead of restating a round limit.
7. **In force here.** One line in koryph's own `AGENTS.md`: until the engine cutover the review
   rules in force are `assets/docs/review.md` on `main`, not the installed copy.

## Why koryph, not Orca

Orca runs sessions. It has no notion of a plan's size, a gating finding or when to stop.

## Expected size

About 90 lines added in `review.md` and the roles, about 30 removed.

## Risks

- **The defaults are estimates.** The four fix rounds recorded so far added 1 to 23 lines, all
  under a quarter of their plan's `size:`. Step 5 is how they get corrected.
- **`size:` stands in for complexity.** A small plan that is hard gets few cycles; the owner's
  re-plan in step 3 is the answer, and a second measure is added only if the records show the
  need.
