---
issue: none
spec: none
status: draft
files:
  - flake.nix
  - flake.lock
  - workflow.mk
  - Makefile
  - scripts/plan.sh
  - scripts/lib.sh
  - scripts/fmt.sh
  - scripts/docs-index.sh
  - .githooks/*
  - tests/workflow/*
  - docs/dev/workflow.md
  - docs/dev/testing.md
  - docs/decisions/*
  - docs/user/*
verify:
  - make lint
  - make test-workflow
  - nix build .#workflow
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0004: The shared workflow as a package

Projects copy koryph's workflow (hooks, `plan.sh`, `lib.sh`, `fmt.sh`, `docs-index.sh`, the
`make` targets) and keep the copies in step by hand: the first project holds about 930 lines that differ
from koryph's by a license line and a few names. The owner decided (2026-12-01) that projects
depend on koryph for these files instead, so each fix lands once. This plan publishes them as a
flake output, and trims the parts that grew beyond their value.

## Why koryph, not Orca

Orca has no git policy (signed plans, scope guard, linear history). These files already live
here; this plan only changes how projects receive them.

## Steps

1. **Self-locating files.** The hooks find `scripts/` relative to their own path
   (`$(dirname "$0")/../scripts`), not the repository root. A new `workflow.mk` holds the
   workflow targets (`help`, `setup`, `fmt`, `lint-format`, `lint-docs`, `plan-check`,
   `plan-status`, `approve`, `merge`, `push`) and finds its scripts from its own path
   (`$(dir $(lastword $(MAKEFILE_LIST)))`). koryph's `Makefile` includes it and keeps only
   koryph's own targets (`lint`, `lint-shell`, `test`, `test-unit`, `test-workflow`).
2. **Flake outputs.** `packages.<system>.workflow`: only the workflow files, in the same
   layout as this repository (`scripts/`, `.githooks/`, `workflow.mk`), selected with
   `lib.fileset`. `devShells.<system>.workflow`: the tools those files need (git, gitleaks,
   yq-go, shfmt, nixfmt, mdformat with its plugins) and a `shellHook` exporting
   `KORYPH_WORKFLOW` as the package path. koryph's default shell takes them through
   `inputsFrom`, so the tool list exists once.
3. **Public surface.** `$KORYPH_WORKFLOW/.githooks/*`, `$KORYPH_WORKFLOW/workflow.mk` and
   `$KORYPH_WORKFLOW/scripts/lib.sh` (`die`, `require`) are the interface projects use;
   everything else is internal.
4. **Trailers.** `plan.sh trailers` keeps two rules: a `Plan:` or `Issue:` trailer that
   disagrees with the branch's plan is refused, and missing ones are appended with
   `git interpret-trailers` under fixed settings. Drop the line-preservation diff and the
   placement edge cases (about 25 lines). The worst remaining case is an odd-looking message,
   not a bypass.
5. **One rebase check.** `require_clean_main` and `rebase_onto_main` share one
   `rebase_in_progress DIR` helper.
6. **Test suite.**
   - The throwaway clone is set up as a consumer: `.githooks/*` wrappers that exec the
     working tree's hooks and a `Makefile` that includes the working tree's `workflow.mk`, so
     the suite proves the package path.
   - Each section starts from a clean `main` with its own plan slug; no section uses a branch
     an earlier one left behind.
   - Name what each section guards instead of citing review finding numbers.
   - Trailer cases shrink to four: refused on disagreement, added when missing, kept when
     present, placed above the `commit -v` cut line.
7. **Docs.**
   - `docs/decisions/0003-workflow-package.md`: projects depend on the package, pinned by
     their `flake.lock`, and take updates with `nix flake update koryph` in a signed plan.
     The number 0002 stays reserved for the Orca decision.
   - Replace "The shared workflow is a reference copy" in `docs/dev/workflow.md`.
   - `docs/user/workflow.md` (indexed): the four lines a project adds (flake input,
     `inputsFrom`, hook wrappers, `include`).
   - `docs/dev/testing.md`: what `make test-workflow` covers.

## Expected size

About 150 lines added and 200 removed. The trailer and test cuts outweigh `workflow.mk`, the
flake outputs and the user guide.

## Risks

- The hooks and `workflow.mk` become an interface. Changing a target name or a hook's
  arguments breaks projects at their next `nix flake update`. The user guide states the
  interface, and changes to it go through a plan that names the projects affected.
- A project now needs read access to this private repository to build its dev shell.
