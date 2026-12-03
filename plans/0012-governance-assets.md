---
issue: none
spec: specs/project-assets.md
status: approved
size: 300
files:
  - assets/AGENTS.md
  - assets/roles/*
  - assets/docs/*
  - assets/harness/*
  - assets/scripts/doctor.sh
  - assets/scripts/lib.sh
  - agents/*
  - AGENTS.md
  - CLAUDE.md
  - plans/README.md
  - specs/README.md
  - docs/*
  - tests/workflow/*
  - internal/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0012: Shared rules, roles, docs and harness permissions as assets

The agent rules, roles, workflow docs and permission baselines are hand-copied between koryph and
the first project. This plan makes them installed assets with one source, so a project replaces its
copies with pointers. Covers AC12 of the [spec](../specs/project-assets.md). Follows
[0025](0025-cli-update.md); after it, a project adopts koryph from one `koryph init`.

## Why koryph, not Orca

Orca launches harnesses with a permission mode. It does not hold a repository's agent rules or
its per-project allow, ask and deny lists.

## Steps

```mermaid
flowchart LR
  S[assets/AGENTS.md, roles/,<br/>docs/, harness/] -->|koryph init / update| I[project .koryph/]
  P[project AGENTS.md<br/>pointer + own rules] --> I
  C[project CLAUDE.md] -->|imports| P
  D[make doctor] -->|checks pointer, include,<br/>import, baseline rules| P
```

1. **Shared agent rules.** `assets/AGENTS.md` takes the rules every project shares from koryph's
   `AGENTS.md`: how work happens, the hard rules, commands. koryph's `AGENTS.md` keeps a first
   line pointing at the shared rules (`assets/AGENTS.md` here, `.koryph/AGENTS.md` in a
   project), then only koryph's own rules. `CLAUDE.md` imports both.
2. **Roles.** `agents/roles/implementer.md` and `reviewer.md` move to `assets/roles/`, plus
   `auditor.md`: a review by a different harness that reads the whole project read-only and
   returns up to four trim plans, each under 300 added lines, ranked by lines saved, with the
   items it rejected (as the v0.1.0 audit ran).
3. **Shared docs.** `docs/dev/workflow.md`, `review.md`, `testing.md`, `plans/README.md` and
   `specs/README.md` move to `assets/docs/`. koryph's own pages keep only what is specific to
   koryph and link to the shared ones; the docs indexes follow.
4. **Harness baselines.**
   - `assets/harness/claude/settings.json`: the ask and deny rules every project needs, taken
     from koryph's `.claude/settings.json`, plus deny edits under `.koryph/` and ask before
     `make repair`. Grok reads the same file.
   - `assets/harness/codex/`: implementer and reviewer profiles with generic names, from
     the first project's `agents/codex/*.config.toml`.
5. **Doctor.**
   - Each harness listed in `koryph.harnesses` has every baseline ask and deny rule in the
     project's own settings, unless a `[[harness.waive]]` entry with a reason covers it.
   - The project's `AGENTS.md` points at `.koryph/AGENTS.md`, its `Makefile` includes
     `.koryph/workflow.mk`, and its `flake.nix` imports `.koryph/nix/tools.nix`.
6. **`koryph init`** prints the pointer line and the `CLAUDE.md` imports among the steps the
   project takes itself.
7. **Tests.**
   - A missing baseline deny rule is a `FAIL`; a waiver with a reason makes it `skip`; a waiver
     without a reason is a `FAIL`.
   - Removing the pointer line, the include or the import is a `FAIL`.
   - The docs index check passes with the moved pages.

## Expected size

About 300 lines added: baselines and Codex profiles about 90, doctor checks about 60, tests
about 60, auditor role about 25, pointers and links about 40, `init` output about 5. Moved pages
count only their changed lines.

## Risks

- **Pointer, not inclusion.** Codex and Grok load the shared rules only by following the
  pointer. The rules that matter most are also enforced by hooks and permissions.
- **Permission baselines differ by harness.** Doctor compares rule strings; it does not prove
  two harnesses enforce the same thing.
