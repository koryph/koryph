# shellcheck shell=bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Helpers shared by scripts/ and .githooks/. Source it; set LIB_PREFIX first so messages name
# the caller.

die() {
  echo "${LIB_PREFIX:-script}: $*" >&2
  exit 1
}

# macOS ships bash 3; the dev shell's bash is the one the scripts are written for.
[[ ${BASH_VERSION%%.*} -ge 4 ]] || die "bash $BASH_VERSION is older than 4; run inside the dev shell (direnv or nix develop)"

# Every tool comes from the pinned dev shell; a missing one means the caller is outside it.
require() {
  local tool
  for tool in "$@"; do
    command -v "$tool" >/dev/null || die "$tool not found; run inside the dev shell (direnv or nix develop)"
  done
}

# Run a command that prints NUL-separated paths and collect them in the global array PATHS. The
# output goes through a file, not a pipe or process substitution, so a failed command is fatal
# instead of looking like an empty list.
read_paths() {
  local tmp path
  require mktemp rm
  tmp=$(mktemp)
  "$@" >"$tmp" || {
    rm -f "$tmp"
    die "failed: $*"
  }
  PATHS=()
  while IFS= read -r -d '' path; do PATHS+=("$path"); done <"$tmp"
  rm -f "$tmp"
}

# gitleaks with the flags every caller uses; arguments select what to scan.
secret_scan() {
  require gitleaks
  gitleaks git --no-banner --redact --log-level warn "$@"
}
