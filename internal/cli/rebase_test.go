// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// conflicting is plan/slug, approved, three commits by dev@example.com behind main: the first changes
// docs/user/<slug>-a.md and the third <slug>-c.md, each conflicting with main, and the second adds <slug>-b.md. It
// returns the three commits, oldest first.
func (r *repo) conflicting(t *testing.T, slug string) []string {
	a, c := "docs/user/"+slug+"-a.md", "docs/user/"+slug+"-c.md"
	r.onMain(a, "one\n")
	r.onMain(c, "one\n")
	r.approved(t, slug, plain)
	r.git("switch", "-q", "-c", "plan/"+slug)
	var ids []string
	for i, path := range []string{a, "docs/user/" + slug + "-b.md", c} {
		r.stage(path, "two\n")
		r.ok(t, "GIT_AUTHOR_EMAIL=dev@example.com", "commit", "-q", "-m", fmt.Sprintf("docs(user): change %s %d", slug, i+1))
		ids = append(ids, r.id(t, "HEAD"))
	}
	r.git("switch", "-q", "main")
	r.onMain(a, "three\n")
	r.onMain(c, "three\n")
	return ids
}

// status runs args and returns the output, both streams in one, and the exit status.
func (r *repo) status(args ...string) (string, int) {
	out, err := r.try(args...)
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return out, exit.ExitCode()
	}
	return out, 0
}

// gitPath is name's path in the git directory of the worktree at dir.
func (r *repo) gitPath(t *testing.T, dir, name string) string {
	return strings.TrimSpace(r.ok(t, "-C", dir, "rev-parse", "--path-format=absolute", "--git-path", name))
}

func TestRebase(t *testing.T) {
	r := newRepo(t)
	r.git("config", "--unset", "core.hooksPath")
	r.git("koryph", "setup")
	r.stage("plans/d.md", "---\nstatus: draft\n"+plain+"---\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(plans): add d")
	r.git("branch", "plan/d")
	r.approved(t, "n", plain)
	r.startBranch("n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(user): add n")
	r.git("switch", "-q", "main")
	r.onMain("docs/user/later.md", "later\n")
	t.Run("an unapproved plan or a bad commit range is refused", func(t *testing.T) {
		r.fails(t, `plans/d\.md on main has status 'draft', not 'approved'`, refusal, "koryph", "rebase", "d")
		r.fails(t, "does not carry the trailer Plan: plans/n.md", refusal, "koryph", "rebase", "n")
	})

	ids := r.conflicting(t, "r")
	tip := ids[2]
	confirm := "CONFIRM=" + tip[:12]
	held := filepath.Join(t.TempDir(), "held")
	r.git("worktree", "add", "-q", held, "plan/r")
	(&repo{t, held}).write("docs/user/r-a.md", "changed\n")
	t.Run("a worktree with uncommitted changes is refused", func(t *testing.T) {
		r.fails(t, `/held has changes in docs/user/r-a\.md\. Next: commit them on plan/r or restore them \(you\)`,
			refusal, confirm, "koryph", "rebase", "r")
	})
	r.git("worktree", "remove", "--force", held)
	place := filepath.Join(filepath.Dir(r.dir), "worktrees", "r")
	refs, worktrees := r.ok(t, "for-each-ref"), r.ok(t, "worktree", "list")
	t.Run("in owner mode a refused confirmation changes nothing", func(t *testing.T) {
		r.fails(t, "there is no terminal to confirm on", refusal, "koryph", "rebase", "r")
		if _, err := os.Stat(place); r.ok(t, "for-each-ref") != refs || r.ok(t, "worktree", "list") != worktrees ||
			err == nil {
			t.Errorf("refs:\n%s\nworktrees:\n%s", r.ok(t, "for-each-ref"), r.ok(t, "worktree", "list"))
		}
	})

	out, code := r.status(confirm, "koryph", "rebase", "r")
	wt := &repo{t, place}
	t.Run("with no worktree holding the branch it adds one beside the clone and says where", func(t *testing.T) {
		if !regexp.MustCompile(`(?m)^koryph rebase: plan/r is checked out in no worktree: added one at .*/worktrees/r$`).
			MatchString(out) || strings.TrimSpace(wt.ok(t, "rev-parse", "REBASE_HEAD")) != ids[0] {
			t.Errorf("output:\n%s", out)
		}
	})
	t.Run("a conflicting commit stops the rebase naming it and the file", func(t *testing.T) {
		if want := `(?m)^koryph rebase: refused the rebase: commit ` + ids[0][:12] + ` docs\(user\): change r 1 of ` +
			`plan/r conflicts with main in docs/user/r-a\.md\. Next: resolve each file in .*/worktrees/r as ` +
			`\.koryph/docs/rebase\.md says, keeping both sides' intent, git add it, then koryph rebase r again; ` +
			`or koryph rebase --abort r \(owner\)$`; code != 3 ||
			!regexp.MustCompile(want).MatchString(out) {
			t.Errorf("status %d, output:\n%s", code, out)
		}
	})
	t.Run("run again with the file unmerged it is refused naming the file", func(t *testing.T) {
		r.fails(t, `refused the rebase: still conflicted: docs/user/r-a\.md\.`, refusal, "koryph", "rebase", "r")
	})
	wt.stage("docs/user/r-a.md", "two and three\n")
	wt.write("docs/user/r-a.md", "more\n")
	t.Run("a resolution not staged is refused naming the file", func(t *testing.T) {
		r.fails(t, `changed but not staged, so a commit would leave the change out: docs/user/r-a\.md\.`, refusal,
			"koryph", "rebase", "r")
	})
	wt.git("checkout", "--", "docs/user/r-a.md")
	wt.stage("Makefile", "all:\n#\n")
	t.Run("a staged path outside files is refused by the commit guard", func(t *testing.T) {
		r.fails(t, "(?s)Makefile is outside plans/r.md files:.*the commit of the resolution did not succeed", refusal,
			"koryph", "rebase", "r")
	})
	wt.git("checkout", "HEAD", "--", "Makefile")
	out, code = r.status("koryph", "rebase", "r")
	t.Run("a resolution is committed with the message author and trailer of its commit and stops at the next conflict",
		func(t *testing.T) {
			resolved, _, _ := strings.Cut(wt.ok(t, "rev-list", "--reverse", "main..HEAD"), "\n")
			format := "--format=%an <%ae> %ad%n%B"
			if was := r.ok(t, "log", "-1", format, ids[0]); code != 3 || !strings.Contains(out, ids[2][:12]+
				" docs(user): change r 3 of plan/r conflicts with main in docs/user/r-c.md.") ||
				r.ok(t, "log", "-1", format, resolved) != was || !strings.Contains(was, "\nPlan: plans/r.md\n") {
				t.Errorf("status %d:\n%s\n%s", code, out, r.ok(t, "log", "-1", format, resolved))
			}
		})
	wt.stage("docs/user/r-c.md", "two and three\n")
	wt.ok(t, "commit", "-q", "-C", "REBASE_HEAD")
	record := r.gitPath(t, place, "rebase-merge/koryph-stop")
	// As a run interrupted after it committed the resolution leaves the record.
	stopped, _ := os.ReadFile(record)
	if err := os.WriteFile(record, []byte(string(stopped)+"resolved "+wt.id(t, "HEAD")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wt.stage("docs/user/r-b.md", "staged later\n")
	head, index := wt.id(t, "HEAD"), wt.ok(t, "write-tree")
	t.Run("a change staged after a recorded resolution is refused naming it and left as it was", func(t *testing.T) {
		r.fails(t, `refused the rebase: staged after the resolution was committed, so git would commit it without the `+
			`hooks: docs/user/r-b\.md\. Next: move the change out of the worktree, git restore --staged --worktree each `+
			`file, then koryph rebase r again \(you\)`, refusal, "koryph", "rebase", "r")
		if staged, _ := os.ReadFile(filepath.Join(place, "docs/user/r-b.md")); wt.id(t, "HEAD") != head ||
			wt.ok(t, "write-tree") != index || string(staged) != "staged later\n" {
			t.Errorf("HEAD %s, index %s, docs/user/r-b.md %q", wt.id(t, "HEAD"), wt.ok(t, "write-tree"), staged)
		}
	})
	wt.git("restore", "--staged", "--worktree", "docs/user/r-b.md")
	wt.git("reset", "-q", "--soft", "HEAD^")
	head, index = wt.id(t, "HEAD"), wt.ok(t, "write-tree")
	t.Run("a reset after a recorded resolution is refused naming the state and left as it was", func(t *testing.T) {
		r.fails(t, `refused the rebase: HEAD is at `+head[:12]+`, a commit made during the rebase outside koryph\. `+
			`Next: koryph rebase --abort r \(you\)`, refusal, "koryph", "rebase", "r")
		if wt.id(t, "HEAD") != head || wt.ok(t, "write-tree") != index {
			t.Errorf("HEAD %s, index %s", wt.id(t, "HEAD"), wt.ok(t, "write-tree"))
		}
	})
	wt.git("reset", "-q", "--soft", "HEAD@{1}")
	out, code = r.status("koryph", "rebase", "r")
	t.Run("a resolution committed before an interruption is continued and kept once", func(t *testing.T) {
		if subjects := r.ok(t, "log", "--reverse", "--format=%s", "main..plan/r"); code != 0 ||
			subjects != "docs(user): change r 1\ndocs(user): change r 2\ndocs(user): change r 3\n" {
			t.Errorf("status %d:\n%s\n%s", code, out, subjects)
		}
	})
	t.Run("each kept commit is on top of main and the range diff is printed", func(t *testing.T) {
		r.ok(t, "merge-base", "--is-ancestor", "main", "plan/r")
		if want := "rebased plan/r onto main at " + r.id(t, "plan/r")[:12] + ". Before the merge, run verify: again " +
			"and have the reviewer read: git range-diff main " + tip[:12] + " plan/r\n"; !strings.HasSuffix(out, want) {
			t.Errorf("output:\n%s\nwant it to end with\n%s", out, want)
		}
	})

	ids = r.conflicting(t, "e")
	r.status("CONFIRM="+ids[2][:12], "koryph", "rebase", "e")
	e := &repo{t, filepath.Join(filepath.Dir(r.dir), "worktrees", "e")}
	e.git("checkout", "--ours", "--", "docs/user/e-a.md")
	e.git("add", "docs/user/e-a.md")
	out, code = r.status("koryph", "rebase", "e")
	t.Run("a resolution that empties its commit drops it with a line", func(t *testing.T) {
		if code != 3 || !strings.Contains(out, "koryph rebase: commit "+ids[0][:12]+" is empty once resolved: dropped\n") ||
			!strings.Contains(out, "commit "+ids[2][:12]+" docs(user): change e 3 of plan/e conflicts") {
			t.Errorf("status %d:\n%s", code, out)
		}
	})

	ids = r.conflicting(t, "i")
	r.status("CONFIRM="+ids[2][:12], "koryph", "rebase", "i")
	in := &repo{t, filepath.Join(filepath.Dir(r.dir), "worktrees", "i")}
	// interrupted runs koryph rebase i with path's resolution staged and a post-commit hook that makes the record
	// read-only, so the run ends after koryph's commit and before its record of it; it returns that commit.
	interrupted := func(path string) string {
		in.stage(path, "two and three\n")
		hook, record := filepath.Join(r.dir, ".git/hooks/post-commit"), r.gitPath(t, in.dir, "rebase-merge/koryph-stop")
		r.write(".git/hooks/post-commit", "#!/bin/sh\nchmod a-w "+record+"\n")
		if err := os.Chmod(hook, 0o755); err != nil {
			t.Fatal(err)
		}
		r.status("koryph", "rebase", "i")
		if err := errors.Join(os.Remove(hook), os.Chmod(record, 0o644)); err != nil {
			t.Fatal(err)
		}
		return in.id(t, "HEAD")
	}
	made := interrupted("docs/user/i-a.md")
	out, code = r.status("koryph", "rebase", "i")
	t.Run("a resolution koryph committed before it could record it is kept once as made", func(t *testing.T) {
		first, _, _ := strings.Cut(in.ok(t, "rev-list", "--reverse", "main..HEAD"), "\n")
		if subjects := in.ok(t, "log", "--format=%s", "main..HEAD"); code != 3 || in.id(t, "REBASE_HEAD") != ids[2] ||
			first != made || strings.Count(subjects, "docs(user): change i 1\n") != 1 {
			t.Errorf("status %d:\n%s\n%s", code, out, subjects)
		}
	})
	interrupted("docs/user/i-c.md")
	in.git("reset", "-q", "--soft", "HEAD^")
	in.ok(t, "commit", "-q", "-C", "REBASE_HEAD")
	t.Run("a matching commit made by hand while an attempt is recorded is refused naming the state", func(t *testing.T) {
		r.fails(t, `refused the rebase: HEAD is at `+in.id(t, "HEAD")[:12]+`, a commit made during the rebase outside `+
			`koryph\. Next: koryph rebase --abort i \(you\)`, refusal, "koryph", "rebase", "i")
	})
	r.status("koryph", "rebase", "--abort", "i")

	ids = r.conflicting(t, "h")
	r.status("CONFIRM="+ids[2][:12], "koryph", "rebase", "h")
	h := &repo{t, filepath.Join(filepath.Dir(r.dir), "worktrees", "h")}
	h.stage("docs/user/h-a.md", "two and three\n")
	h.stage("Makefile", "all:\n#\n")
	r.status("koryph", "rebase", "h")
	stopped, _ = os.ReadFile(r.gitPath(t, h.dir, "rebase-merge/koryph-stop"))
	tried := regexp.MustCompile(`(?m)^committing (\S+) `).FindStringSubmatch(string(stopped))
	if tried == nil {
		t.Fatalf("no attempt in the record:\n%s", stopped)
	}
	h.ok(t, "GIT_REFLOG_ACTION=koryph rebase "+tried[1], "commit", "-q", "-n", "-C", "REBASE_HEAD")
	t.Run("a refused commit attempt is voided and a commit under its id is refused", func(t *testing.T) {
		if !strings.HasSuffix(string(stopped), "\ncommitting none\n") {
			t.Errorf("record:\n%s", stopped)
		}
		r.fails(t, `refused the rebase: HEAD is at `+h.id(t, "HEAD")[:12]+`, a commit made during the rebase outside `+
			`koryph\. Next: koryph rebase --abort h \(you\)`, refusal, "koryph", "rebase", "h")
	})
	r.git("config", "core.hooksPath", hooks+"-elsewhere")
	without, _ := r.status("koryph", "rebase", "h")
	out, code = r.status("koryph", "rebase", "--abort", "h")
	r.git("config", "--unset", "core.hooksPath")
	t.Run("without the hooks it is refused but abort still works", func(t *testing.T) {
		if !strings.Contains(without, "the hooks are not enabled in this clone, so a resolution would not be checked") ||
			code != 0 {
			t.Errorf("without the hooks:\n%s\nabort, status %d:\n%s", without, code, out)
		}
	})
	t.Run("abort puts the branch back at its tip", func(t *testing.T) {
		if _, err := os.Stat(h.gitPath(t, h.dir, "rebase-merge")); out != "plan/h is back at "+ids[2][:12]+"\n" ||
			r.id(t, "plan/h") != ids[2] || err == nil {
			t.Errorf("plan/h at %s:\n%s", r.id(t, "plan/h"), out)
		}
	})

	ids = r.conflicting(t, "g")
	r.write(".git/hooks/pre-rebase", "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(filepath.Join(r.dir, ".git/hooks/pre-rebase"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Run("a rebase that fails without a conflict keeps the words of git and records nothing", func(t *testing.T) {
		r.fails(t, `refused the rebase: git rebase failed with exit status 1: error: The pre-rebase hook refused to rebase\.`+
			` Next: koryph rebase --abort g \(you\)`, refusal, "CONFIRM="+ids[2][:12], "koryph", "rebase", "g")
		g := filepath.Join(filepath.Dir(r.dir), "worktrees", "g")
		if _, err := os.Stat(r.gitPath(t, g, "rebase-merge/koryph-stop")); err == nil || r.id(t, "plan/g") != ids[2] {
			t.Errorf("a record exists, or plan/g moved to %s", r.id(t, "plan/g"))
		}
	})
	// The second commit adds g-b.md, which an untracked file in the worktree is in the way of.
	os.Remove(filepath.Join(r.dir, ".git/hooks/pre-rebase"))
	g := &repo{t, filepath.Join(filepath.Dir(r.dir), "worktrees", "g")}
	r.status("CONFIRM="+ids[2][:12], "koryph", "rebase", "g")
	g.stage("docs/user/g-a.md", "two and three\n")
	g.write("docs/user/g-b.md", "in the way\n")
	t.Run("a rebase that stops without a conflict path keeps the words of git and records nothing", func(t *testing.T) {
		r.fails(t, `refused the rebase: git rebase failed with exit status 1: .*untracked working tree files would be `+
			`overwritten.*Next: koryph rebase --abort g \(you\)`, refusal, "koryph", "rebase", "g")
		if _, err := os.Stat(r.gitPath(t, g.dir, "rebase-merge/koryph-stop")); err == nil {
			t.Errorf("a record exists")
		}
	})
}
