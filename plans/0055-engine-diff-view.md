---
issue: none
spec: specs/engine.md
status: draft
size: 60
files:
  - internal/engine/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0055: The diff view in Go

Follows [0051](0051-engine-release.md) and precedes the [cutover](0052-engine-cutover.md):
`koryph diff` shows a plan's change side by side in the terminal, as `make review OPEN=term`
does, so the owner can look before accepting without typing a git range
([spec](../specs/engine.md), AC3).

## Steps

```mermaid
flowchart LR
  D["koryph diff [SLUG]"] --> S{slug given?}
  S -- no --> B[the plan of the branch<br/>this worktree is on]
  S -- yes --> R
  B --> R[git diff main...plan/slug]
  R --> V[delta --side-by-side,<br/>its pager when there is a terminal]
```

1. **`koryph diff [SLUG]`** prints nothing of its own: it pipes
   `git diff --no-color --no-ext-diff main...plan/<slug>` to `delta --side-by-side`. Without
   a slug it takes the plan of the checked-out `plan/<slug>` branch; on any other branch that
   is a refusal naming the argument. A missing `delta` is a refusal naming it.
2. **The spec** lists `diff` among the commands: the coordinator adds that line on `main`
   before this plan is approved.
3. **Tests**: with a `delta` on `PATH` that records its arguments and input, it runs side by
   side on the diff alone; without a slug on `plan/k` it shows `plan/k`; on `main` without a
   slug it is refused.
4. **Measurement.** The record gives the product lines added beside the shell they replace
   (the `term` view of `review.sh`), and the running total.

## Expected size

About 60 lines added: product code about 20, tests about 40.

## Risks

- **A one-key accept or send-back at the card** is the owner's open design question, not this
  plan: it only keeps the view the cutover would otherwise delete.
