---
issue: none
spec: specs/go-structure.md
status: approved
size: 1
files:
  - assets/roles/planner.md
  - assets/docs/review.md
  - internal/engine/roles_test.go
  - specs/go-structure.md
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0098: a plan's size includes what idiom needs

A planner argues `size:` from comparable work and a reviewer reads an overrun against it, and
neither page says that the structure a language's idiom needs belongs in the figure. This plan
writes that rule on the two pages every project installs ([spec](../specs/go-structure.md), UC9,
F27; AC32). It is row 1 of the spec's order of building; rows 2 to 20 are later plans.

```mermaid
flowchart LR
  P[planner: argues size:,<br/>idiom's structure in it] --> S[S, the plan's size:]
  S --> R[reviewer: an overrun,<br/>judged by what its lines are for]
  R -->|structure the idiom needs| K[not bloat]
  R -->|no step or the spec names it,<br/>or a test that covers nothing required| G[gating, as today]
```

## Steps

1. **The failing test** (`TestRoleLinks` in `internal/engine/roles_test.go`): one subtest,
   written as the one on skills is, white space folded: the embedded `roles/planner.md` holds
   step 2's sentence and the embedded `docs/review.md` step 3's item. Run
   `go test ./internal/engine -run TestRoleLinks` before editing either page and keep its
   failing output for the report.

2. **The planner's page** (`assets/roles/planner.md`). Step 3 becomes:

   > Argue `size:` from the measured lines of comparable work, and include the structure the
   > language's idiom needs: packages, returned errors, help, diagnostics.

3. **Refinement** (`assets/docs/review.md`). The list gains one item, directly after the one on
   `Over target:`:

   > `S` includes the structure the language's idiom needs: packages, returned errors, help,
   > diagnostics. An overrun is judged by what its lines are for: readability and ease of
   > debugging are not traded for size, and a line no step or the spec names, or a test that
   > covers nothing required, stays a gating finding ([verdict](#verdict)).

4. **The rules against bloat** (AC32's last clause) get no test. The reviewer reads the
   inserted item beside the page's Concise expectation, the gating kinds 4 and 5 of its Verdict
   and the other items of Refinement, and confirms that each still applies as it is written.

5. **The spec**: tick AC32.

## Expected size

No product line: the pages are Markdown and the check is a test. About 6 lines of pages and 15
of test. `size:` is 1 because approval refuses 0.

## Risks

- **This repository runs the pinned release**, so its own `.koryph/` pages gain the rule only
  after the next release and `koryph upgrade`. Until then the planner of row 2 takes the rule
  from F27.
- **0099 changes `assets/docs/review.md` and `roles_test.go` too**: the two plans are built
  one after the other, in either order ([plans](../assets/docs/plans.md)).
