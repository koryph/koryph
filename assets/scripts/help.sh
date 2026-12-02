#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# List the targets with a `## help` comment in MAKEFILE..., grouped under their makefile's
# `# --- <group> ---` markers. A group of the same name in several makefiles is listed once;
# targets above a makefile's first marker come first, ungrouped.
#   help.sh MAKEFILE...   (make help)
set -euo pipefail
LIB_PREFIX=help
# shellcheck source=assets/scripts/lib.sh
. "$(dirname "$0")/lib.sh"
require awk

awk '
  FNR == 1 { group = "" }
  /^# --- / {
    group = $0
    sub(/^# --- /, "", group)
    sub(/ -*$/, "", group)
    if (!(group in seen)) { seen[group] = 1; order[++n] = group }
    next
  }
  /^[a-z-]+::?[^=]*## / {
    name = $0; sub(/:.*/, "", name)
    text = $0; sub(/^[^#]*## /, "", text)
    line = sprintf("  %-16s %s\n", name, text)
    if (group == "") top = top line; else body[group] = body[group] line
  }
  END {
    printf "%s", top
    for (i = 1; i <= n; i++) if (order[i] in body) printf "%s:\n%s", order[i], body[order[i]]
  }' "$@"
