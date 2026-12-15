<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Decisions

One record per decision: context, decision, consequences, when to revisit. Read a record when
a change would contradict it.

| Record                                             | Decision                                                                                                                                                                                                                                                                                   | Status                     |
| -------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------- |
| [0001-reboot.md](0001-reboot.md)                   | Restart koryph as a thin layer; the inherited workflow; what went wrong before. Read before proposing any tool, gate, check or orchestration feature                                                                                                                                       | accepted                   |
| [0002-orca.md](0002-orca.md)                       | Build on Orca for display and signals; koryph owns the worktree, the dev shell, the role's command and every result. Read before changing how jobs are started, watched or settled.                                                                                                        |                            |
| [0003-project-assets.md](0003-project-assets.md)   | koryph is a scaffolding tool with a Go CLI: installed read-only assets, overrides in `koryph.toml`, upgrade notes, doctor, self-hosting. Read before changing how projects receive the workflow                                                                                            | superseded in part by 0004 |
| [0004-engine.md](0004-engine.md)                   | koryph is a Go engine that projects consume as a Nix flake input: no copied files, one binary, a fixed size target. Read before changing what a project receives or how                                                                                                                    | accepted                   |
| [0005-skills.md](0005-skills.md)                   | A project's skills live in one committed directory, come only from listed sources or the project's own hand, and a person reads each fetched skill before any harness loads it and each hand-written one before its merge. Read before changing how skills are placed, fetched or approved | accepted                   |
| [0007-cockpit-hosts.md](0007-cockpit-hosts.md)     | The cockpit is host-neutral: the steward's page describes actions, a short page per host names the commands; no host is required. Read before changing how the steward or a supervisor starts, steers or is woken.                                                                         | accepted                   |
| [0008-language-guides.md](0008-language-guides.md) | koryph ships language guides as instruction pages, loaded for a plan's files unless the project turns one off, within a budget, and no skill. Read before changing how guides are written, matched or composed                                                                             | accepted                   |
