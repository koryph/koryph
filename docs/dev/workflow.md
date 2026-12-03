<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Development workflow in koryph

The loop, the guard rails and the rules for adding a check:
[workflow](../../assets/docs/workflow.md). Review: [review](../../assets/docs/review.md).

`assets/` holds the shared workflow exactly as a project installs it in `.koryph/`; the installed
layout and how a project overrides it are in the
[project assets spec](../../specs/project-assets.md). koryph's `Makefile` includes
`assets/workflow.mk`, so `make setup` points `core.hooksPath` at `assets/hooks/`; `flake.nix`
imports `assets/nix/tools.nix`. koryph is not self-hosted: it has no `.koryph/`. Keep these files
generic.

Refusals are explained in [troubleshooting](../user/troubleshooting.md); why checks stay few:
[decision 0001](../decisions/0001-reboot.md).
