---
issue: none
spec: specs/engine.md
status: approved
size: 40
files:
  - internal/engine/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0067: only push, release and remote reach another machine

Follows [0066](0066-claude-read-only-sandbox.md): AC7 of the [spec](../specs/engine.md) has
its dependency check and no test of the second half, so a `git fetch` added to `koryph doctor`
or `koryph merge` would pass every test in a fixture whose origin is a local directory.

## Steps

```mermaid
flowchart LR
  T[test: every command but push,<br/>release and remote, in a clone with an origin] --> G[git's own trace of each<br/>command run, ssh stubbed]
  G --> A{a fetch, push, ls-remote,<br/>pull, clone or ssh ran?}
  A -->|yes| F[fail, naming the command]
  A -->|no| P[pass]
```

1. **One test** runs each engine command other than `push`, `release` and `remote`, and each
   hook other than `pre-push`, in a healthy fixture with an origin, and fails when any of
   them ran a git transport command or `ssh`. It reads git's own trace of the commands run
   (no wrapper script) and the existing `ssh` stub.
2. **A command the test finds reaching out** is not fixed here: the implementer stops and
   reports it.

## Expected size

About 40 lines added, all tests: most of it is the fixture that takes each command and
hook down its real path.

## Risks

- **A command left out of the test's list passes unseen**: the test reads the same list of
  commands the usage is printed from, so a new command is run without an edit, though one
  that needs arguments still needs its fixture. `version` and the hooks are not in that list:
  the test names the hooks itself.
