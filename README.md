<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# koryph

koryph lets one person run several AI coding harnesses (Claude Code, Codex, Grok Build) across
several projects at once, on their own subscriptions and their own machines. It is a thin layer
over the [Orca](https://github.com/stablyai/orca) orchestrator:

- **an Orca plugin**: policy guards, account pinning per project, panels for harness usage and
  compute;
- **a project configurator**: registers projects with Orca and connects them to their tracker,
  accounts and compute hosts, keeping all of it outside the project's repository;
- **a compute runner**: build and test jobs on the user's SSH hosts, which never run agents.

**Status:** the `koryph` CLI installs and checks a project's workflow files ([install](docs/user/install.md)); the rest is the development scaffold. The plans in [plans/](plans/) show what comes
next; nothing is built on Orca until its validation spike passes.

## Quick start

```sh
nix develop -c make setup   # once: git hooks, signature display, direnv allow
cd .                        # direnv loads the pinned toolchain from now on
make help                   # list targets
```

## Documentation

- [docs/](docs/README.md): developer and user documentation
- [AGENTS.md](AGENTS.md): rules for AI agents working in this repository
- [specs/](specs/README.md) and [plans/](plans/README.md): what is being built and how

## License

Apache-2.0. See [LICENSE](LICENSE).
