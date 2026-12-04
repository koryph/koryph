// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A fake token, split so the repository's own secret scan does not find it in this file.
const leak = "token = \"ghp_" + "Zq8mR2xT7vK4pL9wN3bY6cH1dF5gJ0sA2eU7\"\n"

// message writes a commit message to a file outside the repository and returns its path.
func message(t *testing.T, text string) string {
	path := filepath.Join(t.TempDir(), "msg")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCommitMsg(t *testing.T) {
	r := newRepo(t)
	r.stage("docs/user/a.md", "x\n")
	t.Run("commit-msg refuses a non-conventional subject", func(t *testing.T) {
		r.fails(t, "Conventional Commits", refusal, "commit", "-q", "-m", "added a file")
	})
	t.Run("commit-msg accepts docs(user): ...", func(t *testing.T) { r.ok(t, "commit", "-q", "-m", "docs(user): add a") })
	msg := message(
		t,
		"# a comment only\n# ------------------------ >8 ------------------------\ndocs(user): a line of the diff\n",
	)
	t.Run("commit-msg takes no subject from below the git commit -v cut line", func(t *testing.T) {
		r.fails(t, "Conventional Commits", refusal, "hook", "run", "commit-msg", "--", msg)
	})
}

func TestTrailers(t *testing.T) {
	r := newRepo(t)
	r.plan("x", "approved", true)
	r.startBranch("x")
	t.Run("a Plan trailer that disagrees with the branch is refused, in any spelling", func(t *testing.T) {
		r.fails(
			t,
			"come from the branch",
			refusal,
			"commit",
			"-q",
			"-F",
			message(t, "docs(user): add x\n\nPlan: plans/x.md\nplan:\tplans/earlier.md\n"),
		)
	})
	t.Run("a missing Plan trailer is added, and no Issue trailer when the plan has none", func(t *testing.T) {
		r.ok(t, "commit", "-q", "-F", message(t, "docs(user): add x\n\nbody\n\nReviewed-by: Alice\n"))
		if out := r.ok(t, "log", "-1", "--format=%(trailers:only)"); out != "Reviewed-by: Alice\nPlan: plans/x.md\n\n" {
			t.Errorf("trailers:\n%s", out)
		}
	})
	t.Run("a matching Plan trailer is accepted and kept as the only one", func(t *testing.T) {
		r.ok(t, "commit", "-q", "--allow-empty", "-F", message(t, "docs(user): add x2\n\nPlan: plans/x.md\n"))
		if out := r.ok(t, "log", "-1", "--format=%B"); strings.Count(out, "Plan: ") != 1 {
			t.Errorf("message:\n%s", out)
		}
	})
	t.Run("git commit -v: the Plan trailer lands above the cut line, where git sees it", func(t *testing.T) {
		r.ok(
			t,
			"GIT_EDITOR=true",
			"commit",
			"-q",
			"--allow-empty",
			"-v",
			"-e",
			"-F",
			message(t, "docs(user): add x5\n\nbody\n"),
		)
		if out := r.ok(t, "log", "-1", "--format=%(trailers:only)"); out != "Plan: plans/x.md\n\n" {
			t.Errorf("trailers:\n%s", out)
		}
	})
	r = newRepo(t)
	r.stage("plans/i.md", "---\nissue: x-1\nstatus: draft\n---\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(plans): add i")
	r.git("switch", "-q", "-c", "plan/i")
	t.Run("an Issue trailer is added when the plan names an issue", func(t *testing.T) {
		r.ok(t, "commit", "-q", "--allow-empty", "-m", "docs(user): i")
		if out := r.ok(t, "log", "-1", "--format=%(trailers:only)"); out != "Plan: plans/i.md\nIssue: x-1\n\n" {
			t.Errorf("trailers:\n%s", out)
		}
	})
}

func TestSecrets(t *testing.T) {
	r := newRepo(t)
	r.stage("docs/user/s.md", leak)
	t.Run("the commit-time scan refuses a staged secret", func(t *testing.T) { r.refused(t, "leaks found", refusal) })
}

func TestPrePush(t *testing.T) {
	r := newRepo(t)
	remotes := t.TempDir()
	for _, name := range []string{"origin", "other"} {
		r.git("init", "-q", "--bare", filepath.Join(remotes, name))
		r.git("remote", "add", name, filepath.Join(remotes, name))
	}
	r.git("push", "-q", "--no-verify", "origin", "main")
	r.git("switch", "-q", "-c", "leak")
	r.stage("docs/user/leak.md", leak)
	r.git("commit", "-q", "--no-verify", "-m", "docs(user): leak")
	r.git("push", "-q", "--no-verify", "origin", "leak")
	t.Run("pre-push scans a new ref's whole history, even if another remote has it", func(t *testing.T) {
		r.fails(t, "leaks found", refusal, "push", "-q", "other", "leak")
	})
	r.git("switch", "-q", "main")
	r.git("branch", "-q", "-D", "leak")
	r.git("switch", "-q", "-c", "side")
	r.stage("docs/user/s.md", "s\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(user): s")
	r.git("switch", "-q", "main")
	r.git("merge", "-q", "--no-ff", "--no-verify", "-m", "chore: merge side", "side")
	t.Run("pre-push refuses merge commits on a raw push", func(t *testing.T) {
		r.fails(
			t,
			`merge commits, and main stays linear\. Next: make the branch linear \(git rebase main\) before merging it`,
			refusal,
			"push",
			"-q",
			"origin",
			"main",
		)
	})
	r.git("reset", "-q", "--hard", "HEAD~1")
	r.git("commit", "-q", "--allow-empty", "--no-verify", "-m", "chore: diverge")
	r.git("push", "-q", "--no-verify", "origin", "main")
	r.git("reset", "-q", "--hard", "HEAD~1")
	r.git("commit", "-q", "--allow-empty", "--no-verify", "-m", "chore: other")
	t.Run("pre-push refuses a non-fast-forward", func(t *testing.T) {
		r.fails(t, "not a fast-forward", refusal, "push", "-q", "origin", "+main")
	})
	t.Run("pre-push refuses deleting main on the remote", func(t *testing.T) {
		r.fails(t, "deleting main", refusal, "push", "-q", "origin", ":main")
	})
}

func TestCommitConfig(t *testing.T) {
	r := newRepo(t)
	r.stage("docs/user/d.md", "d\n")
	long := "docs(user): " + strings.Repeat("x", 60)
	t.Run("without koryph.toml, a subject over 72 characters is refused", func(t *testing.T) {
		r.fails(t, "keep it to 72", refusal, "commit", "-q", "-m", long+"x")
	})
	t.Run("and one of 72 is accepted", func(t *testing.T) { r.ok(t, "commit", "-q", "-m", long) })

	r.stage("koryph.toml", "[commit]\ntypes = [\"docs\", \"build\"]\nscopes = [\"user\"]\nsubject_max = 40\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: koryph.toml")
	r.stage("docs/user/e.md", "e\n")
	t.Run("commit.types on main is enforced", func(t *testing.T) {
		r.fails(t, "types: docs, build", refusal, "commit", "-q", "-m", "feat(user): add e")
	})
	t.Run("commit.scopes on main is enforced", func(t *testing.T) {
		r.fails(t, "not in commit.scopes: user", refusal, "commit", "-q", "-m", "docs(other): add e")
	})
	t.Run("commit.subject_max on main is enforced", func(t *testing.T) {
		r.fails(t, "keep it to 40", refusal, "commit", "-q", "-m", "docs(user): add e with a subject over forty")
	})

	r.stage("koryph.toml", "[commit]\ntypes = [\"feat|fix\"]\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: koryph.toml")
	r.stage("docs/user/v.md", "v\n")
	t.Run("a commit.types item that is not one word is refused", func(t *testing.T) {
		r.fails(t, "lowercase words", refusal, "commit", "-q", "-m", "fix: add v")
	})
	r.stage("koryph.toml", "[commit]\nsubject_max = -1\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: koryph.toml")
	r.stage("docs/user/n.md", "n\n")
	t.Run("a negative commit.subject_max is refused, naming the key", func(t *testing.T) {
		r.fails(t, "commit.subject_max on main must be a number", refusal, "commit", "-q", "-m", "fix: add v")
	})
}

func TestApplyPatch(t *testing.T) {
	r := newRepo(t)
	r.plan("a", "approved", true)
	r.startBranch("a")
	r.git("commit", "-q", "--no-verify", "--author=x <nobody@example.com>", "-m", "docs(user): add a")
	patches := t.TempDir()
	r.git("format-patch", "-q", "-1", "-o", patches)
	r.git("reset", "-q", "--hard", "HEAD~")
	patch, _ := filepath.Glob(filepath.Join(patches, "*.patch"))
	t.Run("git am refuses a patch by an author in neither list", func(t *testing.T) {
		r.fails(t, "nobody@example.com is not in", refusal, append([]string{"am", "-q"}, patch...)...)
	})
	r.git("am", "--abort")
	r.stage("docs/user/a.md", "b\n")
	r.git("commit", "-q", "--no-verify", "--author=x <o'x@example.com>", "-m", "docs(user): add a")
	r.git("format-patch", "-q", "-1", "-o", patches)
	r.git("reset", "-q", "--hard", "HEAD~")
	t.Run("git am refuses an author address it cannot read", func(t *testing.T) {
		r.fails(t, "not in the form", refusal, append([]string{"am", "-q"}, patch...)...)
	})
}
