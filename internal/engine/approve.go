// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

// Command runs koryph command name and returns its exit status, or false when there is no such command.
func Command(name string, args []string) (int, bool) {
	commands := map[string]func(){
		// Joined, a missing or extra argument is refused as a plan name.
		"approve": func() { approve(strings.Join(args, " ")) },
		"status":  status,
	}
	body, ok := commands[name]
	if !ok {
		return 0, false
	}
	return run(name, body), true
}

// requireCleanMain: the owner's commands run on main with no change to a tracked file.
func requireCleanMain(what string) {
	if b := branch(); b != "main" {
		refuse(what, "the checkout is on '"+b+"', not main", "git switch main", "owner")
	}
	// Both status columns count: a staged edit the working tree undoes is a change too.
	var changed []string
	for _, e := range strings.Split(must("status", "--porcelain=v1", "-z", "--untracked-files=no", "--no-renames"), "\x00") {
		if e != "" {
			changed = append(changed, e[3:])
		}
	}
	if len(changed) > 0 {
		refuse(what, "the working tree has changes in "+strings.Join(changed, ", "), "commit or stash them", "owner")
	}
	// A stopped git am stays on main with a clean tree.
	if _, err := os.Stat(strings.TrimSpace(must("rev-parse", "--git-path", "rebase-apply/applying"))); err == nil {
		refuse(what, "a git am is in progress", "finish it (git am --continue) or abort it (git am --abort)", "owner")
	}
}

// approve sets the plan's status to approved in a commit signed by the owner's or a delegate's key.
func approve(slug string) {
	c := loadConfig()
	requireSlug("the approval", slug)
	key := os.Getenv("PLAN_SIGNING_KEY")
	if key == "" {
		out, _ := git("config", "--get", "user.signingkey")
		key = strings.TrimSpace(out)
	}
	if rest, ok := strings.CutPrefix(key, "~"); ok {
		key = os.Getenv("HOME") + rest
	}
	file := "plans/" + slug + ".md"
	// A clean tree, so the signed commit approves nothing but the plan.
	requireCleanMain("the approval")
	// On main, not only on disk: the reset below would delete an untracked draft.
	text, ok := onMain(file)
	if !ok {
		refuse("the approval", "there is no "+file+" on main", "commit the plan on main first", "owner")
	}
	if readPlan(slug).Size <= 0 {
		refuse("the approval", file+" states no size: a positive number of added lines", "add size: to its front matter", "owner")
	}
	if f, err := os.Open(key); err != nil {
		refuse("the approval", "there is no readable signing key", "set user.signingkey in this repository (or PLAN_SIGNING_KEY)", "owner")
	} else {
		f.Close()
	}
	// Only the status line changes: a YAML round trip would reorder or reflow the plan.
	front, _, _ := strings.Cut(text, "\n---\n")
	line := regexp.MustCompile(`(?m)^status:.*$`)
	if len(line.FindAllString(front, -1)) != 1 {
		refuse("the approval", file+" has no single status: line in its front matter", "correct the plan on main", "owner")
	}
	if err := os.WriteFile(file, []byte(line.ReplaceAllString(front, "status: approved")+text[len(front):]), 0o644); err != nil {
		fail("cannot write %s: %v", file, err)
	}
	// A key that is not an approver's signs as a delegate; the check below decides whether it counts.
	pub, err := exec.Command("ssh-keygen", "-y", "-f", key).Output()
	if err != nil {
		fail("cannot read the public key of %s: %v", key, err)
	}
	approvers, _ := onMain("trust/approvers")
	args := []string{"-c", "gpg.format=ssh", "-c", "user.signingkey=" + key, "commit", "-S", "-q", "-m", "docs(plans): approve " + slug}
	if !slices.ContainsFunc(strings.Split(approvers, "\n"), func(l string) bool {
		return !strings.HasPrefix(l, "#") && slices.Contains(strings.Fields(l), strings.Fields(string(pub))[1])
	}) {
		args = append(args, "--trailer", "Delegated: approve")
	}
	commit := exec.Command("git", append(args, "--", file)...)
	commit.Stdin, commit.Stdout, commit.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := commit.Run(); err != nil {
		fail("the signed commit failed: %v", err)
	}
	mainID = strings.TrimSpace(must("rev-parse", mainRef))
	defer func() {
		if r := recover(); r != nil {
			must("reset", "-q", "--hard", "HEAD~")
			s, isStop := r.(stop)
			if !isStop || s.status != refused {
				panic(r)
			}
			fmt.Fprintln(os.Stderr, "koryph approve: "+s.msg)
			refuse("the approval", "the signature does not verify against trust/approvers on main, so main is unchanged",
				"sign with a key listed there", "owner")
		}
	}()
	approvedPlan(slug, c)
	fmt.Println("approved: " + file + " (signed)")
}

// status prints each plan's status and path as committed on main.
func status() {
	loadConfig()
	for _, f := range strings.Split(must("ls-tree", "-z", "--name-only", mainID, "plans/"), "\x00") {
		if slug, ok := strings.CutSuffix(strings.TrimPrefix(f, "plans/"), ".md"); ok && slug != "README" {
			fmt.Printf("%-10s %s\n", readPlan(slug).Status, f)
		}
	}
}
