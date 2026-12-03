#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Check the installation, one line per check (ok, FAIL, owner, skip), then a verdict, so a
# blocked agent can tell a refusal (policy) from breakage. It only reads: no fixes, fetches,
# git config changes, key contents, lint or tests. Checks reuse the guards' own functions, so
# doctor cannot disagree with them. Check names are what [[doctor.skip]] entries refer to.
set -euo pipefail
here=$(CDPATH='' cd -- "$(dirname "$0")" && pwd)
# shellcheck source=assets/scripts/plan.sh
. "$here/plan.sh"
require git
top=$(git rev-parse --show-toplevel 2>/dev/null) ||
  refuse "to check" "this is not a git checkout" "run make doctor inside the project" you
cd "$top"
hooks=$(realpath -m --relative-to="$top" "$here/../hooks")
OWNER=10
SKIPPED=11
root=$(realpath -m --relative-to="$top" "$here/..")

# finding WHY NEXT WHO: the check's one line, then its failure.
finding() {
  echo "$1. Next: $2 ($3)"
  exit 1
}

check_hooks() {
  local h missing=()
  for h in pre-commit commit-msg pre-push pre-applypatch applypatch-msg; do
    [[ -f $hooks/$h && -x $hooks/$h ]] || missing+=("$hooks/$h")
  done
  ((${#missing[@]} == 0)) ||
    finding "not present and executable: ${missing[*]}" "restore them from git, or ask the owner to add them through a plan" you
}

check_hooks_path() {
  local have
  have=$(git config --get core.hooksPath) || have=""
  [[ -n $have && $(realpath -m -- "$have") == $(realpath -m -- "$hooks") ]] ||
    finding "core.hooksPath is '${have:-unset}', not '$hooks'" "make setup" owner
}

# config-check.sh exits 1 for unknown keys; its refusals and failures carry their own next step.
check_config() {
  local rc=0
  "$here/config-check.sh" || rc=$?
  ((rc != 1)) || finding "koryph.toml on main has keys koryph does not know" "ask the owner to correct koryph.toml on main" owner
  exit $rc
}

check_main() {
  git rev-parse -q --verify "$MAIN^{commit}" >/dev/null ||
    finding "there is no main branch" "create it from the project's main branch (git branch main origin/main)" you
}

# Every list of main's trust layout exists, and each entry reads as OpenSSH reads it; then the
# guard's own author check. ssh-keygen checks only the entries that match the principal it is
# asked about, so each entry is asked about its own first principal.
check_trust() {
  local f line n tmp list bad=()
  for f in $(trust_files authors); do
    on_main "$f" || finding "there is no $f on main, so no approval or author can be verified" "the owner commits $f on main" owner
  done
  tmp=$(mktemp)
  for f in $(trust_files authors); do
    list=$(git show "$MAIN:$f")
    n=0
    # The here-string ends every entry with a newline, so an unterminated last one is read too.
    while IFS= read -r line; do
      n=$((n + 1))
      [[ $line =~ ^[[:space:]]*(#|$) ]] && continue
      echo "$line" >"$tmp"
      ssh-keygen -Y match-principals -I "${line%%[,[:space:]]*}" -f "$tmp" >/dev/null 2>&1 || bad+=("$f line $n")
    done <<<"$list"
  done
  rm -f "$tmp"
  ((${#bad[@]} == 0)) || finding "unreadable entries on main: ${bad[*]}" "ask the owner to correct them" owner
  cmd_check_author
}

check_plan() {
  local b
  b=$(branch)
  if [[ $b != plan/* ]]; then
    echo "not on a plan/<slug> branch"
    return 0
  fi
  approved_plan "${b#plan/}" >/dev/null
}

check_primary() {
  local primary ref changed
  primary=$(git worktree list --porcelain | awk 'NR == 1 { print substr($0, 10) }')
  ref=$(git -C "$primary" symbolic-ref -q HEAD) || ref="(detached)"
  [[ $ref == "$MAIN" ]] ||
    finding "the primary checkout $primary is on '${ref#refs/heads/}', not main" "switch it back (git -C $primary switch main)" you
  # --no-optional-locks: status must not refresh the index, since doctor only reads.
  changed=$(git -C "$primary" --no-optional-locks status --porcelain | cut -c4-)
  [[ -z $changed ]] ||
    finding "the primary checkout $primary has uncommitted changes in ${changed//$'\n'/, }" "commit, stash or remove them there" you
}

# Only the owner signs approvals; an agent without a key is normal.
check_signing_key() {
  local key rc=0
  key=$(git config --get user.signingkey) || rc=$?
  # Status 1 means the key is not set; anything else is a failure.
  ((rc <= 1)) || exit $rc
  key=${key/#\~/$HOME}
  [[ -n $key ]] || {
    echo "no user.signingkey; only the owner needs one, to approve plans"
    exit "$OWNER"
  }
  [[ -r $key ]] || {
    echo "user.signingkey $key is not readable; only the owner needs it, to approve plans"
    exit "$OWNER"
  }
}

# The project's seeds still pull in the installed files: the pointer in AGENTS.md, the include in
# the Makefile and the import in flake.nix.
check_seeds() {
  local missing=()
  grep -qsF "$root/AGENTS.md" AGENTS.md || missing+=("AGENTS.md does not point at $root/AGENTS.md")
  grep -qsE "^-?include .*$root/workflow\\.mk" Makefile || missing+=("Makefile does not include $root/workflow.mk")
  grep -qsF "$root/nix/tools.nix" flake.nix || missing+=("flake.nix does not import $root/nix/tools.nix")
  ((${#missing[@]} == 0)) ||
    finding "$(
      IFS=';'
      echo "${missing[*]}"
    )" "add what is missing; koryph init lists the lines" you
}

# Waivers on main: "harness<TAB>rule<TAB>reason" lines. A waiver without a reason waives nothing
# and is a finding; a koryph.toml that cannot be read waives nothing either.
waivers=$( (
  set -e
  [[ $(config_query '.harness.waive | tag') == '!!seq' ]] || exit 0
  n=$(config_query '.harness.waive | length')
  for ((j = 0; j < n; j++)); do
    printf '%s\t%s\t%s\n' "$(config "harness.waive[$j].harness" str)" "$(config "harness.waive[$j].rule" str)" "$(config "harness.waive[$j].reason" str)"
  done
) 2>/dev/null) || waivers=""

rules() { yq -p json -o tsv ".permissions.$1[]" <"$2"; }

# check_harness NAME: every baseline deny rule is in the project's deny list and every ask rule in
# its ask or deny list, unless
# a waiver with a reason covers it. Grok reads Claude's settings file.
check_harness() {
  local h=$1 rule harness reason kind present deny="" ask="" unwaived=() waived=()
  local base=$here/../harness/claude/settings.json have=.claude/settings.json
  [[ -f $base ]] || return 0
  while IFS=$'\t' read -r harness rule reason; do
    [[ $harness == "$h" && -z $reason ]] && unwaived+=("waiver of $rule has no reason")
  done <<<"$waivers"
  if [[ -f $have ]]; then
    deny=$(rules deny "$have")
    ask=$deny$'\n'$(rules ask "$have")
  fi
  for kind in ask deny; do
    [[ $kind == ask ]] && present=$ask || present=$deny
    while IFS= read -r rule; do
      ! grep -qxF -- "$rule" <<<"$present" || continue
      reason=$(awk -F '\t' -v h="$h" -v r="$rule" '$1 == h && $2 == r { print $3; exit }' <<<"$waivers")
      if [[ -n $reason ]]; then waived+=("$rule: $reason"); else unwaived+=("missing from $kind in $have: $rule"); fi
    done < <(rules "$kind" "$base")
  done
  ((${#unwaived[@]} == 0)) ||
    finding "$(
      IFS=';'
      echo "${unwaived[*]}"
    )" "add the rules to $have, or ask the owner to waive them in koryph.toml with a reason" you
  ((${#waived[@]} == 0)) || {
    (
      IFS=';'
      echo "${waived[*]}"
    )
    exit "$SKIPPED"
  }
}

# Checks the project skips: "check<TAB>reason" lines from [[doctor.skip]] on main. An entry
# without a reason skips nothing. A koryph.toml that cannot be read skips nothing either; the
# config check reports it.
skips=$( (
  set -e
  [[ $(config_query '.doctor.skip | tag') == '!!seq' ]] || exit 0
  n=$(config_query '.doctor.skip | length')
  for ((j = 0; j < n; j++)); do
    check=$(config "doctor.skip[$j].check" str)
    reason=$(config "doctor.skip[$j].reason" str)
    [[ -z $reason ]] || printf '%s\t%s\n' "$check" "$reason"
  done
) 2>/dev/null) || skips=""

findings=0
# run NAME COMMAND...: run one check in a subshell and print its line. A check that crashes
# fails like any other; the next check still runs.
run() {
  local name=$1 out rc reason
  shift
  reason=$(awk -F '\t' -v n="$name" '$1 == n { print $2; exit }' <<<"$skips")
  if [[ -n $reason ]]; then
    printf 'skip  %s: %s\n' "$name" "$reason"
    return 0
  fi
  set +e
  out=$(
    set -e
    "$@" 2>&1
  )
  rc=$?
  set -e
  # A reused guard's message, without its prefix or a pointer back to doctor.
  out=$(sed -E 's/^koryph [a-z-]+: //; s/\. Next: make doctor$//' <<<"$out")
  out=${out//$'\n'/; }
  case $rc in
    0) printf 'ok    %s%s\n' "$name" "${out:+: $out}" ;;
    "$OWNER") printf 'owner %s: %s\n' "$name" "$out" ;;
    "$SKIPPED") printf 'skip  %s: %s\n' "$name" "$out" ;;
    *)
      printf 'FAIL  %s: %s\n' "$name" "${out:-stopped with exit status $rc}"
      findings=$((findings + 1))
      ;;
  esac
}

run hooks check_hooks
run hooks-path check_hooks_path
for tool in bash git sed grep awk find diff realpath mktemp ssh-keygen flock make gitleaks yq shellcheck shfmt nixfmt mdformat; do
  run "tool:$tool" require "$tool"
done
run config check_config
run main check_main
run trust check_trust
run plan check_plan
run primary check_primary
run seeds check_seeds
for h in $(config koryph.harnesses list 2>/dev/null); do
  [[ $h == claude || $h == grok ]] && run "harness:$h" check_harness "$h"
done
run signing-key check_signing_key

notice=$(release_notice 2>/dev/null) || notice=""
[[ -z $notice ]] || echo "info  release: $notice"

if ((findings)); then
  echo "installation BROKEN: $findings findings"
  exit 1
fi
echo "installation OK: a refusal is policy, not breakage"
