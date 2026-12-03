// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

func merge(slug, note string) {
	c := loadConfig()
	requireSlug("the merge", slug)
	requireCleanMain("the merge")
	if note == "" {
		refuse("the merge", "no note was given", "koryph merge "+slug+" <NOTE>, NOTE being the reviewer's note", "you")
	}
	key := signingKey("the merge")
	out, code := git("rev-parse", "--verify", "--quiet", "refs/heads/plan/"+slug+"^{commit}")
	if code != 0 {
		refuse("the merge", "there is no branch plan/"+slug, "name an existing plan branch", "owner")
	}
	orig, base := strings.TrimSpace(out), mainID
	out, code = git("merge-base", base, orig)
	if code != 0 {
		refuse("the merge", "plan/"+slug+" shares no history with main", "branch it from main", "owner")
	}
	fork := strings.TrimSpace(out)
	p := approvedPlan(slug, c)
	oversize := strings.TrimSpace(printable(os.Getenv("OVERSIZE"), ""))
	if p.size() == 0 {
		refuse("the merge", "plans/"+slug+".md states no size", "have the owner amend the plan on main", "owner")
	}
	if added, _ := lines(fork, orig); added > 2*p.size() && oversize == "" {
		refuse("the merge", fmt.Sprintf("plan/%s adds %d lines, over twice its size: %d", slug, added, p.size()),
			"split the plan, or merge anyway with OVERSIZE=<reason>", "owner")
	}
	// Checked before anything of the branch runs, and before a rebase could drop a merge commit.
	checkCommits(slug, p, fork+".."+orig)
	tip := orig
	// Verification ran against the branch's base; when main has moved it proves nothing about the
	// combined code.
	if fork != base {
		tip = rebaseAndVerify(slug, p, base, orig)
		checkCommits(slug, p, base+".."+tip)
	}
	added, body := card(slug, tip, base, note)
	if strings.TrimSpace(body) == "" {
		refuse("the note", "'"+note+"' is empty", "pass the reviewer's note as a Markdown file", "you")
	} else if scissors.MatchString(body) {
		refuse("the note", "'"+note+"' holds a scissors line, which would hide the done commit's trailers", "remove that line from the note", "you")
	}
	if token := tip[:12]; c.Autonomy["merge"] == "owner" {
		if confirm := os.Getenv("CONFIRM"); confirm != "" {
			if len(confirm) < 12 || !strings.HasPrefix(tip, confirm) {
				refuse("the merge", "CONFIRM='"+confirm+"' does not match "+token+", so nothing was done",
					"check the listing above, then re-run with CONFIRM="+token, "owner")
			}
		} else if tty, err := os.Open("/dev/tty"); err == nil {
			fmt.Fprintf(os.Stderr, "Fast-forward main to plan/%s? [y/N] ", slug)
			answer, _ := bufio.NewReader(tty).ReadString('\n')
			tty.Close()
			if strings.TrimSpace(answer) != "y" {
				refuse("the merge", "it was not confirmed, so nothing was done", "run it again and answer y", "owner")
			}
		} else {
			refuse("the merge", "there is no terminal to confirm on", "re-run with CONFIRM="+token, "owner")
		}
	}
	if strings.TrimSpace(must("rev-parse", "--verify", mainRef+"^{commit}")) != base {
		refuse("the merge", "main moved after the card was printed, so nothing was done", "koryph merge "+slug+" <NOTE> again", "owner")
	}
	// The confirmed commit, not whatever the branch points at by now.
	must("merge", "--quiet", "--ff-only", tip)
	message := fmt.Sprintf("docs(plans): mark %s done\n\n%s\n\nAdded: %d\nSize: %d\n", slug, body, added, p.size())
	if oversize != "" {
		message += "Oversize: " + oversize + "\n"
	}
	commitStatus("merge", slug, "done", message, key, base, p.Files, c)
	// main holds rebased copies, so git calls the branch unmerged. A branch checked out, or moved
	// since it was read (commits nobody confirmed), stays.
	ref := "refs/heads/plan/" + slug
	code = 1
	if strings.TrimSpace(must("for-each-ref", "--format=%(worktreepath)", ref)) == "" {
		_, code = git("update-ref", "-d", ref, orig)
	}
	if code != 0 {
		fmt.Printf("plan/%s is checked out or has moved; remove it when done: git branch -D plan/%s\n", slug, slug)
	}
	fmt.Println("merged. Push when ready: koryph push")
}

// Every commit lands on main, not only the net diff; git am runs no pre-commit, so authors too.
func checkCommits(slug string, p plan, rng string) {
	checkPlan(slug, p, strings.FieldsFunc(must("log", "--format=", "--name-only", "-z", "--no-renames", rng), func(r rune) bool { return r == 0 }))
	emails := strings.Split(must("log", "--format=%ae", rng), "\n")
	for _, email := range emails[:len(emails)-1] { // an empty address is a record too
		requireAuthor(email)
	}
	if must("rev-list", "--merges", rng) != "" {
		refuse("the merge", "plan/"+slug+" contains merge commits", "rebase it onto main", "owner")
	}
}

func rebaseAndVerify(slug string, p plan, base, tip string) string {
	commands, isList := p.Verify.([]any)
	if !isList || slices.ContainsFunc(commands, func(c any) bool { _, isString := c.(string); return !isString }) {
		refuse("the merge", "verify: in plans/"+slug+".md on main is not a list of commands", "list each command as one string", "owner")
	}
	wt, err := os.MkdirTemp("", "koryph-merge")
	if err != nil {
		fail("cannot make a temporary directory: %v", err)
	}
	defer os.RemoveAll(wt)
	must("worktree", "add", "--quiet", "--detach", wt, tip)
	defer must("worktree", "remove", "--force", wt)
	// Author dates make the rebased ids reproducible.
	if _, code := git("-C", wt, "rebase", "--quiet", "--committer-date-is-author-date", base); code != 0 {
		refuse("the merge", "plan/"+slug+" conflicts with main", "resolve it on the branch, then koryph merge "+slug+" <NOTE> again", "owner")
	}
	// Read before any command runs: a commit a verify command makes is not what was verified.
	rebased := strings.TrimSpace(must("-C", wt, "rev-parse", "HEAD"))
	for _, command := range commands {
		fmt.Println("verify: " + command.(string))
		cmd := exec.Command("sh", "-c", command.(string))
		// As the owner would type it: the merge's own settings, CONFIRM above all, stay out.
		cmd.Dir, cmd.Stdout, cmd.Stderr = wt, os.Stdout, os.Stderr
		cmd.Env = slices.DeleteFunc(os.Environ(), func(v string) bool {
			return strings.HasPrefix(v, "CONFIRM=") || strings.HasPrefix(v, "OVERSIZE=")
		})
		var exit *exec.ExitError
		if err := cmd.Run(); errors.As(err, &exit) {
			refuse("the merge", fmt.Sprintf("verify command '%s' failed with exit status %d (output above), so main is unchanged", command, exit.ExitCode()),
				"have plan/"+slug+" fixed, then koryph merge "+slug+" <NOTE> again", "owner")
		} else if err != nil {
			fail("cannot run verify command '%s': %v", command, err)
		}
	}
	return rebased
}
