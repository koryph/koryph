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
clean_main() {
  git switch -q -f main
  git reset -q --hard
  git clean -fdq
}

# --- 1. Conventional Commits ----------------------------------------------------------
echo "x" >docs/user/a.md
git add docs/user/a.md
expect_fail "commit-msg refuses a non-conventional subject" "Conventional Commits" git commit -q -m "added a file"
expect_ok "commit-msg accepts docs(user): ..." git commit -q -m "docs(user): add a"

# --- 2. unsigned approval is refused ---------------------------------------------------
plan t approved
git add plans/t.md
git commit -q -m "docs(plans): add t unsigned"
git switch -q -c plan/t
echo "t" >docs/user/t.md
git add docs/user/t.md
expect_fail "scope guard refuses work under an unsigned approval" "not signed" git commit -q -m "docs(user): add t"
git reset -q
rm docs/user/t.md
git switch -q main

# --- 3. signed approval is accepted ------------------------------------------------------
plan t draft
git add plans/t.md
git commit -q -m "docs(plans): t back to draft"
expect_ok "make approve signs the approval" make -s approve P=t
expect_ok "approval commit verifies as G" bash -c "[[ \$(git -c gpg.ssh.allowedSignersFile=allowed_signers log -1 --format=%G?) == G ]]"
git switch -q plan/t
git rebase -q main
echo "t" >docs/user/t.md
git add docs/user/t.md
expect_ok "scope guard accepts work under a signed approval" git commit -q -m "docs(user): add t"
echo "x" >>Makefile
git add Makefile
expect_fail "scope guard still refuses files outside the plan" "Makefile is outside" git commit -q -m "build: touch makefile"
git reset -q
git checkout -q Makefile
git switch -q main

# --- 4. review finding 5: only a key in allowed_signers approves --------------------------
plan k draft
git add plans/k.md
git commit -q -m "docs(plans): add k"
expect_fail "approval signed by an unlisted SSH key is refused" "not signed by a key" \
  env PLAN_SIGNING_KEY="$work/stranger" make -s approve P=k
clean_main

# --- 5. merge fast-forwards the confirmed commit (review finding 6) ----------------------
git switch -q plan/t
git rebase -q main
git switch -q main # section 4 moved main
expect_fail "make merge with the plan name as CONFIRM refuses" "does not match" make -s merge P=t CONFIRM=t
seen=$(short plan/t)
git switch -q plan/t
echo "late" >docs/user/late.md
git add docs/user/late.md
git commit -q -m "docs(user): change after review"
git switch -q main
expect_fail "make merge refuses a branch that moved after it was confirmed" "does not match" \
  make -s merge P=t CONFIRM="$seen"
expect_ok "make merge fast-forwards (CONFIRM may be longer than 12)" make -s merge P=t CONFIRM="$(git rev-parse plan/t | cut -c1-16)"
expect_ok "no merge commits on main (from make merge)" bash -c '[[ -z $(git rev-list --merges main) ]]'
expect_ok "plan t marked done" bash -c '[[ $(yq --front-matter=extract .status plans/t.md) == done ]]'

# --- 6. a branch behind main is rebased, then merged on the second run -----------------
approved_plan u
git switch -q -c plan/u
echo "u" >docs/user/u.md
git add docs/user/u.md
git commit -q -m "docs(user): add u"
git switch -q main
echo "more" >>docs/user/a.md
git add docs/user/a.md
git commit -q -m "docs(user): extend a"
expect_fail "make merge rebases a stale branch and stops" "was rebased onto main" make -s merge P=u CONFIRM=x
expect_ok "branch is now on top of main" git merge-base --is-ancestor main plan/u
expect_ok "second make merge fast-forwards" make -s merge P=u CONFIRM="$(short plan/u)"

# --- 7. review finding 12: a failed done step leaves main fast-forwarded and clean -------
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
expect_fail "make merge reports a failed done step" "marking it done failed" \
  env PATH="$work/bin:$PATH" make -s merge P=d CONFIRM="$(short plan/d)"
expect_ok "main is at the confirmed tip" bash -c '[[ $(git rev-parse main) == $(git rev-parse plan/d) ]]'
expect_ok "the index and working tree are clean" bash -c 'git diff --quiet && git diff --cached --quiet'
expect_ok "the plan on main is intact, still approved" bash -c '[[ $(yq --front-matter=extract .status plans/d.md) == approved ]]'
clean_main

# --- 8. review finding 1: a rename cannot hide a protected file --------------------------
approved_plan r
git switch -q -c plan/r
git mv allowed_signers docs/user/moved
expect_fail "scope guard sees the source of a rename" "allowed_signers is outside" git commit -q -m "docs(user): move signers"
clean_main

# --- 9. review finding 1: a missing trust file fails closed ------------------------------
approved_plan m
git rm -q allowed_signers
git commit -q --no-verify -m "test: drop signers" # setup only
git switch -q -c plan/m
echo "m" >docs/user/m.md
git add docs/user/m.md
expect_fail "no allowed_signers on main: work is refused" "no allowed_signers on main" git commit -q -m "docs(user): add m"
clean_main
git revert --no-commit HEAD
git commit -q --no-verify -m "test: restore signers" # setup only

# --- 10. review finding 4: a tag named main does not replace the branch ------------------
approved_plan g
git tag main "$base" # the setup commit, before any plan
git switch -q -c plan/g
echo "g" >docs/user/g.md
git add docs/user/g.md
expect_ok "policy reads use the main branch, not a main tag" git commit -q -m "docs(user): add g"
git switch -q main
echo "g" >docs/user/g-main.md
git add docs/user/g-main.md
expect_ok "with a main tag, committing on the main branch still works" git commit -q -m "docs(user): add g on main"
git tag -d main >/dev/null

# --- 11. review finding 7: every commit on the branch is checked at merge ---------------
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

# --- 12. review finding 9: approve commits only the plan ---------------------------------
plan a draft
git add plans/a.md
git commit -q -m "docs(plans): add a"
echo "x" >plans/aXmd
git add plans/aXmd
expect_fail "make approve refuses when anything else is staged" "only plans/a.md may have changes" make -s approve P=a
expect_ok "nothing but the plan was committed" bash -c 'files=$(git show --name-only --format= HEAD) && ! grep -qx plans/aXmd <<<"$files"'
clean_main

# --- 13. review finding 10: a range git cannot walk is not "linear" ----------------------
expect_fail "check-range refuses a range git cannot walk" "no commit" \
  scripts/plan.sh check-range "" 0000000000000000000000000000000000000000

# --- 14. review finding 14: trailers come from the branch; long messages pass -------------
approved_plan x
git switch -q -c plan/x
echo "x" >docs/user/x.md
git add docs/user/x.md
printf 'docs(user): add x\n\nplan:\tplans/earlier.md\n' >"$work/msg"
expect_fail "a Plan trailer that disagrees with the branch is refused, in any spelling" "come from the branch" \
  git commit -q -F "$work/msg"
printf 'docs(user): add x\n\nbody\n\n---\n\nPlan: plans/wrong.md\n' >"$work/msg"
expect_fail "a Plan trailer after a --- line is checked too" "come from the branch" git commit -q -F "$work/msg"
printf 'docs(user): add x\n\nPlan: plans/x.md\nPlan: plans/x.md\n' >"$work/msg"
expect_fail "a repeated Plan trailer is refused" "more than one" git commit -q -F "$work/msg"
printf 'docs(user): add x\n\nPlan: step one stays in the body.\n\nPlan: plans/x.md\nIssue: none\n' >"$work/msg"
expect_ok "matching trailers are accepted (an amend keeps them)" git commit -q -F "$work/msg"
expect_ok "exactly one Plan trailer, from the branch" bash -c '[[ $(git log -1 --format=%B | grep -c "^Plan: plans/x.md$") == 1 ]]'
expect_ok "exactly one Issue trailer, from the plan" bash -c '[[ $(git log -1 --format=%B | grep -c "^Issue: ") == 1 ]]'
expect_ok "body prose that starts with Plan: is kept" bash -c 'git log -1 --format=%B | grep -qx "Plan: step one stays in the body."'
printf 'docs(user): add x2\n\nbody\n\n---\n\nPlan-Note: a\nIssue-Link: b\n' >"$work/msg"
echo "x2" >docs/user/x2.md
git add docs/user/x2.md
expect_ok "longer keys such as Plan-Note do not stand in for Plan" git commit -q -F "$work/msg"
expect_ok "the Plan and Issue trailers were added" bash -c 't=$(git log -1 --format="%(trailers:only)") && grep -qx "Plan: plans/x.md" <<<"$t" && grep -qx "Issue: none" <<<"$t"'
printf 'docs(user): add x3\n\nPlan: plans/x.md\n# Release notes context\nIssue: none\n' >"$work/msg"
echo "x3" >docs/user/x3.md
git add docs/user/x3.md
expect_ok "a complete message is committed unchanged" git commit -q -F "$work/msg"
expect_ok "a # line between trailers is kept" bash -c 'git log -1 --format=%B | grep -qx "# Release notes context"'
# Each case either commits with both trailers and every line kept, or is refused with the
# trailers to add by hand; anything else fails.
# shellcheck disable=SC2329 # invoked through expect_ok
trailer_case() { # subject message-body
  printf '%s\n\n%b' "$1" "$2" >"$work/msg"
  local file="docs/user/${1##* }.md" # one file per case, named after the subject's last word
  echo "$1" >"$file"
  git add "$file"
  if git commit -q -F "$work/msg" 2>"$work/err"; then
    local body t
    body=$(git log -1 --format=%B)
    t=$(git log -1 --format="%(trailers:only)")
    [[ $(git log -1 --format=%s) == "$1" ]] && grep -qx "Plan: plans/x.md" <<<"$t" && grep -qx "Issue: none" <<<"$t" &&
      while IFS= read -r line; do grep -qxF -- "$line" <<<"$body" || return 1; done < <(printf '%b' "$2")
  else
    git reset -q -- "$file" # a refused case leaves nothing staged for the next one
    grep -q "add the trailers yourself" "$work/err"
  fi
}
expect_ok "after a blank line and a # footer: both trailers, or refused" trailer_case "docs(user): add x4" 'Plan: plans/x.md\n\n# footer\n'
expect_ok "a # line between trailers is never silently dropped" trailer_case "docs(user): add x6" 'Plan: plans/x.md\n# Release notes context\nReviewed-by: r\n'
git config trailer.ifMissing doNothing
expect_ok "trailer.ifMissing=doNothing does not suppress the trailers" trailer_case "docs(user): add x7" 'body\n'
git config --unset trailer.ifMissing
git reset -q
printf 'docs(user): add x5\n\nbody\n' >"$work/msg"
echo "x5" >docs/user/x5.md
git add docs/user/x5.md
expect_ok "git commit -v: trailers land above the cut line" env GIT_EDITOR=true git commit -q -v -e -F "$work/msg"
expect_ok "and git sees both" bash -c 't=$(git log -1 --format="%(trailers:only)") && grep -qx "Plan: plans/x.md" <<<"$t" && grep -qx "Issue: none" <<<"$t"'
echo "y" >docs/user/y.md
git add docs/user/y.md
{
  echo "docs(user): add y"
  echo
  yes "body line" | head -n 50000 || true
} >"$work/long"
expect_ok "a very long message is accepted" git commit -q -F "$work/long"

# --- 15. review finding 13: the format check reads staged content; unusual names ----------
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
expect_ok "make merge checks a tab-named path by its real name" make -s merge P=x CONFIRM="$(short plan/x)"

# --- 16. push: fast-forward only, linear only, secrets per destination -----------------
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

# --- 17. docs index, on the clean setup commit (review finding 22) ----------------------
clean_main
git switch -q --detach "$base"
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
