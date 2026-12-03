#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# The shared workflow's guard rails, exercised end to end in a throwaway clone with throwaway
# SSH keys and local bare remotes: never the real key, never a real remote. The clone is set up
# as a project with this working tree's assets/ installed in .koryph/ by the koryph CLI built from
# it, so a test can fail before its fix is written.
#   make test-workflow
# shellcheck disable=SC2016 # single-quoted checks are evaluated by the bash -c they are passed to
set -Eeuo pipefail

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
# The CLI looks up new releases; the suite must reach neither the network nor the user's cache.
export KORYPH_NO_UPDATE_CHECK=1 XDG_CACHE_HOME=$work/xdg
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
(cd "$src" && go build -ldflags "-X main.version=$(cat VERSION) -X main.orcaMin=$(cat ORCA_MIN) -X main.commit=$(git rev-parse HEAD)" -o "$work/koryph" ./cmd/koryph)
git init -q -b main "$work/r"
cd "$work/r"
"$work/koryph" init . >/dev/null
mkdir -p docs/dev docs/user plans
touch docs/user/.gitkeep plans/.gitkeep
printf '# Docs\n\n- [Dev](dev/README.md)\n' >docs/README.md
printf '# Dev\n' >docs/dev/README.md
echo "include .koryph/workflow.mk" >Makefile
echo "Shared rules: .koryph/AGENTS.md" >AGENTS.md
echo "{ packages = import ./.koryph/nix/tools.nix; }" >flake.nix
git config core.hooksPath .koryph/hooks
git config user.name test
git config user.email test@example.com # the throwaway key's principal, so the author check passes
for k in key other1 other2 stranger author; do ssh-keygen -q -t ed25519 -N "" -C "$k" -f "$work/$k"; done
signer() { echo "$1 $(cut -d' ' -f1,2 "$work/$2.pub")"; } # principals key-name: one list line
rm -rf trust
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
git add -A
git commit -q --no-verify -m "test: working-tree workflow and throwaway keys" # setup only
base=$(git rev-parse HEAD)
export PLAN_SIGNING_KEY=$work/key

plan() { # slug status [issue]
  printf -- '---\nissue: %s\nspec: none\nstatus: %s\nsize: 1000\nfiles:\n  - docs/user/*\nverify: []\n---\n\n# %s\n' "${3:-none}" "$2" "$1" >"plans/$1.md"
}
draft_plan() { # slug [yq-expression]: a draft committed on main
  plan "$1" draft
  [[ -z ${2:-} ]] || yq --front-matter=process -i "$2" "plans/$1.md"
  git add "plans/$1.md"
  git commit -q --no-verify -m "docs(plans): add $1" # setup only
}
approved_plan() { # slug: a draft, then a signed approval
  draft_plan "$1"
  make -s approve P="$1" >/dev/null
}
start_branch() { # slug: plan/slug with docs/user/slug.md staged
  git switch -q -c "plan/$1"
  echo "$1" >"docs/user/$1.md"
  git add "docs/user/$1.md"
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
draft_plan n '.status = "approved"'
start_branch n
expect_fail "scope guard refuses work under an unsigned approval" "not signed" git commit -q -m "docs(user): add n"
git switch -q -c plan/ghost
expect_fail "scope guard refuses work without a plan on main" "no plans/ghost.md on main" git commit -q -m "docs(user): add n"

# --- 3. signed approval is accepted ------------------------------------------------------
fresh
draft_plan t
expect_ok "make approve signs the approval" make -s approve P=t
expect_ok "approval commit verifies as G" bash -c "[[ \$(git -c gpg.ssh.allowedSignersFile=trust/approvers log -1 --format=%G?) == G ]]"
start_branch t
expect_ok "scope guard accepts work under a signed approval" git commit -q -m "docs(user): add t"
echo "x" >>Makefile
git add Makefile
expect_fail "scope guard still refuses files outside the plan" "Makefile is outside" git commit -q -m "build: touch makefile"

# --- 4. make approve: only a key in trust/approvers approves -----------------------------
fresh
draft_plan k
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
start_branch c
git commit -q -m "docs(user): add c"
git switch -q main
seen=$(short plan/c)
git switch -q plan/c
echo "late" >docs/user/late.md
git add docs/user/late.md
git commit -q -m "docs(user): change after review"
git switch -q main
expect_fail "make merge refuses a branch that moved after it was confirmed" "does not match" \
  make -s merge P=c CONFIRM="$seen"
expect_ok "make merge fast-forwards (CONFIRM may be longer than 12)" make -s merge P=c CONFIRM="$(git rev-parse plan/c | cut -c1-16)"

# --- 6. a branch behind main is rebased, verified and merged in one run ----------------
verify_plan() { # slug command...: an approved plan whose verify: lists the commands
  V=$(printf '%s\n' "${@:2}") draft_plan "$1" '.verify = (strenv(V) | split("\n"))'
  make -s approve P="$1" >/dev/null
}
behind() { # slug: plan/slug adds docs/user/slug.md, then main moves on
  start_branch "$1"
  git commit -q --no-verify -m "docs(user): add $1" # setup only
  git switch -q main
  echo "more" >>docs/user/a.md
  git add docs/user/a.md
  git commit -q --no-verify -m "docs(user): extend a" # setup only
}
rebased() { # branch: its short tip once rebased onto main, as make merge rebases it
  git worktree add -q --detach "$work/predict" "$1"
  git -C "$work/predict" rebase -q --committer-date-is-author-date main
  short "$(git -C "$work/predict" rev-parse HEAD)"
  git worktree remove -f "$work/predict"
}
fresh
# Each passes only in the rebased branch: it has the branch's file and main's latest change.
verify_plan u 'test -f docs/user/u.md' 'grep -q more docs/user/a.md' 'test -z "${P+x}${OPEN+x}${FILE+x}${CONFIRM+x}"'
behind u
printf 'verify: passed\n' >"$work/note.md"
make -s review-note P=u FILE="$work/note.md" >/dev/null
want=$(rebased plan/u)
expect_ok "a behind branch whose verify commands pass merges in one run" \
  make -s merge P=u CONFIRM="$want" OPEN=x FILE=y
expect_ok "main is at the rebased tip, marked done, and the branch is deleted" \
  bash -c '[[ $(git rev-parse main~1) == "$0"* && $(yq --front-matter=extract .status plans/u.md) == done ]] &&
  ! git rev-parse -q --verify plan/u' "$want"
expect_ok "the note follows the rebase" bash -c 'git notes --ref=koryph show main~1 | grep -qx "verify: passed"'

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
draft_plan e '.verify = "test -n ok"'
make -s approve P=e >/dev/null
behind e
expect_fail "a verify: that is not a list of commands is refused" "not a list of commands" make -s merge P=e CONFIRM=x

# --- 7. a failed done step leaves main fast-forwarded and clean -------------------------
fresh
approved_plan d
start_branch d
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
start_branch m
expect_fail "no trust/approvers on main: work is refused" "no trust/approvers on main" git commit -q -m "docs(user): add m"

# --- 11. make merge checks every commit on the branch, not the net diff -----------------
fresh
approved_plan w
start_branch w
git commit -q -m "docs(user): add w"
echo "#" >>Makefile
git add Makefile
git commit -q --no-verify -m "build: sneak" # setup only
git revert --no-commit HEAD
git commit -q --no-verify -m "build: unsneak" # setup only
git switch -q main
expect_fail "make merge refuses an out-of-scope commit even when reverted" "Makefile is outside" \
  make -s merge P=w CONFIRM="$(short plan/w)"

# --- 12. make approve needs a clean main --------------------------------------------------
fresh
draft_plan a
echo "x" >plans/aXmd
git add plans/aXmd
expect_fail "make approve refuses when anything else is staged" "changes in plans/aXmd" make -s approve P=a
git reset -q --hard
echo "x" >>plans/a.md
expect_fail "make approve refuses a working-tree-only change" "changes in plans/a.md" make -s approve P=a
git reset -q --hard
echo "x" >>plans/a.md
git add plans/a.md
git show HEAD:plans/a.md >plans/a.md
expect_fail "make approve refuses a staged edit the working tree undoes" "changes in plans/a.md" make -s approve P=a
git reset -q --hard
echo "patched" >docs/user/a.md
git add docs/user/a.md
git commit -q -m "docs(user): patch a"
git format-patch -q -1 -o "$work/am"
git reset -q --hard HEAD~
echo "other" >docs/user/a.md
git add docs/user/a.md
git commit -q -m "docs(user): rewrite a"
expect_error "a patch that does not apply stops git am" "[Pp]atch failed" git am -q "$work/am"/*.patch
expect_fail "make merge refuses during a stopped git am" "a git am is in progress" make -s merge P=a CONFIRM=x
git am --abort

# --- 14. commit-msg: Plan and Issue trailers come from the branch's plan -----------------

# Plan 0004's five trailer cases.
fresh
approved_plan x
start_branch x
printf 'docs(user): add x\n\nplan:\tplans/earlier.md\n' >"$work/msg"
expect_fail "a Plan trailer that disagrees with the branch is refused, in any spelling" "come from the branch" \
  git commit -q -F "$work/msg"
printf 'docs(user): add x\n\nbody\n\nReviewed-by: Alice\n' >"$work/msg"
expect_ok "a missing Plan trailer is added, and no Issue trailer when the plan has none" \
  bash -c 'git commit -q -F "$0" && git log -1 --format="%(trailers:only)" | grep -qx "Plan: plans/x.md" &&
  ! git log -1 --format=%B | grep -q "^Issue:"' "$work/msg"
printf 'docs(user): add x2\n\nPlan: plans/x.md\n' >"$work/msg"
expect_ok "a matching Plan trailer is accepted and kept as the only one" \
  bash -c 'git commit -q --allow-empty -F "$0" && [[ $(git log -1 --format=%B | grep -c "^Plan: ") == 1 ]]' "$work/msg"
printf 'docs(user): add x5\n\nbody\n' >"$work/msg"
expect_ok "git commit -v: the Plan trailer lands above the cut line, where git sees it" \
  bash -c 'GIT_EDITOR=true git commit -q --allow-empty -v -e -F "$0" && git log -1 --format="%(trailers:only)" | grep -qx "Plan: plans/x.md"' "$work/msg"

# --- 15. the format check reads staged content; unusual names ---------------------------
fresh
approved_plan f
git switch -q -c plan/f
printf '# Title\n\n* bullet\n' >docs/user/fmt.md
git add docs/user/fmt.md
printf '# Title\n\n- bullet\n' >docs/user/fmt.md # working tree formatted, index not
expect_fail "format check judges what is staged, not the working tree" "make fmt" git commit -q -m "docs(user): add fmt"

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
expect_fail "pre-push scans a new ref's whole history, even if another remote has it" "leaks found" \
  git push -q other leak
git switch -q main
git branch -q -D leak
git switch -q -c side
echo s >docs/user/s.md
git add docs/user/s.md
git commit -q --no-verify -m "docs(user): s" # setup only
git switch -q main
git merge -q --no-ff --no-verify -m "chore: merge side" side
expect_fail "pre-push refuses merge commits on a raw push" "merge commits" git push -q origin main
git reset -q --hard HEAD~1
git commit -q --allow-empty --no-verify -m "chore: diverge"
git push -q origin main 2>/dev/null
git reset -q --hard HEAD~1
git commit -q --allow-empty --no-verify -m "chore: other"
expect_fail "pre-push refuses a non-fast-forward" "not a fast-forward" git push -q origin +main
expect_fail "pre-push refuses deleting main on the remote" "deleting main" git push -q origin :main

# --- 16b. the commit-time scans: a staged secret, and a branch that is not main or a plan -------
fresh
printf 'token = "ghp_%s"\n' Zq8mR2xT7vK4pL9wN3bY6cH1dF5gJ0sA2eU7 >docs/user/s.md
git add docs/user/s.md
expect_fail "the commit-time scan refuses a staged secret" "leaks found" git commit -q -m "docs(user): add s"
git switch -q -c feature/x
expect_fail "a commit on a branch that is neither main nor plan/<slug> is refused" "not on 'feature/x'" \
  git commit -q -m "docs(user): add s"

# --- 17. docs index: every page is linked from its index --------------------------------
fresh
echo "# orphan" >docs/dev/orphan.md
expect_error "make lint-docs refuses an unlisted page" "does not link orphan.md" make -s lint-docs
printf '\n- [Orphan](orphan.md)\n' >>docs/dev/README.md
expect_ok "a real link satisfies the index" make -s lint-docs

# --- 20. fmt.sh leaves installed files to their release ----------------------------------
fresh
printf '# Title\n\n* bullet\n' >docs/user/unformatted.md
cp docs/user/unformatted.md .koryph/unformatted.md
expect_error "fmt.sh check finds an unformatted project file" "make fmt" .koryph/scripts/fmt.sh check docs/user/unformatted.md
expect_ok "fmt.sh check ignores an unformatted file under .koryph/" .koryph/scripts/fmt.sh check .koryph/unformatted.md
expect_ok "fmt.sh write leaves it as it is" \
  bash -c '.koryph/scripts/fmt.sh write .koryph/unformatted.md && grep -qx "\* bullet" .koryph/unformatted.md'

# --- 21. hooks run from .koryph/hooks with the scripts beside them -----------------------
fresh
git config --unset core.hooksPath
expect_ok "make setup points core.hooksPath at .koryph/hooks" \
  bash -c 'make -s setup >/dev/null && [[ $(git config core.hooksPath) == .koryph/hooks ]]'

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
echo "e" >docs/user/e.md
git add docs/user/e.md
expect_fail "commit.types on main is enforced" "types: docs, build" git commit -q -m "feat(user): add e"
expect_fail "commit.scopes on main is enforced" "not in commit.scopes: user" git commit -q -m "docs(other): add e"
expect_fail "commit.subject_max on main is enforced" "keep it to 40" git commit -q -m "docs(user): add e with a subject over forty"
expect_error "config-check fails on unknown keys" "unknown key" .koryph/scripts/config-check.sh

printf 'if true;then\n echo x\nfi\n' >docs/user/u.bash
git add docs/user/u.bash
expect_fail "a [[format]] entry makes the hook refuse an unformatted file of its glob" "make fmt" \
  git commit -q -m "docs(user): add u"

echo "#" >>koryph.toml
git add koryph.toml
expect_fail "koryph.toml takes a plan even when direct_on_main matches it" "koryph.toml cannot be committed directly" \
  git commit -q -m "build(user): edit the policy"
git checkout -q HEAD koryph.toml
git rm -q koryph.toml
expect_fail "so does deleting it" "koryph.toml cannot be committed directly" git commit -q -m "build(user): drop the policy"
git checkout -q HEAD koryph.toml

bad_value() { # description reason-pattern koryph.toml-lines...: the hook refuses a commit under it
  local d=$1 why=$2
  shift 2
  on_main "$@"
  echo "$d" >docs/user/v.md
  git add docs/user/v.md
  expect_fail "$d" "$why" git commit -q -m "fix: add v"
}
bad_value "a commit.types item that is not one word is refused" "lowercase words" '[commit]' 'types = ["feat|fix"]'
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

# --- 23. trust lists: authors, adding a contributor, per project ------------------------
fresh
echo "o" >docs/user/o.md
git add docs/user/o.md
expect_fail "an author in neither list cannot commit" "nobody@example.com is not in trust/approvers or trust/authors" \
  env GIT_AUTHOR_EMAIL=nobody@example.com git commit -q -m "docs(user): add o"
expect_ok "an author only in trust/authors can" env GIT_AUTHOR_EMAIL=dev@example.com git commit -q -m "docs(user): add o"
draft_plan j '.files = ["trust/*", "docs/user/*"]'
make -s approve P=j >/dev/null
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
start_branch a
git commit -q --no-verify --author="x <nobody@example.com>" -m "docs(user): add a" # setup only
git format-patch -q -1 -o "$work/patch"
git reset -q --hard HEAD~
expect_fail "git am refuses a patch by an author in neither list" "nobody@example.com is not in" \
  git am -q "$work/patch"/*.patch
git am --abort
git am -q --no-verify "$work/patch"/*.patch # setup only
git switch -q main
expect_fail "make merge refuses an author a patch import let in" "nobody@example.com is not in" \
  make -s merge P=a CONFIRM="$(short plan/a)"

# --- 24. read_paths fills the array it is named ------------------------------------------
fresh
expect_ok "read_paths fills the named array and keeps a tab in a path" bash -c '. .koryph/scripts/lib.sh
  read_paths got printf "a\tb\0c\0" && printf -v tab "a\tb" &&
  [[ ${#got[@]} == 2 && ${got[0]} == "$tab" && ${got[1]} == c && -z ${PATHS+set} ]]'
expect_error "read_paths stops on a failed command" "failed: false\. Next: make doctor" \
  bash -c '. .koryph/scripts/lib.sh; read_paths got false; echo "not reached"'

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
no_flock=$(tr ':' '\n' <<<"$PATH" | grep -vxF "$(dirname "$(command -v flock)")" | paste -sd:)
broken "a tool missing from PATH" "tool:flock: refused to run: flock not found" env PATH="$no_flock" make -s doctor
echo "#" >>Makefile
broken "uncommitted changes in the primary checkout" "primary: .*uncommitted changes in Makefile" make -s doctor
git checkout -q Makefile
broken "an author in neither trust list" "trust: .*nobody@example.com is not in" env GIT_AUTHOR_EMAIL=nobody@example.com make -s doctor
mkdir -p "$work/crash" # a git that crashes in one check only
printf '#!%s\n[[ " $* " != *" $CRASH "* ]] || kill -SEGV $$\nexec %q "$@"\n' "$(command -v bash)" "$(command -v git)" >"$work/crash/git"
chmod +x "$work/crash/git"
broken "a check that crashes is a FAIL" "primary: " env CRASH=worktree PATH="$work/crash:$PATH" make -s doctor
expect_ok "and the checks after it still run" grep -q '^owner signing-key: ' "$work/doctor"
on_main '[commit]' 'typo = 1'
broken "an unknown key in koryph.toml on main" "config: .*unknown key commit.typo" make -s doctor
on_main '[[doctor.skip]]' 'check = "tool:flock"' 'reason = "no slots here"'
# shellcheck disable=SC2329 # called through expect_ok
skipped() { PATH=$no_flock doctor_ok && grep -qx "skip  tool:flock: no slots here" "$work/doctor"; }
expect_ok "a skip with a reason turns the check into skip" skipped
for seed in AGENTS.md Makefile flake.nix; do
  fresh
  : >"$seed"
  git commit -q -a --no-verify -m "test: an emptied seed" # setup only
  broken "doctor fails when $seed no longer pulls in the installed files" "seeds: .*$seed" .koryph/scripts/doctor.sh
done
fresh
mkdir .claude
cp .koryph/harness/claude/settings.json .claude/settings.json
git add .claude
git commit -q --no-verify -m "test: the baseline settings" # setup only
on_main '[koryph]' 'harnesses = ["claude"]'
expect_ok "a project with every baseline rule passes" doctor_ok
yq -p json -o json -i '.permissions.deny -= ["Bash(git push)"] | .permissions.ask += ["Bash(git push)"]' .claude/settings.json
git commit -q -a --no-verify -m "test: a deny rule moved to ask" # setup only
broken "a baseline deny rule moved to ask" 'harness:claude: .*Bash\(git push\)' make -s doctor
on_main '[koryph]' 'harnesses = ["claude"]' '[[harness.waive]]' 'harness = "claude"' 'rule = "Bash(git push)"' 'reason = "pushes by hand"'
# shellcheck disable=SC2329 # called through expect_ok
waived() { doctor_ok && grep -qx 'skip  harness:claude: Bash(git push): pushes by hand' "$work/doctor"; }
expect_ok "a waiver with a reason turns it into skip" waived
on_main '[koryph]' 'harnesses = ["claude"]' '[[harness.waive]]' 'harness = "claude"' 'rule = "Bash(git push)"' 'reason = ""'
broken "a waiver without a reason" 'harness:claude: .*has no reason' make -s doctor
fresh
echo "not a key" >>trust/authors
git commit -q -a --no-verify -m "test: a broken authors line" # setup only
broken "an unreadable trust list on main" "trust: .*trust/authors line 3" make -s doctor
fresh
draft_plan q
git switch -q -c plan/q
broken "a plan that is not approved" "plan: .*status 'draft', not 'approved'.*make approve P=q" make -s doctor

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
expect_ok "make host turns it back on" make -s host HOST=box-x STATE=on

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

rm -f "$work/ssh-host" "$PROBE/head"
expect_ok "PLATFORM=x86_64-linux runs on a host of that platform" make -s remote T=probe PLATFORM=x86_64-linux
expect_ok "that host is box-x, not local" bash -c '[[ $(cat "$0/ssh-host") == box-x && ! -e $PROBE/head ]]' "$work"
expect_fail "a platform with no enabled host is refused" "no enabled host" make -s remote T=probe PLATFORM=aarch64-linux

# --- 29. make review: the card, the note and the views of a branch ----------------------
fresh
draft_plan k '.size = 10'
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

# --- 30. make merge never moves the plan branch ----------------------------------------
fresh
verify_plan h 'test -n ok'
behind h
git worktree add -q "$work/wt-h" plan/h
tip=$(git rev-parse plan/h)
expect_ok "a checked-out plan branch does not stop the merge" make -s merge P=h CONFIRM="$(rebased plan/h)"
cp "$work/out" "$work/merge"
expect_ok "it stays where it was, and the merge says how to remove it" \
  bash -c '[[ $(git rev-parse plan/h) == "$0" ]] && grep -q "git branch -D plan/h" "$1"' "$tip" "$work/merge"
git worktree remove -f "$work/wt-h"

# --- 31. the scripts refuse outside the dev shell ---------------------------------------
fresh
draft_plan n
git branch plan/n
outside=$(git for-each-ref && git status --porcelain && cat plans/n.md)
mkdir -p "$work/bsd" # a realpath without -m, as macOS ships outside the dev shell
printf '#!/usr/bin/env bash\necho "realpath: illegal option -- m" >&2\nexit 1\n' >"$work/bsd/realpath"
chmod +x "$work/bsd/realpath"
expect_fail "make merge outside the dev shell refuses" "outside the dev shell.*Next: run inside the dev shell \\(direnv or nix develop\\) \\(you" \
  env PATH="$work/bsd:$PATH" make -s merge P=n CONFIRM=x
expect_ok "leaving main, the branch and the plans as they were" \
  bash -c '[[ $(git for-each-ref && git status --porcelain && cat plans/n.md) == "$0" ]]' "$outside"

# --- 31. the size gate -------------------------------------------------------------------
fresh
draft_plan z '.size = 2'
make -s approve P=z >/dev/null
git switch -q -c plan/z
seq 5 >docs/user/z.md
git add docs/user/z.md
git commit -q -m "docs(user): add z"
git switch -q main
refs=$(git for-each-ref)
expect_fail "a branch adding over twice the size is refused" "adds 5 lines, over twice its size: 2.*OVERSIZE=<reason>" \
  make -s merge P=z CONFIRM="$(short plan/z)"
expect_ok "and nothing moved" bash -c '[[ $(git for-each-ref) == "$0" ]]' "$refs"
expect_ok "OVERSIZE merges it" make -s merge P=z CONFIRM="$(short plan/z)" OVERSIZE="one file of data"
expect_ok "the reason is in the done commit" bash -c 'git log -1 --format=%B main | grep -qx "Oversize: one file of data"'
draft_plan nosize 'del(.size)'
expect_fail "make approve refuses a plan without size" "states no size" make -s approve P=nosize

# --- 32. the CLI installs the project; the project needs no CLI ---------------------------
fresh
expect_ok "koryph check passes on the project the CLI installed" "$work/koryph" check .
# The dev shell's own koryph would hide whether the project needs one.
if k=$(command -v koryph); then PATH=$(tr ':' '\n' <<<"$PATH" | grep -vxF "$(dirname "$k")" | paste -sd:); fi
expect_ok "koryph is not on PATH" bash -c '! command -v koryph'
expect_ok "make lint works without the CLI" make -s lint
expect_ok "make doctor works without the CLI" doctor_ok
approved_plan cli
start_branch cli
expect_ok "a guarded commit works without the CLI" git commit -q -m "docs(user): add cli"
git switch -q main
draft_plan drift '.files += [".koryph/*"]'
make -s approve P=drift >/dev/null
git switch -q -c plan/drift
echo "#" >>.koryph/docs/compute.md
git commit -q -a -m "docs(user): edit an installed file"
git switch -q main
refs=$(git for-each-ref)
expect_fail "make merge refuses a drifted installed file, naming it" "docs/compute.md \(changed\)" \
  make -s merge P=drift CONFIRM="$(short plan/drift)"
expect_ok "and nothing moved" bash -c '[[ $(git for-each-ref) == "$0" ]]' "$refs"

# --- 33. make repair, and the release notice from the saved answer ---------------------------
fresh
echo "#" >>.koryph/workflow.mk
rm .koryph/hooks/pre-push
echo stray >.koryph/stray
echo edited >>docs/README.md
untouched=$(git status --porcelain docs/README.md)
expect_fail "a wrong CONFIRM is refused" "does not match" make -s repair CONFIRM=0123456789abcdef
token=$(sed -n 's/.*re-run with CONFIRM=\([0-9a-f]*\).*/\1/p' "$work/out")
expect_ok "and it changed nothing" bash -c '[[ -e .koryph/stray && ! -e .koryph/hooks/pre-push ]] && tail -n1 .koryph/workflow.mk | grep -qx "#"'
expect_ok "make repair with its token restores and removes" make -s repair CONFIRM="$token"
expect_ok "an edited file is restored, a deleted one too, a stray removed" \
  bash -c '[[ ! -e .koryph/stray && -x .koryph/hooks/pre-push ]] && git diff --quiet HEAD -- .koryph && "$0" check .' "$work/koryph"
expect_ok "every other file is untouched" bash -c '[[ $(git status --porcelain) == "$0" ]]' "$untouched"
expect_ok "a second repair has nothing to do" bash -c 'make -s repair | grep -qx "nothing to repair"'
echo "#" >>.koryph/workflow.mk
git commit -q --no-verify -am "test: commit an installed-file edit" # setup only
expect_fail "a file whose committed copy is wrong is referred to koryph update" "workflow.mk: HEAD.s copy does not match.*Next: koryph update" make -s repair
git reset -q --hard "$base"
cache=$work/cache/koryph
mkdir -p "$cache"
echo "0 99.0.0" >"$cache/latest"
expect_ok "make doctor shows the saved newer release" bash -c 'XDG_CACHE_HOME="$0" make -s doctor | grep -qx "info  release: koryph 99.0.0 is available (installed [0-9.]*). Next: koryph update"' "$work/cache"
expect_ok "the dev-shell notice shows it too" bash -c '[[ $(XDG_CACHE_HOME="$0" bash -c ". .koryph/nix/shell-hook.sh" 2>&1 | grep -c "99.0.0 is available") == 1 ]]' "$work/cache"
on_main "[koryph]" 'pin = "0.1"'
expect_ok "a pinned project is told it is pinned" bash -c 'XDG_CACHE_HOME="$0" make -s doctor | grep -q "info  release: koryph 99.0.0 is available, but this project is pinned to 0.1"' "$work/cache"
expect_ok "without a saved answer both stay silent" bash -c 'out=$(XDG_CACHE_HOME=/nonexistent make -s doctor 2>&1); [[ $out == *"installation "* && $out != *"info  release"* ]]'

# --- 34. make release: every check refuses, a confirmed run pushes a signed tag --------------
fresh
git init -q --bare "$work/release-origin.git"
git remote add origin "$work/release-origin.git"
echo 1.2.3 >VERSION
git add VERSION
git commit -q --no-verify -m "test: version" # setup only
git push -q --no-verify origin main          # setup only
rel=$src/scripts/release.sh
git switch -q -c side
expect_fail "release refuses off main" "'side', not main" "$rel" 1.2.3
git switch -q main
echo x >>docs/README.md
expect_fail "release refuses a change in the working tree" "working tree has changes" "$rel" 1.2.3
git checkout -q -- docs/README.md
git commit -q --no-verify --allow-empty -m "chore: ahead" # setup only
expect_fail "release refuses main ahead of origin/main" "main is not equal to origin/main" "$rel" 1.2.3
git reset -q --hard origin/main
expect_fail "release refuses a V that is not VERSION" "V='1.2.4' is not VERSION" "$rel" 1.2.4
expect_fail "a wrong CONFIRM is refused" "does not match" env CONFIRM=0000000 "$rel" 1.2.3
token=$(sed -n 's/.*re-run with CONFIRM=\([0-9a-f]*\).*/\1/p' "$work/out")
expect_ok "and leaves no tag" bash -c '[[ -z $(git tag) && -z $(git ls-remote --tags origin) ]]'
expect_ok "release with its token pushes the tag" env CONFIRM="$token" "$rel" 1.2.3
git show main:trust/approvers >"$work/signers"
expect_ok "the tag as origin holds it verifies against trust/approvers" \
  git -C "$work/release-origin.git" -c gpg.ssh.allowedSignersFile="$work/signers" tag -v v1.2.3
git tag -d v1.2.3 >/dev/null
expect_fail "release refuses a tag only origin has" "tag v1.2.3 already exists" "$rel" 1.2.3
expect_ok "and made no local tag" bash -c '[[ -z $(git tag) ]]'
git push -q --no-verify origin :refs/tags/v1.2.3 # setup only
git tag v1.2.3
expect_fail "release refuses a tag only here" "tag v1.2.3 already exists" "$rel" 1.2.3

echo
echo "$pass passed, $fail failed"
exit $((fail > 0))
