// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
)

// collected enters r and returns collectStats's figures as a new run of koryph release 1.2.3 reads them:
// the main branch's name and commit unread, as a process starts with them.
func (r *repo) collected(t *testing.T) stats {
	name, from, id, stamp, release := git.MainName, git.MainFrom, git.MainID, Stamp, Release
	t.Cleanup(func() { git.MainName, git.MainFrom, git.MainID, Stamp, Release = name, from, id, stamp, release })
	t.Chdir(r.dir)
	git.MainName, git.MainFrom, git.MainID, Stamp, Release = "", "", "", "1.2.3 abc1234", "1.2.3"
	return collectStats()
}

// releasesAt makes koryph's repository an empty git repository for the rest of t and returns it.
func releasesAt(t *testing.T) *repo {
	repository := Repository
	t.Cleanup(func() { Repository = repository })
	rel := &repo{t, t.TempDir()}
	rel.git("init", "-q")
	Repository = rel.dir
	return rel
}

// jsonIs checks that s encodes as want.
func jsonIs(t *testing.T, s stats, want string) {
	if b, _ := json.Marshal(s); string(b) != want {
		t.Errorf("JSON\n%s\nnot\n%s", b, want)
	}
}

// doctorTotal is the product total in koryph doctor's size line.
func (r *repo) doctorTotal(t *testing.T) int {
	out, _ := r.try("koryph", "doctor")
	m := regexp.MustCompile(`(?m)size: HEAD holds ([0-9]+) product lines`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no size line:\n%s", out)
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func TestStats(t *testing.T) {
	releasesAt(t)
	// newRepo's product lines: Makefile 1, trust/approvers 4, trust/authors 2.
	t.Run("the version is VERSION as committed on main, and the running koryph's", func(t *testing.T) {
		r := newRepo(t)
		s := r.collected(t)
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
		if s := r.collected(t); s.Version != (versionStats{Koryph: "1.2.3"}) {
			t.Errorf("with VERSION uncommitted: %+v", s.Version)
		}
		r.onMain("VERSION", " 0.9.0\n")
		if s := r.collected(t); s.Version != (versionStats{Project: "0.9.0", Koryph: "1.2.3"}) {
			t.Errorf("with VERSION on main: %+v", s.Version)
		}
	})

	t.Run(
		"the lines are counted by the globs on main at the commit checked out, as doctor counts them",
		func(t *testing.T) {
			r := newRepo(t)
			r.onMain("koryph.toml", "[refinement]\nuncounted = [\"trust/*\", \"koryph.toml\", \"gen/*\"]\n"+
				"tests = [\"*_test.go\"]\ndocs = [\"*.md\"]\n")
			r.onMain("src/a.go", strings.Repeat("code\n", 3))
			r.onMain("src/a_test.go", strings.Repeat("test\n", 4))
			r.onMain("docs/a.md", strings.Repeat("doc\n", 5))
			r.onMain("gen/x.go", strings.Repeat("gen\n", 6))
			r.onMain("plans/x.txt", strings.Repeat("plan\n", 7))
			r.write("src/untracked.go", strings.Repeat("new\n", 8))
			s := r.collected(t)
			// Makefile's line and a.go's three.
			want := lineStats{Commit: r.id(t, "main"), Product: 4, Tests: 4, Docs: 5}
			if s.Lines != want {
				t.Errorf("on main: %+v, not %+v", s.Lines, want)
			}
			if n := r.doctorTotal(t); s.Lines.Product != n {
				t.Errorf("product %d, doctor %d", s.Lines.Product, n)
			}
			r.approved(t, "b", plain)
			r.startBranch("b")
			r.commit(t)
			s = r.collected(t)
			// startBranch's docs/user/b.md.
			want = lineStats{Commit: r.id(t, "HEAD"), Product: 4, Tests: 4, Docs: 6}
			if s.Lines != want || want.Commit == r.id(t, "main") {
				t.Errorf("past main: %+v, not %+v", s.Lines, want)
			}
			if n := r.doctorTotal(t); s.Lines.Product != n {
				t.Errorf("product %d, doctor %d", s.Lines.Product, n)
			}
		},
	)

	t.Run("at a done commit the product total is the record's Total:, whatever the ceiling", func(t *testing.T) {
		r := newRepo(t)
		globs := "[refinement]\nuncounted = [\"trust/*\", \"koryph.toml\"]\ntests = [\"*_test.go\"]\ndocs = [\"*.md\"]\n"
		r.onMain("koryph.toml", globs+"ceiling = 4\n")
		r.approved(t, "g", plain)
		r.git("switch", "-q", "-c", "plan/g")
		r.stage("docs/user/g.go", strings.Repeat("code\n", 3))
		r.stage("docs/user/g_test.go", strings.Repeat("test\n", 4))
		r.commit(t)
		r.git("switch", "-q", "main")
		r.write("note.md", "fine\nFix cycles: 0\n")
		r.ok(t, merging("g", "CONFIRM="+r.id(t, "plan/g"))...)
		done := r.id(t, "main")
		record := strings.TrimSpace(r.ok(t, "log", "-1", "--format=%(trailers:key=Total,valueonly)", done))
		if s := r.collected(t); strconv.Itoa(s.Lines.Product) != record || s.Lines.Ceiling != 4 {
			t.Errorf("at the done commit: %+v, record's Total: %s", s.Lines, record)
		}
		r.onMain("koryph.toml", globs+"ceiling = 1\n")
		r.git("switch", "-q", "--detach", done)
		s := r.collected(t)
		if strconv.Itoa(s.Lines.Product) != record || s.Lines.Commit != done || s.Lines.Ceiling != 1 ||
			s.Lines.Error != "" {
			t.Errorf("with the ceiling lowered below it: %+v, record's Total: %s", s.Lines, record)
		}
	})

	t.Run("the plans are counted by status as koryph status lists them", func(t *testing.T) {
		r := newRepo(t)
		r.onMain("koryph.toml", "[refinement]\nceiling = 100\n")
		r.plan("a", "draft", false)
		r.plan("b", "done", false)
		r.plan("c", "approved", true)
		r.plan("d", "approved", true)
		r.plan("e", "wip", false)
		r.onMain("plans/README.md", "# Plans\n")
		r.git("branch", "plan/c")
		s := r.collected(t)
		listed := map[string]int{}
		for _, line := range strings.Split(strings.TrimSpace(r.ok(t, "koryph", "status")), "\n") {
			status := strings.Fields(line)[0]
			if !slices.Contains([]string{"draft", "approved", "done"}, status) {
				status = "other"
			}
			listed[status]++
		}
		counted := map[string]int{"draft": s.Plans.Draft, "approved": s.Plans.Approved, "done": s.Plans.Done,
			"other": s.Plans.Other}
		if !maps.Equal(counted, listed) || len(listed) != 4 {
			t.Errorf("counted %v, koryph status lists %v", counted, listed)
		}
		// Makefile 1, trust/ 6, koryph.toml 2.
		jsonIs(t, s, fmt.Sprintf(`{"version":{"project":"","koryph":"1.2.3"},`+
			`"lines":{"commit":"%s","product":9,"tests":0,"docs":0,"ceiling":100},`+
			`"plans":{"draft":1,"approved":2,"done":1,"other":1,`+
			`"approved_plans":[{"slug":"c","branch":true},{"slug":"d","branch":false}],`+
			`"other_plans":[{"slug":"e","status":"wip"}]},`+
			// newRepo's commit, koryph.toml, README and nine plan commits.
			`"release":{"last":{"tag":"","commits":12},`+
			`"origin":{"equal":false,"error":"the clone has no remote origin"},`+
			`"koryph":{"running":"1.2.3","newest":"","newer":false}},`+
			`"branches":{"plan":[{"slug":"c","state":"open","worktree":""}]}}`,
			r.id(t, "HEAD")))

		r.onMain("koryph.toml", "[refinement\n")
		s = r.collected(t)
		if s.Lines != (lineStats{Error: "koryph.toml on main does not parse. Next: koryph doctor"}) {
			t.Errorf("lines with koryph.toml unparsed: %+v", s.Lines)
		}
		if s.Version.Koryph != "1.2.3" || s.Plans.Done != 1 || s.Plans.Error != "" {
			t.Errorf("with koryph.toml unparsed: %+v", s)
		}
	})

	t.Run("a plan that does not parse gives the plans its reason and leaves the rest read", func(t *testing.T) {
		r := newRepo(t)
		r.plan("a", "draft", false)
		r.onMain("plans/bad.md", "---\nstatus: [\n---\n")
		s := r.collected(t)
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
		r := newRepo(t)
		r.plan("a", "draft", false)
		r.onMain("plans/open.md", "---\nstatus: approved\n\n# open\n")
		r.git("branch", "plan/a")
		r.git("branch", "plan/open")
		jsonIs(t, r.collected(t), fmt.Sprintf(`{"version":{"project":"","koryph":"1.2.3"},`+
			`"lines":{"commit":"%s","product":7,"tests":0,"docs":0},`+
			`"plans":{"draft":0,"approved":0,"done":0,"other":0,"approved_plans":null,"other_plans":null,`+
			`"error":"plans/open.md on main opens its front matter and never closes it. Next: koryph doctor"},`+
			`"release":{"last":{"tag":"","commits":3},`+
			`"origin":{"equal":false,"error":"the clone has no remote origin"},`+
			`"koryph":{"running":"1.2.3","newest":"","newer":false}},`+
			`"branches":{"plan":[{"slug":"a","state":"open","worktree":""},{"slug":"open","state":"unknown",`+
			`"worktree":"","error":"plans/open.md on main opens its front matter and never closes it. Next: koryph doctor"}]}}`,
			r.id(t, "HEAD")))
		shows(t, r.ok(t, "koryph", "status"), `^ {11}plans/open\.md$`, `^draft +plans/a\.md$`)
		for _, text := range []string{"---", "---\n"} {
			r.onMain("plans/open.md", text)
			if s := r.collected(t); !strings.HasPrefix(s.Plans.Error, "plans/open.md on main opens its front matter") {
				t.Errorf("%q: %+v", text, s.Plans)
			}
		}
		r.onMain("plans/open.md", "---\nstatus: draft\n---")
		if s := r.collected(t); s.Plans.Error != "" || s.Plans.Draft != 2 {
			t.Errorf("closed on the file's last line: %+v", s.Plans)
		}
		shows(t, r.ok(t, "koryph", "status"), `^draft +plans/open\.md$`)
		r.onMain("plans/empty.md", "---\n---\n")
		if s := r.collected(
			t,
		); s.Plans.Error != "" ||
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
	releasesAt(t)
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
			s := r.collected(t)
			if s.Release.Last != (lastReleaseStats{Tag: "v0.2.0", Commits: 3}) {
				t.Errorf("last release: %+v", s.Release.Last)
			}
			if s.Version.Project != "v0.2.0" {
				t.Errorf("with no VERSION: %+v", s.Version)
			}
			r.git("switch", "-q", "main")
			r.onMain("VERSION", "0.9.0\n")
			if s := r.collected(t); s.Version.Project != "0.9.0" || s.Release.Last.Tag != "v0.2.0" {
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
			s := r.collected(t)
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
		if out, err := r.try("rev-list", "--count", "main"); err == nil {
			t.Fatalf("git rev-list --count main walked main: %s", out)
		}
		r.ok(t, "ls-tree", "main")
		why := "git rev-list failed with exit status 128. Next: koryph doctor"
		jsonIs(t, r.collected(t), fmt.Sprintf(`{"version":{"project":"","koryph":"","error":"%s"},`+
			`"lines":{"commit":"%s","product":7,"tests":0,"docs":0},`+
			`"plans":{"draft":0,"approved":0,"done":0,"other":0,"approved_plans":[],"other_plans":[]},`+
			`"release":{"last":{"tag":"","commits":0,"error":"%s"},`+
			`"origin":{"equal":false,"error":"the clone has no remote origin"},`+
			`"koryph":{"running":"1.2.3","newest":"","newer":false}},`+
			`"branches":{"plan":[]}}`,
			why, r.id(t, "HEAD"), why))
	})

	t.Run("main is compared with the clone's copy of origin's, which is never fetched", func(t *testing.T) {
		r := newRepo(t)
		r.git("remote", "add", "origin", filepath.Join(t.TempDir(), "absent"))
		at := r.id(t, "main")
		r.git("update-ref", "refs/remotes/origin/main", at)
		if got := encoded(r.collected(t).Release.Origin); got != `{"equal":true}` {
			t.Errorf("at origin's: %s", got)
		}
		r.onMain("a.md", "a\n")
		if got := encoded(r.collected(t).Release.Origin); got != `{"equal":false}` {
			t.Errorf("past origin's: %s", got)
		}
		if got := r.id(t, "refs/remotes/origin/main"); got != at {
			t.Errorf("origin/main moved from %s to %s", at, got)
		}
	})

	t.Run("no origin, or no copy of origin's main, is said", func(t *testing.T) {
		r := newRepo(t)
		if got := r.collected(t).Release.Origin; got != (originStats{Error: "the clone has no remote origin"}) {
			t.Errorf("no origin: %+v", got)
		}
		r.git("remote", "add", "origin", filepath.Join(t.TempDir(), "absent"))
		want := originStats{Error: "the clone holds no copy of origin/main; git fetch origin makes one"}
		if got := r.collected(t).Release.Origin; got != want {
			t.Errorf("no copy of origin's main: %+v", got)
		}
	})
}

func TestStatsBranches(t *testing.T) {
	r := newRepo(t)
	r.plan("o", "approved", false)
	r.plan("n", "draft", false)
	r.plan("d", "done", false)
	r.plan("m", "done", false)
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
	s := r.collected(t)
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
	rel := releasesAt(t)
	rel.git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "--allow-empty", "-m", "r")
	rel.git("tag", "v1.9.0")
	rel.git("tag", "v2.0.0-rc.1")
	t.Run("each group's figures, one aligned line each", func(t *testing.T) {
		r := history(t, "feat: a", "v0.1.0", "fix: b")
		r.onMain("koryph.toml", "[refinement]\nceiling = 100\n")
		r.plan("a", "draft", false)
		r.plan("b", "done", false)
		r.plan("c", "approved", false)
		r.plan("d", "approved", false)
		r.plan("e", "wip", false)
		r.git("branch", "plan/c")
		r.git("branch", "plan/ghost")
		r.git("branch", "plan/b")
		r.git("worktree", "add", "-q", filepath.Join(t.TempDir(), "b"), "plan/b")
		r.git("remote", "add", "origin", filepath.Join(t.TempDir(), "absent"))
		r.git("update-ref", "refs/remotes/origin/main", "main")
		s := r.collected(t)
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
		r := newRepo(t)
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
		if got := r.collected(t).text(); got != want {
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

// stdoutOf runs koryph at bin with args in dir and returns its standard output, standard error and exit status.
func stdoutOf(t *testing.T, dir, bin string, args ...string) (string, string, int) {
	cmd := exec.Command(bin, args...)
	var stderr strings.Builder
	cmd.Dir, cmd.Stderr = dir, &stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return string(out), stderr.String(), cmd.ProcessState.ExitCode()
}

// koryph's repository is a local path this test creates part way, and koryph runs as release 1.2.3.
func TestStatsCommand(t *testing.T) {
	tmp := t.TempDir()
	rel, bin := filepath.Join(tmp, "releases"), filepath.Join(tmp, "koryph")
	if out, err := exec.Command("go", "build", "-ldflags",
		"-X main.version=1.2.3 -X main.commit=c0ffee -X 'main.repository="+rel+"'", "-o", bin, "../../cmd/koryph").
		CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	r := clone(t, "main")
	r.plan("o", "approved", false)
	r.git("branch", "plan/o")
	wt := &repo{t, filepath.Join(t.TempDir(), "o")}
	r.git("worktree", "add", "-q", wt.dir, "plan/o")
	r.stage("staged.md", "staged\n")
	r.write("untracked.md", "untracked\n")
	koryph := func(args ...string) (string, string, int) { return stdoutOf(t, r.dir, bin, args...) }
	line := func(text, label string) string {
		for l := range strings.Lines(text) {
			if strings.HasPrefix(l, fmt.Sprintf("%-10s", label)) {
				return strings.TrimSuffix(l, "\n")
			}
		}
		return ""
	}

	t.Run("outside a clone, or with no main branch, it is refused and prints no figure", func(t *testing.T) {
		trunk := &repo{t, t.TempDir()}
		trunk.git("init", "-q", "-b", "trunk")
		trunk.git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "--allow-empty", "-m", "r")
		for dir, why := range map[string]string{t.TempDir(): "this is not a git clone",
			trunk.dir: "the clone has no branch main"} {
			out, errs, status := stdoutOf(t, dir, bin, "stats")
			if out != "" || status != report.Refused || !refusal.MatchString(errs) || !strings.Contains(errs, why) {
				t.Errorf("in %s: exit %d\n%s%s", dir, status, out, errs)
			}
		}
	})

	t.Run("a word starting with - that is no flag is a usage error", func(t *testing.T) {
		for _, words := range [][]string{{"-x"}, {"--jsn"}, {"--json=maybe"}, {"-json"}, {"--json=true"},
			{"-json=false"}, {"--"}, {"-"}, {"-h", "-x"}, {"-x", "-h"}} {
			if out, errs, status := koryph(append([]string{"stats"}, words...)...); out != "" || status != 2 {
				t.Errorf("%v: exit %d\n%s%s", words, status, out, errs)
			}
		}
		// Help is given before any project state is read, so outside a clone too.
		for _, dir := range []string{r.dir, t.TempDir()} {
			if out, _, status := stdoutOf(t, dir, bin, "stats", "-h"); status != 0 || out != statsHelp {
				t.Errorf("-h in %s: exit %d\n%s", dir, status, out)
			}
		}
		text, _, _ := koryph("stats")
		if out, _, status := koryph("stats", "operand", "-x"); status != 0 || out != text {
			t.Errorf("past an operand: exit %d\n%s", status, out)
		}
	})

	t.Run("with koryph's repository unreachable that line says so and the rest are given", func(t *testing.T) {
		text, _, status := koryph("stats")
		why := "koryph's repository " + rel + " cannot be reached"
		if status != 0 || line(text, "koryph") != "koryph    "+why || strings.Count(text, "\n\n") != 4 {
			t.Errorf("exit %d\n%s", status, text)
		}
		out, _, status := koryph("stats", "--json")
		if want := `"koryph":{"running":"","newest":"","newer":false,"error":"` + why + `"}}`; status != 0 ||
			!strings.Contains(out, want) {
			t.Errorf("JSON: exit %d\n%s", status, out)
		}
		if _, errs, status := koryph("outdated"); status != report.Refused || !strings.Contains(errs, why) {
			t.Errorf("outdated: exit %d\n%s", status, errs)
		}
	})

	(&repo{t, tmp}).git("init", "-q", rel)
	tags := &repo{t, rel}
	tags.git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "--allow-empty", "-m", "r")
	tags.git("tag", "v2.0.0-rc.1")
	for _, c := range []struct {
		name, tag, newest string
		newer             bool
	}{
		{"the running release is the newest, as koryph outdated says", "v1.2.3", "1.2.3", false},
		{"a newer release is newer, as koryph outdated says", "v1.9.0", "1.9.0", true},
		{"a release tagged between two runs is the newest in the second", "v2.0.0", "2.0.0", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			tags.git("tag", c.tag)
			yes, not := map[bool]string{true: "yes", false: "no"}[c.newer], map[bool]string{true: "", false: "not "}[c.newer]
			if out, _, _ := koryph("outdated"); out != "running  1.2.3\nnewest   "+c.newest+"\nnewer    "+yes+"\n" {
				t.Errorf("outdated:\n%s", out)
			}
			text, _, _ := koryph("stats")
			if want := "koryph    newest " + c.newest + ", " + not + "newer than the running 1.2.3"; line(
				text,
				"koryph",
			) != want {
				t.Errorf("text:\n%s", text)
			}
			out, _, _ := koryph("stats", "--json")
			var s stats
			if json.Unmarshal([]byte(out), &s) != nil ||
				s.Release.Koryph != (koryphReleaseStats{Running: "1.2.3", Newest: c.newest, Newer: c.newer}) {
				t.Errorf("JSON: %s", out)
			}
		})
	}

	t.Run("the text is a group per figure, its labels aligned", func(t *testing.T) {
		text, _, status := koryph("stats")
		groups := strings.Split(strings.TrimSuffix(text, "\n"), "\n\n")
		var first []string
		for _, g := range groups {
			first = append(first, strings.Fields(g)[0])
			for l := range strings.Lines(g) {
				if len(l) < 11 || l[9] != ' ' || l[10] == ' ' {
					t.Errorf("not aligned: %q", l)
				}
			}
		}
		if status != 0 || !slices.Equal(first, []string{"version", "lines", "plans", "release", "branches"}) {
			t.Errorf("exit %d, groups %v\n%s", status, first, text)
		}
	})

	t.Run("the JSON object holds every figure the text shows", func(t *testing.T) {
		text, _, _ := koryph("stats")
		out, errs, status := koryph("stats", "--json")
		d := json.NewDecoder(strings.NewReader(out))
		d.DisallowUnknownFields()
		var s stats
		// Only the encoder's newline follows the object.
		if err := d.Decode(&s); err != nil || out[d.InputOffset():] != "\n" || status != 0 || errs != "" {
			t.Fatalf("not one JSON object: %v, exit %d\n%s%s", err, status, out, errs)
		}
		if s.text() != text {
			t.Errorf("the JSON's text:\n%s\nkoryph stats:\n%s", s.text(), text)
		}
	})

	t.Run("nothing in the clone or its worktree changes", func(t *testing.T) {
		before := r.state(".") + wt.state(".")
		for _, args := range [][]string{{"stats"}, {"stats", "--json"}} {
			koryph(args...)
			if after := r.state(".") + wt.state("."); after != before {
				t.Errorf("koryph %v changed the clone", args)
			}
		}
	})

	t.Run("over the ceiling, and with a plan that does not parse, it gives every figure and exits 0", func(t *testing.T) {
		r.onMain("koryph.toml", "[refinement]\nceiling = 1\n")
		r.onMain("plans/bad.md", "---\nstatus: [\n---\n")
		why := "plans/bad.md on main does not parse. Next: koryph doctor"
		text, _, status := koryph("stats")
		if status != 0 || !strings.Contains(text, ", warning: over refinement.ceiling: 1\n") ||
			line(text, "plans") != "plans     "+why || strings.Count(text, "\n\n") != 4 {
			t.Errorf("exit %d\n%s", status, text)
		}
		out, _, status := koryph("stats", "--json")
		if status != 0 || !strings.Contains(out, `"ceiling":1}`) ||
			!strings.Contains(out, `"approved_plans":null,"other_plans":null,"error":"`+why+`"}`) {
			t.Errorf("JSON: exit %d\n%s", status, out)
		}
	})
}
