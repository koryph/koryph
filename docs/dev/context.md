<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# How agents find context

```mermaid
flowchart LR
  A[AGENTS.md] --> R[docs/README.md]
  R --> I[docs/*/README.md]
  I --> P[one page or decision]
  A --> L[plan]
  L -->|if the plan names one| S[spec]
  A -.-> N[nested AGENTS.md<br/>planned]
```

Load only what the task needs, by following indexes from `AGENTS.md`, never by reading
directories: [docs/README.md](../README.md) (index of indexes), then one directory index
(`docs/*/README.md`, a "read when" line per page), then one page or decision record. The plan
you work on, and its spec if it names one, are always relevant. `make lint-docs` fails when a page is missing from
its index; `make plan-status` lists plans from their frontmatter, so plans and specs need no
hand-kept index. A nested `AGENTS.md` per component (Codex and Grok read it by directory) is
**Status:** planned; add a `CLAUDE.md` containing `@AGENTS.md` beside it.

## Where memory lives

- **This repository** is read by every harness and reviewed in diffs: rules and decisions every
  agent must follow. A rule that matters to more than one harness goes here, never only in a
  harness's memory.
- **Claude memory** (`~/.claude/projects/<project>/memory/`) is read by Claude only and not
  reviewed: the owner's personal preferences and pointers, kept small, old material archived.
  Codex and Grok memory, each read by that harness only, holds nothing project-specific.
- **Tracker memories (`bd remember`) are not used**: any harness running `bd prime` loads them
  all, and the tracker holds coordination only.

## Keeping it small

- Index lines say when to read a page, not what it says.
- Reviewers apply the Markdown check in [review.md](../../assets/docs/review.md).
- Split a page when part of it is only needed for some tasks, and index the parts.
