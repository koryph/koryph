---
issue: none
spec: specs/engine.md
status: approved
size: 230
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

# 0041: The review card in Go

Follows [0039](0039-engine-approve.md): `koryph review <slug> [NOTE]` prints what a plan branch
would merge, every line measured by git ([spec](../specs/engine.md)). `koryph merge` prints the
same card before it asks. Nothing is wired in until the cutover. Part of AC3.

## Steps

```mermaid
flowchart LR
  B[plan/slug] --> C[koryph review slug NOTE]
  M[(main: plan, size, files)] --> C
  N[NOTE: the reviewer's record,<br/>a file] -.-> C
  C --> O[size against size:<br/>files in or OUT<br/>commits<br/>rebase needed or not<br/>claims: the note<br/>the id to confirm]
```

1. **The card.** `koryph review <slug> [NOTE]` reads only. It prints, as v0.3.0's card does:
   lines added and removed against the merge base and their ratio to `size:` (plan files left
   out); each changed file marked `in` or `OUT` against the plan's `files:`; the commits;
   whether `main` has moved; and the line that names the commit to confirm. One function builds
   it, so the merge command prints the same text.
2. **The note.** `NOTE` is a file the reviewer wrote. The card prints it under `claims`, with
   control characters removed, and says it is not checked. Without it the card says there is
   none. No git note is read or written.
3. **Not carried over.** The side-by-side and worktree views and `review-done`: a diff viewer
   is a harness's or an editor's job. The scan for lines added under a "Known limits" heading:
   known limits are part of the note. `review-note`: the note is a file.
4. **Tests.** Subtests named with the suite assertions they port: the card shows actual against
   expected size; every changed file marked against `files:`; the commits; that the merge will
   rebase; that there is no note; the approval line with the tip's short id; and changes
   nothing; the card shows the note under claims; the note is printed without terminal control
   characters. The record lists the seven assertions not ported (the "Known limits" scan,
   attaching a note, the two views and `review-done`) with the reason in step 3.
5. **Measurement.** The record gives the product lines added beside the roughly 75 shell lines
   they replace (`cmd_card`, `tip_of`, `diff_lines`, the dispatch), the roughly 90 lines not
   carried over, and the running total, with a warning when the plan passes 1.25 per line.

## Expected size

About 230 lines added: product code about 90, tests about 140.

## Risks

- **The owner loses two views.** `git diff main...plan/<slug>` and a harness's own diff show
  the same change; the views come back by plan if they are missed.
