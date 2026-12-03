<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# koryph

koryph lets one person run several AI coding harnesses (Claude Code, Codex, Grok Build) across
several projects at once, on their own subscriptions and their own machines. It is a thin layer
over the [Orca](https://github.com/stablyai/orca) orchestrator.

**Status:** shipped are the `koryph` CLI, which installs and checks a project's workflow files
([install](docs/user/install.md)), and a compute runner for build and test jobs on the user's SSH
hosts, which never run agents. Nothing is built on Orca until its validation spike passes
([plan 0000](plans/0000-orca-validation-spike.md)); [plans/](plans/) show what comes next.

## Quick start

```sh
nix develop -c make setup   # once: git hooks, signature display, direnv allow
cd .                        # direnv loads the pinned toolchain from now on
make help                   # list targets
```

## Documentation

- [docs/](docs/README.md): developer and user documentation
- [AGENTS.md](AGENTS.md): rules for AI agents working in this repository
- `specs/` and `plans/`: what is being built and how ([specs](assets/docs/specs.md),
  [plans](assets/docs/plans.md))

## License

Apache-2.0. See [LICENSE](LICENSE).
