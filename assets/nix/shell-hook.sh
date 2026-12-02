# shellcheck shell=bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Sourced by a dev shell's shellHook: one line when the hooks are not enabled in this clone.
#   . .koryph/nix/shell-hook.sh [HOOKS_DIR]   (default .koryph/hooks, as make setup sets it)
koryph_hooks_notice() {
  local want=${1:-.koryph/hooks} have
  git rev-parse --git-dir >/dev/null 2>&1 || return 0
  have=$(git config --get core.hooksPath) || have=""
  [[ $have == "$want" ]] ||
    echo "koryph: the hooks are not enabled (core.hooksPath is '${have:-unset}', not '$want'). Next: make setup (owner)" >&2
}
koryph_hooks_notice "$@"
unset -f koryph_hooks_notice
