<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0001: Restart koryph as a thin layer

**Date:** 2026-12-01 · **Status:** accepted

## Context

koryph was built inside the the first project repository to dispatch AI coding harnesses across compute
hosts. It reached about 408 thousand lines of Rust in 29 crates: a 106-thousand-line CLI, a
24-thousand-line TUI, a daemon with a leased broker, a planned multi-coordinator protocol, and
test corpora that reproduced the quirks of an earlier Python version. It became as hard to
reason about as the product it served, and both stalled. Its code is kept in
`koryph/koryph-old`.

Since then, orchestrators that run the same harnesses on the user's own subscriptions have
matured; Orca (stablyai/orca) covers much of what koryph was building.

## Decision

- Restart from an empty repository, separate from every project.
- Build koryph as a thin layer: an Orca plugin, a project configurator, and an SSH compute
  runner. Whether Orca is the base is decided by the validation spike (plan 0000) and recorded
  in decision 0002.
- Keep the development workflow the first project adopted on 2026-11-30, as koryph's own copy and the
  reference copy projects adopt:
  - every change through a spec and a plan naming its files; the owner approves plans with
    signed commits, and the scope guard reads plans and `allowed_signers` only from `main`;
  - `main` is linear: merges fast-forward, a stale branch is rebased and verified again, pushes
    are fast-forwards the owner approves;
  - hooks stay under two seconds and never run tests; Conventional Commits; authors must be in
    `allowed_signers`;
  - intent (specs, plans) in the repository, coordination in a tracker; docs never cite ids;
  - a check is added only for a failure that happened or would be costly, when the cause cannot
    be removed instead, and runs only through the plans whose files it guards.

## What went wrong before, and what prevents it now

| Mistake                                                                                                 | Prevention                                                                      |
| ------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| Utilisation became the goal: keep every harness busy                                                    | Work starts only from a signed plan; idle capacity is fine                      |
| Machinery grew to manage its own consequences (gate fan-out, evidence chains, a broker, parity corpora) | Reuse Orca; every new mechanism needs a plan and a decision record              |
| Validation dominated every change                                                                       | Hooks under two seconds; each plan names its checks                             |
| Tests passed or failed by luck, and reruns stood in for fixes                                           | Deterministic tests only                                                        |
| Parallel lanes without file ownership                                                                   | Plans list files; overlapping plans never run together                          |
| Scope kept growing (a TUI, coordinator protocols) before the basics worked                              | Scope is the plan's file list; panels inside Orca instead of a separate console |
| Project rules leaked into the tool                                                                      | koryph is generic; project settings live outside repositories                   |

## Revisit when

The spike rejects Orca, or a plan needs machinery this decision rules out.
