<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Documentation

Load only the index for the area you work in, then only the pages it points to
([how context is organised](dev/context.md)).

| Index                                      | For                                     |
| ------------------------------------------ | --------------------------------------- |
| [dev/README.md](dev/README.md)             | building koryph: process, design, tools |
| [user/README.md](user/README.md)           | using koryph                            |
| [decisions/README.md](decisions/README.md) | why things are the way they are         |

Rules for every page:

- One page owns each fact; others link to it.
- Something not built yet is marked `**Status:** planned`.
- A Mermaid diagram beats a paragraph for flows, states and dependencies.
- Write tersely: no history, no hedging, nothing the reader already knows. No size limit, but
  every line costs context. Never cite tracker issue ids.
- Every page is listed in its directory's `README.md` (`make lint-docs` checks).
