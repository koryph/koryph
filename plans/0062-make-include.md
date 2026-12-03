---
issue: none
spec: specs/engine.md
status: approved
size: 80
files:
  - assets/*
  - internal/engine/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0062: An optional make include of the engine's actions

Follows the [cutover](0052-engine-cutover.md) and precedes the [docs](0053-engine-docs.md): a
project that uses make can have the engine's actions beside its own build targets by
including one generated file, and loses nothing by leaving it out
([spec](../specs/engine.md), Make include, AC20).

## Steps

```mermaid
flowchart LR
  A[assets/koryph.mk<br/>embedded in the binary] -->|koryph enter| G[.koryph/koryph.mk<br/>generated, untracked]
  G -.->|include, if the project wants it| M[the project's Makefile:<br/>its own build targets]
  M --> T[make approve, merge, push, review,<br/>fmt, lint, doctor, remote ...]
  T -->|one line each| K[koryph COMMAND]
```

1. **`assets/koryph.mk`** has one target for each engine action a person runs: `approve`,
   `merge`, `push`, `review`, `diff`, `plan-status`, `doctor`, `setup`, `fmt`, `lint`,
   `remote`, `hosts`, `host` and `release`. Each recipe is one call to `koryph` and each
   target carries a `##` description. Arguments come from make variables (`P`, `FILE`, `T`,
   `HOST`, `PLATFORM`, `STATE`, `V`); `CONFIRM` and `OVERSIZE` reach the engine through
   the environment. It holds no other logic, no build target and no `help`.
2. **A project extends `fmt` and `lint`**: they are double-colon rules, so a project's own
   `fmt::` or `lint::` recipe runs beside the engine's.
3. **`koryph enter` writes it** to `.koryph/koryph.mk` with the other generated files, so
   it always matches the binary in use. Nothing includes it for the project: the project's
   `Makefile` opts in with one `include` line.
4. **Tests**: every recipe of the include is one call to a command `koryph` lists, and
   every listed command a person runs has a target; entering writes the file and a second
   entry changes nothing; through a real `make` in a throwaway project, a target runs the
   command with its variables, a project's own `lint::` step runs beside the engine's,
   and a project whose `Makefile` does not include the file has none of the targets.
5. **Measurement.** The record gives the make lines added and the product total.

## Expected size

About 80 lines added: the include about 35, tests about 45.

## Risks

- **A target name a project already uses**: make warns and the project's recipe wins. For
  `fmt` and `lint` an ordinary single-colon rule of the project's stops every make run
  ("has both : and :: entries"). The project makes those two rules double-colon, or leaves
  the include out and calls `koryph` in its own targets.
- **koryph's own `Makefile`** repeats these targets until the
  [self-hosting plan](0054-engine-self-hosting.md) replaces them with the include.
