---
issue: none
spec: specs/orca.md
status: draft
size: 157
files:
  - internal/engine/orca.go
  - internal/engine/roles.go
  - internal/engine/approve.go
  - internal/engine/orca_test.go
  - specs/orca.md
  - specs/engine.md
  - docs/decisions/0002-orca.md
  - docs/dev/security.md
  - docs/user/config.md
  - docs/user/install.md
  - docs/user/troubleshooting.md
  - docs/user/orca.md
verify:
  - test "$(go test -list '^TestOrcaConfigure$' ./internal/engine | grep -c '^TestOrcaConfigure$')" = 1 && go test -count=1 -run '^TestOrca(Configure|Off|Settings|SupervisorApproves)$' -v ./internal/engine && make lint && go test -count=1 -run '^TestSetup$' ./internal/engine && make test && make remote T=test PLATFORM=x86_64-linux && make site-build
  - grep -qF '**F21 Setup sets Orca' specs/orca.md && grep -qE '^- \[x\] AC18[:]' specs/orca.md && grep -qE '^- \[ \] AC19[:] recorded run' specs/orca.md && tr -s '\n' ' ' <specs/orca.md | grep -qF 'sets nothing of it but what F21 names' && ! tr -s '\n' ' ' <specs/orca.md | grep -qF 'updates and sets nothing of Orca' && ! tr -s '\n' ' ' <specs/orca.md | grep -qF "Writing Orca's settings" && tr -s '\n' ' ' <specs/engine.md | grep -qF '`orca.configure`, on by default' && tr -s '\n' ' ' <specs/engine.md | grep -qF 'it then sets Orca' && grep -qF 'configure = false' docs/user/config.md && tr -s '\n' ' ' <docs/user/config.md | grep -qF '`[orca]` holds four keys' && tr -s '\n' ' ' <docs/user/install.md | grep -qF 'start Orca and run `koryph setup` again' && tr -s '\n' ' ' <docs/user/troubleshooting.md | grep -qF 'moves the full-access permissions `orca:settings` fails on to `own` when Orca accepts the change' && tr -s '\n' ' ' <docs/decisions/0002-orca.md | grep -qF 'amended 2026-12-10' && tr -s '\n' ' ' <docs/dev/security.md | grep -qF "Orca's runtime token is Orca's" && tr -s '\n' ' ' <specs/orca.md | grep -qF 'or the minimum alone while no maximum is stated' && tr -s '\n' ' ' <specs/engine.md | grep -qF 'after one that succeeded, with the same settings' && tr -s '\n' ' ' <specs/orca.md | grep -qF "refuses nothing above it but setup's step for Orca (F21)" && tr -s '\n' ' ' <specs/orca.md | grep -qF 'names neither the default nor `claude`, `codex` or `grok` at full access' && tr -s '\n' ' ' <docs/user/orca.md | grep -qF 'With Orca running, run `koryph setup`' && grep -qF '| read at 1.4.291 |' specs/orca.md && tr -s '\n' ' ' <specs/orca.md | grep -qF "reads Orca's runtime file once, before judging its status" && tr -s '\n' ' ' <docs/decisions/0002-orca.md | grep -qF '`settings.getAgentLaunch` was sent once, read-only' && tr -s '\n' ' ' <docs/decisions/0002-orca.md | grep -qF '`settings.mutateAgentLaunch` was never sent' && ! tr -s '\n' ' ' <docs/decisions/0002-orca.md | grep -qF 'not exercised until AC19' && tr -s '\n' ' ' <docs/user/orca.md | grep -qF 'no line is `FAIL`; `orca:settings` may warn' && ! tr -s '\n' ' ' <docs/user/orca.md | grep -qF 'line is `ok`'
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0126: koryph setup sets Orca's agent permissions through its running runtime

With `orca.enabled` on, `koryph doctor`'s `orca:settings` fails while Orca's agent permission
default or its `claude`, `codex` or `grok` override is `full-access`, and today the person fixes
each in Orca's settings window ([orca](../specs/orca.md) F15, F16). The owner decided on
2026-12-10 that `koryph setup`, which the owner runs, sets them, unless the user's new
`orca.configure` is off. It does so through Orca's runtime while Orca runs, so Orca's own store
saves the change; koryph writes nothing of Orca's. No call of Orca's runtime sets "Let
coordinators approve worker permission prompts" (only its window does), so setup names that
switch when it differs from `orca.supervisor_approves`.
With the runtime unreachable, setup says to start Orca and run it again; there is no path while
Orca is stopped. The calls are Orca's internal ones, so setup makes them only on the Orca versions
they were read or run on. `koryph doctor` stays the check.

**Orca's runtime** (read: Orca 1.4.291's bundle and `stablyai/orca` at `v1.4.291`; one
read-only `settings.getAgentLaunch` sent to confirm the answer's shape):

- `orca-runtime.json` in Orca's data folder (mode 0600) holds `runtimeId`, `transports` (the
  first of kind `unix` names the socket) and `authToken`.
- A request is one line, `{"id","authToken","method","params"}`. The answer is one line:
  `{id, ok:true, result, _meta:{runtimeId}}` or `{id, ok:false, error:{code, message}}`.
  `{"_keepalive":true}` lines come before an answer only during a long poll, and no `settings.*`
  method is one, so koryph reads one answer. Nothing bounds what `error.message` holds, so koryph
  prints none of it.
- `settings.getAgentLaunch` (no params) answers `result.settings.agentPermission` as
  `{default, overrides}`. `settings.mutateAgentLaunch` with
  `{"type":"permission","choice":"own"}` sets the default and keeps every override; with
  `"agent":"grok"` added, it sets that agent's override. These are the two shapes Orca's
  settings window sends. Orca has saved the change in its profile store when it answers, and
  every open window updates.
- Only the token gates the call; no `orca` command wraps it.

```mermaid
flowchart TD
  S["koryph setup: the hooks line"] --> E{"orca.enabled and<br/>orca.configure (absent: on)?"}
  E -- no --> X["nothing more: no socket, no sqlite3"]
  E -- yes --> T["orca-runtime.json read once:<br/>every call goes to that runtime"]
  T --> Q{"orca status --json:<br/>runtime ready?"}
  Q -- "no status, or not ready" --> R1
  Q -- yes --> V{"a version, from F17's minimum<br/>to its maximum, or the minimum alone?"}
  V -- "no: malformed or another" --> R2
  V -- yes --> F{"that file read<br/>and its socket connects?"}
  F -- no --> R1["refused: start Orca, then run koryph setup again"]
  F -- yes --> G["settings.getAgentLaunch"]
  G --> L{"default, claude, codex, grok:<br/>each at full-access?"}
  L -- "yes, each" --> M["settings.mutateAgentLaunch choice own;<br/>its answer shows own: a line full-access -> own"]
  L -- no --> A
  M --> A{"Orca's approvals switch, read as doctor reads it,<br/>matches orca.supervisor_approves?"}
  A -- no --> N["a line: turn on|off Let coordinators approve<br/>worker permission prompts in Orca's settings"]
  A -- yes --> D["done"]
  N --> D
  G & M -- "refused, no answer, another id or runtime,<br/>no permissions, or no change shown" --> R2["refused: run koryph doctor,<br/>set in Orca's settings what it names"]
```

## The key

`orca.configure`, a boolean, `true` when absent (owner, 2026-12-10). It goes in the user's
`tiers.toml` beside `enabled`, `reviewer` and `supervisor_approves`, not in `koryph.toml`,
because a project has no Orca setting (F15). It is decoded with the other keys and takes effect
only while `enabled` is on. Like `reviewer`, it names what koryph does under Orca.

## Steps

0. **Test first.** Write `TestOrcaConfigure` and its helpers (step 5) before any other change,
   run `go test -count=1 -run '^TestOrcaConfigure$' -v ./internal/engine` against main's code,
   and keep the output for the report. The two rows with a key off pass on main, which reads no
   Orca setting in setup; the fifteen others fail. After steps 1 to 4 the same command passes;
   keep that output too.

1. **The setting** (F21), `roles.go`: the anonymous `Orca` struct in `settings` gains
   `Configure bool` after `Enabled`. `userSettings`'s preset line becomes
   `s.Orca.SupervisorApproves, s.Orca.Configure = true, true`, so an absent key reads as on.
   The unknown-key check needs nothing more. A value that is not a boolean already fails the
   decode.

2. **The call** (engine UC1, orca F21), `approve.go`: setup's case becomes
   `return run(name, func() { installHooks(args); configureOrca(userSettings()) }), true`.
   The call goes after `installHooks`, not inside it, because `installHooks` returns early once
   the hooks are installed, and a second run must still reach Orca.

3. **What doctor and setup share**, `orca.go`: the start of `orcaSettings`, from its `db :=`
   line to the `telemetry.optedIn` flattening, becomes
   `func orcaDocument(file string) map[string]any`, which ends `return doc`. Its comment:
   `orcaDocument is Orca's settings document, read from a copy of its database, with telemetry.optedIn at the top.` `orcaSettings` keeps its comment and signature and begins
   `doc := orcaDocument(file)`. Doctor's output and every doctor test stay unchanged.

4. **Setting Orca** (F21, AC18), `orca.go`, three functions after `orcaSettings`, with the
   imports `cmp`, `crypto/rand` and `net`:

   - `configureOrca(u settings)`, commented as setup's step for a user with `orca.enabled` and
     `orca.configure` on: through the running Orca, as its settings window does, it moves each
     agent permission `orca:settings` fails on from full-access to own, one line each, and names
     Orca's approvals switch, which no runtime call sets, when it differs from
     `orca.supervisor_approves`.
     - It returns at once unless `u.Orca.Enabled && u.Orca.Configure`, so with a key off it runs
       nothing of Orca's.
     - `dir` is `$HOME/Library/Application Support/Orca`, the folder doctor's database path is
       in.
     - **The runtime first.** Before `orca status`, it reads `dir/orca-runtime.json` and
       decodes it into `rt orcaRuntime`, keeping the error of either as `rtErr`. It reads the
       file no more, so every call goes to the socket and is checked against the id of the
       runtime read before its status and version were judged. Its comment: Orca restarts
       unasked, so the runtime is read once, before its status; a replacement's calls would
       carry permissions read from the old one.
     - **Readiness, then the version**, in doctor's order. It decodes `orca status --json` as
       doctor's `orcaChecks` does, into `Result.Runtime.AppVersion` and `State`. An error there,
       or a state other than `ready`, refuses with the unreachable refusal below, its
       parenthesis holding the error or `runtime <state>`; a stopped Orca's empty version is
       never judged. With `r` the decoded `orcaVersions`,
       `line, low, _ := orcaRange(orcaVersions, version)`; when the version fails doctor's own
       syntax check, `versionNumber` then `preRelease` anchored at both ends, or `low`, or
       `compareVersions(version, cmp.Or(r.Maximum, r.Minimum)) > 0`, it refuses with
       `orcaRefused("Orca " + line + " is outside the versions its settings calls were read on")`.
       The syntax check comes first because `compareVersions` takes `1.4.291-` as `1.4.291`.
       Its comment: Orca's settings calls are internal, so they are made only on the versions
       they were read or run on: from the minimum to the maximum, or the minimum alone while no
       maximum is stated.
     - Then, when `rtErr` is not nil, it refuses
       `refuse("to set Orca's settings", "Orca's runtime cannot be reached (<rtErr>)", "start Orca, then run koryph setup again", "owner")`,
       so readiness stays the first refusal.
     - A local `type launch struct{ Settings struct{ AgentPermission struct{ Default string; Overrides map[string]string } } }`
       and a closure `permission(l launch, agent string) string`: `Default` for `""`, else
       `Overrides[agent]`.
     - It calls `orcaCall(rt, "settings.getAgentLaunch", nil, &have)`. An empty `Default`, an answer with no
       permission projection, refuses with
       `orcaRefused("Orca's runtime answered settings.getAgentLaunch with no agent permissions")`.
     - For `agent` in `"", "claude", "codex", "grok"`, the key is `agentPermissionDefault`, or
       `agentPermissionOverrides.<agent>` for an agent. The params are
       `map[string]string{"type": "permission", "choice": "own"}`, plus `"agent"` for an agent.
       When `permission(have, agent)` is `full-access`, it calls
       `orcaCall(rt, "settings.mutateAgentLaunch", params, &got)` with a fresh `got launch`;
       unless `permission(got, agent)` is `own` it refuses with
       `orcaRefused("Orca's runtime answered settings.mutateAgentLaunch with " + key + " not own")`;
       then it prints `Orca's <key>: full-access -> own`. It prints nothing else for the
       permissions.
     - With `on := u.Orca.SupervisorApproves`, when
       `orcaDocument(u.file)["orchestrationCoordinatorApprovalsEnabled"]` is not a boolean equal
       to `on`, it prints
       `Orca's orchestrationCoordinatorApprovalsEnabled: turn <on|off> Let coordinators approve worker permission prompts in Orca's settings, as orca.supervisor_approves is <true|false>; no call of Orca's runtime sets it`.
       That condition is doctor's (F15). A database read that fails ends setup with doctor's
       own finding.
   - `orcaRefused(why string)`, commented as refusing setup's step for Orca for `why`, once
     Orca may have been reached:
     `refuse("to set Orca's settings", why, "run koryph doctor, and set in Orca's settings what it names", "owner")`.
     Its callers are the version, the projection, the change and `orcaCall`'s three answers.
   - `type orcaRuntime struct{ RuntimeID string; Transports []struct{ Kind, Endpoint string }; AuthToken string }`,
     before `orcaCall`, commented as Orca's runtime file: the runtime's id, where it listens
     and its token.
   - `orcaCall(rt orcaRuntime, method string, params, result any)`, commented as: it sends
     `method` with `params` to the runtime `rt`, on a connection of its own, and decodes the
     answer's result into `result`. It refuses when the runtime cannot be reached, and when no
     result comes back, which leaves unknown whether a change was made.
     - The endpoint is `rt`'s first transport of kind `unix`, and it dials it with
       `net.Dial("unix", endpoint)`, then `defer conn.Close()`, so the connection closes after
       the answer or a refusal, as Orca's own CLI ends its connection after the reply. A dial
       error refuses
       `refuse("to set Orca's settings", "Orca's runtime cannot be reached (<err>)", "start Orca, then run koryph setup again", "owner")`.
     - The id is `rand.Text()`. The request is `json.Marshal` of a struct tagged `id`,
       `authToken`, `method` and `params,omitempty`, so `settings.getAgentLaunch` sends no
       `params`. It writes the request plus `\n`. It sets no deadline, so it reads no clock
       (N2); a runtime that never answers holds setup until the owner interrupts it.
     - On a write that succeeds it decodes one answer with `json.NewDecoder(conn)` into a
       struct of `ID`, `OK`, `Result any` and `Meta struct{ RuntimeID string }`
       (`json:"_meta"`). Before decoding, `Result` is set to `result`, so the decoder fills the
       caller's value. The struct has no field for Orca's error.
     - It refuses with `orcaRefused("Orca's runtime " + …)`, one of these, checked in this
       order:
       - `gave no answer to <method> (<err>)` on a write or decode error, `EOF` included;
       - `answered <method> for another request or runtime` when the id differs, or when the
         answer has `ok` true and its `_meta.runtimeId` differs from `rt.RuntimeID` (a failure's
         `_meta` is optional);
       - `refused <method>` when `ok` is false. Its comment: Orca's error message is not
         printed, since nothing promises it leaves out what the request carried.
     - The token is used only in the request line. No message holds it, that line or any text
       of Orca's answer.

5. **Tests** in `orca_test.go`, written in step 0, on `newOrcaRig` with its `sqlite3`
   stand-in printing `orcaPayload` (Orca's approvals switch on):

   - `orcaRuntimeFile`, the constant
     `Library/Application Support/Orca/orca-runtime.json`.

   - `(r *orcaRig) untouched(t) func(*testing.T)`: `TestOrcaSettings`'s `after` closure lifted
     unchanged into a rig method, which snapshots the rig's home tree when called and returns
     the check: the home tree as it was, an empty `TMPDIR`, and every `sqlite3` call given
     `-init /dev/null` and a path under `TMPDIR`, outside the home. `TestOrcaSettings` takes its
     `after` from it; its assertions stay the same.

   - `(r *orcaRig) runtime(t, id string, replies ...string) func() []string`: a fake runtime.

     - It listens with `net.Listen("unix", …)` on `s.sock` in a folder from
       `os.MkdirTemp("", "o")`, removed by `t.Cleanup`. A short folder is needed because
       macOS caps a socket path at 104 bytes and `t.TempDir()` can exceed that.
     - It writes the runtime file under the rig's home: `runtimeId` `id`, a `unix` transport
       on the socket and a `websocket` one, and `authToken` `test-token`.
     - A goroutine accepts connections. On each one it reads one line with a `bufio.Scanner`
       whose buffer is 1 MiB, records it under a mutex, writes back the next reply with `%s`
       replaced by the request's id, nothing for an empty reply, and closes the connection.
       Closing after one reply is what `orcaCall`'s one call per connection expects, and it
       ends the no-JSON row at once, since `orcaCall` sets no deadline.
     - The returned function gives the lines received so far.

   - `launch(def, overrides string) string`: a `settings.getAgentLaunch` answer with
     `"permissionMode":"mixed"` beside `agentPermission`, which koryph ignores.

   - `TestOrcaConfigure`, one subtest per row, each running `koryph setup` in the doctored
     clone with the rig's `HOME`, `XDG_CONFIG_HOME`, `TMPDIR` and `PATH`, and with `orca`
     standing in for `orca status --json` at the row's version (the minimum when empty), except
     the stopped row. A row's fake runtime is `rt-1` unless the row says otherwise.

     - Each row checks:

       - the exit status;
       - the whole output, line by line, after
         `hooks already installed: <clone>/.git/hooks`;
       - that `test-token` is not in the output;
       - the exact request lines, with the random id replaced by `ID`. The read is
         `{"id":"ID","authToken":"test-token","method":"settings.getAgentLaunch"}`. A change
         is `…"method":"settings.mutateAgentLaunch","params":{["agent":"<a>",]"choice":"own","type":"permission"}}`;
       - `untouched`'s check, its snapshot taken after the fake runtime wrote its file, so a
         file created, changed or removed anywhere under the home fails the row, as does
         `sqlite3` given Orca's own database;
       - that `orca` ran unless a key is off, and `sqlite3` exactly when setup reached Orca and
         was not refused.

     - The rows, with `[orca]` `enabled = true` unless stated:

     - `enabled = false`: only the hooks line; no request; no `orca`, no `sqlite3`.

     - `configure = false`: the same.

     - default, `claude`, `codex`, `grok` and `cursor` at `full-access`, each change's answer
       showing it: the read and four changes, in that order, and four lines
       `Orca's agentPermissionDefault: full-access -> own`,
       `Orca's agentPermissionOverrides.claude: …`, `…codex: …`, `…grok: …`; `cursor` is
       untouched.

     - default `ask`, `grok` `own` and `cursor` `full-access`: only the read; only the hooks
       line.

     - `supervisor_approves = false` with Orca's switch on: the read and the approvals line
       with `turn off` and `false`.

     - Orca one patch above the minimum, no maximum stated: status 3,
       `… Orca <v>, minimum <m> is outside the versions its settings calls were read on. Next: run koryph doctor, and set in Orca's settings what it names (owner)`;
       no request.

     - Orca at the minimum followed by `-`: status 3, the same refusal with that version; no
       request.

     - `orca` printing the literal
       `{"result":{"runtime":{"appVersion":"","state":"stopped"},"repos":[]}}`, not
       `orcaRig.status`, which puts the minimum in an empty version, so a check of the version
       before readiness fails this row; the runtime file and its socket in place: status 3,
       `koryph setup: refused to set Orca's settings: Orca's runtime cannot be reached (runtime stopped). Next: start Orca, then run koryph setup again (owner)`;
       no request.

     - no runtime file: status 3,
       `koryph setup: refused to set Orca's settings: Orca's runtime cannot be reached (…). Next: start Orca, then run koryph setup again (owner)`;
       no request.

     - `ok:true` with `"settings":{}`: status 3,
       `… answered settings.getAgentLaunch with no agent permissions. …`.

     - a change whose answer still shows the default at `full-access`: status 3,
       `… answered settings.mutateAgentLaunch with agentPermissionDefault not own. …`.

     - `ok:false` on the first change, with code `runtime_error test-token` and message
       `Bad token test-token`: status 3,
       `… Orca's runtime refused settings.mutateAgentLaunch. Next: run koryph doctor, and set in Orca's settings what it names (owner)`.

     - an answer whose id is `x`, and one whose `_meta.runtimeId` is `rt-2`: status 3,
       `… answered settings.getAgentLaunch for another request or runtime. Next: …`.

     - Orca replaced while `orca status` runs: before the run, the row starts a fake runtime
       `rt-2` with no replies and moves its runtime file to `orca.runtime` in the rig's `bin`,
       then starts `rt-1` with a read showing the default at `full-access` and a change showing
       it `own`. Its `orca` is `standIn`'s script with `mv "$0.runtime"` and the runtime file's
       path inserted after the first line. Status 0, the one line
       `Orca's agentPermissionDefault: full-access -> own`; `rt-1` gets the read and the change,
       and `rt-2` gets no request. The row skips `untouched`'s check, since the test itself
       replaces a file in the home.

     - `{` and then a close: status 3, `… gave no answer to settings.getAgentLaunch (…)`.

     - a close with no answer: status 3, `… gave no answer to settings.getAgentLaunch (EOF)`.

     - The whole test runs in under a second. In the trial, each of these mutations failed its
       row:

       - dropping `!u.Orca.Configure`;
       - dropping the runtime-id comparison;
       - letting a version above the minimum pass with no maximum stated;
       - dropping the projection refusal, and dropping the check of a change's answer;
       - printing the refusal's answer;
       - touching `orca-runtime.json`'s modification time;
       - dropping `"codex"` from the agents.

       The report also shows that judging the version before readiness, and dropping the
       syntax check, each fail a row, as does reading the runtime file after `orca status` or
       once per call; the trial predates these rows.

     No test is removed. `TestSetup` and `TestOrcaSupervisorApproves` pass unchanged, and
     `TestOrcaSettings` changes only where it takes `after` from `untouched`.

6. **Spec, `specs/orca.md`**:

   - The Problem table gains, after the row on Orca's terminals:
     `Orca 1.4.291 | Its runtime, through the socket and token its runtime file names, sets the agent permission default or one agent's as its window does, saved before it answers; no runtime call sets the approvals switch | read at 1.4.291`.
     The legend gains: "read at 1.4.291" is what Orca 1.4.291's source and bundle say, with one
     read-only call sent. `koryph fmt` widens the table's last column.
   - In Actors, the Owner wants to "alone change Orca's settings, in its window or by running
     `koryph setup`".
   - UC1:
     - Criteria add AC18 and AC19.
     - Step 2: they turn Orca on in their koryph settings (F15) and, with Orca running, run
       `koryph setup` (F21). In Orca's window they take any other agent off full access, choose
       telemetry, artifact sharing and automatic updates, and set the approvals switch to match
       `orca.supervisor_approves` (F20).
     - Step 3 drops "turn Orca on".
     - The extension becomes "koryph does none of steps 1 and 3, and of step 2 only what F21
       names (F16). With Orca off, the default, setup and step 4 do nothing for Orca."
     - New extensions: `2a.` with `orca.configure` off, setup changes nothing of Orca's, and the
       person sets the permissions in the window too; `2b.` the runtime cannot be reached:
       setup refuses and says to start Orca and run it again (F21).
   - F16: "koryph installs, starts and updates nothing of Orca's, sets nothing of it but what
     F21 names, and writes nothing to its store or files or to a harness's home."
   - New section `### Setup` after F20's, so the ids stay in order, with **F21 Setup sets Orca's
     agent permissions** (UC1; AC18, AC19). It states:
     - what setup reads and changes, and that it prints one line per change;
     - that Orca has saved a change when it answers (read);
     - that another agent stays a warning of F15;
     - the approvals line;
     - that setup reads Orca's runtime file once, before judging its status, and makes every
       call to that runtime, so a runtime Orca restarted into meanwhile gets none;
     - that these are Orca's internal calls, made only on F17's minimum to its maximum, or the
       minimum alone while no maximum is stated;
     - the refusals: unreachable or not ready, with no path while Orca is stopped; a
       malformed or another version; an
       answer with no agent permissions or not showing the change; a call refused or with no
       answer; and that it prints no text of Orca's error;
     - that `koryph doctor` stays the check.
   - What changes elsewhere:
     - F17's "koryph refuses nothing above it" becomes "koryph refuses nothing above it but
       setup's step for Orca (F21)"; doctor's warning above the maximum stays;
     - a new line, engine UC1: with `orca.enabled` and `orca.configure` on (engine F11), setup
       also sets Orca's agent permissions (F21);
     - the F10, F11 and AC12 line lists `orca.configure`.
   - New **AC18**, ticked: the rows of step 5; the home folder left as it was, with no file
     created, changed or removed, and `sqlite3` given only a copy of Orca's database; and the
     token absent even when Orca's refusal holds it. New **AC19**,
     open, written `- [ ] AC19: recorded run: …`: on the owner's Orca at a version F21 makes
     its calls on, with
     `orca:settings` failing for the default or `claude`, `codex` or `grok` at full access,
     `koryph setup` prints one line for each change. Orca's settings window shows the new
     values with no saving error and keeps them after Orca restarts. The owner then sets the
     approvals switch as any setup line names, and `koryph doctor`'s `orca:settings` names
     neither the default nor `claude`, `codex` or `grok` at full access, nor the approvals
     switch differing from `orca.supervisor_approves`; a warning for another agent may remain.
   - Out of scope: "Writing Orca's store or files, setting what F21 does not name, a path while
     Orca is stopped, installing or updating Orca, and a koryph command that wraps one command of
     Orca's or git's."
   - With AC19 open, the `**Status:** planned` line stays.

7. **Spec, `specs/engine.md`**:

   - UC1 step 2 adds: with the owner's `orca.enabled` and `orca.configure` on, it then sets
     Orca's agent permissions ([orca](orca.md) F21).
   - Extension 2c becomes "Entry or setup runs again, after one that succeeded, with the same
     settings: nothing changes". Orca's onboarding has the owner turn Orca on in a clone already
     set up and run setup again, which can change permissions.
   - AC1's last clause becomes "and a second run of either, after one that succeeded with the same
     settings, changes nothing".
   - F11 adds, after `orca.supervisor_approves`'s clause: "and `orca.configure`, on by
     default, which lets `koryph setup` set Orca's agent permissions", followed by the link
     `[orca](orca.md)` and `F21` in parentheses, as the clauses before it end.

8. **Decision**, `docs/decisions/0002-orca.md`: the status line ends
   `; amended 2026-12-10: a person running koryph setup sets Orca's agent permissions through its running runtime ([Orca spec](../../specs/orca.md) F21).`
   Its consequence on Orca's settings, "only a person can set them. koryph reads them from
   Orca's own store until Orca's command line prints them.", becomes: "only a person can set
   them, in Orca's window or, for the agent permissions, by running `koryph setup`.
   `koryph doctor` reads them from Orca's own store until Orca's command line prints them;
   setup reads the agent permissions through Orca's running runtime." The consequence "What
   koryph relies on is the short list the spike exercised." gains three sentences: "Setup's
   settings calls (F21) are read in Orca 1.4.291's source and bundle. `settings.getAgentLaunch`
   was sent once, read-only, to Orca 1.4.291; `settings.mutateAgentLaunch` was never sent.
   AC19's recorded run is the first to make the change end to end."
   Nothing else in the record changes.

9. **Docs**:

   - `docs/user/config.md`: the `[orca]` example gains
     `configure = false                 # koryph setup leaves Orca's settings alone; true when absent`.
     "three keys" becomes "four keys", and after the approvals sentence add: `configure`, on
     when absent, takes effect with `enabled` on and lets `koryph setup` move Orca's agent
     permission default and its `claude`, `codex` and `grok` overrides off full access through
     the running Orca ([setup](install.md#setup-owner-once-per-clone)).
   - `docs/user/install.md`, `## Setup (owner, once per clone)`, a paragraph after the hooks
     paragraph. It says setup can run again in a clone already set up, for example after
     turning Orca on: the hooks stay as they are and only Orca's step acts. With
     `orca.enabled` and `orca.configure` on, setup:
     - asks the running Orca for its agent permissions;
     - moves the default and the three overrides from `full-access` to `own`, as Orca's window
       does, one line each;
     - names the value to set in Orca's window for the approvals switch when it differs from
       `orca.supervisor_approves`, since no runtime call sets it;
     - with the runtime unreachable or not ready, refuses: start Orca and run `koryph setup`
       again;
     - on an Orca other than the versions its calls were read on, linked to F21, refuses too:
       set the permissions in Orca's window;
     - writes none of Orca's files.
   - `docs/user/troubleshooting.md`, after the paragraph on what doctor runs under Orca, this
     sentence, with its code spans as written here: With `orca.enabled` and `orca.configure`
     on and Orca running at a version its calls were read on, `koryph setup` moves the
     full-access permissions `orca:settings` fails on to `own` when Orca accepts the change; if
     setup refuses, and for the approvals switch, set them in Orca's window. Its links:
     `([Orca spec](../../specs/orca.md) F21)` after "read on", and
     `([setup](install.md#setup-owner-once-per-clone))` after "accepts the change".
   - `docs/dev/security.md`, `## Vault`, a bullet: Orca's runtime token is Orca's, not the
     project's: `koryph setup` reads it from Orca's runtime file, sends it only to that
     runtime's socket and never prints or stores it ([Orca spec](../../specs/orca.md) F21).
   - `docs/user/orca.md`, `## Set up your machine`: after step 2, which sets the `[orca]` keys,
     a step "With Orca running, run `koryph setup` in a clone", linked to
     [setup](install.md#setup-owner-once-per-clone) for what it changes in Orca, and marked
     `**Status:** planned` until AC19's recorded run, as the page marks each step no recorded
     run exercised. Step 3 becomes 4 and reads: "In each clone, run `koryph doctor`: no line is
     `FAIL`; `orca:settings` may warn as
     [F15](../../specs/orca.md#install-check-and-enable) says, for another agent at full access."
     It restates no rule of setup's.

## Why koryph, not Orca

Orca has the call but not the rule. It cannot know which agents koryph's roles run or what
`koryph doctor` requires, and no `orca` command makes the change. koryph already knows both, and
setup is already the owner's one-time step for a clone.

## Expected size

157 added product lines: 145 measured, and 12 estimated for the review's fixes the trial
predates (readiness before the version 2, the version's syntax check 1, closing the connection
1, and 8 for reading the runtime once, before `orca status`: the read moves from `orcaCall`
into `configureOrca` with its comment and a refusal after the version gate, and its type gains
a name and a comment). The change was written in a throwaway clone of `2e20c75`,
formatted by `koryph fmt`, passed `make lint` and `make site-build`, and passed the whole
`internal/engine` package. No Go file changed between `2e20c75` and `2674a26`. The per-file
counts:

- `orca.go` +142 −3:
  - imports 3;
  - the `orcaDocument` split 7 (+7 −3);
  - `configureOrca` 68: comment 3, the guard 3, `orca status` and its refusal 11, the version
    gate 8, the folder 1, the `launch` type 8, `permission` 6, the read and the projection
    refusal 5, the loop with the change's check 16, the approvals line 6, the brace;
  - `orcaRefused` 4;
  - `orcaCall` 55: comment 3, the runtime file 9, the endpoint and dial 10, the refusal 4, the
    request 8, the answer's type 7, the write and decode 4, the three refusals 8,
    braces;
  - blanks between functions.
- `roles.go` +2 −1.
- `approve.go` +1 −1.

Tests come to about 220 lines. Specs and docs come to about 100. Neither counts.

That is past the ~80 asked for, because the client is most of it. Orca has no command for
this, so koryph needs its own socket client. That client reads the runtime file, writes one
request line, and checks the answer the way Orca's own CLI does: request id, runtime id, Orca's
error, and no answer at all. Setup then gates on Orca's version (about 19 lines with `orca status`), refuses a read with no permissions and checks each change's answer (about 12).
Dropping the keepalive loop saved about 6. Dropping the id and runtime-id checks would save
about 4 more; they are the checks Orca's own CLI makes, so they stay unless the owner says
otherwise.

Comparable work: [0095](../plans/0095-orca-doctor.md) (`size: 220`) landed `orca:settings` at
70 lines for reading a copy of the store and judging it, and this client is about the same
size.

The rejected offline writer was estimated at 296 lines. Its draft is in
`research_notes/drafts/plan-0126-offline-writer-rejected.md`.

## Risks

- **Internal API.** `settings.mutateAgentLaunch` is no public contract. Another Orca version
  can rename it or change its params or meaning.
  - setup makes the calls only from F17's minimum to its maximum, or on the minimum alone while
    no maximum is stated. An Orca update past them stops setup's step until a recorded run
    states a maximum; the owner sets the permissions in Orca's window meanwhile.
  - Within that range a renamed call fails closed: Orca's refusal stops setup, which names
    `koryph doctor`. Each change's answer must show `own`, and `koryph doctor` and AC19 check
    the result.
- **The token.** Anything running as the same user can read `orca-runtime.json` and change agent
  permissions. koryph uses the token only on
  Orca's socket and prints it nowhere, nor any text of Orca's error, which the test checks with
  a refusal that echoes the token.
- **Refused after a change.** If the second of four calls is refused, the first change stands.
  It was saved and printed. Running setup again changes only what is still `full-access`.
- **An interrupted call may have applied.** A call cut off after its request was written, by
  a closed connection or the owner's interrupt, may still have been saved. The refusal therefore
  says to run `koryph doctor`, not to repeat the call.
- **Orca stopped.** setup refuses, from `orca status` or the runtime file. The owner starts Orca and runs it again. There is no
  offline path, by the owner's decision.
- **A bad `tiers.toml` now stops setup.** setup now reads the user's settings, so a file that
  does not parse, or has an unknown key, refuses after the hooks are installed. Doctor already
  fails there.
- **Linux.** The data folder is the macOS one that doctor uses. Orca on Linux is not run yet
  (F19).
- **The approvals read.** It uses doctor's database copy, so it needs `sqlite3` (the dev shell)
  and can end with doctor's "changed during the read" finding while Orca saves. Running setup
  again settles it.
- **`ORCA_USER_DATA_PATH`.** Orca's override of its data folder is not read, as doctor does not
  read it.
- **Drafted against `main` at `2674a26`**, after plan 0123 merged. Steps 6 and 9 quote that
  text: 0123 changed none of this plan's lines in `specs/orca.md` or `docs/user/config.md`,
  ticked no criterion, so the new ones are AC18 and AC19, and kept the Status line.
- **AC19 stays open.** It needs the owner's own run, because setting Orca's settings is not an
  agent's step.
