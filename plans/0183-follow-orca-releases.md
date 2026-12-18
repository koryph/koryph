---
issue: none
spec: specs/orca.md
status: approved
size: 65
files:
  - internal/doctor/orca.go
  - internal/doctor/orca-versions.toml
  - internal/doctor/orca_test.go
  - internal/cli/orca_test.go
  - specs/orca.md
  - docs/user/install.md
  - docs/user/troubleshooting.md
verify:
  - make lint
  - go test -count=1 -v -run '^(TestOrca|TestSteady$)' ./internal/doctor ./internal/cli
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0183: follow Orca's releases

Orca releases about once a day, and the owner keeps its automatic updates on. Today `koryph setup`
refuses its settings step on every Orca but 1.4.291: `internal/doctor/orca-versions.toml` states
only that minimum, and F21 allows no version above it while no maximum is stated. So setup breaks
the day Orca updates.

A version number does not say whether Orca's calls still work. Setup will work on the minimum and
every later version, and check what Orca does instead: it succeeds only when Orca's runtime and
Orca's store agree, before and after, on the four permissions koryph controls: the default,
`claude`, `codex` and `grok`. Doctor loses the maximum and its warning that automatic updates are
on. Settings it cannot read stay `FAIL`, on every version.

koryph still writes nothing of Orca's: it reads a copy of the store, and setup changes settings
only through Orca's runtime ([F16](../specs/orca.md)). The release review that turns new Orca
versions into plans is already in place outside the product, in
`research_notes/orca-releases/snapshot.sh`.

**Depends on [0180](0180-go-structure-finish.md),** which merges first. Both change
`internal/doctor/orca.go`, `internal/doctor/orca_test.go` and the user page, so they never run at the same time.
The steps name the functions as 0180 leaves them, where each check returns its error.

## Steps

1. **Minimum only.** `orca-versions.toml` keeps `minimum = "1.4.291"`, and its comment says it is the
   lowest Orca this koryph works with. `orcaRange` returns the line `<version>, minimum <minimum>`
   and whether the version is below it. `checkOrca` loses its "above the maximum" warning.

2. **Doctor's `orca:settings`.** `automaticUpdates` being on is no longer a warning; its value stays on
   the line. Each `FAIL` of the check ends its reason with ` on Orca <version>` when the version is
   known. A default, or an override of `claude`, `codex` or `grok`, that is none of Orca's five
   choices (`own`, `ask`, `accept-edits`, `auto`, `full-access`) is `FAIL` too: koryph cannot tell
   what it allows. Nothing else changes.

3. **One comparison.** A small function takes a default and the overrides, from Orca's runtime or its
   store, and returns the four permissions as one comparable value. An agent with no override has an
   empty one. It returns an error when the default or the overrides object is missing, or one of the
   four is none of the five choices.

4. **One store read for setup.** A second function calls `orcaDocument` and returns the document and
   its four permissions from step 3. Any error becomes a refusal (`orcaRefused`, exit 3) that keeps
   the reason; `orcaDocument` and doctor keep their failures as they are.

5. **Setup's guard,** in `ConfigureOrca`:

   1. Orca is `ready`, as today. `checkOrca` then judges the version, in place of setup's own test; its
      finding becomes a refusal.
   2. `settings.getAgentLaunch` gives the four permissions (step 3), or setup refuses. An Orca without
      the method refuses the call, which is a refusal as today.
   3. The store's four are the same, or setup refuses. Nothing has been changed so far.
   4. For each of the four at `full-access`, `settings.mutateAgentLaunch` moves it to `own`. The answer's
      four must be the earlier ones with that one change. This replaces today's check of the one key.
      The line is printed as today.
   5. The store is read once more, also when nothing was changed. Its four must be the expected ones,
      or setup refuses. The approvals line comes from this read.

   Every refusal after the version check ends its reason with ` on Orca <version>`, added in one place.
   0180's returned errors and the other reasons stay as they are.

6. **Spec.** In `specs/orca.md`:

   - F15 and AC2: automatic updates on is no warning; the key is still printed. Another agent at full
     access, telemetry and artifact sharing stay warnings.
   - F15 and AC3: settings that cannot be read fail on every version, and so does a permission of the
     four that is none of Orca's choices. The line names the version when it is known.
   - AC16: a permission that cannot be read and an approvals mismatch together fail, naming both.
   - F17 and AC14: a release states the lowest Orca it works with and no highest. The `orca` check
     fails below it and passes at or above it; the other checks judge for themselves.
   - F21 and AC18: setup makes its calls on the minimum or any later version, and succeeds only as step
     5 says. The refusals gain an answer that is incomplete or holds an unknown choice, a store that
     cannot be read or differs from the runtime, and a change the store does not show. AC18's refusal
     "on a version above the minimum with no maximum" becomes "on a version below the minimum".
   - "Orca range" becomes "Orca minimum" in What changes elsewhere and Order of building.

7. **User page.** In `docs/user/troubleshooting.md`, the `orca` row, the sentence on
   `orca:settings` warnings and the one on the versions setup makes its calls on say the same.

8. **Tests,** in the tables that exist:

   - `TestOrcaRange`: remove the three rows with a maximum, since none exists any more; add one row
     below the minimum and one at it.
   - `TestOrcaVersion`: one patch above the minimum is `ok`.
   - `TestOrcaSettings`: its table of payloads runs one patch above the minimum, so each existing
     failure, full access and unreadable settings among them, is proved there and names the version.
     "Automatic updates on" becomes `ok` with `automaticUpdates=true` on the line. New rows: a default
     koryph does not know, and a default that is no string beside an approvals mismatch, naming both.
   - `TestOrcaConfigure`: the store's content comes from the row's first runtime answer, and the fake
     runtime replaces it with its last answer's just before sending that answer. So a store read too
     early or too late fails. A row can set either content itself. The check on whether `sqlite3` ran
     becomes an exact count: two on success.
     - The row one patch above the minimum, which expected a refusal, becomes one patch below it. The
       four-change row runs one patch above and passes.
     - New refusal rows: an answer with a default of `own` and no overrides; an answer with an unknown
       choice; a first store that differs from the runtime, with no change sent; a change answered
       `own` that the store never shows; a change answered `own` for the agent asked for while another
       of the four turns `full-access`; and a store that cannot be read after the change.
   - `TestOrcaSupervisorApproves`' mismatch, with nothing else wrong, runs one patch above the minimum
     and is `FAIL`. It, `TestOrcaTypeNames` and the refusal rows take the new ending.
     `TestSteady` is unchanged.

## Why koryph, not Orca

Orca has no supported command for these settings; the request for one is drafted. Until it exists,
koryph uses Orca's internal calls and has to notice by itself when they change.

## Expected size

About 65 added product lines and 45 removed, all in `internal/doctor/orca.go`: 5 for the version in
doctor's line, 5 for unknown choices, 20 for the comparison, 15 for setup's store read and 20 for its
guard. Setup's own version test, the maximum and the one-key check go. Tests: about 50 added and 15
removed. Docs: about 25 changed lines in the spec and 4 in the user page.

## Risks

- **A new permission choice in Orca** is refused by setup and fails doctor until koryph knows it. That
  is meant: a renamed `full-access` would otherwise pass. The release review catches it.
- **A refusal after a change leaves the change made.** Its line is already printed, the refusal sends
  the owner to `koryph doctor`, and running setup again is safe.
- **An Orca that answers before it saves,** or a setting changed by hand during setup, makes setup
  refuse. At 1.4.291 Orca saves first (F21).
- **Plan 0181 also lists `specs/orca.md`,** so it runs after this one.

## Owner answers

The owner, 2026-12-18:

1. This plan merges before the third Orca run's sitting. Plan 0181 is then edited to accept the Orca
   version that is current, approved again and restaged on the new main.
2. The old staging records move to `$C/old-pin/`. Nothing is deleted.
3. Doctor's warning that automatic updates are on is dropped, in this plan.
4. The coordinator checks for a new Orca version before any Orca plan or recorded run. No hook.

Planner's choice, not put to the owner: the release review lives only in research_notes. Its
snapshots are about 1 MB a version, and the version last reviewed is a working record, not part of
koryph.

## After the merge

Plan 0181 names 1.4.291 in staging step 1, the run's AC19 step, row S1 and Carried evidence. Its
Result takes exactly one Orca version line, but the restart in cue 7 may install an update. Its edit
settles both.
