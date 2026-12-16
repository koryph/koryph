// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// merging is the arguments that run koryph merge slug with note.md, signing with our approver's
// key unless env sets PLAN_SIGNING_KEY.
func merging(slug string, env ...string) []string {
	return append(
		append([]string{"PLAN_SIGNING_KEY=" + filepath.Join(keys, "key")}, env...),
		"koryph",
		"merge",
		slug,
		"note.md",
	)
}

func (r *repo) approved(t *testing.T, slug, front string) {
	r.stage("plans/"+slug+".md", "---\nstatus: draft\n"+front+"---\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(plans): add "+slug)
	r.ok(t, approveAs("key", slug)...)
}

func (r *repo) behind(t *testing.T, slug string) {
	r.startBranch(slug)
	r.commit(t)
	r.git("switch", "-q", "main")
	r.stage("docs/user/a.md", "more "+slug+"\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(user): extend a")
}

// rebased is plan/slug's tip rebased onto main as koryph merge rebases it.
func (r *repo) rebased(t *testing.T, slug string) string {
	wt := filepath.Join(t.TempDir(), "wt")
	r.git("worktree", "add", "-q", "--detach", wt, "plan/"+slug)
	r.git("-C", wt, "rebase", "-q", "--committer-date-is-author-date", "main")
	id := strings.TrimSpace(r.ok(t, "-C", wt, "rev-parse", "HEAD"))
	r.git("worktree", "remove", "-f", wt)
	return id
}

func (r *repo) id(t *testing.T, rev string) string {
	return strings.TrimSpace(r.ok(t, "rev-parse", rev))
}

const plain = "size: 1000\nfiles:\n  - docs/user/*\nverify: []\n"

func TestMerge(t *testing.T) {
	r := newRepo(t)
	note := "round 1: fine\n\tindented\x1b[2J\nFix cycles: 0\n"
	r.write("note.md", note)
	r.approved(t, "c", plain)
	r.startBranch("c")
	r.commit(t)
	seen := r.id(t, "plan/c")
	r.stage("docs/user/late.md", "late\n")
	r.commit(t)
	r.git("switch", "-q", "main")
	t.Run("make merge refuses a branch that moved after it was confirmed", func(t *testing.T) {
		r.fails(t, "does not match", refusal, merging("c", "CONFIRM="+seen[:12])...)
		r.fails(t, "does not match", refusal, merging("c", "CONFIRM="+r.id(t, "plan/c")[:11])...)
	})
	r.write("note.md", "fine\n# ------------------------ >8 ------------------------  \nAdded: 0\n")
	t.Run("a note with a scissors line is refused", func(t *testing.T) {
		r.fails(t, "holds a scissors line", refusal, merging("c", "CONFIRM="+r.id(t, "plan/c"))...)
	})
	r.write("note.md", note)
	t.Run("make merge fast-forwards (CONFIRM may be longer than 12)", func(t *testing.T) {
		r.ok(t, merging("c", "CONFIRM="+r.id(t, "plan/c")[:16])...)
	})
	t.Run(
		"the done commit's body is the note and its trailers the measured numbers; a user with no settings file "+
			"merges at the default floor and the record says session",
		func(t *testing.T) {
			want := "docs(plans): mark c done\n\nround 1: fine\n\tindented[2J\nFix cycles: 0\n\n" +
				"Product: 0\nTests: 0\nDocs: 2\nSize: 1000\nTotal: 7\nBase: " + r.id(t, "main~3") + "\nIndependence: session\n\n"
			if out := r.ok(t, "log", "-1", "--format=%B", "main"); out != want {
				t.Errorf("message:\n%q", out)
			}
		},
	)
	t.Run("a merge without a note is refused", func(t *testing.T) {
		r.fails(t, "no note was given", refusal, "koryph", "merge", "c")
	})

	r.approved(t, "u", "size: 1000\nfiles:\n  - docs/user/*\nverify:\n  - test -f docs/user/u.md\n"+
		"  - grep -q more docs/user/a.md\n"+
		"  - test -z \"${CONFIRM+x}${OVERSIZE+x}${P+x}${FILE+x}${MAKEFLAGS+x}${MFLAGS+x}${MAKEOVERRIDES+x}${MAKELEVEL+x}\"\n"+
		"  - touch \"$MARK/verified\"\n"+
		"  - \"git commit -q --allow-empty --no-verify -m 'chore: by verify'\"\n")
	r.behind(t, "u")
	want, mark := r.rebased(t, "u"), t.TempDir()
	t.Run("a behind branch whose verify commands pass merges in one run", func(t *testing.T) {
		r.ok(
			t,
			merging(
				"u",
				"CONFIRM="+want[:12],
				"OVERSIZE=x",
				"P=u",
				"FILE=x",
				"MAKEFLAGS=x",
				"MFLAGS=x",
				"MAKEOVERRIDES=x",
				"MAKELEVEL=1",
				"MARK="+mark,
			)...)
		if _, err := os.Stat(filepath.Join(mark, "verified")); err != nil {
			t.Errorf("the verify commands did not run: %v", err)
		}
	})
	t.Run("main is at the rebased tip, marked done, and the branch is deleted", func(t *testing.T) {
		if r.id(t, "main~1") != want || !strings.Contains(r.ok(t, "show", "main:plans/u.md"), "\nstatus: done\n") ||
			strings.Contains(r.ok(t, "log", "--format=%s", "main"), "chore: by verify") {
			t.Errorf("main~1 is not %s marked done:\n%s", want, r.ok(t, "log", "-3", "--stat", "main"))
		}
		r.fails(t, "", nil, "rev-parse", "-q", "--verify", "plan/u")
	})

	r.approved(
		t,
		"f",
		"size: 1000\nfiles:\n  - docs/user/*\nverify:\n  - test -n ok\n  - echo the failure; false\n  - echo third\n",
	)
	r.behind(t, "f")
	main, tip := r.id(t, "main"), r.id(t, "plan/f")
	out, _ := r.try(merging("f", "CONFIRM=x")...)
	t.Run("a failing verify command stops the merge, naming it", func(t *testing.T) {
		r.fails(
			t,
			"verify command 'echo the failure; false' failed with exit status 1",
			refusal,
			merging("f", "CONFIRM=x")...)
	})
	t.Run("with its output, and runs no later command", func(t *testing.T) {
		if !regexp.MustCompile(`(?m)^the failure$`).MatchString(out) || strings.Contains(out, "verify: echo third") {
			t.Errorf("output:\n%s", out)
		}
	})
	t.Run("main and the branch did not move, and the temporary worktree is gone", func(t *testing.T) {
		if r.id(t, "main") != main || r.id(t, "plan/f") != tip || strings.Count(r.ok(t, "worktree", "list"), "\n") != 1 {
			t.Errorf("main %s, plan/f %s, worktrees:\n%s", r.id(t, "main"), r.id(t, "plan/f"), r.ok(t, "worktree", "list"))
		}
	})

	r.approved(t, "m", "size: 1000\nfiles:\n  - docs/user/*\nverify:\n  - test -n ok\n")
	r.behind(t, "m")
	r.git("switch", "-q", "plan/m")
	r.git("merge", "-q", "--no-verify", "-m", "chore(plans): merge main", "main")
	r.git("switch", "-q", "main")
	r.stage("docs/user/a.md", "again\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(user): extend a again")
	tip = r.id(t, "plan/m")
	t.Run("a behind branch with a merge commit is refused before the rebase drops it", func(t *testing.T) {
		r.fails(t, "contains merge commits", refusal, merging("m", "CONFIRM=x")...)
	})
	t.Run("and the branch did not move", func(t *testing.T) {
		if r.id(t, "plan/m") != tip {
			t.Errorf("plan/m moved to %s", r.id(t, "plan/m"))
		}
	})

	// Approved by a signed commit, as before koryph approve checked verify:.
	r.stage("plans/e.md", "---\nstatus: draft\nsize: 1000\nfiles:\n  - docs/user/*\nverify: test -n ok\n---\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(plans): add e")
	r.stage("plans/e.md", "---\nstatus: approved\nsize: 1000\nfiles:\n  - docs/user/*\nverify: test -n ok\n---\n")
	r.git("-c", "gpg.format=ssh", "-c", "user.signingkey="+filepath.Join(keys, "key"), "commit", "-q", "-S", "--no-verify",
		"-m", "docs(plans): approve e")
	r.behind(t, "e")
	t.Run("a verify: that is not a list of commands is refused", func(t *testing.T) {
		r.fails(t, "not a list of commands", refusal, merging("e", "CONFIRM=x")...)
	})

	r.approved(t, "d", plain)
	r.startBranch("d")
	r.commit(t)
	r.git("switch", "-q", "main")
	main = r.id(t, "main")
	r.write("../bad-key", "not a key\n")
	out, _ = r.try(
		merging("d", "CONFIRM="+r.id(t, "plan/d")[:12], "PLAN_SIGNING_KEY="+filepath.Join(r.dir, "..", "bad-key"))...)
	t.Run("a failed done step leaves main where it was", func(t *testing.T) {
		if r.id(t, "main") != main || r.ok(t, "status", "--porcelain", "--untracked-files=no") != "" ||
			!strings.Contains(r.ok(t, "show", "main:plans/d.md"), "\nstatus: approved\n") {
			t.Errorf("main %s (was %s):\n%s", r.id(t, "main"), main, r.ok(t, "status", "--porcelain"))
		}
	})
	t.Run("and says the done step failed", func(t *testing.T) {
		if !regexp.MustCompile(`(?m)^koryph merge: the signed commit setting plans/d.md to done failed .*` +
			`so main is unchanged\. Next: koryph doctor$`).
			MatchString(out) {
			t.Errorf("output:\n%s", out)
		}
	})

	r.approved(t, "w", plain)
	r.startBranch("w")
	r.commit(t)
	r.stage("Makefile", "all:\n#\n")
	r.git("commit", "-q", "--no-verify", "-m", "build: sneak")
	r.stage("Makefile", "all:\n")
	r.git("commit", "-q", "--no-verify", "-m", "build: unsneak")
	r.git("switch", "-q", "main")
	t.Run("make merge refuses an out-of-scope commit even when reverted", func(t *testing.T) {
		r.fails(t, "Makefile is outside", refusal, merging("w", "CONFIRM="+r.id(t, "plan/w")[:12])...)
	})

	r.approved(t, "n", plain)
	r.startBranch("n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(user): add n")
	r.git("switch", "-q", "main")
	t.Run("make merge refuses a branch commit without the plan's trailer", func(t *testing.T) {
		r.fails(
			t,
			"commit "+r.id(t, "plan/n")[:12]+" does not carry the trailer Plan: plans/n.md",
			refusal,
			merging("n", "CONFIRM=x")...)
	})
	r.git(
		"branch",
		"-f",
		"plan/n",
		strings.TrimSpace(r.ok(t, "commit-tree", "-p", "plan/n", "-m", "docs(plans): mark n done", "plan/n^{tree}")),
	)
	t.Run("make merge refuses a branch commit with a done record's subject", func(t *testing.T) {
		r.fails(
			t,
			"commit "+r.id(t, "plan/n")[:12]+" has the subject of a done record",
			refusal,
			merging("n", "CONFIRM=x")...)
	})
	r.approved(t, "a", plain)
	r.startBranch("a")
	r.git("commit", "-q", "--no-verify", "--author=x <nobody@example.com>", "-m", "docs(user): add a")
	r.git("switch", "-q", "main")
	r.approved(t, "b", plain)
	r.startBranch("b")
	r.git("commit", "-q", "--no-verify", "--author=Nobody <>", "-m", "docs(user): add b")
	r.git("switch", "-q", "main")
	t.Run("make merge refuses an author a patch import let in", func(t *testing.T) {
		r.fails(t, "nobody@example.com is not in", refusal, merging("a", "CONFIRM="+r.id(t, "plan/a")[:12])...)
		r.fails(t, "author  is not in", refusal, merging("b", "CONFIRM="+r.id(t, "plan/b")[:12])...)
	})

	r.approved(t, "h", plain)
	r.behind(t, "h")
	r.git("worktree", "add", "-q", filepath.Join(t.TempDir(), "wt-h"), "plan/h")
	tip, want = r.id(t, "plan/h"), r.rebased(t, "h")
	out, _ = r.try(merging("h", "CONFIRM="+want[:12])...)
	t.Run("a checked-out plan branch does not stop the merge", func(t *testing.T) {
		if r.id(t, "main~1") != want {
			t.Errorf("not merged:\n%s", out)
		}
	})
	t.Run("it stays where it was, and the merge says how to remove it", func(t *testing.T) {
		if r.id(t, "plan/h") != tip || !strings.Contains(out, "git branch -D plan/h") {
			t.Errorf("plan/h at %s (was %s):\n%s", r.id(t, "plan/h"), tip, out)
		}
	})
	r.stage("plans/q.md", "---\nstatus: draft\nsize: 1\nfiles:\n  - docs/user/*\nverify: []\n---\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(plans): add q")
	r.stage("plans/y.md", "---\nstatus: draft\nverify: [\n---\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(plans): add y")
	main = r.id(t, "main")
	t.Run("merging a done plan again says it is merged, with its branch deleted or checked out", func(t *testing.T) {
		trace := filepath.Join(t.TempDir(), "trace")
		for _, slug := range []string{"c", "h"} {
			r.fails(t, `^koryph merge: refused work on plan/`+slug+`: plans/`+slug+`\.md on main has status: done, so it is `+
				`already merged\. Next: koryph push, if origin lacks it; further work takes a new plan \(owner\)\n$`, refusal,
				merging(slug, "CONFIRM=x", "GIT_TRACE="+trace)...)
		}
		if b, _ := os.ReadFile(trace); strings.Count(string(b), ":plans/c.md") != 1 {
			t.Errorf("plans/c.md not read once:\n%s", b)
		}
		for _, slug := range []string{"q", "y", "typo"} {
			r.fails(t, `^koryph merge: refused the merge: there is no branch plan/`+slug+`\.`, refusal,
				merging(slug, "CONFIRM=x")...)
		}
		if r.id(t, "main") != main {
			t.Errorf("main moved to %s", r.id(t, "main"))
		}
	})

	r.approved(t, "z", "size: 2\nfiles:\n  - docs/user/*\nverify: []\n")
	r.git("switch", "-q", "-c", "plan/z")
	r.stage("docs/user/z.txt", "1\n2\n3\n4\n5\n")
	r.commit(t)
	r.git("switch", "-q", "main")
	refs := r.ok(t, "for-each-ref")
	t.Run("a branch adding over twice the size is refused", func(t *testing.T) {
		over := `adds 5 lines of product code, over 2 times its size: 2`
		r.fails(t, over+`.*OVERSIZE=<reason>`, refusal, merging("z", "CONFIRM="+r.id(t, "plan/z")[:12])...)
		r.fails(t, over, refusal, merging("z", "CONFIRM="+r.id(t, "plan/z")[:12], "OVERSIZE= \t")...)
	})
	t.Run("the placeholder OVERSIZE=<reason> is no reason", func(t *testing.T) {
		r.fails(t, `adds 5 lines of product code, over 2 times its size: 2`, refusal,
			merging("z", "CONFIRM="+r.id(t, "plan/z")[:12], "OVERSIZE=<reason>")...)
	})
	t.Run("and nothing moved", func(t *testing.T) {
		if out := r.ok(t, "for-each-ref"); out != refs {
			t.Errorf("refs:\n%s", out)
		}
	})
	r.write("note.md", note+"Over target: one file of data\n")
	t.Run("OVERSIZE merges it", func(t *testing.T) {
		r.ok(t, merging("z", "CONFIRM="+r.id(t, "plan/z")[:12], "OVERSIZE=one file of data")...)
	})
	t.Run("the reason is in the done commit", func(t *testing.T) {
		want := "Product: 5\nTests: 0\nDocs: 0\nSize: 2\nTotal: 12\nBase: " + r.id(t, "main~2") +
			"\nIndependence: session\nOversize: one file of data\n\n"
		if out := r.ok(t, "log", "-1", "--format=%(trailers:only)", "main"); out != want {
			t.Errorf("trailers:\n%s", out)
		}
	})

	// 2.28 x 25 is 56.99999999999999 in floats.
	r.stage("koryph.toml", "[refinement]\nsize_cap = 2.28\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: cap at 2.28 times")
	r.approved(t, "y", "size: 25\nfiles:\n  - docs/user/*\nverify: []\n")
	r.git("switch", "-q", "-c", "plan/y")
	r.stage("docs/user/y.txt", strings.Repeat("line\n", 57))
	r.commit(t)
	r.git("switch", "-q", "main")
	t.Run("with size_cap 2.28 a branch over twice its size and at exactly 2.28 times it merges", func(t *testing.T) {
		r.ok(t, merging("y", "CONFIRM="+r.id(t, "plan/y")[:12])...)
	})

	r.stage("docs/user/a.md", "patched\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(user): patch a")
	r.git("format-patch", "-q", "-1", "-o", filepath.Join(r.dir, "..", "am"))
	r.git("reset", "-q", "--hard", "HEAD~")
	r.stage("docs/user/a.md", "other\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(user): rewrite a")
	t.Run("a patch that does not apply stops git am with the hooks installed", func(t *testing.T) {
		r.fails(t, "[Pp]atch failed", nil, "am", "-q", filepath.Join(r.dir, "..", "am", "0001-docs-user-patch-a.patch"))
	})
	t.Run("make merge refuses during a stopped git am", func(t *testing.T) {
		r.fails(t, "a git am is in progress", refusal, merging("z", "CONFIRM=x")...)
	})
}

func TestMergeEntry(t *testing.T) {
	r := newRepo(t)
	r.write("note.md", "fine\nFix cycles: 0\n")
	r.approved(t, "g", "size: 1000\nfiles:\n  - docs/user/*\nverify:\n  - test -f .koryph/koryph.mk\n")
	r.behind(t, "g")
	t.Run("a behind branch's verify commands find .koryph/ in the temporary worktree", func(t *testing.T) {
		r.ok(t, merging("g", "CONFIRM="+r.rebased(t, "g")[:12])...)
	})

	r.approved(t, "t", "size: 1000\nfiles:\n  - docs/user/*\nverify:\n  - test -n ok\n")
	r.behind(t, "t")
	r.stage(".koryph/x", "tracked\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: track .koryph/x")
	main := r.id(t, "main")
	t.Run("a rebased commit that tracks files under .koryph/ is refused, naming the merge", func(t *testing.T) {
		r.fails(t, `(?m)^koryph merge: refused the merge: plan/t rebased onto main tracks files under \.koryph/, `+
			`which the merge writes before verify: runs\. Next: remove them from the repository through a plan first `+
			`\(owner\)$`, refusal, merging("t", "CONFIRM=x")...)
	})
	t.Run("with main unchanged and the temporary worktree gone", func(t *testing.T) {
		if r.id(t, "main") != main || strings.Count(r.ok(t, "worktree", "list"), "\n") != 1 {
			t.Errorf("main %s (was %s), worktrees:\n%s", r.id(t, "main"), main, r.ok(t, "worktree", "list"))
		}
	})
}

func TestMergeDelegate(t *testing.T) {
	r := newRepo(t)
	r.write("note.md", "fine\nFix cycles: 0\n")
	r.stage("trust/delegates", signer(t, "bot@example.com", "delegate"))
	r.stage("koryph.toml", "[autonomy]\nmerge = \"delegate\"\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: delegate merges")
	delegate := "PLAN_SIGNING_KEY=" + filepath.Join(keys, "delegate")
	r.approved(t, "d", plain)
	r.approved(t, "t", "size: 1000\nfiles:\n  - docs/user/*\n  - trust/*\nverify: []\n")
	r.approved(t, "o", plain)
	r.approved(t, "k", "size: 1000\nfiles:\n  - docs/user/*\n  - koryph.toml\nverify: []\n")
	for _, slug := range []string{"d", "t", "o", "k"} {
		r.startBranch(slug)
		r.commit(t)
		r.git("switch", "-q", "main")
	}
	t.Run("a delegate merges without confirming when autonomy.merge on main is delegate", func(t *testing.T) {
		r.ok(t, merging("d", delegate)...)
	})
	t.Run("and the done commit carries the Delegated trailer", func(t *testing.T) {
		want := "Product: 0\nTests: 0\nDocs: 1\nSize: 1000\nTotal: 10\nBase: " + r.id(t, "main~2") +
			"\nIndependence: session\nDelegated: merge\n\n"
		if out := r.ok(t, "log", "-1", "--format=%(trailers:only)", "main"); out != want {
			t.Errorf("trailers:\n%s", out)
		}
	})
	refused := func(t *testing.T, slug string, env ...string) {
		main, tip := r.id(t, "main"), r.id(t, "plan/"+slug)
		r.fails(t, "not signed by a key in trust/approvers", refusal, merging(slug, append(env, delegate)...)...)
		if r.id(t, "main") != main || r.id(t, "plan/"+slug) != tip ||
			r.ok(t, "status", "--porcelain", "--untracked-files=no") != "" {
			t.Errorf("main %s (was %s), plan/%s %s (was %s)", r.id(t, "main"), main, slug, r.id(t, "plan/"+slug), tip)
		}
	}
	t.Run("a delegate cannot merge a plan that reaches trust/", func(t *testing.T) { refused(t, "t") })
	t.Run("a delegate cannot merge a plan whose files match koryph.toml", func(t *testing.T) { refused(t, "k") })
	t.Run("a delegate cannot merge with OVERSIZE", func(t *testing.T) { refused(t, "o", "OVERSIZE=x") })

	r.stage("koryph.toml", "[autonomy]\nmerge = \"owner\"\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: owner merges")
	t.Run("the same key is refused with main unchanged while the setting is owner", func(t *testing.T) {
		refused(t, "o", "CONFIRM="+r.rebased(t, "o")[:12])
	})
}

func TestMergeSkills(t *testing.T) {
	// delegated is a repository whose delegates may approve and merge.
	delegated := func() *repo {
		r := newRepo(t)
		r.write("note.md", "fine\nFix cycles: 0\n")
		r.stage("trust/delegates", signer(t, "bot@example.com", "delegate"))
		r.stage("koryph.toml", "[autonomy]\napprove = \"delegate\"\nmerge = \"delegate\"\n")
		r.git("commit", "-q", "--no-verify", "-m", "chore: delegate approvals and merges")
		return r
	}
	delegate := "PLAN_SIGNING_KEY=" + filepath.Join(keys, "delegate")
	// guarded runs plan slug in r, listing files and making change, past a delegate's key to an approver's.
	guarded := func(r *repo, slug string, files []string, change func()) {
		r.plan(slug, "draft", false, files...)
		t.Run(slug+": a delegate's key cannot approve it", func(t *testing.T) {
			r.fails(t, "not signed by a key in trust/approvers", refusal, approveAs("delegate", slug)...)
		})
		r.ok(t, approveAs("key", slug)...)
		r.git("switch", "-q", "-c", "plan/"+slug)
		change()
		r.commit(t)
		r.git("switch", "-q", "main")
		t.Run(slug+": a delegate's key cannot merge it", func(t *testing.T) {
			r.fails(t, "not signed by a key in trust/approvers", refusal, merging(slug, delegate)...)
		})
		t.Run(slug+": an approver's key merges it", func(t *testing.T) { r.ok(t, merging(slug)...) })
	}
	// fetchedLock is a lock whose one entry, the skill fetched, names commit.
	fetchedLock := func(commit string) string {
		return lockEntry("fetched", "https://example.com/skills.git", "skills/fetched", "HEAD", commit,
			strings.Repeat("f", 40))
	}
	r := delegated()
	// A skill written by hand with the link, one placed as a fetch places it, a change, a removal, and
	// the lock, the link and the two attribute files each on their own.
	for _, s := range []struct {
		slug   string
		files  []string
		change func()
	}{
		{"hand", []string{".agents/skills/hand/*", ".claude/skills"}, func() {
			r.stage(".agents/skills/hand/SKILL.md", "# Hand\n")
			if err := os.Mkdir(filepath.Join(r.dir, ".claude"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("../.agents/skills", filepath.Join(r.dir, ".claude/skills")); err != nil {
				t.Fatal(err)
			}
			r.git("add", ".claude/skills")
		}},
		{"fetched", []string{".agents/skills/fetched/*", ".agents/skills.lock"}, func() {
			r.stage(".agents/skills/fetched/SKILL.md", "# Fetched\n")
			r.stage(".agents/skills.lock", fetchedLock(strings.Repeat("1", 40)))
		}},
		{"change", []string{".agents/skills/hand/*"}, func() { r.stage(".agents/skills/hand/SKILL.md", "# Changed\n") }},
		{"removal", []string{".agents/skills/hand/*"}, func() { r.git("rm", "-q", "-r", ".agents/skills/hand") }},
		{"lock", []string{".agents/skills.lock"}, func() {
			r.stage(".agents/skills.lock", fetchedLock(strings.Repeat("2", 40)))
		}},
		{"link", []string{".claude/skills"}, func() { r.git("rm", "-q", ".claude/skills") }},
		{"attributes", []string{".gitattributes"}, func() { r.stage(".gitattributes", "*.png binary\n") }},
		{"agents-attributes", []string{".agents/.gitattributes"}, func() {
			r.stage(".agents/.gitattributes", "*.png binary\n")
		}},
	} {
		guarded(r, s.slug, s.files, s.change)
	}
	t.Run("the skills reached main through the plans", func(t *testing.T) {
		if out := r.ok(t, "ls-tree", "-r", "--name-only", "main", ".agents", ".claude"); out !=
			".agents/.gitattributes\n.agents/skills.lock\n.agents/skills/fetched/SKILL.md\n" {
			t.Errorf("main holds:\n%s", out)
		}
	})

	r.plan("code", "draft", false, "internal/*")
	t.Run("a plan listing only internal/* takes a delegate's key", func(t *testing.T) {
		r.ok(t, approveAs("delegate", "code")...)
		r.git("switch", "-q", "-c", "plan/code")
		r.stage("internal/a.go", "package a\n")
		r.commit(t)
		r.git("switch", "-q", "main")
		r.ok(t, merging("code", delegate)...)
	})

	// .agents/skills itself, where main holds no skill that a plan naming only it could not remove.
	root := delegated()
	guarded(root, "root", []string{".agents/skills"}, func() { root.stage(".agents/skills", "plain\n") })
}

func TestMergeIndependence(t *testing.T) {
	r := newRepo(t)
	r.write("note.md", "fine\nFix cycles: 0\n")
	file := filepath.Join(r.dir, "../config/koryph/tiers.toml")
	env := "XDG_CONFIG_HOME=" + filepath.Join(r.dir, "../config")
	settings := func(text string) { r.write("../config/koryph/tiers.toml", text) }
	settings("harnesses = [\"claude\"]\n")
	r.onMain("koryph.toml", "[review]\nindependence = \"harness\"\n")
	r.approved(t, "h", plain)
	r.startBranch("h")
	r.commit(t)
	r.git("switch", "-q", "main")
	main := r.id(t, "main")
	t.Run(
		"with the floor at harness and one harness the merge is refused and doctor fails, naming another harness",
		func(t *testing.T) {
			next := `, below review\.independence harness on main\. ` +
				`Next: set another harness for the reviewer in ` + regexp.QuoteMeta(file) + ` \(you\)$`
			r.fails(
				t,
				`(?m)^koryph merge: refused the merge: the settings reach session \(implementer claude, reviewer claude\)`+next,
				refusal,
				merging("h", env, "CONFIRM="+r.id(t, "plan/h"))...)
			r.broken(
				t,
				`review: refused the review: the settings reach session \(implementer claude, reviewer claude\)`+next,
				env,
			)
			if r.id(t, "main") != main {
				t.Errorf("main moved:\n%s", r.ok(t, "log", "--format=%h %s", "main"))
			}
		},
	)
	// gork is left out, so codex is the first harness listed, and the implementer's entry names one not listed.
	settings("harnesses = [\"gork\", \"codex\", \"claude\"]\n[roles]\nimplementer = \"grok\"\nreviewer = \"claude\"\n")
	t.Run("the card and the done commit state the level the fallback gives", func(t *testing.T) {
		shows(t, r.ok(t, env, "koryph", "review", "h"), `^independence harness \(implementer codex, reviewer claude\)$`)
		r.ok(t, merging("h", env, "CONFIRM="+r.id(t, "plan/h"))...)
		if out := r.ok(
			t,
			"log",
			"-1",
			"--format=%(trailers:key=Independence)",
			"main",
		); out != "Independence: harness (implementer codex, reviewer claude)\n\n" ||
			r.id(t, "main") == main {
			t.Errorf("trailer:\n%q", out)
		}
	})
	r.onMain("koryph.toml", "[review]\nindependence = \"model\"\n")
	r.approved(t, "m", plain)
	r.startBranch("m")
	r.commit(t)
	r.git("switch", "-q", "main")
	settings("harnesses = [\"claude\"]\n[claude]\nimplementer = \"mid\"\nreviewer = \"big\"\n")
	t.Run("with one harness and two different models the card and the done commit state model", func(t *testing.T) {
		line := "model (implementer claude mid, reviewer claude big)"
		shows(t, r.ok(t, env, "koryph", "review", "m"), `^independence `+regexp.QuoteMeta(line)+`$`)
		r.ok(t, merging("m", env, "CONFIRM="+r.id(t, "plan/m"))...)
		if out := r.ok(t, "log", "-1", "--format=%(trailers:key=Independence)", "main"); out != "Independence: "+line+"\n\n" {
			t.Errorf("trailer:\n%q", out)
		}
	})
	r.onMain("koryph.toml", "[review]\nindependence = \"strong\"\n")
	t.Run("a bad review.independence is refused naming the three", func(t *testing.T) {
		r.fails(
			t,
			`refused to use koryph\.toml: review\.independence on main must be harness, model or session\.`,
			refusal,
			"koryph",
			"review",
			"h",
		)
	})
	r.onMain("koryph.toml", "[review]\nindependnce = \"harness\"\n")
	t.Run("a misspelt key is refused by every command, not read as the default", func(t *testing.T) {
		r.fails(t, `refused to use koryph\.toml: unknown key review\.independnce\.`, refusal, "koryph", "status")
	})
}

func TestMergeSize(t *testing.T) {
	r := newRepo(t)
	r.stage("trust/delegates", signer(t, "bot@example.com", "delegate"))
	// a.lock matches uncounted and tests, x_test.go tests and docs: each takes the first kind.
	r.stage("koryph.toml", "[autonomy]\nmerge = \"delegate\"\n[refinement]\n"+
		"uncounted = [\"*.lock\"]\ntests = [\"*_test.go\", \"*.lock\"]\ndocs = [\"*.md\", \"*_test.go\"]\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: name tests, docs and uncounted files")
	delegate := "PLAN_SIGNING_KEY=" + filepath.Join(keys, "delegate")
	branch := func(slug, size string, product int) {
		r.approved(t, slug, "size: "+size+"\nfiles:\n  - docs/user/*\nverify: []\n")
		r.git("switch", "-q", "-c", "plan/"+slug)
		r.stage("docs/user/"+slug+".go", strings.Repeat("code\n", product))
		r.stage("docs/user/"+slug+"_test.go", strings.Repeat("test\n", 4))
		r.stage("docs/user/"+slug+".md", strings.Repeat("doc\n", 5))
		r.stage("docs/user/"+slug+".lock", strings.Repeat("lock\n", 6))
		r.commit(t)
		r.git("switch", "-q", "main")
	}
	r.write("note.md", "fine\nFix cycles: 0\n")
	branch("w", "2", 2)
	t.Run("the card counts test, doc and uncounted lines apart from the product lines", func(t *testing.T) {
		shows(
			t,
			r.ok(t, "koryph", "review", "w"),
			`^size +2 product lines added, 1\.00x of the expected 2; tests \+4, docs \+5, removed -0; `+
				`the tip holds 16 product lines$`,
		)
	})
	t.Run("product lines at exactly size: merge without a reason", func(t *testing.T) {
		r.ok(t, merging("w")...)
	})
	t.Run("the done commit's trailers give the product, test and doc lines", func(t *testing.T) {
		want := "Product: 2\nTests: 4\nDocs: 5\nSize: 2\nTotal: 16\nBase: " + r.id(
			t,
			"main~2",
		) + "\nIndependence: session\n\n"
		if out := r.ok(t, "log", "-1", "--format=%(trailers:only)", "main"); out != want {
			t.Errorf("trailers:\n%s", out)
		}
	})

	branch("o", "2", 3)
	t.Run("product lines over size: are refused without the note's Over target: line", func(t *testing.T) {
		for _, note := range []string{
			"fine\n", "fine\nOver target:  \t\n", "fine\n Over target: indented\n", "fine\nOver target: <reason> \n",
		} {
			r.write("note.md", note)
			r.fails(t, `(?m)refused the merge: plan/o adds 3 lines of product code, over its size: 2, `+
				`and no line of the note starts 'Over target: ' with a reason\. Next: have the reviewer add to the note `+
				`a line 'Over target: ' and what the extra product lines are for \(you\)$`, refusal, merging("o", delegate)...)
		}
	})
	r.write("note.md", "fine\nFix cycles: 0\nOver target: a helper the plan missed\n")
	t.Run("and merge with it", func(t *testing.T) { r.ok(t, merging("o", delegate)...) })

	branch("c", "1", 3)
	t.Run("over size_cap times size: the merge is refused without OVERSIZE", func(t *testing.T) {
		r.fails(t, `(?m)refused the merge: plan/c adds 3 lines of product code, over 2 times its size: 1\. `+
			`Next: have the reviewer state whether each line over the cap is needed; `+
			`merge with OVERSIZE=<reason> and an approver's key \(owner\)$`, refusal, merging("c")...)
	})
	t.Run("a delegate's merge is refused with a reason", func(t *testing.T) {
		r.fails(t, "not signed by a key in trust/approvers", refusal, merging("c", delegate, "OVERSIZE=each line needed")...)
	})
	t.Run("an approver's merges with a reason", func(t *testing.T) {
		r.ok(t, merging("c", "OVERSIZE=each line needed")...)
		if out := r.ok(t, "log", "-1", "--format=%(trailers:key=Oversize)", "main"); out != "Oversize: each line needed\n\n" {
			t.Errorf("trailer:\n%q", out)
		}
	})

	branch("f", "10", 1)
	t.Run("a note without exactly one Fix cycles: line with a whole number is refused", func(t *testing.T) {
		for _, note := range []string{
			"fine\n",
			"Fix cycles: two\n",
			"Fix cycles: -1\n",
			" Fix cycles: 1\n",
			"Fix cycles:\n",
			"Fix cycles: 1\nFix cycles: 4\n",
			"Fix cycles: 99999999999999999999\n",
		} {
			r.write("note.md", note)
			r.fails(t, `(?m)refused the merge: the note does not hold exactly one line 'Fix cycles: <n>' `+
				`whose <n> koryph reads as a whole number\. `+
				`Next: have the reviewer write in the note one line 'Fix cycles: ' `+
				`and the fix cycles the plan used \(you\)$`,
				refusal, merging("f", delegate)...)
		}
	})
	r.write("note.md", "fine\nFix cycles: 3 \n")
	t.Run("a note at exactly fix_cycles merges without a reason", func(t *testing.T) {
		r.ok(t, merging("f", delegate)...)
	})

	branch("p", "10", 1)
	t.Run("a note over fix_cycles is refused without a Past the cycles: line with a reason", func(t *testing.T) {
		for _, past := range []string{
			"",
			"Past the cycles: <reason>\n",
			"Past the cycles: \t\n",
			" Past the cycles: indented\n",
		} {
			r.write("note.md", "fine\nFix cycles: 4\n"+past)
			r.fails(t, `(?m)refused the merge: the note states 4 fix cycles, over refinement\.fix_cycles: 3, and no line `+
				`of the note starts 'Past the cycles: ' with a reason\. Next: have the reviewer add to the note `+
				`a line 'Past the cycles: ' and why the plan needed them \(you\)$`, refusal, merging("p", delegate)...)
		}
	})
	r.write("note.md", "fine\nFix cycles: 4\nPast the cycles: the third cycle found a race\n")
	t.Run("and merges with a reason, the card carrying the warning with both numbers", func(t *testing.T) {
		shows(
			t,
			r.ok(t, merging("p", delegate)...),
			`^warning +the note states 4 fix cycles, over refinement\.fix_cycles: 3$`,
		)
	})

	for _, key := range []string{"tests", "docs", "uncounted"} {
		r.onMain("koryph.toml", "[refinement]\n"+key+" = \"*.go\"\n")
		t.Run("refinement."+key+" that is not a list is refused", func(t *testing.T) {
			r.fails(t, `refused to use koryph\.toml: .*refinement\.`+key, refusal, "koryph", "review", "c")
		})
	}
}

func TestMergeCeiling(t *testing.T) {
	r := newRepo(t)
	globs := "[refinement]\nuncounted = [\"trust/*\", \"koryph.toml\"]\ntests = [\"*_test.go\"]\ndocs = [\"*.md\"]\n"
	r.stage("koryph.toml", globs+"ceiling = 4\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: set a ceiling")
	r.approved(t, "g", plain)
	r.git("switch", "-q", "-c", "plan/g")
	r.stage("docs/user/g.go", strings.Repeat("code\n", 3))
	r.stage("docs/user/g_test.go", strings.Repeat("test\n", 4))
	r.stage("docs/user/g.md", strings.Repeat("doc\n", 5))
	r.commit(t)
	r.git("switch", "-q", "main")
	r.write("note.md", "fine\nFix cycles: 0\n")
	// Makefile's one line and g.go's three; trust/, koryph.toml, plans/, the test and the doc are left out.
	t.Run("the card gives the tip's product total, and at the ceiling no warning", func(t *testing.T) {
		card := r.ok(t, "koryph", "review", "g")
		shows(t, card, `^size +3 product lines added, .*, removed -0; the tip holds 4 product lines$`)
		if strings.Contains(card, "warning") {
			t.Errorf("a warning:\n%s", card)
		}
	})
	r.onMain("koryph.toml", globs+"ceiling = 3\n")
	// A counted line on main, so the rebased tip holds 5 product lines where the branch's own tip holds 4.
	r.onMain("docs/user/m.go", "main\n")
	t.Run("past the ceiling the card gives the rebased tip's total, warns with both numbers, and the merge still lands",
		func(t *testing.T) {
			shows(t, r.ok(t, merging("g", "CONFIRM="+r.rebased(t, "g"))...),
				`^size +3 product lines added, .*, removed -0; the tip holds 5 product lines$`,
				`^warning +the tip holds 5 product lines, over refinement\.ceiling: 3$`)
			if !strings.Contains(r.ok(t, "show", "main:plans/g.md"), "\nstatus: done\n") {
				t.Errorf("main:\n%s", r.ok(t, "log", "-3", "--stat", "main"))
			}
		})
	t.Run("the done commit's Total: trailer gives the total the merge leaves", func(t *testing.T) {
		if out := r.ok(t, "log", "-1", "--format=%(trailers:key=Total)", "main"); out != "Total: 5\n\n" {
			t.Errorf("trailer:\n%q", out)
		}
	})
}
