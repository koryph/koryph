// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package release

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
)

// stats is the figures of a project. A figure that cannot be read holds the reason in its Error,
// and its other fields are zero.
type stats struct {
	Version  versionStats `json:"version"`
	Lines    lineStats    `json:"lines"`
	Plans    planStats    `json:"plans"`
	Release  releaseStats `json:"release"`
	Branches branchStats  `json:"branches"`
}

// versionStats is the project's version, from VERSION on main, else the last release (empty: neither),
// and the running koryph's.
type versionStats struct {
	Project string `json:"project"`
	Koryph  string `json:"koryph"`
	Error   string `json:"error,omitempty"`
}

// lineStats is the product, test and doc lines Commit holds, and refinement.ceiling (0: none).
type lineStats struct {
	Commit  string `json:"commit"`
	Product int    `json:"product"`
	Tests   int    `json:"tests"`
	Docs    int    `json:"docs"`
	Ceiling int    `json:"ceiling,omitempty"`
	Error   string `json:"error,omitempty"`
}

// planStats counts the plans on main by status, and names the approved ones and those of any other status.
type planStats struct {
	Draft         int                 `json:"draft"`
	Approved      int                 `json:"approved"`
	Done          int                 `json:"done"`
	Other         int                 `json:"other"`
	ApprovedPlans []approvedPlanStats `json:"approved_plans"`
	OtherPlans    []otherPlanStats    `json:"other_plans"`
	Error         string              `json:"error,omitempty"`
}

// approvedPlanStats is an approved plan and whether its branch plan/<slug> exists.
type approvedPlanStats struct {
	Slug   string `json:"slug"`
	Branch bool   `json:"branch"`
}

type otherPlanStats struct {
	Slug   string `json:"slug"`
	Status string `json:"status"`
}

// releaseStats is the project's last release, main against the clone's copy of origin's, and koryph's newest release.
type releaseStats struct {
	Last   lastReleaseStats   `json:"last"`
	Origin originStats        `json:"origin"`
	Koryph koryphReleaseStats `json:"koryph"`
}

// lastReleaseStats is the newest stable release tag merged into main (empty: none), and the commits
// on main since it, or every commit on main without one.
type lastReleaseStats struct {
	Tag     string `json:"tag"`
	Commits int    `json:"commits"`
	Error   string `json:"error,omitempty"`
}

// originStats is whether main's commit equals the clone's copy of origin's main.
type originStats struct {
	Equal bool   `json:"equal"`
	Error string `json:"error,omitempty"`
}

// koryphReleaseStats is the running koryph's release (empty: a development build, with none to compare), the
// newest release in koryph's repository (empty: none) and whether it is newer than the running one.
type koryphReleaseStats struct {
	Running string `json:"running"`
	Newest  string `json:"newest"`
	Newer   bool   `json:"newer"`
	Error   string `json:"error,omitempty"`
}

// branchStats is the plan/* branches in ref order.
type branchStats struct {
	Plan  []planBranchStats `json:"plan"`
	Error string            `json:"error,omitempty"`
}

// planBranchStats is branch plan/<slug>: open, merged (its plan is done), no_plan (no plan on
// main) or unknown (its plan does not parse, the reason in Error), and the path of the worktree
// holding it (empty: none).
type planBranchStats struct {
	Slug     string `json:"slug"`
	State    string `json:"state"`
	Worktree string `json:"worktree"`
	Error    string `json:"error,omitempty"`
}

// collectStats reads the figures of the clone r, for the running koryph of stamp, repository and running.
func collectStats(r *git.Repo, stamp, repository, running string) stats {
	var s stats
	var c settings.Config
	// ksettings.Load sets r.MainID before it decodes koryph.toml, so only the lines need the config.
	s.Lines.Error = reason(func() { c = settings.Load(r) })
	s.Release.Last.Error = reason(func() {
		var l lastReleaseStats
		last, _ := mergedReleaseTags(r, r.MainID)
		since := r.MainID
		if last != "" {
			l.Tag = "v" + last
			since = "refs/tags/" + l.Tag + ".." + r.MainID
		}
		l.Commits, _ = strconv.Atoi(strings.TrimSpace(r.Must("rev-list", "--count", since)))
		s.Release.Last = l
	})
	s.Version.Error = reason(func() {
		project, ok := r.OnMain("VERSION")
		if !ok && s.Release.Last.Error != "" {
			// Without VERSION the version is the last release, which is then unknown, not none.
			panic(report.Stop{Msg: s.Release.Last.Error, Status: report.Failed})
		}
		if !ok {
			project = s.Release.Last.Tag
		}
		koryph, _, _ := strings.Cut(stamp, " ")
		s.Version = versionStats{Project: strings.TrimSpace(project), Koryph: koryph}
	})
	if s.Lines.Error == "" {
		s.Lines.Error = reason(func() {
			head := strings.TrimSpace(r.Must("rev-parse", "HEAD"))
			n := plan.Total(r, c, head)
			s.Lines = lineStats{
				Commit:  head,
				Product: n.Product,
				Tests:   n.Tests,
				Docs:    n.Docs,
				Ceiling: c.Refinement.Ceiling,
			}
		})
	}
	statuses, unread := map[string]string{}, map[string]string{}
	s.Plans.Error = reason(func() {
		p := planStats{ApprovedPlans: []approvedPlanStats{}, OtherPlans: []otherPlanStats{}}
		var first string
		for _, slug := range plan.Slugs(r) {
			// A plan that does not parse leaves the counts unknown, but the others' statuses still give their branches'.
			if why := reason(func() { statuses[slug] = plan.OnMain(r, slug, true).Status }); why != "" {
				unread[slug], first = why, cmp.Or(first, why)
				continue
			}
			switch status := statuses[slug]; status {
			case "draft":
				p.Draft++
			case "approved":
				p.Approved++
				_, code := r.Run("rev-parse", "--verify", "--quiet", "refs/heads/plan/"+slug+"^{commit}")
				p.ApprovedPlans = append(p.ApprovedPlans, approvedPlanStats{slug, code == 0})
			case "done":
				p.Done++
			default:
				p.Other++
				p.OtherPlans = append(p.OtherPlans, otherPlanStats{slug, status})
			}
		}
		if first != "" {
			panic(report.Stop{Msg: first, Status: report.Failed})
		}
		s.Plans = p
	})
	origin := "origin/" + r.Main
	if _, code := r.Run("remote", "get-url", "origin"); code != 0 {
		s.Release.Origin.Error = "the clone has no remote origin"
	} else if id, code := r.Run("rev-parse", "--verify", "--quiet", "refs/remotes/"+origin+"^{commit}"); code != 0 {
		s.Release.Origin.Error = "the clone holds no copy of " + origin + "; git fetch origin makes one"
	} else {
		s.Release.Origin.Equal = strings.TrimSpace(id) == r.MainID
	}
	s.Release.Koryph.Error = reason(func() {
		newest, _, reached := koryphReleases(r, repository, "the release check")
		if !reached {
			panic(report.Stop{Msg: "koryph's repository " + repository + " cannot be reached", Status: report.Failed})
		}
		s.Release.Koryph = koryphReleaseStats{Running: running, Newest: newest, Newer: newerRelease(running, newest)}
	})
	// A branch's state is its plan's status, so without the plans it cannot be read; a plan that does not parse
	// leaves only its own branch unknown.
	s.Branches.Error = s.Plans.Error
	if s.Plans.Error == "" || len(unread) > 0 {
		s.Branches.Error = reason(func() {
			b := branchStats{Plan: []planBranchStats{}}
			refs := r.Must("for-each-ref", "--format=%(refname:lstrip=3)%00%(worktreepath)", "refs/heads/plan/")
			for line := range strings.Lines(refs) {
				slug, worktree, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\x00")
				state := "open"
				if unread[slug] != "" {
					state = "unknown"
				} else if status, ok := statuses[slug]; !ok {
					state = "no_plan"
				} else if status == "done" {
					state = "merged"
				}
				b.Plan = append(b.Plan, planBranchStats{slug, state, worktree, unread[slug]})
			}
			s.Branches = b
		})
	}
	return s
}

// statsHelp is what koryph stats -h prints.
const statsHelp = `usage: koryph stats [--json]
  --json  print the figures as one JSON object
Operands are ignored, and no environment variable of koryph's is read.
Exit status: 0, also when a figure cannot be read; 2 for a usage error; 3 refused; 4 failed.
`

// Stats reads the flags before the first operand, then prints the help or, through run, the figures.
func Stats(
	o report.IO,
	stamp, repository, running string,
	args []string,
	run func(body func(r *git.Repo)) int,
) int {
	asJSON, help := false, false
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			break
		}
		switch a {
		case "--json":
			asJSON = true
		case "-h":
			help = true
		default:
			fmt.Fprintf(o.Err, "koryph stats: %s is not a flag of stats. Next: koryph stats -h\n", a)
			return 2
		}
	}
	if help {
		fmt.Fprint(o.Out, statsHelp)
		return 0
	}
	return run(func(r *git.Repo) { printStats(r, o, stamp, repository, running, asJSON) })
}

// printStats prints the figures of the clone r, as one JSON object when asJSON.
func printStats(r *git.Repo, o report.IO, stamp, repository, running string, asJSON bool) {
	if _, code := r.Run("rev-parse", "--git-dir"); code != 0 {
		report.Refuse("the stats", "this is not a git clone", "run koryph stats in a project's clone", "you")
	}
	if _, code := r.Run("rev-parse", "-q", "--verify", r.MainRef()+"^{commit}"); code != 0 {
		report.Refuse("the stats", "the clone has no branch "+r.Main,
			"create it from origin's (git branch "+r.Main+" origin/"+r.Main+")", "you")
	}
	s := collectStats(r, stamp, repository, running)
	if asJSON {
		json.NewEncoder(o.Out).Encode(s)
		return
	}
	fmt.Fprint(o.Out, s.text())
}

// text is s as aligned lines in a group for each figure; a figure that cannot be read is its reason, and its
// zero fields print no further line.
func (s stats) text() string {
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

// reason runs read and returns the message of the stop that ends it, or empty. Any other panic
// goes on, so run still reports a bug as one.
func reason(read func()) (why string) {
	defer func() {
		switch r := recover().(type) {
		case nil:
		case report.Stop:
			why = r.Msg
		default:
			panic(r)
		}
	}()
	read()
	return ""
}
