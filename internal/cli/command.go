// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package cli holds koryph's command line: the table of commands, the dispatch that runs them, their help and the
// shell completion.
package cli

import (
	"cmp"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/koryph/koryph/internal/doctor"
	"github.com/koryph/koryph/internal/format"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/job"
	"github.com/koryph/koryph/internal/release"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/roles"
	"github.com/koryph/koryph/internal/setup"
	"github.com/koryph/koryph/internal/workflow"
)

// Build is what main gives every command: the embedded files, the version and a piece of the filtered source's
// store-path hash, koryph's repository address, the running version in a build from a commit, empty in a
// development build, the text koryph version prints, the clock every duration koryph records is read from, the
// directories of the tools koryph's commands run, as PATH holds them, and the lookup of the user's system record.
type Build struct {
	Assets                              fs.FS
	Stamp, Repository, Release, Version string
	Now                                 func() time.Time
	Tools                               string
	User                                func() (*user.User, error)
}

// Command runs koryph with args, the words after its own name, writing to stdout and stderr, and returns its exit
// status.
func Command(args []string, b Build, stdout, stderr io.Writer) int {
	confirm, oversize, key := os.Getenv("CONFIRM"), os.Getenv("OVERSIZE"), os.Getenv("PLAN_SIGNING_KEY")
	user := filepath.Join(cmp.Or(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(os.Getenv("HOME"), ".config")), "koryph")
	o := report.IO{Out: stdout, Err: stderr, Confirm: confirm, Diagnostics: report.Diagnostics{
		Log: report.Logger(stderr, os.Getenv("KORYPH_DEBUG"), []string{confirm, oversize, key, keyTail(key), user}),
		Now: b.Now,
	}}
	if len(args) == 0 {
		fmt.Fprint(o.Out, commandList())
		return 0
	}
	c, ok := findCommand(args[0])
	if !ok {
		return usageError(o, commandList())
	}
	flags, operands, err := c.parse(args[1:])
	switch {
	case err != nil && len(c.flags) > 0:
		return usageError(o, fmt.Sprintf("koryph %s: %v. Next: koryph %s -h\n", c.name, err, c.name))
	case err != nil:
		return usageError(o, c.usage())
	}
	if flags["h"] {
		fmt.Fprint(o.Out, c.helpText())
		return 0
	}
	dir, _ := os.Getwd()
	return c.run(invocation{
		c:        c,
		args:     operands,
		flags:    flags,
		o:        o,
		b:        b,
		dir:      dir,
		user:     user,
		key:      key,
		oversize: oversize,
	})
}

// keyTail is the end every path koryph composes from key, PLAN_SIGNING_KEY's value, has: the composed path has a home
// directory or the repository's top in place of a ~, or of the ../ a relative key starts with.
func keyTail(key string) string {
	tail := filepath.Clean(strings.TrimPrefix(key, "~"))
	for strings.HasPrefix(tail, "../") {
		tail = tail[len("../"):]
	}
	if tail == "." {
		return ""
	}
	return tail
}

// usageError prints text, a command's usage, the command list or the line naming a word that is no flag, on standard
// error and returns 2, the status of a usage error.
func usageError(o report.IO, text string) int {
	fmt.Fprint(o.Err, text)
	return 2
}

// parse splits words, those after the command's name, into the flags given, by name, and the operands. It checks
// every word starting with - before the first operand, and its error names one that is neither -h nor a flag spelt as
// the command's help spells it: package flag alone would also take -json, --json=true and --.
func (c command) parse(words []string) (flags map[string]bool, operands []string, err error) {
	set := flag.NewFlagSet(c.name, flag.ContinueOnError)
	set.SetOutput(io.Discard)
	set.Bool("h", false, "print the command's help")
	spellings := []string{"-h"}
	for _, f := range c.flags {
		set.Bool(strings.TrimLeft(f.spelling, "-"), false, f.meaning)
		spellings = append(spellings, f.spelling)
	}
	for _, word := range words {
		if !strings.HasPrefix(word, "-") {
			break
		}
		if !slices.Contains(spellings, word) {
			return nil, nil, fmt.Errorf("%s is not a flag of %s", word, c.name)
		}
	}
	if c.raw && len(words) > 0 && words[0] != "-h" {
		return nil, words, nil
	}
	if err := set.Parse(words); err != nil {
		return nil, nil, err
	}
	flags = map[string]bool{}
	set.Visit(func(f *flag.Flag) { flags[f.Name] = true })
	return flags, set.Args(), nil
}

// onRepo runs body as the command, on the repository the working directory is in.
func (in invocation) onRepo(body func(r *git.Repo) error) int {
	return report.Run(in.o, in.c.name, func() error { return body(git.Open(in.dir, in.key, in.o.Diagnostics)) })
}

// withChild runs body as onRepo does, for a command that ends with the status of the child body ran.
func (in invocation) withChild(body func(r *git.Repo) (int, error)) int {
	child := 0
	status := in.onRepo(func(r *git.Repo) (err error) {
		child, err = body(r)
		return err
	})
	return cmp.Or(status, child)
}

// operand is the operand at place i, from 0; empty when it is missing.
func (in invocation) operand(i int) string {
	if i < len(in.args) {
		return in.args[i]
	}
	return ""
}

// abs is path made absolute against the working directory.
func (in invocation) abs(path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(in.dir, path)
}

// note is the second operand, the reviewer's note, made absolute; empty when it is missing.
func (in invocation) note() string {
	if note := in.operand(1); note != "" {
		return in.abs(note)
	}
	return ""
}

func runVersion(in invocation) int {
	fmt.Fprint(in.o.Out, in.b.Version)
	return 0
}

func runApprove(in invocation) int {
	if len(in.args) != 1 {
		return usageError(in.o, in.c.usage())
	}
	return in.onRepo(func(r *git.Repo) error { return workflow.Approve(r, in.o, in.args[0]) })
}

func runReview(in invocation) int {
	return in.onRepo(func(r *git.Repo) error {
		return workflow.Review(r, in.o, in.b.Assets, in.user, in.operand(0), in.note())
	})
}

func runMerge(in invocation) int {
	return in.onRepo(func(r *git.Repo) error {
		return workflow.Merge(r, in.o, in.b.Assets, in.b.Stamp, in.user, in.oversize, in.operand(0), in.note())
	})
}

func runRebase(in invocation) int {
	if len(in.args) != 1 {
		return usageError(in.o, in.c.usage())
	}
	return in.onRepo(func(r *git.Repo) error { return workflow.Rebase(r, in.o, in.args[0], in.flags["abort"]) })
}

func runDiff(in invocation) int {
	if len(in.args) > 1 {
		return usageError(in.o, in.c.usage())
	}
	return in.withChild(func(r *git.Repo) (int, error) { return workflow.Diff(r, in.o, in.operand(0)) })
}

func runStatus(in invocation) int {
	return in.onRepo(func(r *git.Repo) error { return workflow.Status(r, in.o) })
}

func runPush(in invocation) int {
	return in.onRepo(func(r *git.Repo) error { return workflow.Push(r, in.o) })
}

func runFmt(in invocation) int {
	files := make([]string, len(in.args))
	for i, file := range in.args {
		files[i] = in.abs(file)
	}
	return in.onRepo(func(r *git.Repo) error { return format.Files(r, in.o, files) })
}

func runLint(in invocation) int {
	return in.onRepo(func(r *git.Repo) error { return format.Lint(r, in.o) })
}

func runDoctor(in invocation) int {
	return doctor.Run(git.Open(in.dir, in.key, in.o.Diagnostics), in.o, in.b.Assets, in.b.Stamp, in.user, in.b.User)
}

func runSetup(in invocation) int {
	return in.onRepo(func(r *git.Repo) error {
		if err := setup.InstallHooks(r, in.o, in.args); err != nil {
			return err
		}
		u, err := roles.UserSettings(in.user, in.b.Assets)
		if err != nil {
			return err
		}
		return doctor.ConfigureOrca(in.o, u)
	})
}

func runOnboard(in invocation) int {
	if len(in.args) > 0 {
		return usageError(in.o, in.c.usage())
	}
	return in.onRepo(func(r *git.Repo) error {
		return doctor.Onboard(r, in.o, in.b.Assets, in.b.Stamp, in.b.Repository, in.b.Release)
	})
}

// runEnter returns 0 also when a step fails, so that the dev shell still opens.
func runEnter(in invocation) int {
	in.onRepo(func(r *git.Repo) error { return setup.Enter(r, in.o, in.b.Assets, in.b.Stamp) })
	return 0
}

// runRole runs koryph role and koryph brief.
func runRole(in invocation) int {
	return in.onRepo(func(r *git.Repo) error {
		return roles.Run(r, in.o, in.b.Assets, in.user, in.c.name, in.args)
	})
}

func runRemote(in invocation) int {
	return in.withChild(func(r *git.Repo) (int, error) {
		host, platform := cmp.Or(in.operand(1), "auto"), cmp.Or(in.operand(2), "any")
		return job.Remote(r, in.o, in.user, syscall.Flock, in.operand(0), host, platform, in.operand(3))
	})
}

func runJob(in invocation) int {
	if len(in.args) == 0 {
		return in.onRepo(func(r *git.Repo) error { return job.List(r, in.o) })
	}
	return in.withChild(func(r *git.Repo) (int, error) { return job.Run(r, in.o, in.args[0], in.args[1:]) })
}

// runUse replaces koryph's environment before git first runs, so that git and every later child get nothing of the
// caller's. The environment goes before the lookup too, which could otherwise fall back on it.
func runUse(in invocation) int {
	caller := os.Environ()
	os.Clearenv()
	u, err := in.b.User()
	if err != nil {
		return report.Exit(in.o, in.c.name, report.Fail("cannot read this user's system record: %v", err))
	}
	path := "/nix/var/nix/profiles/default/bin:" + u.HomeDir + "/.nix-profile/bin:/run/current-system/sw/bin:" +
		"/usr/bin:/bin:/usr/sbin:/sbin"
	if in.b.Tools != "" {
		path = in.b.Tools + ":" + path
	}
	for name, value := range map[string]string{
		"HOME": u.HomeDir, "USER": u.Username, "LOGNAME": u.Username, "PATH": path, "TERM": "dumb", "LANG": "C.UTF-8",
	} {
		os.Setenv(name, value)
	}
	return in.withChild(func(r *git.Repo) (int, error) { return job.Use(r, in.o, u.HomeDir, caller, in.args) })
}

func runHosts(in invocation) int {
	return in.onRepo(func(*git.Repo) error {
		file, _ := job.Places(in.user)
		pool, err := job.Pool(file)
		if err != nil {
			return err
		}
		for _, line := range pool {
			fmt.Fprintln(in.o.Out, line)
		}
		return nil
	})
}

func runHost(in invocation) int {
	return in.onRepo(func(*git.Repo) error {
		return job.SetHost(in.o, in.user, syscall.Flock, in.operand(0), in.operand(1))
	})
}

// runRelease joins the operands, so a missing or extra one is refused as a version.
func runRelease(in invocation) int {
	if in.operand(0) == "next" {
		return in.onRepo(func(r *git.Repo) error { return release.Next(r, in.o, strings.Join(in.args[1:], " ")) })
	}
	return in.onRepo(func(r *git.Repo) error { return release.Run(r, in.o, strings.Join(in.args, " ")) })
}

func runOutdated(in invocation) int {
	return in.onRepo(func(r *git.Repo) error { return release.Check(r, in.o, in.b.Repository, in.b.Release) })
}

// runUpgrade joins the operands, so an extra one is refused as a version.
func runUpgrade(in invocation) int {
	return in.onRepo(func(r *git.Repo) error {
		return release.Upgrade(r, in.o, in.b.Repository, strings.Join(in.args, " "))
	})
}

func runSkill(in invocation) int {
	switch {
	case in.operand(0) == "fetch" && len(in.args) >= 2 && len(in.args) <= 4:
		return in.onRepo(func(r *git.Repo) error { return doctor.SkillFetch(r, in.o, in.args[1:]) })
	case in.operand(0) == "apply" && len(in.args) == 1:
		return in.onRepo(func(r *git.Repo) error { return doctor.SkillApply(r, in.o) })
	}
	return usageError(in.o, in.c.usage())
}

func runStats(in invocation) int {
	return in.onRepo(func(r *git.Repo) error {
		return release.Stats(r, in.o, in.b.Stamp, in.b.Repository, in.b.Release, in.flags["json"])
	})
}

func runHelp(in invocation) int {
	if len(in.args) == 0 {
		fmt.Fprint(in.o.Out, commandList())
		return 0
	}
	if len(in.args) > 1 {
		return usageError(in.o, in.c.usage())
	}
	c, ok := findCommand(in.args[0])
	if !ok {
		return usageError(in.o, commandList())
	}
	fmt.Fprint(in.o.Out, c.helpText())
	return 0
}

func runCompletion(in invocation) int {
	if len(in.args) > 1 {
		return usageError(in.o, in.c.usage())
	}
	shell := in.operand(0)
	script, ok := completionScript(shell)
	if !ok {
		return report.Exit(in.o, in.c.name, report.Refuse("the completion",
			"the shell must be "+completionShells+", not '"+shell+"'",
			"koryph completion bash or koryph completion zsh", "you"))
	}
	fmt.Fprint(in.o.Out, script)
	return 0
}
