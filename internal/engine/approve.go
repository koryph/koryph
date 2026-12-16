// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package engine holds koryph's guards and workflow steps.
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

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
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
		return report.Run(name, func() { approve(args[0]) }), true
	case "review", "merge":
		args = append(args, "", "")
		if args[1] != "" {
			args[1], _ = filepath.Abs(args[1])
		}
		step := map[string]func(slug, note string){"review": review, "merge": merge}[name]
		return report.Run(name, func() { step(args[0], args[1]) }), true
	case "fmt":
		for i := range args {
			args[i], _ = filepath.Abs(args[i])
		}
		return report.Run(name, func() { fmtFiles(args) }), true
	case "lint":
		return report.Run(name, lint), true
	case "status":
		return report.Run(name, status), true
	case "push":
		return report.Run(name, push), true
	case "outdated":
		return report.Run(name, checkRelease), true
	case "stats":
		return statsCommand(args), true
	case "upgrade":
		// Joined, an extra argument is refused as a version.
		return report.Run(name, func() { upgrade(strings.Join(args, " ")) }), true
	case "release":
		if len(args) > 0 && args[0] == "next" {
			return report.Run(name, func() { releaseNext(strings.Join(args[1:], " ")) }), true
		}
		// Joined, a missing or extra argument is refused as a version.
		return report.Run(name, func() { release(strings.Join(args, " ")) }), true
	case "diff":
		if len(args) > 1 || len(args) == 1 && strings.HasPrefix(args[0], "-") {
			return usage(name), true
		}
		code := 0
		status := report.Run(name, func() { code = diff(strings.Join(args, " ")) })
		return cmp.Or(status, code), true
	case "doctor":
		return doctor(), true
	case "setup":
		return report.Run(name, func() { installHooks(args); configureOrca(userSettings()) }), true
	case "enter":
		report.Run(name, enter)
		return 0, true
	case "remote":
		a, code := append(args, "", "", ""), 0
		status := report.Run(name, func() { code = remote(a[0], cmp.Or(a[1], "auto"), cmp.Or(a[2], "any")) })
		return cmp.Or(status, code), true
	case "job":
		if len(args) == 0 {
			return report.Run(name, listJobs), true
		}
		code := 0
		status := report.Run(name, func() { code = runJob(args[0], args[1:]) })
		return cmp.Or(status, code), true
	case "role", "brief":
		return report.Run(name, func() { role(name, args) }), true
	case "hosts":
		return report.Run(name, func() {
			file, _ := places()
			for _, line := range pool(file) {
				fmt.Println(line)
			}
		}), true
	case "host":
		a := append(args, "", "")
		return report.Run(name, func() { setHost(a[0], a[1]) }), true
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

func approve(slug string) {
	c := ksettings.Load()
	requireSlug("the approval", slug)
	file := "plans/" + slug + ".md"
	git.RequireCleanMain("the approval")
	// On main, not only on disk: the reset below would delete an untracked draft.
	text, ok := git.OnMain(file)
	if !ok {
		report.Refuse(
			"the approval",
			"there is no "+file+" on "+git.MainBranch(),
			"commit the plan on "+git.MainBranch()+" first",
			"owner",
		)
	}
	p := readPlan(slug)
	if p.Status == "approved" {
		report.Refuse("the approval", file+" on "+git.MainBranch()+" already has status: approved",
			"to change the plan, edit it with status: draft, commit it, then koryph approve "+slug, "owner")
	}
	if p.size() == 0 {
		report.Refuse(
			"the approval",
			file+" states no size: a positive number of added lines",
			"add size: to its front matter",
			"owner",
		)
	}
	// merge runs verify: only as such a list, so a plan approved with another shape is refused after the work.
	if !p.listed() {
		report.Refuse(
			"the approval",
			file+"'s verify: is not a list of commands, each one string",
			"write it as a list of strings (verify: [] for none), quoting an entry that holds ': ', "+
				"and commit it on "+git.MainBranch(),
			"owner",
		)
	}
	key := git.SigningKey("the approval")
	front, _, _ := strings.Cut(text, "\n---\n")
	if len(statusLine.FindAllString(front, -1)) != 1 {
		report.Refuse(
			"the approval",
			file+" has no single status: line in its front matter",
			"correct the plan on "+git.MainBranch(),
			"owner",
		)
	}
	commitStatus("approve", slug, "approved", "docs(plans): approve "+slug, key, git.MainID, p.Files, c, false)
	fmt.Println("approved: " + file + " (signed)")
}

var statusLine = regexp.MustCompile(`(?m)^status:.*$`)
var doneRecord = regexp.MustCompile(`(?m)^(\S+) docs\(plans\): mark (.+) done$`)

// commitStatus sets the status: line of plans/<slug>.md to status in a commit on main signed with
// key, and refuses unless the signature counts for step. Whatever stops it resets main to reset.
func commitStatus(step, slug, status, message, key, reset string, files []string, c ksettings.Config, oversize bool) {
	file := "plans/" + slug + ".md"
	defer func() {
		if r := recover(); r != nil {
			git.Must("reset", "-q", "--hard", reset)
			if s, isStop := r.(report.Stop); isStop && s.Status == report.Refused {
				fmt.Fprintln(os.Stderr, "koryph "+step+": "+s.Msg)
				report.Refuse(
					file,
					"the signature does not verify against trust/approvers on "+git.MainBranch()+", so "+
						git.MainBranch()+" is unchanged",
					"sign with a key listed there",
					"owner",
				)
			}
			panic(r)
		}
	}()
	text := git.Must("show", "HEAD:"+file)
	front, _, _ := strings.Cut(text, "\n---\n")
	if err := os.WriteFile(
		file,
		[]byte(statusLine.ReplaceAllString(front, "status: "+status)+text[len(front):]),
		0o644,
	); err != nil {
		report.Fail("cannot write %s: %v", file, err)
	}
	signed := func(args ...string) {
		cmd := exec.Command(
			"git",
			append([]string{"-c", "gpg.format=ssh", "-c", "user.signingkey=" + key, "commit", "-S", "-q"}, args...)...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			report.Fail(
				"the signed commit setting %s to %s failed (%v), so %s is unchanged",
				file,
				status,
				err,
				git.MainBranch(),
			)
		}
	}
	signed("-m", message, "--", file)
	// A signature git does not verify against the approvers alone is a delegate's; requireSigned
	// decides whether it counts.
	if approvers, _ := git.OnMain("trust/approvers"); !git.SignedBy("HEAD", approvers) {
		signed("--amend", "--no-edit", "--trailer", "Delegated: "+step)
	}
	// Against the trust lists main had before: a merged plan must not vouch for its own done commit.
	requireSigned(step, slug, strings.TrimSpace(git.Must("rev-parse", "HEAD")), files, c, oversize)
}

func status() {
	ksettings.Load()
	for _, slug := range planSlugs() {
		fmt.Printf("%-10s plans/%s.md\n", readPlan(slug).Status, slug)
	}
}
