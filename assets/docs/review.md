<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Review

An agent as [independent](#independence) of the author as the project requires reviews every
change. Owner review follows [autonomy](workflow.md#autonomy). This page is what both check.

## Evidence, not claims

- Read the verify output itself. "Tests pass" from the implementer is not evidence.
- Ask for the failing run of each acceptance criterion's test ([testing](testing.md)); a result
  that depends on timing, the host or a retry is a defect, not a pass.

## Independence

A session that saw the implementation never reviews it. Beyond that, a review reaches one of
three levels, strongest first: `harness` (the reviewer runs in another harness than the
implementer), `model` (the same harness, with a model named for both roles and the two
different) and `session` (anything less). koryph derives the level from the user's settings in
`~/.config/koryph/tiers.toml` (`$XDG_CONFIG_HOME/koryph/` when that is set): the harness each
role runs in, and each role's model there.

```mermaid
flowchart LR
  S[user's settings] --> Q{another harness?}
  Q -- yes --> H[harness]
  Q -- no --> M{both models named<br/>and different?}
  M -- yes --> O[model]
  M -- no --> N[session]
```

`review.independence` in `koryph.toml` on `main` is the least a project accepts (default
`session`). The review card, `koryph doctor` and the done commit's `Independence:` trailer state
the level; `koryph merge` refuses one below it.

## Runaway checks

Answer each for every change; a "yes" with no reason in the plan is a finding.

1. **Does Orca, a harness or git already do this?** Add only what is missing.
2. **Does it add machinery** (a daemon, a protocol, a scheduler, a cache, a new check, a
   generator)? Then it needs its own decision record.
3. **Is there a second copy** of logic, configuration or prose that already exists elsewhere?
   Remove the cause instead of adding a check that they agree.

## Expectations

Every change is held to these.

| Expectation                       | Checked by                    | Measured                                                                                                                                              |
| --------------------------------- | ----------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| Concise                           | merge gate, reviewer, auditor | product lines against `size:`, added lines against each [budget](#refinement); nothing no step names; no second copy of logic, configuration or prose |
| Correct                           | reviewer                      | every acceptance criterion met, shown by the verify output                                                                                            |
| Understandable                    | reviewer                      | a casual reader follows each file; functions do one thing; names say what things are                                                                  |
| Briefly and truthfully documented | reviewer                      | no false statement; no sentence that breaks AGENTS.md's Markdown rule or explains what the reader knows                                               |
| Efficient                         | reviewer                      | no repeated work (re-running unchanged checks, polling where an event exists), no unbounded loops or queues                                           |
| Secure                            | hooks, reviewer               | no secrets or bypass flags, nothing exposed beyond loopback, least privilege; a guard fails closed and stops the ordinary form of a mistake           |
| Reusable                          | reviewer, auditor             | other components reached only through their contracts; contract changes in their own plan; no file every feature must edit                            |
| Regression-proof                  | tests, reviewer               | a deterministic test per acceptance criterion ([testing](testing.md)); a fix adds a test only where none exists                                       |

## Verdict

Reply `PASS` (no open gating finding) or `FAIL`, then the count of open gating findings, then at
most five numbered findings with `file:line`, most severe first; the count covers all of them.
Only three kinds are gating and send work back:

1. an acceptance criterion is not met;
2. a guard lets through the ordinary form of a mistake (quote the command);
3. a statement in a doc is false.

Mark each gating finding with its kind. Every other finding is recorded and queued for at most
one trim plan per release. Each finding gives its fix's added lines and what could be deleted
instead. Formatting is `koryph fmt`'s job. One full review per plan; after a fix cycle, review
only the fix and re-check each finding still open, which stays in the count.

## Refinement

`S` is the plan's `size:`. Review and fix cycles alternate until a rule below stops them:

```mermaid
flowchart LR
  I[implement; over size_cap x size<br/>the merge needs OVERSIZE] --> R[review:<br/>count open gating findings]
  R -->|none| D[done: record the numbers]
  R -->|first cycle, or fewer than last review<br/>and the budget is at least fix_floor| F[fix cycle k,<br/>within its budget below]
  F --> R
  R -->|otherwise| O[stop: the owner splits the plan,<br/>re-plans it, or accepts known limits]
```

- The [merge gate](workflow.md) counts the product lines implementation and every fix cycle
  together add against `main`; each cycle counts from its start commit. A path's lines are
  uncounted, test, doc or product by the first of the `refinement.uncounted`, `tests` and `docs`
  globs it matches; `plans/` is never counted.
- Over `S` product lines the merge requires a line `Over target: <reason>` in the note, saying what
  the extra lines are for. Over `size_cap × S` (default 2) it is refused without the owner's
  `OVERSIZE=<reason>`, and with it the done commit counts only when an approver's key signs it. The
  refusal first names the workflow's scope review, a planning-tier read of every product line
  against the plan and the spec; the engine does not check that it happened.
- Cycle 1 adds at most `fix_floor` (default 10) or `fix_share × S` (default 0.25), whichever is
  larger; cycle `k` > 1 at most `fix_share × S × fix_decay^(k-1)` (default 0.5). If the floor
  raised cycle 1, it is the only cycle; otherwise all cycles together add under
  `fix_share × S ÷ (1 − fix_decay)`, half of `S` at the defaults.
- Cycle 1 runs when the first review has open gating findings; a later cycle only when that
  count fell since the review before and its budget is at least `fix_floor`. At the defaults a
  plan gets at most one cycle at 15 or 40 lines, two at 120, four at 400, five at 1,000.
- When the loop stops with findings open, the owner splits the plan, re-plans it with a new
  `size:`, or accepts the findings as known limits. The supervisor never extends it.
- A plan is approved only when it is next to be built.
- The plan's review record keeps each cycle's added lines, its gating count and the stop reason.

### Releases

The same loop runs on an independent audit of each release ([auditor](../roles/auditor.md)):
`S`, fixed for the whole audit, is the lines added since the last audited release (all product
lines for the first), and `audit_share` (default 0.10) replaces `fix_share` in every cycle.
Reviews of the audit's fixes belong to the audit. A project adopts a release only when no
gating finding is open beyond known limits the owner accepted.

### Settings

`size_cap`, `fix_share`, `fix_decay`, `fix_floor` and `audit_share` are keys of `[refinement]` in
`koryph.toml` on `main`. The merge gate reads `size_cap` and the `uncounted`, `tests` and `docs`
globs; the review card shows each fix cycle's budget for the plan's `size:`. A setting changes
only through a plan that cites the recorded
cycles, sizes and stop reasons of the plans since its last change. `size_cap` is at least 1,
`fix_share` and `audit_share` are above 0 and at most 1, `fix_floor` is a positive whole number
and `fix_decay` is strictly between 0 and 1.
