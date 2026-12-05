---
issue: none
spec: specs/releases.md
status: approved
size: 90
files:
  - internal/engine/*
  - assets/koryph.mk
  - docs/user/install.md
  - specs/engine.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0085: `koryph upgrade`

A contributor moves a project to a koryph release in one step
([spec](../specs/releases.md), UC5, F7, F8, AC12 to AC14).

## Steps

```mermaid
flowchart TD
  U[koryph upgrade, version optional] --> B{on a plan branch,<br/>flake.nix and flake.lock unchanged?}
  B -- no --> R[refused, nothing changes]
  B -- yes --> T[release tags of koryph's repository,<br/>as koryph outdated reads them]
  T --> F{flake.nix names koryph<br/>at one release tag?}
  F -- no --> R
  F -- that release already --> S[says so, nothing changes]
  F -- yes --> W[rewrite the tag in flake.nix,<br/>nix flake lock]
  W --> C[commit the two files alone,<br/>through the hooks]
  W -- fails --> P[both files put back]
  C -- refused --> P
```

1. **The release tags** are read once for both commands: `koryph outdated`'s reading of
   koryph's repository becomes a function `koryph upgrade` shares.
2. **`koryph upgrade [version]`**, in the order of the diagram:
   - refused on the main branch, and when `flake.nix` or `flake.lock` has an uncommitted
     change;
   - the release is the newest one, or the one named, which must be a release of the
     repository; an older one is allowed;
   - the flake input is the one quoted string in `flake.nix` that names koryph's repository
     (its owner and name, from the address linked into the binary) and ends in a release
     tag `v<MAJOR.MINOR.PATCH>`. None or more than one: refused, saying what to write;
   - at that release already: it says so and changes nothing;
   - it rewrites the tag in that string and runs `nix flake lock`, which locks again only
     the input whose reference changed;
   - it commits `flake.nix` and `flake.lock`, and nothing else staged or not, through the
     project's hooks, with the subject `build(deps): koryph v<old> to v<new>`;
   - whatever stops it after `flake.nix` is written puts both files back as they were.
3. **The usage listing** names the command and **`assets/koryph.mk`** gains its target, with
   the version as `V=`.
4. **`docs/user/install.md`**'s Update section says a plan runs `koryph upgrade`, and its
   table of targets gains the row. **`specs/engine.md`**: UC2's first step is done by
   `koryph upgrade`; F9 and AC7 name the command, which also runs `nix`, among those that
   reach another machine.
5. **Tests**, with a project whose flake takes a local repository's tag as a non-flake
   input, so `nix` reaches no network:
   - on a plan branch the newest release is taken: the string in `flake.nix` names it, the
     lock's entry for that input moved and no other entry did, and one commit holds the two
     files alone, with the subject, while another staged file stays staged;
   - a named version is taken, an older one too; a version with no release is refused;
   - at the release already taken it says so and makes no commit;
   - refused on the main branch, with an uncommitted change to either file, with the
     repository unreachable, and with no or two matching strings in `flake.nix`;
   - a commit the scope guard refuses, and a lock that cannot be updated, leave both files
     as they were.

## Expected size

About 90 lines of product code: the command and its refusals (70), the shared reading of
the tags (10), the listing and the target (5), the rest in the two commands' wiring.

## Risks

- **The tests run `nix`**, which the dev shell has on both verify hosts; they give it the
  flags that enable flakes, as the command itself does, and no test reaches the network.
- **`nix` is taken from `PATH`**, not linked into the binary: a project that takes koryph
  as a flake has it.
- **This repository runs the pinned release**, so the command is not on `PATH` here until
  the next release; the first move of this repository's own pin runs the new release's
  package.
