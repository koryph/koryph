---
issue: none
spec: none
status: approved
size: 100
files:
  - AGENTS.md
  - README.md
  - agents/roles/implementer.md
  - docs/README.md
  - docs/decisions/0001-reboot.md
  - docs/decisions/0003-project-assets.md
  - docs/dev/architecture.md
  - docs/dev/context.md
  - docs/dev/review.md
  - docs/dev/security.md
  - docs/dev/testing.md
  - docs/dev/workflow.md
verify:
  - make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0027: Trim the maintainer docs

From the v0.1.0 audit. Each rule gets one home: `AGENTS.md` for session rules, the workflow guide
for the loop and where checks run, decision records for why. Keep the signed-plan, scope and
review rules, the Runaway checks and Supervising sections, and every index link.

## Steps

1. **`docs/dev/workflow.md`:** drop the diagram that repeats the numbered loop; compress approval
   and merge. Keep where checks run and the `assets/` layout.
2. **`docs/dev/security.md`:** keep the vault invocation and the permissions agents need; link to
   the compute rules; one line per known limit. Drop the action table (it repeats `AGENTS.md`
   and the workflow guard table).
3. **`docs/dev/context.md`:** one route through the indexes and short rules for repository,
   harness and tracker memory, instead of the diagram and layer table.
4. **`docs/decisions/0003-project-assets.md`:** the reasons and rejected designs only; release
   scope is the spec's Kept table.
5. **`docs/decisions/0001-reboot.md`:** drop old codebase counts and the table restating today's
   guard rails. Keep why orchestration belongs to Orca, signed plans, and no pre-release
   compatibility.
6. **`docs/dev/testing.md`:** the targets that exist, the installed-asset fixture, the pinned
   `PATH`, the two platforms. Drop hypothetical targets and rules `AGENTS.md` and the review
   guide already state.
7. **`docs/dev/architecture.md`:** replace the stale diagram and status with links to the README
   and decision 0001; keep component and contract boundaries.
8. **`README.md`:** lead with the shipped CLI and compute runner; replace the planned-component
   list with the Orca spike dependency.
9. **`AGENTS.md`, `agents/roles/implementer.md`, `docs/README.md`, `docs/dev/review.md`:** state
   the file-list rule and its stop once; shorten toolchain, Markdown and navigation guidance;
   cut the role's repeated scope, hook and permission rules; keep `docs/README.md`'s `planned`
   convention only; shorten the review sequence the workflow guide already gives.

## Expected size

About 100 lines added, 340 removed.

## Risks

- A rule dropped instead of moved. The reviewer lists every rule removed and where it now
  lives.
