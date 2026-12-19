---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - .claude/settings.json
verify:
  - test "$(jq '.permissions.allow | length' .claude/settings.json)" -eq 35
  - test "$(jq '.permissions.allow | unique | length' .claude/settings.json)" -eq 35
  - test "$(git show main:.claude/settings.json | jq -S 'del(.permissions.allow)')" = "$(jq -S 'del(.permissions.allow)' .claude/settings.json)"
  - nix develop --command make lint
  - nix develop --command koryph doctor
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0199: fewer prompts for commands that only read

Claude Code asks before commands this project's agents run many times a day and that only read. The
owner asked on 2026-12-19 for the frequent ones to be allowed. The file is koryph's own; the harness
baseline that projects get ([engine](../specs/engine.md) F12, F15) does not change.

## Step

Append these entries to `permissions.allow` in `.claude/settings.json`, in this order, after the 17
there. Remove nothing, and change no `deny`, no `ask` and no other setting.

```text
Bash(koryph doctor)
Bash(koryph status)
Bash(nix develop --command make lint)
Bash(orca terminal wait *)
Bash(rex --autostart=false whoami --json)
Bash(nix develop --command koryph doctor)
Bash(orca terminal read *)
Bash(orca terminal list *)
Bash(shasum *)
Bash(orca --version)
Bash(koryph brief *)
Bash(orca status *)
Bash(nix develop --command koryph brief *)
Bash(bd list)
Bash(bd ready)
Bash(orca orchestration worker-read *)
Bash(koryph review *)
Bash(orca orchestration worker-list *)
```

Each was among the commands the owner's 50 most recent sessions ran most, and its help says that it
prints, lists, reads or waits. Left out: what changes something (`orca orchestration check` marks mail
as read, `koryph fmt` writes), and what can run any command (`nix develop *`, `koryph job`). The two `bd`
entries allow no option, since `bd ready --claim` takes an issue and `--mem-profile` writes a file.

## Expected size

No product line; `1` is the least the form allows.

## Risks

- **Reading is not nothing.** The two Orca `read` entries show an agent the text of the owner's other
  Orca terminals without a prompt. The owner was told before agreeing.
- **The `nix develop` entries run the checkout's own flake**, as `make lint`, allowed before, runs its
  own `Makefile`.
- **No full suite.** No code changes.
