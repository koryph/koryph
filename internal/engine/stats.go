// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import "strings"

// stats is the figures of a project. A figure that cannot be read holds the reason in its Error,
// and its other fields are zero.
type stats struct {
	Version versionStats `json:"version"`
	Lines   lineStats    `json:"lines"`
	Plans   planStats    `json:"plans"`
}

// versionStats is the project's version, from VERSION on main (empty: none), and the running koryph's.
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

// collectStats reads the figures of the clone in the working directory.
func collectStats() stats {
	var s stats
	var c config
	// loadConfig sets mainID before it decodes koryph.toml, so only the lines need the config.
	s.Lines.Error = reason(func() { c = loadConfig() })
	s.Version.Error = reason(func() {
		project, _ := onMain("VERSION")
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
	s.Plans.Error = reason(func() {
		p := planStats{ApprovedPlans: []approvedPlanStats{}, OtherPlans: []otherPlanStats{}}
		for _, slug := range planSlugs() {
			switch status := planOnMain(slug, true).Status; status {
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
