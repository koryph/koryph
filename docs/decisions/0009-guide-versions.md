<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0009: Guide versions: a page per major, chosen for each file by the nearest declaring file

**Date:** 2026-12-17 · **Status:** accepted (owner, 2026-12-16 to 2026-12-18). Behaviour is in the
[language guides spec](../../specs/language-guides.md).

## Context

A guide holds one language's idioms, but some change from one major version to the next, as
Svelte's did from 4 to 5. Projects sit on different majors, and so can the parts of one repository.
A page written for one major misleads an agent working in a part on another.

## Decided by the owner

| Choice                                                                                                                                                                      | Instead of                                                               | Why                                                                                                                             |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------- |
| A guide keeps what holds for every version; a version page beside it holds only what differs for its majors                                                                 | one guide per version; a pattern per version                             | What every version shares is written once, and a start holds only the majors its files use.                                     |
| Each of a plan's files takes its majors from the nearest file up the tree that holds a field the guide's `versions:` names, as the main branch holds it                     | one version per project; a plan naming its version                       | The parts of one repository can be on different majors; the file the project already keeps says which, and no plan restates it. |
| A major no page lists gets the nearest older page, or none, and `koryph doctor` warns of each gap                                                                           | refusing to start; the newest page                                       | The work goes on with the closest guidance, and the gap is visible where the owner checks the installation.                     |
| A field's value declares the major of each of its `\|\|` alternatives, each a version of one major; a range that can span majors, such as `>=4`, is unreadable (2026-12-18) | npm's whole range grammar (2026-12-17); the first major of a wider range | The grammar took about 240 lines to choose among four pages, and the first major alone could load a wrong page without a word.  |
| A declaring file with a field koryph cannot read, or that does not parse, stops the search: no page of that source, and doctor names the field or the file (2026-12-17)     | going on up the tree                                                     | A file further up describes another part; reading past the nearest file would load the wrong major without a word.              |
| A guide's version pages follow it by source, in its `versions:` order, then by major (2026-12-17)                                                                           | by major alone                                                           | Majors of different sources do not compare; a source's pages stay together.                                                     |

Rejected as well: reading a lock file or a toolchain file such as `rust-toolchain.toml` or
`.nvmrc`, which state what is installed rather than what the project declares.

## Consequences

- A version is added by adding its page; no code or list names a guide, a version page or a
  declaring file.
- A plan that moves a part to a new major starts with the old major's page, as the main branch
  still declares it.
- The planner's index lists each guide's majors; no version page is composed into its start.

## Revisit when

A guide needs a source in another format than JSON or TOML, such as `go.mod`'s `go` line.
