# shellcheck shell=bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Helpers shared by scripts/ and hooks/. Source it; messages name the script that runs.

LIB_PREFIX=${0##*/}
LIB_PREFIX=${LIB_PREFIX%.sh}

# Exit statuses that mean the message is already printed: a hook's exit trap stays quiet.
REFUSED=3
FAILED=4

# refuse WHAT WHY NEXT WHO: stop on a policy decision, saying what to do next and who does it
# (owner or you). Messages carry no trailing period; the form adds it.
refuse() {
  echo "koryph $LIB_PREFIX: refused $1: $2. Next: $3 ($4)" >&2
  exit $REFUSED
}

# An unexpected failure: the installation, not the policy, may be at fault.
die() {
  echo "koryph $LIB_PREFIX: $*. Next: make doctor" >&2
  exit $FAILED
}

# A hook calls this once: any other non-zero exit (a crash, a failed command under set -e, even
# inside a function) still ends with the next step.
trap_unexpected() { trap 'on_exit $?' EXIT; }
on_exit() {
  (($1 == 0 || $1 == REFUSED || $1 == FAILED)) ||
    echo "koryph $LIB_PREFIX: stopped unexpectedly (exit status $1). Next: make doctor" >&2
}

dev_shell="run inside the dev shell (direnv or nix develop)"

# The scripts need the dev shell's GNU tools and bash; macOS's own realpath lacks -m.
realpath -m / >/dev/null 2>&1 || refuse "to run" "it runs outside the dev shell" "$dev_shell" you

# Every tool comes from the pinned dev shell; a missing one means the caller is outside it.
require() {
  local tool
  for tool in "$@"; do
    command -v "$tool" >/dev/null || refuse "to run" "$tool not found" "$dev_shell" you
  done
}

# require_slug WHAT SLUG: a slug becomes a ref and a path, so it may not climb out of either.
require_slug() {
  [[ $2 =~ ^[a-z0-9][a-z0-9._-]*$ && $2 != *..* ]] ||
    refuse "$1" "'$2' is not a plan name" "name a plan by its slug (lowercase letters, digits, dots, dashes, underscores)" you
}

# read_paths ARRAY COMMAND...: run COMMAND, which prints NUL-separated paths, into the array
# named ARRAY. The output goes through a file, not a pipe or process substitution, so a failed
# command is fatal instead of looking like an empty list.
read_paths() {
  local -n _read_paths_into=$1
  shift
  local _read_paths_tmp
  _read_paths_tmp=$(mktemp)
  "$@" >"$_read_paths_tmp" || {
    rm -f "$_read_paths_tmp"
    die "failed: $*"
  }
  mapfile -d '' _read_paths_into <"$_read_paths_tmp"
  rm -f "$_read_paths_tmp"
}

# gitleaks with the flags every caller uses; arguments select what to scan.
# A finding refuses; gitleaks' own errors keep its usual status and stay failures.
secret_scan() {
  require gitleaks
  local rc=0
  gitleaks git --no-banner --redact --log-level warn --exit-code 99 "$@" || rc=$?
  ((rc != 99)) || refuse "the change" "gitleaks found what looks like a secret (redacted above)" \
    "remove it from the commits; the owner decides whether it is a false positive" owner
  ((rc == 0)) || die "gitleaks failed with exit status $rc"
}

# Every key koryph.toml may set; a key inside an array of tables is spelled table.field.
# shellcheck disable=SC2034 # read by config-check.sh
CONFIG_KEYS=(
  koryph.groups koryph.harnesses koryph.pin
  workflow.direct_on_main
  commit.types commit.scopes commit.subject_max
  format.glob format.check format.write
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
      CONFIG_TOML=$(git show "$main:koryph.toml") || die "cannot read koryph.toml on main"
    fi
  elif git rev-parse -q --verify HEAD >/dev/null; then
    refuse "to read koryph.toml" "there is no main branch to read it from" \
      "create main from the project's main branch (git branch main origin/main)" you
  fi
  CONFIG_LOADED=1
}

# Run yq expression $1 on koryph.toml from main. Without the file it sees an empty document.
config_query() {
  config_load
  yq -p toml "$1" <<<"$CONFIG_TOML" || die "koryph.toml on main does not parse"
}

# A koryph.toml value no guard can use: the owner corrects it through a plan.
config_refuse() { refuse "to use koryph.toml" "$1" "ask the owner to correct koryph.toml on main" owner; }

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
        config_refuse "every item of $key on main must be a non-empty one-line string"
      config_query ".${key}[]"
      ;;
    '!!int:int' | '!!str:str') config_query ".$key" ;;
    *) config_refuse "$key on main must be a $type" ;;
  esac
}

# release_notice: one line when the saved answer of koryph's daily lookup (the CLI writes it;
# this never uses the network) is newer than the installed version, or says the pin holds the
# project back. Silent otherwise.
release_notice() {
  local cache=${XDG_CACHE_HOME:-$HOME/.cache}/koryph/latest have latest pin
  cd "$(git rev-parse --show-toplevel)" || return 0
  [[ -r $cache && -r .koryph/lock.toml ]] || return 0
  read -r _ latest <"$cache" || true
  have=$(sed -n 's/^version = "\(.*\)"$/\1/p' .koryph/lock.toml)
  [[ -n $latest && $latest != "$have" && $(printf '%s\n%s\n' "$have" "$latest" | sort -V | tail -n 1) == "$latest" ]] || return 0
  pin=$(config koryph.pin str)
  if [[ -n $pin && $latest != "$pin" && $latest != "$pin".* ]]; then
    echo "koryph $latest is available, but this project is pinned to $pin"
  else
    echo "koryph $latest is available (installed $have). Next: koryph update"
  fi
}
