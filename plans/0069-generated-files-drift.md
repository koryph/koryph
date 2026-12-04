---
issue: none
spec: specs/engine.md
status: approved
size: 40
files:
  - internal/engine/*
  - docs/user/troubleshooting.md
  - docs/user/install.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0069: a changed file under .koryph/ is noticed and restored

Follows [0067](0067-network-reach-test.md). `koryph enter` and `koryph doctor` compare only
`.koryph/VERSION` with the build's stamp, so a rule or role page edited by hand in a clone is
what every agent there reads until the version changes. v0.3.0 refused a merge in that
state; the cutover dropped the check with the installed copy ([spec](../specs/engine.md),
AC21).

## Steps

```mermaid
flowchart LR
  F[.koryph/ in the clone] --> C{VERSION is this build's and every<br/>file equals the embedded one,<br/>with no file beside them?}
  C -->|yes| K[entry leaves it; doctor ok]
  C -->|no| E[entry rewrites the directory]
  C -->|no| D[doctor's version check fails,<br/>naming the first file that differs]
```

1. **One comparison** of `.koryph/` with the embedded files: the stamp, each embedded file's
   bytes, and no other file in the directory but `VERSION`. `koryph enter` rewrites the
   directory when it fails, as it does for another version's stamp; `koryph doctor`'s
   `version` check fails naming the first path that differs, with the next step it has now.
2. **`docs/user/troubleshooting.md`**: the `version` row says what the check compares.
   **`docs/user/install.md`**: the sentence on when entry rewrites `.koryph/` says the same.
3. **Tests**: an edited file, a deleted file and a file added beside them each fail doctor
   naming the path and are restored by the next entry; an untouched directory is not
   rewritten (the second-run test keeps passing); a directory with tracked files is still
   refused, not replaced.

## Expected size

About 40 lines added: product code about 15, tests about 22, the page about 2.

## Risks

- **Entry reads every generated file each time**: 15 small files today, compared in memory
  with the embedded ones.
- **A project that keeps its own file under `.koryph/`** loses it at the next entry; the
  directory is the engine's, ignored and never committed.
