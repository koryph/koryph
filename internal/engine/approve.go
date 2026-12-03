// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Command runs koryph command name and returns its exit status, or false when there is no such command.
func Command(name string, args []string) (int, bool) {
	switch name {
	case "approve":
		// Joined, a missing or extra argument is refused as a plan name.
		return run(name, func() { approve(strings.Join(args, " ")) }), true
	case "review":
		args = append(args, "", "")
		if args[1] != "" {
			args[1], _ = filepath.Abs(args[1])
		}
		return run(name, func() { review(args[0], args[1]) }), true
	case "status":
		return run(name, status), true
	}
	return 0, false
}

func requireCleanMain(what string) {
	if b := branch(); b != "main" {
		refuse(what, "the checkout is on '"+b+"', not main", "git switch main", "owner")
	}
	// Both status columns count: a staged edit the working tree undoes is a change too.
	if changed := strings.TrimRight(must("status", "--porcelain=v1", "--untracked-files=no", "--no-renames"), "\n"); changed != "" {
		refuse(what, "the working tree has changes in "+strings.ReplaceAll(regexp.MustCompile(`(?m)^.. `).ReplaceAllString(changed, ""), "\n", ", "),
			"commit or stash them", "owner")
	}
	if _, err := os.Stat(strings.TrimSpace(must("rev-parse", "--git-path", "rebase-apply/applying"))); err == nil {
		refuse(what, "a git am is in progress", "finish it (git am --continue) or abort it (git am --abort)", "owner")
	}
}

func approve(slug string) {
	c := loadConfig()
	requireSlug("the approval", slug)
	out, _ := git("config", "--get", "user.signingkey")
	key := regexp.MustCompile(`^~`).ReplaceAllLiteralString(cmp.Or(os.Getenv("PLAN_SIGNING_KEY"), strings.TrimSpace(out)), os.Getenv("HOME"))
	file := "plans/" + slug + ".md"
	requireCleanMain("the approval")
	// On main, not only on disk: the reset below would delete an untracked draft.
	text, ok := onMain(file)
	if !ok {
		refuse("the approval", "there is no "+file+" on main", "commit the plan on main first", "owner")
	}
	if !regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(readPlan(slug).Size) {
		refuse("the approval", file+" states no size: a positive number of added lines", "add size: to its front matter", "owner")
	}
	if _, err := os.ReadFile(key); err != nil {
		refuse("the approval", "there is no readable signing key", "set user.signingkey in this repository (or PLAN_SIGNING_KEY)", "owner")
	}
	front, _, _ := strings.Cut(text, "\n---\n")
	line := regexp.MustCompile(`(?m)^status:.*$`)
	if len(line.FindAllString(front, -1)) != 1 {
		refuse("the approval", file+" has no single status: line in its front matter", "correct the plan on main", "owner")
	}
	defer func(base string) {
		if r := recover(); r != nil {
			must("reset", "-q", "--hard", base)
			if s, isStop := r.(stop); isStop && s.status == refused {
				fmt.Fprintln(os.Stderr, "koryph approve: "+s.msg)
				refuse("the approval", "the signature does not verify against trust/approvers on main, so main is unchanged",
					"sign with a key listed there", "owner")
			}
			panic(r)
		}
	}(mainID)
	if err := os.WriteFile(file, []byte(line.ReplaceAllString(front, "status: approved")+text[len(front):]), 0o644); err != nil {
		fail("cannot write %s: %v", file, err)
	}
	signed := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-c", "gpg.format=ssh", "-c", "user.signingkey=" + key, "commit", "-S", "-q"}, args...)...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			fail("the signed commit failed: %v", err)
		}
	}
	signed("-m", "docs(plans): approve "+slug, "--", file)
	// A signature git does not verify against the approvers alone is a delegate's; approvedPlan decides whether it counts.
	if approvers, _ := onMain("trust/approvers"); !signedBy("HEAD", approvers) {
		signed("--amend", "--no-edit", "--trailer", "Delegated: approve")
	}
	mainID = strings.TrimSpace(must("rev-parse", mainRef))
	approvedPlan(slug, c)
	fmt.Println("approved: " + file + " (signed)")
}

func status() {
	loadConfig()
	for _, f := range strings.Split(must("ls-tree", "-z", "--name-only", mainID, "plans/"), "\x00") {
		if slug, ok := strings.CutSuffix(strings.TrimPrefix(f, "plans/"), ".md"); ok && slug != "README" {
			fmt.Printf("%-10s %s\n", readPlan(slug).Status, f)
		}
	}
}
