// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"errors"
	"io/fs"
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
	r.git("-C", wt, "rebase", "-q", "--committer-date-is-author-date", "--reapply-cherry-picks", "main")
	id := strings.TrimSpace(r.ok(t, "-C", wt, "rev-parse", "HEAD"))
	r.git("worktree", "remove", "-f", wt)
	return id
}

// worktree adds a worktree on plan/slug and returns its path as git gives it.
func (r *repo) worktree(t *testing.T, slug string) string {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	wt := filepath.Join(dir, "wt-"+slug)
	r.git("worktree", "add", "-q", wt, "plan/"+slug)
	return wt
}

// stays checks that plan/slug is still at tip and wt still its worktree, on the disk too.
func (r *repo) stays(t *testing.T, slug, tip, wt string) {
	if _, err := os.Stat(wt); err != nil || r.id(t, "plan/"+slug) != tip ||
		!strings.Contains(r.ok(t, "worktree", "list"), wt+" ") {
		t.Errorf("plan/%s at %s (was %s), %s (%v), worktrees:\n%s", slug, r.id(t, "plan/"+slug), tip, wt, err,
			r.ok(t, "worktree", "list"))
	}
}

// gone checks that plan/slug and its worktree wt are gone, from git and from the disk.
func (r *repo) gone(t *testing.T, slug, wt string) {
	r.fails(t, "", nil, "rev-parse", "-q", "--verify", "plan/"+slug)
	if _, err := os.Stat(wt); !errors.Is(err, fs.ErrNotExist) || strings.Contains(r.ok(t, "worktree", "list"), wt+" ") {
		t.Errorf("%s stays (%v):\n%s", wt, err, r.ok(t, "worktree", "list"))
	}
}

// markedDone commits on main, past the guards, plans/slug.md set from approved to done by a commit with a done
// record's subject and trailers, if any; signed with keys' key unless key is empty.
func (r *repo) markedDone(t *testing.T, slug, trailers, key string) {
	r.stage("plans/"+slug+".md", strings.Replace(r.ok(t, "show", "main:plans/"+slug+".md"), "\nstatus: approved\n",
		"\nstatus: done\n", 1))
	args := []string{"commit", "-q", "--no-verify", "-m", "docs(plans): mark " + slug + " done", "-m", "fine"}
	if trailers != "" {
		args = append(args, "-m", trailers)
	}
	if key != "" {
		args = append([]string{"-c", "gpg.format=ssh", "-c", "user.signingkey=" + filepath.Join(keys, key)},
			append(args, "-S")...)
	}
	r.git(args...)
}

func (r *repo) id(t *testing.T, rev string) string {
	return strings.TrimSpace(r.ok(t, "rev-parse", rev))
}

const plain = "size: 1000\nfiles:\n  - docs/user/*\nverify: []\n"

// replayable is plan/slug, approved with front, three commits behind main: the first adds docs/user/<slug>-b.md, the
// second changes docs/user/a.md's first line from one to two, which conflicts with main's three, and the third changes
// it back, adds <slug>-c.md and appends the paragraph added, when given, to a.md. The whole change merges cleanly. The
// first and third commits carry the same Co-Authored-By trailer, and the third has its own author and date.
func (r *repo) replayable(t *testing.T, slug, front, added string) {
	r.onMain("docs/user/a.md", "one\n\nx\n\ny\n\nz\n")
	r.approved(t, slug, front)
	r.git("switch", "-q", "-c", "plan/"+slug)
	pat := "Co-Authored-By: Pat <pat@example.com>"
	r.stage("docs/user/"+slug+"-b.md", "b\n")
	r.ok(t, "commit", "-q", "-m", "docs(user): add b", "-m", pat)
	r.stage("docs/user/a.md", "two\n\nx\n\ny\n\nz\n")
	r.ok(t, "commit", "-q", "-m", "docs(user): say two")
	r.stage("docs/user/a.md", "one\n\nx\n\ny\n\nz\n"+added)
	r.stage("docs/user/"+slug+"-c.md", "c\n")
	r.ok(t, "GIT_AUTHOR_NAME=Dev", "GIT_AUTHOR_EMAIL=dev@example.com", "GIT_AUTHOR_DATE=2026-02-02T00:00:00Z", "commit",
		"-q", "-m", "docs(user): say one again", "-m", pat)
	r.git("switch", "-q", "main")
	r.onMain("docs/user/a.md", "three\n\nx\n\ny\n\nz\n")
}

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
	cTip := r.id(t, "plan/c")
	t.Run("make merge fast-forwards (CONFIRM may be longer than 12)", func(t *testing.T) {
		r.ok(t, merging("c", "CONFIRM="+r.id(t, "plan/c")[:16])...)
	})
	t.Run(
		"the done commit's body is the note and its trailers the measured numbers; a user with no settings file "+
			"merges at the default floor and the record says session",
		func(t *testing.T) {
			want := "docs(plans): mark c done\n\nround 1: fine\n\tindented[2J\nFix cycles: 0\n\n" +
				"Product: 0\nTests: 0\nDocs: 2\nSize: 1000\nTotal: 7\nBase: " + r.id(t, "main~3") + "\nIndependence: session\n" +
				"Branch: " + cTip + "\n\n"
			if out := r.ok(t, "log", "-1", "--format=%B", "main"); out != want {
				t.Errorf("message:\n%q", out)
			}
		},
	)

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
	wt := r.worktree(t, "h")
	want = r.rebased(t, "h")
	stdout, _, status := r.split(t, merging("h", "CONFIRM="+want[:12])...)
	t.Run("a checked-out plan branch does not stop the merge", func(t *testing.T) {
		if r.id(t, "main~1") != want {
			t.Errorf("not merged:\n%s", stdout)
		}
	})
	t.Run("a clean worktree that has the branch is removed with the branch", func(t *testing.T) {
		if status != 0 || !strings.Contains(stdout, "\nremoved "+wt+", the worktree of plan/h\n") {
			t.Errorf("status %d:\n%s", status, stdout)
		}
		r.gone(t, "h", wt)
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

	r.approved(t, "keep", plain)
	r.behind(t, "keep")
	keep := r.worktree(t, "keep")
	(&repo{t, keep}).write("notes.txt", "x\n")
	kept, want := r.id(t, "plan/keep"), r.rebased(t, "keep")
	stdout, _, status = r.split(t, merging("keep", "CONFIRM="+want[:12])...)
	t.Run("a worktree with an untracked file keeps the branch and is named", func(t *testing.T) {
		if status != 0 || r.id(t, "main~1") != want || !strings.Contains(stdout, "\nmerged, but plan/keep is kept: "+keep+
			", which has plan/keep checked out, has changes in notes.txt. Next: move what is needed out of "+keep+
			" and restore the rest, then koryph merge keep again\nmerged. Push when ready: koryph push\n") {
			t.Errorf("status %d:\n%s", status, stdout)
		}
		r.stays(t, "keep", kept, keep)
	})

	r.approved(t, "rebasing", plain)
	r.behind(t, "rebasing")
	rebasing := r.worktree(t, "rebasing")
	(&repo{t, rebasing}).write("notes.txt", "x\n")
	r.ok(t, merging("rebasing", "CONFIRM="+r.rebased(t, "rebasing")[:12])...)
	if err := os.Remove(filepath.Join(rebasing, "notes.txt")); err != nil {
		t.Fatal(err)
	}
	r.onMain("docs/user/rebasing.md", "changed on main\n")
	// koryph rebase refuses a done plan; reapplied, the branch's commit conflicts with main's change to its copy.
	r.try("-C", rebasing, "rebase", "-q", "--reapply-cherry-picks", "main")
	refs, worktrees := r.ok(t, "for-each-ref"), r.ok(t, "worktree", "list")
	t.Run("a branch being rebased is kept with its worktree", func(t *testing.T) {
		_, stderr, status := r.split(t, "koryph", "merge", "rebasing")
		if status != 3 || stderr != "koryph merge: refused the merge: plans/rebasing.md on main has status: done, so it "+
			"is already merged, but plan/rebasing is kept: plan/rebasing is being rebased in "+rebasing+". Next: koryph "+
			"rebase --abort rebasing, then koryph merge rebasing again (owner)\n" ||
			r.ok(t, "for-each-ref") != refs || r.ok(t, "worktree", "list") != worktrees {
			t.Errorf("status %d:\n%s", status, stderr)
		}
	})
	r.git("-C", rebasing, "rebase", "--abort")

	if err := os.Remove(filepath.Join(keep, "notes.txt")); err != nil {
		t.Fatal(err)
	}
	main = r.id(t, "main")
	t.Run("merging a done plan again deletes its leftover branch at the recorded tip", func(t *testing.T) {
		stdout, _, status := r.split(t, "koryph", "merge", "keep")
		if status != 0 || stdout != "removed "+keep+", the worktree of plan/keep\ndeleted plan/keep, which its merge "+
			"left at "+kept[:12]+"\n" || r.id(t, "main") != main {
			t.Errorf("status %d, main %s (was %s):\n%s", status, r.id(t, "main"), main, stdout)
		}
		r.gone(t, "keep", keep)
	})

	r.approved(t, "moved", plain)
	r.startBranch("moved")
	r.commit(t)
	r.git("switch", "-q", "main")
	moved := &repo{t, r.worktree(t, "moved")}
	moved.write("notes.txt", "x\n")
	kept = r.id(t, "plan/moved")
	r.ok(t, merging("moved", "CONFIRM="+kept[:12])...)
	moved.stage("notes.txt", "x\n")
	moved.git("commit", "-q", "--no-verify", "-m", "docs(user): late")
	t.Run("a leftover that moved from the recorded tip is kept", func(t *testing.T) {
		tip := r.id(t, "plan/moved")
		_, stderr, status := r.split(t, "koryph", "merge", "moved")
		if status != 3 || stderr != "koryph merge: refused the merge: plans/moved.md on main has status: done, so it is "+
			"already merged, but plan/moved is kept: plan/moved moved from "+kept[:12]+", where the merge left it. Next: "+
			"the owner deletes it: git branch -D plan/moved (owner)\n" {
			t.Errorf("status %d:\n%s", status, stderr)
		}
		r.stays(t, "moved", tip, moved.dir)
	})

	// Done commits made by hand, the first signed but without Branch:, the second unsigned but otherwise whole; each
	// with a valid Base:.
	for _, row := range []struct{ slug, name string }{
		{"old", "a done commit without Branch keeps the refusal and names the deletion for the owner"},
		{"forged", "an unsigned done commit naming the tip deletes nothing"},
	} {
		r.approved(t, row.slug, plain)
		r.startBranch(row.slug)
		r.commit(t)
		r.git("switch", "-q", "main")
		wt, tip := r.worktree(t, row.slug), r.id(t, "plan/"+row.slug)
		if row.slug == "old" {
			r.markedDone(t, row.slug, "Base: "+r.id(t, "main"), "key")
		} else {
			r.markedDone(t, row.slug, "Base: "+r.id(t, "main")+"\nBranch: "+tip, "")
		}
		refused := func(t *testing.T) {
			_, stderr, status := r.split(t, "koryph", "merge", row.slug)
			if status != 3 || stderr != "koryph merge: refused work on plan/"+row.slug+": plans/"+row.slug+".md on main "+
				"has status: done, so it is already merged. Next: its done commit records no Branch: koryph can trust, "+
				"so the owner deletes plan/"+row.slug+" once: git branch -D plan/"+row.slug+"; koryph push, if origin "+
				"lacks it; further work takes a new plan (owner)\n" {
				t.Errorf("status %d:\n%s", status, stderr)
			}
			r.stays(t, row.slug, tip, wt)
		}
		t.Run(row.name, func(t *testing.T) {
			refused(t)
			if row.slug != "old" {
				return
			}
			// A later signed commit with a done record's subject and a whole record, which sets a body line, not the
			// front matter's status, to status: done.
			r.onMain("plans/old.md", r.ok(t, "show", "main:plans/old.md")+"\nstatus: approved\n")
			r.markedDone(t, row.slug, "Base: "+r.id(t, "main")+"\nBranch: "+tip, "key")
			refused(t)
		})
	}

	// y is over its size, so the note gives a reason.
	r.write("note.md", note+"Over target: one file of data\n")
	// 2.28 x 25 is 56.99999999999999 in floats.
	r.onMain("koryph.toml", "[refinement]\nsize_cap = 2.28\n")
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

	r = newRepo(t)
	r.approved(t, "home", plain)
	r.startBranch("home")
	r.commit(t)
	clone, err := filepath.EvalSymlinks(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	linked := &repo{t, filepath.Join(t.TempDir(), "linked")}
	r.git("worktree", "add", "-q", linked.dir, "main")
	linked.write("note.md", note)
	stdout, _, status = linked.split(t, merging("home", "CONFIRM="+r.id(t, "plan/home")[:12])...)
	t.Run("a branch checked out in the clone itself is kept naming it", func(t *testing.T) {
		if status != 0 || r.ok(t, "log", "-1", "--format=%s", "main") != "docs(plans): mark home done\n" ||
			!strings.Contains(stdout, "\nmerged, but plan/home is kept: plan/home is checked out in "+clone+
				", the clone's own checkout. Next: switch "+clone+" to another branch or detach it (git -C "+clone+
				" switch --detach), then koryph merge home again\n") {
			t.Errorf("status %d:\n%s", status, stdout)
		}
		r.stays(t, "home", r.id(t, "main~1"), clone)
	})

	r = newRepo(t)
	r.write("note.md", note)
	mark = t.TempDir()
	r.replayable(t, "p", "size: 1000\nfiles:\n  - docs/user/*\nverify:\n  - grep -qx three docs/user/a.md && "+
		"test -f docs/user/p-b.md && test -f docs/user/p-c.md && touch \"$MARK/verified\"\n", "")
	main, tip = r.id(t, "main"), r.id(t, "plan/p")
	stop, author := r.id(t, "plan/p~1"), r.ok(t, "log", "-1", "--format=%an <%ae> %ad", "plan/p")
	out, _ = r.try(merging("p", "MARK="+mark)...)
	token := regexp.MustCompile(`CONFIRM=([0-9a-f]{12})`).FindStringSubmatch(out)
	t.Run("a behind branch whose middle commit conflicts is replayed as one commit", func(t *testing.T) {
		if _, err := os.Stat(filepath.Join(mark, "verified")); err != nil || token == nil || !strings.Contains(out,
			"koryph merge: commit "+stop[:12]+" of plan/p conflicts with main, but the whole change merges cleanly: "+
				"replaying it as one commit\n") {
			t.Fatalf("not replayed and verified (%v):\n%s", err, out)
		}
	})
	t.Run("main holds the one commit then the done commit", func(t *testing.T) {
		if token == nil {
			t.Fatal("the first run printed no CONFIRM")
		}
		r.ok(t, merging("p", "MARK="+mark, "CONFIRM="+token[1])...)
		want := "docs(user): add b\n\nkoryph merge replayed plan/p onto main as one commit: its commit \"docs(user): " +
			"say two\" conflicts with main, and the whole change does not.\n\nThe branch's commits, oldest first:\n" +
			"- docs(user): add b\n- docs(user): say two\n- docs(user): say one again\n\n" +
			"Co-Authored-By: Pat <pat@example.com>\nPlan: plans/p.md\n\n"
		if got := r.ok(t, "log", "-1", "--format=%B", "main~1"); got != want || r.id(t, "main~2") != main ||
			r.ok(t, "log", "-1", "--format=%an <%ae> %ad", "main~1") != author ||
			r.id(t, "main~1")[:12] != token[1] || r.ok(t, "log", "-1", "--format=%s", "main") != "docs(plans): mark p done\n" {
			t.Errorf("main:\n%s\nthe one commit's message:\n%q", r.ok(t, "log", "-3", "--format=%h %s", "main"), got)
		}
		r.fails(t, "", nil, "rev-parse", "-q", "--verify", "plan/p")
	})

	r.onMain("koryph.toml", "[[tool]]\nname = \"both\"\nglob = \"docs/user/*.md\"\ncheck = [\"sh\", \"-c\", "+
		"\"for f; do grep -qx three $f && grep -qx 'added on the branch' $f && exit 1; done; exit 0\", \"sh\"]\n"+
		"commit = true\n")
	r.replayable(t, "q", plain, "\nadded on the branch\n")
	main, tip = r.id(t, "main"), r.id(t, "plan/q")
	t.Run("a replay whose merged content fails a commit guard is refused", func(t *testing.T) {
		r.fails(t, `refused the commit: staged files fail both\.`, refusal, merging("q", "CONFIRM=x")...)
		if r.id(t, "main") != main || r.id(t, "plan/q") != tip || strings.Count(r.ok(t, "worktree", "list"), "\n") != 1 {
			t.Errorf("main %s, plan/q %s, worktrees:\n%s", r.id(t, "main"), r.id(t, "plan/q"), r.ok(t, "worktree", "list"))
		}
	})
	r.onMain("koryph.toml", "")

	r.approved(t, "w", plain)
	r.startBranch("w")
	r.stage("docs/user/a.md", "four\n\nx\n\ny\n\nz\n")
	r.commit(t)
	r.git("switch", "-q", "main")
	r.onMain("docs/user/a.md", "five\n\nx\n\ny\n\nz\n")
	main, tip = r.id(t, "main"), r.id(t, "plan/w")
	t.Run("a branch whose whole change conflicts is refused naming the file and koryph rebase", func(t *testing.T) {
		r.fails(
			t,
			`refused the merge: plan/w conflicts with main in docs/user/a\.md\. Next: koryph rebase w, `+
				`as \.koryph/docs/rebase\.md says, then koryph merge w <NOTE> again \(owner\)`,
			refusal,
			merging("w", "CONFIRM=x")...)
		if r.id(t, "main") != main || r.id(t, "plan/w") != tip {
			t.Errorf("main %s (was %s), plan/w %s (was %s)", r.id(t, "main"), main, r.id(t, "plan/w"), tip)
		}
	})
	held := filepath.Join(t.TempDir(), "held")
	r.git("worktree", "add", "-q", held, "plan/w")
	r.try("-C", held, "rebase", "-q", "main")
	t.Run("a merge while the branch is being rebased is refused", func(t *testing.T) {
		r.fails(t, `refused the merge: plan/w is being rebased in .*/held\. Next: koryph rebase w to finish it, or `+
			`koryph rebase --abort w \(owner\)`, refusal, merging("w", "CONFIRM=x")...)
	})
	r.git("-C", held, "rebase", "--abort")

	// main takes the same change as the branch's commit, then reverts it.
	r.approved(t, "v", plain)
	r.startBranch("v")
	r.commit(t)
	r.git("switch", "-q", "main")
	r.onMain("docs/user/v.md", "v\n")
	r.git("rm", "-q", "docs/user/v.md")
	r.git("commit", "-q", "--no-verify", "-m", "test: revert v")
	t.Run("a commit whose copy main took and reverted is kept by the rebase", func(t *testing.T) {
		r.ok(t, merging("v", "CONFIRM="+r.rebased(t, "v")[:12])...)
		r.ok(t, "cat-file", "-e", "main:docs/user/v.md")
	})

	r.git("config", "--unset", "core.hooksPath")
	r.git("koryph", "setup")
	r.write(".git/hooks/pre-rebase", "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(filepath.Join(r.dir, ".git/hooks/pre-rebase"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Run("a rebase that fails without a conflict keeps the words of git", func(t *testing.T) {
		out, _ := r.try(merging("w", "CONFIRM=x")...)
		if !regexp.MustCompile(`refused the merge: git rebase failed with exit status 1: error: The pre-rebase hook `+
			`refused to rebase\. Next: `).MatchString(out) || strings.Contains(out, "replaying") {
			t.Errorf("output:\n%s", out)
		}
	})
}

func TestMergeEntry(t *testing.T) {
	r := newRepo(t)
	r.cleanNote()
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
	delegate := "PLAN_SIGNING_KEY=" + filepath.Join(keys, "delegate")
	for _, row := range []struct {
		name    string
		setting string // autonomy.merge on main
		slug    string
		files   string // the plan's files: beside docs/user/*, if any
		env     []string
		refused bool
	}{
		{name: "a delegate merges without confirming when autonomy.merge on main is delegate", setting: "delegate",
			slug: "d"},
		{name: "a delegate cannot merge a plan that reaches trust/", setting: "delegate", slug: "t", files: "trust/*",
			refused: true},
		{
			name:    "a delegate cannot merge with OVERSIZE",
			setting: "delegate", slug: "o", env: []string{"OVERSIZE=x"}, refused: true,
		},
		{
			name:    "the same key is refused with main unchanged while the setting is owner",
			setting: "owner", slug: "o", refused: true,
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			r := newRepo(t)
			r.cleanNote()
			r.stage("trust/delegates", signer(t, "bot@example.com", "delegate"))
			r.onMain("koryph.toml", "[autonomy]\nmerge = \""+row.setting+"\"\n")
			front := plain
			if row.files != "" {
				front = "size: 1000\nfiles:\n  - docs/user/*\n  - " + row.files + "\nverify: []\n"
			}
			r.approved(t, row.slug, front)
			r.startBranch(row.slug)
			r.commit(t)
			r.git("switch", "-q", "main")
			env := row.env
			if row.setting == "owner" {
				env = append(env, "CONFIRM="+r.rebased(t, row.slug)[:12])
			}
			if !row.refused {
				// An untracked file in the branch's worktree keeps both through the merge.
				wt, tip := r.worktree(t, row.slug), r.id(t, "plan/"+row.slug)
				(&repo{t, wt}).write("notes.txt", "x\n")
				r.ok(t, merging(row.slug, append(env, delegate)...)...)
				t.Run("and the done commit carries the Delegated trailer", func(t *testing.T) {
					want := "Product: 0\nTests: 0\nDocs: 1\nSize: 1000\nTotal: 10\nBase: " + r.id(t, "main~2") +
						"\nIndependence: session\nBranch: " + tip + "\nDelegated: merge\n\n"
					if out := r.ok(t, "log", "-1", "--format=%(trailers:only)", "main"); out != want {
						t.Errorf("trailers:\n%s", out)
					}
				})
				t.Run("the retry deletes a branch whose done commit the delegate signed", func(t *testing.T) {
					if err := os.Remove(filepath.Join(wt, "notes.txt")); err != nil {
						t.Fatal(err)
					}
					main := r.id(t, "main")
					if stdout, stderr, status := r.split(t, "koryph", "merge", row.slug); status != 0 ||
						r.id(t, "main") != main {
						t.Errorf("status %d, main %s (was %s):\n%s%s", status, r.id(t, "main"), main, stdout, stderr)
					}
					r.gone(t, row.slug, wt)
				})
				return
			}
			main, tip := r.id(t, "main"), r.id(t, "plan/"+row.slug)
			r.fails(t, "not signed by a key in trust/approvers", refusal, merging(row.slug, append(env, delegate)...)...)
			if r.id(t, "main") != main || r.id(t, "plan/"+row.slug) != tip ||
				r.ok(t, "status", "--porcelain", "--untracked-files=no") != "" {
				t.Errorf("main %s (was %s), plan/%s %s (was %s)", r.id(t, "main"), main, row.slug, r.id(t, "plan/"+row.slug), tip)
			}
			if row.setting == "owner" {
				t.Run("a done commit signed by a delegate the merge did not allow deletes nothing", func(t *testing.T) {
					r.markedDone(t, row.slug, "Base: "+main+"\nBranch: "+tip, "delegate")
					_, stderr, status := r.split(t, "koryph", "merge", row.slug)
					if status != 3 || !strings.Contains(stderr, "Next: its done commit records no Branch: koryph can trust") ||
						r.id(t, "plan/"+row.slug) != tip {
						t.Errorf("status %d, plan/%s %s (was %s):\n%s", status, row.slug, r.id(t, "plan/"+row.slug), tip, stderr)
					}
				})
			}
		})
	}
}

// TestMergeAction: a delegate's approval stops counting once an action names a file of its plan.
func TestMergeAction(t *testing.T) {
	r := newRepo(t)
	r.cleanNote()
	r.stage("trust/delegates", signer(t, "bot@example.com", "delegate"))
	autonomy := "[autonomy]\napprove = \"delegate\"\n"
	r.onMain("koryph.toml", autonomy)
	r.plan("p", "draft", false, "scripts/*")
	r.ok(t, approveAs("delegate", "p")...)
	r.git("switch", "-q", "-c", "plan/p")
	r.stage("scripts/lib.sh", "# changed\n")
	r.ok(t, "commit", "-q", "-m", "feat: change lib")
	r.git("switch", "-q", "main")
	r.onMain("koryph.toml", autonomy+deploying)
	main := r.id(t, "main")
	r.fails(t, "not signed by a key in trust/approvers", refusal, merging("p", "CONFIRM="+r.rebased(t, "p")[:12])...)
	if r.id(t, "main") != main {
		t.Errorf("main moved to %s", r.id(t, "main"))
	}
}

func TestMergeSkills(t *testing.T) {
	// delegated is a repository whose merges need no confirming. Which keys may sign for the skills'
	// paths is TestProtected's (the globs) and TestDelegate's and TestMergeDelegate's (the steps).
	delegated := func() *repo {
		r := newRepo(t)
		r.cleanNote()
		r.onMain("koryph.toml", "[autonomy]\nmerge = \"delegate\"\n")
		return r
	}
	// guarded runs plan slug in r, listing files and making change, approved and merged by an approver.
	guarded := func(r *repo, slug string, files []string, change func()) {
		r.plan(slug, "draft", false, files...)
		r.ok(t, approveAs("key", slug)...)
		r.git("switch", "-q", "-c", "plan/"+slug)
		change()
		r.commit(t)
		r.git("switch", "-q", "main")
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

	// .agents/skills itself, where main holds no skill that a plan naming only it could not remove.
	root := delegated()
	guarded(root, "root", []string{".agents/skills"}, func() { root.stage(".agents/skills", "plain\n") })
}

func TestMergeIndependence(t *testing.T) {
	for _, row := range []struct {
		name  string
		floor string // review.independence on main
		tiers string // the user's settings
		// level is the level the settings reach, as the card, the done commit or the refusal states it.
		level   string
		refused bool
	}{
		{
			name:    "with the floor at harness and one harness the merge is refused and doctor fails, naming another harness",
			floor:   "harness",
			tiers:   "harnesses = [\"claude\"]\n",
			level:   "session (implementer claude, reviewer claude)",
			refused: true,
		},
		{
			// gork is left out, so codex is the first harness listed, and the implementer's entry names one not listed.
			name:  "the card and the done commit state the level the fallback gives",
			floor: "harness",
			tiers: "harnesses = [\"gork\", \"codex\", \"claude\"]\n[roles]\nimplementer = \"grok\"\nreviewer = \"claude\"\n",
			level: "harness (implementer codex, reviewer claude)",
		},
		{
			name:  "with the floor at model, one harness and two different models reach it",
			floor: "model",
			tiers: "harnesses = [\"claude\"]\n[claude]\nimplementer = \"mid\"\nreviewer = \"big\"\n",
			level: "model (implementer claude mid, reviewer claude big)",
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			r := newRepo(t)
			r.cleanNote()
			file := filepath.Join(r.dir, "../config/koryph/tiers.toml")
			env := "XDG_CONFIG_HOME=" + filepath.Join(r.dir, "../config")
			r.tiers(row.tiers)
			r.onMain("koryph.toml", "[review]\nindependence = \""+row.floor+"\"\n")
			r.approved(t, "h", plain)
			r.startBranch("h")
			r.commit(t)
			r.git("switch", "-q", "main")
			main := r.id(t, "main")
			if row.refused {
				next := `, below review\.independence harness on main\. ` +
					`Next: set another harness for the reviewer in ` + regexp.QuoteMeta(file) + ` \(you\)$`
				r.fails(
					t,
					`(?m)^koryph merge: refused the merge: the settings reach `+regexp.QuoteMeta(row.level)+next,
					refusal,
					merging("h", env, "CONFIRM="+r.id(t, "plan/h"))...)
				r.broken(t, `review: refused the review: the settings reach `+regexp.QuoteMeta(row.level)+next, env)
				if r.id(t, "main") != main {
					t.Errorf("main moved:\n%s", r.ok(t, "log", "--format=%h %s", "main"))
				}
				return
			}
			shows(t, r.ok(t, env, "koryph", "review", "h"), `^independence `+regexp.QuoteMeta(row.level)+`$`)
			r.ok(t, merging("h", env, "CONFIRM="+r.id(t, "plan/h"))...)
			if out := r.ok(
				t,
				"log",
				"-1",
				"--format=%(trailers:key=Independence)",
				"main",
			); out != "Independence: "+row.level+"\n\n" ||
				r.id(t, "main") == main {
				t.Errorf("trailer:\n%q", out)
			}
		})
	}

	r := newRepo(t)
	r.approved(t, "h", plain)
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
	r.onMain("koryph.toml", "[autonomy]\nmerge = \"delegate\"\n[refinement]\n"+
		"uncounted = [\"*.lock\"]\ntests = [\"*_test.go\", \"*.lock\"]\ndocs = [\"*.md\", \"*_test.go\"]\n")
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
	r.cleanNote()
	branch("w", "2", 2)
	wTip := r.id(t, "plan/w")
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
		) + "\nIndependence: session\nBranch: " + wTip + "\n\n"
		if out := r.ok(t, "log", "-1", "--format=%(trailers:only)", "main"); out != want {
			t.Errorf("trailers:\n%s", out)
		}
	})

	branch("o", "2", 3)
	branch("c", "1", 3)
	over := `(?m)refused the merge: plan/o adds 3 lines of product code, over its size: 2, ` +
		`and no line of the note starts 'Over target: ' with a reason\. Next: have the reviewer add to the note ` +
		`a line 'Over target: ' and what the extra product lines are for \(you\)$`
	capped := `(?m)refused the merge: plan/c adds 3 lines of product code, over 2 times its size: 1\. ` +
		`Next: have the reviewer state whether each line over the cap is needed; ` +
		`merge with OVERSIZE=<reason> and an approver's key \(owner\)$`
	// The note in effect when the plans over the cap are refused.
	reasoned := "fine\nFix cycles: 0\nOver target: a helper the plan missed\n"
	for _, row := range []struct {
		name, slug, note string
		env              []string
		refusal          string
	}{
		{
			"product lines over size: are refused with no Over target: line in the note",
			"o", "fine\n", []string{delegate}, over,
		},
		{
			"product lines over size: are refused with an Over target: line of blanks",
			"o", "fine\nOver target:  \t\n", []string{delegate}, over,
		},
		{
			"product lines over size: are refused with an indented Over target: line",
			"o", "fine\n Over target: indented\n", []string{delegate}, over,
		},
		{
			"product lines over size: are refused with the placeholder <reason> on the Over target: line",
			"o", "fine\nOver target: <reason> \n", []string{delegate}, over,
		},
		{"over size_cap times size: the merge is refused without OVERSIZE", "c", reasoned, nil, capped},
		{"an OVERSIZE of blanks is no reason", "c", reasoned, []string{"OVERSIZE= \t"}, capped},
		{"the placeholder OVERSIZE=<reason> is no reason", "c", reasoned, []string{"OVERSIZE=<reason>"}, capped},
	} {
		t.Run(row.name, func(t *testing.T) {
			r.write("note.md", row.note)
			refs := r.ok(t, "for-each-ref")
			r.fails(t, row.refusal, refusal, merging(row.slug, row.env...)...)
			if out := r.ok(t, "for-each-ref"); out != refs {
				t.Errorf("refs:\n%s", out)
			}
		})
	}
	r.write("note.md", reasoned)
	t.Run("and merge with it", func(t *testing.T) { r.ok(t, merging("o", delegate)...) })
	t.Run("an approver's merges with a reason", func(t *testing.T) {
		r.ok(t, merging("c", "OVERSIZE=each line needed")...)
		if out := r.ok(t, "log", "-1", "--format=%(trailers:key=Oversize)", "main"); out != "Oversize: each line needed\n\n" {
			t.Errorf("trailer:\n%q", out)
		}
	})

	lines := strings.Repeat("test\n", 10)
	r.onMain("docs/user/moved_test.go", lines)
	r.approved(t, "m", "size: 1\nfiles:\n  - docs/user/*\nverify: []\n")
	r.startBranch("m")
	r.stage("docs/user/moved_test.go", lines+strings.Repeat("more\n", 3))
	r.commit(t)
	r.git("switch", "-q", "main")
	r.git("mv", "docs/user/moved_test.go", "docs/user/moved.go")
	r.git("commit", "-q", "--no-verify", "-m", "test: make the test file a product file") // setup only
	t.Run("test lines that the rebase makes product lines count towards the cap", func(t *testing.T) {
		refs := r.ok(t, "for-each-ref")
		r.fails(t, strings.Replace(capped, "plan/c", "plan/m", 1), refusal, merging("m", delegate)...)
		if out := r.ok(t, "for-each-ref"); out != refs {
			t.Errorf("refs:\n%s", out)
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
	r.onMain("koryph.toml", globs+"ceiling = 4\n")
	r.approved(t, "g", plain)
	r.git("switch", "-q", "-c", "plan/g")
	r.stage("docs/user/g.go", strings.Repeat("code\n", 3))
	r.stage("docs/user/g_test.go", strings.Repeat("test\n", 4))
	r.stage("docs/user/g.md", strings.Repeat("doc\n", 5))
	r.commit(t)
	r.git("switch", "-q", "main")
	r.cleanNote()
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
