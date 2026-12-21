// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package git runs git and reads the repository: its main branch, its common directory, the checkout's branch,
// signatures and the signing key.
package git

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/koryph/koryph/internal/report"
)

// Repo is the repository a command runs in, read once when the command starts.
type Repo struct {
	// Dir is the directory the command was called from; Top is the checkout's top, or Dir outside a checkout.
	Top, Dir string
	// Common is the absolute common git directory, which every worktree shares; empty where git does not give it.
	Common string
	// Main is the main branch's name and MainFrom where the name comes from.
	Main, MainFrom string
	// MainID is main's commit, set once by settings.Load so a run reads one revision; empty without main.
	MainID string
	// signingKey overrides git's signing key when set (PLAN_SIGNING_KEY).
	signingKey string
	// commonFault is why Open could not read Common: git's failure, or what kept it from running.
	commonFault error
	// Diagnostics takes a record of each git koryph runs.
	Diagnostics report.Diagnostics
}

// Open reads the repository the directory dir is in; signingKey overrides git's signing key when it is set, and d
// takes a record of each git run. Where git cannot run, a command fails at its first use of git, not here.
func Open(dir, signingKey string, d report.Diagnostics) *Repo {
	r := &Repo{Dir: dir, Top: dir, signingKey: signingKey, Main: "main", MainFrom: "the default", Diagnostics: d}
	// quiet is git's trimmed output, or empty where git fails or cannot run.
	quiet := func(args ...string) string {
		if out, err := r.Must(args...); err == nil {
			return strings.TrimSpace(out)
		}
		return ""
	}
	r.Top = cmp.Or(quiet("rev-parse", "--show-toplevel"), dir)
	if out, err := r.Must("rev-parse", "--path-format=absolute", "--git-common-dir"); err == nil {
		r.Common = strings.TrimSpace(out)
	} else {
		r.commonFault = err
	}
	if main := quiet("config", "--local", "--get", "koryph.main"); main != "" {
		r.Main, r.MainFrom = main, "koryph.main in the clone's git config"
	} else if head := quiet("symbolic-ref", "-q", "--short", "refs/remotes/origin/HEAD"); head != "" {
		r.Main, r.MainFrom = strings.TrimPrefix(head, "origin/"), "origin/HEAD"
	}
	return r
}

// run runs git in the checkout's top and returns its standard output, its exit status, and its failure: what kept
// it from running, or git's own words where it exits with another status than 0.
func (r *Repo) run(args ...string) (string, int, error) { return r.runWith(nil, nil, args) }

// runWith is run with git's options config before args and the variables env added to its environment.
func (r *Repo) runWith(config, env, args []string) (string, int, error) {
	cmd := exec.Command("git", append(config, args...)...)
	cmd.Dir = r.Top
	if env != nil {
		cmd.Env = append(os.Environ(), env...)
	}
	out, err := r.Diagnostics.Output(cmd)
	if err == nil {
		return string(out), 0, nil
	}
	var exit *exec.ExitError
	code := 0
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	}
	return string(out), code, Failure(cmd, err)
}

// Failure is the failure of the git child cmd, whose Output returned err: what kept it from running, or its
// subcommand, its exit status and git's own words.
func Failure(cmd *exec.Cmd, err error) error {
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return report.Fail("cannot run git: %v", err)
	}
	failure := fmt.Sprintf("git %s failed with exit status %d", subcommand(cmd.Args[1:]), exit.ExitCode())
	// git's standard error, which Output keeps on the exit error, its lines on one line.
	words := report.Printable(strings.Join(strings.Split(strings.TrimSpace(string(exit.Stderr)), "\n"), "; "), "")
	if words != "" {
		failure += ": " + words
	}
	return report.Fail("%s", failure)
}

// subcommand is the first of git's arguments args past git's own options, of which -C and -c take a value.
func subcommand(args []string) string {
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-C" || args[i] == "-c":
			i++
		case !strings.HasPrefix(args[i], "-"):
			return args[i]
		}
	}
	return ""
}

// Run runs git in the checkout's top and returns its standard output and exit status, or the failure of git that
// cannot run.
func (r *Repo) Run(args ...string) (string, int, error) {
	out, code, err := r.run(args...)
	if code != 0 {
		return out, code, nil
	}
	return out, code, err
}

// Must runs git and returns its standard output, or its failure unless it succeeds, in git's own words.
func (r *Repo) Must(args ...string) (string, error) {
	out, _, err := r.run(args...)
	return out, err
}

// RunEnv runs git as Must does, with the variables env, each KEY=value, added to its environment.
func (r *Repo) RunEnv(env []string, args ...string) (string, error) {
	out, _, err := r.runWith(nil, env, args)
	return out, err
}

// LsRemote runs git ls-remote with args and returns its standard output. unreached is git's failure in its own words,
// empty when the remote answered; err is the failure of git that cannot run.
func (r *Repo) LsRemote(args ...string) (out, unreached string, err error) {
	out, code, err := r.run(append([]string{"ls-remote"}, args...)...)
	if code != 0 {
		return "", report.Why(err), nil
	}
	return out, "", err
}

// MainRef is main's full name: policy is read from the main branch by it, so a tag of that name must not stand in.
func (r *Repo) MainRef() string { return "refs/heads/" + r.Main }

// OnMain returns path as committed on main, and whether it is there. Without main it is absent;
// with main, a failed lookup or read is a failure instead of reading as absent.
func (r *Repo) OnMain(path string) (string, bool, error) {
	if r.MainID == "" {
		return "", false, nil
	}
	if listed, err := r.Must("ls-tree", r.MainID, "--", path); listed == "" || err != nil {
		return "", false, err
	}
	text, err := r.Must("show", r.MainID+":"+path)
	return text, err == nil, err
}

// Branch is the checkout's branch, or (detached).
func (r *Repo) Branch() (string, error) {
	ref, code, err := r.run("symbolic-ref", "--quiet", "HEAD")
	if code == 1 {
		return "(detached)", nil
	}
	return strings.TrimPrefix(strings.TrimSpace(ref), "refs/heads/"), err
}

// Rebasing is the branch a rebase in progress in the worktree at dir rebases, such as plan/<slug>; empty when none
// is, or when it rebases a detached HEAD, as koryph merge's own rebase does.
func (r *Repo) Rebasing(dir string) (string, error) {
	file, err := r.Must("-C", dir, "rev-parse", "--path-format=absolute", "--git-path", "rebase-merge/head-name")
	if err != nil {
		return "", err
	}
	name, err := os.ReadFile(strings.TrimSpace(file))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", report.Fail("cannot read the rebase's branch: %v", err)
	}
	branch, ok := strings.CutPrefix(strings.TrimSpace(string(name)), "refs/heads/")
	if !ok {
		return "", nil
	}
	return branch, nil
}

// IdentAuthor is the author git exports to the hook's environment, --author included.
func (r *Repo) IdentAuthor() (string, error) {
	ident, err := r.Must("var", "GIT_AUTHOR_IDENT")
	_, rest, _ := strings.Cut(ident, "<")
	email, _, _ := strings.Cut(rest, ">")
	return email, err
}

// CommonDir is path in the clone's git directory, which every worktree shares.
func (r *Repo) CommonDir(path string) (string, error) {
	if r.Common == "" {
		return "", r.commonFault
	}
	return filepath.Join(r.Common, path), nil
}

// SigningKey is git's signing key, unless the key Open was given overrides it for this run.
func (r *Repo) SigningKey(what string) (string, error) {
	out, _, err := r.Run("config", "--get", "user.signingkey")
	if err != nil {
		return "", err
	}
	key := regexp.MustCompile(`^~`).
		ReplaceAllLiteralString(cmp.Or(r.signingKey, strings.TrimSpace(out)), os.Getenv("HOME"))
	// git signs in the checkout's top, so a relative key is read from there too.
	if !filepath.IsAbs(key) {
		key = filepath.Join(r.Top, key)
	}
	if _, err := os.ReadFile(key); err != nil {
		return "", report.Refuse(
			what,
			"there is no readable signing key",
			"set user.signingkey in this repository (or PLAN_SIGNING_KEY)",
			"owner",
		)
	}
	return key, nil
}

func (r *Repo) RequireCleanMain(what string) error {
	b, err := r.Branch()
	if err != nil {
		return err
	}
	if b != r.Main {
		return report.Refuse(what, "the checkout is on '"+b+"', not "+r.Main, "git switch "+r.Main, "owner")
	}
	// Both status columns count: a staged edit the working tree undoes is a change too.
	status, err := r.Must("status", "--porcelain=v1", "--untracked-files=no", "--no-renames")
	if err != nil {
		return err
	}
	if changed := strings.TrimRight(status, "\n"); changed != "" {
		return report.Refuse(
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
	applying, err := r.Must("rev-parse", "--path-format=absolute", "--git-path", "rebase-apply/applying")
	if err != nil {
		return err
	}
	if _, err := os.Stat(strings.TrimSpace(applying)); err == nil {
		return report.Refuse(
			what,
			"a git am is in progress",
			"finish it (git am --continue) or abort it (git am --abort)",
			"owner",
		)
	}
	return nil
}

var Scissors = regexp.MustCompile(`(?m)^# -+ >8 -+[ \t]*$`)

// SignedBy reports whether commit carries an SSH signature by a key in allowed, an allowed-signers text.
func (r *Repo) SignedBy(commit, allowed string) (bool, error) {
	// G alone would also accept an OpenPGP signature the local keyring trusts; the verified key's
	// fingerprint shows the kind (SSH: SHA256:..., OpenPGP: a hex key id).
	out, _, err := r.withSigners(allowed, "log", "-1", "--format=%G? %GK", commit)
	status, key, _ := strings.Cut(strings.TrimSpace(out), " ")
	return err == nil && status == "G" && strings.HasPrefix(key, "SHA256:"), err
}

// WithSigners runs git verifying SSH signatures against allowed, and returns its output and exit status, or the
// failure of git that cannot run.
func (r *Repo) WithSigners(allowed string, args ...string) (string, int, error) {
	out, code, err := r.withSigners(allowed, args...)
	if code != 0 {
		return out, code, nil
	}
	return out, code, err
}

// MustWithSigners runs git verifying SSH signatures against allowed, and returns its output, or its failure unless it
// succeeds, in git's own words.
func (r *Repo) MustWithSigners(allowed string, args ...string) (string, error) {
	out, _, err := r.withSigners(allowed, args...)
	return out, err
}

// withSigners is WithSigners with run's failure, git's own words where it exits with another status than 0.
func (r *Repo) withSigners(allowed string, args ...string) (string, int, error) {
	signers, err := os.CreateTemp("", "koryph-signers")
	if err == nil {
		defer os.Remove(signers.Name())
		_, err = signers.WriteString(allowed)
		err = errors.Join(err, signers.Close())
	}
	if err != nil {
		return "", 0, report.Fail("cannot write %s's approvers to a temporary file: %v", r.Main, err)
	}
	return r.runWith([]string{"-c", "gpg.ssh.allowedSignersFile=" + signers.Name()}, nil, args)
}

// SecretScan runs gitleaks with its findings on the terminal.
func (r *Repo) SecretScan(o report.IO, args ...string) error {
	cmd := exec.Command(
		"gitleaks",
		append([]string{"git", "--no-banner", "--redact", "--log-level", "warn", "--exit-code", "99"}, args...)...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = r.Top, o.Out, o.Err
	err := o.Run(cmd)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 99 {
		return report.Refuse("the change", "gitleaks found what looks like a secret (redacted above)",
			"remove it from the commits; the owner decides whether it is a false positive", "owner")
	} else if err != nil {
		return report.Fail("gitleaks failed: %v", err)
	}
	return nil
}
