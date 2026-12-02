---
issue: none
spec: specs/project-assets.md
status: draft
size: 450
files:
  - assets/AGENTS.md
  - assets/roles/*
  - assets/docs/*
  - assets/harness/*
  - assets/scripts/doctor.sh
  - assets/scripts/lib.sh
  - seeds/*
  - agents/*
  - AGENTS.md
  - CLAUDE.md
  - plans/README.md
  - specs/README.md
  - docs/dev/*
  - tests/workflow/*
  - upgrade/pending/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0012: Shared rules, roles, docs and harness permissions as assets

The agent rules, role instructions, workflow docs and permission baselines are hand-copied
between koryph and the first project. This plan makes them installed assets with one source. Covers
AC12 of the [spec](../specs/project-assets.md). Follows [0011](0011-cli-update.md).

## Why koryph, not Orca

Orca launches harnesses with a permission mode. It does not hold a repository's agent rules or
its per-project allow, ask and deny lists.

## Steps

1. **`agents` group.**

   - `assets/AGENTS.md`: the rules every project shares, moved out of koryph's `AGENTS.md`
     (how work happens, the hard rules on approve, merge, hooks, scope, formatting, tests,
     commits, comments and Markdown). It stays near 60 lines.
   - `assets/roles/`: `implementer.md` and `reviewer.md` moved from `agents/roles/`, plus
     `auditor.md`: a periodic clean-up review the owner asks for (duplication, dead code,
     stale docs, drift from decision records, files over the size limit), which reports and
     drafts plans but changes nothing.
   - koryph's own `AGENTS.md` shrinks to a first line pointing at the shared rules, then
     koryph's own rules. `CLAUDE.md` imports both.

2. **`docs` group.** `assets/docs/`:

   - `workflow.md` (the loop, the guard rails, adding a check), `review.md` and `testing.md`
     rules, moved from `docs/dev/`;
   - `plans.md` and `specs.md` (the formats), moved from `plans/README.md` and
     `specs/README.md`.

   koryph's own pages keep only what is specific to koryph and link to the shared ones.

3. **`harness` group.** `assets/harness/`:

   - `claude/settings.json`: the baseline allow, ask and deny rules, including deny for
     edits under `.koryph/` and ask for `make repair`, so the owner confirms a repair an agent
     starts. With the `compute` group: ask before `make remote`, deny `make host` and
     reading the host pool. Grok reads the same file.
   - `codex/`: the implementer and reviewer profiles, lifted from the first project's
     `agents/codex/first-project-impl.config.toml` and `first-project-review.config.toml` with generic
     names.

4. **Seeds.**

   - `seeds/AGENTS.md` and `seeds/CLAUDE.md` carry the pointer and the imports.
   - `seeds/.claude/settings.json` starts as a copy of the baseline.

5. **Doctor.**

   - Each harness in `koryph.toml` has every baseline ask and deny rule in the project's own
     settings, unless a `[[harness.waive]]` entry with a reason covers it.
   - The project's `AGENTS.md` still points at `.koryph/AGENTS.md`, its `Makefile` still
     includes `.koryph/workflow.mk`, and its `flake.nix` still imports `.koryph/nix/tools.nix`.

6. **Tests.**

   - A missing baseline deny rule is a `FAIL`; adding a waiver with a reason makes it `skip`; a
     waiver without a reason is a `FAIL`.
   - Removing the pointer line, the include or the import is a `FAIL`.
   - The docs index check passes with the moved pages.

7. **Upgrade note** (`upgrade/pending/0012-governance-assets.md`): how a project that copied
   these by hand replaces its copies with pointers.

## Expected size

Mostly moved prose. About 250 lines new (auditor role, baselines, doctor checks, tests) and
200 moved.

## Risks

- **Pointer, not inclusion.** Codex and Grok load the shared rules only by following the
  pointer. The rules that matter most are also enforced by hooks and permissions.
- **Permission baselines differ by harness.** Doctor compares rule strings; it does not prove
  two harnesses enforce the same thing.
