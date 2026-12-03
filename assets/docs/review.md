<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Review

An agent on a different harness from the author reviews every change, then the owner at
`make merge` and at each push ([workflow](workflow.md)). This page is what both check.

## Evidence, not claims

- Read the verify output itself. "Tests pass" from the implementer is not evidence.
- Ask for the failing run of each acceptance criterion's test ([testing](testing.md)); a result
  that depends on timing, the host or a retry is a defect, not a pass.

## Runaway checks

Answer each for every change; any "yes" needs a reason in the plan or the change goes back.

1. **Does Orca, a harness or git already do this?** Add only what is missing.
2. **Does it add machinery** (a daemon, a protocol, a scheduler, a cache, a new check, a
   generator)? Then it needs its own decision record.
3. **Is there a second copy** of logic, configuration or prose that already exists elsewhere?
   Remove the cause instead of adding a check that they agree.

## Expectations

Every change is held to these.

| Expectation                       | Checked by                    | Measured                                                                                                                                              |
| --------------------------------- | ----------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| Concise                           | merge gate, reviewer, auditor | added lines, measured with git, against `size:` and the [budget](#refinement); nothing no step names; no second copy of logic, configuration or prose |
| Correct                           | reviewer                      | every acceptance criterion met, shown by the verify output                                                                                            |
| Understandable                    | reviewer                      | a casual reader follows each file; functions do one thing; names say what things are                                                                  |
| Briefly and truthfully documented | reviewer                      | no false statement; no sentence that breaks AGENTS.md's Markdown rule or explains what the reader knows                                               |
| Efficient                         | reviewer                      | no repeated work (re-running unchanged checks, polling where an event exists), no unbounded loops or queues                                           |
| Secure                            | hooks, reviewer               | no secrets or bypass flags, nothing exposed beyond loopback, least privilege; a guard fails closed and stops the ordinary form of a mistake           |
| Reusable                          | reviewer, auditor             | other components reached only through their contracts; contract changes in their own plan; no file every feature must edit                            |
| Regression-proof                  | tests, reviewer               | a deterministic test per acceptance criterion ([testing](testing.md)); a fix adds a test only where none exists                                       |

## Verdict

Reply `PASS` or `FAIL`, then at most five numbered findings with `file:line`, most severe first.
Only three kinds are gating and send work back:

1. an acceptance criterion is not met;
2. a guard lets through the ordinary form of a mistake (quote the command);
3. a statement in a doc is false.

Mark each gating finding with its kind. Every other finding is recorded and queued for at most
one trim plan per release. Each finding gives its fix's added lines and what could be deleted
instead. Formatting is `make fmt`'s job. One full review per plan; after a fix cycle, review
only the fix.

## Refinement

`S` is the plan's `size:`. Review and fix cycles alternate until a rule below stops them:

```mermaid
flowchart LR
  I[implement<br/>up to size_cap x size] --> R[review:<br/>count gating findings]
  R -->|none| D[done: record the numbers]
  R -->|first cycle, or fewer than last review<br/>and the budget is at least fix_floor| F[fix cycle k<br/>budget = fix_share x size x fix_decay^k-1,<br/>the first never under fix_floor]
  F --> R
  R -->|otherwise| O[stop: the owner splits the plan,<br/>re-plans it, or accepts known limits]
```

- Implementation and every fix cycle together add at most `size_cap × S` (default 2, the merge
  gate).
- Fix cycle `k` adds at most `fix_share × S × fix_decay^(k-1)` lines (defaults 0.25 and 0.5),
  the first never under `fix_floor` (default 10 lines). All cycles together add under
  `fix_share × S ÷ (1 − fix_decay)`, half of `S` at the defaults; when the floor sets the first
  cycle's budget, that cycle is the only one.
- The first cycle always runs. A later cycle runs only when the review's count of gating
  findings is lower than the review before it and its budget is at least `fix_floor`. At the
  defaults a plan of 15 lines gets one cycle of 10 lines, 40 one, 120 two, 400 four, 1,000 five.
- When the loop stops with findings open, the owner splits the plan, re-plans it with a new
  `size:`, or accepts the findings as known limits. The supervisor never extends it.
- A plan is approved only when it is next to be built.
- The plan's review record keeps each cycle's added lines, its gating count and the stop reason.

### Releases

The same loop runs on an independent audit of each release ([auditor](../roles/auditor.md)):
`S` is the lines the release added since the last audited release, and the first cycle's share
is `audit_share` (default 0.10) instead of `fix_share`. A project adopts a release only after an
audit with no gating finding.

### Settings

**Status:** planned. `size_cap`, `fix_share`, `fix_decay`, `fix_floor` and `audit_share` become
`koryph.toml` keys with the engine's merge command; until then the defaults apply. A setting
changes only through a plan that cites the recorded cycles, sizes and stop reasons of the plans
since its last change.
