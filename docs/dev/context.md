<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# How agents find context

An agent should load only what its task needs. Everything is reached by following indexes
from one small root, never by reading directories.

```mermaid
flowchart TD
  A[AGENTS.md<br/>always loaded] --> D[docs/README.md<br/>index of indexes]
  D --> DV[docs/dev/README.md] --> P1[one page]
  D --> U[docs/user/README.md]
  D --> R[docs/decisions/README.md] --> P2[one record]
  A --> PL[plans/slug.md] --> SP[specs/slug.md]
  A -.nested, per component.-> N[component/AGENTS.md]
```

## Layers

| Layer                                                | Loaded                                             | Holds                                                                                                            |
| ---------------------------------------------------- | -------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `AGENTS.md` (root)                                   | every session, every harness                       | rules that apply to all work, and pointers                                                                       |
| Directory index (`docs/*/README.md`)                 | when working in that area                          | one "read when" line per page                                                                                    |
| Page or decision record                              | when the index says so                             | one topic, owned in one place                                                                                    |
| Plan and spec (`plans/<slug>.md`, `specs/<slug>.md`) | by the worker on that plan                         | the task's scope and acceptance criteria                                                                         |
| Nested `AGENTS.md` in a component directory          | by Codex and Grok when they work in that directory | rules for that component only. **Status:** planned; add one with a `CLAUDE.md` containing `@AGENTS.md` beside it |

`make lint-docs` fails when a page is missing from its index. `make plan-status` lists plans
from their frontmatter, so plans and specs need no hand-kept index.

## Where memory lives

| Store                                                  | Read by                        | Reviewed      | Use for                                                                          |
| ------------------------------------------------------ | ------------------------------ | ------------- | -------------------------------------------------------------------------------- |
| This repository                                        | every harness                  | yes, in diffs | rules and decisions every agent must follow                                      |
| Claude memory (`~/.claude/projects/<project>/memory/`) | Claude only                    | no            | the owner's personal preferences and pointers; kept small, old material archived |
| Codex and Grok memory                                  | that harness only              | no            | nothing project-specific                                                         |
| Tracker memories (`bd remember`)                       | any harness running `bd prime` | no            | not used: `bd prime` loads them all, and the tracker holds coordination only     |

A rule that matters to more than one harness goes in this repository, never only in a
harness's memory.

## Keeping it small

- Index lines say when to read a page, not what it says.
- Reviewers flag Markdown that repeats another page, narrates history or explains the obvious.
- Split a page when part of it is only needed for some tasks, and index the parts.
