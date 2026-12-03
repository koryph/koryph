---
issue: none
spec: specs/engine.md
status: approved
size: 400
files:
  - docs/*
  - assets/docs/*
  - assets/AGENTS.md
  - assets/roles/*
  - README.md
  - specs/project-assets.md
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0053: Docs for the engine

Follows [0062](0062-make-include.md): every page describes the engine as it is on `main`
after the cutover, and nothing describes the shell, the installer or the make includes
([spec](../specs/engine.md)). A false statement is a gating finding, so the reviewer checks
each changed sentence against the code.

## Steps

```mermaid
flowchart LR
  subgraph shipped to every project
    A[assets/AGENTS.md, roles/] --> W[assets/docs/<br/>workflow, plans, review, compute]
  end
  subgraph koryph's own
    U[docs/user/<br/>install, config, troubleshooting, review] --> D[docs/dev/<br/>architecture, security, testing]
  end
  W -->|commands are koryph ...| U
```

1. **Shipped pages name `koryph` commands**, never `make` targets or scripts: `koryph approve`,
   `merge`, `push`, `review`, `status`, `fmt`, `lint`, `doctor`, `setup`, `remote`, `hosts`,
   `host`, `release`. `assets/AGENTS.md`: an agent approves, merges or pushes only where
   `[autonomy]` in `koryph.toml` on `main` delegates that step, never releases, never rebases
   `main` or changes git config; formats only with `koryph fmt`; `koryph` alone lists the
   commands. `assets/docs/compute.md` describes `koryph remote`, `hosts` and `host` and the
   hosts file as the engine reads it.
2. **`assets/docs/workflow.md`**: an Autonomy section shows the loop once per mode, each with
   its own diagram of who acts at every step, and one table of step against mode: guided
   (the owner approves each plan, reviews each change before its merge, and pushes),
   batched (agents approve and merge plan after plan; the owner reviews the accumulated
   changes at the push and at every release) and autonomous (agents approve, merge and
   push; the owner releases). Each names its `[autonomy]` settings, and the page says a
   release is the owner's in every mode. The main diagram and steps say owner or delegate
   for approve, merge and push; the guard table names the hook each guard runs in (`koryph hook <name>`)
   and the command; the size gate is `size_cap`; `koryph setup` installs the hooks in the
   clone's git directory; the sentence about the dev shell goes. A review is as
   [independent](../assets/docs/review.md#independence) as the project requires, not always
   in another harness, and the refinement loop's limit is the one the review page gives.
3. **`docs/user/install.md`**, rewritten: koryph as a flake input and its package in the
   project's dev shell; `koryph enter` from the shell hook and what it generates, untracked;
   `koryph setup` once per clone; a new version is a changed flake input, merged through a
   plan; `koryph release <version>` and protecting `main` and `v*` tags on the platform.
   `init`, `check`, `update`, the pin, the release notice and `repair` go. The optional
   make include: the one `include` line, its targets and variables, extending `fmt` and
   `lint` with double-colon rules, and what make does with a target name the project
   already uses. `koryph version`
   is shown as the engine prints it, for a release and for a development build.
4. **`docs/user/config.md`**: the table lists exactly the keys the engine decodes, among them
   `[autonomy]`, `[refinement]`, `review.independence` and `[[harness.waive]]`; the user's
   settings file with its harnesses (`claude`, `codex`, `grok`), tiers, a role's own model
   and `[roles]`, the fallback to the first listed harness with its warning, and
   `koryph role` with the command it prints for each harness; how the main branch is found; `koryph.harnesses` goes; an unknown key is
   reported by `koryph doctor` only; each known limit is kept only if it is true of the Go.
5. **`docs/user/troubleshooting.md`**: doctor's checks as the engine runs them, one row each.
   **`docs/user/review.md`**: the card's rows as the engine prints them, and `koryph diff`.
6. **`docs/dev/`**: the architecture diagram and "The shared workflow" (the binary embeds
   `assets/`; koryph still guards its own commits with the hooks of its installed copy until
   the next plan); security (the generated role definitions and baseline, delegates'
   signatures, known limits true of the Go); testing (the targets that exist).
7. **`README.md`** status and quick start; `specs/project-assets.md` says in its first
   paragraph that the engine spec replaced it.
8. **Nothing new**: no page is added, and a fact moves to the page that owns it instead of
   being repeated.

## Expected size

About 400 lines added, about as many removed.

## Risks

- **A sentence nobody checked.** The reviewer's prompt lists every page, and
  `git grep -n 'make \|scripts/\|\.sh\b' -- docs assets README.md` must return only lines that
  are true.
