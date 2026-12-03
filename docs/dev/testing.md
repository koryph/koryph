<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Testing

## Targets

| Target               | Runs                                                                    |
| -------------------- | ----------------------------------------------------------------------- |
| `make test`          | everything below                                                        |
| `make test-unit`     | the Go unit tests                                                       |
| `make test-workflow` | the shared workflow's guard rails, end to end in a throwaway repository |

`make test-workflow` runs every hook and the workflow `make` targets (approve, merge, push,
lint-docs) in a throwaway `git init` repository with a throwaway SSH key and a local fake origin.
A CLI built from the working tree installs this tree's `assets/` into its `.koryph/`, never
koryph's own installed release, so a test can fail before its fix exists. It runs with `PATH`
reduced to the dev shell's own entries (under
`/nix/store`), so a script that reaches for a host tool fails on every host.

Every koryph plan's `verify:` runs its tests on the owner's Mac (`make test`) and on a Linux host
(`make remote T=test PLATFORM=x86_64-linux`, see [compute hosts](../../assets/docs/compute.md)).

The rules every project follows: [testing rules](../../assets/docs/testing.md).
