#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# The shared workflow's guard rails, exercised end to end in a throwaway clone with throwaway
# SSH keys and local bare remotes: never the real key, never a real remote. The clone is set up
# as a project with this working tree's assets/ installed in .koryph/, so a test can fail before
# its fix is written.
#   make test-workflow
# shellcheck disable=SC2016 # single-quoted checks are evaluated by the bash -c they are passed to
set -euo pipefail

# Only the dev shell's own tools: a script that reaches for a host tool fails alike on every host.
nix_path=()
IFS=: read -ra entries <<<"$PATH"
for p in "${entries[@]}"; do [[ $p != /nix/store/* ]] || nix_path+=("$p"); done
PATH=$(
  IFS=:
  echo "${nix_path[*]}"
)
command -v git >/dev/null || {
  echo "ABORT run inside the dev shell (direnv or nix develop)"
  exit 2
}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
# A setup step that fails would make later results meaningless, so it stops the suite.
trap 'echo "ABORT setup failed at line $LINENO"; exit 2' ERR

# The owner's git settings (signing, hooks, aliases), global or passed by -c, must not change
# outcomes.
: >"$work/gitconfig"
unset GIT_CONFIG_COUNT GIT_CONFIG_PARAMETERS
export GIT_CONFIG_GLOBAL=$work/gitconfig GIT_CONFIG_NOSYSTEM=1
src=$(git rev-parse --show-toplevel)

pass=0 fail=0
ok() {
  echo "PASS  $*"
  pass=$((pass + 1))
}
no() {
  echo "FAIL  $*"
  fail=$((fail + 1))
}
expect_ok() { # description command...
  local d=$1
  shift
  if "$@" >"$work/out" 2>&1; then ok "$d"; else
    no "$d"
    sed 's/^/      /' "$work/out"
  fi
}
failed_for() { # description reason-pattern form-pattern command...: must fail, for that reason, in that form
  local d=$1 why=$2 form=$3
  shift 3
  if "$@" >"$work/out" 2>&1; then
    no "$d (was allowed)"
    return
  fi
  if ! grep -qE -- "$why" "$work/out"; then
    no "$d (failed, but not with /$why/)"
  elif ! grep -qE -- "$form" "$work/out"; then
    no "$d (failed, but not in the form /$form/)"
  else
    ok "$d"
    return
  fi
  sed 's/^/      /' "$work/out"
}
# Every refusal says what to do next and who does it.
refusal='^koryph [a-z-]+: refused [^:]+: .+\. Next: .+ \((owner|you)\)$'
expect_fail() { # description reason-pattern command...: refused, for that reason, in the refusal form
  failed_for "$1" "$2" "$refusal" "${@:3}"
}
expect_error() { # description reason-pattern command...: fails for that reason, but is no refusal (a finding, a crash)
  failed_for "$1" "$2" "" "${@:3}"
}
short() { git rev-parse "$1" | cut -c1-12; } # the token make merge and make push print

# --- set up: a project whose main has this working tree's assets installed -------------
git clone -q "$src" "$work/r"
cd "$work/r"
git switch -q -C main
git remote remove origin
rm -rf assets scripts .githooks .koryph .claude koryph.toml # no koryph.toml: the defaults
cp -R "$src/assets" .koryph
cp -R "$src/.claude" .claude
echo "include .koryph/workflow.mk" >Makefile
git config core.hooksPath .koryph/hooks
git config user.name test
git config user.email test@example.com # the throwaway key's principal, so the author check passes
for k in key other1 other2 stranger author; do ssh-keygen -q -t ed25519 -N "" -C "$k" -f "$work/$k"; done
signer() { echo "$1 $(cut -d' ' -f1,2 "$work/$2.pub")"; } # principals key-name: one list line
rm -rf trust allowed_signers
mkdir trust
# Several approvers, ours last, one principal that looks like a key type: approval must still work.
{
  echo "# approvers"
  signer ssh-bot@example.com other1
  signer a@example.com,b@example.com other2
  signer test@example.com key
} >trust/approvers
{
  echo "# authors"
  signer dev@example.com author
} >trust/authors
mkdir -p docs/user
git add -A
git commit -q --no-verify -m "test: working-tree workflow and throwaway keys" # setup only
base=$(git rev-parse HEAD)
export PLAN_SIGNING_KEY=$work/key

plan() { # slug status [issue]
  printf -- '---\nissue: %s\nspec: none\nstatus: %s\nfiles:\n  - docs/user/*\nverify: []\n---\n\n# %s\n' "${3:-none}" "$2" "$1" >"plans/$1.md"
}
approved_plan() { # slug [issue]: a draft committed on main, then a signed approval
  plan "$1" draft "${2:-none}"
  git add "plans/$1.md"
  git commit -q -m "docs(plans): add $1"
  make -s approve P="$1" >/dev/null
}
clean_main() {
  git switch -q -f main
  git reset -q --hard
  git clean -fdq
}
# Every section starts here: main at the setup commit, no branch, tag or remote left behind.
fresh() {
  clean_main
  git reset -q --hard "$base"
  local ref r
  for ref in $(git for-each-ref --format='%(refname)' refs/heads refs/tags refs/notes); do
    [[ $ref == refs/heads/main ]] || git update-ref -d "$ref"
  done
  for r in $(git remote); do git remote remove "$r"; done
}

# --- 1. Conventional Commits ----------------------------------------------------------
fresh
echo "x" >docs/user/a.md
git add docs/user/a.md
expect_fail "commit-msg refuses a non-conventional subject" "Conventional Commits" git commit -q -m "added a file"
expect_ok "commit-msg accepts docs(user): ..." git commit -q -m "docs(user): add a"
printf '# a comment only\n# ------------------------ >8 ------------------------\ndocs(user): a line of the diff\n' >"$work/msg"
expect_fail "commit-msg takes no subject from below the git commit -v cut line" "Conventional Commits" \
  .koryph/hooks/commit-msg "$work/msg"

# --- 2. unsigned approval is refused ---------------------------------------------------
fresh
plan n approved
git add plans/n.md
git commit -q -m "docs(plans): add n unsigned"
git switch -q -c plan/n
echo "n" >docs/user/n.md
git add docs/user/n.md
expect_fail "scope guard refuses work under an unsigned approval" "not signed" git commit -q -m "docs(user): add n"

# --- 3. signed approval is accepted ------------------------------------------------------
fresh
plan t draft
git add plans/t.md
git commit -q -m "docs(plans): add t"
expect_ok "make approve signs the approval" make -s approve P=t
expect_ok "approval commit verifies as G" bash -c "[[ \$(git -c gpg.ssh.allowedSignersFile=trust/approvers log -1 --format=%G?) == G ]]"
git switch -q -c plan/t
echo "t" >docs/user/t.md
git add docs/user/t.md
expect_ok "scope guard accepts work under a signed approval" git commit -q -m "docs(user): add t"
echo "x" >>Makefile
git add Makefile
expect_fail "scope guard still refuses files outside the plan" "Makefile is outside" git commit -q -m "build: touch makefile"

# --- 4. make approve: only a key in trust/approvers approves -----------------------------
fresh
plan k draft
git add plans/k.md
git commit -q -m "docs(plans): add k"
draft=$(git rev-parse HEAD)
expect_fail "approval signed by an unlisted SSH key is refused" "not signed by a key in trust/approvers" \
  env PLAN_SIGNING_KEY="$work/stranger" make -s approve P=k
expect_fail "approval signed by a key only in trust/authors is refused" "not signed by a key in trust/approvers" \
  env PLAN_SIGNING_KEY="$work/author" make -s approve P=k
expect_ok "a refused approval leaves main, the index and the plan unchanged" bash -c '[[ $(git rev-parse HEAD) == "$0" ]] &&
  git diff --quiet HEAD && make -s plan-status | grep -qx "draft *plans/k.md"' "$draft"

# --- 5. make merge fast-forwards only the confirmed commit -------------------------------
fresh
approved_plan c
git switch -q -c plan/c
echo "c" >docs/user/c.md
git add docs/user/c.md
git commit -q -m "docs(user): add c"
git switch -q main
expect_fail "make merge with the plan name as CONFIRM refuses" "does not match" make -s merge P=c CONFIRM=c
seen=$(short plan/c)
git switch -q plan/c
echo "late" >docs/user/late.md
git add docs/user/late.md
git commit -q -m "docs(user): change after review"
git switch -q main
expect_fail "make merge refuses a branch that moved after it was confirmed" "does not match" \
  make -s merge P=c CONFIRM="$seen"
expect_ok "make merge fast-forwards (CONFIRM may be longer than 12)" make -s merge P=c CONFIRM="$(git rev-parse plan/c | cut -c1-16)"
expect_ok "no merge commits on main (from make merge)" bash -c '[[ -z $(git rev-list --merges main) ]]'
expect_ok "plan c marked done" bash -c '[[ $(yq --front-matter=extract .status plans/c.md) == done ]]'
echo "#" >>Makefile
git add Makefile
git show HEAD:Makefile >Makefile
expect_fail "make merge refuses a staged change the working tree undoes" "changes in Makefile" make -s merge P=c CONFIRM=x
git reset -q --hard

# --- 6. a branch behind main is rebased, verified and merged in one run ----------------
verify_plan() { # slug command...: an approved plan whose verify: lists the commands
  plan "$1" draft
  V=$(printf '%s\n' "${@:2}") yq --front-matter=process -i '.verify = (strenv(V) | split("\n"))' "plans/$1.md"
  git add "plans/$1.md"
  git commit -q -m "docs(plans): add $1"
  make -s approve P="$1" >/dev/null
}
behind() { # slug: plan/slug adds docs/user/slug.md, then main moves on
  git switch -q -c "plan/$1"
  echo "$1" >"docs/user/$1.md"
  git add "docs/user/$1.md"
  git commit -q -m "docs(user): add $1"
  git switch -q main
  echo "more" >>docs/user/a.md
  git add docs/user/a.md
  git commit -q -m "docs(user): extend a"
}
# A pinned committer date makes the rebase reproducible, so the test knows the tip to confirm.
pinned=(env GIT_COMMITTER_DATE=2026-01-01T00:00:00Z)
rebased() { # branch: its short tip once rebased onto main
  git worktree add -q --detach "$work/predict" "$1"
  "${pinned[@]}" git -C "$work/predict" rebase -q main
  short "$(git -C "$work/predict" rev-parse HEAD)"
  git worktree remove -f "$work/predict"
}
fresh
# Each passes only in the rebased branch: it has the branch's file and main's latest change.
verify_plan u 'test -f docs/user/u.md' 'grep -q more docs/user/a.md' 'test -z "${P+x}${OPEN+x}${FILE+x}${CONFIRM+x}"'
behind u
old=$(short plan/u)
printf 'verify: passed\n' >"$work/note.md"
make -s review-note P=u FILE="$work/note.md" >/dev/null
expect_ok "a behind branch whose verify commands pass merges in one run" \
  "${pinned[@]}" make -s merge P=u CONFIRM="$(rebased plan/u)" OPEN=x FILE=y
cp "$work/out" "$work/merge"
expect_ok "it ran each verify command, showing it" \
  bash -c 'grep -qx "verify: test -f docs/user/u.md" "$0" && grep -qx "verify: grep -q more docs/user/a.md" "$0"' "$work/merge"
expect_ok "main is at the rebased tip, marked done" bash -c '[[ $(git rev-parse main~1) == $(git rev-parse plan/u) &&
  $(yq --front-matter=extract .status plans/u.md) == done ]]'
expect_ok "the note follows the verified rebase, naming the commit it was written for" \
  bash -c 'git notes --ref=koryph show plan/u | grep -q "^carried from $0 " &&
  git notes --ref=koryph show plan/u | grep -qx "verify: passed"' "$old"

fresh
verify_plan s 'test -n ok'
behind s
old=$(short plan/s)
main=$(git rev-parse main)
expect_fail "a CONFIRM naming the tip before the rebase is refused" "CONFIRM='$old' does not match" \
  make -s merge P=s CONFIRM="$old"
expect_ok "main did not move" bash -c '[[ $(git rev-parse main) == "$0" ]]' "$main"

fresh
verify_plan f 'test -n ok' 'echo the failure; false' 'echo third'
behind f
main=$(git rev-parse main) tip=$(git rev-parse plan/f)
expect_fail "a failing verify command stops the merge, naming it" "verify command 'echo the failure; false' failed" \
  make -s merge P=f CONFIRM=x
cp "$work/out" "$work/merge"
expect_ok "with its output, and runs no later command" \
  bash -c 'grep -qx "the failure" "$0" && ! grep -q "verify: echo third" "$0"' "$work/merge"
expect_ok "main and the branch did not move, and the temporary worktree is gone" \
  bash -c '[[ $(git rev-parse main) == "$0" && $(git rev-parse plan/f) == "$1" && $(git worktree list | wc -l) == 1 ]]' \
  "$main" "$tip"
expect_fail "a retry with the rebased id verifies again" "verify command 'echo the failure; false' failed" \
  "${pinned[@]}" make -s merge P=f CONFIRM="$(rebased plan/f)"
expect_ok "and main still did not move" bash -c '[[ $(git rev-parse main) == "$0" ]]' "$main"

fresh
verify_plan m 'test -n ok'
behind m
git switch -q plan/m
git merge -q -m "chore(plans): merge main" main
git switch -q main
echo "again" >>docs/user/a.md
git commit -q -am "docs(user): extend a again"
tip=$(git rev-parse plan/m)
expect_fail "a behind branch with a merge commit is refused before the rebase drops it" "contains merge commits" \
  make -s merge P=m CONFIRM=x
expect_ok "and the branch did not move" bash -c '[[ $(git rev-parse plan/m) == "$0" ]]' "$tip"

fresh
verify_plan c 'git update-ref refs/heads/plan/c main'
behind c
main=$(git rev-parse main)
expect_fail "a branch that moves during verification is refused" "plan/c moved" \
  "${pinned[@]}" make -s merge P=c CONFIRM="$(rebased plan/c)"
expect_ok "and main did not move" bash -c '[[ $(git rev-parse main) == "$0" ]]' "$main"

fresh
plan b draft
# One entry over two lines, run in one shell: the second line runs in docs/user.
yq --front-matter=process -i '.verify = ["cd docs/user\ntest -f b.md"]' plans/b.md
git add plans/b.md
git commit -q -m "docs(plans): add b"
make -s approve P=b >/dev/null
behind b
expect_ok "a verify entry of several lines runs in one shell" \
  "${pinned[@]}" make -s merge P=b CONFIRM="$(rebased plan/b)"
fresh
plan e draft
yq --front-matter=process -i '.verify = "test -n ok"' plans/e.md
git add plans/e.md
git commit -q -m "docs(plans): add e"
make -s approve P=e >/dev/null
behind e
expect_fail "a verify: that is not a list of commands is refused" "not a list of commands" make -s merge P=e CONFIRM=x

# --- 7. a failed done step leaves main fast-forwarded and clean -------------------------
fresh
approved_plan d
git switch -q -c plan/d
echo "d" >docs/user/d.md
git add docs/user/d.md
git commit -q -m "docs(user): add d"
git switch -q main
mkdir -p "$work/bin" # a yq that fails only when editing in place, to fail the done step
# It also empties the file first, as a crash mid-write would.
printf '#!/usr/bin/env bash\nfor a; do [[ $a == -i ]] && { : >"${@: -1}"; exit 73; }; done\nexec %q "$@"\n' "$(command -v yq)" >"$work/bin/yq"
chmod +x "$work/bin/yq"
expect_error "make merge reports a failed done step" "marking it done failed.*Next: make doctor" \
  env PATH="$work/bin:$PATH" make -s merge P=d CONFIRM="$(short plan/d)"
expect_ok "main is at the confirmed tip" bash -c '[[ $(git rev-parse main) == $(git rev-parse plan/d) ]]'
expect_ok "the index and working tree are clean" bash -c 'git diff --quiet && git diff --cached --quiet'
expect_ok "the plan on main is intact, still approved" bash -c '[[ $(yq --front-matter=extract .status plans/d.md) == approved ]]'

# --- 8. scope guard: a rename cannot hide a protected file -------------------------------
fresh
approved_plan r
git switch -q -c plan/r
git mv trust/approvers docs/user/moved
expect_fail "scope guard sees the source of a rename" "trust/approvers is outside" git commit -q -m "docs(user): move signers"

# --- 9. scope guard: a missing trust file fails closed -----------------------------------
fresh
approved_plan m
git rm -q trust/approvers
git commit -q --no-verify -m "test: drop approvers" # setup only
git switch -q -c plan/m
echo "m" >docs/user/m.md
git add docs/user/m.md
expect_fail "no trust/approvers on main: work is refused" "no trust/approvers on main" git commit -q -m "docs(user): add m"
git switch -q main
git rm -q -r trust
git commit -q --no-verify -m "test: drop trust" # setup only
expect_fail "no trust/ and no allowed_signers on main: no author is accepted" "no allowed_signers on main" \
  git commit -q --allow-empty -m "docs(user): empty"

# --- 10. policy reads: a tag named main does not replace the branch ----------------------
fresh
approved_plan g
git tag main "$base" # the setup commit, before the plan
git switch -q -c plan/g
echo "g" >docs/user/g.md
git add docs/user/g.md
expect_ok "policy reads use the main branch, not a main tag" git commit -q -m "docs(user): add g"
git switch -q main
echo "g" >docs/user/g-main.md
git add docs/user/g-main.md
expect_ok "with a main tag, committing on the main branch still works" git commit -q -m "docs(user): add g on main"

# --- 11. make merge checks every commit on the branch, not the net diff -----------------
fresh
approved_plan w
git switch -q -c plan/w
echo "w" >docs/user/w.md
git add docs/user/w.md
git commit -q -m "docs(user): add w"
echo "#" >>Makefile
git add Makefile
git commit -q --no-verify -m "build: sneak" # setup only
git revert --no-commit HEAD
git commit -q --no-verify -m "build: unsneak" # setup only
git switch -q main
expect_fail "make merge refuses an out-of-scope commit even when reverted" "Makefile is outside" \
  make -s merge P=w CONFIRM="$(short plan/w)"

# --- 12. make approve commits only the plan ----------------------------------------------
fresh
plan a draft
git add plans/a.md
git commit -q -m "docs(plans): add a"
echo "x" >plans/aXmd
git add plans/aXmd
expect_fail "make approve refuses when anything else is staged" "only plans/a.md may have changes" make -s approve P=a
expect_ok "nothing but the plan was committed" bash -c 'files=$(git show --name-only --format= HEAD) && ! grep -qx plans/aXmd <<<"$files"'
git rm -q --cached plans/aXmd
printf '\nedit\n' >>plans/a.md
git add plans/a.md
staged=$(git ls-files -s plans/a.md)
expect_fail "a refused approval with a staged plan edit" "not signed by a key in trust/approvers" \
  env PLAN_SIGNING_KEY="$work/stranger" make -s approve P=a
expect_ok "keeps the edit staged and the file unchanged" \
  bash -c '[[ $(git ls-files -s plans/a.md) == "$0" ]] && git diff --quiet plans/a.md' "$staged"

# --- 13. check-range: a range git cannot walk is not "linear" ----------------------------
fresh
expect_fail "check-range refuses a range git cannot walk" "no commit" \
  .koryph/scripts/plan.sh check-range "" 0000000000000000000000000000000000000000

# --- 14. commit-msg: Plan and Issue trailers come from the branch's plan -----------------
# Once for a plan without an issue, once for a plan that names one.
for issue in none kv-1; do
  fresh
  approved_plan x "$issue"
  git switch -q -c plan/x
  echo "x" >docs/user/x.md
  git add docs/user/x.md
  printf 'docs(user): add x\n\nplan:\tplans/earlier.md\n' >"$work/msg"
  expect_fail "[$issue] a Plan trailer that disagrees with the branch is refused, in any spelling" "come from the branch" \
    git commit -q -F "$work/msg"
  if [[ $issue != none ]]; then
    printf 'docs(user): add x\n\nIssue: kv-2\n' >"$work/msg"
    expect_fail "[$issue] an Issue trailer that disagrees with the plan is refused" "come from the branch" \
      git commit -q -F "$work/msg"
  fi
  # The hook's settings win over the clone's, including per-key ones and a renaming alias.
  git config trailer.ifMissing doNothing
  git config trailer.plan.key "Workflow-Plan: "
  git config trailer.plan.ifMissing doNothing
  git config trailer.issue.ifMissing doNothing
  printf 'docs(user): add x\n\nbody\n\nReviewed-by: Alice\n' >"$work/msg"
  expect_ok "[$issue] a missing Plan trailer is added" git commit -q -F "$work/msg"
  git config --remove-section trailer.plan
  git config --remove-section trailer.issue
  git config --unset trailer.ifMissing
  expect_ok "[$issue] it names the branch's plan" bash -c 'git log -1 --format="%(trailers:only)" | grep -qx "Plan: plans/x.md"'
  if [[ $issue == none ]]; then
    expect_ok "[$issue] no Issue trailer when the plan has none" bash -c '! git log -1 --format=%B | grep -q "^Issue:"'
  else
    expect_ok "[$issue] the plan's Issue trailer is added" bash -c 'git log -1 --format="%(trailers:only)" | grep -qx "Issue: $0"' "$issue"
  fi
  printf 'docs(user): add x2\n\nPlan: plans/x.md\n' >"$work/msg"
  [[ $issue == none ]] || printf 'Issue: %s\n' "$issue" >>"$work/msg"
  echo "x2" >docs/user/x2.md
  git add docs/user/x2.md
  expect_ok "[$issue] matching trailers are accepted" git commit -q -F "$work/msg"
  expect_ok "[$issue] and kept as the only ones" \
    bash -c '[[ $(git log -1 --format=%B | grep -c "^Plan: ") == 1 && $(git log -1 --format=%B | grep -c "^Issue: ") == $0 ]]' \
    "$([[ $issue == none ]] && echo 0 || echo 1)"
  printf 'docs(user): add x5\n\nbody\n' >"$work/msg"
  echo "x5" >docs/user/x5.md
  git add docs/user/x5.md
  expect_ok "[$issue] git commit -v: trailers land above the cut line" env GIT_EDITOR=true git commit -q -v -e -F "$work/msg"
  expect_ok "[$issue] and git sees it" bash -c 'git log -1 --format="%(trailers:only)" | grep -qx "Plan: plans/x.md"'
done
echo "y" >docs/user/y.md
git add docs/user/y.md
{
  echo "docs(user): add y"
  echo
  yes "body line" | head -n 50000 || true
} >"$work/long"
expect_ok "a very long message is accepted" git commit -q -F "$work/long"

# --- 15. the format check reads staged content; unusual names ---------------------------
fresh
approved_plan f
git switch -q -c plan/f
printf '# Title\n\n* bullet\n' >docs/user/fmt.md
git add docs/user/fmt.md
printf '# Title\n\n- bullet\n' >docs/user/fmt.md # working tree formatted, index not
expect_fail "format check judges what is staged, not the working tree" "make fmt" git commit -q -m "docs(user): add fmt"
git reset -q
rm -f docs/user/fmt.md
printf '# Tab\n' >"docs/user/tab	name.md"
git add "docs/user/tab	name.md"
expect_ok "a path with a tab is checked by its real name" git commit -q -m "docs(user): add a tab name"
clean_main
expect_ok "make merge checks a tab-named path by its real name" make -s merge P=f CONFIRM="$(short plan/f)"

# --- 16. push: fast-forward only, linear only, secrets per destination -----------------
fresh
git init -q --bare "$work/origin.git"
git remote add origin "$work/origin.git"
git init -q --bare "$work/other.git"
git remote add other "$work/other.git"
expect_fail "make push with a wrong CONFIRM refuses" "does not match" make -s push CONFIRM=0000000
expect_ok "make push pushes a fast-forward" make -s push CONFIRM="$(short main)"
# A secret already on origin must still be scanned when it goes to another remote.
git switch -q -c leak
printf 'token = "ghp_%s"\n' Zq8mR2xT7vK4pL9wN3bY6cH1dF5gJ0sA2eU7 >docs/user/leak.md
git add docs/user/leak.md
git commit -q --no-verify -m "docs(user): leak" # setup only
git push -q --no-verify origin leak             # setup only
expect_fail "pre-push scans commits new to this remote, even if another has them" "leaks found" \
  git push -q other leak
expect_ok "a new ref is not refused for history the remote already has" git push -q origin leak:refs/heads/leak2
git update-ref refs/remotes/other/leak leak # a stale tracking ref: other never received it
expect_fail "tracking refs are not taken as proof of what the remote has" "leaks found" git push -q other leak
git init -q --bare dest.git # a push URL spelled like a remote name, which points elsewhere
git remote add dest.git "$work/origin.git"
git remote add x dest.git
expect_fail "a push URL that is also a remote name is not used to skip commits" "leaks found" git push -q x leak
git remote remove dest.git
mkdir -p .git/remotes
printf 'URL: %s\n' "$work/origin.git" >.git/remotes/dest.git # the legacy way to name a remote
expect_fail "a push URL that is also a legacy remote name is not used either" "leaks found" git push -q x leak
rm .git/remotes/dest.git
git remote remove x
rm -rf dest.git
expect_fail "a base the clone does not have means a full scan" "leaks found" \
  bash -c 'printf "refs/heads/leak %s refs/heads/leak %s\n" "$(git rev-parse leak)" 1111111111111111111111111111111111111111 |
    .koryph/hooks/pre-push other "$0"' "$work/other.git"
git switch -q main
git branch -q -D leak
git switch -q -c side
echo s >docs/user/s.md
git add docs/user/s.md
git commit -q --no-verify -m "docs(user): s" # setup only
git switch -q main
git merge -q --no-ff --no-verify -m "chore: merge side" side
expect_fail "make push refuses merge commits" "merge commits" make -s push CONFIRM="$(short main)"
expect_fail "pre-push refuses merge commits on a raw push" "merge commits" git push -q origin main
git reset -q --hard HEAD~1
git commit -q --allow-empty --no-verify -m "chore: diverge"
git push -q origin main 2>/dev/null
git reset -q --hard HEAD~1
git commit -q --allow-empty --no-verify -m "chore: other"
expect_fail "make push refuses a diverged origin/main" "not a fast-forward" make -s push CONFIRM="$(short main)"
expect_fail "pre-push refuses a non-fast-forward" "not a fast-forward" git push -q origin +main
expect_fail "pre-push refuses deleting main on the remote" "deleting main" git push -q origin :main

# --- 17. docs index: every page is linked from its index --------------------------------
fresh
expect_ok "make lint-docs passes on the indexed docs" make -s lint-docs
echo "# orphan" >docs/dev/orphan.md
expect_error "make lint-docs refuses an unlisted page" "does not link orphan.md" make -s lint-docs
printf '\n~~~\n[orphan](orphan.md)\n~~~\n' >>docs/dev/README.md
expect_error "a link inside a ~~~ fence does not count" "does not link orphan.md" make -s lint-docs
git checkout -q docs/dev/README.md
printf '\nSee `[orphan](orphan.md)`.\n' >>docs/dev/README.md
expect_error "a link inside inline code does not count" "does not link orphan.md" make -s lint-docs
git checkout -q docs/dev/README.md
printf '\n- [Orphan](orphan.md)\n' >>docs/dev/README.md
expect_ok "a real link satisfies the index" make -s lint-docs
git checkout -q docs/dev/README.md
rm docs/dev/orphan.md
echo "# orphan" >docs/orphan.md
expect_error "make lint-docs refuses an unlisted top-level page" "does not link orphan.md" make -s lint-docs
rm docs/orphan.md

# --- 18. a worktree deleted by hand still holds its branch until pruned -----------------
fresh
approved_plan v
git worktree add -q -b plan/v "$work/wt-v"
echo "v" >"$work/wt-v/docs/user/v.md"
git -C "$work/wt-v" add docs/user/v.md
git -C "$work/wt-v" commit -q -m "docs(user): add v"
rm -rf "$work/wt-v" # the worktree is still registered, but git cannot enter it
echo "more" >>docs/user/a.md
git add docs/user/a.md
git commit -q -m "docs(user): extend a"
expect_fail "make merge refuses a branch held by a deleted worktree" "checked out in .*wt-v.*remove the worktree" \
  make -s merge P=v CONFIRM=x
git worktree prune

# --- 19. a script started outside the dev shell stops with one line ----------------------
fresh
mkdir -p "$work/bash3" # bash 3 as a script sees it: the version lib.sh reads
printf '#!%s\nexec %q -c %q "$@"\n' "$(command -v bash)" "$(command -v bash)" 'BASH_VERSION=3.2.57; . "$0" "$@"' >"$work/bash3/bash"
chmod +x "$work/bash3/bash"
expect_fail "a script under bash 3 stops with the dev-shell message" "bash 3\.2\.57 is older than 4.*dev shell" \
  env PATH="$work/bash3:$PATH" .koryph/scripts/plan.sh status
cp "$work/out" "$work/bash3.out"
expect_ok "in one line" bash -c '[[ $(wc -l <"$0") == 1 ]]' "$work/bash3.out"

# A missing tool must stop the script with the dev-shell message, not look like "no files".
mkdir -p "$work/nogit"
for t in bash dirname; do ln -s "$(command -v "$t")" "$work/nogit/$t"; done
expect_fail "fmt.sh check without git stops with the dev-shell message" "git not found.*dev shell" \
  env PATH="$work/nogit" .koryph/scripts/fmt.sh check
expect_fail "docs-index.sh without git stops with the dev-shell message" "git not found.*dev shell" \
  env PATH="$work/nogit" .koryph/scripts/docs-index.sh
printf 'docs(user): add z\n' >"$work/msg"
expect_fail "commit-msg without grep stops with the dev-shell message" "grep not found.*dev shell" \
  env PATH="$work/nogit" .koryph/hooks/commit-msg "$work/msg"

# --- 20. fmt.sh leaves installed files to their release ----------------------------------
fresh
printf '# Title\n\n* bullet\n' >docs/user/unformatted.md
cp docs/user/unformatted.md .koryph/unformatted.md
expect_error "fmt.sh check finds an unformatted project file" "make fmt" .koryph/scripts/fmt.sh check docs/user/unformatted.md
printf '#!/usr/bin/env -S bash -e\nif true;then\n echo x\nfi\n' >docs/user/hook-like
expect_error "fmt.sh check treats an env -S bash shebang as shell" "make fmt" .koryph/scripts/fmt.sh check docs/user/hook-like
rm docs/user/hook-like
expect_ok "fmt.sh check ignores an unformatted file under .koryph/" .koryph/scripts/fmt.sh check .koryph/unformatted.md
expect_ok "fmt.sh write leaves it as it is" \
  bash -c '.koryph/scripts/fmt.sh write .koryph/unformatted.md && grep -qx "\* bullet" .koryph/unformatted.md'
for spelling in ./.koryph/unformatted.md "$PWD/.koryph/unformatted.md"; do
  cp docs/user/unformatted.md .koryph/unformatted.md
  expect_ok "fmt.sh check ignores it spelled $spelling" .koryph/scripts/fmt.sh check "$spelling"
  expect_ok "fmt.sh write leaves it spelled $spelling" \
    bash -c '.koryph/scripts/fmt.sh write "$0" && grep -qx "\* bullet" .koryph/unformatted.md' "$spelling"
done

# --- 21. hooks run from .koryph/hooks with the scripts beside them -----------------------
fresh
mkdir -p scripts # decoys where the scripts lived before they were installed
for s in plan lib fmt; do
  printf '#!/usr/bin/env bash\necho "wrong scripts/%s.sh" >&2\nexit 1\n' "$s" >"scripts/$s.sh"
  chmod +x "scripts/$s.sh"
done
echo "h" >docs/user/h.md
git add docs/user/h.md
expect_ok "hooks use .koryph/scripts, not the project's scripts/" git commit -q -m "docs(user): add h"
echo "h2" >docs/user/h2.md
git add docs/user/h2.md
# With CDPATH, a relative cd may search elsewhere and print the directory it reached.
expect_ok "hooks find their scripts with CDPATH set" env CDPATH="$PWD" git commit -q -m "docs(user): add h2"
git config --unset core.hooksPath
expect_ok "make setup points core.hooksPath at .koryph/hooks" \
  bash -c 'make -s setup >/dev/null && [[ $(git config core.hooksPath) == .koryph/hooks ]]'
# koryph's own checkout keeps .githooks until it self-hosts; -n only prints the commands.
expect_ok "koryph's make setup keeps core.hooksPath at .githooks" \
  bash -c 'make -n -C "$0" setup | grep -qxF -- "$1"' "$src" "git config core.hooksPath '.githooks'"

# --- 22. koryph.toml: read from main only ---------------------------------------------
fresh
on_main() { # commit koryph.toml with lines "$@" on main, as the owner's merged plan would
  printf '%s\n' "$@" >koryph.toml
  git add koryph.toml
  git commit -q --no-verify -m "chore: koryph.toml" # setup only
}
long_subject="docs(user): $(printf 'x%.0s' {1..60})" # 72 characters
echo "d" >docs/user/d.md
git add docs/user/d.md
expect_fail "without koryph.toml, a subject over 72 characters is refused" "keep it to 72" git commit -q -m "${long_subject}x"
expect_ok "and one of 72 is accepted" git commit -q -m "$long_subject"
echo "#" >>Makefile
git add Makefile
expect_fail "without koryph.toml, the Makefile cannot change on main" "cannot be committed directly on main" \
  git commit -q -m "build: touch makefile"
expect_ok "without koryph.toml, config-check finds nothing" .koryph/scripts/config-check.sh

loose=('[workflow]' 'direct_on_main = ["*"]' '[commit]' 'types = ["oops"]' 'subject_max = 10' 'typo = 1'
  '[[format]]' 'glob = "*.bash"' 'check = ["false"]' 'write = ["false"]')
printf '%s\n' "${loose[@]}" >koryph.toml # in the working tree only
expect_fail "a working-tree koryph.toml does not widen direct_on_main" "cannot be committed directly on main" \
  git commit -q -m "build: touch makefile"
git reset -q Makefile
git checkout -q Makefile
printf 'echo ok\n' >docs/user/w.bash
git add docs/user/w.bash
expect_ok "nor change the commit rules or formatters" git commit -q -m "docs(user): a working-tree koryph.toml is ignored"
expect_ok "nor what config-check reads" .koryph/scripts/config-check.sh
approved_plan b
git switch -q -c plan/b
git add koryph.toml
git commit -q --no-verify -m "chore: loosen koryph.toml on the branch" # setup only
printf 'echo ok\n' >docs/user/b.bash
git add docs/user/b.bash
expect_ok "a koryph.toml committed on a plan branch is ignored too" \
  git commit -q -m "docs(user): a branch koryph.toml is ignored"

fresh
on_main '[workflow]' 'direct_on_main = ["docs/*", "Makefile", "*.toml"]' '[commit]' 'types = ["docs", "build"]' \
  'scopes = ["user"]' 'subject_max = 40' 'typo = 1' '[[format]]' 'glob = "*.bash"' 'check = ["shfmt", "-i", "2", "-d"]' \
  'write = ["shfmt", "-i", "2", "-w"]' 'chek = "x"' '[[harness.waive]]' 'harness = "claude"' 'rule = "r"' 'reason = "why"'
echo "#" >>Makefile
git add Makefile
expect_ok "direct_on_main on main lets the Makefile change on main" git commit -q -m "build(user): touch makefile"
echo "s" >specs/s.md
git add specs/s.md
expect_fail "and specs/ no longer can" "only docs/\* Makefile \*.toml change directly" git commit -q -m "docs(user): add s"
git reset -q specs/s.md
rm specs/s.md
echo "e" >docs/user/e.md
git add docs/user/e.md
expect_fail "commit.types on main is enforced" "types: docs, build" git commit -q -m "feat(user): add e"
expect_fail "commit.scopes on main is enforced" "not in commit.scopes: user" git commit -q -m "docs(other): add e"
expect_fail "commit.subject_max on main is enforced" "keep it to 40" git commit -q -m "docs(user): add e with a subject over forty"
expect_ok "a subject within all three is accepted" git commit -q -m "docs(user): add e"
expect_error "config-check fails on unknown keys" "unknown key" .koryph/scripts/config-check.sh
cp "$work/out" "$work/check.out"
expect_ok "it lists each one, and no known key" \
  bash -c 'diff <(grep -o "unknown key .*" "$0") <(printf "unknown key %s\n" commit.typo format.chek)' "$work/check.out"

printf 'if true;then\n echo x\nfi\n' >docs/user/u.bash
git add docs/user/u.bash
expect_fail "a [[format]] entry makes the hook refuse an unformatted file of its glob" "make fmt" \
  git commit -q -m "docs(user): add u"
expect_ok "make fmt formats it with the entry's write command" \
  bash -c 'make -s fmt && [[ $(cat docs/user/u.bash) == "if true; then"* ]]'
expect_ok "make lint-format then passes" make -s lint-format
git add docs/user/u.bash
expect_ok "and the hook accepts it" git commit -q -m "docs(user): add u"

echo "#" >>koryph.toml
git add koryph.toml
expect_fail "koryph.toml takes a plan even when direct_on_main matches it" "koryph.toml cannot be committed directly" \
  git commit -q -m "build(user): edit the policy"
git rm -q --cached koryph.toml
expect_fail "so does deleting it" "koryph.toml cannot be committed directly" git commit -q -m "build(user): drop the policy"
git reset -q koryph.toml
git checkout -q koryph.toml

bad_value() { # description reason-pattern koryph.toml-lines...: the hook refuses a commit under it
  local d=$1 why=$2
  shift 2
  on_main "$@"
  echo "$d" >docs/user/v.md
  git add docs/user/v.md
  expect_fail "$d" "$why" git commit -q -m "fix: add v"
}
bad_value "a commit.types item that is not one word is refused" "lowercase words" '[commit]' 'types = ["feat|fix"]'
bad_value "an empty commit.scopes item is refused, not read as any scope" "non-empty" '[commit]' 'scopes = [""]'
bad_value "a scalar where a list belongs is refused" "commit.types on main must be a list" '[commit]' 'types = "fix"'
bad_value "a [[format]] command is a list, not a shell line" "check on main must be a list" \
  '[[format]]' 'glob = "*.md"' 'check = "mdformat --check | tee log"' 'write = ["mdformat"]'
git switch -q -c plan/nomain
git update-ref -d refs/heads/main
expect_fail "without main, config is not taken as the defaults" "no main branch" .koryph/scripts/config-check.sh
git switch -q -C main

on_main '[commit' # unparseable
echo "p" >docs/user/p.md
git add docs/user/p.md
expect_error "an unparseable koryph.toml on main fails closed" "does not parse.*Next: make doctor" \
  git commit -q -m "docs(user): add p"

# --- 23. trust lists: authors, adding a contributor, the fallback, per project ----------
fresh
echo "o" >docs/user/o.md
git add docs/user/o.md
expect_fail "an author in neither list cannot commit" "nobody@example.com is not in trust/approvers or trust/authors" \
  env GIT_AUTHOR_EMAIL=nobody@example.com git commit -q -m "docs(user): add o"
expect_ok "an author only in trust/authors can" env GIT_AUTHOR_EMAIL=dev@example.com git commit -q -m "docs(user): add o"
{
  signer 'old@example.com valid-before="20191231"' other1
  signer 'soon@example.com cert-authority,VALID-BEFORE="20200101120000Z"' other2
  signer 'later@example.com valid-after="202001011300Z"' other1
  signer 'local@example.com valid-before="202001011300"' other2
  signer $'tab@example.com\tvalid-before="20191231"' other1
} >>trust/approvers
git add trust/approvers
git commit -q --no-verify -m "test: retired, retiring and future approvers" # setup only
# shellcheck disable=SC2329 # called through expect_ok and expect_fail
dated() { env TZ="$1" GIT_AUTHOR_EMAIL="$2" GIT_COMMITTER_DATE="2020-01-01T$3Z" git commit -q --allow-empty -m "docs(user): $2"; }
expect_fail "an approver whose valid-before has passed cannot commit" "old@example.com is not in" dated UTC0 old@example.com 12:00:00
expect_ok "VALID-BEFORE in UTC admits its last second" dated UTC0 soon@example.com 12:00:00
expect_fail "and refuses the next" "soon@example.com is not in" dated UTC0 soon@example.com 12:00:01
expect_fail "valid-after refuses a commit before it" "later@example.com is not in" dated UTC0 later@example.com 12:59:59
expect_ok "and admits one from it" dated UTC0 later@example.com 13:00:00
expect_ok "a time without Z is local time" dated UTC0 local@example.com 12:30:00
expect_fail "so two hours east it has passed" "local@example.com is not in" dated UTC-2 local@example.com 12:30:00
expect_fail "options after a tab still apply" "tab@example.com is not in" dated UTC0 tab@example.com 12:00:00

trust_plan() { # slug: a draft plan that may change the trust lists, committed on main
  printf -- '---\nissue: none\nspec: none\nstatus: draft\nfiles:\n  - trust/*\n  - allowed_signers\n  - docs/user/*\nverify: []\n---\n\n# %s\n' "$1" >"plans/$1.md"
  git add "plans/$1.md"
  git commit -q -m "docs(plans): add $1"
}
trust_plan j
make -s approve P=j >/dev/null
signer test@example.com stranger >allowed_signers # a stale legacy file in the worktree
expect_ok "make setup shows signatures checked against trust/approvers, not a stale allowed_signers" \
  bash -c 'make -s setup >/dev/null && [[ $(git log -1 --format=%G?) == G ]]'
rm allowed_signers
git switch -q -c plan/j
signer new@example.com stranger >>trust/authors
git add trust/authors
git commit -q -m "chore(trust): add a contributor"
echo "j" >docs/user/j.md
git add docs/user/j.md
expect_fail "a contributor a plan adds cannot commit before it merges" "new@example.com is not in" \
  env GIT_AUTHOR_EMAIL=new@example.com git commit -q -m "docs(user): add j"
git reset -q --hard
git switch -q main
make -s merge P=j CONFIRM="$(short plan/j)" >/dev/null
echo "j" >docs/user/j.md
git add docs/user/j.md
expect_ok "and can once it has merged" env GIT_AUTHOR_EMAIL=new@example.com git commit -q -m "docs(user): add j"
# git am runs pre-applypatch, not pre-commit; make merge also rechecks every author.
approved_plan a
git switch -q -c plan/a
echo "a" >docs/user/a.md
git add docs/user/a.md
git commit -q --no-verify --author="x <nobody@example.com>" -m "docs(user): add a" # setup only
git format-patch -q -1 -o "$work/patch"
git reset -q --hard HEAD~
expect_fail "git am refuses a patch by an author in neither list" "nobody@example.com is not in" \
  git am -q "$work/patch"/*.patch
git am --abort
echo "m" >>Makefile
git commit -q -a --no-verify -m "build: touch Makefile" # setup only
git format-patch -q -1 -o "$work/patch2"
git reset -q --hard HEAD~
expect_fail "git am refuses an out-of-scope file" "Makefile is outside" git am -q "$work/patch2"/*.patch
git am --abort
echo "b" >docs/user/b.md
git add docs/user/b.md
git commit -q --no-verify -m "added b" # setup only
git format-patch -q -1 -o "$work/patch3"
git reset -q --hard HEAD~
expect_fail "git am refuses a subject that is not Conventional Commits" "Conventional Commits" \
  git am -q "$work/patch3"/*.patch
git am --abort
git am -q --no-verify "$work/patch"/*.patch # setup only
git switch -q main
expect_fail "make merge refuses an author a patch import let in" "nobody@example.com is not in" \
  make -s merge P=a CONFIRM="$(short plan/a)"

# Before a project splits its old list, allowed_signers serves both roles, including on the
# branch that performs the split.
fresh
git rm -q -r trust
{
  echo "# one list"
  signer test@example.com key
} >allowed_signers
git add allowed_signers
git commit -q --no-verify -m "test: allowed_signers, no trust/" # setup only
trust_plan l
expect_ok "with no trust/ on main, allowed_signers approves" make -s approve P=l
git switch -q -c plan/l
mkdir trust
git mv allowed_signers trust/approvers
signer dev@example.com author >trust/authors
git add trust
expect_ok "and the branch that splits it can commit" git commit -q -m "chore(trust): split allowed_signers"
echo "l" >docs/user/l.md
git add docs/user/l.md
expect_fail "main's allowed_signers still decides authors" "dev@example.com is not in allowed_signers" \
  env GIT_AUTHOR_EMAIL=dev@example.com git commit -q -m "docs(user): add l"

# Each project trusts only its own lists.
fresh
git clone -q "$work/r" "$work/r2"
cd "$work/r2"
git remote remove origin
git config core.hooksPath .koryph/hooks
git config user.name test
git config user.email test@example.com
signer test@example.com other1 >trust/approvers
git add trust/approvers
git commit -q --no-verify -m "test: another project's approvers" # setup only
trust_plan p
expect_fail "a key that approves in one project is refused in another" "not signed by a key in trust/approvers" \
  make -s approve P=p
expect_ok "where that project's own key approves" env PLAN_SIGNING_KEY="$work/other1" make -s approve P=p
cd "$work/r"

# --- 24. read_paths fills the array it is named ------------------------------------------
fresh
expect_ok "read_paths fills the named array and keeps a tab in a path" bash -c '. .koryph/scripts/lib.sh
  read_paths got printf "a\tb\0c\0" && printf -v tab "a\tb" &&
  [[ ${#got[@]} == 2 && ${got[0]} == "$tab" && ${got[1]} == c && -z ${PATHS+set} ]]'
expect_error "read_paths stops on a failed command" "failed: false\. Next: make doctor" \
  bash -c '. .koryph/scripts/lib.sh; read_paths got false; echo "not reached"'
expect_ok "no script or hook uses a PATHS global" bash -c '! grep -rqw PATHS .koryph/scripts .koryph/hooks'

# --- 25. make help groups targets across makefiles --------------------------------------
fresh
printf '\n# --- quality ---\nextra: ## Another quality target\n\n# --- mine ---\nown: ## A group of its own\n' >>Makefile
make -s help >"$work/help"
group() { awk -v g="$1:" '$0 == g { on = 1; next } /^[^ ]/ { on = 0 } on { print $1 }' "$work/help" | sort | xargs; }
expect_ok "make help lists each group once" \
  bash -c '[[ $(grep -cx "quality:" "$0") == 1 && $(grep -cx "mine:" "$0") == 1 ]]' "$work/help"
expect_ok "with the targets of every makefile under it" \
  bash -c '[[ $0 == "extra fmt lint lint-docs lint-format" && $1 == own ]]' "$(group quality)" "$(group mine)"
expect_ok "targets above any marker come first, ungrouped" \
  bash -c '[[ $(sed "/:\$/q" "$0" | awk "NF > 1 { print \$1 }" | xargs) == "help remote hosts host" ]]' "$work/help"

# --- 26. the dev shell says when the hooks are off --------------------------------------
fresh
expect_ok "the dev shell is silent when the hooks are enabled" bash -c '[[ -z $(. .koryph/nix/shell-hook.sh 2>&1) ]]'
git config --unset core.hooksPath
expect_ok "and prints one line when they are not" \
  bash -c '[[ $(. .koryph/nix/shell-hook.sh 2>&1 | grep -c "Next: make setup") == 1 ]]'
git config core.hooksPath .koryph/hooks

# --- 27. make doctor: one line per check and a verdict; it changes nothing ---------------
fresh
state() { cat .git/config && git --no-optional-locks status --porcelain && sha256sum .git/index && git for-each-ref; }
# shellcheck disable=SC2329 # called through expect_ok
unchanged() { [[ $(state) == "$before" ]]; }
broken() { # description FAIL-line-pattern command...: doctor run by command reports it, with the BROKEN verdict
  local d=$1 line=$2
  shift 2
  if "$@" >"$work/doctor" 2>&1; then
    no "$d (doctor passed)"
  elif grep -qE "^FAIL  $line" "$work/doctor" &&
    grep -v '^make' "$work/doctor" | tail -n1 | grep -qE '^installation BROKEN: [0-9]+ findings$'; then
    ok "$d"
    return
  else
    no "$d (no FAIL line /$line/)"
  fi
  grep -v '^ok ' "$work/doctor" | sed 's/^/      /'
}
# shellcheck disable=SC2329 # called through expect_ok and skipped
doctor_ok() { make -s doctor >"$work/doctor" && [[ $(tail -n1 "$work/doctor") == "installation OK: a refusal is policy, not breakage" ]]; }
before=$(state)
expect_ok "a healthy clone gives the OK verdict and exit 0" doctor_ok
expect_ok "a missing signing key is the owner's line, not a failure" grep -q '^owner signing-key: ' "$work/doctor"
expect_ok "doctor changed no file, index, ref or git config" unchanged
chmod -x .koryph/hooks/pre-push
broken "a hook that is not executable" "hooks: .*pre-push" make -s doctor
chmod +x .koryph/hooks/pre-push
git config core.hooksPath .git/hooks
broken "core.hooksPath elsewhere" "hooks-path: core.hooksPath is '\.git/hooks'" make -s doctor
git config core.hooksPath .koryph/hooks
mkdir "$work/fwd" # a project whose active hooks forward to the installed ones, like koryph's own
for h in pre-commit commit-msg pre-push pre-applypatch applypatch-msg; do
  printf '#!/usr/bin/env bash\nexec %q "$@"\n' "$PWD/.koryph/hooks/$h" >"$work/fwd/$h"
  chmod +x "$work/fwd/$h"
done
git config core.hooksPath "$work/fwd"
expect_ok "forwarders in core.hooksPath to the installed hooks are healthy" make -s doctor KORYPH_HOOKS="$work/fwd"
rm "$work/fwd/pre-commit"
broken "a missing forwarder in core.hooksPath" "hooks: .*fwd/pre-commit" make -s doctor KORYPH_HOOKS="$work/fwd"
git config core.hooksPath .koryph/hooks
no_flock=$(tr ':' '\n' <<<"$PATH" | grep -vxF "$(dirname "$(command -v flock)")" | paste -sd:)
broken "a tool missing from PATH" "tool:flock: refused to run: flock not found" env PATH="$no_flock" make -s doctor
mkdir .git/rebase-merge
broken "a rebase in the primary checkout" "primary: .*rebase in progress" make -s doctor
rmdir .git/rebase-merge
echo "#" >>Makefile
broken "uncommitted changes in the primary checkout" "primary: .*uncommitted changes in Makefile" make -s doctor
git checkout -q Makefile
echo "x" >untracked.txt
broken "an untracked file in the primary checkout" "primary: .*uncommitted changes in untracked.txt" make -s doctor
rm untracked.txt
broken "an author in neither trust list" "trust: .*nobody@example.com is not in" env GIT_AUTHOR_EMAIL=nobody@example.com make -s doctor
mkdir -p "$work/crash" # a git that crashes in one check only
printf '#!%s\n[[ " $* " != *" $CRASH "* ]] || kill -SEGV $$\nexec %q "$@"\n' "$(command -v bash)" "$(command -v git)" >"$work/crash/git"
chmod +x "$work/crash/git"
broken "a check that crashes is a FAIL" "primary: " env CRASH=worktree PATH="$work/crash:$PATH" make -s doctor
expect_ok "and the checks after it still run" grep -q '^owner signing-key: ' "$work/doctor"
broken "a crash reading the branch is a FAIL, not a detached checkout" "plan: " \
  env CRASH=symbolic-ref PATH="$work/crash:$PATH" make -s doctor
broken "a crash reading the signing key is a FAIL, not the owner's line" "signing-key: " \
  env CRASH=user.signingkey PATH="$work/crash:$PATH" make -s doctor
on_main '[commit]' 'typo = 1'
before=$(state)
broken "an unknown key in koryph.toml on main" "config: .*unknown key commit.typo" make -s doctor
expect_ok "a BROKEN run changes nothing either" unchanged
on_main '[commit'
broken "an unparseable koryph.toml on main" "config: .*koryph.toml on main does not parse" make -s doctor
on_main '[[doctor.skip]]' 'check = "tool:flock"' 'reason = "no slots here"'
# shellcheck disable=SC2329 # called through expect_ok
skipped() { PATH=$no_flock doctor_ok && grep -qx "skip  tool:flock: no slots here" "$work/doctor"; }
expect_ok "a skip with a reason turns the check into skip" skipped
on_main '[[doctor.skip]]' 'check = "tool:flock"'
broken "a skip without a reason skips nothing" "tool:flock" env PATH="$no_flock" make -s doctor
fresh
echo "not a key" >>trust/authors
git commit -q -a --no-verify -m "test: a broken authors line" # setup only
broken "an unreadable trust list on main" "trust: .*trust/authors line 3" make -s doctor
fresh
printf 'not a key' >>trust/authors
git commit -q -a --no-verify -m "test: a broken last authors line without a newline" # setup only
broken "an unreadable last entry without a newline" "trust: .*trust/authors line 3" make -s doctor
fresh
git rm -q trust/approvers
git commit -q --no-verify -m "test: no approvers" # setup only
broken "no trust/approvers on main, though the author is listed" "trust: .*no trust/approvers on main" \
  env GIT_AUTHOR_EMAIL=dev@example.com make -s doctor
fresh
git switch -q -c plan/ghost
broken "a plan branch without its plan on main" "plan: .*no plans/ghost.md on main" make -s doctor
fresh
plan q draft
git add plans/q.md
git commit -q -m "docs(plans): add q"
git switch -q -c plan/q
broken "a plan that is not approved" "plan: .*status 'draft', not 'approved'.*make approve P=q" make -s doctor
fresh
plan n approved
git add plans/n.md
git commit -q -m "docs(plans): add n unsigned"
git switch -q -c plan/n
broken "an approval that is not signed" "plan: .*not signed by a key in trust/approvers" make -s doctor
fresh
git switch -q -c plan/nomain
git update-ref -d refs/heads/main
broken "no main branch" "main: there is no main branch" make -s doctor
git switch -q -C main

# --- 28. compute runner: a throwaway pool, a stub nix and ssh, no network ---------------
fresh
unset HOST PLATFORM T XDG_CACHE_HOME
export HOME=$work/home KORYPH_HOSTS=$work/hosts PROBE=$work/probe
slots=$HOME/.cache/koryph/slots
mkdir -p "$HOME" "$PROBE" "$work/stub" "$slots"
printf '#!/usr/bin/env bash\n[[ $1 == develop && $2 == --command ]] || exit 64\nshift 2\nexec "$@"\n' >"$work/stub/nix"
printf '#!/usr/bin/env bash\necho "$1" >%q/ssh-host\ncat >/dev/null\n' "$work" >"$work/stub/ssh"
# A blocking flock announces itself, so a test can wait for the lock call itself.
printf '#!/usr/bin/env bash\n[[ $1 == -n ]] || echo "flock: blocking" >&2\nexec %q "$@"\n' "$(command -v flock)" >"$work/stub/flock"
chmod +x "$work/stub/nix" "$work/stub/ssh" "$work/stub/flock"
PATH=$work/stub:$PATH
printf '\nprobe:\n\tgit rev-parse HEAD >$$PROBE/head; git status --porcelain >$$PROBE/status; pwd >$$PROBE/dir\n' >>Makefile
printf 'broken:\n\tpwd >$$PROBE/dir; exit 3\n' >>Makefile
git commit -q -a --no-verify -m "test: probe targets" # setup only
printf 'local aarch64-darwin on 1 # this machine\nbox-x x86_64-linux on 3\nbox-a aarch64-linux off 1\nbox-b x86_64-linux on two\n' >"$KORYPH_HOSTS"
chmod 600 "$KORYPH_HOSTS"
blocked_on() { # read stdin until its writer blocks on a lock, or ends; sets blocked
  blocked=
  while read -r line; do [[ $line != "flock: blocking" ]] || {
    blocked=1
    return
  }; done
}

expect_ok "make host turns a remote host off" make -s host HOST=box-x STATE=off
expect_ok "pool shows it off" grep -q '^box-x x86_64-linux off 3' "$KORYPH_HOSTS"
expect_fail "make host refuses an unknown host" "no host 'nope'" make -s host HOST=nope STATE=off
expect_ok "an inline comment is not part of a pool row" \
  bash -c 'out=$(make -s hosts) && [[ $out == *"local aarch64-darwin on 1"* && $out != *"#"* ]]'
expect_fail "a bad slot count is refused" "bad slot count 'two'" make -s remote T=probe HOST=box-b

# Edits wait on the pool lock and keep a change made meanwhile and the file's permissions.
exec 6>"$slots/pool.lock"
flock -n 6
mkfifo "$work/host.out"
make -s host HOST=box-x STATE=on >"$work/host.out" 2>&1 6>&- &
hjob=$!
exec 5<"$work/host.out"
blocked_on <&5
echo "box-c x86_64-linux off 1" >>"$KORYPH_HOSTS"
exec 6>&-
cat <&5 >/dev/null
exec 5<&-
expect_ok "make host waits on the pool lock" bash -c '[[ -n $0 ]]' "$blocked"
if wait "$hjob"; then ok "make host finishes once the lock is released"; else no "make host finishes once the lock is released"; fi
expect_ok "it keeps the edit made while it waited" grep -q '^box-c ' "$KORYPH_HOSTS"
expect_ok "and makes its own" grep -q '^box-x x86_64-linux on 3' "$KORYPH_HOSTS"
expect_ok "and keeps the pool's permissions" bash -c '[[ -n $(find "$0" -perm 600) ]]' "$KORYPH_HOSTS"

echo "dirty" >docs/user/uncommitted.md
expect_ok "a job on local runs the target" make -s remote T=probe HOST=local
expect_ok "it receives exactly the committed HEAD" \
  bash -c '[[ $(cat "$PROBE/head") == $(git rev-parse HEAD) && ! -s $PROBE/status ]]'
expect_ok "it runs in a job directory under ~/koryph-jobs, removed on success" \
  bash -c 'd=$(cat "$PROBE/dir") && [[ $d == "$HOME"/koryph-jobs/job.*/src && ! -e ${d%/src} ]]'
expect_error "a failing target fails the job" "broken\] Error 3" make -s remote T=broken HOST=local
expect_ok "its job directory is removed on failure too" \
  bash -c 'd=$(cat "$PROBE/dir") && [[ $d == "$HOME"/koryph-jobs/job.*/src && ! -e ${d%/src} ]]'
expect_fail "a bad target name is refused" "bad target name" make -s remote T='probe;true' HOST=local
expect_error "an option-shaped target is a target, not a make option" "No rule to make target" \
  make -s remote T=--version HOST=local

# A held slot: the job blocks on the slot lock, has not run, and runs once the slot is released.
blocked_job() { # start a job on local while the test holds its only slot on FD 8
  rm -f "$PROBE/head" "$work/job.out"
  exec 8>"$slots/local.1.lock"
  flock -n 8
  mkfifo "$work/job.out"
  make -s remote T=probe HOST=local >"$work/job.out" 2>&1 8>&- &
  job=$!
  exec 7<"$work/job.out"
  blocked_on <&7
}
finish_job() { # release the slot; the job's status, its output in job.log
  exec 8>&-
  cat <&7 >"$work/job.log"
  exec 7<&-
  wait "$job"
}
blocked_job
expect_ok "with every slot held, the job blocks on the slot lock without running" \
  bash -c '[[ -n $0 && ! -e $PROBE/head ]]' "$blocked"
if finish_job; then ok "it runs once the slot is released"; else no "it runs once the slot is released"; fi
expect_ok "and receives the committed HEAD" bash -c '[[ $(cat "$PROBE/head") == $(git rev-parse HEAD) ]]'

blocked_job
make -s host HOST=local STATE=off >/dev/null
if finish_job; then
  no "a host disabled while the job waits is not used (job ran)"
elif grep -q "no enabled host" "$work/job.log" && grep -qE -- "$refusal" "$work/job.log" && [[ ! -e $PROBE/head ]]; then
  ok "a host disabled while the job waits is not used"
else no "a host disabled while the job waits is not used ($(cat "$work/job.log"))"; fi
make -s host HOST=local STATE=on >/dev/null

on_main '[[format]]' 'glob = "*.bash"' 'check = ["false"]' 'write = ["true"]'
printf 'echo ok\n' >docs/user/r.bash
git add docs/user/r.bash
git commit -q --no-verify -m "test: a file the project formatter refuses" # setup only
git switch -q -c plan/r
expect_error "a remote lint uses the formatters on main" "make fmt" make -s remote T=lint-format HOST=local
git switch -q main

rm -f "$work/ssh-host" "$PROBE/head"
expect_ok "PLATFORM=x86_64-linux runs on a host of that platform" make -s remote T=probe PLATFORM=x86_64-linux
expect_ok "that host is box-x, not local" bash -c '[[ $(cat "$0/ssh-host") == box-x && ! -e $PROBE/head ]]' "$work"
expect_fail "a platform with no enabled host is refused" "no enabled host" make -s remote T=probe PLATFORM=aarch64-linux

# --- 29. make review: the card, the note and the views of a branch ----------------------
fresh
plan k draft
yq --front-matter=process -i '.size = 10' plans/k.md
git add plans/k.md
git commit -q -m "docs(plans): add k"
make -s approve P=k >/dev/null
git switch -q -c plan/k
printf '# K\n\n## Known limits\n\n- slow on big repos\n\n### Linux\n\n- one more\n\n## No known limits\n\n- not a limit\n' >docs/user/k.md
git add docs/user/k.md
git commit -q -m "docs(user): add k"
echo "#" >>Makefile
echo "#" >>.koryph/workflow.mk
git commit -q -a --no-verify -m "build: outside the plan" # setup only
git switch -q main
echo "more" >>docs/user/a.md
git add docs/user/a.md
git commit -q -m "docs(user): extend a"
card() { make -s review P=k "$@" >"$work/card" 2>&1; }
plain() { sed 's/\x1b\[[0-9;]*m//g' "$work/card"; } # delta colours its output
shows() {                                           # description pattern...: the last card has a line matching each pattern; !pattern: none does
  local d=$1 p bad=""
  shift
  for p; do
    if [[ $p == !* ]]; then ! plain | grep -qE -- "${p#!}" || bad=$p; else plain | grep -qE -- "$p" || bad=$p; fi
  done
  if [[ -z $bad ]]; then ok "$d"; else
    no "$d (/$bad/)"
    sed 's/^/      /' "$work/card"
  fi
}
before=$(state)
card
# 14 lines changed: 13 in k.md and 1 in Makefile; the installed .koryph/ line is left out.
shows "the card shows actual against expected size" '^size .* 14 lines \(\+14 -0\), 1\.40x of the expected 10'
shows "every changed file, marked against files:" '^  in +docs/user/k.md$' '^  OUT +Makefile$' '^  OUT +.koryph/workflow.mk$'
shows "the commits" "^  $(short plan/k) build: outside the plan$" 'docs\(user\): add k$'
shows "the lines added under a Known limits heading and its subheadings, and no others" \
  'docs/user/k.md: - slow on big repos$' 'docs/user/k.md: ### Linux$' 'docs/user/k.md: - one more$' '!not a limit'
shows "that the merge will rebase" '^rebase .*make merge rebases'
shows "that there is no note" '^claims +none: no note'
shows "the approval line with the tip's short id" "^approve .*plans/k.md at $(short plan/k)"
expect_ok "and changes nothing" unchanged
printf 'verify: all passed\nsurprise: none\n' >"$work/note.md"
expect_ok "make review-note attaches a note" make -s review-note P=k FILE="$work/note.md"
printf 'round 2\n' >"$work/note.md"
make -s review-note P=k FILE="$work/note.md" >/dev/null
card
shows "the card shows the latest note under claims" '^claims .*not checked' '^  round 2$' '!all passed'
expect_fail "a note needs a readable file" "is not a readable file" make -s review-note P=k FILE="$work/missing"
expect_fail "a review needs a plan" "no plan was named" make -s review
expect_fail "and an existing branch" "there is no branch plan/zz" make -s review P=zz
expect_fail "OPEN takes a known view" "OPEN='x' is not a view" make -s review P=k OPEN=x
expect_fail "a slug with a path in it is refused" "is not a plan name" make -s review-done P=k/../../x
expect_ok "a slug with an underscore is a plan name" make -s review-done P=k_u
printf 'a\033]0;t\007b\r\tc\n' >"$work/note.md"
make -s review-note P=k FILE="$work/note.md" >/dev/null
card
expect_ok "the note is printed without terminal control characters" \
  bash -c 'grep -qx "  a]0;tb	c" "$0" && ! grep -q "[[:cntrl:]]" <(tr -d "\t\n" <"$0")' "$work/card"

tip=$(git rev-parse plan/k)
review=$(git rev-parse --path-format=absolute --git-common-dir)/koryph-review/k
expect_ok "OPEN=worktree creates the review worktree" card OPEN=worktree
expect_ok "whose staged change is the merge's change, though main moved" \
  bash -c 'diff <(git -C "$0" diff --cached) <(git diff main...plan/k)' "$review"
expect_ok "a second review replaces it" card OPEN=worktree
expect_ok "make review-done removes it" make -s review-done P=k
expect_ok "leaving the branch as it was" bash -c '[[ ! -e $0 && $(git rev-parse plan/k) == "$1" &&
  $(git worktree list | wc -l) == 1 ]]' "$review" "$tip"

mkdir -p "$work/fake" # a delta that records how it was run and what it was given
printf '#!/usr/bin/env bash\necho "$*" >%q/delta-args\ncat >%q/delta-in\n' "$work" "$work" >"$work/fake/delta"
chmod +x "$work/fake/delta"
PATH="$work/fake:$PATH" card OPEN=term
expect_ok "OPEN=term runs delta side by side on the diff alone" \
  bash -c '[[ $(cat "$0/delta-args") == --side-by-side ]] && diff "$0/delta-in" <(git diff --no-color main...plan/k) &&
  grep -qx "+- slow on big repos" "$0/delta-in"' "$work"
no_delta=$(tr ':' '\n' <<<"$PATH" | grep -vxF "$(dirname "$(command -v delta)")" | paste -sd:)
env PATH="$no_delta" make -s review P=k OPEN=term >"$work/card" 2>&1
shows "without delta it says so and shows plain git diff" 'delta not found' '^\+- slow on big repos$'

# --- 30. make merge refuses a plan branch that is checked out or being rebased ----------
fresh
verify_plan h "touch $work/ran-h"
behind h
wt=$work/wt-h
git worktree add -q "$wt" plan/h
main=$(git rev-parse main) tip=$(git rev-parse plan/h)
expect_fail "a checked-out plan branch refuses the merge" "checked out in .*wt-h.*Next: git -C .*wt-h switch --detach" \
  "${pinned[@]}" make -s merge P=h CONFIRM="$(rebased plan/h)"
expect_ok "before anything ran or moved" bash -c '[[ ! -e $2/ran-h && $(git rev-parse main) == "$0" &&
  $(git rev-parse plan/h) == "$1" ]]' "$main" "$tip" "$work"
git -C "$wt" switch -q --detach
expect_ok "a worktree detached at the tip does not stop it" "${pinned[@]}" make -s merge P=h CONFIRM="$(rebased plan/h)"
expect_ok "and the branch moved to the merged tip" bash -c '[[ $(git rev-parse plan/h) == $(git rev-parse main~1) ]]'
git worktree remove -f "$wt"
refs=$(git for-each-ref)
expect_fail "a slug that climbs out of refs is refused" "is not a plan name" make -s merge P=a/../b CONFIRM=x
expect_ok "and nothing moved" bash -c '[[ $(git for-each-ref) == "$0" ]]' "$refs"
fresh
wt=$work/wt-k
verify_plan k "git -C $wt switch -q plan/k"
behind k
git worktree add -q --detach "$wt" plan/k
main=$(git rev-parse main)
expect_fail "a branch checked out while verify runs is not moved" "checked out in .*wt-k" \
  "${pinned[@]}" make -s merge P=k CONFIRM="$(rebased plan/k)"
expect_ok "and main did not move" bash -c '[[ $(git rev-parse main) == "$0" ]]' "$main"
git worktree remove -f "$wt"

fresh
verify_plan r 'test -n ok'
behind r
wt=$work/wt-r
git worktree add -q "$wt" plan/r
git -C "$wt" rebase -q --exec false main >/dev/null 2>&1 || true # paused, so the worktree is detached
main=$(git rev-parse main) tip=$(git rev-parse plan/r)
expect_fail "a paused rebase of the branch refuses the merge" "being rebased in .*wt-r" \
  "${pinned[@]}" make -s merge P=r CONFIRM="$(rebased plan/r)"
expect_ok "and nothing moved" \
  bash -c '[[ $(git rev-parse main) == "$0" && $(git rev-parse plan/r) == "$1" ]]' "$main" "$tip"
git -C "$wt" rebase --abort
git worktree remove -f "$wt"

# --- 31. the owner's commands refuse outside the dev shell ------------------------------
fresh
plan n draft
git add plans/n.md
git commit -q -m "docs(plans): add n"
git branch plan/n
outside=$(git for-each-ref && git status --porcelain && cat plans/n.md)
mkdir -p "$work/bsd" # a realpath without -m, as macOS ships outside the dev shell
printf '#!/usr/bin/env bash\necho "realpath: illegal option -- m" >&2\nexit 1\n' >"$work/bsd/realpath"
chmod +x "$work/bsd/realpath"
for target in merge push approve; do
  expect_fail "make $target outside the dev shell refuses" "outside the dev shell.*Next: nix develop --command make $target \\(owner" \
    env PATH="$work/bsd:$PATH" make -s "$target" P=n CONFIRM=x
done
expect_ok "leaving main, the branch and the plans as they were" \
  bash -c '[[ $(git for-each-ref && git status --porcelain && cat plans/n.md) == "$0" ]]' "$outside"

echo
echo "$pass passed, $fail failed"
exit $((fail > 0))
