---
issue: none
spec: specs/engine.md
status: draft
size: 260
files:
  - flake.nix
  - Makefile
  - cmd/koryph/main.go
  - internal/engine/*
  - internal/koryph/*
  - assets/*
  - scripts/*
  - tests/workflow/*
  - ORCA_MIN
verify:
  - make lint
  - make test
  - make package
  - make remote T=test PLATFORM=x86_64-linux
  - make remote T=test PLATFORM=aarch64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0052: Cut over to the engine

Follows [0056](0056-engine-on-path.md): koryph's own commands become the engine's, and the
shell, the hook scripts, the make includes, the shell suite and the old installer are deleted
([spec](../specs/engine.md), AC1, AC3, AC7, AC8, AC9). The tracked `.koryph/` stays until
[the next step](#what-follows): the shell in it is what merges this plan.

## Steps

```mermaid
flowchart LR
  subgraph before
    M1[make approve, merge, push,<br/>doctor, fmt, lint, remote] --> S[.koryph/ shell scripts]
  end
  subgraph after
    M2[the same make targets] --> E[koryph, built from this tree,<br/>on the dev shell's PATH]
  end
  before --> after
  D[deleted: assets/scripts, hooks, make includes, nix,<br/>the Codex profiles, tests/workflow,<br/>internal/koryph, scripts/release.sh]
```

1. **The package** loses `ORCA_MIN` and the minimum-Orca line of `koryph version`: nothing
   reads them.
2. **The dev shell** no longer imports `assets/nix/`. It still sources v0.3.0's shell hook:
   `koryph enter` would rewrite the tracked `.koryph/`.
3. **The Makefile** no longer includes `.koryph/workflow.mk`. The same targets call the
   engine: `approve` (`P`), `merge` (`P`, `FILE` the review note), `review` (`P`, `FILE`),
   `diff` (`P`), `plan-status`, `doctor`, `setup`, `fmt`, `lint` (the engine's lint, then
   `go vet`), `test` (`go test ./...`), `remote` (`T`, `HOST`, `PLATFORM`), `hosts`, `host`,
   `package`, `release` (`V`), and `help`, which lists them. `CONFIRM` and `OVERSIZE` reach
   the engine through the environment as now. `push` alone still calls the tracked
   `.koryph/scripts/plan.sh push`: the shell merges this plan, and the engine's push refuses
   a done commit without the record its own merge writes. The self-hosting plan switches it.
4. **`cmd/koryph/main.go`** keeps `version`, `hook` and the engine's commands; `init`,
   `update`, `check` and the release notice go with `internal/koryph`. An unknown command
   prints the usage, which lists every command.
5. **Deleted**: `assets/scripts/`, `assets/hooks/`, `assets/workflow.mk`, `assets/compute.mk`,
   `assets/nix/`, `assets/harness/codex/`, `tests/workflow/`, `internal/koryph/`,
   `scripts/release.sh`. `koryph enter` then writes every embedded file, and its comment about
   the cutover goes.
6. **The suite's assertions.** Each has a Go subtest of the same name except those below; a
   test in this plan checks nothing, the record lists the count.
   - **Ported here**: a patch that does not apply stops `git am` with the hooks installed; a
     contributor a plan adds can commit once it has merged.
   - **Under another name, by design**: a failed done step (the engine rolls `main` back,
     where the shell left it at the tip: "a failed done step leaves main where it was", "and
     says the done step failed"); unknown keys ("an unknown key in koryph.toml on main");
     seeds ("doctor fails when AGENTS.md no longer pulls in the installed files").
   - **Dropped**, with the reason: the review note as a git note and its following a rebase
     (the note is the done commit's body); the review worktree and `review-done`
     (`koryph diff` and the card show the change); `make setup` pointing
     `core.hooksPath` (the hooks live in the git directory); `read_paths` (a shell helper);
     merge refusing outside the dev shell (no tool with a platform-specific option is left);
     everything about the CLI beside the installed scripts, `koryph check`, a drifted
     installed file, `make repair` and the release notice (`.koryph/` is generated, the
     version is the flake input); the `Makefile` and `flake.nix` seeds (nothing is included).
7. **Measurement.** The record gives the product lines of Go, make and Nix against the size
   constraint of the spec, the lines deleted, and the count of suite assertions by group.

## What follows

The owner then unsets `core.hooksPath`, runs `koryph setup`, and adds the baseline's deny rules
for the `koryph` commands and the user's koryph configuration to this repository's
`.claude/settings.json` (until then `koryph doctor` fails `harness:claude` here; agents never
edit harness settings); the next plan, merged by the
engine, deletes the tracked `.koryph/` and enters through `koryph enter`. The docs that still
describe shell scripts are rewritten by their own plan between the two.

## Expected size

About 260 lines added: the Makefile about 45, `flake.nix` about 5, `main.go` about 10,
ported tests about 30, and room for what the deletions uncover. About 5,000 lines are removed.

## Risks

- **The engine's approve and merge first run here on the next plan**, under v0.3.0's commit
  hooks, which check a commit on `main` only for its paths, author, secrets, format and
  subject. If either fails, the owner recovers with the tracked `.koryph/scripts/plan.sh`.
- **A deleted script is still called** from somewhere this plan does not see. `make lint`,
  `make test` and `make package` run from the plan's worktree, where only the engine exists
  for the make targets.
- **The engine guards with the tree's own build** until a release exists to pin; the plan
  that follows the first tag switches the dev shell to the flake input.
- **`aarch64-linux` has no enabled host** in every pool; where the last `verify:` line cannot
  run, the record says so and the release audit carries it.
