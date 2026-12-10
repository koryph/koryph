---
issue: none
spec: specs/orca.md
status: approved
size: 13
files:
  - internal/engine/roles.go
  - internal/engine/roles_test.go
  - assets/docs/orca.md
  - assets/roles/supervisor.md
  - docs/user/config.md
  - specs/engine.md
  - specs/orca.md
verify:
  - make lint
  - test "$(go test -list '^TestRoleOrcaApprovals$' ./internal/engine | grep -c '^TestRoleOrcaApprovals$')" = 1
  - go test -count=1 -run '^TestRole(OrcaApprovals|Instructions|Start|OrcaPage)$' -v ./internal/engine
  - tr -s '\n' ' ' <assets/docs/orca.md | grep -qF 'without that line it is off for you' && tr -s '\n' ' ' <specs/orca.md | grep -qF 'without that line it is off for you' && tr -s '\n' ' ' <specs/orca.md | grep -qF 'The supervisor gets the key at launch' && tr -s '\n' ' ' <assets/roles/supervisor.md | grep -qF 'only while your instructions say' && tr -s '\n' ' ' <specs/engine.md | grep -qF 'one line stating `orca.supervisor_approves`' && tr -s '\n' ' ' <docs/user/config.md | grep -qF 'off, or with `enabled` off, it answers none' && tr -s '\n' ' ' <docs/user/config.md | grep -qF 'states the key in the supervisor' && grep -qE '^- \[x\] AC16[:]' specs/orca.md && ! grep -qF 'koryph/tiers.toml' assets/docs/orca.md specs/orca.md && ! grep -qF 'supervisor cannot read' specs/orca.md docs/user/config.md
  - make test
  - make remote T=test PLATFORM=x86_64-linux
  - make site-build
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0125: koryph role states orca.supervisor_approves in the supervisor's instructions

Plan 0124 has the supervisor read `orca.supervisor_approves` from the user's `tiers.toml` (the
Orca page's rule 12, the supervisor's page). The Claude baseline denies that read at the default
path (`assets/harness/claude/settings.json`: `Read(~/.config/koryph/**)`,
`Bash(*.config/koryph/*)`), and a session that has to find and read a settings file needs
something beyond its role and plan ([project](../specs/project.md) P2). `koryph role` already reads the
user's settings when it starts the supervisor; it states the one value the rule needs in the
supervisor's instructions, and the rule takes the value from there. No key is added.

```mermaid
flowchart LR
  U[("the user's tiers.toml<br/>(read by koryph at launch)")] --> K["koryph role / brief supervisor"]
  K -->|"orca.enabled on"| L["instructions end:<br/>Under Orca, ... is on | off"]
  K -->|"orca.enabled off"| N["no line"]
  L --> R{"rule 12"}
  N --> R
  R -- "on" --> A["approve or deny within the plan"]
  R -- "off, or no line" --> O["answer none: the owner's"]
```

## Steps

0. **Test first** (step 3 says what it holds): add `TestRoleOrcaApprovals` to `roles_test.go`
   before any other change, run
   `go test -count=1 -run '^TestRoleOrcaApprovals$' -v ./internal/engine` against main's code,
   and keep its output for the report: the nine subtests of `absent is on`, `on` and `off` fail
   (main adds no line); the three of `Orca not enabled` pass. After steps 1 and 2 the same command passes; keep that
   output too.

1. **The line** ([orca](../specs/orca.md) F20, AC16; [engine](../specs/engine.md) F10),
   `roles.go`, `instructions`:

   - It takes the user's settings: `func instructions(role string, s sources, u settings) string`.
     Its comment adds, after "each once": `, and for the supervisor of a user with Orca enabled their orca.supervisor_approves`.

   - After the loop over the pages, with the one-line comment `// The supervisor gets at launch the one setting its rule 12 needs.`:

     ```go
     if role == "supervisor" && u.Orca.Enabled {
     	on := map[bool]string{true: "on", false: "off"}[u.Orca.SupervisorApproves]
     	b += "\nUnder Orca, the user's orca.supervisor_approves is " + on + ": follow rule 12 of .koryph/docs/orca.md.\n"
     }
     ```

     The key's default (on when absent) is `userSettings`' as today.

2. **The callers**, `roles.go`, `role`: `s := userSettings()` moves from after the `brief`
   branch to just before it, so `koryph brief` prints the text the harness gets (engine UC10
   1f); the warnings loop and the no-harness refusal stay after the branch, so `brief` still
   warns of nothing and needs no harness. The three calls become `instructions(name, src, s)`
   (brief, Codex and Grok) and `instructions(a, src, s)` (the Claude Code agents loop).

3. **The test**, `TestRoleOrcaApprovals` in `roles_test.go`, after `TestRoleOrcaPage`. With
   `line = "\nUnder Orca, the user's orca.supervisor_approves is %s: follow rule 12 of .koryph/docs/orca.md.\n"`, one subtest per row and harness (`claude`, `codex`, `grok`), named
   `<harness>: <row>`, on `roled(t, "harnesses = [\"<harness>\"]\n[orca]\n"+row)`:

   | Row                | `[orca]`                                        | The supervisor's text ends with |
   | ------------------ | ----------------------------------------------- | ------------------------------- |
   | `absent is on`     | `enabled = true`                                | the line with `on`              |
   | `on`               | `enabled = true`, `supervisor_approves = true`  | the line with `on`              |
   | `off`              | `enabled = true`, `supervisor_approves = false` | the line with `off`             |
   | `Orca not enabled` | nothing (the key's default, on)                 | no line                         |

   Each subtest runs `koryph role supervisor` and collects each role's text as its harness got
   it: in Claude Code every returned agent's prompt (supervisor, implementer, reviewer), in Codex
   and Grok the last argument. It then runs `koryph brief <role>` for every role; where a
   harness text was collected, brief's output must equal it, and brief's output stands for the
   rest. The supervisor's text must end with `</role>\n` plus the row's line; every other
   role's text, and the supervisor's in the last row, holds no `orca.supervisor_approves is`.
   In the trial, dropping `role == "supervisor"` from step 1's condition failed the enabled
   rows, and dropping `u.Orca.Enabled` failed the last row, on all three harnesses. No test is
   removed; `TestRoleStart` passes unchanged.

4. **The Orca page**, `assets/docs/orca.md`, rule 12: the parenthesis naming the file goes.
   It reads: A worker's permission prompt reaches you as an escalation. Your instructions say
   whether the user's `orca.supervisor_approves` is on or off in a line `koryph role` adds while
   their `orca.enabled` is on; without that line it is off for you. While it is on, answer each
   prompt at once: (the `approve` and `deny` text as today). A prompt Orca refuses to let you
   answer stays with the owner. While it is off, answer none: the prompt is the owner's. With
   `orca.enabled` on, `koryph doctor` fails while Orca's setting differs.

5. **The supervisor's page**, `assets/roles/supervisor.md`, last line: `... you answer a worker's permission prompt only while your instructions say the user's `orca.supervisor_approves` is on, as its rule 12 says.` It stays outside `Read first:` (AC9).

6. **Docs**, `docs/user/config.md`:

   - The `[orca]` paragraph: `supervisor_approves ... within its plan; off, or with `enabled`off, it answers none.`koryph role` states the key in the supervisor's instructions at launch.`
   - `## Starting a role`, after the sentence on \[instructions\]: `With `orca.enabled`on, the supervisor's end with a line stating`orca.supervisor_approves`.`

7. **Specs**:

   - `specs/orca.md`:
     - F18's rule 12: the text of step 4, ending `(F20)`.
     - F20, before "koryph never changes Orca's switch": The supervisor gets the key at launch:
       with `orca.enabled` on, `koryph role` ends its instructions with one line stating it
       ([engine](engine.md) F10); without that line it answers none.
     - AC16, ticked, adds: With `orca.enabled` on, the supervisor's instructions from
       `koryph role` and `koryph brief` end with the line of F20, `on` with the key absent or
       `true` and `off` with it `false`; no other role's has it, and without `orca.enabled` none
       has.
     - What changes elsewhere, the engine F10 line: `koryph role` gains the run-once form of F13
       and the supervisor's line of F20.
   - `specs/engine.md` F10's composition bullet: `... the role's page, then, for the supervisor of a user with `orca.enabled`on, one line stating`orca.supervisor_approves` ([orca](orca.md) F20).`

## Why koryph, not Orca

Orca does not know koryph's key. `koryph role` already reads the user's settings to start the
session, so it hands the value over at launch, and the Claude baseline's deny of koryph's
settings stays as it is.

## Expected size

13 added product lines, measured: the change was written in a throwaway clone of `a4b765e`,
formatted by `koryph fmt`, and passed `koryph lint` and the whole `internal/engine` package. `roles.go` +13 −7:
the comment and signature 4 (+4 −3), the stated line with its comment 5, `userSettings` moved 1
(+1 −1), the three calls 3 (+3 −3). Comparable: [0124](../plans/0124-supervisor-approvals.md)
(`size: 33`) landed `roles.go` +6 −4 for the key; [0122](../plans/0122-orca-supervisor-page.md)
(`size: 17`) landed `roles.go` +20 −4 for `orca.reviewer`'s branch in `role`. Tests 47 lines;
docs and specs about 20; neither counts.

## Risks

- **brief reads the user's settings.** A `tiers.toml` that does not parse, or has a key koryph
  does not read, now refuses `koryph brief` as it refuses `koryph role`; with no file, brief
  works as today. That is the price of UC10 1f's "the same text".
- **Off without `orca.enabled`.** A user who runs a supervisor in Orca with `orca.enabled` off
  gets no line, and the supervisor answers no prompt even though the key's default is on. That
  fails closed: the owner answers, as before 0124, and doctor is off for them anyway.
- **Plan 0123 overlaps.** Its draft's `files:` hold `specs/orca.md`, `assets/docs/orca.md` and
  `docs/user/config.md`, so the two never run at once. This plan goes first; 0123's recorded
  run then checks the supervisor against the line, not the file.
