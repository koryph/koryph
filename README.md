<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# koryph

koryph lets one person run several AI coding harnesses (Claude Code, Codex, Grok Build) across
several projects at once, on their own subscriptions and their own machines. It is a thin layer
over the [Orca](https://github.com/stablyai/orca) orchestrator.

**Status:** built on `main` is the engine: one `koryph` binary that a project takes as a flake
input, with its guards, workflow steps and a compute runner for build and test jobs on the
user's SSH hosts, which never run agents ([install](docs/user/install.md)). No release of it
exists yet. Nothing is built on Orca until its validation spike passes
([plan 0000](plans/0000-orca-validation-spike.md)); [plans/](plans/) show what comes next.

## Quick start

```sh
nix develop   # the pinned toolchain and koryph built from this tree
make help     # list targets
koryph        # list the engine's commands
```

## Documentation

- [docs/](docs/README.md): developer and user documentation
- [AGENTS.md](AGENTS.md): rules for AI agents working in this repository
- `specs/` and `plans/`: what is being built and how ([specs](assets/docs/specs.md),
  [plans](assets/docs/plans.md))

## License

Apache-2.0. See [LICENSE](LICENSE).
