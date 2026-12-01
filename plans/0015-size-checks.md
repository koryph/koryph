---
issue: none
spec: specs/project-assets.md
status: approved
files:
  - assets/scripts/*
  - assets/workflow.mk
  - assets/docs/*
  - koryph.toml
  - tests/workflow/*
  - upgrade/pending/*
  - docs/user/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0015: Size checks

Unchecked growth is what ended the previous codebase. Large agent-built projects cap change and
file size mechanically (Codex: modules near 500 lines, changes near 800). This plan adds two
cheap size signals. First plan of `v0.2.0`; follows [0014](0014-self-host.md).

## Why koryph, not Orca

Orca shows diffs. It does not compare a change with what its plan said it would cost.

## Steps

1. **Change size at merge.**
   - A plan's front matter may carry `size: <lines>`: the lines it expects to add plus remove.
   - `plan.sh merge` prints the branch's added plus removed lines (installed files excluded)
     beside that number, and a warning line when the branch is more than twice the plan.
   - It never refuses: the owner sees it at the confirmation they already give.
2. **File size lint.**
   - `assets/scripts/size.sh` lists tracked text files longer than `lint.max_file_lines`
     (default 500), skipping installed files, Markdown and `lint.max_file_lines_exclude`.
   - `workflow.mk` adds it to `lint` as `lint-size`. It never runs in a hook.
   - Each finding uses the refusal form and says: split the file, or add an exclusion with a
     plan.
3. **Formats.** `assets/docs/plans.md` documents `size:`. The reviewer role compares it with
   the diffstat, as today, now from one number.
4. **Tests.**
   - Merge prints the comparison, and warns only past twice the plan's size.
   - A plan without `size:` merges with a "no size given" line.
   - A 501-line file fails `make lint`; excluding it passes; an installed file is ignored.
5. **Upgrade note.** A project with files over the default raises the limit or excludes them
   in `koryph.toml`.

## Expected size

About 110 lines added.

## Risks

A line limit can be met by splitting a file badly. It is a prompt for review, not proof of
good structure; the auditor role covers what a count cannot.
