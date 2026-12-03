---
issue: none
spec: specs/engine.md
status: approved
size: 140
files:
  - internal/engine/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0057: Harnesses are the user's

Follows [0059](0059-build-provenance.md) and precedes [0058](0058-review-independence.md): the
harnesses a role can run in come from the user's settings, not the project's, and koryph
writes nothing in a harness's home ([spec](../specs/engine.md), Harnesses are the user's,
AC11).

## Steps

```mermaid
flowchart LR
  U["~/.config/koryph/tiers.toml<br/>harnesses: the ones the user has<br/>[claude], [codex]: tier to model<br/>[roles]: role to harness"] --> E[koryph enter]
  U --> R["koryph role ROLE"]
  E --> C[".claude/agents/koryph-ROLE.md<br/>in the clone, ignored"]
  R --> L["the command that starts the role:<br/>harness, model, read-only or not"]
```

1. **The user's harnesses.** The user names the harnesses they have in `harnesses` at the
   top of `~/.config/koryph/tiers.toml` (`claude`, `codex`); another name is a refusal naming
   the two. Each has its table of tiers as now. `koryph.harnesses` leaves `koryph.toml`: it is
   an unknown key. Nothing else is specific to a harness: a user with only `codex` is treated
   as one with only `claude`.
2. **Which harness runs a role.** `[roles]` in the same file maps a role to one of the user's
   harnesses. A role without an entry runs in the user's only harness; with several harnesses
   and no entry it is a refusal naming the key to set.
3. **Nothing in a harness's home.** The dev-shell entry writes the Claude Code sub-agent files
   when the user has `claude`, and no Codex file anywhere. The Codex profile code goes.
4. **`koryph role <role>`** prints one line, the command that starts the role in its harness:
   for Claude Code the sub-agent by name; for Codex `codex exec` with the role's model, the
   `read-only` sandbox when the role may not write and `workspace-write` when it may, and the
   instruction to read and follow the role's page. An unknown role is a refusal listing the
   roles.
5. **Doctor** has a `harnesses` check that names the user's harnesses, fails on a key of the
   settings file koryph does not read or a `[roles]` key that is no role (`koryph role`
   refuses the same file), and says `skip` with the reason when the user has none. It checks
   `roles:claude` and `harness:claude` when the user lists `claude`.
6. **Tests**: with only `claude`, entering writes the sub-agent files and nothing outside
   the clone; with only `codex`, every role's command is a `codex exec` line and no file is
   written; with both and `reviewer = "codex"`, `koryph role reviewer`
   prints a `codex exec` line with the read-only sandbox and its tier's model, and
   `koryph role implementer` without an entry is refused naming `roles.implementer`; a
   `koryph.toml` with `koryph.harnesses` is refused as an unknown key; a misspelt table or
   role key in the user's file fails doctor and `koryph role`; no test reads the user's real
   settings.
7. **Measurement.** The record gives the product lines added and removed and the running total.

## Expected size

About 140 lines added: product code about 50 net of the profile code removed, tests about 90.

## Risks

- **A Codex sub-agent file in the clone** (`.codex/agents/`) is documented, but Codex loads
  it only after the user trusts the project, it cannot set the sandbox, and the installed
  version offered no role when spawning. The printed command needs none of that.
  **Status:** planned: sub-agent files for Codex.
