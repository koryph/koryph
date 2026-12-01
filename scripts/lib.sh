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

# Every tool comes from the pinned dev shell; a missing one means the caller is outside it.
require() {
  local tool
  for tool in "$@"; do
    command -v "$tool" >/dev/null || die "$tool not found; run inside the dev shell (direnv or nix develop)"
  done
}

# gitleaks with the flags every caller uses; arguments select what to scan.
secret_scan() {
  require gitleaks
  gitleaks git --no-banner --redact --log-level warn "$@"
}
