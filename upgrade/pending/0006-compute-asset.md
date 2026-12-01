<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Compute runner as an installed asset

1. A project with its own compute runner (a `scripts/remote.sh` and `remote`, `hosts` and
   `host` targets in its `Makefile`) deletes them and adds `compute` to `groups` in
   `koryph.toml`. Check: `make help` lists `remote` once.
2. The owner moves the host pool to `~/.config/koryph/hosts` (or sets `KORYPH_HOSTS`). The
   format is unchanged. Check: `make hosts` prints the pool.
