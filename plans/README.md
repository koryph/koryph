<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Plans

A plan says **how** a spec is implemented: exactly which files change, in what order, and which
commands prove the spec is met. A planning session commits it on `main` as `draft`; the owner
approves it with `make approve P=<slug>`, an SSH-signed commit. The scope guard reads the plan
from `main` and accepts it only if its last change there is signed by a key in
`allowed_signers`, so a branch cannot widen its own scope or approve itself.

File: `plans/<slug>.md`, branch `plan/<slug>`.

```markdown
---
issue: kv-12              # tracker id, used for coordination only
spec: specs/<slug>.md
status: draft             # draft -> approved (make approve, signed) -> done (make merge)
files:                    # globs; * matches across directories
  - plugin/src/*
  - docs/dev/session.md
verify:                   # run by the implementer, then by the supervisor
  - make test-unit
  - make test-integration
---

# <Feature name>: plan

## Steps
1. ...

## Why koryph, not Orca
What Orca, a harness or git lacks that this plan adds (a feature plan only).

## Expected size
Roughly how many lines are added and removed; the reviewer compares the diffstat.

## Risks
- ...
```

`make plan-status` lists every plan on `main` and its status. To change scope, the owner edits
the plan on `main` and approves it again with `make approve`; the branch picks it up at its next
commit.

## Sizing plans for parallel work

A plan should stay inside one component. Split a cross-component change into a contract plan
and one plan per component, ordered in the tracker; the component plans then run in parallel.
Plans whose `files:` overlap never run at the same time. See
[architecture](../docs/dev/architecture.md).
