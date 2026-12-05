---
issue: none
spec: specs/engine.md
status: approved
size: 40
files:
  - .koryph/*
  - flake.nix
  - Makefile
  - koryph.toml
  - .claude/settings.json
  - docs/dev/architecture.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0054: koryph runs on its own engine

Follows [0063](0063-baseline-make-targets.md): the tracked copy of the shell version under `.koryph/` is deleted
and the dev shell enters through `koryph enter`, as in any project
([spec](../specs/engine.md), AC8, AC10).

## Before approval

The owner has run, in this clone, `git config --unset core.hooksPath` and `koryph setup`;
`koryph doctor` shows `ok    hooks`. The supervisor checks that line before the merge:
without it the clone would commit unguarded once `.koryph/hooks` is gone.

The owner has also written, in this plan's worktree, the deny rules of
`assets/harness/claude/settings.json` that `.claude/settings.json` lacks (agents never edit
harness settings): those for `koryph setup`, `koryph release` and `.config/koryph`. The
rules for `approve`, `merge` and `push` are left out: step 4 delegates those steps. For the same
reason the owner has removed the project's own rules for `make approve` and `make merge`;
the release plan puts every one of these back when it ends the delegation. The
implementer commits the file as the owner left it, and the supervisor compares it with the
baseline before the merge.

The owner's settings file lists the harnesses they have and gives the reviewer another
harness than the implementer: `koryph doctor` shows `ok    review: harness`. Without it
step 4 would refuse every merge here after this plan's.

## Steps

```mermaid
flowchart LR
  S[nix develop] --> E[koryph enter<br/>from the shell hook]
  E --> G[.koryph/ generated, untracked:<br/>AGENTS.md, roles, docs, harness, VERSION]
  H[hooks in the git directory] -->|koryph hook name| K[koryph on PATH,<br/>built from this tree]
```

1. **Delete every tracked file under `.koryph/`.**
2. **`flake.nix`**: the dev shell no longer imports `.koryph/nix/` or sources its shell hook;
   its shell hook runs `koryph enter`. Beside the package it lists Go, `golines`, make and
   the tools the package wraps, which the tests run directly; one list serves the wrapper
   and the shell. It keeps `GOPROXY` and the tracker's `BEADS_DIR`.
3. **The Makefile** keeps only what the engine does not provide (`help`, which lists the
   targets of both files, `test` and `package`) and includes the generated
   `.koryph/koryph.mk` ([0062](0062-make-include.md)) for every workflow step; `go vet` and
   `golines` already run as `[[tool]]` entries. `push` is the engine's from then
   on: its hook checks the commits `origin` lacks. From this merge the commit guard is the engine's, so `golines` checks staged Go
   files again.
4. **`koryph.toml`** sets `review.independence = "harness"`: koryph's own changes are
   reviewed in another harness than the one that wrote them. It also sets `[autonomy]`
   `approve`, `merge` and `push` to `"delegate"`, the owner's choice for the engine work that
   the Delegation section of `AGENTS.md` describes: `koryph doctor` then requires no deny
   rule for those steps and a merge or push asks for no confirmation. It drops `.koryph/*` from
   `refinement.uncounted`, which no tracked file matches any more.
5. **`docs/dev/architecture.md`**: "The shared workflow" says koryph guards its commits with
   the engine built from its own tree until a release exists to pin.

## Expected size

About 40 lines added; about 3,000 removed.

## Risks

- **Delegation is the whole clone's.** With the three steps delegated and their deny rules
  gone, the harness stops no session here from approving, merging or pushing: the shared rule binds every agent but
  the coordinator, and each approval and done commit is still signed. The plan that ships
  the first release sets the three back to `owner` when it removes the Delegation section.

- **The engine guards itself with the code under change.** A broken hook in the tree would
  stop every commit; the owner recovers by building the last good commit. The plan after the
  first release pins the flake input to that tag instead.
