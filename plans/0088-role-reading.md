---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - assets/AGENTS.md
  - assets/roles/*
  - assets/docs/workflow.md
  - internal/engine/roles_test.go
  - specs/engine.md
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0088: each role names what it reads, by installed path

A role's page says "Follow AGENTS.md" and cites the workflow pages only in passing, the
shared rules label their links `docs/…`, which reads as the project's own `docs/` folder, and
a worktree no dev shell has entered has no `.koryph/` for the role to read
([spec](../specs/engine.md), UC10, F10, AC12).

```mermaid
flowchart LR
  H[harness file:<br/>read and follow<br/>.koryph/roles/ROLE.md] --> R[role page]
  R -->|reads first, by path| P[project's AGENTS.md]
  R -->|reads first, by path| A[.koryph/AGENTS.md]
  R -->|reads first, by path| D[.koryph/docs pages<br/>the role works by]
  R -.->|cites a section| D
```

## Steps

1. **The spec.** F10 gains: a definition opens with what the role reads before it starts,
   each page by its installed path. AC12 gains: each role's page names the project's
   `AGENTS.md`, `.koryph/AGENTS.md` and each page it works by, by installed path, before its
   first step; no link's text in a role or the shared rules is a path outside `.koryph/`.

2. **The shared rules** (`assets/AGENTS.md`). The opening says the file is installed as
   `.koryph/AGENTS.md` and that its links, the roles' and the docs' lead into `.koryph/`, not
   the project's own `docs/`. Link text that is a path is written as the installed path
   (`.koryph/docs/workflow.md`, `.koryph/docs/review.md`, `.koryph/roles/`). Step 3 of the
   loop says the worktree is entered before work starts in it (step 4 below).

3. **The roles** (`assets/roles/*`). "Follow AGENTS.md." is replaced, in each, by a short
   "Read first" list that directly follows the page's opening sentence, every entry an installed path in backticks
   and a link:

   | Role        | Reads first, after the project's `AGENTS.md` and `.koryph/AGENTS.md`                      |
   | ----------- | ----------------------------------------------------------------------------------------- |
   | designer    | `.koryph/docs/specs.md`                                                                   |
   | planner     | `.koryph/docs/plans.md`                                                                   |
   | implementer | `.koryph/docs/review.md`, sections Expectations and Refinement; `.koryph/docs/testing.md` |
   | reviewer    | `.koryph/docs/review.md`; `.koryph/docs/testing.md`                                       |
   | auditor     | `.koryph/docs/review.md`                                                                  |
   | supervisor  | `.koryph/docs/workflow.md`; `.koryph/docs/review.md`                                      |

   The designer's step 1, which the list replaces, goes. Section links in the steps stay as
   they are, their text the section's name. The reviewer's link text `docs/review.md`
   becomes the installed path. No rule moves from a workflow page into a role.

4. **The worktree.** The supervisor's step 1 and the workflow page's Implement step say
   that whoever makes the worktree runs `koryph enter` in it before the implementer starts,
   which writes `.koryph/` there.

5. **Tests** (`TestRoleLinks`): each role's page names the project's `AGENTS.md` and
   `.koryph/AGENTS.md` in its "Read first" list, and every
   installed path it names in backticks exists in the embedded files; no link text in a
   role page or the shared rules starts with `docs/` or `roles/`. Seen to fail against
   the pages as they are.

## Expected size

No product code: the pages are Markdown and the check is a test. About 40 changed lines of
pages and 25 of test. `size:` is 1 because a plan must state one.

## Risks

- **This repository runs the pinned release**, so its own `.koryph/` shows the new pages
  only after the next release.
- **The published site shows the same pages**, so the installed paths appear there as link
  text; they lead to the site's copies.
- **A longer start for each role**: the supervisor reads about 320 lines of workflow and
  review rules before its first step, the implementer about 120.
