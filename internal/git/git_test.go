// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package git_test

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
)

// TestGitWords: a captured git child's failure says the subcommand, its exit status and what git wrote on standard
// error, its lines joined on one line (AC10).
func TestGitWords(t *testing.T) {
	t.Setenv("LC_ALL", "C")
	repo, outside := t.TempDir(), t.TempDir()
	// No repository above either directory is found, so outside is no repository.
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(repo)+string(filepath.ListSeparator)+filepath.Dir(outside))
	if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	in, none := git.Open(repo, "", report.Diagnostics{}), git.Open(outside, "", report.Diagnostics{})
	notRepo := "fatal: not a git repository"
	for _, c := range []struct {
		name  string
		call  func() error
		words []string
	}{
		{
			"Must of a ref that does not exist",
			func() error { _, err := in.Must("rev-parse", "--verify", "refs/heads/nothing"); return err },
			[]string{"git rev-parse failed with exit status 128: fatal: Needed a single revision"},
		},
		{
			"Must with git's own options before the subcommand, two of them with a value",
			func() error {
				_, err := in.Must("-C", repo, "--no-pager", "-c", "core.abbrev=12", "rev-parse", "--verify", "nothing")
				return err
			},
			[]string{"git rev-parse failed with exit status 128: fatal: Needed a single revision"},
		},
		{
			"Branch outside a repository",
			func() error { _, err := none.Branch(); return err },
			[]string{"git symbolic-ref failed with exit status 128: " + notRepo},
		},
		{
			"CommonDir outside a repository",
			func() error { _, err := none.CommonDir("hooks"); return err },
			[]string{"git rev-parse failed with exit status 128: " + notRepo},
		},
		{
			"SignedBy of a commit that does not exist, git's two lines on one",
			func() error { _, err := in.SignedBy("nothing", ""); return err },
			[]string{"git log failed with exit status 128: fatal: ambiguous argument 'nothing'", "; Use '--'"},
		},
		{
			"MustWithSigners of a range that does not exist",
			func() error { _, err := in.MustWithSigners("", "log", "nothing..HEAD"); return err },
			[]string{"git log failed with exit status 128: fatal: ambiguous argument 'nothing..HEAD'"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			err := c.call()
			var failure report.Failure
			if !errors.As(err, &failure) {
				t.Fatalf("%v, not a failure", err)
			}
			line := err.Error()
			for _, w := range c.words {
				if !strings.Contains(line, w) {
					t.Errorf("%q does not hold %q", line, w)
				}
			}
			if strings.ContainsAny(line, "\n\r") || !strings.HasSuffix(line, ". Next: koryph doctor") {
				t.Errorf("%q is not one failure line", line)
			}
		})
	}
}
