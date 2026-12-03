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

## Release (owner)

Set `VERSION`, merge, then sign and push the tag by hand:

```sh
git -c gpg.format=ssh tag -s v0.1.0 -m "koryph 0.1.0"
git push origin v0.1.0
```
