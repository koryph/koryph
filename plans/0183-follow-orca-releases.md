---
issue: none
spec: specs/orca.md
status: draft
size: 50
files:
  - internal/doctor/orca.go
  - internal/doctor/orca-versions.toml
  - internal/doctor/orca_test.go
  - internal/cli/orca_test.go
  - specs/orca.md
  - docs/user/troubleshooting.md
verify:
  - make lint
  - '! grep -q -i maximum internal/doctor/orca-versions.toml internal/doctor/orca.go'
  - go test -count=1 -run '^TestOrca' ./internal/doctor ./internal/cli
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0183: follow Orca's releases

Orca releases about once a day, and the owner keeps its automatic updates on. Today `koryph setup`
refuses its settings step on every Orca but 1.4.291: `internal/doctor/orca-versions.toml` states
only that minimum, and F21 allows no version above it while no maximum is stated. So setup breaks
the day Orca updates.

A version number does not say whether Orca's calls still work. This plan checks what they do
instead. Setup works on the minimum and every later version, and refuses when a call fails, answers
in another shape, or leaves a value that doctor's own read of the store does not show. Doctor loses
the maximum, warns when a newer Orca's settings no longer read as expected, and stops warning that
automatic updates are on.

koryph still writes nothing of Orca's: it reads a copy of the store, and setup changes settings
only through Orca's runtime ([F16](../specs/orca.md)).

The release review that turns new Orca versions into plans is already in place outside the product,
in `research_notes/orca-releases/snapshot.sh`; nothing of it is built here.

## Steps

1. **Minimum only.** `orca-versions.toml` keeps `minimum = "1.4.291"`, and its comment says it is the
   lowest Orca this koryph works with. `orcaRange` returns the line `<version>, minimum <minimum>`
   and whether the version is below it. Doctor's `orca` check loses its "above the maximum" warning.

2. **`orcaDocument` returns an error** instead of ending the check. The error holds today's reason
   and next step, and says whether the store's *format* is the problem: `sqlite3` ran and failed, or
   the settings row is missing or is no JSON. A missing `sqlite3`, a missing database and a store
   that changed during the read are not format problems.

3. **Doctor's `orca:settings`.**

   - Above the minimum, a format problem, or a permission key that is missing or of another type, is
     a warning: `Orca <version>'s settings do not read as on <minimum>: <reason>`.
   - Everything else stays `FAIL` on every version: a full-access value it can read, an approvals
     switch that differs or is missing, and the three problems that are not about format. At the
     minimum, or with the version unknown, nothing changes.
   - `automaticUpdates` being on is no longer a warning. Its value stays on the line.

4. **Setup's guard,** in `ConfigureOrca`:

   1. Orca is `ready`, as today. Refuse a malformed version (`Orca <line> is not a version`) and one
      below the minimum (`Orca <line> is below the minimum`).
   2. `settings.getAgentLaunch` answers with agent permissions, as today. An Orca without the method
      refuses the call, and so does setup.
   3. Read the store as doctor does. If that fails, refuse: no change has been made, and none could
      be confirmed.
   4. Make each change with `settings.mutateAgentLaunch`; each answer shows `own`, as today.
   5. If anything changed, read the store again. Refuse unless each changed key is `own` there. The
      lines printed stay as today; the approvals line comes from the last read.

   Each refusal that says to run `koryph doctor` ends its reason with ` on Orca <version>`, unless
   the reason already names the version. The refusals that say to start Orca keep their text.

5. **Spec.** In `specs/orca.md`:

   - F15 and AC3: step 3's warning above the minimum; at the minimum these cases still fail.
   - F15 and AC2: automatic updates on is no warning; the key is still printed.
   - F17 and AC14: a release states the lowest Orca it works with and no highest. Doctor fails below
     it and passes at or above it.
   - F21 and AC18: setup makes its calls on the minimum or any later version and checks what they
     do, as step 4 says. The refusals gain a store that cannot be read and one that does not show
     the change, and name the version. AC18's refusal "on a version above the minimum with no
     maximum" becomes "on a version below the minimum".
   - "Orca range" becomes "Orca minimum" in What changes elsewhere and Order of building.

6. **User page.** In `docs/user/troubleshooting.md`, the `orca` row, the sentence on
   `orca:settings` warnings and the one on the versions setup makes its calls on say the same.

7. **Tests,** as rows of the existing tables:

   - `TestOrcaRange`: remove the three rows with a maximum, since none exists any more; add one row
     below the minimum and one at it.
   - `TestOrcaSettings`: the "automatic updates on" row is removed with its warning. Two rows one
     patch above the minimum, with no settings row and with a default that is no string, are `warn`
     and name the version.
   - `TestOrcaConfigure`: the row one patch above the minimum, which expected a refusal, is removed;
     the four-change row runs on that version instead and passes. New rows: one patch below the
     minimum, a store that cannot be read (no change sent), and a store that does not show the
     change. Rows can set what the `sqlite3` stand-in prints, and the check on whether it ran
     follows step 4's order.
   - `TestOrcaTypeNames` and the refusal rows take the new ending.

## Why koryph, not Orca

Orca has no supported command for these settings; the request for one is drafted. Until it exists,
koryph uses Orca's internal calls and has to notice by itself when they change.

## Expected size

About 50 added product lines, all in `internal/doctor/orca.go`, and 25 removed: 20 for the returned
error, 10 for doctor's warning, 20 for setup's guard. Tests: about 35 added and 10 removed. Docs:
about 25 changed lines in the spec and 4 in the user page.

## Risks

- **A changed format is only a warning.** Doctor then no longer shows that no agent has full access.
  The warning names the version, and setup still refuses a change it cannot
  confirm.
- **A store Orca moved is `FAIL`,** because doctor cannot tell it from an Orca never launched.
- **A refusal after a change leaves the change made.** The refusal sends the owner to
  `koryph doctor`, and running setup again is safe.
- **An Orca that answers before it saves** fails the second read, so setup refuses. At 1.4.291 it
  saves first (F21).
- **Plan 0181 also lists `specs/orca.md`,** so the two never run at the same time.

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
