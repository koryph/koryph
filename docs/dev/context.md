<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# How agents find context

Load only what the task needs, by following indexes from `AGENTS.md`, never by reading
directories: [docs/README.md](../README.md) (index of indexes), then one directory index
(`docs/*/README.md`, a "read when" line per page), then one page or decision record. The plan
you work on and its spec are always relevant. `make lint-docs` fails when a page is missing from
its index; `make plan-status` lists plans from their frontmatter, so plans and specs need no
hand-kept index. A nested `AGENTS.md` per component (Codex and Grok read it by directory) is
**Status:** planned; add a `CLAUDE.md` containing `@AGENTS.md` beside it.

## Where memory lives

- **This repository** is read by every harness and reviewed in diffs: rules and decisions every
  agent must follow. A rule that matters to more than one harness goes here, never only in a
  harness's memory.
- **Harness memory** (Claude's `~/.claude/projects/<project>/memory/`, Codex, Grok) is read by
  that harness only and not reviewed: the owner's personal preferences and pointers, kept small,
  nothing project-specific.
- **Tracker memories (`bd remember`) are not used**: `bd prime` loads them all into every
  session, and the tracker holds coordination only.

## Keeping it small

- Index lines say when to read a page, not what it says.
- Reviewers apply the Markdown check in [review.md](review.md).
- Split a page when part of it is only needed for some tasks, and index the parts.
