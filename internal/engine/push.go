// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
)

func push() {
	c := ksettings.Load()
	git.RequireCleanMain("the push")
	if !hooksInstalled(git.CommonDir("hooks")) {
		report.Refuse(
			"the push",
			"the hooks are not enabled in this clone, so the pre-push hook would not check the merge records",
			"koryph setup",
			"owner",
		)
	}
	// git's own output tells an unreachable origin from a rejected key.
	fetch := exec.Command("git", "fetch", "--quiet", "origin")
	fetch.Stderr = os.Stderr
	if err := fetch.Run(); err != nil {
		report.Refuse(
			"the push",
			"git fetch origin did not succeed (output above)",
			"fix what it reports, then koryph push again",
			"owner",
		)
	}
	// All of main before the first push.
	rng := git.MainID
	if remote, code := git.Run("rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+git.MainBranch()); code == 0 {
		rng = strings.TrimSpace(remote) + ".." + git.MainID
	}
	if git.Must("rev-list", rng) == "" {
		fmt.Println("nothing to push")
		return
	}
	approvers, _ := git.OnMain("trust/approvers")
	delegates, _ := git.OnMain("trust/delegates")
	listing, code := git.WithSigners(approvers+"\n"+delegates, "log", "--abbrev=12", "--format=  %h %G? %s", rng)
	if code != 0 {
		report.Fail("git log of the commits to push failed with exit status %d", code)
	}
	fmt.Print("Commits to push (signature: G good, N none):\n" + listing)
	if c.Autonomy["push"] == "owner" {
		report.Confirm("the push", git.MainID, "Push these to origin/"+git.MainBranch()+"?")
	}
	// The confirmed commit, not whatever main points at by now.
	cmd := exec.Command("git", "push", "origin", git.MainID+":"+git.MainRef())
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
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
func planOf(commit string) string {
	values := strings.TrimSpace(git.Must("log", "-1", "--format=%(trailers:key=Plan,valueonly,separator=%x20)", commit))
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
func requireRecord(from, to string) {
	c := ksettings.Load()
	open, first, id := "", "", ""
walk:
	for _, id = range strings.Fields(git.Must("rev-list", "--reverse", from+".."+to)) {
		paths := strings.FieldsFunc(git.Must("diff-tree", "--no-commit-id", "--name-only", "-r", "-z", "--no-renames", id),
			func(r rune) bool { return r == 0 })
		trailer := func(key string) string {
			return strings.TrimSpace(git.Must("log", "-1", "--format=%(trailers:key="+key+",valueonly)", id))
		}
		slug := planOf(id)
		done := append(doneRecord.FindStringSubmatch(git.Must("log", "-1", "--format=%H %s", id)), "", "", "")[2]
		switch {
		case done != "" && (open == "" || done == open) && slices.Equal(paths, []string{"plans/" + done + ".md"}):
			// Base: is where the plan's commits begin; with none, where the done commit does.
			base := strings.TrimSpace(git.Must("rev-parse", cmp.Or(first, id)+"^"))
			if trailer("Base") != base {
				report.Refuse("the push", fmt.Sprintf("done commit %.12s of plans/%s.md does not record Base: %s, "+
					"where its commits begin", id, done, base),
					"drop the plan's commits from "+git.MainBranch()+" and merge the plan with koryph merge", "owner")
			}
			// As merge did, against the policy, trust lists and plan main had at Base:, so a plan that
			// changes them neither strands its own record nor vouches for it.
			func() {
				defer func(tip string) { git.MainID = tip }(git.MainID)
				git.MainID = base
				at, _ := ksettings.Policy()
				requireSigned("merge", done, id, readPlan(done).Files, at, trailer("Oversize") != "")
			}()
			open, first = "", ""
		case done != "":
			report.Refuse("the push", fmt.Sprintf("commit %.12s has the subject of a done record "+
				"but is not the done commit of plans/%s.md here", id, done), "drop it from "+git.MainBranch(), "owner")
		case slug != "" && (open == "" || slug == open):
			open, first = slug, cmp.Or(first, id)
		case open != "":
			break walk
		default:
			if slices.ContainsFunc(paths, func(p string) bool { return !ksettings.DirectOnMain(p, c.Workflow.DirectOnMain) }) {
				report.Refuse("the push", fmt.Sprintf("commit %.12s changes files outside workflow.direct_on_main "+
					"without a Plan trailer, and a change to those files reaches %s only through a merged plan", id, git.MainBranch()),
					"drop it from "+git.MainBranch()+" and bring the change through a plan", "owner")
			}
		}
	}
	if open != "" {
		report.Refuse(
			"the push",
			fmt.Sprintf("the commits of plans/%s.md are not followed by its signed done commit (at %.12s)", open, id),
			"drop them from "+git.MainBranch()+" and merge the plan with koryph merge",
			"owner",
		)
	}
}
