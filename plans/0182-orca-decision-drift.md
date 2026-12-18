---
issue: none
spec: specs/orca.md
status: approved
size: 1
files:
  - docs/decisions/0001-reboot.md
  - docs/decisions/0004-engine.md
  - docs/dev/architecture.md
  - assets/docs/orca.md
verify:
  - make lint
  - "! cat docs/decisions/0001-reboot.md docs/decisions/0004-engine.md docs/dev/architecture.md | tr -s '[:space:]' ' ' | grep -qE 'an Orca plugin,|Orca plugin in its own|stays with Orca|Orca plugin<br/>|engine and the plugin|a project configurator|starts each role itself'"
  - cat docs/decisions/0001-reboot.md docs/decisions/0004-engine.md docs/dev/architecture.md assets/docs/orca.md | tr -s '[:space:]' ' ' | grep -qE 'Go engine that projects consume as a Nix flake input.*starts each standalone role session with `koryph role`.*worker-start` takes only an agent Orca knows or a terminal already open.*acts on Orca only through its commands and runtime; it may read Orca.s files.*never writes its store or files directly.*Where Orca.s orchestration skill, or the guide it loads, says otherwise on worktrees, `--agent` or closing finished workers, this page wins'
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0182: decisions that still name an Orca plugin, and the Orca skill's precedence

koryph's founding records say things koryph no longer does.
[0001](../docs/decisions/0001-reboot.md) builds koryph as "an Orca plugin, a project
configurator, and an SSH compute runner". [0004](../docs/decisions/0004-engine.md) keeps "the Orca
plugin in its own repository" from 0003 and says "launching and scheduling harness sessions stays
with Orca". The [architecture page](../docs/dev/architecture.md) draws a planned Orca plugin and
names it in principle 5. Today no plugin is planned. Orca's launch-guard hook sees only Orca's
own launches, and Orca's plugins are out of scope
([Orca spec](../specs/orca.md#out-of-scope)). koryph starts each standalone role session
itself, with `koryph role` ([0002](../docs/decisions/0002-orca.md), Decision); a role that is a
Claude Code sub-agent, as the reviewer is by default, is the supervisor's to start
([Orca spec](../specs/orca.md) F13). Under Orca the role line runs through
`orca terminal create --command`, and `orca orchestration worker-start` then hands the session its
Task. `worker-start` cannot run the role line itself: on 1.4.291 it takes either `--agent <id>`,
an agent Orca knows, or `--terminal <handle>`, a terminal already open
(`orca orchestration worker-start --help`). That is a gap in Orca, not a koryph choice.
A new adopter reading 0001 and 0004 is misled.

Second, a supervisor under Orca gets two sets of instructions that conflict. Orca's
orchestration skill is a stub that loads Orca's guide (`orca skills get orchestration`). On
1.4.291 that guide says "Never: … Make checkouts yourself; let `worker-start` create a worker's
workspace", starts workers with `--agent`, and says "Finished workers close on their own". The
Orca page says the opposite on each: rule 05 and the Worktree row, "Never `--agent`", and rule 04
with the Stop row. The Orca spec asks the person to install that skill (UC1 step 3,
`specs/orca.md` line 85). Orca also writes skills into the harnesses' homes itself
(`specs/orca.md` line 399, observed), so no longer asking for the install would not remove the
skill. The smaller fix that is correct is one sentence on the page saying the page wins.

This is rows 2 and 3 of the 2026-12-17 Orca value report's plans before Kinetavo adoption. It
changes no code, no setting and no spec.

## How a decision is changed here

The [decisions README](../docs/decisions/README.md) has no rule for changing a record. The
records use two forms. A dated `amended` note on the status line, with the body edited, is used
in 0002 (twice) and 0007. A new record that supersedes the old one, in part, is used once: 0004
for 0003. Nothing here is a new decision. 0002 already records that koryph owns the command that
starts a role, and 0002 and the Orca spec rule out the launch guard and Orca's plugins. So this plan amends 0001
and 0004 in place.

## Steps

1. **0001.** Make the status line
   `**Date:** 2026-12-01 · **Status:** accepted; amended <date>: koryph is the Go engine of [0004](0004-engine.md), no Orca plugin is planned, and koryph starts each standalone role session itself ([0002](0002-orca.md)).`
   Change the Decision's second bullet's first line to:

   ```markdown
   - Build koryph as a thin layer: a Go engine that projects consume as a Nix flake input, with
     an SSH compute runner (`koryph remote`).
   ```

   That is how 0004 describes koryph, and `koryph remote` is the runner the
   [architecture page](../docs/dev/architecture.md) draws. The bullet's second sentence
   ("Whether Orca is the base …") stays.

2. **0004.** Make the status line
   `**Date:** 2026-12-03 · **Status:** accepted (owner, 2026-12-03); amended <date>: no Orca plugin is planned, and koryph starts each standalone role session itself. Supersedes most of`
   with the rest of the line unchanged. In Consequences, drop
   `the Orca plugin in its own repository,` from the list of what stays from 0003. Replace the last bullet with:

   ```markdown
   - [0001](0001-reboot.md) still bounds the scope: koryph defines roles, gates and records. It
     starts each standalone role session with `koryph role`, under Orca too, where
     `orca orchestration worker-start` takes only an agent Orca knows or a terminal already open
     ([0002](0002-orca.md)); a role that is a harness's sub-agent is the supervisor's to start.
     It schedules no harness session: the owner starts each supervisor
     ([Orca spec](../../specs/orca.md#out-of-scope)).
   ```

3. **Architecture.** Remove the diagram's `O[Orca plugin<br/>planned]:::planned` node and its
   `classDef planned` line. Replace principle 5's sentence about the engine and the plugin with the
   owner's wording, corrected (Owner answers, 1); the bold title stays, since `AGENTS.md` links to it as a
   hard rule:

   ```markdown
   koryph's packages import as [Packages](#packages) says. koryph acts on Orca only through its
   commands and runtime; it may read Orca's files, as `koryph doctor` reads a copy of its
   settings database, and never writes its store or files directly
   ([Orca spec](../../specs/orca.md) F15, F16, F21).
   ```

4. **Orca page.** After the opening paragraph of `assets/docs/orca.md`, add one paragraph:

   ```markdown
   Where Orca's orchestration skill, or the guide it loads, says otherwise on worktrees,
   `--agent` or closing finished workers, this page wins.
   ```

   It goes before the diagram, not as rule 14, because the spec's F18 holds a copy of the table
   and the rules, and a sentence outside them leaves the spec unchanged. The sentence has
   no link, because `TestRoleOrcaPage` requires each link to resolve inside `.koryph/`.

`<date>` is the day the change is made. `koryph fmt` sets the line breaks, so the verify lines
join all whitespace before they match.

## Expected size

0 added product lines. `size: 1` because approve takes a positive number, as for 0178 and 0181.
Docs, before `koryph fmt`'s wrapping: 3 lines added in 0001, 8 in 0004, 4 in the architecture page
and 3 on the Orca page: about 18 added and 11 removed.

## Risks

- The precedence sentence describes Orca's guide on 1.4.291 only. A later guide may agree with
  the page or conflict on something else. The sentence stays true either way, because the page
  wins wherever they differ.

## Owner answers

1. Principle 5 takes the proposed wording, with one fact corrected after the plan's review. The
   approved sentence said koryph reaches Orca "only through its commands and runtime", but
   `koryph doctor` also reads a copy of Orca's settings database (F15). Step 3 admits that read
   and keeps the ban on writing.
2. The Orca plugin is dropped, not parked: it is removed from the diagram and recorded as not
   planned.
3. 0001's "a project configurator" is folded in: one more amended line describes koryph as
   0004 does (step 1).
