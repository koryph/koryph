#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# The shared workflow's guard rails, exercised end to end in a throwaway clone with a throwaway
# SSH key and a local bare "origin": never the real key, never a real remote. The clone gets
# this working tree's scripts, hooks and Makefile, so a test can fail before its fix is written.
#   make test-workflow
# shellcheck disable=SC2016 # single-quoted checks are evaluated by the bash -c they are passed to
set -uo pipefail

src=$(git rev-parse --show-toplevel)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
pass=0 fail=0
ok() {
  echo "PASS  $*"
  pass=$((pass + 1))
}
no() {
  echo "FAIL  $*"
  fail=$((fail + 1))
}
expect_ok() {
  local d=$1
  shift
  if "$@" >"$work/out" 2>&1; then ok "$d"; else
    no "$d"
    sed 's/^/      /' "$work/out"
  fi
}
expect_fail() {
  local d=$1
  shift
  if "$@" >"$work/out" 2>&1; then no "$d (was allowed)"; else ok "$d"; fi
}

# --- set up: a clone whose main carries this working tree's workflow files -------------
git clone -q "$src" "$work/r"
cd "$work/r" || exit 1
git switch -q -C main
git remote remove origin
for f in scripts .githooks Makefile .claude; do rm -rf "./$f" && cp -R "$src/$f" "./$f"; done
git config core.hooksPath .githooks
git config user.email test@example.com # the throwaway key's principal, so the author check passes
ssh-keygen -q -t ed25519 -N "" -C test -f "$work/key"
{
  grep '^#' allowed_signers
  echo "test@example.com $(cut -d' ' -f1,2 "$work/key.pub")"
} >"$work/signers"
mv "$work/signers" allowed_signers
mkdir -p docs/user
git add -A
git commit -q --no-verify -m "test: working-tree workflow and a throwaway key" # setup only
export PLAN_SIGNING_KEY=$work/key

plan() { # slug status
  printf -- '---\nissue: none\nspec: none\nstatus: %s\nfiles:\n  - docs/user/*\nverify: []\n---\n\n# %s\n' "$2" "$1" >"plans/$1.md"
}
approved_plan() { # slug: a draft committed on main, then a signed approval
  plan "$1" draft && git add "plans/$1.md" && git commit -q -m "docs(plans): add $1"
  make -s approve P="$1" >/dev/null
}

# --- 1. Conventional Commits ----------------------------------------------------------
echo "x" >docs/user/a.md && git add docs/user/a.md
expect_fail "commit-msg refuses a non-conventional subject" git commit -q -m "added a file"
expect_ok "commit-msg accepts docs(user): ..." git commit -q -m "docs(user): add a"

# --- 2. unsigned approval is refused ---------------------------------------------------
plan t approved && git add plans/t.md && git commit -q -m "docs(plans): add t unsigned"
git switch -q -c plan/t
echo "t" >docs/user/t.md && git add docs/user/t.md
expect_fail "scope guard refuses work under an unsigned approval" git commit -q -m "docs(user): add t"
git reset -q && rm docs/user/t.md && git switch -q main

# --- 3. signed approval is accepted ------------------------------------------------------
plan t draft && git add plans/t.md && git commit -q -m "docs(plans): t back to draft"
expect_ok "make approve signs the approval" make -s approve P=t
expect_ok "approval commit verifies as G" bash -c "[[ \$(git -c gpg.ssh.allowedSignersFile=allowed_signers log -1 --format=%G?) == G ]]"
git switch -q plan/t && git rebase -q main
echo "t" >docs/user/t.md && git add docs/user/t.md
expect_ok "scope guard accepts work under a signed approval" git commit -q -m "docs(user): add t"
echo "x" >>Makefile && git add Makefile
expect_fail "scope guard still refuses files outside the plan" git commit -q -m "build: touch makefile"
git reset -q && git checkout -q Makefile && git switch -q main

# --- 4. merge fast-forwards --------------------------------------------------------------
expect_fail "make merge with a wrong CONFIRM refuses" make -s merge P=t CONFIRM=wrong
expect_ok "make merge fast-forwards" make -s merge P=t CONFIRM=t
expect_ok "no merge commits on main (from make merge)" bash -c '[[ -z $(git rev-list --merges main) ]]'
expect_ok "plan t marked done" bash -c '[[ $(yq --front-matter=extract .status plans/t.md) == done ]]'

# --- 5. a branch behind main is rebased, then merged on the second run -----------------
approved_plan u
git switch -q -c plan/u && echo "u" >docs/user/u.md && git add docs/user/u.md && git commit -q -m "docs(user): add u"
git switch -q main && echo "more" >>docs/user/a.md && git add docs/user/a.md && git commit -q -m "docs(user): extend a"
expect_fail "make merge rebases a stale branch and stops" make -s merge P=u CONFIRM=u
expect_ok "branch is now on top of main" git merge-base --is-ancestor main plan/u
expect_ok "second make merge fast-forwards" make -s merge P=u CONFIRM=u

# --- 6. review finding 1: a rename cannot hide a protected file --------------------------
approved_plan r
git switch -q -c plan/r
git mv allowed_signers docs/user/moved
expect_fail "scope guard sees the source of a rename" git commit -q -m "docs(user): move signers"
git reset -q --hard && git switch -q main

# --- 7. review finding 1: a missing trust file fails closed ------------------------------
approved_plan m
git rm -q allowed_signers && git commit -q --no-verify -m "test: drop signers" # setup only
git switch -q -c plan/m
echo "m" >docs/user/m.md && git add docs/user/m.md
expect_fail "no allowed_signers on main: work is refused" git commit -q -m "docs(user): add m"
git reset -q && rm -f docs/user/m.md && git switch -q main
git revert --no-commit HEAD && git commit -q --no-verify -m "test: restore signers" # setup only

# --- 8. review finding 4: a tag named main does not replace the branch -------------------
approved_plan g
git tag main "$(git rev-list --max-parents=0 HEAD)" # the root commit, before any plan
git switch -q -c plan/g
echo "g" >docs/user/g.md && git add docs/user/g.md
expect_ok "policy reads use the main branch, not a main tag" git commit -q -m "docs(user): add g"
git switch -q main && git tag -d main >/dev/null

# --- 9. review finding 7: every commit on the branch is checked at merge ---------------
approved_plan w
git switch -q -c plan/w
echo "w" >docs/user/w.md && git add docs/user/w.md && git commit -q -m "docs(user): add w"
echo "#" >>Makefile && git add Makefile && git commit -q --no-verify -m "build: sneak" # setup only
git revert --no-commit HEAD && git commit -q --no-verify -m "build: unsneak"           # setup only
git switch -q main
expect_fail "make merge refuses an out-of-scope commit even when reverted" make -s merge P=w CONFIRM=w

# --- 10. review finding 9: approve commits only the plan ---------------------------------
plan a draft && git add plans/a.md && git commit -q -m "docs(plans): add a"
echo "x" >plans/aXmd && git add plans/aXmd
expect_fail "make approve refuses when anything else is staged" make -s approve P=a
expect_ok "nothing but the plan was committed" bash -c '! git show --name-only --format= HEAD | grep -q aXmd'
git reset -q && rm -f plans/aXmd

# --- 11. review finding 10: a failed range walk is not "linear" ----------------------------
expect_fail "check-range refuses a range git cannot walk" scripts/plan.sh check-range "" 0000000000000000000000000000000000000000

# --- 12. review finding 14: trailers come from the branch; long messages pass -------------
approved_plan x && git switch -q -c plan/x
echo "x" >docs/user/x.md && git add docs/user/x.md
printf 'docs(user): add x\n\nPlan: plans/wrong.md\n' >"$work/msg"
git commit -q -F "$work/msg"
expect_ok "branch-derived Plan trailer wins" bash -c 'git log -1 --format=%B | grep -qx "Plan: plans/x.md"'
echo "y" >docs/user/y.md && git add docs/user/y.md
{
  echo "docs(user): add y"
  echo
  yes "body line" | head -n 50000
} >"$work/long"
expect_ok "a very long message is accepted" git commit -q -F "$work/long"
git switch -q main

# --- 13. review finding 13: the format check reads staged content ------------------------
git switch -q plan/x
printf '# Title\n\n* bullet\n' >docs/user/fmt.md && git add docs/user/fmt.md
printf '# Title\n\n- bullet\n' >docs/user/fmt.md # working tree formatted, index not
expect_fail "format check judges what is staged, not the working tree" git commit -q -m "docs(user): add fmt"
git reset -q && rm -f docs/user/fmt.md && git switch -q main

# Later sections start from a clean main whatever earlier ones left behind.
git switch -q -f main && git reset -q --hard && git clean -fdq

# --- 14. push: fast-forward only, linear only -------------------------------------------
git init -q --bare "$work/origin.git" && git remote add origin "$work/origin.git"
expect_fail "make push with a wrong CONFIRM refuses" make -s push CONFIRM=0000000
expect_ok "make push pushes a fast-forward" make -s push CONFIRM="$(git rev-parse --short main)"
git switch -q -c side && echo s >docs/user/s.md && git add docs/user/s.md && git commit -q --no-verify -m "docs(user): s" # setup only
git switch -q main && git merge -q --no-ff --no-verify -m "chore: merge side" side
expect_fail "make push refuses merge commits" make -s push CONFIRM="$(git rev-parse --short main)"
expect_fail "pre-push refuses merge commits on a raw push" git push -q origin main
git reset -q --hard HEAD~1
git commit -q --allow-empty --no-verify -m "chore: diverge"
git push -q origin main 2>/dev/null
git reset -q --hard HEAD~1 && git commit -q --allow-empty --no-verify -m "chore: other"
expect_fail "make push refuses a diverged origin/main" make -s push CONFIRM="$(git rev-parse --short main)"
expect_fail "pre-push refuses a non-fast-forward" git push -q origin +main
expect_fail "pre-push refuses deleting main on the remote" git push -q origin :main

# --- 15. docs index, including review finding 22 -----------------------------------------
echo "# orphan" >docs/dev/orphan.md
expect_fail "make lint-docs refuses an unlisted page" make -s lint-docs
rm docs/dev/orphan.md
echo "# orphan" >docs/orphan.md
expect_fail "make lint-docs refuses an unlisted top-level page" make -s lint-docs
rm docs/orphan.md

echo
echo "$pass passed, $fail failed"
((fail == 0))
