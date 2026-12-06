---
issue: none
spec: specs/skills.md
status: approved
size: 120
files:
  - internal/engine/*
  - assets/AGENTS.md
  - assets/roles/planner.md
  - assets/roles/implementer.md
  - assets/harness/claude/settings.json
  - assets/docs/workflow.md
  - docs/user/config.md
  - docs/user/skills.md
  - docs/user/README.md
  - docs/decisions/0005-skills.md
  - docs/decisions/README.md
  - specs/skills.md
  - specs/engine.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0091: one place for a project's skills, behind the owner's key

A project has no place for skills that every harness reads, and nothing stops a delegate's key
from letting new instructions in. This plan gives a project one committed directory, puts every
change to it behind an approver's key, tells every agent how to use it and turns off a skill's
inline shell in Claude Code. Doctor's check of what a skill holds is the next plan
([spec](../specs/skills.md), UC3, UC5, UC6, F1, F2, F5, F10, F11, F20, F21).

```mermaid
flowchart TD
  W[a plan lists .agents/skills/name/*] --> A{approved and merged<br/>with an approver's key?}
  A -- a delegate's key --> X[refused, in every autonomy mode]
  A -- yes --> S[.agents/skills/name/ on the main branch]
  M[a commit on the main branch<br/>touching the three paths] --> R[refused, whatever<br/>direct_on_main lists]
  S --> C[Codex reads .agents/skills/]
  S --> L[.claude/skills, a tracked relative link] --> H[Claude Code reads it]
```

## Steps

1. **The protected paths, defined once**: `koryph.toml`, `trust/`, `.agents/skills/`,
   `.agents/skills.lock` and `.claude/skills`. One function says whether a `files:` glob can
   match any path they cover, by the existing `*` and `?` rules: a glob can match a path
   under a directory when some path under it could match the glob, and an exact path when
   the glob matches it. It replaces today's `koryph.toml` and `trust/` test.
2. **The approver's key** (F5): a delegate's key does not count for a plan whose `files:` a
   step 1 glob can match, at the approval and at the merge, as for `koryph.toml` and `trust/`
   today.
3. **Never directly on the main branch** (F5): a path under `.agents/skills/`,
   `.agents/skills.lock` or `.claude/skills` is never allowed directly, whatever
   `workflow.direct_on_main` lists. The commit guard refuses such a commit on the main branch,
   and the push guard refuses a commit outside a merged plan that touches one, as it refuses
   other direct changes today; a plan's merge that an approver's key signed pushes as before.
4. **The exceptions** (F11): `[[skill.allow]]` in `koryph.toml` on the main branch: `name`
   (a string), `may` (a non-empty array of strings, each one of `scripts`, `allowed-tools`,
   `hooks`, `shell`) and `reason` (a string). Another value in `may`, an empty or missing
   `may`, or an entry without `name`, is refused by every command that reads the settings, as
   a malformed `[[tool]]` entry is. `koryph doctor` reports an entry without a reason, failing nothing, as it reports a waiver
   without one; nothing else reads the entries until the next plan's check.
5. **The Claude Code baseline** (F10, F11) gains `"disableSkillShellExecution": true`.
   Doctor's `harness:claude` check fails when `.claude/settings.json` lacks it or sets it
   `false`, unless a `[[harness.waive]]` with a reason names it; a waiver without a reason is
   reported as today.
6. **The agents' rule** (F20, F21), once in the shared rules: the project's skills are in
   `.agents/skills/`; use one that fits the work; without one, go on and report the gap; take a skill
   from outside the project only through koryph's fetch, never by copying it in; place or
   change a skill only on the branch of an approved plan; never read fetched content that is
   waiting for approval. The
   implementer's page reports a missing skill under `Proposed, not built`; the planner's page
   says a skill change is its own plan, whose `files:` list the skill's folder as
   `.agents/skills/<name>/*`, and `.claude/skills` too while the link is missing, so the
   relative link can be committed with the first skill.
7. **The pages**: `docs/user/skills.md` (where skills live; the link and the command that
   makes it, `ln -s ../.agents/skills .claude/skills`; writing one by hand; the key rule;
   exceptions and the shell waiver; that Grok's reading of the link is not yet measured) with
   its line in `docs/user/README.md`; `docs/user/config.md` gains `[[skill.allow]]` and the
   waiver; `assets/docs/workflow.md`'s signatures rule names the skills paths; decision
   `0005-skills.md` records the design the owner chose (one committed directory, authorised
   sources only, a person reads every skill, git holds fetched content) with its line in the
   decisions index.
8. **The specs**: [engine](../specs/engine.md) F3 (a project also tracks its skills, the lock
   and the link), F15, UC4 1b and AC14 (the protected paths); tick [skills](../specs/skills.md)
   AC4.
9. **Tests**:
   - step 1: for each protected path a glob that can match it (`.agents/skills/x/*`,
     `.agents/*`, `*`, `*.md`, `*/SKILL.md`, `.claude/skill?`, `trust/approvers`) is caught,
     since `*` crosses `/`, each asserted against each protected path on its own, and one that
     cannot (`internal/*.go`, `.agents/skills.md`,
     `docs/*`, `.claude/settings.json`) is not;

   - with `approve` and `merge` delegated, a plan listing a skill's folder, the lock or the link
     is refused a delegate's key at approval; approved by an approver's key, its merge is
     refused a delegate's signature and completed by an approver's; for a skill written by hand, a skill as a fetch places it (its folder and a lock entry), a change and a removal; a plan listing
     only `internal/*` still takes a delegate's;

   - a commit on the main branch touching each of the three paths is refused with `.agents/*`
     and `.claude/*` listed in `workflow.direct_on_main`; a push of such a commit made outside
     a plan is refused; a skill merged by an approver-signed plan pushes;

   - an exception with an unknown `may` and one without `name` are refused by `koryph doctor`
     and `koryph approve`; one without a reason is reported and fails nothing; a valid one
     loads only from the main branch;

   - `harness:claude` fails with the setting absent and with it `false`, passes with it
     `true` and with a reasoned waiver; the existing fixtures keep the setting;

   - the shared rule and the two role steps are present, and every link they add resolves
     inside `.koryph/`.

## Why koryph, not Orca

Each harness reads skills from its own directory, and none limits who may add one; Orca
installs its own skills for its own use. One committed place and the owner's key on every
change are the project's rules, which koryph's signed steps already enforce.

## Expected size

About 120 added lines of product code: the protected paths and their glob rule (30), the
main-branch refusal in the commit and push guards (20), the exceptions and their report (30),
the baseline setting and its check (20), messages (20).
The test of `koryph.toml` and `trust/` it replaces goes. The rule text in the pages is not
counted.

## Risks

- **The push guard trusts a merged plan's `files:`**: it does not compare a merged plan's
  pushed paths with them, as for `koryph.toml` and `trust/` today; the commit guard on the
  plan's branch is what keeps a plan's commits inside its files.
- **A first push of the main branch to an empty remote** is not checked for merge records, as
  today ([known limits](../docs/dev/security.md#known-limits)).
- **A folder dropped into `.agents/skills/` is loaded at once** by a harness started in that
  checkout, before any commit: koryph guards the commit, not the working tree.
- **Until the next plan, nothing checks what a skill holds**: the approver's reading at the
  merge is the only control, and Claude Code's setting stops inline shell.
- **Grok**: whether it reads the project's skills through the link is not measured; the
  owner's one run of `grok inspect` settles it.
- **This repository runs the pinned release**, so the key rule guards it only after the next
  release.
