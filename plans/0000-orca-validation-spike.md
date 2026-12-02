---
status: draft
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0000: Orca validation spike

koryph is to become a thin layer over [Orca](https://github.com/stablyai/orca): an Orca plugin,
agent skills, a compute runner for SSH jobs, and per-project configuration kept outside project
repositories. Before any of it is built, this spike proves on the owner's laptop that Orca can
carry the requirements. Nothing in any project repository changes. If a must-pass check fails
and configuration cannot fix it, koryph does not build on Orca.

Standing decisions (agents only on the owner's machines; the plugin is TypeScript in its own
repository): decisions [0001](../docs/decisions/0001-reboot.md) and
[0003](../docs/decisions/0003-project-assets.md), and plan 0002.

## Setup (owner)

1. Install the Orca desktop app from its GitHub release (verify the download), not a nightly.
2. Settings: agent permissions default `own` (no bypass flag); telemetry off
   (`ORCA_TELEMETRY_DISABLED=1` or the toggle); no Orca sign-in, no relay; status hooks on (the
   owner accepts Orca's writes to personal config).
3. Accounts: `orca account add` for two or more accounts of one harness (Claude) and the
   Codex account; the Grok login as it is today.
4. Projects: a pilot project that already uses the shared workflow, and a throwaway repository `koryph/orca-spike` (local only) with a trivial
   `make test`.

## The spike plugin (written during the spike, in `spike/plugin/`, never in a project)

A development plugin loaded with `orca plugin dev watch .`, about a hundred lines:

- `agent.launch.before` (`"onError": "deny"`): refuse a command carrying a bypass flag; set
  `CLAUDE_CONFIG_DIR` / `CODEX_HOME` to the account folder pinned to the workspace's project, read
  from `~/.config/koryph/projects.json` (outside every repository).
- `workspace.create.before` (`"onError": "deny"`): refuse a branch not named `plan/<slug>`.
- No panel yet: first record what Orca's own worktree, status and usage views already show per
  project and account; a panel is added later only for what they lack.
- Record whether Orca shows a plan branch's change against `main` (`main...plan/<slug>`) in its
  own diff view. If it does, koryph's editor and Rex review views (plan 0018) are candidates
  for removal.

## Checks

| #   | Check                                                                                                                                                              | How                                                                                               | Must pass |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------- | --------- |
| 1   | Two projects run agents concurrently                                                                                                                               | one Claude agent in each project at once                                                          | yes       |
| 2   | Each project's agent uses its pinned Claude account                                                                                                                | `/status` in each session shows the expected account                                              | yes       |
| 3   | Usage meters and pause-and-resume follow the pinned account, not the globally active one                                                                           | usage panel after a turn in each project                                                          | finding   |
| 4   | Pinning holds for Codex                                                                                                                                            | same as 2 with two Codex homes, if a second Codex login exists                                    | finding   |
| 5   | Grok: one account works; note whether several are possible                                                                                                         | `grok` session in a worktree                                                                      | finding   |
| 6   | No bypass flag on any agent                                                                                                                                        | `ps -o args` on each agent process                                                                | yes       |
| 7   | The launch guard fails closed                                                                                                                                      | make the hook throw: the launch is refused                                                        | yes       |
| 8   | Branch `plan/<slug>` exactly; a wrong name is refused                                                                                                              | create two workspaces                                                                             | yes       |
| 9   | The pilot project's hooks run in an Orca worktree; trailers added                                                                                                  | commit in the worktree                                                                            | yes       |
| 10  | Codex commits from its worktree under its sandbox                                                                                                                  | Codex task with a commit                                                                          | yes       |
| 11  | Grok applies the pilot project's `.claude/settings.json` in a worktree                                                                                             | the denied-read test                                                                              | yes       |
| 12  | The pilot project needs no `orca.yaml`: the plugin rewrites each launch to `direnv exec <worktree> <command>`, so agents get the dev shell's tools and `BEADS_DIR` | in an agent: `which bd`, `echo $BEADS_DIR`; afterwards `git status` in the pilot project is clean | yes       |
| 15  | Registration is scriptable                                                                                                                                         | `orca repo add --path … --json`, `orca repo set-base-ref`, `orca repo list --json`                | yes       |
| 13  | A local fast-forward merge of an Orca branch works                                                                                                                 | `make merge` on the spike branch                                                                  | yes       |
| 14  | Writes to personal config are what the code review found, nothing more                                                                                             | diff `~/.claude`, `~/.claude.json`, `~/.codex`, `~/.grok` before and after                        | finding   |

## Result

The outcome becomes koryph decision 0002 (Orca as the base, or not) and shapes plan 0002 (the
Orca layer). The spike plugin is the seed of koryph's plugin if the spike passes. The spike does
not wait for plan 0001 (the repository scaffold), and the scaffold does not wait for the spike.
