// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/koryph/koryph/internal/report"
)

// statsJSON mirrors the public JSON format of koryph stats --json: every object and field, with its JSON name and
// omitempty as the output has them.
type statsJSON struct {
	Version  versionJSON  `json:"version"`
	Lines    linesJSON    `json:"lines"`
	Plans    plansJSON    `json:"plans"`
	Release  releaseJSON  `json:"release"`
	Branches branchesJSON `json:"branches"`
}

type versionJSON struct {
	Project string `json:"project"`
	Koryph  string `json:"koryph"`
	Error   string `json:"error,omitempty"`
}

type linesJSON struct {
	Commit  string `json:"commit"`
	Product int    `json:"product"`
	Tests   int    `json:"tests"`
	Docs    int    `json:"docs"`
	Ceiling int    `json:"ceiling,omitempty"`
	Error   string `json:"error,omitempty"`
}

type plansJSON struct {
	Draft         int `json:"draft"`
	Approved      int `json:"approved"`
	Done          int `json:"done"`
	Other         int `json:"other"`
	ApprovedPlans []struct {
		Slug   string `json:"slug"`
		Branch bool   `json:"branch"`
	} `json:"approved_plans"`
	OtherPlans []struct {
		Slug   string `json:"slug"`
		Status string `json:"status"`
	} `json:"other_plans"`
	Error string `json:"error,omitempty"`
}

type releaseJSON struct {
	Last struct {
		Tag     string `json:"tag"`
		Commits int    `json:"commits"`
		Error   string `json:"error,omitempty"`
	} `json:"last"`
	Origin struct {
		Equal bool   `json:"equal"`
		Error string `json:"error,omitempty"`
	} `json:"origin"`
	Koryph koryphJSON `json:"koryph"`
}

type koryphJSON struct {
	Running string `json:"running"`
	Newest  string `json:"newest"`
	Newer   bool   `json:"newer"`
	Error   string `json:"error,omitempty"`
}

type branchesJSON struct {
	Plan []struct {
		Slug     string `json:"slug"`
		State    string `json:"state"`
		Worktree string `json:"worktree"`
		Error    string `json:"error,omitempty"`
	} `json:"plan"`
	Error string `json:"error,omitempty"`
}

// statsText writes s in the public text format of koryph stats: aligned lines in a group for each figure; a figure
// that cannot be read is its reason, and its zero fields print no further line.
func statsText(s statsJSON) string {
	var b strings.Builder
	line := func(label, value string) { fmt.Fprintf(&b, "%-10s%s\n", label, value) }
	v, l, p, r, k, g := s.Version, s.Lines, s.Plans, s.Release, s.Release.Koryph, s.Branches
	line("version", cmp.Or(v.Error, "project "+cmp.Or(v.Project, "none")+", koryph "+cmp.Or(v.Koryph, "unknown")))

	b.WriteString("\n")
	line("lines", cmp.Or(l.Error, "at "+l.Commit))
	if l.Error == "" {
		product := strconv.Itoa(l.Product)
		if l.Ceiling > 0 {
			warning := map[bool]string{true: "warning: over "}[l.Product > l.Ceiling]
			product += ", " + warning + "refinement.ceiling: " + strconv.Itoa(l.Ceiling)
		}
		line("product", product)
		line("tests", strconv.Itoa(l.Tests))
		line("docs", strconv.Itoa(l.Docs))
	}

	b.WriteString("\n")
	line("plans", cmp.Or(p.Error, fmt.Sprintf("%d draft, %d approved, %d done, %d other", p.Draft, p.Approved, p.Done,
		p.Other)))
	for _, a := range p.ApprovedPlans {
		line("approved", a.Slug+", "+map[bool]string{true: "branch plan/" + a.Slug, false: "no branch"}[a.Branch])
	}
	for _, o := range p.OtherPlans {
		line("other", o.Slug+", status '"+o.Status+"'")
	}

	b.WriteString("\n")
	last := fmt.Sprintf("%s, %d commits on the main branch since", r.Last.Tag, r.Last.Commits)
	if r.Last.Tag == "" {
		last = fmt.Sprintf("none merged into the main branch, %d commits on it", r.Last.Commits)
	}
	line("release", cmp.Or(r.Last.Error, last))
	equal := map[bool]string{true: "equals", false: "differs from"}[r.Origin.Equal]
	line("origin", cmp.Or(r.Origin.Error, "the main branch "+equal+" origin's, as last fetched"))
	newer := ", " + map[bool]string{false: "not "}[k.Newer] + "newer than the running " + k.Running
	if k.Running == "" {
		newer = "; the running koryph is a development build, with no release to compare"
	}
	line("koryph", cmp.Or(k.Error, "newest "+cmp.Or(k.Newest, "none")+newer))

	b.WriteString("\n")
	branches := fmt.Sprintf("%d plan branches", len(g.Plan))
	if len(g.Plan) == 0 {
		branches = "no plan branch"
	}
	line("branches", cmp.Or(g.Error, branches))
	for _, pb := range g.Plan {
		at := map[string]string{"merged": ", not deleted", "unknown": ", " + pb.Error}[pb.State]
		if pb.Worktree != "" {
			at += ", in " + pb.Worktree
		}
		line(strings.ReplaceAll(pb.State, "_", " "), "plan/"+pb.Slug+at)
	}
	return b.String()
}

// statsOf is koryph stats --json run in r, decoded into the mirror.
func (r *repo) statsOf(t *testing.T) statsJSON {
	var s statsJSON
	if out := r.ok(t, "koryph", "stats", "--json"); json.Unmarshal([]byte(out), &s) != nil {
		t.Fatalf("not JSON:\n%s", out)
	}
	return s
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
			if s, n := r.statsOf(t), r.doctorTotal(t); s.Lines.Product != n {
				t.Errorf("product %d, doctor %d", s.Lines.Product, n)
			}
			r.approved(t, "b", plain)
			r.startBranch("b")
			r.commit(t)
			if s, n := r.statsOf(t), r.doctorTotal(t); s.Lines.Product != n {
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
		r.cleanNote()
		r.ok(t, merging("g", "CONFIRM="+r.id(t, "plan/g"))...)
		done := r.id(t, "main")
		record := strings.TrimSpace(r.ok(t, "log", "-1", "--format=%(trailers:key=Total,valueonly)", done))
		if s := r.statsOf(t); strconv.Itoa(s.Lines.Product) != record || s.Lines.Ceiling != 4 {
			t.Errorf("at the done commit: %+v, record's Total: %s", s.Lines, record)
		}
		r.onMain("koryph.toml", globs+"ceiling = 1\n")
		r.git("switch", "-q", "--detach", done)
		s := r.statsOf(t)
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
		s := r.statsOf(t)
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
	})

	t.Run("a front matter that never closes is the reason of the plans and of its branch", func(t *testing.T) {
		r := newRepo(t)
		r.plan("a", "draft", false)
		r.onMain("plans/open.md", "---\nstatus: approved\n\n# open\n")
		r.git("branch", "plan/a")
		r.git("branch", "plan/open")
		shows(t, r.ok(t, "koryph", "status"), `^ {11}plans/open\.md$`, `^draft +plans/a\.md$`)
		r.onMain("plans/open.md", "---\nstatus: draft\n---")
		shows(t, r.ok(t, "koryph", "status"), `^draft +plans/open\.md$`)
	})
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
			// The word the line names is the first that is no flag.
			bad := words[slices.IndexFunc(words, func(w string) bool { return w != "-h" })]
			want := "koryph stats: " + bad + " is not a flag of stats. Next: koryph stats -h\n"
			if out, errs, status := koryph(append([]string{"stats"}, words...)...); out != "" || status != 2 || errs != want {
				t.Errorf("%v: exit %d\n%s%s", words, status, out, errs)
			}
		}
		help := "usage: koryph stats [--json]\n  --json  print the figures as one JSON object\n" +
			"Operands are ignored.\n" +
			"KORYPH_DEBUG, when set, records each child command on standard error: JSON for json, else text.\n" +
			"Exit status: 0, also when a figure cannot be read; 2 for a usage error; 3 refused; 4 failed.\n"
		// Help is given before any project state is read, so outside a clone too.
		for _, dir := range []string{r.dir, t.TempDir()} {
			if out, _, status := stdoutOf(t, dir, bin, "stats", "-h"); status != 0 || out != help {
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
		why := "koryph's repository " + rel + " cannot be reached (git ls-remote failed with exit status 128: fatal: "
		if status != 0 || !strings.HasPrefix(line(text, "koryph"), "koryph    "+why) || strings.Count(text, "\n\n") != 4 {
			t.Errorf("exit %d\n%s", status, text)
		}
		out, _, status := koryph("stats", "--json")
		if want := `"koryph":{"running":"","newest":"","newer":false,"error":"` + why; status != 0 ||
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
			var s statsJSON
			if json.Unmarshal([]byte(out), &s) != nil ||
				s.Release.Koryph != (koryphJSON{Running: "1.2.3", Newest: c.newest, Newer: c.newer}) {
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
		var s statsJSON
		// Only the encoder's newline follows the object.
		if err := d.Decode(&s); err != nil || out[d.InputOffset():] != "\n" || status != 0 || errs != "" {
			t.Fatalf("not one JSON object: %v, exit %d\n%s%s", err, status, out, errs)
		}
		if got := statsText(s); got != text {
			t.Errorf("the JSON's text:\n%s\nkoryph stats:\n%s", got, text)
		}
		// Encoded again, the mirror is the same bytes, so the binary leaves out no figure.
		if b, _ := json.Marshal(s); string(b)+"\n" != out {
			t.Errorf("the mirror's JSON:\n%s\nkoryph stats --json:\n%s", b, out)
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
