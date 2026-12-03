---
issue: none
spec: specs/project-assets.md
status: approved
size: 10
files:
  - VERSION
  - README.md
  - plans/README.md
  - specs/README.md
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0031: Prepare release 0.3.0

`main` carries the shared rules, roles, docs and harness baselines (0012) and `make release`
(0013), but `VERSION` still says 0.2.0, so `make release` refuses. `plans/README.md` and
`specs/README.md` are stubs kept only because the root `README.md` links to them.

## Steps

```mermaid
flowchart LR
  P[this plan merged<br/>and pushed] --> R[owner: make release V=0.3.0]
  R --> U[a koryph update plan<br/>here, to 0.3.0]
```

1. **`VERSION`** becomes `0.3.0`.
2. **`README.md`** links to `assets/docs/specs.md` and `assets/docs/plans.md` in place of the
   two stubs, and `plans/README.md` and `specs/README.md` are deleted.

## Expected size

About 3 lines added.

## Risks

None: no behaviour changes. `make release V=0.3.0` checks the rest.
