#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# The review card of a plan branch and the views of its change. See docs/user/review.md.
#
#   review.sh card SLUG [term|worktree] [TIP MAIN]   print the card, then open a view (make review);
#                                         make merge passes the commits it pinned as TIP and MAIN
#   review.sh note SLUG FILE              attach FILE as the note on the branch tip (make review-note)
#   review.sh done SLUG                   remove the review worktree (make review-done)
#
# The card reads only, and every number on it comes from git; the note is shown as a claim.
set -euo pipefail
here=$(CDPATH='' cd -- "$(dirname "$0")" && pwd)
# shellcheck source=assets/scripts/plan.sh
. "$here/plan.sh"
LIB_PREFIX=review
NOTES=refs/notes/koryph
# Installed files change with a koryph release, not with the plan.
INSTALLED=':(exclude).koryph'

# Print plan/SLUG's tip.
tip_of() {
  [[ -n $1 ]] || refuse "the review" "no plan was named" "name one with P=<slug>" you
  git rev-parse --verify --quiet "refs/heads/plan/$1^{commit}" ||
    refuse "the review" "there is no branch plan/$1" "name an existing plan branch (P=<slug>)" you
}

# The review worktree lives in the git directory, where nothing is committed or formatted.
review_dir() {
  local common
  common=$(git rev-parse --path-format=absolute --git-common-dir) || die "cannot find the git directory"
  echo "$common/koryph-review/$1"
}

# Print the lines BASE..TIP adds under a "Known limits" heading of any level, down to the next
# heading of that level or higher. The whole new file is context, so the heading above an added
# line is always in view.
added_limits() {
  git diff --no-color --no-ext-diff --no-textconv --no-renames --unified=1000000 "$1" "$2" -- . "$INSTALLED" |
    awk '
      /^diff --git / { hunk = 0; level = 0; next }
      !hunk && /^\+\+\+ b\// { file = substr($0, 7); next }
      /^@@ / { hunk = 1; next }
      !hunk || !/^[ +]/ { next }
      { line = substr($0, 2) }
      line ~ /^#+[ \t]/ && (!level || match(line, /[^#]/) - 1 <= level) {
        n = match(line, /[^#]/) - 1
        title = tolower(substr(line, n + 1))
        gsub(/^[ \t]+|[ \t#]+$/, "", title)
        level = title == "known limits" ? n : 0
        next
      }
      /^\+/ && level && line ~ /[^[:space:]]/ { print "  " file ": " line }'
}

cmd_card() {
  local slug=$1 tip=$2 main=$3 plan base stat added removed ratio note
  plan=$(plan_on_main "$slug")
  base=$(git merge-base "$main" "$tip") || die "plan/$slug shares no history with main"

  stat=$(git diff --numstat --no-renames "$base" "$tip" -- . "$INSTALLED") || die "cannot diff plan/$slug"
  # Binary files show - for their lines, which counts as 0.
  read -r added removed < <(awk '{ a += $1; r += $2 } END { print a + 0, r + 0 }' <<<"$stat")
  ratio=$(field '.size // ""' <<<"$plan")
  if [[ $ratio =~ ^[1-9][0-9]*$ ]]; then
    ratio=$(awk -v t=$((added + removed)) -v s="$ratio" 'BEGIN { printf "%.2fx of the expected %d", t / s, s }')
  else
    ratio="plans/$slug.md states no size"
  fi
  echo "plan/$slug against main; every line but the claims comes from git"
  echo "size     $((added + removed)) lines (+$added -$removed), $ratio; installed .koryph/ files left out"

  local globs_text path mark
  local -a globs=() files
  globs_text=$(field '.files[]' <<<"$plan")
  [[ -z $globs_text ]] || mapfile -t globs <<<"$globs_text"
  read_paths files git diff --name-only -z --no-renames "$base" "$tip"
  echo "files    in: inside the files: of plans/$slug.md on main; OUT: outside"
  for path in "${files[@]}"; do
    mark=OUT
    ((${#globs[@]} == 0)) || ! matches "$path" "${globs[@]}" || mark=in
    printf '  %-4s %s\n' "$mark" "$path"
  done

  echo "commits"
  git --no-pager log --abbrev=12 --format='  %h %s' "$base..$tip"

  local limits
  limits=$(added_limits "$base" "$tip") || die "cannot diff plan/$slug"
  echo "limits   lines added under a \"Known limits\" heading in any file (others are not seen)"
  echo "${limits:-  none}"

  if [[ $base == "$main" ]]; then
    echo "rebase   none needed: plan/$slug is on top of main"
  else
    echo "rebase   main has moved: make merge rebases plan/$slug and runs the plan's verify commands first"
  fi

  # Control characters could move the cursor or rewrite the card's other lines on a terminal.
  if note=$(git notes --ref="$NOTES" show "$tip" 2>/dev/null | tr -d '\000-\010\013-\037\177'); then
    echo "claims   the implementer's note on ${tip:0:12}, not checked by koryph:"
    echo "  ${note//$'\n'/$'\n'  }"
  else
    echo "claims   none: no note on ${tip:0:12} (make review-note P=$slug FILE=<path>)"
  fi

  if [[ $base == "$main" ]]; then
    echo "approve  plans/$slug.md at ${tip:0:12}: make merge P=$slug, or with CONFIRM=${tip:0:12}"
  else
    echo "approve  plans/$slug.md at ${tip:0:12}: make merge P=$slug; the rebase gives a new id to confirm"
  fi
}

view_term() {
  if command -v delta >/dev/null; then
    git --no-pager diff --no-color --no-ext-diff "$2...$1" | delta --side-by-side
  else
    echo "koryph review: delta not found, so this is plain git diff; the dev shell has delta" >&2
    git diff --no-ext-diff "$2...$1"
  fi
}

remove_review() {
  [[ ! -e $1 ]] || git worktree remove --force "$1" || die "cannot remove the review worktree $1"
}

# The branch's commits become one staged change against the merge base: exactly what the merge adds.
view_worktree() {
  local slug=$1 tip=$2 main=$3 dir base
  dir=$(review_dir "$slug")
  remove_review "$dir"
  base=$(git merge-base "$main" "$tip") || die "plan/$slug shares no history with main"
  # --force: a review worktree deleted by hand is still registered.
  git worktree add --quiet --force --detach "$dir" "$tip"
  git -C "$dir" reset --quiet --soft "$base"
  echo "review worktree: $dir (the change is staged; make review-done P=$slug removes it)"
}

cmd_note() {
  local slug=$1 file=$2 tip
  tip=$(tip_of "$slug")
  [[ -n $file && -f $file && -r $file ]] ||
    refuse "the note" "FILE='$file' is not a readable file" "name the Markdown file to attach (FILE=<path>)" you
  git notes --ref="$NOTES" add --force --file="$file" "$tip"
  echo "note attached to plan/$slug at ${tip:0:12}"
}

cmd_done() {
  [[ -n $1 ]] || refuse "the review" "no plan was named" "name one with P=<slug>" you
  local dir
  dir=$(review_dir "$1")
  if [[ -e $dir ]]; then
    remove_review "$dir"
    echo "removed the review worktree of plan/$1"
  else
    echo "plan/$1 has no review worktree"
  fi
}

require git yq awk sed
# The slug becomes a ref and a path, so it may not climb out of either.
[[ -z ${2:-} || (${2:-} =~ ^[a-z0-9][a-z0-9.-]*$ && ${2:-} != *..*) ]] ||
  refuse "the review" "P='${2:-}' is not a plan name" "name a plan by its slug (lowercase letters, digits, dots and dashes)" you
case ${1:-} in
  card)
    # Resolved once, so the card and its view show the same commits.
    tip=${4:-$(tip_of "${2:-}")}
    main=${5:-$(git rev-parse --verify "$MAIN^{commit}")} || die "cannot read main"
    case ${3:-} in
      '' | term | worktree) ;;
      *) refuse "the review" "OPEN='$3' is not a view" "use OPEN=term or OPEN=worktree, or leave it out" you ;;
    esac
    cmd_card "$2" "$tip" "$main"
    case ${3:-} in
      term) view_term "$tip" "$main" ;;
      worktree) view_worktree "$2" "$tip" "$main" ;;
    esac
    ;;
  note) cmd_note "${2:-}" "${3:-}" ;;
  done) cmd_done "${2:-}" ;;
  *) refuse "the command" "'${1:-}' is not a review.sh command" "use card SLUG [term|worktree], note SLUG FILE or done SLUG" you ;;
esac
