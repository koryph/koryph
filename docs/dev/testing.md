<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Testing

## Targets

| Target         | Runs                                              |
| -------------- | ------------------------------------------------- |
| `make test`    | `go test ./...`: the engine's tests               |
| `make lint`    | `koryph lint`, then `go vet ./...`                |
| `make package` | `nix build .#koryph`: the package a project takes |

The tests build `koryph` from the tree once and run its hooks and commands in throwaway
repositories, with throwaway SSH keys, a local bare origin, fixed commit dates and git and
koryph settings isolated from the host's.

A plan's `verify:` can also run them on a Linux host:
`make remote T=test PLATFORM=x86_64-linux` ([compute hosts](../../assets/docs/compute.md)).

The rules every project follows: [testing rules](../../assets/docs/testing.md).
