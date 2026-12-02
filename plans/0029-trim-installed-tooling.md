---
issue: none
spec: none
status: draft
size: 20
files:
  - assets/hooks/commit-msg
  - assets/scripts/doctor.sh
  - assets/scripts/lib.sh
  - assets/scripts/plan.sh
  - assets/scripts/review.sh
  - docs/user/config.md
  - koryph.toml
  - tests/workflow/*
verify:
  - make lint
  - make test-workflow
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0029: Trim the installed tooling

From the v0.1.0 audit. No behaviour changes except the two retired keys.

## Steps

1. **`plan.sh`:** drop the header command list (`make help` has it) and the diffstat after the
   review card; one `git status --porcelain=v1 --untracked-files=no --no-renames` read for the
   owner commands' tracked-change check, keeping the stopped-`git am` refusal; let `merge-base`
   and `rev-list` reject invalid ranges instead of checking them first.
2. **`review.sh`, `doctor.sh`:** drop the header synopses that repeat `workflow.mk` and the user
   guides.
3. **`lib.sh`, `docs/user/config.md`:** retire `lint.max_file_lines` and
   `lint.max_file_lines_exclude`, inert since 0015; one complete formatter example; shorter
   policy prose and known limits.
4. **`koryph.toml`:** keep only the Go formatter; the rest equals the defaults.
5. **`commit-msg`:** drop the stray autosquash comment.
6. **Tests:** update only assertions whose expected text these steps change.

## Expected size

About 20 lines added, 70 removed.

## Risks

- A project that set a retired key gets a doctor finding. No project has installed koryph yet.
