<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# koryph

koryph lets one person run several AI coding harnesses (Claude Code, Codex, Grok Build) across
several projects at once, on their own subscriptions and their own machines.

**Status:** built on `main` is the engine: one `koryph` binary with its guards, workflow steps and
a [compute runner](assets/docs/compute.md). [Installation](docs/user/install.md) describes how a
project takes the engine. [plans/](plans/) show what comes next.

Orca and Rex are optional cockpit hosts that show each session
([decision](docs/decisions/0007-cockpit-hosts.md)); a supervisor under Orca: [user guide](docs/user/orca.md).

## Quick start

```sh
nix develop   # the pinned toolchain and koryph's last release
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
