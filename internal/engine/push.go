// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

func push() {
	c := loadConfig()
	requireCleanMain("the push")
	if _, code := git("fetch", "--quiet", "origin"); code != 0 {
		refuse("the push", "origin cannot be reached", "check the network and origin's URL, then koryph push again", "owner")
	}
	// All of main before the first push.
	rng := mainID
	if remote, code := git("rev-parse", "--verify", "--quiet", "refs/remotes/origin/main"); code == 0 {
		rng = strings.TrimSpace(remote) + ".." + mainID
	}
	if must("rev-list", rng) == "" {
		fmt.Println("nothing to push")
		return
	}
	approvers, _ := onMain("trust/approvers")
	delegates, _ := onMain("trust/delegates")
	fmt.Print("Commits to push (signature: G good, N none):\n" +
		withSigners(approvers+"\n"+delegates, "log", "--abbrev=12", "--format=  %h %G? %s", rng))
	if c.Autonomy["push"] == "owner" {
		confirm("the push", mainID, "Push these to origin/main?")
	}
	// The confirmed commit, not whatever main points at by now.
	cmd := exec.Command("git", "push", "origin", mainID+":"+mainRef)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fail("git push failed (%v, output above)", err)
	}
}

// confirm refuses what unless CONFIRM is a prefix of id at least 12 characters long or, without
// CONFIRM, the owner answers y to question on the terminal.
func confirm(what, id, question string) {
	token := id[:12]
	if c := os.Getenv("CONFIRM"); c != "" {
		if len(c) < 12 || !strings.HasPrefix(id, c) {
			refuse(what, "CONFIRM='"+c+"' does not match "+token+", so nothing was done",
				"check the listing above, then re-run with CONFIRM="+token, "owner")
		}
	} else if tty, err := os.Open("/dev/tty"); err == nil {
		fmt.Fprintf(os.Stderr, "%s [y/N] ", question)
		answer, _ := bufio.NewReader(tty).ReadString('\n')
		tty.Close()
		if strings.TrimSpace(answer) != "y" {
			refuse(what, "it was not confirmed, so nothing was done", "run it again and answer y", "owner")
		}
	} else {
		refuse(what, "there is no terminal to confirm on", "re-run with CONFIRM="+token, "owner")
	}
}

// requireRecord refuses a commit of from..to that reached main without the record a merge
// leaves: outside direct_on_main, a plan's commits carry its Plan trailer and are followed
// directly by its done commit, signed by a key that counts for the merge step.
func requireRecord(from, to string) {
	c := loadConfig()
	open, id := "", ""
walk:
	for _, id = range strings.Fields(must("rev-list", "--reverse", from+".."+to)) {
		paths := strings.FieldsFunc(must("diff-tree", "--no-commit-id", "--name-only", "-r", "-z", "--no-renames", id),
			func(r rune) bool { return r == 0 })
		trailer := func(key string) string {
			return strings.TrimSpace(must("log", "-1", "--format=%(trailers:key="+key+",valueonly)", id))
		}
		file := "plans/" + open + ".md"
		switch {
		case open != "" && trailer("Plan") == file:
		case open != "" && must("log", "-1", "--format=%s", id) == "docs(plans): mark "+open+" done\n" && slices.Equal(paths, []string{file}):
			requireSigned("merge", open, id, readPlan(open).Files, c, trailer("Oversize") != "")
			open = ""
		case open != "":
			break walk
		case slices.ContainsFunc(paths, func(p string) bool { return !directOnMain(p, c.Workflow.DirectOnMain) }):
			slug, inPlans := strings.CutPrefix(trailer("Plan"), "plans/")
			slug, isMarkdown := strings.CutSuffix(slug, ".md")
			if !inPlans || !isMarkdown {
				refuse("the push", fmt.Sprintf("commit %.12s changes files outside workflow.direct_on_main without a Plan trailer, "+
					"and a change to those files reaches main only through a merged plan", id),
					"drop it from main and bring the change through a plan", "owner")
			}
			requireSlug("the push", slug)
			open = slug
		}
	}
	if open != "" {
		refuse("the push", fmt.Sprintf("the commits of plans/%s.md are not followed by its signed done commit (at %.12s)", open, id),
			"drop them from main and merge the plan with koryph merge", "owner")
	}
}
