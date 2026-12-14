<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Review

An agent as [independent](#independence) of the author as the project requires reviews every
change. Owner review follows [autonomy](workflow.md#autonomy). This page is what both check.

## Evidence, not claims

- Read the verify output itself: for each `verify:` line, the record of the supervisor's
  [job](workflow.md), the directory `koryph/jobs/<name>/` in the one that
  `git rev-parse --git-common-dir` names. A record is that line's when its `line` is that line or
  the `koryph remote` command that runs it and its `commit` is the branch's tip; it is a pass only
  when its `status` is `0`. "Tests pass" from the implementer is not evidence.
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

| Expectation                       | Checked by                    | Measured                                                                                                                                                                                            |
| --------------------------------- | ----------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Concise                           | merge gate, reviewer, auditor | product lines against `size:`; nothing no step or the spec names; no second copy of logic, configuration or prose; a clear form kept over a shorter one that is harder to read                      |
| Correct                           | reviewer                      | every applicable acceptance criterion met and every `verify:` command passing, shown by the verify output; a non-functional requirement only where it gates ([verdict](#verdict))                   |
| Understandable                    | reviewer                      | a casual reader follows each file; functions do one thing; names say what things are; the code follows its language's idiom as the plan's guide pages state it, beyond what its tools already check |
| Briefly and truthfully documented | reviewer                      | no false statement; no sentence that breaks AGENTS.md's Markdown rule or explains what the reader knows                                                                                             |
| Efficient                         | reviewer                      | no repeated work (re-running unchanged checks, polling where an event exists), no unbounded loops or queues                                                                                         |
| Secure                            | hooks, reviewer               | no secrets or bypass flags, nothing exposed beyond loopback, least privilege; a guard fails closed and stops the ordinary form of a mistake                                                         |
| Reusable                          | reviewer, auditor             | other components reached only through their contracts; contract changes in their own plan; no file every feature must edit                                                                          |
| Regression-proof                  | tests, reviewer               | a deterministic test per acceptance criterion ([testing](testing.md)); a fix adds a test only where none exists                                                                                     |

## Verdict

Reply `PASS` (no open gating finding) or `FAIL`, then the count of open gating findings, then at
most five numbered findings with `file:line`, most severe first; the count covers all of them.
Only five kinds are gating and send work back:

1. an applicable acceptance criterion is not met or a `verify:` command fails, whatever it is
   called; a non-functional requirement only when its Gate column says `yes`, in the spec or in
   the `specs/project.md` row it inherits, and then as checked by what its Observed by column
   names, which may be the review or the release audit. A target written as to be measured has no
   threshold and cannot gate until the owner sets one;
2. a guard lets through the ordinary form of a mistake (quote the command);
3. a statement in a doc is false;
4. a change no step or the spec requires, or beyond the fix an accepted finding names, including
   a test that covers nothing required or duplicates another; building an advisory suggestion or
   a `Proposed, not built` item is such a change;
5. a removed or weakened test the plan does not name.

Mark each gating finding with its kind. A missed target the spec does not mark a gate is reported
with its measured value and is not gating ([specs](specs.md#rules)). Every other finding is
recorded and queued for at most one trim plan per release. Each finding gives its fix's added
lines and what could be deleted instead. Formatting is `koryph fmt`'s job. One full review per
plan; after a fix cycle, review only the fix ([refinement](#refinement)) and re-check each finding
still open, which stays in the count.

## Refinement

`S` is the plan's `size:`. Review and fix cycles alternate until a rule below stops them:

```mermaid
flowchart LR
  I[implement] -.->|over size_cap x S| SR[stop for the scope review;<br/>what is still over goes to the owner]
  I --> R[review: count open<br/>gating findings]
  R -->|none| D[done: record the numbers]
  R -->|some: the first review,<br/>or fewer than last review| F[fix cycle: only what the<br/>accepted findings name]
  F --> R
  R -->|not fewer| O[stop: the owner splits the plan,<br/>re-plans it, or accepts known limits]
  R -.->|more work past fix_cycles,<br/>or after none were open| W[Past the cycles: reason in the note;<br/>the card warns; accepted as<br/>the autonomy mode says]
  W -.-> F
```

- The [merge gate](workflow.md) counts the product lines implementation and every fix cycle
  together add against `main`. A path's lines are uncounted, test, doc or product by the first of
  the `refinement.uncounted`, `tests` and `docs` globs it matches; `plans/` is never counted.
- Over `S` product lines the merge requires a line `Over target: <reason>` in the note, saying what
  the extra lines are for.
- `S` includes the structure the language's idiom needs: packages, returned errors, help,
  diagnostics. An overrun is judged by what its lines are for: readability and ease of debugging
  are not traded for size, and a line no step or the spec names, or a test that covers nothing
  required, stays a gating finding ([verdict](#verdict)).
- Over `size_cap × S` product lines (default 2) the work stops for a scope review: a
  planning-tier read of every product line against the plan and the spec, at the project's
  review [independence](#independence). What is still over goes to the owner: `koryph merge`
  refuses it without the owner's `OVERSIZE=<reason>`, and with it the done commit counts only when
  an approver's key signs it. The refusal names the scope review; the engine does not check that
  it happened.
- Tests and docs have no line target and are judged on what they cover: each added test by the
  acceptance criterion or step it covers and by failing without the code it tests.
- Implementation holds to the plan's steps and the spec. An idea beyond them goes in the note
  under `Proposed, not built` for the owner to read; no agent builds or accepts it. The card
  prints the note under `claims`, control characters other than tab and newline dropped and
  trailing newlines trimmed, and the done commit's message holds that text after git's whitespace
  cleanup.
- A fix cycle changes only what its accepted findings name; the reviewer checks that nothing else
  moved. Cycle 1 runs when the first review has open gating findings; a later cycle only when
  that count fell since the review before.
- A plan has `fix_cycles` cycles (default 3). A further cycle, or work after no gating finding is
  open, needs a strong reason. The engine has no finding history, so the reviewer declares either
  case with a line `Past the cycles: <reason>` in the note. Where merge is the owner's step the
  owner accepts the reason; where it is delegated, the coordinating session does once the
  independent reviewer agrees the reason holds.
- The note states the cycles used in exactly one line `Fix cycles: <n>`, a whole number.
  `koryph merge` refuses a note without exactly one such count, and one whose `<n>` is over
  `fix_cycles` without a `Past the cycles:` line whose reason is not the placeholder `<reason>`.
  The card warns with both numbers when `<n>` is over `fix_cycles`, and otherwise whenever the note
  holds such a reason. The engine checks that the lines are there; the review, that they are
  true.
- When the loop stops with findings open, the owner splits the plan, re-plans it with a new
  `size:`, or accepts the findings as known limits.
- A plan is approved only when it is next to be built.
- The plan's review record keeps each cycle's gating count, the lines it added from its start
  commit, and the stop reason.

### Releases

The same loop runs on an independent audit of each release ([auditor](../roles/auditor.md)): its
gating findings start the release's fix cycles, each bound as a plan's are. Reviews of the
audit's fixes belong to the audit. A project adopts a release only when no gating finding is open
beyond known limits the owner accepted.

### Settings

`size_cap` and `fix_cycles` are keys of `[refinement]` in `koryph.toml` on `main`. The merge
gate reads them and the `uncounted`, `tests` and `docs` globs; the review card shows
`fix_cycles`. A setting changes only through a plan that cites the recorded cycles, sizes and
stop reasons of the plans since its last change. `size_cap` is at least 1 and `fix_cycles` a
whole number above 0. `ceiling`, also a key of `[refinement]`, is a whole number, 0 for none: past
it `koryph doctor` and the review card warn with the product total, and nothing is refused.
