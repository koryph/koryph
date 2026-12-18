<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Hosting in a plain terminal

Read this page when your session runs in neither Orca nor Rex.

| Action    | How                                                                                                                                                                                                                                                                                                                                      |
| --------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Start     | Print the line for the owner to run in a new terminal. A designer or a planner: `nix develop --command koryph role <role>`. A supervisor: `nix develop --command koryph role supervisor <slug>`, which hands it plan `<slug>` as its task. Nothing lists sessions, so first ask the owner whether a supervisor for the plan already runs |
| Hand over | A supervisor: the plan its start names is the task. A designer or a planner: the owner types the request                                                                                                                                                                                                                                 |
| Steer     | The owner types into the session                                                                                                                                                                                                                                                                                                         |
| Wake      | Nothing wakes you; the owner tells you a session ended, and you re-read git                                                                                                                                                                                                                                                              |
| Observe   | `git log`, `git branch`, and `koryph job` alone, which lists every recorded job with `running`, `exit N` or `not finished`                                                                                                                                                                                                               |
| Wait      | Nothing waits for an exit; the owner says when a session or job ended. After a session, re-read git; after a job, read its existing record under Observe. Never run `koryph job` again with the same name to learn a result: once the job has ended, that replaces its record                                                            |
| Address   | None; the owner is the only channel                                                                                                                                                                                                                                                                                                      |
