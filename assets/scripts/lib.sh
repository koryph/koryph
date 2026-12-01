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

# Every key koryph.toml may set; a key inside an array of tables is spelled table.field.
# shellcheck disable=SC2034 # read by config-check.sh
CONFIG_KEYS=(
  koryph.groups koryph.harnesses koryph.pin
  workflow.direct_on_main
  commit.types commit.scopes commit.subject_max
  format.glob format.check format.write
  lint.max_file_lines lint.max_file_lines_exclude
  harness.waive.harness harness.waive.rule harness.waive.reason
  doctor.skip.check doctor.skip.reason
)

# Run yq expression $1 on koryph.toml as committed on main, so a branch or an uncommitted edit
# cannot change a setting. Without the file the expression sees an empty document.
config_query() {
  require git yq
  local toml=""
  if git cat-file -e refs/heads/main:koryph.toml 2>/dev/null; then
    toml=$(git show refs/heads/main:koryph.toml) || die "cannot read koryph.toml on main. Next: make doctor"
  fi
  yq -p toml "$1" <<<"$toml" || die "koryph.toml on main does not parse. Next: make doctor"
}

# config KEY [DEFAULT...]: KEY's value on main, a list one item per line; the defaults, one per
# line, when the file or the key is missing. An empty list is a value, not a missing key.
config() {
  local key=$1 tag
  shift
  tag=$(config_query ".$key | tag") || return
  case $tag in
    '!!null') (($# == 0)) || printf '%s\n' "$@" ;;
    '!!seq') config_query ".${key}[]" ;;
    *) config_query ".$key" ;;
  esac
}
