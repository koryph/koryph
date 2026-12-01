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

# koryph.toml as committed on main, read once per process so every setting a guard uses comes
# from one revision, and so a branch or an uncommitted edit cannot change a setting. No file is
# the defaults; no main is the defaults only before the first commit, so a clone without main
# (a remote job) cannot fall back to them.
config_load() {
  [[ -z ${CONFIG_LOADED:-} ]] || return 0
  require git yq
  local main
  CONFIG_TOML=""
  if main=$(git rev-parse -q --verify 'refs/heads/main^{commit}'); then
    if git cat-file -e "$main:koryph.toml" 2>/dev/null; then
      CONFIG_TOML=$(git show "$main:koryph.toml") || die "cannot read koryph.toml on main. Next: make doctor"
    fi
  elif git rev-parse -q --verify HEAD >/dev/null; then
    die "no main branch: cannot read koryph.toml from main"
  fi
  CONFIG_LOADED=1
}

# Run yq expression $1 on koryph.toml from main. Without the file it sees an empty document.
config_query() {
  config_load
  yq -p toml "$1" <<<"$CONFIG_TOML" || die "koryph.toml on main does not parse. Next: make doctor"
}

# config KEY list|int|str [DEFAULT...]: KEY's value on main, a list one item per line; the
# defaults, one per line, when the file or the key is missing. An empty list is a value, not a
# missing key. A value of another type, or a list item that is not a one-line, non-empty string,
# stops the caller: flattened, it would read as a different setting.
config() {
  local key=$1 type=$2 tag
  shift 2
  tag=$(config_query ".$key | tag") || exit
  case $tag:$type in
    '!!null:'*) (($# == 0)) || printf '%s\n' "$@" ;;
    '!!seq:list')
      [[ $(config_query "[.${key}[] | select(tag != \"!!str\" or . == \"\" or test(\"\n\"))] | length") == 0 ]] ||
        die "every item of $key on main must be a non-empty one-line string. Next: make doctor"
      config_query ".${key}[]"
      ;;
    '!!int:int' | '!!str:str') config_query ".$key" ;;
    *) die "$key on main must be a $type. Next: make doctor" ;;
  esac
}
