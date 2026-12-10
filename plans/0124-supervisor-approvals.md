---
issue: none
spec: specs/orca.md
status: approved
size: 33
files:
  - internal/engine/roles.go
  - internal/engine/orca.go
  - internal/engine/doctor.go
  - internal/engine/orca_test.go
  - assets/docs/orca.md
  - assets/roles/supervisor.md
  - docs/user/config.md
  - docs/user/troubleshooting.md
  - specs/engine.md
  - specs/orca.md
verify:
  - make lint
  - test "$(go test -list '^TestOrcaSupervisorApproves$' ./internal/engine | grep -c '^TestOrcaSupervisorApproves$')" = 1
  - go test -count=1 -run '^TestOrca(Settings|SupervisorApproves)$' -v ./internal/engine
  - grep -qE '^- \[x\] AC16:' specs/orca.md && grep -qE '^- \[ \] AC17[:] recorded run' specs/orca.md && grep -qF '**F20 Permission prompts**' specs/orca.md && ! grep -qF "answer no worker's permission prompt" specs/orca.md assets/docs/orca.md && grep -qF 'orca orchestration approve' assets/docs/orca.md && grep -qF '`orca.supervisor_approves`' assets/roles/supervisor.md && grep -qF 'supervisor_approves = false' docs/user/config.md && grep -qF 'orca.supervisor_approves' docs/user/troubleshooting.md && grep -qF 'orca.supervisor_approves' specs/engine.md
  - make test
  - make remote T=test PLATFORM=x86_64-linux
  - make site-build
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0124: the supervisor answers permission prompts under orca.supervisor_approves

The Orca page's rule 6 says the supervisor answers no worker's permission prompt, so every prompt
of every worker waits for the owner. The owner decided on 2026-12-10 that whether the supervisor
may approve one is the user's setting, on by default. Orca has its own switch for the same thing:
"Let coordinators approve worker permission prompts" (`orchestrationCoordinatorApprovalsEnabled`);
`orca orchestration approve` is refused while it is off and allows once only; `deny` refuses
once only, and Orca refuses it when the prompt has no refuse-once option; a prompt the worker's
agent lets only a person approve stays with the user; the person still sees Allow and Deny, and
the first answer wins (read: `orca orchestration approve --help` and `deny --help`, 1.4.291).
koryph never writes Orca's settings ([orca](../specs/orca.md) F16), so with `orca.enabled` on
`koryph doctor` reports when the two disagree and names the person's fix. This plan amends the
spec (F15, F18, a new F20, AC16 and a recorded-run AC17) and builds what a test can prove.

```mermaid
flowchart TD
  W["worker hits a permission prompt"] --> E["Orca: an escalation to the supervisor"]
  E --> K{"orca.supervisor_approves<br/>(absent: on)"}
  K -- off --> N["answer none: the prompt is the owner's"]
  K -- on --> A{"within the role, the plan's files: and verify:<br/>and the shared rules?"}
  A -- yes --> AP["orca orchestration approve"]
  A -- no --> D["orca orchestration deny, with the reason;<br/>report it to the owner"]
  DR["koryph doctor, with orca.enabled"] -->|"FAIL when they differ;<br/>the person changes one"| X["Orca's orchestrationCoordinatorApprovalsEnabled"]
  DR --> K
```

## The key

`orca.supervisor_approves`, a boolean, `true` when absent (owner, 2026-12-10):

- The `[orca]` keys name what koryph does under Orca: `enabled` (doctor checks Orca), `reviewer`
  (how the reviewer runs). A key that names the role, `supervisor_...`, reads beside `reviewer`.
- Multi-word keys in koryph are snake case (`koryph.toml`'s `fix_cycles`, `size_cap`,
  `direct_on_main`); a bare `approvals` would read as plan approvals (`koryph approve`,
  `trust/approvers`), and `coordinator_approvals` is Orca's word for a role koryph calls the
  supervisor.
- A boolean mirrors Orca's boolean, so doctor compares two equal values.

## Steps

0. **Tests first** (step 5 says what they hold): write `TestOrcaSupervisorApproves` and the
   change to `TestOrcaSettings` before any other change, run
   `go test -count=1 -run '^TestOrca(Settings|SupervisorApproves)$' -v ./internal/engine` against
   main's code, and keep its output, which must show `TestOrcaSupervisorApproves` failing, for the
   report (step 5 names the rows that go red). After steps 1 to 4 the same command passes; keep that output too.

1. **The setting** (F20, AC16), `roles.go`: the anonymous `Orca` struct in `settings` gains
   `SupervisorApproves bool` with the tag `toml:"supervisor_approves"` (BurntSushi's match of
   key to field ignores case, not underscores). `userSettings` sets `s.Orca.SupervisorApproves = true` before `toml.DecodeFile`, which leaves a field whose key is absent as it was; that is the
   default. A value that is no boolean already fails the decode (`<file> does not parse`); no new
   refusal. The type's comment says "their Orca settings" instead of "whether doctor checks their
   Orca". The early return for a user with no known harness keeps `Orca` whole, as today.

2. **doctor's call** (F15), `doctor.go`: `orcaChecks(u.file)` becomes `orcaChecks(u)`.

3. **The comparison** (F15, F20, AC16), `orca.go`:

   - `orcaChecks` takes `u settings`; its first line is `file := u.file`, so its body is
     unchanged, and `orca:settings` calls `orcaSettings(file, u.Orca.SupervisorApproves)`. Its
     comment names the settings instead of the file.
   - `orcaSettings(file string, approves bool)`; its comment adds "checked against approves, the
     user's orca.supervisor_approves".
   - The single next step of today's failure becomes a list `next`: when `bad` is not empty after
     the permission checks, it gets today's text unchanged. Then, with a one-line comment (koryph
     never sets Orca's switch: the supervisor's page follows `orca.supervisor_approves`, so Orca
     must agree): `v, ok := doc["orchestrationCoordinatorApprovalsEnabled"].(bool)`; when
     `!ok || v != approves` (a missing key or a value that is no boolean differs too: what koryph
     cannot read never passes), `bad` gets
     `orchestrationCoordinatorApprovalsEnabled differs from orca.supervisor_approves (<approves>)`
     and `next` gets
     `turn <on|off> Let coordinators approve worker permission prompts in Orca's settings`, `on`
     when `approves` is true. Only when `ok` (Orca's value is a boolean, so flipping koryph's key
     settles it) does the fix add `, or set orca.supervisor_approves = <!approves> in <file>`, with
     a one-line comment saying so.
   - The finding's next step is `strings.Join(next, "; ")`. The printed six keys, the warnings
     and every other finding are as today.

4. **No change** to `koryph role`: the composed supervisor's page carries a link to the Orca page,
   which the supervisor reads in an Orca terminal (step 7); the supervisor reads the key from the
   user's file (step 6).

5. **Tests** in `orca_test.go`, written in step 0, on `newOrcaRig` and its `sqlite3` stand-in, as
   `TestOrcaSettings` uses them:

   - `TestOrcaSupervisorApproves`, one subtest per row, each with `[orca]` `enabled = true` plus
     the row's key, and the stand-in printing `orcaPayload` with Orca's key replaced:
     - the key absent, Orca's `true`: `ok    orca:settings: ...orchestrationCoordinatorApprovalsEnabled=true`
       (the default is on);
     - `supervisor_approves = true`, Orca's `true`: `ok`;
     - `supervisor_approves = false`, Orca's `false`: `ok ...=false`;
     - `supervisor_approves = false`, Orca's `true`: the whole line matches
       `FAIL  orca:settings: .*; orchestrationCoordinatorApprovalsEnabled differs from orca\.supervisor_approves \(false\)\. Next: turn off Let coordinators approve worker permission prompts in Orca's settings, or set orca\.supervisor_approves = true in <file> \(you\)`;
     - the key absent, Orca's `false`: the same with `(true)`, `turn on` and `= false`;
     - the key absent, Orca's key removed from the document: `... \(true\)\. Next: turn on Let coordinators approve worker permission prompts in Orca's settings \(you\)`, with no
       `or set` clause;
     - `supervisor_approves = false`, Orca's value `"off"` (no boolean): the same with `(false)`
       and `turn off`, with no `or set` clause;
     - `supervisor_approves = "yes"`: `FAIL  harnesses: .*does not parse.*`.
       On main every row but the first fails: the five that set the key are refused as a key koryph
       does not read, and the two absent-key rows (`the key absent disagrees with Orca's off`,
       `Orca's key missing names only Orca's fix`) get `ok`, because main does not compare. That is
       the failing output of step 0.
   - `TestOrcaSettings`, subtest `the real sqlite3 reads the update in the -wal and leaves both files as they were`: the `UPDATE` payload gains
     `"orchestrationCoordinatorApprovalsEnabled":true`, so the line still fails only for
     `agentPermissionDefault is full-access`, which its pattern expects at the end. No subtest is
     removed; every other `TestOrcaSettings` row keeps Orca's `true` from `orcaPayload`.
   - Wrap pattern strings so no line passes `lint.width` (a `differs` prefix and a `fix(orca, koryph)`
     helper, with an empty `koryph` for no `or set` clause, did it in the trial).

6. **The Orca page**, `assets/docs/orca.md` (F18, F20):

   - The table gains a row after `Answer`: Step `Permission prompt`; Command
     `orca orchestration approve --dispatch <d> --prompt <approval id> --reason "<why>" --json`;
     `deny` with the same options; Pitfall `Read, not run: once only; approve refused while Orca's setting is off, deny when the prompt has no refuse-once option; a person-only prompt stays with the user; the first answer wins`.
   - Rule 06 ends at `change no setting, account or plugin of Orca's.`
   - Rule 11 reads `Nothing in Orca approves a plan, merges or pushes`, so it does not read as
     the new rule's `approve`.
   - New rule 12: a worker's permission prompt reaches you as an escalation. While the user's
     `orca.supervisor_approves` is on (in `$XDG_CONFIG_HOME/koryph/tiers.toml` when
     `XDG_CONFIG_HOME` is set, else `~/.config/koryph/tiers.toml`; absent means on), answer it at
     once: `approve` what the worker's role page, the plan's `files:` and `verify:` commands and
     the shared rules allow; `deny` the rest with the reason and report it to the owner. A prompt
     Orca refuses to let you answer stays with the owner. With the key off, answer none: the
     prompt is the owner's. With `orca.enabled` on, `koryph doctor` fails while Orca's setting
     differs.
   - The diagram gains the edge `R -->|"permission prompt: an escalation"| M`.
   - The `## Limits` line `Not yet run: ... a worker's permission prompt ...` stays.

7. **The supervisor's page**, `assets/roles/supervisor.md`: its last line becomes
   `In an Orca terminal, also follow [`.koryph/docs/orca.md`](../docs/orca.md); you answer a worker's permission prompt only while the user's `orca.supervisor_approves` is on, as its rule 12 says.`
   It stays outside `Read first:` (AC9).

8. **Docs**:

   - `docs/user/config.md`: the `[orca]` example gains
     `supervisor_approves = false         # your supervisor answers no worker's permission prompt; true when absent`.
     The paragraph says `[orca]` holds three keys and adds: `supervisor_approves`, on when absent,
     lets a supervisor under Orca approve or deny its workers' permission prompts within its
     plan; off, it answers none. koryph never changes Orca's own switch, "Let coordinators
     approve worker permission prompts"; with `enabled` on, `koryph doctor` fails while the two
     differ.
   - `docs/user/troubleshooting.md`: the `orca:settings` row, already headed `With orca.enabled`, adds `and Let coordinators approve worker permission prompts matches orca.supervisor_approves`.

9. **Specs**:

   - `specs/orca.md`:
     - The Problem table gains: `Orca 1.4.291 | Lets a coordinator allow a worker's permission prompt once only while the person's setting allows it, and refuse one once when the prompt offers that; a person-only prompt stays with the person; the first answer wins | read`.
     - UC1 step 2 adds: and set "Let coordinators approve worker permission prompts" to match
       `orca.supervisor_approves` (F20). UC1 criteria add AC16.
     - UC4 gains extension `4b. The worker hits a permission prompt: F20.` UC4 criteria add AC17.
     - New **F20 Permission prompts** (UC1, UC4; AC16), in a new section `### Permission prompts` after F19's section, so the ids stay in number order: whether the supervisor answers
       a worker's permission prompt is the user's `orca.supervisor_approves`, on by default. On,
       it approves through `orca orchestration approve` what the worker's role, the plan's
       `files:` and `verify:` and the shared rules allow, and denies the rest with its reason,
       reported to the owner. Orca allows or refuses once only, never a standing rule; it refuses
       `approve` while its own switch is off and `deny` when the prompt has no refuse-once
       option; a prompt only a person may approve stays with the person; the first answer wins
       (read). A prompt Orca will not let the supervisor answer stays with the owner. Off, it
       answers none. koryph never changes Orca's switch (F16); with `orca.enabled` on,
       `koryph doctor` reports a mismatch (F15).
     - F15's `FAIL` bullet adds: and when `orchestrationCoordinatorApprovalsEnabled` differs from
       `orca.supervisor_approves`, a missing or non-boolean value included; the next step names
       Orca's switch, and the flip of `orca.supervisor_approves` only when Orca's value is a
       boolean (F20).
     - F18: the table row, rule 06, rule 11 and rule 12 of step 6, with `(F20)` on rule 12. Its
       introduction's "each command was observed on 1.4.291" becomes "each command but the
       permission prompt's was observed on 1.4.291; that one is read from its help".
     - What changes elsewhere: the engine F10 and F11 line names `orca.supervisor_approves`.
     - New **AC16**, ticked: with `orca.enabled` on, `orca.supervisor_approves` absent or `true`
       and Orca's switch on, or both off, `orca:settings` passes; when two booleans differ it
       fails naming both fixes; when Orca's key is missing or no boolean it fails naming only
       Orca's switch; a key value that is no boolean is refused.
     - New **AC17**, open, written `- [ ] AC17: recorded run: ...`: with
       `orca.supervisor_approves` on and Orca's switch on, a worker's permission prompt within its
       role and plan is approved by the supervisor with `orca orchestration approve`, and one
       outside them is denied with `deny` and a reason, which the supervisor's report to the
       owner names; with the key and Orca's switch off, the supervisor answers no prompt and the
       owner answers it. Plan 0123's recorded run ticks it.
     - `Status:` stays `planned` (plan 0123).
   - `specs/engine.md` F11: after `orca.reviewer`, `and orca.supervisor_approves, on by default, which lets the supervisor answer its Orca workers' permission prompts ([orca](orca.md) F20)`.

## Why koryph, not Orca

Orca has the switch but not the rule: it cannot know what a plan's `files:` and `verify:` allow,
and its setting is the person's, which koryph never writes (F16). koryph's setting carries the
supervisor's rule, and doctor is the only place that sees both.

## Expected size

33 added product lines, measured: the change was written in a throwaway clone of `a481cef`,
formatted by `koryph fmt`, and passed `make lint` and the `TestOrca` tests. `orca.go` +26 −7 (the
two signatures and comments 5, `file := u.file` 1, `next` and today's text 4, the comment, the
comparison and the conditional fix 12, the finding 1, the formatter's breaks 3), `roles.go` +6 −4
(the struct realigned 3, the default 1, the comment 2), `doctor.go` +1 −1. Comparable:
[0122](../plans/0122-orca-supervisor-page.md) (`size: 17`) added an `[orca]` key with its refusal
and landed `roles.go` +20 −4 (`57dc871` to `a481cef`); [0120](../plans/0120-adoption-fixes.md)
(`size: 28`) changed doctor findings' text. Tests about 39 lines; docs and specs about 45;
neither counts.

## Risks

- **Doctor fails after an upgrade.** With the key absent (on), a person whose Orca has the
  switch off gets `FAIL` until they turn it on or set the key off; one who never set it gets
  `FAIL` until they turn it on in Orca. That is the owner's default; the finding names the fix.
- **Not run.** How a prompt reaches the supervisor and `approve`'s behaviour are read from
  1.4.291's help, not observed; the page's table row says so and F19's not-run line stays. AC17
  stays open until plan 0123's recorded run gives its evidence.
- **Plan 0123 overlaps.** Its `files:` hold `specs/orca.md`, `assets/docs/orca.md` and
  `docs/user/config.md`, so the two never run at once. This plan goes first; 0123 then runs with
  the key on and checks that the supervisor approved only within the plan, then with the key and
  Orca's switch off; it ticks AC17 only when both cases pass.
