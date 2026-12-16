// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
)

func push() {
	c := loadConfig()
	requireCleanMain("the push")
	if !hooksInstalled(commonDir("hooks")) {
		refuse(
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
		refuse("the push", "git fetch origin did not succeed (output above)", "fix what it reports, then koryph push again",
			"owner")
	}
	// All of main before the first push.
	rng := mainID
	if remote, code := git("rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+mainBranch()); code == 0 {
		rng = strings.TrimSpace(remote) + ".." + mainID
	}
	if must("rev-list", rng) == "" {
		fmt.Println("nothing to push")
		return
	}
	approvers, _ := onMain("trust/approvers")
	delegates, _ := onMain("trust/delegates")
	listing, code := withSigners(approvers+"\n"+delegates, "log", "--abbrev=12", "--format=  %h %G? %s", rng)
	if code != 0 {
		fail("git log of the commits to push failed with exit status %d", code)
	}
	fmt.Print("Commits to push (signature: G good, N none):\n" + listing)
	if c.Autonomy["push"] == "owner" {
		confirm("the push", mainID, "Push these to origin/"+mainBranch()+"?")
	}
	// The confirmed commit, not whatever main points at by now.
	cmd := exec.Command("git", "push", "origin", mainID+":"+mainRef())
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		refuse("the push", "git push did not succeed (output above)", "fix what it reports, then koryph push again", "owner")
	}
}

// confirm refuses what unless CONFIRM is a prefix of id at least 12 characters long or, without
// CONFIRM, the owner answers y or yes to question on the terminal.
func confirm(what, id, question string) {
	token := id[:12]
	if c := os.Getenv("CONFIRM"); c != "" {
		if len(c) < 12 || !strings.HasPrefix(id, c) {
			refuse(what, "CONFIRM='"+c+"' does not match "+token+", so nothing was done",
				"check the listing above, then re-run with CONFIRM="+token, "owner")
		}
	} else if tty, err := os.Open("/dev/tty"); err == nil {
		defer tty.Close()
		fmt.Fprintf(os.Stderr, "%s [y/N] ", question)
		answered(what, tty)
	} else {
		refuse(what, "there is no terminal to confirm on", "re-run with CONFIRM="+token, "owner")
	}
}

// answered refuses what unless the first line of in is y or yes, in either case, with space around it ignored.
func answered(what string, in io.Reader) {
	answer, _ := bufio.NewReader(in).ReadString('\n')
	if a := strings.TrimSpace(answer); !strings.EqualFold(a, "y") && !strings.EqualFold(a, "yes") {
		refuse(what, "it was not confirmed, so nothing was done", "run it again and answer y", "owner")
	}
}

// planOf is the plan every Plan trailer of commit names, or empty when they name none or several.
func planOf(commit string) string {
	values := strings.TrimSpace(must("log", "-1", "--format=%(trailers:key=Plan,valueonly,separator=%x20)", commit))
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
	c := loadConfig()
	open, first, id := "", "", ""
walk:
	for _, id = range strings.Fields(must("rev-list", "--reverse", from+".."+to)) {
		paths := strings.FieldsFunc(must("diff-tree", "--no-commit-id", "--name-only", "-r", "-z", "--no-renames", id),
			func(r rune) bool { return r == 0 })
		trailer := func(key string) string {
			return strings.TrimSpace(must("log", "-1", "--format=%(trailers:key="+key+",valueonly)", id))
		}
		slug := planOf(id)
		done := append(doneRecord.FindStringSubmatch(must("log", "-1", "--format=%H %s", id)), "", "", "")[2]
		switch {
		case done != "" && (open == "" || done == open) && slices.Equal(paths, []string{"plans/" + done + ".md"}):
			// Base: is where the plan's commits begin; with none, where the done commit does.
			base := strings.TrimSpace(must("rev-parse", cmp.Or(first, id)+"^"))
			if trailer("Base") != base {
				refuse("the push", fmt.Sprintf("done commit %.12s of plans/%s.md does not record Base: %s, "+
					"where its commits begin", id, done, base),
					"drop the plan's commits from "+mainBranch()+" and merge the plan with koryph merge", "owner")
			}
			// As merge did, against the policy, trust lists and plan main had at Base:, so a plan that
			// changes them neither strands its own record nor vouches for it.
			func() {
				defer func(tip string) { mainID = tip }(mainID)
				mainID = base
				at, _ := policy()
				requireSigned("merge", done, id, readPlan(done).Files, at, trailer("Oversize") != "")
			}()
			open, first = "", ""
		case done != "":
			refuse("the push", fmt.Sprintf("commit %.12s has the subject of a done record "+
				"but is not the done commit of plans/%s.md here", id, done), "drop it from "+mainBranch(), "owner")
		case slug != "" && (open == "" || slug == open):
			open, first = slug, cmp.Or(first, id)
		case open != "":
			break walk
		default:
			if slices.ContainsFunc(paths, func(p string) bool { return !directOnMain(p, c.Workflow.DirectOnMain) }) {
				refuse("the push", fmt.Sprintf("commit %.12s changes files outside workflow.direct_on_main "+
					"without a Plan trailer, and a change to those files reaches %s only through a merged plan", id, mainBranch()),
					"drop it from "+mainBranch()+" and bring the change through a plan", "owner")
			}
		}
	}
	if open != "" {
		refuse(
			"the push",
			fmt.Sprintf("the commits of plans/%s.md are not followed by its signed done commit (at %.12s)", open, id),
			"drop them from "+mainBranch()+" and merge the plan with koryph merge",
			"owner",
		)
	}
}
