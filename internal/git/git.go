// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package git runs git and reads the repository: its main branch, its common directory, the checkout's branch,
// signatures and the signing key.
package git

import (
	"cmp"
	"errors"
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
	// commonCode and commonErr are git's exit status and what kept it from running where Open could not read Common.
	commonCode int
	commonErr  error
}

// Open reads the repository the directory dir is in; signingKey overrides git's signing key when it is set. Where git
// cannot run, a command fails at its first use of git, not here.
func Open(dir, signingKey string) *Repo {
	r := &Repo{Dir: dir, Top: dir, signingKey: signingKey, Main: "main", MainFrom: "the default"}
	// quiet is git's trimmed output, or empty where git fails or cannot run.
	quiet := func(args ...string) string {
		if out, code, err := r.run(args...); code == 0 && err == nil {
			return strings.TrimSpace(out)
		}
		return ""
	}
	r.Top = cmp.Or(quiet("rev-parse", "--show-toplevel"), dir)
	if out, code, err := r.run("rev-parse", "--path-format=absolute", "--git-common-dir"); code == 0 && err == nil {
		r.Common = strings.TrimSpace(out)
	} else {
		r.commonCode, r.commonErr = code, err
	}
	if main := quiet("config", "--local", "--get", "koryph.main"); main != "" {
		r.Main, r.MainFrom = main, "koryph.main in the clone's git config"
	} else if head := quiet("symbolic-ref", "-q", "--short", "refs/remotes/origin/HEAD"); head != "" {
		r.Main, r.MainFrom = strings.TrimPrefix(head, "origin/"), "origin/HEAD"
	}
	return r
}

// run runs git in the checkout's top and returns its standard output, its exit status and what kept it from running.
func (r *Repo) run(args ...string) (string, int, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.Top
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return string(out), exit.ExitCode(), nil
	}
	return string(out), 0, err
}

// Run runs git in the checkout's top and returns its standard output and exit status.
func (r *Repo) Run(args ...string) (string, int) {
	out, code, err := r.run(args...)
	if err != nil {
		report.Fail("cannot run git: %v", err)
	}
	return out, code
}

// Must runs git and fails unless it succeeds.
func (r *Repo) Must(args ...string) string {
	out, code := r.Run(args...)
	if code != 0 {
		report.Fail("git %s failed with exit status %d", args[0], code)
	}
	return out
}

// MainRef is main's full name: policy is read from the main branch by it, so a tag of that name must not stand in.
func (r *Repo) MainRef() string { return "refs/heads/" + r.Main }

// OnMain returns path as committed on main, and whether it is there. Without main it is absent;
// with main, a failed lookup or read stops the command instead of reading as absent.
func (r *Repo) OnMain(path string) (string, bool) {
	if r.MainID == "" || r.Must("ls-tree", r.MainID, "--", path) == "" {
		return "", false
	}
	return r.Must("show", r.MainID+":"+path), true
}

// Branch is the checkout's branch, or (detached).
func (r *Repo) Branch() string {
	ref, code := r.Run("symbolic-ref", "--quiet", "HEAD")
	switch code {
	case 0:
		return strings.TrimPrefix(strings.TrimSpace(ref), "refs/heads/")
	case 1:
		return "(detached)"
	}
	report.Fail("cannot read the checkout's branch (git exit status %d)", code)
	return ""
}

// IdentAuthor is the author git exports to the hook's environment, --author included.
func (r *Repo) IdentAuthor() string {
	_, rest, _ := strings.Cut(r.Must("var", "GIT_AUTHOR_IDENT"), "<")
	email, _, _ := strings.Cut(rest, ">")
	return email
}

// CommonDir is path in the clone's git directory, which every worktree shares.
func (r *Repo) CommonDir(path string) string {
	if r.Common == "" && r.commonErr != nil {
		report.Fail("cannot run git: %v", r.commonErr)
	} else if r.Common == "" {
		report.Fail("git rev-parse failed with exit status %d", r.commonCode)
	}
	return filepath.Join(r.Common, path)
}

// SigningKey is git's signing key, unless the key Open was given overrides it for this run.
func (r *Repo) SigningKey(what string) string {
	out, _ := r.Run("config", "--get", "user.signingkey")
	key := regexp.MustCompile(`^~`).
		ReplaceAllLiteralString(cmp.Or(r.signingKey, strings.TrimSpace(out)), os.Getenv("HOME"))
	// git signs in the checkout's top, so a relative key is read from there too.
	if !filepath.IsAbs(key) {
		key = filepath.Join(r.Top, key)
	}
	if _, err := os.ReadFile(key); err != nil {
		report.Refuse(
			what,
			"there is no readable signing key",
			"set user.signingkey in this repository (or PLAN_SIGNING_KEY)",
			"owner",
		)
	}
	return key
}

func (r *Repo) RequireCleanMain(what string) {
	if b := r.Branch(); b != r.Main {
		report.Refuse(what, "the checkout is on '"+b+"', not "+r.Main, "git switch "+r.Main, "owner")
	}
	// Both status columns count: a staged edit the working tree undoes is a change too.
	if changed := strings.TrimRight(
		r.Must("status", "--porcelain=v1", "--untracked-files=no", "--no-renames"),
		"\n",
	); changed != "" {
		report.Refuse(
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
	if _, err := os.Stat(
		strings.TrimSpace(r.Must("rev-parse", "--path-format=absolute", "--git-path", "rebase-apply/applying")),
	); err == nil {
		report.Refuse(what, "a git am is in progress", "finish it (git am --continue) or abort it (git am --abort)", "owner")
	}
}

var Scissors = regexp.MustCompile(`(?m)^# -+ >8 -+[ \t]*$`)

// SignedBy reports whether commit carries an SSH signature by a key in allowed, an allowed-signers text.
func (r *Repo) SignedBy(commit, allowed string) bool {
	// G alone would also accept an OpenPGP signature the local keyring trusts; the verified key's
	// fingerprint shows the kind (SSH: SHA256:..., OpenPGP: a hex key id).
	out, code := r.WithSigners(allowed, "log", "-1", "--format=%G? %GK", commit)
	if code != 0 {
		report.Fail("git log of %s's signature failed with exit status %d", commit, code)
	}
	status, key, _ := strings.Cut(strings.TrimSpace(out), " ")
	return status == "G" && strings.HasPrefix(key, "SHA256:")
}

// WithSigners runs git verifying SSH signatures against allowed, and returns its output and exit status.
func (r *Repo) WithSigners(allowed string, args ...string) (string, int) {
	signers, err := os.CreateTemp("", "koryph-signers")
	if err == nil {
		defer os.Remove(signers.Name())
		_, err = signers.WriteString(allowed)
		err = errors.Join(err, signers.Close())
	}
	if err != nil {
		report.Fail("cannot write %s's approvers to a temporary file: %v", r.Main, err)
	}
	return r.Run(append([]string{"-c", "gpg.ssh.allowedSignersFile=" + signers.Name()}, args...)...)
}
