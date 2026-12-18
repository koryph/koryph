// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package cli holds koryph's dispatch: the usage text and the switch that runs each command and git hook main names.
package cli

import (
	"cmp"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/koryph/koryph/internal/doctor"
	"github.com/koryph/koryph/internal/format"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/job"
	"github.com/koryph/koryph/internal/release"
	"github.com/koryph/koryph/internal/report"
	kroles "github.com/koryph/koryph/internal/roles"
	ksetup "github.com/koryph/koryph/internal/setup"
	"github.com/koryph/koryph/internal/workflow"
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
	run := func(body func(r *git.Repo) error) int {
		return report.Run(o, name, func() error { return body(git.Open(dir, key)) })
	}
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
		return run(func(r *git.Repo) error { return workflow.Approve(r, o, args[0]) }), true
	case "review", "merge":
		args = append(args, "", "")
		if args[1] != "" {
			args[1] = abs(args[1])
		}
		if name == "review" {
			return run(func(r *git.Repo) error { return workflow.Review(r, o, b.Assets, user, args[0], args[1]) }), true
		}
		return run(func(r *git.Repo) error {
			return workflow.Merge(r, o, b.Assets, b.Stamp, user, oversize, args[0], args[1])
		}), true
	case "fmt":
		for i := range args {
			args[i] = abs(args[i])
		}
		return run(func(r *git.Repo) error { return format.Files(r, o, args) }), true
	case "lint":
		return run(func(r *git.Repo) error { return format.Lint(r, o) }), true
	case "status":
		return run(func(r *git.Repo) error { return workflow.Status(r, o) }), true
	case "push":
		return run(func(r *git.Repo) error { return workflow.Push(r, o) }), true
	case "outdated":
		return run(func(r *git.Repo) error { return release.Check(r, o, b.Repository, b.Release) }), true
	case "stats":
		return release.Stats(o, b.Stamp, b.Repository, b.Release, args, run), true
	case "upgrade":
		// Joined, an extra argument is refused as a version.
		return run(func(r *git.Repo) error { return release.Upgrade(r, o, b.Repository, strings.Join(args, " ")) }), true
	case "skill":
		switch {
		case len(args) >= 2 && len(args) <= 4 && args[0] == "fetch":
			return run(func(r *git.Repo) error { return doctor.SkillFetch(r, o, args[1:]) }), true
		case len(args) == 1 && args[0] == "apply":
			return run(func(r *git.Repo) error { return doctor.SkillApply(r, o) }), true
		}
		return usage(o, name), true
	case "release":
		if len(args) > 0 && args[0] == "next" {
			return run(func(r *git.Repo) error { return release.Next(r, o, strings.Join(args[1:], " ")) }), true
		}
		// Joined, a missing or extra argument is refused as a version.
		return run(func(r *git.Repo) error { return release.Run(r, o, strings.Join(args, " ")) }), true
	case "diff":
		if len(args) > 1 || len(args) == 1 && strings.HasPrefix(args[0], "-") {
			return usage(o, name), true
		}
		code := 0
		status := run(func(r *git.Repo) (err error) {
			code, err = workflow.Diff(r, o, strings.Join(args, " "))
			return err
		})
		return cmp.Or(status, code), true
	case "doctor":
		return doctor.Run(git.Open(dir, key), o, b.Assets, b.Stamp, user), true
	case "setup":
		return run(func(r *git.Repo) error {
			if err := ksetup.InstallHooks(r, o, args); err != nil {
				return err
			}
			u, err := kroles.UserSettings(user, b.Assets)
			if err != nil {
				return err
			}
			return doctor.ConfigureOrca(o, u)
		}), true
	case "enter":
		run(func(r *git.Repo) error { return ksetup.Enter(r, o, b.Assets, b.Stamp) })
		return 0, true
	case "remote":
		a, code := append(args, "", "", ""), 0
		status := run(func(r *git.Repo) (err error) {
			code, err = job.Remote(r, o, user, syscall.Flock, a[0], cmp.Or(a[1], "auto"), cmp.Or(a[2], "any"))
			return err
		})
		return cmp.Or(status, code), true
	case "job":
		if len(args) == 0 {
			return run(func(r *git.Repo) error { return job.List(r, o) }), true
		}
		code := 0
		status := run(func(r *git.Repo) (err error) {
			code, err = job.Run(r, o, args[0], args[1:])
			return err
		})
		return cmp.Or(status, code), true
	case "role", "brief":
		return run(func(r *git.Repo) error { return kroles.Run(r, o, b.Assets, user, name, args) }), true
	case "hosts":
		return run(func(*git.Repo) error {
			file, _ := job.Places(user)
			pool, err := job.Pool(file)
			if err != nil {
				return err
			}
			for _, line := range pool {
				fmt.Fprintln(o.Out, line)
			}
			return nil
		}), true
	case "host":
		a := append(args, "", "")
		return run(func(*git.Repo) error { return job.SetHost(o, user, syscall.Flock, a[0], a[1]) }), true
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
