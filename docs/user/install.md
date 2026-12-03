<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Install the CLI and a project

The `koryph` CLI carries the workflow files of its own version and installs them, read-only,
into a project's `.koryph/`. The project never needs the CLI to build, test or commit.

## Install the CLI

Build it from a signed release tag: one binary, static on Linux.

```sh
git clone https://github.com/koryph/koryph && cd koryph
git -c gpg.ssh.allowedSignersFile=trust/approvers tag -v v0.1.0   # trust that key independently
git switch --detach v0.1.0
nix build .#koryph           # ./result/bin/koryph
```

`koryph version` prints the version, the commit and the minimum Orca version.

## Install into a project

```sh
koryph init [DIR] --dry-run   # list what would be written; writes nothing
koryph init [DIR]
```

`init` writes only `.koryph/` and prints the steps the project does itself. On a project that
already has `.koryph/` it writes nothing and names `koryph check`.

## Check a project

```sh
koryph check [DIR]
```

It fails on an installed file that is edited, missing or extra, and, at the lock's version, on
any file that differs from the CLI's copy. Installed files change only through a koryph release.

## Update a project

```sh
koryph update [DIR] --dry-run   # list what would change; writes nothing
koryph update [DIR]
```

`update` adds, replaces and removes installed files to match the CLI, rewrites the lock and
`SHA256SUMS`, and never commits: review the result and merge it through a plan. At the lock's
version it does nothing. It refuses, writing nothing, on uncommitted changes, an installed file
that differs from `SHA256SUMS`, a CLI older than the lock, or a version outside the pin.

```mermaid
flowchart TD
  A[koryph update] --> B{same version?}
  B -- yes --> Z[nothing to do]
  B -- no --> C{clean tree, no drift,<br/>CLI not older, within pin?}
  C -- no --> R[refuse, write nothing]
  C -- yes --> D[add, replace, remove files<br/>rewrite lock and SHA256SUMS]
  D --> E[review, then merge through a plan]
```

### Pin

`pin` in `koryph.toml` on `main` limits `update` to an exact version or a release line:

```toml
[koryph]
pin = "0.2"   # accepts 0.2.0, 0.2.1, ...; "0.2.0" accepts only that version
```

Only the copy on `main` counts. Changing the pin takes a plan.

### New-release notice

At most once a day a `koryph` command runs `git ls-remote --tags` against
`https://github.com/koryph/koryph`, saves the highest `vMAJOR.MINOR.PATCH` under
`~/.cache/koryph/` (or `$XDG_CACHE_HOME/koryph/`), and prints one line when it is newer than the
CLI. It is silent when the lookup fails. `make doctor` and the dev shell only read the saved
answer, and say so when the pin holds the project back. `KORYPH_NO_UPDATE_CHECK=1` turns the
lookup off.

## Repair a project

```sh
make repair
```

`make repair` needs no CLI. It restores an edited or deleted installed file from `HEAD` when that
copy matches `SHA256SUMS`, removes stray files under `.koryph/`, and touches nothing else. It
shows the diff it discards and asks; without a terminal it takes the `CONFIRM=<token>` it prints.
A file whose committed copy is also wrong is referred to `koryph update`.

## Release (owner)

Set `VERSION`, merge, then sign and push the tag by hand:

```sh
git -c gpg.format=ssh tag -s v0.1.0 -m "koryph 0.1.0"
git push origin v0.1.0
```
