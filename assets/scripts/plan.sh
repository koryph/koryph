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
#   plan.sh merge SLUG       owner: fast-forward main to plan/SLUG (a rebased, verified copy if behind)
#   plan.sh push             owner: push main to origin as a fast-forward
#   plan.sh check-author     the commit author must be in trust/approvers or trust/authors (pre-commit)
#   plan.sh check-range FROM TO   TO may replace FROM on main (pre-push; FROM empty if new)
#
# Plans and trust lists are always read from main, never from the working
# branch, so a branch cannot widen its own scope or trust a new key.
# A glob's * matches across directories. Sourced (by doctor.sh), it only defines its functions.
set -euo pipefail
# shellcheck source=assets/scripts/lib.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

# The full ref, shortened by hand: --short would print heads/main when a tag is named main.
branch() {
  local ref rc=0
  ref=$(git symbolic-ref --quiet HEAD) || rc=$?
  # Status 1 means HEAD names a commit, not a branch; anything else is a failure.
  ((rc != 1)) || ref="(detached)"
  ((rc <= 1)) || die "cannot read the checkout's branch (git exit status $rc)"
  echo "${ref#refs/heads/}"
}

# Policy is read from the main branch by its full name: a tag called main must not stand in.
MAIN=refs/heads/main
NOTES=refs/notes/koryph

# Print the plan file for SLUG as committed on main.
plan_on_main() {
  git show "$MAIN:plans/$1.md" 2>/dev/null ||
    refuse "work on plan/$1" "there is no plans/$1.md on main" "the owner commits the plan on main and runs make approve P=$1" owner
}

field() { yq --front-matter=extract "$1" -; }

# Installed files change with a koryph release, not with the plan.
INSTALLED=':(exclude).koryph'

# Print "ADDED REMOVED": the lines BASE..TIP changes, plan files and installed files excluded.
# Binary files show - for their lines: 0.
diff_lines() {
  local stat
  stat=$(git diff --numstat --no-renames "$1" "$2" -- . "$INSTALLED" ':(exclude)plans') || return 1
  awk '{ a += $1; r += $2 } END { print a + 0, r + 0 }' <<<"$stat"
}

# Succeed when $1 is a plan's size: a positive number.
valid_size() { [[ $1 =~ ^[1-9][0-9]*$ ]]; }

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

# require_clean_main WHAT: the owner's commands run on a clean main.
require_clean_main() {
  local b changed
  b=$(branch)
  [[ $b == main ]] || refuse "$1" "the checkout is on '$b', not main" "git switch main" owner
  # The index and the working tree each: a staged edit the working tree undoes is a change too.
  local unstaged staged
  unstaged=$(git diff --name-only) || die "cannot list unstaged changes"
  staged=$(git diff --cached --name-only) || die "cannot list staged changes"
  changed=$(printf '%s\n%s\n' "$unstaged" "$staged" | sed '/^$/d' | sort -u)
  [[ -z $changed ]] || refuse "$1" "the working tree has changes in ${changed//$'\n'/, }" "commit or stash them" owner
  # A stopped git am stays on main with a clean tree; a stopped rebase leaves main above.
  [[ ! -e $(git rev-parse --git-path rebase-apply/applying) ]] ||
    refuse "$1" "a git am is in progress" "finish it (git am --continue) or abort it (git am --abort)" owner
}

# confirmed WHAT COMMIT QUESTION: succeed when the owner confirms COMMIT: CONFIRM is at least 12
# characters of its id (git may print more to disambiguate), or the owner answers y on a terminal.
confirmed() {
  local what=$1 commit=$2 question=$3 answer token=${2:0:12}
  if [[ -n ${CONFIRM:-} ]]; then
    if ((${#CONFIRM} < 12)) || [[ $commit != "$CONFIRM"* ]]; then
      refuse "$what" "CONFIRM='$CONFIRM' does not match $token, so nothing was done" \
        "check the listing above, then re-run with CONFIRM=$token" owner
    fi
  elif { exec 3</dev/tty; } 2>/dev/null; then
    read -r -p "$question [y/N] " answer <&3
    exec 3<&-
    [[ $answer == y ]] || refuse "$what" "it was not confirmed, so nothing was done" "run it again and answer y" owner
  else
    refuse "$what" "there is no terminal to confirm on" "re-run with CONFIRM=$token" owner
  fi
}

# The trust lists as committed on main are the one trust source: trust/approvers for approvals
# and the push listing, both lists for commit authors, whatever this clone's config or
# directory. A branch cannot change them.
on_main() { git cat-file -e "$MAIN:$1" 2>/dev/null; }
# Print the files that list ROLE (approvers or authors); the last is where a new author goes.
trust_files() {
  echo trust/approvers
  [[ $1 == approvers ]] || echo trust/authors
}
# Print ROLE's lists from main; fail when main has none of them.
main_trust() {
  local f found=1
  for f in $(trust_files "$1"); do
    on_main "$f" || continue
    git show "$MAIN:$f"
    found=0
  done
  return $found
}
# The files that list ROLE, for messages: "trust/approvers or trust/authors".
trust_names() {
  local names
  names=$(trust_files "$1")
  echo "${names//$'\n'/ or }"
}

# Succeed when every commit in RANGE has no merge commits; a range git cannot walk fails.
linear() {
  local out
  out=$(git rev-list --merges "$1") || die "cannot walk $1"
  [[ -z $out ]]
}

# Run git with signatures verified against main's approvers.
git_with_main_approvers() {
  local signers rc=0
  signers=$(mktemp)
  main_trust approvers >"$signers" || true
  git -c gpg.ssh.allowedSignersFile="$signers" "$@" || rc=$?
  rm -f "$signers"
  return $rc
}

# The approval is the plan's last change on main; it must carry a signature from a key in
# the approvers as committed on main, so an unsigned edit after approval also fails here.
require_signed_approval() {
  local slug=$1 commit status key approvers
  commit=$(git log -1 --format=%H "$MAIN" -- "plans/$slug.md")
  approvers=$(trust_names approvers)
  # Without a trust list nothing can be verified, so nothing is approved.
  main_trust approvers >/dev/null ||
    refuse "plans/$slug.md" "there is no $approvers on main, so no approval can be verified" "the owner commits $approvers on main" owner
  # For an SSH signature, G means git verified its key against main's approvers. G alone
  # would also accept an OpenPGP signature trusted by the local keyring; the verified key's
  # fingerprint shows the kind (SSH: SHA256:..., OpenPGP: a hex key id).
  read -r status key < <(git_with_main_approvers log -1 --format='%G? %GK' "$commit")
  if [[ $status != G || $key != SHA256:* ]]; then
    refuse "plans/$slug.md" "it was last changed by ${commit:0:7}, which is not signed by a key in $approvers" "make approve P=$slug" owner
  fi
}

# Print plans/SLUG.md from main when it is approved, and the approval is signed.
approved_plan() {
  local slug=$1 plan status
  # Callers run this in a command substitution, where errexit is off.
  plan=$(plan_on_main "$slug") || exit
  status=$(field '.status' <<<"$plan")
  [[ $status == approved ]] ||
    refuse "work on plan/$slug" "plans/$slug.md on main has status '$status', not 'approved'" "make approve P=$slug" owner
  require_signed_approval "$slug"
  echo "$plan"
}

# Check NUL-separated paths (stdin) against the approved plan for SLUG.
check_paths() {
  local slug=$1 plan path bad=0
  plan=$(approved_plan "$slug")
  local -a globs=()
  while IFS= read -r path; do globs+=("$path"); done < <(field '.files[]' <<<"$plan")
  ((${#globs[@]})) || refuse "work on plan/$slug" "plans/$slug.md lists no files" "ask the owner to list the plan's files" owner
  while IFS= read -r -d '' path; do
    [[ -n $path ]] || continue
    if ! matches "$path" "${globs[@]}"; then
      echo "plan: $path is outside plans/$slug.md files:" >&2
      bad=1
    fi
  done
  ((bad == 0)) || refuse "the change" "files outside plans/$slug.md are listed above" \
    "leave them out, or ask the owner to amend the plan on main" owner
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
  git rev-parse --verify --quiet "$to^{commit}" >/dev/null || refuse "the push" "there is no commit $to" "push a commit this clone has" you
  if [[ -n $from ]]; then
    git merge-base --is-ancestor "$from" "$to" ||
      refuse "the push" "it is not a fast-forward of origin/main" "the owner decides how to reconcile the two" owner
    range=$from..$to
  fi
  linear "$range" || refuse "the push" "the range contains merge commits, and main stays linear" "rebase onto main (make merge does)" you
}

# The author must be a principal in main's trust lists (an approver is also an author), so a
# global identity (for example a work address) never enters history. An author email is
# self-declared, so validity options on its line would protect nothing and are not read.
require_author() {
  local lists principals
  lists=$(trust_names authors)
  principals=$(main_trust authors | awk '/^#/ || !NF { next } { n = split($1, p, ","); for (i = 1; i <= n; i++) print p[i] }') ||
    refuse "the commit" "there is no $lists on main, so no author can be checked" "the owner commits the trust lists on main" owner
  grep -Fxq -- "$1" <<<"$principals" ||
    refuse "the commit" "author $1 is not in $lists" "ask the owner to add $1 to $(trust_files authors | tail -n1) through a plan" owner
}

# git exports --author to the hook's environment.
cmd_check_author() { require_author "$(git var GIT_AUTHOR_IDENT | sed -E 's/.*<([^>]*)>.*/\1/')"; }

cmd_check() {
  local b
  b=$(branch)
  [[ $b != plan/* ]] || require_slug "the commit" "${b#plan/}"
  # --no-renames: a rename must show its source too, or moving a protected file looks like an add.
  local -a paths
  read_paths paths git diff --cached --name-only -z --no-renames
  ((${#paths[@]})) || return 0
  case $b in
    main)
      local bad=0 path direct
      direct=$(config workflow.direct_on_main list 'specs/*' 'plans/*' 'docs/*')
      local -a globs=()
      [[ -z $direct ]] || mapfile -t globs <<<"$direct"
      for path in "${paths[@]}"; do
        # The policy itself always takes a plan, whatever direct_on_main says.
        if [[ $path == koryph.toml ]] || ! matches "$path" "${globs[@]}"; then
          echo "plan: $path cannot be committed directly on main" >&2
          bad=1
        fi
      done
      ((bad == 0)) || refuse "the commit" "on main only ${globs[*]:-nothing} change directly (workflow.direct_on_main)" \
        "commit the other files on the plan/<slug> branch of an approved plan" you
      ;;
    plan/*) printf '%s\0' "${paths[@]}" | check_paths "${b#plan/}" ;;
    *) refuse "the commit" "commits go only on main or on plan/<slug> branches, not on '$b'" \
      "commit on plan/<slug>, where <slug> names the approved plan" you ;;
  esac
}

cmd_trailers() {
  local msg=$1 b slug issue line key want has_plan="" has_issue="" add=()
  b=$(branch)
  [[ $b == plan/* ]] || return 0
  slug=${b#plan/}
  issue=$(plan_on_main "$slug" | field '.issue // "none"')
  local trailers=(git interpret-trailers --no-divider)
  # The plan decides these trailers; any already present, in any spelling, must agree.
  while IFS= read -r line; do
    key=${line%%:*}
    case ${key,,} in
      plan) want="plans/$slug.md" has_plan=1 ;;
      issue) want=$issue has_issue=1 ;;
      *) continue ;;
    esac
    [[ ${line#*: } == "$want" ]] ||
      refuse "the commit message" "'$line' disagrees, and Plan and Issue trailers come from the branch's plan ($want)" \
        "remove that trailer; the hook adds the right one" you
  done < <("${trailers[@]}" --parse "$msg")
  [[ -n $has_plan ]] || add+=(--trailer "Plan: plans/$slug.md")
  [[ -n $has_issue || $issue == none ]] || add+=(--trailer "Issue: $issue")
  ((${#add[@]})) || return 0
  "${trailers[@]}" --in-place --if-missing add --if-exists add --where end "${add[@]}" "$msg"
}

cmd_status() {
  local f
  for f in $(git ls-tree --name-only "$MAIN" plans/ | grep -E '\.md$' | grep -v README); do
    printf '%-10s %s\n' "$(git show "$MAIN:$f" | field '.status')" "$f"
  done
}

cmd_approve() {
  local slug=$1 key
  require_slug "the approval" "$slug"
  # git's own signing-key setting, unless PLAN_SIGNING_KEY overrides it for this run.
  key=${PLAN_SIGNING_KEY:-$(git config --get user.signingkey || true)}
  key=${key/#\~/$HOME}
  local file="plans/$slug.md"
  # A clean tree, so the signed commit approves nothing but the plan.
  require_clean_main "the approval"
  # On main, not only on disk: the reset below would delete an untracked draft.
  on_main "$file" || refuse "the approval" "there is no $file on main" "commit the plan on main first" owner
  valid_size "$(field '.size // ""' <"$file")" ||
    refuse "the approval" "$file states no size: a positive number of added lines" "add size: to its front matter" owner
  [[ -n $key && -r $key ]] ||
    refuse "the approval" "there is no readable signing key" "set user.signingkey in this repository (or PLAN_SIGNING_KEY)" owner
  set_status "$slug" "approved"
  git -c gpg.format=ssh -c user.signingkey="$key" commit -S -m "docs(plans): approve $slug" -- "$file"
  if ! (require_signed_approval "$slug"); then
    git reset -q --hard HEAD~
    refuse "the approval" "the signature does not verify against $(trust_names approvers) on main, so main is unchanged" \
      "sign with a key listed there" owner
  fi
  echo "approved: $file (signed)"
}

# Rebase a detached copy of TIP onto BASE in a temporary worktree, then run the verify commands
# of the approved PLAN there, in order, stopping at the first failure. Sets REBASED to the
# verified commit.
rebase_and_verify() {
  local slug=$1 plan=$2 base=$3 tip=$4 tmp n i cmd rc
  [[ $(field '.verify | type' <<<"$plan") == '!!seq' &&
  $(field '[.verify[] | select(type != "!!str")] | length' <<<"$plan") == 0 ]] ||
    refuse "the merge" "verify: in plans/$slug.md on main is not a list of commands" "list each command as one string" owner
  tmp=$(mktemp -d)
  git worktree add --quiet --detach "$tmp/wt" "$tip"
  # Author dates make the rebased ids reproducible; the notes ref carries the note to them.
  if ! git -C "$tmp/wt" -c notes.rewriteRef=$NOTES rebase --quiet --committer-date-is-author-date "$base"; then
    git -C "$tmp/wt" rebase --abort 2>/dev/null || true
    git worktree remove --force "$tmp/wt"
    refuse "the merge" "plan/$slug conflicts with main" "resolve it on the branch, then make merge again" owner
  fi
  REBASED=$(git -C "$tmp/wt" rev-parse HEAD)
  n=$(field '.verify | length' <<<"$plan")
  for ((i = 0; i < n; i++)); do
    # One entry is one command, whatever lines it spans.
    cmd=$(field ".verify[$i]" <<<"$plan")
    echo "verify: $cmd"
    rc=0
    # As the owner would type it: the merge's make variables, CONFIRM above all, stay out.
    (cd "$tmp/wt" && env -u MAKEFLAGS -u MFLAGS -u MAKELEVEL -u CONFIRM -u OVERSIZE -u P -u OPEN -u FILE bash -c "$cmd") </dev/null || rc=$?
    if ((rc)); then
      git worktree remove --force "$tmp/wt"
      refuse "the merge" "verify command '$cmd' failed with exit status $rc (output above), so main is unchanged" \
        "have plan/$slug fixed, then make merge again" owner
    fi
  done
  git worktree remove --force "$tmp/wt"
}

# Every commit lands on main, so every commit's files must fit the plan, not just the net diff.
check_commits() {
  local slug=$1 range=$2 email
  local -a paths
  read_paths paths git log --format= --name-only -z --no-renames "$range"
  printf '%s\0' "${paths[@]}" | check_paths "$slug"
  # Hooks do not run for every way in (git am runs no pre-commit), so recheck each author.
  while read -r email; do require_author "$email"; done < <(git log --format=%ae "$range")
}

# Refuse a branch that adds more than twice its plan's size, unless the owner gives OVERSIZE.
check_size() {
  local slug=$1 size added
  size=$(plan_on_main "$slug" | field '.size // ""')
  valid_size "$size" || refuse "the merge" "plans/$slug.md states no size" "have the owner amend the plan on main" owner
  added=$(diff_lines "$2" "$3") || die "cannot diff plan/$slug"
  added=${added% *}
  ((added <= 2 * size)) || [[ -n ${OVERSIZE:-} ]] ||
    refuse "the merge" "plan/$slug adds $added lines, over twice its size: $size" \
      "split the plan, or merge anyway with OVERSIZE=<reason>" owner
}

# Refuse a branch whose .koryph/ files differ from its own SHA256SUMS: an installed file is
# changed only by a koryph release. A project without .koryph/ has nothing to check.
check_installed() {
  local slug=$1 tip=$2 want path bad=() listed=()
  local -A in_sums
  git cat-file -e "$tip:.koryph/SHA256SUMS" 2>/dev/null || return 0
  while read -r want path; do
    in_sums[$path]=1
    if ! git cat-file -e "$tip:.koryph/$path" 2>/dev/null; then
      bad+=("$path (missing)")
    elif [[ $(git show "$tip:.koryph/$path" | sha256sum) != "$want  -" ]]; then
      bad+=("$path (changed)")
    fi
  done < <(git show "$tip:.koryph/SHA256SUMS")
  read_paths listed git ls-tree -r --name-only -z "$tip" -- .koryph
  for path in "${listed[@]}"; do
    path=${path#.koryph/}
    [[ $path == @(lock.toml|SHA256SUMS) || -n ${in_sums[$path]:-} ]] || bad+=("$path (extra)")
  done
  ((${#bad[@]} == 0)) ||
    refuse "the merge" "plan/$slug's installed files differ from .koryph/SHA256SUMS: ${bad[*]}" \
      "have plan/$slug restore them from main" owner
}

cmd_merge() {
  local slug=$1 base tip fork plan REBASED orig
  require_slug "the merge" "$slug"
  require_clean_main "the merge"
  tip=$(git rev-parse --verify --quiet "refs/heads/plan/$slug^{commit}") ||
    refuse "the merge" "there is no branch plan/$slug" "name an existing plan branch (P=<slug>)" owner
  orig=$tip
  base=$(git rev-parse --verify "$MAIN^{commit}")
  fork=$(git merge-base "$base" "$tip") || refuse "the merge" "plan/$slug shares no history with main" "branch it from main" owner
  check_size "$slug" "$fork" "$tip"
  # Checked before anything of the branch runs, and before a rebase could drop a merge commit.
  check_commits "$slug" "$fork..$tip"
  check_installed "$slug" "$tip"
  linear "$fork..$tip" || refuse "the merge" "plan/$slug contains merge commits" "rebase it onto main" owner
  # Verification ran against the branch's base. If main has moved since, the result proves
  # nothing about the combined code: rebase, verify again, and check the rewritten commits.
  if [[ $fork != "$base" ]]; then
    plan=$(approved_plan "$slug")
    rebase_and_verify "$slug" "$plan" "$base" "$tip"
    check_commits "$slug" "$base..$REBASED"
    linear "$base..$REBASED" || refuse "the merge" "plan/$slug contains merge commits" "rebase it onto main" owner
    tip=$REBASED
  fi
  "$(dirname "${BASH_SOURCE[0]}")/review.sh" card "$slug" "" "$tip" "$base"
  git --no-pager diff --stat "$base...$tip"
  confirmed "the merge" "$tip" "Fast-forward main to plan/$slug?"
  [[ $(git rev-parse --verify "$MAIN^{commit}") == "$base" ]] ||
    refuse "the merge" "main moved after the card was printed, so nothing was done" "make merge P=$slug again" owner
  # The confirmed commit, not whatever the branch points at by now.
  git merge --quiet --ff-only "$tip"
  if ! { set_status "$slug" "done" && git commit --quiet -m "docs(plans): mark $slug done" ${OVERSIZE:+-m "Oversize: $OVERSIZE"} -- "plans/$slug.md"; }; then
    git restore --source=HEAD --staged --worktree "plans/$slug.md"
    die "main is fast-forwarded to plan/$slug, but marking it done failed; fix the cause, then commit plans/$slug.md with status done"
  fi
  # main holds rebased copies, so git calls the branch unmerged. A branch checked out, or moved
  # since it was read (commits nobody confirmed), stays.
  # Delete only the tip that was merged, in one step, and never a checked-out branch.
  [[ -z $(git for-each-ref --format='%(worktreepath)' "refs/heads/plan/$slug") ]] &&
    git update-ref -d "refs/heads/plan/$slug" "$orig" 2>/dev/null ||
    echo "plan/$slug is checked out or has moved; remove it when done: git branch -D plan/$slug"
  echo "merged. Push when ready: make push"
}

cmd_push() {
  local remote range head pending
  require_clean_main "the push"
  git fetch --quiet origin 2>/dev/null ||
    refuse "the push" "origin cannot be reached" "check the network and origin's URL, then make push again" owner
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
  git_with_main_approvers --no-pager log --abbrev=12 --format='  %h %G? %s' "$range" 2>/dev/null
  confirmed "the push" "$head" "Push these to origin/main?"
  # The confirmed commit, not whatever main points at by now.
  git push origin "$head:refs/heads/main"
}

[[ ${BASH_SOURCE[0]} == "$0" ]] || return 0
require git yq
case ${1:-} in
  check) cmd_check ;;
  trailers) cmd_trailers "${2:?message file}" ;;
  status) cmd_status ;;
  approve) cmd_approve "${2:-}" ;;
  merge) cmd_merge "${2:-}" ;;
  push) cmd_push ;;
  check-author) cmd_check_author ;;
  check-range) check_range "${2:-}" "${3:?usage: plan.sh check-range FROM TO}" ;;
  *) refuse "the command" "'${1:-}' is not a plan.sh command" \
    "use check, trailers FILE, status, approve SLUG, merge SLUG, push, check-author or check-range FROM TO" you ;;
esac
