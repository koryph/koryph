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
#   plan.sh merge SLUG       owner: fast-forward main to plan/SLUG (rebased and verified first if behind)
#   plan.sh push             owner: push main to origin as a fast-forward
#   plan.sh check-author     the commit author must be in trust/approvers or trust/authors (pre-commit)
#   plan.sh check-range FROM TO   TO may replace FROM on main (pre-push; FROM empty if new)
#
# Plans and trust lists are always read from main, never from the working
# branch, so a branch cannot widen its own scope or trust a new key.
# A glob's * matches across directories. Sourced (by doctor.sh), it only defines its functions.
set -euo pipefail
LIB_PREFIX=plan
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

# Print the plan file for SLUG as committed on main.
plan_on_main() {
  git show "$MAIN:plans/$1.md" 2>/dev/null ||
    refuse "work on plan/$1" "there is no plans/$1.md on main" "the owner commits the plan on main and runs make approve P=$1" owner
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

# Succeed when the checkout at DIR is in the middle of a rebase.
rebase_in_progress() {
  local state path
  for state in rebase-merge rebase-apply; do
    path=$(git -C "$1" rev-parse --path-format=absolute --git-path "$state") ||
      die "cannot read the rebase state of $1"
    [[ -e $path ]] && return 0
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
  ! rebase_in_progress . || refuse "$1" "a rebase is in progress" "finish it (git rebase --continue) or abort it (git rebase --abort)" owner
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
# directory. A branch cannot change them. Until trust/ exists on main, allowed_signers serves
# both roles, so the branch that splits it is checked against the old file (one release only).
on_main() { git cat-file -e "$MAIN:$1" 2>/dev/null; }
# Print the files that list ROLE (approvers or authors); the last is where a new author goes.
trust_files() {
  if ! on_main trust; then
    echo allowed_signers
  elif [[ $1 == approvers ]]; then
    echo trust/approvers
  else
    printf '%s\n' trust/approvers trust/authors
  fi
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
  plan=$(plan_on_main "$slug")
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

# Print the principals main's trust lists let author a commit made at STAMP (epoch seconds);
# fail when main has none. Validity follows OpenSSH: option names in any case, times as
# YYYYMMDD[HHMM[SS]] in local time or UTC with a Z suffix, valid-after through valid-before.
authors_at() {
  local utc loc
  TZ=UTC0 printf -v utc '%(%Y%m%d%H%M%S)T' "$1"
  printf -v loc '%(%Y%m%d%H%M%S)T' "$1"
  main_trust authors | awk -v utc="$utc" -v loc="$loc" '
    function at(name,   v) {
      if (!match(tolower($0), "[[:space:],]" name "=\"?[0-9]+z?")) return ""
      v = substr($0, RSTART, RLENGTH)
      sub(/^[^=]*="?/, "", v)
      now = v ~ /[zZ]$/ ? utc : loc
      sub(/[zZ]$/, "", v)
      return substr(v "000000", 1, 14)
    }
    /^#/ || !NF { next }
    { a = at("valid-after"); if (a != "" && now < a) next }
    { b = at("valid-before"); if (b != "" && now > b) next }
    { n = split($1, p, ","); for (i = 1; i <= n; i++) print p[i] }'
}

# The author must be a principal in main's trust lists (an approver is also an author), so a
# global identity (for example a work address) never enters history. Validity is judged at the
# commit's date: a retired line's older signatures still verify, but it authors nothing new.
require_author() { # EMAIL STAMP
  local lists principals
  lists=$(trust_names authors)
  principals=$(authors_at "$2") ||
    refuse "the commit" "there is no $lists on main, so no author can be checked" "the owner commits the trust lists on main" owner
  grep -Fxq -- "$1" <<<"$principals" ||
    refuse "the commit" "author $1 is not in $lists" "ask the owner to add $1 to $(trust_files authors | tail -n1) through a plan" owner
}

# git exports --author to the hook's environment.
cmd_check_author() {
  local author ident stamp
  author=$(git var GIT_AUTHOR_IDENT | sed -E 's/.*<([^>]*)>.*/\1/')
  ident=$(git var GIT_COMMITTER_IDENT)
  read -r stamp _ <<<"${ident##*>}"
  require_author "$author" "$stamp"
}

cmd_check() {
  local b
  b=$(branch)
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
  issue=$(plan_on_main "$slug" | field '.issue')
  # Fixed settings: outside any repository and without system, global or -c configuration, no
  # trailer alias or per-key setting can rename or suppress what is read or added.
  local trailers=(env -u GIT_CONFIG_PARAMETERS -u GIT_CONFIG_COUNT GIT_CONFIG_NOSYSTEM=1
    GIT_CONFIG_GLOBAL=/dev/null GIT_DIR=/nonexistent git -c trailer.separators=: interpret-trailers --no-divider)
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
  local slug=${1:?usage: plan.sh approve SLUG} key
  # git's own signing-key setting, unless PLAN_SIGNING_KEY overrides it for this run.
  key=${PLAN_SIGNING_KEY:-$(git config --get user.signingkey || true)}
  key=${key/#\~/$HOME}
  local file="plans/$slug.md"
  [[ $(branch) == main ]] || refuse "the approval" "the checkout is on '$(branch)', not main" "git switch main" owner
  [[ -f $file ]] || refuse "the approval" "there is no $file" "commit the plan on main first" owner
  # Only the plan itself may differ from HEAD, so the signed commit approves nothing else.
  if {
    git diff --name-only
    git diff --cached --name-only
  } | grep -vxF -- "$file" | grep -q .; then
    refuse "the approval" "only $file may have changes" "commit or stash the other changes" owner
  fi
  [[ -n $key && -r $key ]] ||
    refuse "the approval" "there is no readable signing key" "set user.signingkey in this repository (or PLAN_SIGNING_KEY)" owner
  local saved staged
  saved=$(cat "$file" && echo .)
  staged=$(git ls-files -s -- "$file")
  set_status "$slug" "approved"
  git -c gpg.format=ssh -c user.signingkey="$key" commit -S -m "docs(plans): approve $slug" -- "$file"
  # A refused signature leaves main, the index and the plan as they were.
  if ! (require_signed_approval "$slug"); then
    git reset -q HEAD~
    git update-index --index-info <<<"$staged"
    printf '%s' "${saved%.}" >"$file"
    refuse "the approval" "the signature does not verify against $(trust_names approvers) on main, so main is unchanged" \
      "sign with a key listed there" owner
  fi
  echo "approved: $file (signed)"
}

# Rebase TIP of plan/SLUG onto BASE in a temporary detached worktree, leaving the branch where it
# is, then run the verify commands of the approved PLAN there, in order, stopping at the first
# failure. Sets REBASED to the verified commit.
rebase_and_verify() {
  local slug=$1 plan=$2 base=$3 tip=$4 tmp n i cmd rc
  [[ $(field '.verify | type' <<<"$plan") == '!!seq' &&
  $(field '[.verify[] | select(type != "!!str")] | length' <<<"$plan") == 0 ]] ||
    refuse "the merge" "verify: in plans/$slug.md on main is not a list of commands" "list each command as one string" owner
  tmp=$(mktemp -d)
  git worktree add --quiet --detach "$tmp/wt" "$tip"
  if ! git -C "$tmp/wt" rebase --quiet "$base"; then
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
    (cd "$tmp/wt" && env -u MAKEFLAGS -u MFLAGS -u MAKELEVEL -u CONFIRM -u P -u OPEN -u FILE bash -c "$cmd") </dev/null || rc=$?
    if ((rc)); then
      git worktree remove --force "$tmp/wt"
      refuse "the merge" "verify command '$cmd' failed with exit status $rc (output above), so main is unchanged" \
        "have plan/$slug fixed, then make merge again" owner
    fi
  done
  git worktree remove --force "$tmp/wt"
}

# Succeed when worktree WT is rebasing REF, which leaves it detached.
rebasing() {
  local state path
  for state in rebase-merge rebase-apply; do
    path=$(git -C "$1" rev-parse --path-format=absolute --git-path "$state/head-name") || die "cannot read the rebase state of $1"
    [[ -f $path && $(<"$path") == "$2" ]] && return 0
  done
  return 1
}

# Move plan/SLUG from OLD to the verified NEW only if it is still at OLD, and only while every
# worktree using it is clean; a checked-out one follows. The note on OLD is carried over.
advance_branch() {
  local slug=$1 old=$2 new=$3 ref=refs/heads/plan/$1 wt head checked="" note
  while IFS=$'\t' read -r wt head; do
    # A worktree deleted by hand stays listed until pruned; only its branch can be read then.
    [[ $head == "$ref" ]] || { [[ -d $wt ]] && rebasing "$wt" "$ref"; } || continue
    ! rebase_in_progress "$wt" ||
      refuse "the merge" "$wt has a rebase in progress, so main is unchanged" "the owner finishes or aborts the rebase there" owner
    [[ -z $(git -C "$wt" status --porcelain --untracked-files=no) ]] ||
      refuse "the merge" "$wt has uncommitted changes on plan/$slug, so main is unchanged" "the owner commits or stashes them there" owner
    checked=$wt
  done < <(git worktree list --porcelain | awk '/^worktree /{w=substr($0,10)} /^branch /{b=substr($0,8)} /^$/{print w "\t" b; b=""}')
  git update-ref "$ref" "$new" "$old" 2>/dev/null ||
    refuse "the merge" "plan/$slug moved since it was read, so main is unchanged" "check the branch, then make merge again" owner
  # HEAD already names NEW there, so reset --keep would see nothing to do; a two-tree read-tree
  # moves the clean index and files from OLD to NEW instead.
  [[ -z $checked ]] || git -C "$checked" read-tree -m -u "$old" "$new" ||
    die "plan/$slug moved, but its worktree $checked could not follow; run git reset --hard there"
  if note=$(git notes --ref=koryph show "$old" 2>/dev/null); then
    printf 'carried from %s by the rebase in make merge\n\n%s\n' "${old:0:12}" "$note" |
      git notes --ref=koryph add --force --file=- "$new"
  fi
}

# Every commit lands on main, so every commit's files must fit the plan, not just the net diff.
check_commits() {
  local slug=$1 range=$2 email stamp
  local -a paths
  read_paths paths git log --format= --name-only -z --no-renames "$range"
  printf '%s\0' "${paths[@]}" | check_paths "$slug"
  # Hooks do not run for every way in (git am runs no pre-commit), so recheck each author.
  while read -r email stamp; do require_author "$email" "$stamp"; done < <(git log --format='%ae %ct' "$range")
}

cmd_merge() {
  local slug=${1:?usage: plan.sh merge SLUG} base tip fork plan REBASED
  require_clean_main "the merge"
  tip=$(git rev-parse --verify --quiet "refs/heads/plan/$slug^{commit}") ||
    refuse "the merge" "there is no branch plan/$slug" "name an existing plan branch (P=<slug>)" owner
  base=$(git rev-parse --verify "$MAIN^{commit}")
  fork=$(git merge-base "$base" "$tip") || refuse "the merge" "plan/$slug shares no history with main" "branch it from main" owner
  # Checked before anything of the branch runs, and before a rebase could drop a merge commit.
  check_commits "$slug" "$fork..$tip"
  linear "$fork..$tip" || refuse "the merge" "plan/$slug contains merge commits" "rebase it onto main" owner
  # Verification ran against the branch's base. If main has moved since, the result proves
  # nothing about the combined code: rebase, verify again, and check the rewritten commits.
  if [[ $fork != "$base" ]]; then
    plan=$(approved_plan "$slug")
    rebase_and_verify "$slug" "$plan" "$base" "$tip"
    check_commits "$slug" "$base..$REBASED"
    linear "$base..$REBASED" || refuse "the merge" "plan/$slug contains merge commits" "rebase it onto main" owner
    advance_branch "$slug" "$tip" "$REBASED"
    tip=$REBASED
  fi
  "$(dirname "${BASH_SOURCE[0]}")/review.sh" card "$slug" "" "$tip" "$base"
  git --no-pager diff --stat "$base...$tip"
  confirmed "the merge" "$tip" "Fast-forward main to plan/$slug?"
  [[ $(git rev-parse --verify "$MAIN^{commit}") == "$base" &&
  $(git rev-parse --verify --quiet "refs/heads/plan/$slug^{commit}") == "$tip" ]] ||
    refuse "the merge" "main or plan/$slug moved after the card was printed, so nothing was done" "make merge P=$slug again" owner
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
# The owner's commands need the pinned tools; IN_NIX_SHELL is how the dev shell says it is one.
case ${1:-} in
  approve | merge | push) [[ -n ${IN_NIX_SHELL:-} ]] ||
    refuse "make $1" "it was run outside the dev shell" "nix develop --command make $1" owner ;;
esac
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
