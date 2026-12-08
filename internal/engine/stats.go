// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"strconv"
	"strings"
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

// releaseStats is the project's last release and main against the clone's copy of origin's.
type releaseStats struct {
	Last   lastReleaseStats `json:"last"`
	Origin originStats      `json:"origin"`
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

// branchStats is the plan/* branches in ref order.
type branchStats struct {
	Plan  []planBranchStats `json:"plan"`
	Error string            `json:"error,omitempty"`
}

// planBranchStats is branch plan/<slug>: open, merged (its plan is done) or no_plan (no plan on
// main), and the path of the worktree holding it (empty: none).
type planBranchStats struct {
	Slug     string `json:"slug"`
	State    string `json:"state"`
	Worktree string `json:"worktree"`
}

// collectStats reads the figures of the clone in the working directory.
func collectStats() stats {
	var s stats
	var c config
	// loadConfig sets mainID before it decodes koryph.toml, so only the lines need the config.
	s.Lines.Error = reason(func() { c = loadConfig() })
	s.Release.Last.Error = reason(func() {
		var l lastReleaseStats
		last, _ := mergedReleaseTags(mainID)
		since := mainID
		if last != "" {
			l.Tag = "v" + last
			since = "refs/tags/" + l.Tag + ".." + mainID
		}
		l.Commits, _ = strconv.Atoi(strings.TrimSpace(must("rev-list", "--count", since)))
		s.Release.Last = l
	})
	s.Version.Error = reason(func() {
		project, ok := onMain("VERSION")
		if !ok && s.Release.Last.Error != "" {
			// Without VERSION the version is the last release, which is then unknown, not none.
			panic(stop{s.Release.Last.Error, failed})
		}
		if !ok {
			project = s.Release.Last.Tag
		}
		koryph, _, _ := strings.Cut(Stamp, " ")
		s.Version = versionStats{Project: strings.TrimSpace(project), Koryph: koryph}
	})
	if s.Lines.Error == "" {
		s.Lines.Error = reason(func() {
			head := strings.TrimSpace(must("rev-parse", "HEAD"))
			n := total(c, head)
			s.Lines = lineStats{
				Commit:  head,
				Product: n.product,
				Tests:   n.tests,
				Docs:    n.docs,
				Ceiling: c.Refinement.Ceiling,
			}
		})
	}
	statuses := map[string]string{}
	s.Plans.Error = reason(func() {
		p := planStats{ApprovedPlans: []approvedPlanStats{}, OtherPlans: []otherPlanStats{}}
		for _, slug := range planSlugs() {
			status := planOnMain(slug, true).Status
			statuses[slug] = status
			switch status {
			case "draft":
				p.Draft++
			case "approved":
				p.Approved++
				_, code := git("rev-parse", "--verify", "--quiet", "refs/heads/plan/"+slug+"^{commit}")
				p.ApprovedPlans = append(p.ApprovedPlans, approvedPlanStats{slug, code == 0})
			case "done":
				p.Done++
			default:
				p.Other++
				p.OtherPlans = append(p.OtherPlans, otherPlanStats{slug, status})
			}
		}
		s.Plans = p
	})
	origin := "origin/" + mainBranch()
	if _, code := git("remote", "get-url", "origin"); code != 0 {
		s.Release.Origin.Error = "the clone has no remote origin"
	} else if id, code := git("rev-parse", "--verify", "--quiet", "refs/remotes/"+origin+"^{commit}"); code != 0 {
		s.Release.Origin.Error = "the clone holds no copy of " + origin + "; git fetch origin makes one"
	} else {
		s.Release.Origin.Equal = strings.TrimSpace(id) == mainID
	}
	// A branch's state is its plan's status, so without the plans it cannot be read.
	s.Branches.Error = s.Plans.Error
	if s.Plans.Error == "" {
		s.Branches.Error = reason(func() {
			b := branchStats{Plan: []planBranchStats{}}
			refs := must("for-each-ref", "--format=%(refname:lstrip=3)%00%(worktreepath)", "refs/heads/plan/")
			for line := range strings.Lines(refs) {
				slug, worktree, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\x00")
				state := "open"
				if status, ok := statuses[slug]; !ok {
					state = "no_plan"
				} else if status == "done" {
					state = "merged"
				}
				b.Plan = append(b.Plan, planBranchStats{slug, state, worktree})
			}
			s.Branches = b
		})
	}
	return s
}

// reason runs read and returns the message of the stop that ends it, or empty. Any other panic
// goes on, so run still reports a bug as one.
func reason(read func()) (why string) {
	defer func() {
		switch r := recover().(type) {
		case nil:
		case stop:
			why = r.msg
		default:
			panic(r)
		}
	}()
	read()
	return ""
}
