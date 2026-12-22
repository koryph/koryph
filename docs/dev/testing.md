<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Testing

## Targets

| Target             | Runs                                                                                     |
| ------------------ | ---------------------------------------------------------------------------------------- |
| `make test`        | `go test -timeout 30m ./...`: the engine's tests                                         |
| `make image-check` | on a Linux host: builds what `koryph.lib.image` makes and refuses, twice                 |
| `make run-check`   | on a Linux host with rootless Podman: runs `koryph.lib.testRun`, three browsers included |
| `make lint`        | `koryph lint`, `go vet ./...` included                                                   |
| `make package`     | `nix build .#koryph`: the package a project takes                                        |
| `make site-build`  | `npm ci` and the site's build into `site/dist`, links between pages checked              |
| `make site`        | `make site-build`, then serves the site on `localhost:4321`                              |

This repository's tools are `[[tool]]` entries in `koryph.toml`: `make fmt` formats Go with
`golines` over `gofmt` at 120 characters, a tab counting as one, and `make lint` checks that format
and runs `go vet ./...`. A line the formatter breaks is not broken by hand. A line it leaves over
120, such as a long string or comment, is split by hand.

The engine test setup builds one shared `koryph` binary for the tests that exercise hooks and
commands in throwaway repositories, with throwaway SSH keys, a local bare origin, fixed commit dates
and isolated git and koryph settings. The version tests build their own binaries.
In the dev shell `go` takes the tests' Go modules from the `koryph` package's module copy in the
Nix store (`GOPROXY` in `flake.nix`), not from the network. A host's own Go settings that send
module requests elsewhere, such as `GONOPROXY`, are not overridden.

A plan's `verify:` can also run them on a Linux host:
`make remote T=test PLATFORM=x86_64-linux` ([compute hosts](../../assets/docs/compute.md)).

The rules every project follows: [testing rules](../../assets/docs/testing.md).
