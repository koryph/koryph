---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - .claude/settings.json
verify:
  - test "$(jq '.permissions.allow | length' .claude/settings.json)" -eq 30
  - test "$(jq -r '.permissions.allow[]' .claude/settings.json)" = "$(git show 8315b3b:.claude/settings.json | jq -r '.permissions.allow[]'; sed -n '/^```text$/,/^```$/p' plans/0199-read-only-allowlist.md | grep '^Bash')"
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
Bash(orca terminal wait *)
Bash(rex --autostart=false whoami --json)
Bash(orca terminal read *)
Bash(orca terminal list *)
Bash(orca --version)
Bash(koryph brief *)
Bash(orca status *)
Bash(bd list)
Bash(bd ready)
Bash(orca orchestration worker-read *)
Bash(orca orchestration worker-list *)
```

Each was among the commands the owner's 50 most recent sessions ran most, and its help says that it
prints, lists, reads or waits. `koryph doctor` and `koryph status` also write a temporary file of their
own and remove it. Left out:

- what changes something: `orca orchestration check` marks mail as read, `koryph fmt` writes, and each
  `nix develop` writes `.koryph/` again on entry;
- what can run any command: `nix develop *`, `koryph job`;
- what could read a file the `deny` rules keep from an agent: `koryph review` prints any note it is
  given, `shasum --check` opens the files a list names;
- options of `bd`: `bd ready --claim` takes an issue, and `--mem-profile` writes a file.

## Expected size

No product line; `1` is the least the form allows.

## Risks

- **Reading is not nothing.** The two Orca `read` entries show an agent the text of the owner's other
  Orca terminals without a prompt. The owner was told before agreeing.
- **No full suite.** No code changes.
