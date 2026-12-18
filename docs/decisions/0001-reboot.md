<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0001: Restart koryph as a thin layer

**Date:** 2026-12-01 · **Status:** accepted; amended 2026-12-18: koryph is the Go engine of [0004](0004-engine.md), no Orca plugin is planned, and koryph starts each standalone role session itself ([0002](0002-orca.md)).

## Context

koryph was built inside a pilot project's repository to dispatch AI coding harnesses across compute
hosts. It grew into a large Rust codebase (a CLI, a TUI, a daemon with a leased broker, a planned
multi-coordinator protocol, parity corpora for an earlier Python version) that became as hard to
reason about as the product it served, and both stalled. Its code is kept in `koryph/koryph-old`.

Since then, orchestrators that run the same harnesses on the user's own subscriptions have
matured; Orca (stablyai/orca) covers much of what koryph was building.

## Decision

- Restart from an empty repository, separate from every project.
- Build koryph as a thin layer: a Go engine that projects consume as a Nix flake input, with
  an SSH compute runner (`koryph remote`). Whether Orca is the base is decided by the validation spike (plan 0000) and recorded
  in decision 0002.
- Keep the development workflow the pilot project adopted on 2026-11-30 ([workflow](../../assets/docs/workflow.md))
  as koryph's own copy and the reference copy projects adopt. Its parts (signed plans, linear
  history, fast hooks, intent in the repository and coordination in a tracker, the rule for
  adding a check) stand unless a later decision here replaces one.

## What went wrong before, and what prevents it now

- Utilisation became the goal. Work starts only from a signed plan; idle capacity is fine.
- Machinery grew to manage its own consequences. Reuse Orca; every new mechanism needs a plan and
  a decision record.
- Validation dominated every change, and reruns stood in for fixes. Each plan names its checks,
  and tests are deterministic.
- Parallel lanes had no file ownership, and scope grew before the basics worked. Plans list
  files and overlapping plans never run together; panels live inside Orca, not a separate console.
- Compatibility and parity layers were built before anything shipped. None before the first
  release.
- Project rules leaked into the tool. koryph is generic; project settings live outside
  repositories.

## Revisit when

The spike rejects Orca, or a plan needs machinery this decision rules out.
