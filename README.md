<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# koryph

koryph lets one person run several AI coding harnesses (Claude Code, Codex, Grok Build) across
several projects at once, on their own subscriptions and their own machines.

**Status:** built on `main` is the engine: one `koryph` binary with its guards, workflow steps and
a [compute runner](assets/docs/compute.md). [Installation](docs/user/install.md) describes how a
project takes the engine. `v0.1.0` is its first release; [plans/](plans/) show what comes next.

Running jobs under the [Orca](https://github.com/stablyai/orca) orchestrator, which shows each
session and signals the supervisor when a job's terminal exits: **Status:** planned
([decision](docs/decisions/0002-orca.md), [spec](specs/orca.md)).

## Quick start

```sh
nix develop   # the pinned toolchain and koryph built from this tree
make help     # list targets
koryph
```

## Documentation

- [docs/](docs/README.md): developer and user documentation
- [AGENTS.md](AGENTS.md): rules for AI agents working in this repository
- `specs/` and `plans/`: what is being built and how ([specs](assets/docs/specs.md),
  [plans](assets/docs/plans.md))

## License

Apache-2.0. See [LICENSE](LICENSE).
