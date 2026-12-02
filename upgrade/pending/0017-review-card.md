<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Review card and a one-step merge

Projects gain `make review`, `make review-note` and `make review-done`, and `delta` in the dev
shell through `tools.nix`; `make merge` on a branch behind `main` now runs the plan's `verify:`
commands itself. Nothing to change. Check: `make help` lists `review`.
