// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const notEnabled = "koryph: the hooks are not enabled in this clone. Next: koryph setup (owner)\n"

// clone is a fresh clone of a test project: no hooks enabled, never entered.
func clone(t *testing.T) *repo {
	src := newRepo(t)
	r := &repo{t, filepath.Join(t.TempDir(), "clone")}
	src.git("clone", "-q", src.dir, r.dir)
	r.git("config", "user.name", "test")
	r.git("config", "user.email", "test@example.com")
	return r
}

// state is every file under the clone's paths with its mode, modification time and content's hash.
func (r *repo) state(paths ...string) string {
	var b strings.Builder
	for _, p := range paths {
		_ = filepath.WalkDir(filepath.Join(r.dir, p), func(path string, d fs.DirEntry, err error) error {
			if err == nil {
				info, _ := d.Info()
				content, _ := os.ReadFile(path)
				fmt.Fprintf(&b, "%s %v %v %x\n", path, info.Mode(), info.ModTime(), sha256.Sum256(content))
			}
			return err
		})
	}
	return b.String()
}

func (r *repo) read(path string) string {
	b, _ := os.ReadFile(filepath.Join(r.dir, path))
	return string(b)
}

func TestSetup(t *testing.T) {
	c := clone(t)
	t.Run("the first entry writes .koryph/ with the shared rules, a role and a doc", func(t *testing.T) {
		if out := c.ok(t, "koryph", "enter"); out != notEnabled {
			t.Errorf("enter:\n%s", out)
		}
		for _, f := range []string{"AGENTS.md", "roles/implementer.md", "docs/workflow.md", "VERSION"} {
			if c.read(".koryph/"+f) == "" {
				t.Errorf(".koryph/%s is missing or empty", f)
			}
		}
	})
	t.Run("git status is clean after it", func(t *testing.T) {
		if out := c.ok(t, "status", "--porcelain", "--untracked-files=all"); out != "" {
			t.Errorf("git status:\n%s", out)
		}
	})
	samples, _ := os.ReadDir(filepath.Join(c.dir, ".git/hooks"))
	t.Run("setup installs the hooks and a commit then meets the guards", func(t *testing.T) {
		if out := c.ok(t, "koryph", "setup"); !strings.HasPrefix(out, "hooks installed: ") {
			t.Errorf("setup:\n%s", out)
		}
		for _, h := range strings.Fields("pre-commit commit-msg pre-push pre-applypatch applypatch-msg") {
			info, err := os.Stat(filepath.Join(c.dir, ".git/hooks", h))
			if err != nil || info.Mode()&0o100 == 0 || c.read(".git/hooks/"+h) != "#!/bin/sh\nexec koryph hook "+h+" \"$@\"\n" {
				t.Errorf("%s is not an executable hook call", h)
			}
		}
		if all, _ := os.ReadDir(filepath.Join(c.dir, ".git/hooks")); len(all) != len(samples)+5 {
			t.Errorf("%d files in .git/hooks, %d of them samples", len(all), len(samples))
		}
		c.stage("docs/user/a.md", "a\n")
		c.fails(t, "Conventional Commits", refusal, "commit", "-q", "-m", "added a file")
		c.ok(t, "commit", "-q", "-m", "docs(user): add a")
	})
	t.Run("the dev shell is silent when the hooks are enabled", func(t *testing.T) {
		if out := c.ok(t, "koryph", "enter"); out != "" {
			t.Errorf("enter:\n%s", out)
		}
	})
	c.git("config", "core.hooksPath", ".koryph/hooks")
	t.Run("and prints one line when they are not", func(t *testing.T) {
		if out := c.ok(t, "koryph", "enter"); out != notEnabled {
			t.Errorf("enter:\n%s", out)
		}
	})
	c.git("config", "--unset", "core.hooksPath")
	t.Run("a second run of setup or enter changes nothing", func(t *testing.T) {
		before := c.state(".koryph", ".git/hooks", ".git/info", ".git/config")
		if out := c.ok(t, "koryph", "setup"); !strings.HasPrefix(out, "hooks already installed: ") {
			t.Errorf("setup:\n%s", out)
		}
		c.ok(t, "koryph", "enter")
		if after := c.state(".koryph", ".git/hooks", ".git/info", ".git/config"); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})
	t.Run("a hook that is not executable is not installed", func(t *testing.T) {
		_ = os.Chmod(filepath.Join(c.dir, ".git/hooks/pre-push"), 0o644)
		if out := c.ok(t, "koryph", "enter"); out != notEnabled {
			t.Errorf("enter:\n%s", out)
		}
		if out := c.ok(t, "koryph", "setup") + c.ok(t, "koryph", "enter"); !strings.HasPrefix(out, "hooks installed: ") || strings.Count(out, "\n") != 1 {
			t.Errorf("setup, then enter:\n%s", out)
		}
	})
	c.plan("w", "approved", true)
	c.git("worktree", "add", "-q", "-b", "plan/w", filepath.Join(c.dir, "../w"))
	w := &repo{t, filepath.Join(c.dir, "../w")}
	w.stage("docs/user/w.md", "w\n")
	t.Run("also from a second worktree that was never entered", func(t *testing.T) {
		w.fails(t, "Conventional Commits", refusal, "commit", "-q", "-m", "added w")
		w.ok(t, "commit", "-q", "-m", "docs(user): add w")
	})
	t.Run("a .koryph/ written by another version is rewritten and a stale file in it is gone", func(t *testing.T) {
		stamp := c.read(".koryph/VERSION")
		if stamp != "1.2.3 abc1234\n" {
			t.Errorf("stamp %q is not the version and the source hash", stamp)
		}
		c.write(".koryph/VERSION", "0.3.0 0123abc\n")
		c.write(".koryph/stale.md", "x")
		c.ok(t, "koryph", "enter")
		if c.read(".koryph/VERSION") != stamp || c.read(".koryph/stale.md") != "" || c.read(".koryph/roles/implementer.md") == "" {
			t.Errorf(".koryph/:\n%s", c.state(".koryph"))
		}
	})
	c.plan("k", "approved", true, ".koryph/*")
	c.git("switch", "-q", "-c", "plan/k")
	c.git("add", "-f", ".koryph/AGENTS.md")
	t.Run("a path under .koryph/ cannot be committed", func(t *testing.T) {
		c.refused(t, `\.koryph/AGENTS\.md is under \.koryph/.*git restore --staged \.koryph/AGENTS\.md`, refusal)
	})
	c.git("commit", "-q", "--no-verify", "-m", "chore: commit a generated file")
	c.git("rm", "-q", "--cached", ".koryph/AGENTS.md")
	t.Run("and a committed one can be deleted", func(t *testing.T) { c.commit(t) })

	c = clone(t)
	c.write(".git/hooks/pre-push", "#!/bin/sh\n")
	t.Run("setup refuses over a foreign hook, changing nothing", func(t *testing.T) {
		before := c.state(".git/hooks")
		c.fails(t, "pre-push exists and is not koryph's", refusal, "koryph", "setup")
		if after := c.state(".git/hooks"); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})
	c = clone(t)
	c.git("config", "core.hooksPath", ".koryph/hooks")
	t.Run("setup refuses while core.hooksPath points elsewhere", func(t *testing.T) {
		before := c.state(".git/hooks")
		c.fails(t, `core.hooksPath is set to \.koryph/hooks \(file:.git/config\).*git config --unset core.hooksPath`, refusal, "koryph", "setup")
		if after := c.state(".git/hooks"); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})
	t.Run("enter does nothing outside a repository", func(t *testing.T) {
		out := &repo{t, t.TempDir()}
		s, err := out.try("GIT_CEILING_DIRECTORIES="+filepath.Dir(out.dir), "koryph", "enter")
		if entries, _ := os.ReadDir(out.dir); s != "" || err != nil || len(entries) != 0 {
			t.Errorf("enter: %v\n%s\n%s", err, s, out.state("."))
		}
	})
}

func TestVersion(t *testing.T) {
	goLine := "go       " + runtime.Version() + "\nsystem   " + runtime.GOOS + "/" + runtime.GOARCH + "\n"
	for _, c := range []struct{ name, flags, want string }{
		{"a build with every flag names each fact",
			"-X main.version=1.2.3 -X main.orcaMin=none -X main.commit=c0ffee -X main.date=2026-12-03T17:50:50Z -X main.source=abc1234 -X main.nixpkgs=e713fda",
			"koryph 1.2.3\ncommit   c0ffee\ndate     2026-12-03T17:50:50Z\nsource   abc1234\n" + goLine + "nixpkgs  e713fda\nminimum Orca none\n"},
		{"a build without a commit says it is a development build", "-X main.version=1.2.3 -X main.source=abc1234",
			"koryph 1.2.3\ncommit   development build\nsource   abc1234\n" + goLine + "minimum Orca \n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "koryph")
			if out, err := exec.Command("go", "build", "-ldflags", c.flags, "-o", bin, "../../cmd/koryph").CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			cmd := exec.Command(bin, "version")
			cmd.Env = append(os.Environ(), "KORYPH_NO_UPDATE_CHECK=1")
			if out, err := cmd.CombinedOutput(); err != nil || string(out) != c.want {
				t.Errorf("version: %v\n%s", err, out)
			}
		})
	}
}
