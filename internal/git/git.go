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

// Run runs git in the working directory and returns its standard output and exit status.
func Run(args ...string) (string, int) {
	out, err := exec.Command("git", args...).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return string(out), exit.ExitCode()
	}
	if err != nil {
		report.Fail("cannot run git: %v", err)
	}
	return string(out), 0
}

// Must runs git and fails unless it succeeds.
func Must(args ...string) string {
	out, code := Run(args...)
	if code != 0 {
		report.Fail("git %s failed with exit status %d", args[0], code)
	}
	return out
}

var MainName, MainFrom string

func MainBranch() string {
	if MainName == "" {
		MainName, MainFrom = "main", "the default"
		if out, code := Run("config", "--local", "--get", "koryph.main"); code == 0 {
			MainName, MainFrom = strings.TrimSpace(out), "koryph.main in the clone's git config"
		} else if out, code := Run("symbolic-ref", "-q", "--short", "refs/remotes/origin/HEAD"); code == 0 {
			MainName, MainFrom = strings.TrimPrefix(strings.TrimSpace(out), "origin/"), "origin/HEAD"
		}
	}
	return MainName
}

// Policy is read from the main branch by its full name: a tag of that name must not stand in.
func MainRef() string { return "refs/heads/" + MainBranch() }

// MainID is main's commit, set once by loadConfig so a run reads one revision; empty without main.
// The pre-push check sets it to a done commit's Base: while it checks that commit's signature.
var MainID string

// OnMain returns path as committed on main, and whether it is there. Without main it is absent;
// with main, a failed lookup or read stops the command instead of reading as absent.
func OnMain(path string) (string, bool) {
	if MainID == "" || Must("ls-tree", MainID, "--", path) == "" {
		return "", false
	}
	return Must("show", MainID+":"+path), true
}

// Branch is the checkout's branch, or (detached).
func Branch() string {
	ref, code := Run("symbolic-ref", "--quiet", "HEAD")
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
func IdentAuthor() string {
	_, rest, _ := strings.Cut(Must("var", "GIT_AUTHOR_IDENT"), "<")
	email, _, _ := strings.Cut(rest, ">")
	return email
}

// CommonDir is path in the clone's git directory, which every worktree shares.
func CommonDir(path string) string {
	return filepath.Join(strings.TrimSpace(Must("rev-parse", "--path-format=absolute", "--git-common-dir")), path)
}

// SigningKey is git's signing key, unless PLAN_SIGNING_KEY overrides it for this run.
func SigningKey(what string) string {
	out, _ := Run("config", "--get", "user.signingkey")
	key := regexp.MustCompile(`^~`).
		ReplaceAllLiteralString(cmp.Or(os.Getenv("PLAN_SIGNING_KEY"), strings.TrimSpace(out)), os.Getenv("HOME"))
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

func RequireCleanMain(what string) {
	if b := Branch(); b != MainBranch() {
		report.Refuse(what, "the checkout is on '"+b+"', not "+MainBranch(), "git switch "+MainBranch(), "owner")
	}
	// Both status columns count: a staged edit the working tree undoes is a change too.
	if changed := strings.TrimRight(
		Must("status", "--porcelain=v1", "--untracked-files=no", "--no-renames"),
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
	if _, err := os.Stat(strings.TrimSpace(Must("rev-parse", "--git-path", "rebase-apply/applying"))); err == nil {
		report.Refuse(what, "a git am is in progress", "finish it (git am --continue) or abort it (git am --abort)", "owner")
	}
}

var Scissors = regexp.MustCompile(`(?m)^# -+ >8 -+[ \t]*$`)

// SignedBy reports whether commit carries an SSH signature by a key in allowed, an allowed-signers text.
func SignedBy(commit, allowed string) bool {
	// G alone would also accept an OpenPGP signature the local keyring trusts; the verified key's
	// fingerprint shows the kind (SSH: SHA256:..., OpenPGP: a hex key id).
	out, code := WithSigners(allowed, "log", "-1", "--format=%G? %GK", commit)
	if code != 0 {
		report.Fail("git log of %s's signature failed with exit status %d", commit, code)
	}
	status, key, _ := strings.Cut(strings.TrimSpace(out), " ")
	return status == "G" && strings.HasPrefix(key, "SHA256:")
}

// WithSigners runs git verifying SSH signatures against allowed, and returns its output and exit status.
func WithSigners(allowed string, args ...string) (string, int) {
	signers, err := os.CreateTemp("", "koryph-signers")
	if err == nil {
		defer os.Remove(signers.Name())
		_, err = signers.WriteString(allowed)
		err = errors.Join(err, signers.Close())
	}
	if err != nil {
		report.Fail("cannot write %s's approvers to a temporary file: %v", MainBranch(), err)
	}
	return Run(append([]string{"-c", "gpg.ssh.allowedSignersFile=" + signers.Name()}, args...)...)
}
