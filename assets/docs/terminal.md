<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Hosting in a plain terminal

Read this page when your session runs in neither Orca nor Rex.

| Action    | How                                                                                                                                                                                                                                                                           |
| --------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Start     | Print `nix develop --command koryph role <role>` for the owner to run in a new terminal, for an interactive role; `nix develop --command koryph role <role> <slug>` hands the session plan `<slug>` as its task                                                               |
| Hand over | The plan a supplied slug names is the task; without one, the owner types it                                                                                                                                                                                                   |
| Steer     | The owner types into the session                                                                                                                                                                                                                                              |
| Wake      | Nothing wakes you; the owner tells you a session ended, and you re-read git                                                                                                                                                                                                   |
| Observe   | `git log`, `git branch`, and `koryph job` alone, which lists every recorded job with `running`, `exit N` or `not finished`                                                                                                                                                    |
| Wait      | Nothing waits for an exit; the owner says when a session or job ended. After a session, re-read git; after a job, read its existing record under Observe. Never run `koryph job` again with the same name to learn a result: once the job has ended, that replaces its record |
| Address   | None; the owner is the only channel                                                                                                                                                                                                                                           |
