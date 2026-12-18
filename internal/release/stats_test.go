// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package release

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
)

// isolated keeps git from the host's configuration for t and its subtests, as TestSlotLock does.
func isolated(t *testing.T) {
	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "gitconfig"), nil, 0o644)
	for k, v := range map[string]string{
		"GIT_CONFIG_GLOBAL": filepath.Join(tmp, "gitconfig"), "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "test", "GIT_AUTHOR_EMAIL": "test@example.com",
		"GIT_COMMITTER_NAME": "test", "GIT_COMMITTER_EMAIL": "test@example.com",
		"HOME": filepath.Join(tmp, "home"), "XDG_CACHE_HOME": filepath.Join(tmp, "cache"),
	} {
		t.Setenv(k, v)
	}
	// Overrides inherited from the caller, such as commit.gpgsign, would reach every git this test runs.
	for _, k := range []string{"GIT_CONFIG_COUNT", "GIT_CONFIG_PARAMETERS"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
}

type repo struct {
	t   *testing.T
	dir string
}

// project is a repository on main with one commit, holding the lines the end-to-end suite's project holds:
// Makefile 1, trust/approvers 4, trust/authors 2.
func project(t *testing.T) *repo {
	r := &repo{t, t.TempDir()}
	r.git("init", "-q", "-b", "main")
	r.write("Makefile", "all:\n")
	r.write("docs/user/.gitkeep", "")
	r.write("plans/.gitkeep", "")
	r.write("trust/approvers", "# approvers\nssh-bot@example.com one\na@example.com,b@example.com two\n"+
		"test@example.com three\n")
	r.write("trust/authors", "# authors\ndev@example.com four\n")
	r.git("add", "-A")
	r.git("commit", "-q", "-m", "test: trust lists")
	return r
}

// history is a project whose commits are made in order with the messages given; an argument starting with v
// tags the commit before it.
func history(t *testing.T, messages ...string) *repo {
	r := project(t)
	for _, m := range messages {
		if strings.HasPrefix(m, "v") {
			r.git("tag", m)
		} else {
			r.git("commit", "-q", "--allow-empty", "-m", m)
		}
	}
	return r
}

func (r *repo) write(path, content string) {
	path = filepath.Join(r.dir, path)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// try runs git with args in r.
func (r *repo) try(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (r *repo) git(args ...string) {
	if out, err := r.try(args...); err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// ok runs git with args, which must succeed, and returns its output.
func (r *repo) ok(t *testing.T, args ...string) string {
	out, err := r.try(args...)
	if err != nil {
		t.Errorf("git %v: %v\n%s", args, err, out)
	}
	return out
}

func (r *repo) id(t *testing.T, rev string) string {
	return strings.TrimSpace(r.ok(t, "rev-parse", rev))
}

func (r *repo) stage(path, content string) {
	r.write(path, content)
	r.git("add", path)
}

// onMain commits path on the branch checked out, as test setup.
func (r *repo) onMain(path, content string) {
	r.stage(path, content)
	r.git("commit", "-q", "-m", "test: "+path)
}

// plan commits plans/slug.md, a status other than draft over a draft as koryph approve does.
func (r *repo) plan(slug, status string) {
	if status != "draft" {
		r.plan(slug, "draft")
	}
	r.onMain("plans/"+slug+".md", fmt.Sprintf(
		"---\nissue: none\nspec: none\nstatus: %s\nsize: 1000\nfiles:\n  - docs/user/*\nverify: []\n---\n\n# %s\n",
		status, slug))
}

// collected returns collectStats's figures of r as a new run of koryph release 1.2.3 reads them, with koryph's
// repository at address: the main branch's name and commit read afresh, as a process starts with them.
func (r *repo) collected(address string) stats {
	s, err := collectStats(git.Open(r.dir, "", report.Diagnostics{}), "1.2.3 abc1234", address, "1.2.3")
	if err != nil {
		r.t.Fatal(err)
	}
	return s
}

// releasesAt makes an empty git repository for koryph's releases and returns its address.
func releasesAt(t *testing.T) string {
	rel := &repo{t, t.TempDir()}
	rel.git("init", "-q")
	return rel.dir
}

// jsonIs checks that s encodes as want.
func jsonIs(t *testing.T, s stats, want string) {
	if b, _ := json.Marshal(s); string(b) != want {
		t.Errorf("JSON\n%s\nnot\n%s", b, want)
	}
}

func TestStats(t *testing.T) {
	isolated(t)
	address := releasesAt(t)
	// project's product lines: Makefile 1, trust/approvers 4, trust/authors 2.
	t.Run("the version is VERSION as committed on main, and the running koryph's", func(t *testing.T) {
		r := project(t)
		s := r.collected(address)
		if s.Version != (versionStats{Koryph: "1.2.3"}) {
			t.Errorf("with no VERSION: %+v", s.Version)
		}
		jsonIs(t, s, fmt.Sprintf(`{"version":{"project":"","koryph":"1.2.3"},`+
			`"lines":{"commit":"%s","product":7,"tests":0,"docs":0},`+
			`"plans":{"draft":0,"approved":0,"done":0,"other":0,"approved_plans":[],"other_plans":[]},`+
			`"release":{"last":{"tag":"","commits":1},`+
			`"origin":{"equal":false,"error":"the clone has no remote origin"},`+
			`"koryph":{"running":"1.2.3","newest":"","newer":false}},`+
			`"branches":{"plan":[]}}`,
			r.id(t, "HEAD")))
		r.write("VERSION", "0.9.0\n")
		if s := r.collected(address); s.Version != (versionStats{Koryph: "1.2.3"}) {
			t.Errorf("with VERSION uncommitted: %+v", s.Version)
		}
		r.onMain("VERSION", " 0.9.0\n")
		if s := r.collected(address); s.Version != (versionStats{Project: "0.9.0", Koryph: "1.2.3"}) {
			t.Errorf("with VERSION on main: %+v", s.Version)
		}
	})

	t.Run(
		"the lines are counted by the globs on main at the commit checked out, as doctor counts them",
		func(t *testing.T) {
			r := project(t)
			r.onMain("koryph.toml", "[refinement]\nuncounted = [\"trust/*\", \"koryph.toml\", \"gen/*\"]\n"+
				"tests = [\"*_test.go\"]\ndocs = [\"*.md\"]\n")
			r.onMain("src/a.go", strings.Repeat("code\n", 3))
			r.onMain("src/a_test.go", strings.Repeat("test\n", 4))
			r.onMain("docs/a.md", strings.Repeat("doc\n", 5))
			r.onMain("gen/x.go", strings.Repeat("gen\n", 6))
			r.onMain("plans/x.txt", strings.Repeat("plan\n", 7))
			r.write("src/untracked.go", strings.Repeat("new\n", 8))
			s := r.collected(address)
			// Makefile's line and a.go's three.
			want := lineStats{Commit: r.id(t, "main"), Product: 4, Tests: 4, Docs: 5}
			if s.Lines != want {
				t.Errorf("on main: %+v, not %+v", s.Lines, want)
			}
			r.plan("b", "approved")
			r.git("switch", "-q", "-c", "plan/b")
			r.onMain("docs/user/b.md", "b\n")
			s = r.collected(address)
			// docs/user/b.md.
			want = lineStats{Commit: r.id(t, "HEAD"), Product: 4, Tests: 4, Docs: 6}
			if s.Lines != want || want.Commit == r.id(t, "main") {
				t.Errorf("past main: %+v, not %+v", s.Lines, want)
			}
		},
	)

	t.Run("at a done commit the product total is the record's Total:, whatever the ceiling", func(t *testing.T) {
		r := project(t)
		globs := "[refinement]\nuncounted = [\"trust/*\", \"koryph.toml\"]\ntests = [\"*_test.go\"]\ndocs = [\"*.md\"]\n"
		r.onMain("koryph.toml", globs+"ceiling = 4\n")
		r.plan("g", "approved")
		r.git("switch", "-q", "-c", "plan/g")
		r.stage("docs/user/g.go", strings.Repeat("code\n", 3))
		r.stage("docs/user/g_test.go", strings.Repeat("test\n", 4))
		r.git("commit", "-q", "-m", "docs(user): change")
		r.git("switch", "-q", "main")
		// The merge's fast-forward and done commit; Makefile's line and g.go's three are its Total:.
		r.git("merge", "-q", "--ff-only", "plan/g")
		r.stage("plans/g.md", "---\nstatus: done\n---\n")
		r.git("commit", "-q", "-m", "docs(plans): mark g done", "-m", "Total: 4")
		done := r.id(t, "main")
		record := strings.TrimSpace(r.ok(t, "log", "-1", "--format=%(trailers:key=Total,valueonly)", done))
		if s := r.collected(address); strconv.Itoa(s.Lines.Product) != record || s.Lines.Ceiling != 4 {
			t.Errorf("at the done commit: %+v, record's Total: %s", s.Lines, record)
		}
		r.onMain("koryph.toml", globs+"ceiling = 1\n")
		r.git("switch", "-q", "--detach", done)
		s := r.collected(address)
		if strconv.Itoa(s.Lines.Product) != record || s.Lines.Commit != done || s.Lines.Ceiling != 1 ||
			s.Lines.Error != "" {
			t.Errorf("with the ceiling lowered below it: %+v, record's Total: %s", s.Lines, record)
		}
	})

	t.Run("the plans are counted by status as koryph status lists them", func(t *testing.T) {
		r := project(t)
		r.onMain("koryph.toml", "[refinement]\nceiling = 100\n")
		r.plan("a", "draft")
		r.plan("b", "done")
		r.plan("c", "approved")
		r.plan("d", "approved")
		r.plan("e", "wip")
		r.onMain("plans/README.md", "# Plans\n")
		r.git("branch", "plan/c")
		s := r.collected(address)
		// Makefile 1, trust/ 6, koryph.toml 2.
		jsonIs(t, s, fmt.Sprintf(`{"version":{"project":"","koryph":"1.2.3"},`+
			`"lines":{"commit":"%s","product":9,"tests":0,"docs":0,"ceiling":100},`+
			`"plans":{"draft":1,"approved":2,"done":1,"other":1,`+
			`"approved_plans":[{"slug":"c","branch":true},{"slug":"d","branch":false}],`+
			`"other_plans":[{"slug":"e","status":"wip"}]},`+
			// project's commit, koryph.toml, README and nine plan commits.
			`"release":{"last":{"tag":"","commits":12},`+
			`"origin":{"equal":false,"error":"the clone has no remote origin"},`+
			`"koryph":{"running":"1.2.3","newest":"","newer":false}},`+
			`"branches":{"plan":[{"slug":"c","state":"open","worktree":""}]}}`,
			r.id(t, "HEAD")))

		r.onMain("koryph.toml", "[refinement\n")
		s = r.collected(address)
		if s.Lines != (lineStats{Error: "koryph.toml on main does not parse. Next: koryph doctor"}) {
			t.Errorf("lines with koryph.toml unparsed: %+v", s.Lines)
		}
		if s.Version.Koryph != "1.2.3" || s.Plans.Done != 1 || s.Plans.Error != "" {
			t.Errorf("with koryph.toml unparsed: %+v", s)
		}
	})

	t.Run("a plan that does not parse gives the plans its reason and leaves the rest read", func(t *testing.T) {
		r := project(t)
		r.plan("a", "draft")
		r.onMain("plans/bad.md", "---\nstatus: [\n---\n")
		s := r.collected(address)
		if want := (planStats{Error: "plans/bad.md on main does not parse. Next: koryph doctor"}); !reflect.DeepEqual(
			s.Plans,
			want,
		) {
			t.Errorf("plans: %+v", s.Plans)
		}
		if s.Version.Koryph != "1.2.3" || s.Lines.Product != 7 || s.Lines.Error != "" {
			t.Errorf("the rest: %+v", s)
		}
	})

	t.Run("a front matter that never closes is the reason of the plans and of its branch", func(t *testing.T) {
		r := project(t)
		r.plan("a", "draft")
		r.onMain("plans/open.md", "---\nstatus: approved\n\n# open\n")
		r.git("branch", "plan/a")
		r.git("branch", "plan/open")
		jsonIs(t, r.collected(address), fmt.Sprintf(`{"version":{"project":"","koryph":"1.2.3"},`+
			`"lines":{"commit":"%s","product":7,"tests":0,"docs":0},`+
			`"plans":{"draft":0,"approved":0,"done":0,"other":0,"approved_plans":null,"other_plans":null,`+
			`"error":"plans/open.md on main opens its front matter and never closes it. Next: koryph doctor"},`+
			`"release":{"last":{"tag":"","commits":3},`+
			`"origin":{"equal":false,"error":"the clone has no remote origin"},`+
			`"koryph":{"running":"1.2.3","newest":"","newer":false}},`+
			`"branches":{"plan":[{"slug":"a","state":"open","worktree":""},{"slug":"open","state":"unknown",`+
			`"worktree":"","error":"plans/open.md on main opens its front matter and never closes it. Next: koryph doctor"}]}}`,
			r.id(t, "HEAD")))
		for _, text := range []string{"---", "---\n"} {
			r.onMain("plans/open.md", text)
			if s := r.collected(address); !strings.HasPrefix(s.Plans.Error, "plans/open.md on main opens its front matter") {
				t.Errorf("%q: %+v", text, s.Plans)
			}
		}
		r.onMain("plans/open.md", "---\nstatus: draft\n---")
		if s := r.collected(address); s.Plans.Error != "" || s.Plans.Draft != 2 {
			t.Errorf("closed on the file's last line: %+v", s.Plans)
		}
		r.onMain("plans/empty.md", "---\n---\n")
		if s := r.collected(address); s.Plans.Error != "" ||
			!reflect.DeepEqual(s.Plans.OtherPlans, []otherPlanStats{{"empty", ""}}) {
			t.Errorf("an empty front matter: %+v", s.Plans)
		}
	})
}

// offMain commits main's tree with parent as its parent, on no branch, and returns its id.
func (r *repo) offMain(t *testing.T, parent string) string {
	return strings.TrimSpace(r.ok(t, "commit-tree", "main^{tree}", "-p", parent, "-m", "test: off main"))
}

// encoded is v as JSON.
func encoded(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestStatsRelease(t *testing.T) {
	isolated(t)
	address := releasesAt(t)
	t.Run(
		"the last release is the newest stable tag merged into main, and the commits since it count",
		func(t *testing.T) {
			r := history(t, "feat: a", "v0.1.0", "feat: b", "v0.2.0", "fix: c", "fix: d", "v0.3.0-rc.1", "fix: e")
			r.git("tag", "v0.4.0", r.offMain(t, "main~1"))
			r.git("switch", "-q", "-c", "plan/x", r.offMain(t, "main"))
			r.git("tag", "v0.5.0")
			if r.id(t, "HEAD") == r.id(t, "main") {
				t.Fatal("HEAD is main")
			}
			s := r.collected(address)
			if s.Release.Last != (lastReleaseStats{Tag: "v0.2.0", Commits: 3}) {
				t.Errorf("last release: %+v", s.Release.Last)
			}
			if s.Version.Project != "v0.2.0" {
				t.Errorf("with no VERSION: %+v", s.Version)
			}
			r.git("switch", "-q", "main")
			r.onMain("VERSION", "0.9.0\n")
			if s := r.collected(address); s.Version.Project != "0.9.0" || s.Release.Last.Tag != "v0.2.0" {
				t.Errorf("with VERSION on main: %+v", s)
			}
		},
	)

	t.Run("with no stable release tag merged into main, every commit on main counts", func(t *testing.T) {
		unmerged := history(t, "feat: a")
		unmerged.git("tag", "v0.1.0", unmerged.offMain(t, "main"))
		for name, r := range map[string]*repo{
			"no tag":                      history(t, "feat: a"),
			"only a pre-release":          history(t, "feat: a", "v0.1.0-rc.1", "feat: b"),
			"a release on another branch": unmerged,
		} {
			s := r.collected(address)
			n, _ := strconv.Atoi(strings.TrimSpace(r.ok(t, "rev-list", "--count", "main")))
			if s.Release.Last != (lastReleaseStats{Commits: n}) {
				t.Errorf("%s: %+v, not %d commits", name, s.Release.Last, n)
			}
		}
	})

	t.Run("a last release that cannot be read leaves the version unknown", func(t *testing.T) {
		r := history(t, "feat: a")
		first := r.id(t, "main~1")
		object := filepath.Join(r.dir, ".git", "objects", first[:2], first[2:])
		if err := os.Remove(object); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(object); !os.IsNotExist(err) {
			t.Fatalf("%s is still there: %v", object, err)
		}
		words, err := r.try("rev-list", "--count", "main")
		if err == nil {
			t.Fatalf("git rev-list --count main walked main: %s", words)
		}
		r.ok(t, "ls-tree", "main")
		// git's own words, its lines on one line.
		why := "git rev-list failed with exit status 128: " +
			strings.Join(strings.Split(strings.TrimSpace(words), "\n"), "; ") + ". Next: koryph doctor"
		jsonIs(t, r.collected(address), fmt.Sprintf(`{"version":{"project":"","koryph":"","error":"%s"},`+
			`"lines":{"commit":"%s","product":7,"tests":0,"docs":0},`+
			`"plans":{"draft":0,"approved":0,"done":0,"other":0,"approved_plans":[],"other_plans":[]},`+
			`"release":{"last":{"tag":"","commits":0,"error":"%s"},`+
			`"origin":{"equal":false,"error":"the clone has no remote origin"},`+
			`"koryph":{"running":"1.2.3","newest":"","newer":false}},`+
			`"branches":{"plan":[]}}`,
			why, r.id(t, "HEAD"), why))
	})

	t.Run("main is compared with the clone's copy of origin's, which is never fetched", func(t *testing.T) {
		r := project(t)
		r.git("remote", "add", "origin", filepath.Join(t.TempDir(), "absent"))
		at := r.id(t, "main")
		r.git("update-ref", "refs/remotes/origin/main", at)
		if got := encoded(r.collected(address).Release.Origin); got != `{"equal":true}` {
			t.Errorf("at origin's: %s", got)
		}
		r.onMain("a.md", "a\n")
		if got := encoded(r.collected(address).Release.Origin); got != `{"equal":false}` {
			t.Errorf("past origin's: %s", got)
		}
		if got := r.id(t, "refs/remotes/origin/main"); got != at {
			t.Errorf("origin/main moved from %s to %s", at, got)
		}
	})

	t.Run("no origin, or no copy of origin's main, is said", func(t *testing.T) {
		r := project(t)
		if got := r.collected(address).Release.Origin; got != (originStats{Error: "the clone has no remote origin"}) {
			t.Errorf("no origin: %+v", got)
		}
		r.git("remote", "add", "origin", filepath.Join(t.TempDir(), "absent"))
		want := originStats{Error: "the clone holds no copy of origin/main; git fetch origin makes one"}
		if got := r.collected(address).Release.Origin; got != want {
			t.Errorf("no copy of origin's main: %+v", got)
		}
	})
}

func TestStatsBranches(t *testing.T) {
	isolated(t)
	r := project(t)
	r.plan("o", "approved")
	r.plan("n", "draft")
	r.plan("d", "done")
	r.plan("m", "done")
	worktree := func(branch string) string {
		path := filepath.Join(t.TempDir(), branch)
		r.git("branch", branch)
		r.git("worktree", "add", "-q", path, branch)
		return path
	}
	o, m := worktree("plan/o"), worktree("plan/m")
	worktree("feature")
	r.git("branch", "plan/n")
	r.git("branch", "plan/ghost")
	// Not on main, so d's state follows its plan's status, not git's merged test.
	r.git("branch", "plan/d", r.offMain(t, "main"))
	real := func(path string) string {
		if path == "" {
			return ""
		}
		p, err := filepath.EvalSymlinks(path)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	s := r.collected("")
	for i := range s.Branches.Plan {
		s.Branches.Plan[i].Worktree = real(s.Branches.Plan[i].Worktree)
	}
	want := branchStats{Plan: []planBranchStats{
		{"d", "merged", "", ""}, {"ghost", "no_plan", "", ""}, {"m", "merged", real(m), ""}, {"n", "open", "", ""},
		{"o", "open", real(o), ""},
	}}
	if !reflect.DeepEqual(s.Branches, want) {
		t.Errorf("branches:\n%+v\nnot\n%+v", s.Branches, want)
	}
}

func TestStatsText(t *testing.T) {
	isolated(t)
	address := releasesAt(t)
	rel := &repo{t, address}
	rel.git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "--allow-empty", "-m", "r")
	rel.git("tag", "v1.9.0")
	rel.git("tag", "v2.0.0-rc.1")
	t.Run("each group's figures, one aligned line each", func(t *testing.T) {
		r := history(t, "feat: a", "v0.1.0", "fix: b")
		r.onMain("koryph.toml", "[refinement]\nceiling = 100\n")
		r.plan("a", "draft")
		r.plan("b", "done")
		r.plan("c", "approved")
		r.plan("d", "approved")
		r.plan("e", "wip")
		r.git("branch", "plan/c")
		r.git("branch", "plan/ghost")
		r.git("branch", "plan/b")
		r.git("worktree", "add", "-q", filepath.Join(t.TempDir(), "b"), "plan/b")
		r.git("remote", "add", "origin", filepath.Join(t.TempDir(), "absent"))
		r.git("update-ref", "refs/remotes/origin/main", "main")
		s := r.collected(address)
		want := fmt.Sprintf(`version   project v0.1.0, koryph 1.2.3

lines     at %s
product   9, refinement.ceiling: 100
tests     0
docs      0

plans     1 draft, 2 approved, 1 done, 1 other
approved  c, branch plan/c
approved  d, no branch
other     e, status 'wip'

release   v0.1.0, 11 commits on the main branch since
origin    the main branch equals origin's, as last fetched
koryph    newest 1.9.0, newer than the running 1.2.3

branches  3 plan branches
merged    plan/b, not deleted, in %s
open      plan/c
no plan   plan/ghost
`, r.id(t, "HEAD"), s.Branches.Plan[0].Worktree)
		if got := s.text(); got != want {
			t.Errorf("text:\n%s\nnot\n%s", got, want)
		}
	})

	t.Run("a figure that cannot be read is its reason, and every branch is still listed", func(t *testing.T) {
		r := project(t)
		r.onMain("plans/open.md", "---\nstatus: approved\n\n# open\n")
		r.git("branch", "plan/ghost")
		r.git("branch", "plan/open")
		why := "plans/open.md on main opens its front matter and never closes it. Next: koryph doctor"
		want := fmt.Sprintf(`version   project none, koryph 1.2.3

lines     at %s
product   7
tests     0
docs      0

plans     %s

release   none merged into the main branch, 2 commits on it
origin    the clone has no remote origin
koryph    newest 1.9.0, newer than the running 1.2.3

branches  2 plan branches
no plan   plan/ghost
unknown   plan/open, %s
`, r.id(t, "HEAD"), why, why)
		if got := r.collected(address).text(); got != want {
			t.Errorf("text:\n%s\nnot\n%s", got, want)
		}
	})

	for _, c := range []struct {
		name, want string
		set        func(*stats)
	}{
		{"over the ceiling the product line warns", "product   9, warning: over refinement.ceiling: 8",
			func(s *stats) { s.Lines.Ceiling = 8 }},
		{"a version unknown", "version   project none, koryph unknown",
			func(s *stats) { s.Version = versionStats{} }},
		{"the main branch past origin's", "origin    the main branch differs from origin's, as last fetched",
			func(s *stats) { s.Release.Origin = originStats{} }},
		{"a development build has no release to compare",
			"koryph    newest 1.9.0; the running koryph is a development build, with no release to compare",
			func(s *stats) { s.Release.Koryph = koryphReleaseStats{Newest: "1.9.0"} }},
		{"a repository with no release", "koryph    newest none, not newer than the running 1.2.3",
			func(s *stats) { s.Release.Koryph = koryphReleaseStats{Running: "1.2.3"} }},
		{"koryph's repository unreachable", "koryph    koryph's repository /x cannot be reached",
			func(s *stats) {
				s.Release.Koryph = koryphReleaseStats{Error: "koryph's repository /x cannot be reached"}
			}},
		{"no plan branch", "branches  no plan branch",
			func(s *stats) { s.Branches = branchStats{Plan: []planBranchStats{}} }},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := stats{Lines: lineStats{Product: 9}, Version: versionStats{Koryph: "1.2.3"},
				Release: releaseStats{Origin: originStats{Equal: true}, Koryph: koryphReleaseStats{Running: "1.2.3"}}}
			c.set(&s)
			if got := s.text(); !slices.Contains(strings.Split(got, "\n"), c.want) {
				t.Errorf("text:\n%s\nholds no line %q", got, c.want)
			}
		})
	}
}
