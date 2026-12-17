// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package engine holds koryph's guards and workflow steps.
package engine

import (
	"cmp"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/koryph/koryph/internal/format"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/job"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/release"
	"github.com/koryph/koryph/internal/report"
	kroles "github.com/koryph/koryph/internal/roles"
	ksettings "github.com/koryph/koryph/internal/settings"
	ksetup "github.com/koryph/koryph/internal/setup"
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
	"skill fetch SOURCE PATH [REF]",
	"skill fetch NAME",
	"skill apply",
	"stats [--json]",
}

// Build is what main gives every command: the embedded files, the version and a piece of the filtered source's
// store-path hash, koryph's repository address, and the running version in a build from a commit, empty in a
// development build.
type Build struct {
	Assets                     fs.FS
	Stamp, Repository, Release string
}

// Command runs koryph command name, writing to stdout and stderr, and returns its exit status, or false when there is
// no such command.
func Command(name string, args []string, b Build, stdout, stderr io.Writer) (int, bool) {
	if !slices.ContainsFunc(Usage, func(line string) bool { return strings.Fields(line)[0] == name }) {
		return 0, false
	}
	dir, _ := os.Getwd()
	key, oversize := os.Getenv("PLAN_SIGNING_KEY"), os.Getenv("OVERSIZE")
	user := filepath.Join(cmp.Or(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(os.Getenv("HOME"), ".config")), "koryph")
	o := report.IO{Out: stdout, Err: stderr, Confirm: os.Getenv("CONFIRM")}
	// run runs body as the command, on the repository dir is in.
	run := func(body func(r *git.Repo)) int { return report.Run(o, name, func() { body(git.Open(dir, key)) }) }
	// abs is p made absolute against dir, as filepath.Abs does against the working directory.
	abs := func(p string) string {
		if filepath.IsAbs(p) {
			return filepath.Clean(p)
		}
		return filepath.Join(dir, p)
	}
	switch name {
	case "approve":
		if len(args) != 1 || strings.HasPrefix(args[0], "-") {
			return usage(o, name), true
		}
		return run(func(r *git.Repo) { approve(r, o, args[0]) }), true
	case "review", "merge":
		args = append(args, "", "")
		if args[1] != "" {
			args[1] = abs(args[1])
		}
		if name == "review" {
			return run(func(r *git.Repo) { review(r, o, b.Assets, user, args[0], args[1]) }), true
		}
		return run(func(r *git.Repo) { merge(r, o, b.Assets, b.Stamp, user, oversize, args[0], args[1]) }), true
	case "fmt":
		for i := range args {
			args[i] = abs(args[i])
		}
		return run(func(r *git.Repo) { format.Files(r, o, args) }), true
	case "lint":
		return run(func(r *git.Repo) { format.Lint(r, o) }), true
	case "status":
		return run(func(r *git.Repo) { status(r, o) }), true
	case "push":
		return run(func(r *git.Repo) { push(r, o) }), true
	case "outdated":
		return run(func(r *git.Repo) { release.Check(r, o, b.Repository, b.Release) }), true
	case "stats":
		return release.Stats(o, b.Stamp, b.Repository, b.Release, args, run), true
	case "upgrade":
		// Joined, an extra argument is refused as a version.
		return run(func(r *git.Repo) { release.Upgrade(r, o, b.Repository, strings.Join(args, " ")) }), true
	case "skill":
		switch {
		case len(args) >= 2 && len(args) <= 4 && args[0] == "fetch":
			return run(func(r *git.Repo) { skillFetch(r, o, args[1:]) }), true
		case len(args) == 1 && args[0] == "apply":
			return run(func(r *git.Repo) { skillApply(r, o) }), true
		}
		return usage(o, name), true
	case "release":
		if len(args) > 0 && args[0] == "next" {
			return run(func(r *git.Repo) { release.Next(r, o, strings.Join(args[1:], " ")) }), true
		}
		// Joined, a missing or extra argument is refused as a version.
		return run(func(r *git.Repo) { release.Run(r, o, strings.Join(args, " ")) }), true
	case "diff":
		if len(args) > 1 || len(args) == 1 && strings.HasPrefix(args[0], "-") {
			return usage(o, name), true
		}
		code := 0
		status := run(func(r *git.Repo) { code = diff(r, o, strings.Join(args, " ")) })
		return cmp.Or(status, code), true
	case "doctor":
		return doctor(git.Open(dir, key), o, b.Assets, b.Stamp, user), true
	case "setup":
		return run(func(r *git.Repo) {
			ksetup.InstallHooks(r, o, args)
			configureOrca(o, kroles.UserSettings(user, b.Assets))
		}), true
	case "enter":
		run(func(r *git.Repo) { ksetup.Enter(r, o, b.Assets, b.Stamp) })
		return 0, true
	case "remote":
		a, code := append(args, "", "", ""), 0
		status := run(func(r *git.Repo) {
			code = job.Remote(r, o, user, syscall.Flock, a[0], cmp.Or(a[1], "auto"), cmp.Or(a[2], "any"))
		})
		return cmp.Or(status, code), true
	case "job":
		if len(args) == 0 {
			return run(func(r *git.Repo) { job.List(r, o) }), true
		}
		code := 0
		status := run(func(r *git.Repo) { code = job.Run(r, o, args[0], args[1:]) })
		return cmp.Or(status, code), true
	case "role", "brief":
		return run(func(r *git.Repo) { kroles.Run(r, o, b.Assets, user, name, args) }), true
	case "hosts":
		return run(func(*git.Repo) {
			file, _ := job.Places(user)
			for _, line := range job.Pool(file) {
				fmt.Fprintln(o.Out, line)
			}
		}), true
	case "host":
		a := append(args, "", "")
		return run(func(*git.Repo) { job.SetHost(o, user, syscall.Flock, a[0], a[1]) }), true
	}
	return 0, false
}

// usage prints the lines of Usage that name command on standard error and returns 2, the status
// of a usage error.
func usage(o report.IO, command string) int {
	for _, line := range Usage {
		if strings.Fields(line)[0] == command {
			fmt.Fprintln(o.Err, "usage: koryph "+line)
		}
	}
	return 2
}

func approve(r *git.Repo, o report.IO, slug string) {
	c := ksettings.Load(r)
	plan.RequireSlug("the approval", slug)
	file := "plans/" + slug + ".md"
	r.RequireCleanMain("the approval")
	// On main, not only on disk: the reset below would delete an untracked draft.
	text, ok := r.OnMain(file)
	if !ok {
		report.Refuse(
			"the approval",
			"there is no "+file+" on "+r.Main,
			"commit the plan on "+r.Main+" first",
			"owner",
		)
	}
	p := plan.Read(r, slug)
	if p.Status == "approved" {
		report.Refuse("the approval", file+" on "+r.Main+" already has status: approved",
			"to change the plan, edit it with status: draft, commit it, then koryph approve "+slug, "owner")
	}
	if p.Target() == 0 {
		report.Refuse(
			"the approval",
			file+" states no size: a positive number of added lines",
			"add size: to its front matter",
			"owner",
		)
	}
	// merge runs verify: only as such a list, so a plan approved with another shape is refused after the work.
	if !p.Listed() {
		report.Refuse(
			"the approval",
			file+"'s verify: is not a list of commands, each one string",
			"write it as a list of strings (verify: [] for none), quoting an entry that holds ': ', "+
				"and commit it on "+r.Main,
			"owner",
		)
	}
	checkPins(r, "the approval", file, p)
	key := r.SigningKey("the approval")
	front, _, _ := strings.Cut(text, "\n---\n")
	if len(statusLine.FindAllString(front, -1)) != 1 {
		report.Refuse(
			"the approval",
			file+" has no single status: line in its front matter",
			"correct the plan on "+r.Main,
			"owner",
		)
	}
	commitStatus(r, o, "approve", slug, "approved", "docs(plans): approve "+slug, key, r.MainID, p.Files, c, false)
	fmt.Fprintln(o.Out, "approved: "+file+" (signed)")
}

var statusLine = regexp.MustCompile(`(?m)^status:.*$`)

// commitStatus sets the status: line of plans/<slug>.md to status in a commit on main signed with
// key, and refuses unless the signature counts for step. Whatever stops it resets main to reset.
func commitStatus(
	r *git.Repo,
	o report.IO,
	step, slug, status, message, key, reset string,
	files []string,
	c ksettings.Config,
	oversize bool,
) {
	file := "plans/" + slug + ".md"
	defer func() {
		if stopped := recover(); stopped != nil {
			r.Must("reset", "-q", "--hard", reset)
			if s, isStop := stopped.(report.Stop); isStop && s.Status == report.Refused {
				fmt.Fprintln(o.Err, "koryph "+step+": "+s.Msg)
				report.Refuse(
					file,
					"the signature does not verify against trust/approvers on "+r.Main+", so "+
						r.Main+" is unchanged",
					"sign with a key listed there",
					"owner",
				)
			}
			panic(stopped)
		}
	}()
	text := r.Must("show", "HEAD:"+file)
	front, _, _ := strings.Cut(text, "\n---\n")
	if err := os.WriteFile(
		filepath.Join(r.Top, file),
		[]byte(statusLine.ReplaceAllString(front, "status: "+status)+text[len(front):]),
		0o644,
	); err != nil {
		report.Fail("cannot write %s: %v", file, err)
	}
	signed := func(args ...string) {
		cmd := exec.Command(
			"git",
			append([]string{"-c", "gpg.format=ssh", "-c", "user.signingkey=" + key, "commit", "-S", "-q"}, args...)...)
		cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = r.Top, os.Stdin, o.Out, o.Err
		if err := cmd.Run(); err != nil {
			report.Fail(
				"the signed commit setting %s to %s failed (%v), so %s is unchanged",
				file,
				status,
				err,
				r.Main,
			)
		}
	}
	signed("-m", message, "--", file)
	// A signature git does not verify against the approvers alone is a delegate's; requireSigned
	// decides whether it counts.
	if approvers, _ := r.OnMain("trust/approvers"); !r.SignedBy("HEAD", approvers) {
		signed("--amend", "--no-edit", "--trailer", "Delegated: "+step)
	}
	// Against the trust lists main had before: a merged plan must not vouch for its own done commit.
	plan.RequireSigned(r, step, slug, strings.TrimSpace(r.Must("rev-parse", "HEAD")), files, c, oversize)
}

func status(r *git.Repo, o report.IO) {
	ksettings.Load(r)
	for _, slug := range plan.Slugs(r) {
		fmt.Fprintf(o.Out, "%-10s plans/%s.md\n", plan.Read(r, slug).Status, slug)
	}
}
