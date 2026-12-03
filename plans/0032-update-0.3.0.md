---
issue: none
spec: specs/project-assets.md
status: approved
size: 10
files:
  - .koryph/*
  - AGENTS.md
  - CLAUDE.md
  - docs/dev/architecture.md
verify:
  - nix run git+ssh://git@github.com/koryph/koryph?ref=refs/tags/v0.3.0#koryph -- check .
  - make doctor
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0032: koryph runs on 0.3.0

koryph's `.koryph/` is still v0.2.0, so its own agents read the rules under `assets/` (the next
version) and its doctor lacks the seeds and harness checks. This moves koryph onto its 0.3.0
release, the first `koryph update` any project runs.

## Steps

```mermaid
flowchart LR
  U[released CLI v0.3.0:<br/>koryph update] --> K[.koryph/ at 0.3.0]
  K --> A[AGENTS.md pointer and<br/>CLAUDE.md import name .koryph/]
  A --> D[make doctor: ok seeds]
```

1. **Update.** In this plan's worktree run
   `nix run git+ssh://git@github.com/koryph/koryph?ref=refs/tags/v0.3.0#koryph -- update`.
   Commit what it writes alone first.
2. **Seeds.** `AGENTS.md`'s first line points at `.koryph/AGENTS.md`, and `CLAUDE.md` imports
   `@.koryph/AGENTS.md` in place of `@assets/AGENTS.md`, as `koryph init` prints for any project.
3. **Docs.** `docs/dev/architecture.md`: koryph's agents read the released rules under
   `.koryph/`; `assets/AGENTS.md` is the next version.

## Expected size

About 4 lines of koryph's own, plus the updated `.koryph/` (left out of the size count).

## Risks

- An agent rule changed under `assets/` reaches koryph's own agents only after a release.
  That is the self-hosting rule applied to the agent rules as well.
