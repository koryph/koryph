// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
)

func push(r *git.Repo, o report.IO) {
	c := ksettings.Load(r)
	r.RequireCleanMain("the push")
	if !hooksInstalled(r, r.CommonDir("hooks")) {
		report.Refuse(
			"the push",
			"the hooks are not enabled in this clone, so the pre-push hook would not check the merge records",
			"koryph setup",
			"owner",
		)
	}
	// git's own output tells an unreachable origin from a rejected key.
	fetch := exec.Command("git", "fetch", "--quiet", "origin")
	fetch.Dir, fetch.Stderr = r.Top, o.Err
	if err := fetch.Run(); err != nil {
		report.Refuse(
			"the push",
			"git fetch origin did not succeed (output above)",
			"fix what it reports, then koryph push again",
			"owner",
		)
	}
	// All of main before the first push.
	rng := r.MainID
	if remote, code := r.Run("rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+r.Main); code == 0 {
		rng = strings.TrimSpace(remote) + ".." + r.MainID
	}
	if r.Must("rev-list", rng) == "" {
		fmt.Fprintln(o.Out, "nothing to push")
		return
	}
	approvers, _ := r.OnMain("trust/approvers")
	delegates, _ := r.OnMain("trust/delegates")
	listing, code := r.WithSigners(approvers+"\n"+delegates, "log", "--abbrev=12", "--format=  %h %G? %s", rng)
	if code != 0 {
		report.Fail("git log of the commits to push failed with exit status %d", code)
	}
	fmt.Fprint(o.Out, "Commits to push (signature: G good, N none):\n"+listing)
	if c.Autonomy["push"] == "owner" {
		report.Confirm(o, "the push", r.MainID, "Push these to origin/"+r.Main+"?")
	}
	// The confirmed commit, not whatever main points at by now.
	cmd := exec.Command("git", "push", "origin", r.MainID+":"+r.MainRef())
	cmd.Dir, cmd.Stdout, cmd.Stderr = r.Top, o.Out, o.Err
	if err := cmd.Run(); err != nil {
		report.Refuse(
			"the push",
			"git push did not succeed (output above)",
			"fix what it reports, then koryph push again",
			"owner",
		)
	}
}

// planOf is the plan every Plan trailer of commit names, or empty when they name none or several.
func planOf(r *git.Repo, commit string) string {
	values := strings.TrimSpace(r.Must("log", "-1", "--format=%(trailers:key=Plan,valueonly,separator=%x20)", commit))
	slug, _ := strings.CutSuffix(strings.TrimPrefix(strings.SplitN(values, " ", 2)[0], "plans/"), ".md")
	if !slugPattern.MatchString(slug) ||
		slices.ContainsFunc(strings.Fields(values), func(v string) bool { return v != "plans/"+slug+".md" }) {
		return ""
	}
	return slug
}

// requireRecord refuses a commit of from..to that reached main without the record a merge
// leaves: outside direct_on_main, a plan's commits carry its Plan trailer and are followed
// directly by its done commit, signed by a key that counts for the merge step.
func requireRecord(r *git.Repo, from, to string) {
	c := ksettings.Load(r)
	open, first, id := "", "", ""
walk:
	for _, id = range strings.Fields(r.Must("rev-list", "--reverse", from+".."+to)) {
		paths := strings.FieldsFunc(r.Must("diff-tree", "--no-commit-id", "--name-only", "-r", "-z", "--no-renames", id),
			func(r rune) bool { return r == 0 })
		trailer := func(key string) string {
			return strings.TrimSpace(r.Must("log", "-1", "--format=%(trailers:key="+key+",valueonly)", id))
		}
		slug := planOf(r, id)
		done := append(doneRecord.FindStringSubmatch(r.Must("log", "-1", "--format=%H %s", id)), "", "", "")[2]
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
			at, _ := ksettings.Policy(&atBase)
			requireSigned(&atBase, "merge", done, id, readPlan(&atBase, done).Files, at, trailer("Oversize") != "")
			open, first = "", ""
		case done != "":
			report.Refuse("the push", fmt.Sprintf("commit %.12s has the subject of a done record "+
				"but is not the done commit of plans/%s.md here", id, done), "drop it from "+r.Main, "owner")
		case slug != "" && (open == "" || slug == open):
			open, first = slug, cmp.Or(first, id)
		case open != "":
			break walk
		default:
			if slices.ContainsFunc(paths, func(p string) bool { return !ksettings.DirectOnMain(p, c.Workflow.DirectOnMain) }) {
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
