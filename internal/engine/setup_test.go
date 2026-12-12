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
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/koryph/koryph/assets"
)

const notEnabled = "koryph: the hooks are not enabled in this clone. Next: koryph setup (owner)\n"

// warning is a stop of koryph enter, which exits 0.
var warning = regexp.MustCompile(`(?m)^koryph enter: warning: [^:]+\. Next: .+ \((owner|you)\)$`)

// clone is a fresh clone of a test project whose origin's default branch is branch: no hooks
// enabled, never entered. A push may update the branch origin has checked out.
func clone(t *testing.T, branch string) *repo {
	src := newRepo(t)
	src.git("branch", "-M", branch)
	src.git("config", "receive.denyCurrentBranch", "updateInstead")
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
	c := clone(t, "main")
	t.Run("the first entry writes .koryph/ with the shared rules, a role and a doc", func(t *testing.T) {
		if out := c.ok(t, "koryph", "enter"); out != notEnabled {
			t.Errorf("enter:\n%s", out)
		}
		for _, f := range []string{"AGENTS.md", "roles/implementer.md", "docs/workflow.md", "koryph.mk", "VERSION"} {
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
	t.Run(
		"setup installs the hooks, git status is clean directly after it, and a commit then meets the guards",
		func(t *testing.T) {
			if out := c.ok(t, "koryph", "setup"); !strings.HasPrefix(out, "hooks installed: ") {
				t.Errorf("setup:\n%s", out)
			}
			if out := c.ok(t, "status", "--porcelain", "--untracked-files=all"); out != "" {
				t.Errorf("git status:\n%s", out)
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
		},
	)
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
	t.Run("a second run of setup or enter changes nothing, also with the name already stored", func(t *testing.T) {
		c.ok(t, "koryph", "setup", "main")
		before := c.state(".koryph", ".git/hooks", ".git/info", ".git/config")
		if out := c.ok(t, "koryph", "setup", "main"); !strings.HasPrefix(out, "hooks already installed: ") {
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
		if out := c.ok(
			t,
			"koryph",
			"setup",
		) + c.ok(
			t,
			"koryph",
			"enter",
		); !strings.HasPrefix(out, "hooks installed: ") ||
			strings.Count(out, "\n") != 1 {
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
		if c.read(".koryph/VERSION") != stamp || c.read(".koryph/stale.md") != "" ||
			c.read(".koryph/roles/implementer.md") == "" {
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
	c.write(".koryph/roles/implementer.md", "changed\n")
	t.Run(
		"enter refuses to replace a .koryph/ that holds tracked files when a file in it differs, changing nothing",
		func(t *testing.T) {
			before := c.state(".koryph")
			out := c.ok(t, "koryph", "enter")
			if !warning.MatchString(out) || !strings.Contains(out, "files tracked") || c.state(".koryph") != before {
				t.Errorf("enter:\n%s\n%s", out, c.state(".koryph"))
			}
		},
	)
	c.write(".koryph/VERSION", "0.3.0 0123abc\n")
	t.Run("enter refuses to replace a .koryph/ that holds tracked files, changing nothing", func(t *testing.T) {
		before := c.state(".koryph")
		if out := c.ok(
			t,
			"koryph",
			"enter",
		); !warning.MatchString(out) || !strings.Contains(out, "files tracked") ||
			c.state(".koryph") != before {
			t.Errorf("enter:\n%s\n%s", out, c.state(".koryph"))
		}
	})
	c.git("rm", "-q", "--cached", ".koryph/AGENTS.md")
	t.Run("and a committed one can be deleted", func(t *testing.T) { c.commit(t) })

	c = clone(t, "main")
	c.write(".git/hooks/pre-push", "#!/bin/sh\n")
	t.Run("setup refuses over a foreign hook, changing nothing", func(t *testing.T) {
		before := c.state(".git/hooks")
		c.fails(t, "pre-push exists and is not koryph's", refusal, "koryph", "setup")
		if after := c.state(".git/hooks"); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})
	c = clone(t, "main")
	c.git("config", "core.hooksPath", ".koryph/hooks")
	t.Run("setup refuses while core.hooksPath points elsewhere", func(t *testing.T) {
		before := c.state(".git/hooks")
		c.fails(
			t,
			`core.hooksPath is set to \.koryph/hooks \(file:.git/config\).*git config --unset core.hooksPath`,
			refusal,
			"koryph",
			"setup",
		)
		if after := c.state(".git/hooks"); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})
	c = clone(t, "main")
	c.onMain("koryph.toml", "[\n")
	t.Run("enter warns of a failure and exits 0", func(t *testing.T) {
		if out := c.ok(
			t,
			"koryph",
			"enter",
		); out != "koryph enter: warning: koryph.toml on main does not parse. Next: koryph doctor\n" {
			t.Errorf("enter:\n%s", out)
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

func TestMakeInclude(t *testing.T) {
	b, _ := fs.ReadFile(assets.FS, "koryph.mk")
	lines, rule, targets := strings.Split(string(b), "\n"), regexp.MustCompile(`(?m)^([a-z-]+)::? ## `), []string{}
	for _, m := range rule.FindAllStringSubmatch(string(b), -1) {
		targets = append(targets, m[1])
	}
	t.Run(
		"every recipe of the include is one call to a command koryph lists, "+
			"and every listed command a person runs has a target",
		func(t *testing.T) {
			unlisted := map[string]bool{}
			for _, u := range Usage {
				unlisted[strings.Fields(u)[0]] = !slices.Contains([]string{"enter", "role", "brief", "job"}, strings.Fields(u)[0])
			}
			for i, l := range lines {
				if m := rule.FindStringSubmatch(l); m != nil {
					f := append(strings.Fields(lines[i+1]), "", "")
					if _, ok := unlisted[f[1]]; !strings.HasPrefix(lines[i+1], "\tkoryph ") || !ok ||
						strings.HasPrefix(lines[i+2], "\t") ||
						strings.ContainsAny(lines[i+1], ";&|<>`") ||
						strings.Contains(lines[i+1], "$$") {
						t.Errorf("%s's recipe is not one call to a command koryph lists:\n%s", m[1], strings.Join(lines[i+1:i+3], "\n"))
					}
					delete(unlisted, f[1])
				} else if strings.HasPrefix(l, "\t") && !rule.MatchString(lines[i-1]) {
					t.Errorf("line %d is a recipe line of no target: %s", i+1, l)
				}
			}
			for u, run := range unlisted {
				if run {
					t.Errorf("koryph %s has no target", u)
				}
			}
			// The list may go on past a line's closing backslash.
			joined := strings.Split(strings.ReplaceAll(string(b), "\\\n ", ""), "\n")
			if !slices.Contains(joined, ".PHONY: "+strings.Join(targets, " ")) {
				t.Errorf(".PHONY does not list exactly %v", targets)
			}
		},
	)
	c := clone(t, "main")
	c.ok(t, "koryph", "enter")
	t.Run("a project whose Makefile does not include the file has none of the targets", func(t *testing.T) {
		for _, target := range targets {
			c.fails(t, "No rule to make target '"+target+"'", nil, "make", "-n", target)
		}
	})
	c.write(
		"Makefile",
		"include .koryph/koryph.mk\nbuild:\n\t@echo built\nlint::\n\t@echo project lint\nfmt::\n\t@echo project fmt\n",
	)
	t.Run("the include does not become the default goal", func(t *testing.T) {
		if out := c.ok(t, "make", "-s"); out != "built\n" {
			t.Errorf("make:\n%s", out)
		}
	})
	t.Run("a target runs the command with its variables", func(t *testing.T) {
		status, _ := c.try("koryph", "status")
		review, _ := c.try("koryph", "review", "nosuch")
		if out := c.ok(t, "make", "-s", "plan-status"); out != status {
			t.Errorf("make plan-status:\n%s\nkoryph status:\n%s", out, status)
		}
		stats := c.ok(t, "koryph", "stats")
		if out := c.ok(t, "make", "-s", "stats"); out != stats {
			t.Errorf("make stats:\n%s\nkoryph stats:\n%s", out, stats)
		}
		made := regexp.MustCompile(
			`^` + regexp.QuoteMeta(review) + `make: \*\*\* \[\.koryph/koryph\.mk:\d+: review\] Error \d+\n$`,
		)
		if out, err := c.try(
			"make",
			"-s",
			"review",
			"P=nosuch",
		); err == nil || !strings.Contains(review, "plan/nosuch") ||
			!made.MatchString(out) {
			t.Errorf("make review P=nosuch:\n%s\nkoryph review nosuch:\n%s", out, review)
		}
		if out, _ := c.try("make", "-s", "review", "FILE=note"); !strings.Contains(out, "'' is not a plan name") {
			t.Errorf("make review FILE=note:\n%s", out)
		}
	})
	t.Run("a project's own lint:: step runs beside the engine's", func(t *testing.T) {
		lint := c.ok(t, "koryph", "lint")
		if out := c.ok(t, "make", "-s", "lint"); out != lint+"project lint\n" {
			t.Errorf("make lint:\n%s\nkoryph lint:\n%s", out, lint)
		}
	})
	t.Run("a project's own fmt:: step runs beside the engine's", func(t *testing.T) {
		c.write("u.md", "*  item\n")
		if out := c.ok(t, "make", "-s", "fmt"); out != "project fmt\n" || c.read("u.md") != "- item\n" {
			t.Errorf("make fmt:\n%s\nu.md:\n%s", out, c.read("u.md"))
		}
	})
}

func TestVersion(t *testing.T) {
	goLine := "go       " + runtime.Version() + "\nsystem   " + runtime.GOOS + "/" + runtime.GOARCH + "\n"
	for _, c := range []struct{ name, flags, want string }{
		{"a build with every flag names each fact",
			"-X main.version=1.2.3 -X main.commit=c0ffee -X main.date=2026-12-03T17:50:50Z " +
				"-X main.source=abc1234 -X main.nixpkgs=e713fda",
			"koryph 1.2.3\ncommit   c0ffee\ndate     2026-12-03T17:50:50Z\nsource   abc1234\n" + goLine + "nixpkgs  e713fda\n"},
		{"a build without a commit says it is a development build", "-X main.version=1.2.3 -X main.source=abc1234",
			"koryph 1.2.3\ncommit   development build\nsource   abc1234\n" + goLine},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "koryph")
			if out, err := exec.Command("go", "build", "-ldflags", c.flags, "-o", bin, "../../cmd/koryph").
				CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			if out, err := exec.Command(bin, "version").CombinedOutput(); err != nil || string(out) != c.want {
				t.Errorf("version: %v\n%s", err, out)
			}
		})
	}
}

func TestMainBranch(t *testing.T) {
	c := clone(t, "trunk")
	c.git("koryph", "setup")
	doctorSays := func(t *testing.T, r *repo, line string) {
		if out, _ := r.try("koryph", "doctor"); !strings.Contains(out, "\nok    main: "+line+"\n") {
			t.Errorf("doctor:\n%s", out)
		}
	}
	t.Run("doctor shows the name origin/HEAD gives", func(t *testing.T) { doctorSays(t, c, "trunk (origin/HEAD)") })
	t.Run("a clone with neither setting nor origin/HEAD uses main", func(t *testing.T) {
		doctorSays(t, newRepo(t), "main (the default)")
	})
	c.write("note.md", "fine\nFix cycles: 0\n")
	t.Run(
		"in a project whose origin's default branch is trunk, approve, a guarded commit, merge and push work on trunk",
		func(t *testing.T) {
			c.approved(t, "p", plain)
			c.startBranch("p")
			c.commit(t)
			t.Run("a refusal names trunk, not main", func(t *testing.T) {
				out, err := c.try(approveAs("key", "q")...)
				if err == nil || !strings.Contains(out, "not trunk. Next: git switch trunk (owner)") ||
					strings.Contains(out, "main") {
					t.Errorf("approve: %v\n%s", err, out)
				}
			})
			c.git("switch", "-q", "trunk")
			c.ok(t, merging("p", "CONFIRM="+c.id(t, "plan/p")[:12])...)
			c.ok(t, "CONFIRM="+c.id(t, "trunk")[:12], "koryph", "push")
			if c.ok(t, "log", "-1", "--format=%s", "origin/trunk") != "docs(plans): mark p done\n" ||
				c.id(t, "origin/trunk") != c.id(t, "trunk") {
				t.Errorf("origin/trunk is not the done commit:\n%s", c.ok(t, "log", "--oneline", "-3", "trunk", "origin/trunk"))
			}
			if refs := c.ok(t, "for-each-ref") + c.ok(t, "ls-remote", "origin"); strings.Contains(refs, "/main\n") {
				t.Errorf("a branch main exists:\n%s", refs)
			}
		},
	)
	c.onMain("koryph.toml", "[workflow]\ndirect_on_main = [\"docs/*\"]\n")
	c.git("switch", "-q", "-c", "main")
	c.onMain("koryph.toml", "[workflow]\ndirect_on_main = [\"*\"]\n")
	c.git("switch", "-q", "trunk")
	c.stage("Makefile", "all:\n# direct\n")
	t.Run("a direct commit of code on trunk is refused, naming trunk, by trunk's settings", func(t *testing.T) {
		c.refused(
			t,
			`Makefile cannot be committed directly on trunk\n.*refused the commit: on trunk only docs/\* change directly`,
			refusal,
		)
	})
	c.git("reset", "-q", "--hard")
	c.git("branch", "other")
	t.Run("koryph setup other makes other the main branch over origin/HEAD", func(t *testing.T) {
		c.ok(t, "koryph", "setup", "other")
		c.ok(t, "koryph", "setup")
		doctorSays(t, c, "other (koryph.main in the clone's git config)")
	})
	t.Run("koryph setup with a name that is no branch here is refused", func(t *testing.T) {
		c.fails(t, "there is no branch 'nosuch' here", refusal, "koryph", "setup", "nosuch")
		c.fails(t, "at most one argument", refusal, "koryph", "setup", "other", "trunk")
		doctorSays(t, c, "other (koryph.main in the clone's git config)")
	})
}
