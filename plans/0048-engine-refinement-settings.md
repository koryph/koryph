---
issue: none
spec: specs/engine.md
status: approved
size: 110
files:
  - internal/engine/*
  - assets/docs/review.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0048: The refinement loop's settings in koryph.toml

Follows [0047](0047-engine-harness-baseline.md): the numbers that bound the review and fix
loop ([review](../assets/docs/review.md#refinement)) become `[refinement]` keys on `main`,
read by the merge gate and shown on the review card, so a project tunes the loop in one
place.

## Steps

```mermaid
flowchart LR
  T["[refinement] on main:<br/>size_cap, fix_share, fix_decay,<br/>fix_floor, audit_share"] --> M[koryph merge:<br/>refuses over size_cap x size]
  T --> C[koryph review card:<br/>the budget of each fix cycle<br/>for this plan's size]
  T --> D[koryph doctor: a value<br/>out of range fails config]
```

1. **`[refinement]`** takes `size_cap` (default 2, at least 1), `fix_share` (0.25, above 0 and
   at most 1), `fix_decay` (0.5, strictly between 0 and 1), `fix_floor` (10, a positive whole
   number) and `audit_share` (0.10, above 0 and at most 1). A value out of range is refused
   like any other setting, naming the key.
2. **`koryph merge`** refuses a branch that adds more than `size_cap × size` lines, where it
   refused over twice the size.
3. **The review card** gains one line: the added-line budget of each fix cycle the rules
   allow for this plan's `size:` (at the defaults and size 280: `70, 35, 17`), computed as the
   review page states.
4. **The review page**'s Settings section loses its planned mark and says where the keys
   live; the rule on how a setting changes stays.
5. **Tests.** With `size_cap = 3` a branch between two and three times its size merges; a
   `fix_decay` of 1 is refused naming the key; the card shows the cycle budgets for the
   defaults and for a changed `fix_share`; a plan small enough for the floor shows one cycle.
6. **Measurement.** The record gives the product lines added and the running total; no shell
   is replaced.

## Expected size

About 110 lines added: product code about 40, tests about 55, the page about 15.

## Risks

- **`audit_share` has no reader in the engine** until a release audit command exists; it is
  validated and documented so the audit's supervisor reads one source.
