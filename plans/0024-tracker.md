---
issue: none
spec: none
status: approved
size: 10
files:
  - flake.nix
  - AGENTS.md
verify:
  - make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0024: koryph's own tracker

koryph issues now live in their own Beads tracker, the `koryph/koryph-beads` repository (prefix
`kp`), set up on 2026-12-02 the same way as the first project's. Nothing in koryph points at it yet.

## Why koryph, not Orca

It is koryph's own development setup.

## Steps

1. **`flake.nix`:** the dev shell sets `BEADS_DIR` to the `koryph-beads` checkout beside the
   primary checkout, resolved through git's common directory so every worktree gets the same
   answer; a `BEADS_DIR` already set wins. Same lines as the first project's `flake.nix`.
2. **`AGENTS.md`:** the commands table gains `bd ready` / `bd show <id>`, with the tracker
   holding coordination only (no ids in docs or code, as already ruled).

## Expected size

About 10 lines added.

## Risks

None; projects that install koryph keep their own trackers, which this does not touch.
