#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Restore the installed files that are edited or missing from HEAD, when HEAD's copy matches
# SHA256SUMS, and remove stray files under .koryph/. It shows what it discards and asks first;
# without a terminal it takes CONFIRM=<token> from the listing. Nothing else is touched.
#   repair.sh   (make repair)
set -euo pipefail
here=$(CDPATH='' cd -- "$(dirname "$0")" && pwd)
# shellcheck source=assets/scripts/plan.sh
. "$here/plan.sh"
require git sha256sum diff find
cd "$(git rev-parse --show-toplevel)"
git cat-file -e HEAD:.koryph/SHA256SUMS 2>/dev/null ||
  refuse "to repair" "HEAD has no .koryph/SHA256SUMS" "install the workflow with koryph init" owner

restore=() referred=() found=() strays=()
declare -A listed
while read -r want p; do
  listed[$p]=1
  [[ -f .koryph/$p && $(sha256sum <".koryph/$p") == "$want  -" ]] && continue
  if [[ $(git show "HEAD:.koryph/$p" 2>/dev/null | sha256sum) == "$want  -" ]]; then
    restore+=("$p")
  else
    referred+=("$p")
  fi
done < <(git show HEAD:.koryph/SHA256SUMS)
read_paths found find .koryph -type f -print0
for p in "${found[@]}"; do
  p=${p#.koryph/}
  [[ $p == @(lock.toml|SHA256SUMS) || -n ${listed[$p]:-} ]] || strays+=("$p")
done

if ((${#restore[@]} + ${#strays[@]} == 0)); then
  ((${#referred[@]} == 0)) || refuse "to repair" "${referred[*]}: HEAD's copy does not match SHA256SUMS either" "koryph update" you
  echo "nothing to repair"
  exit 0
fi
# What will be discarded: the diff of an edited file, the name of a missing or stray one.
report=$(
  for p in "${restore[@]}"; do
    if [[ -f .koryph/$p ]]; then
      diff -u --label "HEAD:.koryph/$p" --label ".koryph/$p" <(git show "HEAD:.koryph/$p") ".koryph/$p" || true
    else
      echo "restore .koryph/$p (missing)"
    fi
  done
  for p in "${strays[@]}"; do echo "remove .koryph/$p (stray)"; done
)
echo "$report"
token=$(sha256sum <<<"$report")
confirmed "the repair" "${token%% *}" "Discard these changes?"
((${#restore[@]} == 0)) || git restore --source=HEAD --worktree -- "${restore[@]/#/.koryph/}"
for p in "${strays[@]}"; do rm -- ".koryph/$p"; done
echo "repaired ${#restore[@]} files, removed ${#strays[@]}"
((${#referred[@]} == 0)) || refuse "to repair" "${referred[*]}: HEAD's copy does not match SHA256SUMS either" "koryph update" you
