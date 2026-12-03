---
issue: none
spec: specs/engine.md
status: approved
size: 280
files:
  - internal/engine/*
  - cmd/koryph/main.go
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0043: Pushing main in Go

Follows [0042](0042-engine-merge.md): `koryph push` sends `main` to `origin`, and the pre-push
hook refuses a range of `main` that holds a change no merge recorded
([spec](../specs/engine.md), Guards and Autonomy). Nothing is wired in until the cutover. AC4,
part of AC3 and AC14.

## Steps

```mermaid
flowchart TD
  P[koryph push] --> Q{main clean,<br/>origin reachable,<br/>something to push}
  Q -- yes --> L[list the commits<br/>with their signatures]
  L --> F{autonomy.push}
  F -- owner --> G[confirm main's id]
  F -- delegate --> H
  G --> H[git push origin id:main]
  H --> K[pre-push hook]
  R[a raw git push] --> K
  K --> W{each commit of the range,<br/>oldest first}
  W -- only files in direct_on_main --> W
  W -- other files, Plan: slug --> O[plan slug is open]
  O -- next: another commit of slug --> O
  O -- next: slug's signed done commit --> W
  O -- anything else, or the range ends --> X[refused]
  W -- other files, no Plan trailer --> X
```

1. **The record walk (pre-push).** For a push to `main` whose old tip the remote has, each
   commit of the range is read oldest first. A commit that changes only files in
   `workflow.direct_on_main` passes. Any other commit must carry `Plan: plans/<slug>.md`, and
   the commits of one plan must be followed directly by that plan's done commit
   (`docs(plans): mark <slug> done`, changing only the plan) with a signature that counts
   for the merge step. A cherry-picked or reverted commit, a plan's commits without their
   done commit, and a done commit nobody allowed signed are refused, naming the commit. A
   first push of `main` to a remote is not walked: history from before koryph has no record.
2. **Which signature counts** is the rule 0042 wrote, with the policy this clone's `main`
   holds at the push and the done commit's `Oversize:` trailer in place of the environment: a
   delegation withdrawn before the push no longer covers what the delegate merged.
3. **`koryph push`.** As `cmd_push` does: a clean `main`; `git fetch origin`, refused when it
   cannot be reached; `nothing to push`; the listing of the commits with `G` or `N`; then the
   push of the confirmed commit, which runs the hook. With `autonomy.push` set to `owner` the
   run confirms `main`'s id as `koryph merge` does; set to `delegate` it does not ask.
   `autonomy.push` joins the configuration with the same values and refusal as the other two.
4. **Tests.** Subtests named with the suite's two `make push` assertions, plus: a
   cherry-picked commit on `main` is refused at push, naming it; a reverted one too; a plan's
   commits without the done commit are refused; a done commit signed by a key in neither list
   is refused; a delegate's done commit is refused once `autonomy.merge` on `main` is `owner`;
   a merged plan and the owner's direct commits push; a first push to an empty remote is not
   walked; a delegate pushes without confirming when `autonomy.push` is `delegate`, and is
   asked when it is `owner`.
5. **Measurement.** The record gives the product lines added beside the roughly 20 shell
   lines of `cmd_push`, the lines of the new guard, and the running total.

## Expected size

About 280 lines added: product code about 100 (the walk about 50), tests about 180.

## Risks

- **A range merged by v0.3.0 has unsigned done commits.** The cutover pushes `main` before it
  switches hooks.
- **`push = owner` is not enforced against a harness here.** The deny rule in each harness
  baseline and its doctor check come with the plan that writes the baselines.
