---
issue: none
spec: specs/engine.md
status: approved
size: 450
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

# 0042: Merging a plan in Go

Follows [0041](0041-engine-review.md): `koryph merge <slug> <NOTE>` checks a plan branch,
fast-forwards `main` to it and ends with the signed commit that marks the plan done and carries
its review record ([spec](../specs/engine.md), Guards and Autonomy). Nothing is wired in until
the cutover. Part of AC3 and AC14.

## Steps

```mermaid
flowchart TD
  A[koryph merge slug NOTE] --> B{main clean, plan approved,<br/>size within the gate,<br/>every commit in scope,<br/>every author trusted,<br/>no merge commits}
  B -- no --> R[refused: main unchanged]
  B -- yes --> C{main moved?}
  C -- yes --> D[rebase a detached copy,<br/>run every verify: command]
  D -- fails --> R
  C -- no --> E[the review card]
  D --> E
  E --> F{autonomy.merge}
  F -- owner --> G[confirm the commit id]
  F -- delegate --> H
  G --> H[fast-forward main,<br/>signed done commit:<br/>NOTE as body, numbers as trailers]
  H --> I{signature allowed<br/>for this step?}
  I -- no --> U[main reset to where it was]
  I -- yes --> J[merged; the branch is deleted<br/>unless checked out or moved]
```

1. **Checks before anything runs.** As `cmd_merge` does, in its order and wording: a clean
   `main`; the branch exists and shares history with `main`; the plan is approved; the size
   gate (added lines at most twice `size:`, plan files left out, unless `OVERSIZE` in the
   environment gives a reason); every commit's files inside the plan's `files:` and every
   author in the trust lists; no merge commits.
2. **Rebase and verify.** When `main` has moved: rebase a detached copy in a temporary
   worktree with reproducible ids, run each `verify:` command there with `sh -c` (no input,
   `CONFIRM` and `OVERSIZE` removed from its environment), stop at the first failure naming
   it, and check the rebased commits again. The temporary worktree is always removed.
3. **The card and the confirmation.** The card of 0041 with `NOTE`, which must be a readable,
   non-empty file. With `autonomy.merge` set to `owner` the run confirms the exact commit as
   today (`CONFIRM` of at least 12 characters, or `y` on a terminal); set to `delegate` it
   does not ask. `main` must not have moved since the card.
4. **The done commit.** `main` is fast-forwarded to the confirmed commit, then one signed
   commit sets `status: done`. Its subject is `docs(plans): mark <slug> done`; its body is
   `NOTE`, cleaned as on the card; its trailers are `Added:` (the measured added lines),
   `Size:` (the plan's), `Oversize:` (the reason, when given) and `Delegated: merge` when git
   does not verify the signature against the approvers alone. The signed commit, its
   trailer, its check and its rollback are the ones 0039 wrote inside the approval, moved
   into one function both commands call. A delegate's key counts when `autonomy.merge` on
   `main` is `delegate`, the plan leaves `koryph.toml` and `trust/` alone and no `OVERSIZE`
   was given.
5. **All or nothing.** A done commit that fails, or whose signature does not count, puts
   `main` back where it was before the fast-forward; the branch is untouched. v0.3.0 left
   `main` fast-forwarded with the plan not marked done.
6. **The branch.** Deleted when it is not checked out and still at the merged tip; otherwise
   the run says how to remove it.
7. **Not carried over.** The check of installed files against their checksums (nothing is
   installed), the refusal outside the dev shell (the package carries its tools), git notes.
8. **Tests.** Subtests named with the suite assertions of sections 5, 6, 11, 13 (the merge
   case), 23 (the author recheck), 30 and the size gate; section 7's assertions ported to the
   new outcome of step 5 and named for it. Plus: the done commit's body is the note and its
   trailers the measured numbers; a merge without a note is refused; a delegate merges
   without confirming when the setting is `delegate` and the commit says so; the same key is
   refused, with `main` unchanged, when the setting is `owner`, when the plan touches
   `trust/`, and when `OVERSIZE` is given.
9. **Measurement.** The record gives the product lines added beside the shell lines they
   replace (`cmd_merge`, `rebase_and_verify`, `check_commits`, `check_size`, `confirmed`,
   about 115) and the running total, with a warning when the plan passes 1.25 per line.

## Expected size

About 450 lines added: product code about 180, tests about 270.

## Risks

- **A delegate's merge is not confirmed by a person.** That is the setting's meaning; the
  checks, the verify commands and the signed record are unchanged, and `koryph push` (next
  plan) refuses a range whose done commit no allowed key signed.
- **Verify commands run with the caller's rights**, as today; they come from the approved plan
  on `main`.
