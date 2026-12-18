// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package release

import (
	"cmp"
	"encoding/json"
	"errors"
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

// collectStats reads the figures of the clone r, for the running koryph of stamp, repository and running. A figure
// that cannot be read holds its reason; the error is git's that cannot run.
func collectStats(r *git.Repo, stamp, repository, running string) (stats, error) {
	var s stats
	// settings.Load sets r.MainID before it decodes koryph.toml, so only the lines need the config.
	c, err := settings.Load(r)
	s.Lines.Error = reason(err)
	last, err := lastRelease(r)
	s.Release.Last, s.Release.Last.Error = last, reason(err)
	version, err := projectVersion(r, s.Release.Last, stamp)
	s.Version, s.Version.Error = version, reason(err)
	if s.Lines.Error == "" {
		lines, err := countLines(r, c)
		s.Lines, s.Lines.Error = lines, reason(err)
	}
	statuses, unread := map[string]string{}, map[string]string{}
	plans, err := countPlans(r, statuses, unread)
	s.Plans, s.Plans.Error = plans, reason(err)
	origin := "origin/" + r.Main
	ref := "refs/remotes/" + origin + "^{commit}"
	if _, code, err := r.Run("remote", "get-url", "origin"); err != nil {
		return stats{}, err
	} else if code != 0 {
		s.Release.Origin.Error = "the clone has no remote origin"
	} else if id, code, err := r.Run("rev-parse", "--verify", "--quiet", ref); err != nil {
		return stats{}, err
	} else if code != 0 {
		s.Release.Origin.Error = "the clone holds no copy of " + origin + "; git fetch origin makes one"
	} else {
		s.Release.Origin.Equal = strings.TrimSpace(id) == r.MainID
	}
	newest, err := newestRelease(r, repository, running)
	s.Release.Koryph, s.Release.Koryph.Error = newest, reason(err)
	// A branch's state is its plan's status, so without the plans it cannot be read; a plan that does not parse
	// leaves only its own branch unknown.
	s.Branches.Error = s.Plans.Error
	if s.Plans.Error == "" || len(unread) > 0 {
		branches, err := planBranches(r, statuses, unread)
		s.Branches, s.Branches.Error = branches, reason(err)
	}
	return s, nil
}

// lastRelease is the newest stable release tag merged into main and the commits since it; zero with its error.
func lastRelease(r *git.Repo) (lastReleaseStats, error) {
	var l lastReleaseStats
	last, _, err := mergedReleaseTags(r, r.MainID)
	if err != nil {
		return lastReleaseStats{}, err
	}
	since := r.MainID
	if last != "" {
		l.Tag = "v" + last
		since = "refs/tags/" + l.Tag + ".." + r.MainID
	}
	count, err := r.Must("rev-list", "--count", since)
	if err != nil {
		return lastReleaseStats{}, err
	}
	l.Commits, _ = strconv.Atoi(strings.TrimSpace(count))
	return l, nil
}

// projectVersion is VERSION on main, else the last release, and the running koryph's of stamp; zero with its error.
func projectVersion(r *git.Repo, last lastReleaseStats, stamp string) (versionStats, error) {
	project, ok, err := r.OnMain("VERSION")
	switch {
	case err != nil:
		return versionStats{}, err
	case !ok && last.Error != "":
		// Without VERSION the version is the last release, which is then unknown, not none.
		return versionStats{}, errors.New(last.Error)
	case !ok:
		project = last.Tag
	}
	koryph, _, _ := strings.Cut(stamp, " ")
	return versionStats{Project: strings.TrimSpace(project), Koryph: koryph}, nil
}

// countLines is the lines HEAD holds by c's globs; zero with its error.
func countLines(r *git.Repo, c settings.Config) (lineStats, error) {
	head, err := r.Must("rev-parse", "HEAD")
	if err != nil {
		return lineStats{}, err
	}
	head = strings.TrimSpace(head)
	n, err := plan.Total(r, c, head)
	if err != nil {
		return lineStats{}, err
	}
	return lineStats{Commit: head, Product: n.Product, Tests: n.Tests, Docs: n.Docs, Ceiling: c.Refinement.Ceiling}, nil
}

// countPlans counts the plans on main by status, recording each plan's status in statuses and the reason of each
// that does not parse in unread; zero with its error, the first plan's reason when one does not parse.
func countPlans(r *git.Repo, statuses, unread map[string]string) (planStats, error) {
	p := planStats{ApprovedPlans: []approvedPlanStats{}, OtherPlans: []otherPlanStats{}}
	slugs, err := plan.Slugs(r)
	if err != nil {
		return planStats{}, err
	}
	var first string
	for _, slug := range slugs {
		// A plan that does not parse leaves the counts unknown, but the others' statuses still give their branches'.
		read, err := plan.OnMain(r, slug, true)
		if why := reason(err); why != "" {
			unread[slug], first = why, cmp.Or(first, why)
			continue
		}
		statuses[slug] = read.Status
		switch read.Status {
		case "draft":
			p.Draft++
		case "approved":
			p.Approved++
			_, code, err := r.Run("rev-parse", "--verify", "--quiet", "refs/heads/plan/"+slug+"^{commit}")
			if err != nil {
				return planStats{}, err
			}
			p.ApprovedPlans = append(p.ApprovedPlans, approvedPlanStats{slug, code == 0})
		case "done":
			p.Done++
		default:
			p.Other++
			p.OtherPlans = append(p.OtherPlans, otherPlanStats{slug, read.Status})
		}
	}
	if first != "" {
		return planStats{}, errors.New(first)
	}
	return p, nil
}

// newestRelease is koryph's newest release against the running one; zero with its error.
func newestRelease(r *git.Repo, repository, running string) (koryphReleaseStats, error) {
	newest, _, reached, err := koryphReleases(r, repository, "the release check")
	switch {
	case err != nil:
		return koryphReleaseStats{}, err
	case !reached:
		return koryphReleaseStats{}, errors.New("koryph's repository " + repository + " cannot be reached")
	}
	return koryphReleaseStats{Running: running, Newest: newest, Newer: newerRelease(running, newest)}, nil
}

// planBranches is the plan/* branches, each in the state its plan's status in statuses gives, or unknown with its
// reason in unread; zero with its error.
func planBranches(r *git.Repo, statuses, unread map[string]string) (branchStats, error) {
	b := branchStats{Plan: []planBranchStats{}}
	refs, err := r.Must("for-each-ref", "--format=%(refname:lstrip=3)%00%(worktreepath)", "refs/heads/plan/")
	if err != nil {
		return branchStats{}, err
	}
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
	return b, nil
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
	run func(body func(r *git.Repo) error) int,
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
	return run(func(r *git.Repo) error { return printStats(r, o, stamp, repository, running, asJSON) })
}

// printStats prints the figures of the clone r, as one JSON object when asJSON.
func printStats(r *git.Repo, o report.IO, stamp, repository, running string, asJSON bool) error {
	if _, code, err := r.Run("rev-parse", "--git-dir"); err != nil {
		return err
	} else if code != 0 {
		return report.Refuse("the stats", "this is not a git clone", "run koryph stats in a project's clone", "you")
	}
	if _, code, err := r.Run("rev-parse", "-q", "--verify", r.MainRef()+"^{commit}"); err != nil {
		return err
	} else if code != 0 {
		return report.Refuse("the stats", "the clone has no branch "+r.Main,
			"create it from origin's (git branch "+r.Main+" origin/"+r.Main+")", "you")
	}
	s, err := collectStats(r, stamp, repository, running)
	if err != nil {
		return err
	}
	if asJSON {
		json.NewEncoder(o.Out).Encode(s)
		return nil
	}
	fmt.Fprint(o.Out, s.text())
	return nil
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

// reason is the line of err, which a figure that cannot be read holds; empty for no error.
func reason(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
