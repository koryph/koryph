---
issue: none
spec: specs/engine.md
status: draft
size: 220
files:
  - internal/engine/*
  - assets/harness/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0047: The harness baseline, checked by doctor

Follows [0046](0046-engine-roles.md): `koryph doctor` fails a Claude Code project whose
settings lack a baseline permission rule, and the rules for `koryph approve`, `koryph merge`
and `koryph push` follow `[autonomy]` ([spec](../specs/engine.md), Autonomy). AC14.

## Steps

```mermaid
flowchart TD
  B[baseline: assets/harness/claude/settings.json<br/>ask and deny rules] --> R[required rules]
  A["[autonomy] on main: a step set to owner<br/>adds the deny rule for its koryph command"] --> R
  R --> C{each rule in the project's<br/>.claude/settings.json?<br/>an ask rule may also be in deny}
  C -- yes --> O[ok    harness:claude]
  C -- no, waived with a reason --> S[skip  harness:claude: rule: reason]
  C -- no --> F[FAIL  harness:claude: missing rule]
```

1. **The baseline** names koryph's commands in place of the make targets and shell scripts,
   and loses the rules for targets that no longer exist. Its `ask` list keeps only edits to the
   harness's own settings and the shared pointer, and network fetches; switching branches and
   adding worktrees are no longer asked about, because a supervisor does both for every plan.
   The rules for `koryph approve`, `koryph merge` and `koryph push` leave the file: a step set
   to `owner` requires its deny rule, a step set to `delegate` does not.
2. **`koryph enter`** also writes the baseline under `.koryph/harness/`, where a project
   copies it from. The Codex profiles in `assets/harness/codex/` are deleted: 0046 generates
   them.
3. **`koryph doctor`** gains `harness:claude` when `koryph.harnesses` lists `claude`: every
   required rule is in the project's `.claude/settings.json`, an `ask` rule in `ask` or
   `deny`, a `deny` rule in `deny`. `[[harness.waive]]` on `main` (`harness`, `rule`,
   `reason`) turns a missing rule into a `skip` line; a waiver without a reason is a failure.
   Codex has no rule list to check: its limits are the generated profiles.
4. **Tests**, the suite's descriptions where one exists: a project with every baseline rule
   passes; a baseline deny rule moved to ask fails, naming it; a waiver with a reason turns it
   into skip; a waiver without a reason fails; with `push` set to `owner` a project without
   the deny rule for `koryph push` fails, and set to `delegate` it passes.
5. **Measurement.** The record gives the product lines added beside the shell they replace
   (the harness check and waivers of `doctor.sh`), and the running total.

## Expected size

About 220 lines added: the baseline about 60, product code about 60, tests about 100.

## Risks

- **A deny rule is a text pattern**, so `koryph push` reached another way (a make target the
  project writes) is not covered: the project's baseline copy carries its own targets.
