#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Plan workflow: scope guard, approval, merge and push. See docs/dev/workflow.md.
#
#   plan.sh check            staged files must fit the branch's approved plan (pre-commit)
#   plan.sh trailers FILE    add Plan:/Issue: trailers to a commit message (commit-msg)
#   plan.sh status           list plans and their status on main
#   plan.sh approve SLUG     owner: mark plans/SLUG.md approved in an SSH-signed commit
#   plan.sh merge SLUG       owner: fast-forward main to plan/SLUG (rebasing it first if needed)
#   plan.sh push             owner: push main to origin as a fast-forward
#   plan.sh check-author     the commit author must be in allowed_signers (pre-commit)
#   plan.sh check-range FROM TO   TO may replace FROM on main (pre-push; FROM empty if new)
#
# Plans and allowed_signers are always read from main, never from the working
# branch, so a branch cannot widen its own scope or trust a new key.
# A glob's * matches across directories.
set -euo pipefail
LIB_PREFIX=plan
# shellcheck source=scripts/lib.sh
. "$(dirname "$0")/lib.sh"
require git yq

# The full ref, shortened by hand: --short would print heads/main when a tag is named main.
branch() {
  local ref
  ref=$(git symbolic-ref --quiet HEAD) || ref="(detached)"
  echo "${ref#refs/heads/}"
}

# Policy is read from the main branch by its full name: a tag called main must not stand in.
MAIN=refs/heads/main

# Print the plan file for SLUG as committed on main.
plan_on_main() {
  git show "$MAIN:plans/$1.md" 2>/dev/null || die "no plans/$1.md on main; the owner commits and approves the plan first"
}

field() { yq --front-matter=extract "$1" -; }

# Succeed when path $1 matches one of the globs in the remaining arguments.
matches() {
  local path=$1 glob
  shift
  for glob in "$@"; do
    # shellcheck disable=SC2053 # glob match is intended
    [[ $path == $glob ]] && return 0
  done
  return 1
}

require_clean_main() {
  [[ $(branch) == main ]] || die "run from main"
  if ! git diff --quiet || ! git diff --cached --quiet; then die "working tree is not clean"; fi
  local state
  for state in rebase-merge rebase-apply; do
    [[ ! -e $(git rev-parse --git-path "$state") ]] || die "a rebase is in progress; finish or abort it first"
  done
}

# Succeed when the owner confirms COMMIT: CONFIRM is at least 12 characters of its id (git may
# print more to disambiguate), or the owner answers y on a terminal.
confirmed() {
  local commit=$1 question=$2 answer token=${1:0:12}
  if [[ -n ${CONFIRM:-} ]]; then
    if ((${#CONFIRM} < 12)) || [[ $commit != "$CONFIRM"* ]]; then
      die "CONFIRM='$CONFIRM' does not match $token; nothing done"
    fi
  elif { exec 3</dev/tty; } 2>/dev/null; then
    read -r -p "$question [y/N] " answer <&3
    exec 3<&-
    [[ $answer == y ]] || die "nothing done"
  else
    die "no terminal to confirm on; re-run with CONFIRM=$token"
  fi
}

# allowed_signers as committed on main is the one trust source: for approvals, commit authors
# and the push listing, whatever this clone's config or directory. A branch cannot change it.
has_main_signers() { git cat-file -e "$MAIN:allowed_signers" 2>/dev/null; }
main_signers() { git show "$MAIN:allowed_signers" 2>/dev/null || true; }

# Succeed when every commit in RANGE has no merge commits; a range git cannot walk fails.
linear() {
  local out
  out=$(git rev-list --merges "$1") || die "cannot walk $1"
  [[ -z $out ]]
}

# Run git with signatures verified against main's allowed_signers.
git_with_main_signers() {
  local signers rc=0
  signers=$(mktemp)
  main_signers >"$signers"
  git -c gpg.ssh.allowedSignersFile="$signers" "$@" || rc=$?
  rm -f "$signers"
  return $rc
}

# The approval is the plan's last change on main; it must carry a signature from a key in
# allowed_signers as committed on main, so an unsigned edit after approval also fails here.
require_signed_approval() {
  local slug=$1 commit status key
  commit=$(git log -1 --format=%H "$MAIN" -- "plans/$slug.md")
  # Without a trust list nothing can be verified, so nothing is approved.
  has_main_signers || die "no allowed_signers on main: no approval can be verified"
  # For an SSH signature, G means git verified its key against main's allowed_signers. G alone
  # would also accept an OpenPGP signature trusted by the local keyring; the verified key's
  # fingerprint shows the kind (SSH: SHA256:..., OpenPGP: a hex key id).
  read -r status key < <(git_with_main_signers log -1 --format='%G? %GK' "$commit")
  if [[ $status != G || $key != SHA256:* ]]; then
    die "plans/$slug.md was last changed by ${commit:0:7}, which is not signed by a key in allowed_signers; the owner runs make approve P=$slug"
  fi
}

# Check NUL-separated paths (stdin) against the approved plan for SLUG.
check_paths() {
  local slug=$1 plan status path bad=0
  plan=$(plan_on_main "$slug")
  status=$(field '.status' <<<"$plan")
  [[ $status == approved ]] || die "plans/$slug.md on main has status '$status', not 'approved'"
  require_signed_approval "$slug"
  local -a globs=()
  while IFS= read -r path; do globs+=("$path"); done < <(field '.files[]' <<<"$plan")
  ((${#globs[@]})) || die "plans/$slug.md lists no files"
  while IFS= read -r -d '' path; do
    [[ -n $path ]] || continue
    if ! matches "$path" "${globs[@]}"; then
      echo "plan: $path is outside plans/$slug.md files:" >&2
      bad=1
    fi
  done
  ((bad == 0)) || die "refused. Ask the owner to amend the plan on main if this file is needed."
}

# Set a plan's status in its frontmatter and stage it.
set_status() {
  # Explicit returns: callers test this in a condition, where errexit does not apply.
  yq --front-matter=process -i ".status = \"$2\"" "plans/$1.md" || return 1
  git add "plans/$1.md" || return 1
}

# A range may reach main only as a fast-forward of the remote tip, with no merge commits.
# FROM is the remote tip (empty for a first push); TO is the commit being pushed.
check_range() {
  local from=$1 to=$2 range=$2
  git rev-parse --verify --quiet "$to^{commit}" >/dev/null || die "no commit $to"
  if [[ -n $from ]]; then
    git merge-base --is-ancestor "$from" "$to" ||
      die "not a fast-forward of origin/main; this needs an owner decision"
    range=$from..$to
  fi
  linear "$range" || die "the range contains merge commits; main stays linear (make merge rebases)"
}

# The author must be a principal in main's allowed_signers, so a global identity (for example a
# work address) never enters history. git exports --author to the hook's environment.
cmd_check_author() {
  has_main_signers || die "no allowed_signers on main: no author can be checked"
  local author
  author=$(git var GIT_AUTHOR_IDENT | sed -E 's/.*<([^>]*)>.*/\1/')
  main_signers | awk '!/^#/ && NF {n = split($1, p, ","); for (i = 1; i <= n; i++) print p[i]}' |
    grep -Fxq -- "$author" || die "author $author is not in allowed_signers; set this repo's user.email"
}

cmd_check() {
  local b
  b=$(branch)
  # --no-renames: a rename must show its source too, or moving a protected file looks like an add.
  read_paths git diff --cached --name-only -z --no-renames
  ((${#PATHS[@]})) || return 0
  case $b in
    main)
      local bad=0 path
      for path in "${PATHS[@]}"; do
        matches "$path" 'specs/*' 'plans/*' 'docs/*' || {
          echo "plan: $path cannot be committed directly on main" >&2
          bad=1
        }
      done
      ((bad == 0)) || die "on main only specs/, plans/ and docs/ change directly; everything else goes through a plan/<slug> branch"
      ;;
    plan/*) printf '%s\0' "${PATHS[@]}" | check_paths "${b#plan/}" ;;
    *) die "commits are only allowed on main or plan/<slug> branches (on '$b')" ;;
  esac
}

cmd_trailers() {
  local msg=$1 b slug issue
  b=$(branch)
  [[ $b == plan/* ]] || return 0
  slug=${b#plan/}
  issue=$(plan_on_main "$slug" | field '.issue')
  # The plan decides these trailers. Any already present (as git log reads the trailer block,
  # in any spelling, past a --- line) must agree, once; an amend keeps the ones this hook added.
  local line key value want seen=""
  while IFS= read -r line; do
    key=${line%%:*} value=${line#*: }
    case ${key,,} in
      plan) want="plans/$slug.md" ;;
      issue) want=$issue ;;
      *) continue ;;
    esac
    [[ $value == "$want" ]] || die "'$line' disagrees: Plan and Issue trailers come from the branch's plan ($want)"
    [[ " $seen " != *" ${key,,} "* ]] || die "more than one $key trailer"
    seen+=" ${key,,}"
  done < <(git interpret-trailers --parse --no-divider "$msg")
  # Add only what is missing; git's own "exists" test would treat longer keys (Plan-Note) as
  # matches. git places them (above a commit -v cut line, inside the trailer block); a placement
  # that would drop any line of the message is refused rather than written.
  local -a add=()
  [[ " $seen " == *" plan "* ]] || add+=(--trailer "Plan: plans/$slug.md")
  [[ " $seen " == *" issue "* ]] || add+=(--trailer "Issue: $issue")
  ((${#add[@]})) || return 0
  local out
  out=$(mktemp)
  # Fixed placement settings, whatever the clone's trailer.* configuration says.
  git -c trailer.ifMissing=add -c trailer.where=end interpret-trailers --no-divider --if-exists add "${add[@]}" "$msg" >"$out"
  # Refuse unless every original line survives and git now sees both trailers. (diff exits 1
  # when the files differ, so its output is captured rather than piped under pipefail.)
  local removed found
  removed=$(diff "$msg" "$out" | grep '^<' || true)
  found=$(git interpret-trailers --parse --no-divider "$out" | grep -ciE '^(plan|issue):' || true)
  if [[ -n $removed || $found -lt 2 ]]; then
    rm -f "$out"
    die "cannot place the trailers without changing the message; add the trailers yourself: Plan: plans/$slug.md, Issue: $issue"
  fi
  cat "$out" >"$msg"
  rm -f "$out"
}

cmd_status() {
  local f
  for f in $(git ls-tree --name-only "$MAIN" plans/ | grep -E '\.md$' | grep -v README); do
    printf '%-10s %s\n' "$(git show "$MAIN:$f" | field '.status')" "$f"
  done
}

cmd_approve() {
  local slug=${1:?usage: plan.sh approve SLUG} key
  # git's own signing-key setting, unless PLAN_SIGNING_KEY overrides it for this run.
  key=${PLAN_SIGNING_KEY:-$(git config --get user.signingkey || true)}
  key=${key/#\~/$HOME}
  local file="plans/$slug.md"
  [[ $(branch) == main ]] || die "run from main"
  [[ -f $file ]] || die "no $file"
  # Only the plan itself may differ from HEAD, so the signed commit approves nothing else.
  if {
    git diff --name-only
    git diff --cached --name-only
  } | grep -vxF -- "$file" | grep -q .; then
    die "only $file may have changes"
  fi
  [[ -n $key && -r $key ]] || die "no readable signing key: set user.signingkey in this repository (or PLAN_SIGNING_KEY)"
  set_status "$slug" "approved"
  git -c gpg.format=ssh -c user.signingkey="$key" commit -S -m "docs(plans): approve $slug" -- "$file"
  require_signed_approval "$slug"
  echo "approved: $file (signed)"
}

# Rebase plan/SLUG onto main where the branch is checked out, or in a temporary worktree.
rebase_onto_main() {
  local slug=$1 wt tmp=""
  wt=$(git worktree list --porcelain | awk -v b="branch refs/heads/plan/$slug" '/^worktree /{w=substr($0,10)} $0==b{print w}')
  if [[ -z $wt ]]; then
    tmp=$(mktemp -d)
    git worktree add --quiet "$tmp/wt" "plan/$slug"
    wt=$tmp/wt
  fi
  [[ ! -e $(git -C "$wt" rev-parse --git-path rebase-merge) && ! -e $(git -C "$wt" rev-parse --git-path rebase-apply) ]] ||
    die "plan/$slug has a rebase in progress in $wt; finish or abort it there"
  if ! git -C "$wt" rebase --quiet "$MAIN"; then
    git -C "$wt" rebase --abort 2>/dev/null || true # the rebase may not have started (dirty worktree)
    [[ -z $tmp ]] || git worktree remove --force "$wt"
    die "plan/$slug conflicts with main; resolve it on the branch (owner decision), then make merge again"
  fi
  [[ -z $tmp ]] || git worktree remove "$wt"
}

cmd_merge() {
  local slug=${1:?usage: plan.sh merge SLUG} base tip
  require_clean_main
  tip=$(git rev-parse --verify --quiet "refs/heads/plan/$slug^{commit}") || die "no branch plan/$slug"
  base=$(git rev-parse --verify "$MAIN^{commit}")
  # Verification ran against the branch's base. If main has moved since, the result proves
  # nothing about the combined code, so rebase and stop until the checks run again.
  if ! git merge-base --is-ancestor "$base" "$tip"; then
    rebase_onto_main "$slug"
    die "plan/$slug was rebased onto main. Re-run its verify commands, then make merge again."
  fi
  # Every commit lands on main, so every commit's files must fit the plan, not just the net diff.
  read_paths git log --format= --name-only -z --no-renames "$base..$tip"
  printf '%s\0' "${PATHS[@]}" | check_paths "$slug"
  linear "$base..$tip" || die "plan/$slug contains merge commits; rebase it onto main"
  git --no-pager log --abbrev=12 --format='  %h %s' "$base..$tip"
  git --no-pager diff --stat "$base...$tip"
  confirmed "$tip" "Fast-forward main to plan/$slug?"
  # The confirmed commit, not whatever the branch points at by now.
  git merge --quiet --ff-only "$tip"
  if ! { set_status "$slug" "done" && git commit --quiet -m "docs(plans): mark $slug done" -- "plans/$slug.md"; }; then
    git restore --source=HEAD --staged --worktree "plans/$slug.md"
    die "main is fast-forwarded to plan/$slug, but marking it done failed; fix the cause, then commit plans/$slug.md with status done"
  fi
  echo "merged. Push when ready: make push"
}

cmd_push() {
  local remote range head pending
  require_clean_main
  git fetch --quiet origin 2>/dev/null || die "cannot reach origin"
  remote=$(git rev-parse --verify --quiet refs/remotes/origin/main || true) # empty before the first push
  head=$(git rev-parse --verify "$MAIN^{commit}")
  range=${remote:+$remote..}$head
  pending=$(git rev-list "$range") || die "cannot walk $range"
  [[ -n $pending ]] || {
    echo "nothing to push"
    return 0
  }
  check_range "$remote" "$head"
  echo "Commits to push (signature: G good, N none):"
  git_with_main_signers --no-pager log --abbrev=12 --format='  %h %G? %s' "$range" 2>/dev/null
  confirmed "$head" "Push these to origin/main?"
  # The confirmed commit, not whatever main points at by now.
  git push origin "$head:refs/heads/main"
}

case ${1:-} in
  check) cmd_check ;;
  trailers) cmd_trailers "${2:?message file}" ;;
  status) cmd_status ;;
  approve) cmd_approve "${2:-}" ;;
  merge) cmd_merge "${2:-}" ;;
  push) cmd_push ;;
  check-author) cmd_check_author ;;
  check-range) check_range "${2:-}" "${3:?usage: plan.sh check-range FROM TO}" ;;
  *) die "usage: plan.sh check|trailers FILE|status|approve SLUG|merge SLUG|push|check-author|check-range FROM TO" ;;
esac
