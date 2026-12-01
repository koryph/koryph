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

branch() { git symbolic-ref --quiet --short HEAD || echo "(detached)"; }

# Print the plan file for SLUG as committed on main.
plan_on_main() {
  git show "main:plans/$1.md" 2>/dev/null || die "no plans/$1.md on main; the owner commits and approves the plan first"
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
}

# Succeed when the owner confirms: CONFIRM must equal $1, or the owner answers y on a terminal.
confirmed() {
  local token=$1 question=$2 answer
  if [[ -n ${CONFIRM:-} ]]; then
    [[ $CONFIRM == "$token" ]] || die "CONFIRM='$CONFIRM' does not match '$token'; nothing done"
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
has_main_signers() { git cat-file -e main:allowed_signers 2>/dev/null; }
main_signers() { git show main:allowed_signers 2>/dev/null || true; }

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
  local slug=$1 commit status
  commit=$(git log -1 --format=%H main -- "plans/$slug.md")
  # Bootstrap only: until the plan that introduces allowed_signers reaches main there is no
  # key to check against. Removing the file later needs a signed plan (root files never
  # change directly on main).
  if ! has_main_signers; then
    echo "plan: warning: no allowed_signers on main yet; approval signature not checked" >&2
    return 0
  fi
  status=$(git_with_main_signers log -1 --format=%G? "$commit")
  [[ $status == G ]] || die "plans/$slug.md was last changed by ${commit:0:7}, which is not signed by an allowed signer; the owner runs make approve P=$slug"
}

# Check a list of paths (stdin) against the approved plan for SLUG.
check_paths() {
  local slug=$1 plan status path bad=0
  plan=$(plan_on_main "$slug")
  status=$(field '.status' <<<"$plan")
  [[ $status == approved ]] || die "plans/$slug.md on main has status '$status', not 'approved'"
  require_signed_approval "$slug"
  local -a globs=()
  while IFS= read -r path; do globs+=("$path"); done < <(field '.files[]' <<<"$plan")
  ((${#globs[@]})) || die "plans/$slug.md lists no files"
  while IFS= read -r path; do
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
  yq --front-matter=process -i ".status = \"$2\"" "plans/$1.md"
  git add "plans/$1.md"
}

# A range may reach main only as a fast-forward of the remote tip, with no merge commits.
# FROM is the remote tip (empty for a first push); TO is the commit being pushed.
check_range() {
  local from=$1 to=$2 range=$2
  if [[ -n $from ]]; then
    git merge-base --is-ancestor "$from" "$to" ||
      die "not a fast-forward of origin/main; this needs an owner decision"
    range=$from..$to
  fi
  [[ -z $(git rev-list --merges "$range") ]] || die "the range contains merge commits; main stays linear (make merge rebases)"
}

# The author must be a principal in main's allowed_signers, so a global identity (for example a
# work address) never enters history. git exports --author to the hook's environment.
cmd_check_author() {
  has_main_signers || return 0
  local author
  author=$(git var GIT_AUTHOR_IDENT | sed -E 's/.*<([^>]*)>.*/\1/')
  main_signers | awk '!/^#/ && NF {n = split($1, p, ","); for (i = 1; i <= n; i++) print p[i]}' |
    grep -Fxq -- "$author" || die "author $author is not in allowed_signers; set this repo's user.email"
}

cmd_check() {
  local b staged
  b=$(branch)
  staged=$(git diff --cached --name-only)
  [[ -n $staged ]] || return 0
  case $b in
    main)
      local bad=0 path
      while IFS= read -r path; do
        matches "$path" 'specs/*' 'plans/*' 'docs/*' || {
          echo "plan: $path cannot be committed directly on main" >&2
          bad=1
        }
      done <<<"$staged"
      ((bad == 0)) || die "on main only specs/, plans/ and docs/ change directly; everything else goes through a plan/<slug> branch"
      ;;
    plan/*) check_paths "${b#plan/}" <<<"$staged" ;;
    *) die "commits are only allowed on main or plan/<slug> branches (on '$b')" ;;
  esac
}

cmd_trailers() {
  local msg=$1 b slug issue
  b=$(branch)
  [[ $b == plan/* ]] || return 0
  slug=${b#plan/}
  issue=$(plan_on_main "$slug" | field '.issue')
  git interpret-trailers --in-place --if-exists doNothing \
    --trailer "Plan: plans/$slug.md" --trailer "Issue: $issue" "$msg"
}

cmd_status() {
  local f
  for f in $(git ls-tree --name-only main plans/ | grep -E '\.md$' | grep -v README); do
    printf '%-10s %s\n' "$(git show "main:$f" | field '.status')" "$f"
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
  if git status --porcelain | grep -v " $file\$" | grep -q .; then die "only $file may have changes"; fi
  [[ -n $key && -r $key ]] || die "no readable signing key: set user.signingkey in this repository (or PLAN_SIGNING_KEY)"
  set_status "$slug" "approved"
  git -c gpg.format=ssh -c user.signingkey="$key" commit -S -m "docs(plans): approve $slug"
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
  if ! git -C "$wt" rebase --quiet main; then
    git -C "$wt" rebase --abort 2>/dev/null || true # the rebase may not have started (dirty worktree)
    [[ -z $tmp ]] || git worktree remove --force "$wt"
    die "plan/$slug conflicts with main; resolve it on the branch (owner decision), then make merge again"
  fi
  [[ -z $tmp ]] || git worktree remove "$wt"
}

cmd_merge() {
  local slug=${1:?usage: plan.sh merge SLUG}
  require_clean_main
  git rev-parse --verify --quiet "plan/$slug" >/dev/null || die "no branch plan/$slug"
  git diff --name-only "main...plan/$slug" | check_paths "$slug"
  # Verification ran against the branch's base. If main has moved since, the result proves
  # nothing about the combined code, so rebase and stop until the checks run again.
  if ! git merge-base --is-ancestor main "plan/$slug"; then
    rebase_onto_main "$slug"
    die "plan/$slug was rebased onto main. Re-run its verify commands, then make merge again."
  fi
  git --no-pager log --format='  %h %s' "main..plan/$slug"
  git --no-pager diff --stat "main...plan/$slug"
  confirmed "$slug" "Fast-forward main to plan/$slug?"
  git merge --quiet --ff-only "plan/$slug"
  set_status "$slug" "done"
  git commit --quiet -m "docs(plans): mark $slug done"
  echo "merged. Push when ready: make push"
}

cmd_push() {
  local remote range head
  require_clean_main
  git fetch --quiet origin 2>/dev/null || die "cannot reach origin"
  remote=$(git rev-parse --verify --quiet origin/main || true) # empty before the first push
  range=${remote:+$remote..}main
  [[ -n $(git rev-list "$range") ]] || {
    echo "nothing to push"
    return 0
  }
  check_range "$remote" main
  head=$(git rev-parse --short main)
  echo "Commits to push (signature: G good, N none):"
  git_with_main_signers --no-pager log --format='  %h %G? %s' "$range" 2>/dev/null
  confirmed "$head" "Push these to origin/main?"
  git push origin main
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
