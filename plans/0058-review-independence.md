---
issue: none
spec: specs/engine.md
status: approved
size: 180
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

# 0058: Review independence

Follows [0057](0057-user-harnesses.md) and precedes [0060](0060-main-branch-name.md): a
review states how independent it was, the project sets the least it accepts, and a user with
one harness still gets the best review their setup allows ([spec](../specs/engine.md), Review
independence, AC17).

## Steps

```mermaid
flowchart TD
  S[the user's settings:<br/>harness and model of the<br/>implementer and the reviewer] --> Q{reviewer in<br/>another harness?}
  Q -- yes --> H[harness]
  Q -- no --> M{another model?}
  M -- yes --> O[model]
  M -- no --> N[session]
  H & O & N --> C{at least the project's<br/>review.independence?}
  C -- yes --> D[card and done commit<br/>state the level]
  C -- no --> X[merge refused,<br/>doctor fails]
```

1. **A role's own model.** In a harness's table of the user's settings
   ([0057](0057-user-harnesses.md)) a key that is a role's name gives that role its model
   there and wins over its tier's: the reviewer and the implementer share a tier, so this is
   how a user with one harness has another model review. The sub-agent file and
   `koryph role` use it. A key there that is neither a tier nor a role is refused like the
   other keys koryph does not read.
2. **The level.** `harness` when the reviewer's harness is not the implementer's; `model`
   when it is and the user's settings name a model for each of the two roles there and the
   two differ; `session` otherwise: a role without a named model runs on the harness's
   default, which koryph cannot tell from the other's.
3. **The project's floor.** `review.independence` in `koryph.toml` on `main` is `harness`,
   `model` or `session` (the default); another value is a refusal naming the three.
4. **Where it shows.** The review card has an `independence` row with the level and the two
   harnesses and models; `koryph doctor` has a `review` check that says the same and fails
   below the floor, naming what the user lacks (another harness, or a model of its own for
   the reviewer); the done commit carries an `Independence:` trailer.
5. **The merge** refuses a level below the floor before it confirms, with the doctor's next
   step.
6. **`assets/docs/review.md`** defines the three levels in one section, with the setting and
   the rule that a session that saw the implementation never reviews it.
7. **Tests**: one harness, `claude` or `codex` alike, with a model of its own for the reviewer
   gives `model`, and the reviewer's sub-agent file and command carry that model; the same
   model, or no model named for the implementer, gives `session`; a misspelt tier in a
   harness's table is refused; the reviewer in another harness gives `harness`; with the
   floor at `harness` and one harness the merge is refused and doctor fails, naming another harness;
   the card and the done commit state the level; a bad `review.independence` is refused.
8. **Measurement.** The record gives the product lines added and the running total.

## Expected size

About 180 lines added: product code about 60, tests about 105, the page about 15.

## Risks

- **The level is derived from settings, not observed.** koryph does not see which session
  wrote a review; a user who routes the reviewer to a harness and then reviews elsewhere
  records a level they did not reach. The record names the harness and model, so an audit
  can ask.
