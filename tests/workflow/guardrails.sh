#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# The shared workflow's guard rails, exercised end to end in a throwaway clone with throwaway
# SSH keys and local bare remotes: never the real key, never a real remote. The clone gets this
# working tree's scripts, hooks and Makefile, so a test can fail before its fix is written.
#   make test-workflow
# shellcheck disable=SC2016 # single-quoted checks are evaluated by the bash -c they are passed to
set -euo pipefail

src=$(git rev-parse --show-toplevel)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
# A setup step that fails would make later results meaningless, so it stops the suite.
trap 'echo "ABORT setup failed at line $LINENO"; exit 2' ERR

# The owner's global git settings (signing, hooks, aliases) must not change outcomes.
: >"$work/gitconfig"
export GIT_CONFIG_GLOBAL=$work/gitconfig GIT_CONFIG_NOSYSTEM=1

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
expect_fail() { # description reason-pattern command...: must fail, and for that reason
  local d=$1 why=$2
  shift 2
  if "$@" >"$work/out" 2>&1; then
    no "$d (was allowed)"
  elif grep -qE -- "$why" "$work/out"; then ok "$d"; else
    no "$d (failed, but not with /$why/)"
    sed 's/^/      /' "$work/out"
  fi
}
short() { git rev-parse "$1" | cut -c1-12; } # the token make merge and make push print

# --- set up: a clone whose main carries this working tree's workflow files -------------
git clone -q "$src" "$work/r"
cd "$work/r"
git switch -q -C main
git remote remove origin
for f in scripts .githooks Makefile .claude; do
  rm -rf "./$f"
  cp -R "$src/$f" "./$f"
done
git config core.hooksPath .githooks
git config user.name test
git config user.email test@example.com # the throwaway key's principal, so the author check passes
for k in key other1 other2 stranger; do ssh-keygen -q -t ed25519 -N "" -C "$k" -f "$work/$k"; done
# Several signers, ours last, one principal that looks like a key type: approval must still work.
{
  grep '^#' allowed_signers || true
  echo "ssh-bot@example.com $(cut -d' ' -f1,2 "$work/other1.pub")"
  echo "a@example.com,b@example.com $(cut -d' ' -f1,2 "$work/other2.pub")"
  echo "test@example.com $(cut -d' ' -f1,2 "$work/key.pub")"
} >"$work/signers"
mv "$work/signers" allowed_signers
mkdir -p docs/user
git add -A
git commit -q --no-verify -m "test: working-tree workflow and throwaway keys" # setup only
base=$(git rev-parse HEAD)
export PLAN_SIGNING_KEY=$work/key

plan() { # slug status
  printf -- '---\nissue: none\nspec: none\nstatus: %s\nfiles:\n  - docs/user/*\nverify: []\n---\n\n# %s\n' "$2" "$1" >"plans/$1.md"
}
approved_plan() { # slug: a draft committed on main, then a signed approval
  plan "$1" draft
  git add "plans/$1.md"
  git commit -q -m "docs(plans): add $1"
  make -s approve P="$1" >/dev/null
}
add_file() { # name: stage a new in-scope file
  echo "$1" >"docs/user/$1.md"
  git add "docs/user/$1.md"
}
plan_branch() { # slug: plan/SLUG with one in-scope commit, then back on main
  git switch -q -c "plan/$1"
  add_file "$1"
  git commit -q -m "docs(user): add $1"
  git switch -q main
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
  for ref in $(git for-each-ref --format='%(refname)' refs/heads refs/tags); do
    [[ $ref == refs/heads/main ]] || git update-ref -d "$ref"
  done
  for r in $(git remote); do git remote remove "$r"; done
}

# --- 1. commit-msg: Conventional Commits ------------------------------------------------
fresh
add_file conv
expect_fail "commit-msg refuses a non-conventional subject" "Conventional Commits" git commit -q -m "added a file"
expect_ok "commit-msg accepts docs(user): ..." git commit -q -m "docs(user): add conv"
add_file long
{
  echo "docs(user): add long"
  echo
  yes "body line" | head -n 50000 || true
} >"$work/long"
expect_ok "a very long message is accepted" git commit -q -F "$work/long"

# --- 2. scope guard: an unsigned approval is refused -------------------------------------
fresh
plan unsigned approved
git add plans/unsigned.md
git commit -q -m "docs(plans): add unsigned"
git switch -q -c plan/unsigned
add_file unsigned
expect_fail "scope guard refuses work under an unsigned approval" "not signed" git commit -q -m "docs(user): add unsigned"

# --- 3. scope guard: a signed approval admits the plan's files, and only those ------------
fresh
plan signed draft
git add plans/signed.md
git commit -q -m "docs(plans): add signed"
expect_ok "make approve signs the approval" make -s approve P=signed
expect_ok "approval commit verifies as G" bash -c "[[ \$(git -c gpg.ssh.allowedSignersFile=allowed_signers log -1 --format=%G?) == G ]]"
git switch -q -c plan/signed
add_file signed
expect_ok "scope guard accepts work under a signed approval" git commit -q -m "docs(user): add signed"
echo "x" >>Makefile
git add Makefile
expect_fail "scope guard still refuses files outside the plan" "Makefile is outside" git commit -q -m "build: touch makefile"

# --- 4. make approve: only a key in allowed_signers approves -----------------------------
fresh
plan stranger draft
git add plans/stranger.md
git commit -q -m "docs(plans): add stranger"
expect_fail "approval signed by an unlisted SSH key is refused" "not signed by a key" \
  env PLAN_SIGNING_KEY="$work/stranger" make -s approve P=stranger

# --- 5. make merge: fast-forwards only the confirmed commit ------------------------------
fresh
approved_plan confirm
plan_branch confirm
expect_fail "make merge with the plan name as CONFIRM refuses" "does not match" make -s merge P=confirm CONFIRM=confirm
seen=$(short plan/confirm)
git switch -q plan/confirm
add_file late
git commit -q -m "docs(user): change after review"
git switch -q main
expect_fail "make merge refuses a branch that moved after it was confirmed" "does not match" \
  make -s merge P=confirm CONFIRM="$seen"
expect_ok "make merge fast-forwards (CONFIRM may be longer than 12)" \
  make -s merge P=confirm CONFIRM="$(git rev-parse plan/confirm | cut -c1-16)"
expect_ok "no merge commits on main (from make merge)" bash -c '[[ -z $(git rev-list --merges main) ]]'
expect_ok "the merged plan is marked done" bash -c '[[ $(yq --front-matter=extract .status plans/confirm.md) == done ]]'

# --- 6. make merge: a branch behind main is rebased, then merged on the second run --------
fresh
approved_plan stale
plan_branch stale
add_file ahead
git commit -q -m "docs(user): add ahead"
expect_fail "make merge rebases a stale branch and stops" "was rebased onto main" make -s merge P=stale CONFIRM=x
expect_ok "branch is now on top of main" git merge-base --is-ancestor main plan/stale
expect_ok "second make merge fast-forwards" make -s merge P=stale CONFIRM="$(short plan/stale)"

# --- 7. make merge: a failed done step leaves main fast-forwarded and clean --------------
fresh
approved_plan failed
plan_branch failed
mkdir -p "$work/bin" # a yq that fails only when editing in place, to fail the done step
# It also empties the file first, as a crash mid-write would.
printf '#!/usr/bin/env bash\nfor a; do [[ $a == -i ]] && { : >"${@: -1}"; exit 73; }; done\nexec %q "$@"\n' "$(command -v yq)" >"$work/bin/yq"
chmod +x "$work/bin/yq"
expect_fail "make merge reports a failed done step" "marking it done failed" \
  env PATH="$work/bin:$PATH" make -s merge P=failed CONFIRM="$(short plan/failed)"
expect_ok "main is at the confirmed tip" bash -c '[[ $(git rev-parse main) == $(git rev-parse plan/failed) ]]'
expect_ok "the index and working tree are clean" bash -c 'git diff --quiet && git diff --cached --quiet'
expect_ok "the plan on main is intact, still approved" bash -c '[[ $(yq --front-matter=extract .status plans/failed.md) == approved ]]'

# --- 8. scope guard: a rename cannot hide a protected file --------------------------------
fresh
approved_plan rename
git switch -q -c plan/rename
git mv allowed_signers docs/user/moved
expect_fail "scope guard sees the source of a rename" "allowed_signers is outside" git commit -q -m "docs(user): move signers"

# --- 9. scope guard: a missing trust file fails closed -----------------------------------
fresh
approved_plan trust
git rm -q allowed_signers
git commit -q --no-verify -m "test: drop signers" # setup only
git switch -q -c plan/trust
add_file trust
expect_fail "no allowed_signers on main: work is refused" "no allowed_signers on main" git commit -q -m "docs(user): add trust"

# --- 10. policy reads: a tag named main does not stand in for the branch -----------------
fresh
approved_plan tag
git tag main "$base" # the setup commit, before the plan existed
git switch -q -c plan/tag
add_file tag
expect_ok "policy reads use the main branch, not a main tag" git commit -q -m "docs(user): add tag"
git switch -q main
add_file tag-main
expect_ok "with a main tag, committing on the main branch still works" git commit -q -m "docs(user): add tag on main"

# --- 11. make merge: every commit on the branch is checked, not the net diff --------------
fresh
approved_plan every
git switch -q -c plan/every
add_file every
git commit -q -m "docs(user): add every"
echo "#" >>Makefile
git add Makefile
git commit -q --no-verify -m "build: sneak" # setup only
git revert --no-commit HEAD
git commit -q --no-verify -m "build: unsneak" # setup only
git switch -q main
expect_fail "make merge refuses an out-of-scope commit even when reverted" "Makefile is outside" \
  make -s merge P=every CONFIRM="$(short plan/every)"

# --- 12. make approve: commits only the plan ---------------------------------------------
fresh
plan only draft
git add plans/only.md
git commit -q -m "docs(plans): add only"
echo "x" >plans/onlyXmd
git add plans/onlyXmd
expect_fail "make approve refuses when anything else is staged" "only plans/only.md may have changes" make -s approve P=only
expect_ok "nothing but the plan was committed" bash -c 'files=$(git show --name-only --format= HEAD) && ! grep -qx plans/onlyXmd <<<"$files"'

# --- 13. check-range: a range git cannot walk is not "linear" -----------------------------
fresh
expect_fail "check-range refuses a range git cannot walk" "no commit" \
  scripts/plan.sh check-range "" 0000000000000000000000000000000000000000

# --- 14. commit-msg: Plan and Issue trailers come from the branch's plan ------------------
fresh
approved_plan trailers
git switch -q -c plan/trailers
has_plan_trailer='git log -1 --format="%(trailers:only)" | grep -qx "Plan: plans/trailers.md"'
add_file refused
printf 'docs(user): add refused\n\nplan:\tplans/earlier.md\n' >"$work/msg"
expect_fail "a Plan trailer that disagrees with the branch is refused, in any spelling" "come from the branch" \
  git commit -q -F "$work/msg"
git config trailer.ifMissing doNothing # the hook's placement settings win over the clone's
printf 'docs(user): add refused\n\nbody\n' >"$work/msg"
expect_ok "a missing Plan trailer is added" git commit -q -F "$work/msg"
git config --unset trailer.ifMissing
expect_ok "the added trailer names the branch's plan" bash -c "$has_plan_trailer"
expect_ok "no Issue trailer when the plan has none" bash -c '! git log -1 --format=%B | grep -q "^Issue:"'
add_file kept
printf 'docs(user): add kept\n\nPlan: plans/trailers.md\n' >"$work/msg"
expect_ok "a matching Plan trailer is kept, not repeated" \
  bash -c 'git commit -q -F "$0" && [[ $(git log -1 --format=%B | grep -c "^Plan: ") == 1 ]]' "$work/msg"
add_file verbose
printf 'docs(user): add verbose\n\nbody\n' >"$work/msg"
expect_ok "git commit -v: the trailer lands above the cut line" \
  bash -c "GIT_EDITOR=true git commit -q -v -e -F \"\$0\" && $has_plan_trailer" "$work/msg"

# --- 15. format check: reads staged content; paths with unusual names ---------------------
fresh
approved_plan fmt
git switch -q -c plan/fmt
printf '# Title\n\n* bullet\n' >docs/user/fmt.md
git add docs/user/fmt.md
printf '# Title\n\n- bullet\n' >docs/user/fmt.md # working tree formatted, index not
expect_fail "format check judges what is staged, not the working tree" "make fmt" git commit -q -m "docs(user): add fmt"
git reset -q
rm -f docs/user/fmt.md
printf '# Tab\n' >"docs/user/tab	name.md"
git add "docs/user/tab	name.md"
expect_ok "a path with a tab is checked by its real name" git commit -q -m "docs(user): add a tab name"
git switch -q main
expect_ok "make merge checks a tab-named path by its real name" make -s merge P=fmt CONFIRM="$(short plan/fmt)"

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
    .githooks/pre-push other "$0"' "$work/other.git"
git switch -q main
git switch -q -c side
add_file side
git commit -q --no-verify -m "docs(user): side" # setup only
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
expect_fail "make lint-docs refuses an unlisted page" "does not link orphan.md" make -s lint-docs
printf '\n~~~\n[orphan](orphan.md)\n~~~\n' >>docs/dev/README.md
expect_fail "a link inside a ~~~ fence does not count" "does not link orphan.md" make -s lint-docs
git checkout -q docs/dev/README.md
printf '\nSee `[orphan](orphan.md)`.\n' >>docs/dev/README.md
expect_fail "a link inside inline code does not count" "does not link orphan.md" make -s lint-docs
git checkout -q docs/dev/README.md
printf '\n- [Orphan](orphan.md)\n' >>docs/dev/README.md
expect_ok "a real link satisfies the index" make -s lint-docs
git checkout -q docs/dev/README.md
rm docs/dev/orphan.md
echo "# orphan" >docs/orphan.md
expect_fail "make lint-docs refuses an unlisted top-level page" "does not link orphan.md" make -s lint-docs
rm docs/orphan.md

echo
echo "$pass passed, $fail failed"
exit $((fail > 0))
