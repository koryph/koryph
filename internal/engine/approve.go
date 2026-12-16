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
	"slices"
	"strings"
)

// Usage is every engine command with its arguments, one per line; Command runs only the commands it lists.
var Usage = []string{
	"approve PLAN",
	"review PLAN [NOTE]",
	"merge PLAN NOTE",
	"diff [PLAN]",
	"status",
	"push",
	"fmt [FILE...]",
	"lint",
	"doctor",
	"setup [BRANCH]",
	"enter",
	"role ROLE [PLAN]",
	"brief ROLE [PLAN]",
	"remote TARGET [HOST] [PLATFORM]",
	"job [NAME LINE...]",
	"hosts",
	"host NAME on|off",
	"release VERSION",
	"release next [VERSION]",
	"outdated",
	"upgrade [VERSION]",
	"stats [--json]",
}

// Command runs koryph command name and returns its exit status, or false when there is no such command.
func Command(name string, args []string) (int, bool) {
	if !slices.ContainsFunc(Usage, func(line string) bool { return strings.Fields(line)[0] == name }) {
		return 0, false
	}
	switch name {
	case "approve":
		if len(args) != 1 || strings.HasPrefix(args[0], "-") {
			return usage(name), true
		}
		return run(name, func() { approve(args[0]) }), true
	case "review", "merge":
		args = append(args, "", "")
		if args[1] != "" {
			args[1], _ = filepath.Abs(args[1])
		}
		step := map[string]func(slug, note string){"review": review, "merge": merge}[name]
		return run(name, func() { step(args[0], args[1]) }), true
	case "fmt":
		for i := range args {
			args[i], _ = filepath.Abs(args[i])
		}
		return run(name, func() { fmtFiles(args) }), true
	case "lint":
		return run(name, lint), true
	case "status":
		return run(name, status), true
	case "push":
		return run(name, push), true
	case "outdated":
		return run(name, checkRelease), true
	case "stats":
		return statsCommand(args), true
	case "upgrade":
		// Joined, an extra argument is refused as a version.
		return run(name, func() { upgrade(strings.Join(args, " ")) }), true
	case "release":
		if len(args) > 0 && args[0] == "next" {
			return run(name, func() { releaseNext(strings.Join(args[1:], " ")) }), true
		}
		// Joined, a missing or extra argument is refused as a version.
		return run(name, func() { release(strings.Join(args, " ")) }), true
	case "diff":
		if len(args) > 1 || len(args) == 1 && strings.HasPrefix(args[0], "-") {
			return usage(name), true
		}
		code := 0
		status := run(name, func() { code = diff(strings.Join(args, " ")) })
		return cmp.Or(status, code), true
	case "doctor":
		return doctor(), true
	case "setup":
		return run(name, func() { installHooks(args); configureOrca(userSettings()) }), true
	case "enter":
		run(name, enter)
		return 0, true
	case "remote":
		a, code := append(args, "", "", ""), 0
		status := run(name, func() { code = remote(a[0], cmp.Or(a[1], "auto"), cmp.Or(a[2], "any")) })
		return cmp.Or(status, code), true
	case "job":
		if len(args) == 0 {
			return run(name, listJobs), true
		}
		code := 0
		status := run(name, func() { code = runJob(args[0], args[1:]) })
		return cmp.Or(status, code), true
	case "role", "brief":
		return run(name, func() { role(name, args) }), true
	case "hosts":
		return run(name, func() {
			file, _ := places()
			for _, line := range pool(file) {
				fmt.Println(line)
			}
		}), true
	case "host":
		a := append(args, "", "")
		return run(name, func() { setHost(a[0], a[1]) }), true
	}
	return 0, false
}

// usage prints the line of Usage that names command on standard error and returns 2, the status
// of a usage error.
func usage(command string) int {
	i := slices.IndexFunc(Usage, func(line string) bool { return strings.Fields(line)[0] == command })
	fmt.Fprintln(os.Stderr, "usage: koryph "+Usage[i])
	return 2
}

func requireCleanMain(what string) {
	if b := branch(); b != mainBranch() {
		refuse(what, "the checkout is on '"+b+"', not "+mainBranch(), "git switch "+mainBranch(), "owner")
	}
	// Both status columns count: a staged edit the working tree undoes is a change too.
	if changed := strings.TrimRight(
		must("status", "--porcelain=v1", "--untracked-files=no", "--no-renames"),
		"\n",
	); changed != "" {
		refuse(
			what,
			"the working tree has changes in "+strings.ReplaceAll(
				regexp.MustCompile(`(?m)^.. `).ReplaceAllString(changed, ""),
				"\n",
				", ",
			),
			"commit or stash them",
			"owner",
		)
	}
	if _, err := os.Stat(strings.TrimSpace(must("rev-parse", "--git-path", "rebase-apply/applying"))); err == nil {
		refuse(what, "a git am is in progress", "finish it (git am --continue) or abort it (git am --abort)", "owner")
	}
}

func approve(slug string) {
	c := loadConfig()
	requireSlug("the approval", slug)
	file := "plans/" + slug + ".md"
	requireCleanMain("the approval")
	// On main, not only on disk: the reset below would delete an untracked draft.
	text, ok := onMain(file)
	if !ok {
		refuse("the approval", "there is no "+file+" on "+mainBranch(), "commit the plan on "+mainBranch()+" first", "owner")
	}
	p := readPlan(slug)
	if p.Status == "approved" {
		refuse("the approval", file+" on "+mainBranch()+" already has status: approved",
			"to change the plan, edit it with status: draft, commit it, then koryph approve "+slug, "owner")
	}
	if p.size() == 0 {
		refuse(
			"the approval",
			file+" states no size: a positive number of added lines",
			"add size: to its front matter",
			"owner",
		)
	}
	// merge runs verify: only as such a list, so a plan approved with another shape is refused after the work.
	if !p.listed() {
		refuse(
			"the approval",
			file+"'s verify: is not a list of commands, each one string",
			"write it as a list of strings (verify: [] for none), quoting an entry that holds ': ', "+
				"and commit it on "+mainBranch(),
			"owner",
		)
	}
	key := signingKey("the approval")
	front, _, _ := strings.Cut(text, "\n---\n")
	if len(statusLine.FindAllString(front, -1)) != 1 {
		refuse(
			"the approval",
			file+" has no single status: line in its front matter",
			"correct the plan on "+mainBranch(),
			"owner",
		)
	}
	commitStatus("approve", slug, "approved", "docs(plans): approve "+slug, key, mainID, p.Files, c, false)
	fmt.Println("approved: " + file + " (signed)")
}

// signingKey is git's signing key, unless PLAN_SIGNING_KEY overrides it for this run.
func signingKey(what string) string {
	out, _ := git("config", "--get", "user.signingkey")
	key := regexp.MustCompile(`^~`).
		ReplaceAllLiteralString(cmp.Or(os.Getenv("PLAN_SIGNING_KEY"), strings.TrimSpace(out)), os.Getenv("HOME"))
	if _, err := os.ReadFile(key); err != nil {
		refuse(
			what,
			"there is no readable signing key",
			"set user.signingkey in this repository (or PLAN_SIGNING_KEY)",
			"owner",
		)
	}
	return key
}

var statusLine = regexp.MustCompile(`(?m)^status:.*$`)
var doneRecord = regexp.MustCompile(`(?m)^(\S+) docs\(plans\): mark (.+) done$`)

// commitStatus sets the status: line of plans/<slug>.md to status in a commit on main signed with
// key, and refuses unless the signature counts for step. Whatever stops it resets main to reset.
func commitStatus(step, slug, status, message, key, reset string, files []string, c config, oversize bool) {
	file := "plans/" + slug + ".md"
	defer func() {
		if r := recover(); r != nil {
			must("reset", "-q", "--hard", reset)
			if s, isStop := r.(stop); isStop && s.status == refused {
				fmt.Fprintln(os.Stderr, "koryph "+step+": "+s.msg)
				refuse(
					file,
					"the signature does not verify against trust/approvers on "+mainBranch()+", so "+mainBranch()+" is unchanged",
					"sign with a key listed there",
					"owner",
				)
			}
			panic(r)
		}
	}()
	text := must("show", "HEAD:"+file)
	front, _, _ := strings.Cut(text, "\n---\n")
	if err := os.WriteFile(
		file,
		[]byte(statusLine.ReplaceAllString(front, "status: "+status)+text[len(front):]),
		0o644,
	); err != nil {
		fail("cannot write %s: %v", file, err)
	}
	signed := func(args ...string) {
		cmd := exec.Command(
			"git",
			append([]string{"-c", "gpg.format=ssh", "-c", "user.signingkey=" + key, "commit", "-S", "-q"}, args...)...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			fail("the signed commit setting %s to %s failed (%v), so %s is unchanged", file, status, err, mainBranch())
		}
	}
	signed("-m", message, "--", file)
	// A signature git does not verify against the approvers alone is a delegate's; requireSigned
	// decides whether it counts.
	if approvers, _ := onMain("trust/approvers"); !signedBy("HEAD", approvers) {
		signed("--amend", "--no-edit", "--trailer", "Delegated: "+step)
	}
	// Against the trust lists main had before: a merged plan must not vouch for its own done commit.
	requireSigned(step, slug, strings.TrimSpace(must("rev-parse", "HEAD")), files, c, oversize)
}

func status() {
	loadConfig()
	for _, slug := range planSlugs() {
		fmt.Printf("%-10s plans/%s.md\n", readPlan(slug).Status, slug)
	}
}
