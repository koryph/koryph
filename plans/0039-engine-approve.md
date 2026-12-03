---
issue: none
spec: specs/engine.md
status: approved
size: 260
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

# 0039: Approving a plan in Go, by the owner or a delegate

Follows [0037](0037-engine-hooks.md): `koryph approve` and `koryph status`, and the first part
of the autonomy setting ([spec](../specs/engine.md)). Nothing is wired in until the cutover.
Part of AC3 and AC14.

## Steps

```mermaid
flowchart LR
  A[koryph approve SLUG] --> C{clean main,<br/>plan on main,<br/>valid size}
  C --> S[signed commit:<br/>status approved]
  S --> V{signer}
  V -->|key in trust/approvers| OK[approved]
  V -->|key in trust/delegates,<br/>autonomy.approve = delegate,<br/>plan touches neither<br/>koryph.toml nor trust/| OK2[approved,<br/>Delegated: approve]
  V -->|otherwise| U[commit undone,<br/>refused]
```

1. **Commands.** `koryph approve <slug>` and `koryph status` join the dispatch; an unknown
   command prints the usage and fails.

2. **A clean main.** The owner's commands run on `main` with no staged or unstaged change to a
   tracked file and no `git am` in progress, as v0.3.0's `require_clean_main` checks.

3. **Approve.** The plan must be on `main` with a positive `size:`. The command sets
   `status: approved` in the front matter, changing no other byte of the file, and commits it
   with an SSH signature made by `PLAN_SIGNING_KEY`, else git's `user.signingkey`. A signature
   that does not verify undoes the commit and refuses.

4. **Autonomy.** The configuration gains `autonomy.approve`, `owner` (the default) or
   `delegate`; any other value is refused. The approval check of 0036 then also accepts a key in
   `trust/delegates` on `main`, when the setting is `delegate` and no entry of the plan's
   `files:` matches `koryph.toml` or a path under `trust/`. A delegated approval carries the
   trailer `Delegated: approve`. With `owner`, or without the file, only approvers count.

5. **Status.** `koryph status` prints each plan's status and path from `main`, as
   `make plan-status` does.

6. **Tests.** Subtests named with the suite assertions they port:

   - "make approve signs the approval", "approval commit verifies as G";
   - an unlisted key, a key only in `trust/authors`, and a refused approval leaving `main`, the
     index and the plan unchanged;
   - anything else staged, a working-tree-only change, a staged edit the working tree undoes;
   - a plan without `size:`.

   And for AC14, named for what they show: a delegate's key approves when the setting on
   `main` is `delegate` and the commit carries the trailer; the same key is refused under
   `owner`; a delegate cannot approve a plan whose files include `koryph.toml` or `trust/`; the
   scope guard accepts work under a delegated approval only while the setting allows it; a
   setting in the working tree changes nothing.

7. **Measurement.** The record gives the product lines added beside the roughly 50 shell lines
   they replace (`cmd_approve`, `require_clean_main`, `cmd_status`, `set_status`), the lines the
   autonomy setting adds, and the running total.

## Expected size

About 260 lines added: product code about 110 (the port about 65, autonomy about 45), tests
about 150.

## Risks

- **Rewriting the front matter.** A YAML round trip would reorder or reflow the plan; the
  command replaces the one `status:` line and refuses a front matter without exactly one.
- **A delegate key is only as private as its file.** Who may hold one is the owner's choice
  when they add it to `trust/delegates` through a plan their own key approves.
