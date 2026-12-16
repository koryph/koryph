// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
)

// Of is the plan every Plan trailer of commit names, or empty when they name none or several.
func Of(r *git.Repo, commit string) string {
	values := strings.TrimSpace(r.Must("log", "-1", "--format=%(trailers:key=Plan,valueonly,separator=%x20)", commit))
	slug, _ := strings.CutSuffix(strings.TrimPrefix(strings.SplitN(values, " ", 2)[0], "plans/"), ".md")
	if !slugPattern.MatchString(slug) ||
		slices.ContainsFunc(strings.Fields(values), func(v string) bool { return v != "plans/"+slug+".md" }) {
		return ""
	}
	return slug
}

// RequireRecord refuses a commit of from..to that reached main without the record a merge
// leaves: outside direct_on_main, a plan's commits carry its Plan trailer and are followed
// directly by its done commit, signed by a key that counts for the merge step.
func RequireRecord(r *git.Repo, from, to string) {
	c := settings.Load(r)
	open, first, id := "", "", ""
walk:
	for _, id = range strings.Fields(r.Must("rev-list", "--reverse", from+".."+to)) {
		paths := strings.FieldsFunc(r.Must("diff-tree", "--no-commit-id", "--name-only", "-r", "-z", "--no-renames", id),
			func(r rune) bool { return r == 0 })
		trailer := func(key string) string {
			return strings.TrimSpace(r.Must("log", "-1", "--format=%(trailers:key="+key+",valueonly)", id))
		}
		slug := Of(r, id)
		done := append(DoneRecord.FindStringSubmatch(r.Must("log", "-1", "--format=%H %s", id)), "", "", "")[2]
		switch {
		case done != "" && (open == "" || done == open) && slices.Equal(paths, []string{"plans/" + done + ".md"}):
			// Base: is where the plan's commits begin; with none, where the done commit does.
			base := strings.TrimSpace(r.Must("rev-parse", cmp.Or(first, id)+"^"))
			if trailer("Base") != base {
				report.Refuse("the push", fmt.Sprintf("done commit %.12s of plans/%s.md does not record Base: %s, "+
					"where its commits begin", id, done, base),
					"drop the plan's commits from "+r.Main+" and merge the plan with koryph merge", "owner")
			}
			// As merge did, against the policy, trust lists and plan main had at Base:, so a plan that
			// changes them neither strands its own record nor vouches for it.
			atBase := *r
			atBase.MainID = base
			at, _ := settings.Policy(&atBase)
			RequireSigned(&atBase, "merge", done, id, Read(&atBase, done).Files, at, trailer("Oversize") != "")
			open, first = "", ""
		case done != "":
			report.Refuse("the push", fmt.Sprintf("commit %.12s has the subject of a done record "+
				"but is not the done commit of plans/%s.md here", id, done), "drop it from "+r.Main, "owner")
		case slug != "" && (open == "" || slug == open):
			open, first = slug, cmp.Or(first, id)
		case open != "":
			break walk
		default:
			if slices.ContainsFunc(paths, func(p string) bool { return !settings.DirectOnMain(p, c.Workflow.DirectOnMain) }) {
				report.Refuse("the push", fmt.Sprintf("commit %.12s changes files outside workflow.direct_on_main "+
					"without a Plan trailer, and a change to those files reaches %s only through a merged plan", id, r.Main),
					"drop it from "+r.Main+" and bring the change through a plan", "owner")
			}
		}
	}
	if open != "" {
		report.Refuse(
			"the push",
			fmt.Sprintf("the commits of plans/%s.md are not followed by its signed done commit (at %.12s)", open, id),
			"drop them from "+r.Main+" and merge the plan with koryph merge",
			"owner",
		)
	}
}

var DoneRecord = regexp.MustCompile(`(?m)^(\S+) docs\(plans\): mark (.+) done$`)
