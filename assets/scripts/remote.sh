#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Run a make target on a compute host. See .koryph/docs/compute.md.
#
#   remote.sh run TARGET [HOST|auto] [PLATFORM|any]   run `make TARGET` on the committed HEAD
#   remote.sh hosts                                   show the host pool
#   remote.sh host NAME on|off                        enable or disable a host
#
# The pool lives outside the repository in $KORYPH_HOSTS
# (default ~/.config/koryph/hosts), one host per line:
#   <ssh-alias|local> <platform> <on|off> <slots>
# e.g. "build1 x86_64-linux on 3". `local` means this machine.
#
# Only committed work is tested: HEAD and main travel as a git bundle (over ssh stdin
# for remote hosts) into a fresh job directory that is removed afterwards.
# Hosts receive no keys and no credentials.
set -euo pipefail
LIB_PREFIX=remote
# shellcheck source=assets/scripts/lib.sh
. "$(dirname "$0")/lib.sh"

hosts_file=${KORYPH_HOSTS:-$HOME/.config/koryph/hosts}
lock_dir=${XDG_CACHE_HOME:-$HOME/.cache}/koryph/slots

pool() {
  [[ -r $hosts_file ]] || refuse "the job" "there is no host pool at $hosts_file" "create it as .koryph/docs/compute.md shows" owner
  sed 's/#.*//' "$hosts_file" | grep -Ev '^[[:space:]]*$' || true
}

# Job script run on the host: receive the bundle on stdin, build, clean up.
job_script() {
  cat <<'JOB'
set -eu
command -v nix >/dev/null || PATH=/nix/var/nix/profiles/default/bin:$HOME/.nix-profile/bin:$PATH
target=$1
jobs="$HOME/koryph-jobs"
mkdir -p "$jobs"
dir=$(mktemp -d "$jobs/job.XXXXXX")
trap 'rm -rf "$dir"' EXIT
trap 'exit 143' TERM INT HUP
cat >"$dir/head.bundle"
git -c advice.detachedHead=false clone --quiet "$dir/head.bundle" "$dir/src"
cd "$dir/src"
# The guards read policy such as koryph.toml from main.
git update-ref refs/heads/main refs/remotes/origin/main
echo "remote: make $target at $(git rev-parse --short HEAD)" >&2
nix develop --command make -- "$target"
JOB
}

# Run TARGET on HOST while holding slot lock FD 9.
run_on() {
  local host=$1 target=$2
  echo "remote: job on $host" >&2
  if [[ $host == local ]]; then
    git bundle create - HEAD refs/heads/main 2>/dev/null | bash -c "$(job_script)" job "$target"
  else
    # base64 keeps the script intact whatever the remote login shell is.
    local b64
    b64=$(job_script | base64 | tr -d '\n')
    # Expanding $b64 and $target on this side is intended (both are validated).
    # shellcheck disable=SC2029
    git bundle create - HEAD refs/heads/main 2>/dev/null |
      ssh "$host" "bash -c \"\$(echo $b64 | base64 -d)\" job $target"
  fi
}

# Try to take a free slot on HOST; on success FD 9 holds the lock.
take_slot() {
  local host=$1 slots=$2 n
  for ((n = 1; n <= slots; n++)); do
    exec 9>"$lock_dir/$host.$n.lock"
    flock -n 9 && return 0
  done
  exec 9>&-
  return 1
}

cmd_run() {
  local target=${1:?usage: remote.sh run TARGET [HOST|auto] [PLATFORM|any]} want=${2:-auto} platform=${3:-any}
  [[ $target =~ ^[A-Za-z0-9_.-]+$ ]] || refuse "the job" "bad target name '$target'" "name a make target (letters, digits, _ . -)" you
  require flock git base64
  git rev-parse -q --verify refs/heads/main >/dev/null ||
    refuse "the job" "there is no main branch to send with it" "create main from the project's main branch (git branch main origin/main)" you
  mkdir -p "$lock_dir"
  local hosts host plat state slots first
  while :; do
    # Read first: a missing pool must stop here, not look like an empty one.
    hosts=$(pool)
    first=
    while read -r host plat state slots _; do
      [[ $state == on ]] || continue
      [[ $want == auto || $want == "$host" ]] || continue
      [[ $platform == any || $platform == "$plat" ]] || continue
      [[ ${slots:=1} =~ ^[1-9][0-9]*$ ]] ||
        refuse "the job" "bad slot count '$slots' for $host in $hosts_file" "correct that line of the pool" owner
      if take_slot "$host" "$slots"; then
        run_on "$host" "$target"
        return
      fi
      first=${first:-$host}
    done <<<"$hosts"
    [[ -n $first ]] || refuse "the job" "no enabled host matches host '$want', platform '$platform'" \
      "choose another HOST or PLATFORM, or enable a host (make host)" owner
    # Every slot is busy: block on the first matching host's first slot until its job ends.
    echo "remote: every slot is busy; waiting for $first" >&2
    exec 9>"$lock_dir/$first.1.lock"
    flock 9
    # The owner may have disabled the host meanwhile; then choose again.
    if pool | awk -v h="$first" -v p="$platform" '$1==h && $3=="on" && (p=="any" || $2==p) {f=1} END {exit !f}'; then
      run_on "$first" "$target"
      return
    fi
    exec 9>&-
  done
}

cmd_host() {
  local name=${1:?usage: remote.sh host NAME on|off} state=${2:?usage: remote.sh host NAME on|off}
  [[ $state == on || $state == off ]] || refuse "the pool change" "the state must be on or off, not '$state'" "use STATE=on or STATE=off" you
  require flock
  mkdir -p "$lock_dir"
  # Concurrent edits each read the pool only after the previous one renamed its copy in.
  exec 9>"$lock_dir/pool.lock"
  flock 9
  local hosts
  hosts=$(pool)
  awk -v n="$name" '$1==n {f=1} END {exit !f}' <<<"$hosts" ||
    refuse "the pool change" "there is no host '$name' in $hosts_file" "name a host that make hosts lists" you
  tmp=$(mktemp "$hosts_file.XXXXXX")
  trap 'rm -f "$tmp"' EXIT
  cp -p "$hosts_file" "$tmp" # keeps the pool's permissions
  awk -v n="$name" -v s="$state" '$1==n {$3=s} {print}' "$hosts_file" >"$tmp"
  mv "$tmp" "$hosts_file"
  echo "remote: $name is $state"
}

case ${1:-} in
  run) cmd_run "${@:2}" ;;
  hosts) pool ;;
  host) cmd_host "${2:-}" "${3:-}" ;;
  *) refuse "the command" "'${1:-}' is not a remote.sh command" "use run TARGET [HOST|auto] [PLATFORM|any], hosts or host NAME on|off" you ;;
esac
