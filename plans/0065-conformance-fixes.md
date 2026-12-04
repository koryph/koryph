---
issue: none
spec: specs/engine.md
status: draft
size: 120
files:
  - internal/engine/*
  - assets/docs/plans.md
  - docs/user/troubleshooting.md
  - docs/user/install.md
  - docs/dev/security.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0065: Close what a check against the criteria found

Independent of [self-hosting](0054-engine-self-hosting.md), whose files it leaves alone: a
read of `main` against every criterion of the [spec](../specs/engine.md) by another harness
found two guards that let an ordinary mistake through, one command that is not idempotent,
five statements that are false, and criteria whose tests would pass on the ordinary mistake.

## Steps

```mermaid
flowchart TD
  E[an edit of an approved plan on main,<br/>signed like every commit of the clone] --> Q{last change of the plan<br/>is its approval commit?}
  Q -- no --> R[work on the plan is refused<br/>until koryph approve]
  Q -- yes --> W[work proceeds]
  P[koryph push] --> H{hooks installed<br/>in this clone?}
  H -- no --> X[refused: koryph setup]
  H -- yes --> G[pre-push checks the merge record]
```

1. **An approval is its own commit.** A plan counts as approved only when the last commit
   that changed it on `main` is the one `koryph approve` wrote (its subject), signed by a key
   that counts: a signed edit of an approved plan no longer carries the approval.
   `koryph approve` approves a plan whose status already reads `approved` when that last
   commit is not its approval, so the documented way to change scope works.
   `assets/docs/plans.md` says so.
2. **`koryph push` refuses without the hooks**: the merge-record guard runs in the pre-push
   hook, so in a clone where `koryph setup` has not run the push is refused with that next
   step.
3. **`koryph setup <branch>` a second time changes nothing** when the name is already
   stored.
4. **Messages and sentences that state what is true**: the pre-push refusal of a merge
   commit tells the user to make the branch linear (`koryph merge` refuses the same range);
   the merge's missing-trailer refusal says to amend the commit; doctor's missing trust file
   finding drops the consequence it overstates; doctor's signing-key line and the
   troubleshooting row say who needs a key when a step is delegated; the install page says
   what a release requires of the checkout (untracked files do not count).
5. **Known limits, one line each** on the security page: a link inside an HTML comment
   satisfies the docs index; `koryph diff` in a shallow clone without the merge base returns
   the pager's status; a first push of `main` to an empty remote is not checked for records.
6. **Tests that would fail on the ordinary mistake**: steps 1 to 3; `git status` is clean
   directly after the first setup (AC2); a delegate's merge of a plan whose files match
   `koryph.toml` is refused (AC14); a version that disagrees with `VERSION` leaves no tag
   here or on the remote (AC15); a reviewer with no model named reaches `session`, and the
   card and the done commit state `model` (AC17); a release and a compute job in a clone
   whose main branch is `trunk` (AC19); a project's own `fmt::` step runs beside the
   engine's (AC20); a link's heading in a role page resolves, and no role page or shared
   rule tells an agent to recall a rule from memory (AC12).
7. **Measurement.** The record gives the product lines added and the running total.

## Expected size

About 120 lines added: product code about 20, pages about 8, tests about 90.

## Risks

- **A plan approved before this change** whose last commit is a signed edit must be approved
  again. None is open here.
- **Left to the release audit**: the tests still depend on their siblings under a `-run`
  filter; no test proves that only `push`, `release` and `remote` reach another machine
  (AC7); a cold Go module cache makes `go test` fetch two modules (AC8, after self-hosting,
  which changes the same file).
