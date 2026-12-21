// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package hook

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/format"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
)

// PreCommit is the pre-commit hook: the staged paths must be in scope for the branch, the
// author in main's trust lists, and the index free of secrets and formatted.
func PreCommit(r *git.Repo, o report.IO, author func() (string, error)) func() error {
	return func() error {
		b, err := commitBranch(r)
		if err != nil {
			return err
		}
		return preCommit(r, o, b, author)
	}
}

// CheckCommit refuses where the hooks would refuse a commit on plan/<slug> of the staged index, by author, with
// message: koryph merge's replay of a branch as one commit, which no git commit makes. It returns the message as the
// commit-msg hook leaves it.
func CheckCommit(r *git.Repo, o report.IO, slug, author, message string) (string, error) {
	b := "plan/" + slug
	if err := preCommit(r, o, b, func() (string, error) { return author, nil }); err != nil {
		return "", err
	}
	file, err := os.CreateTemp("", "koryph-message")
	if err == nil {
		defer os.Remove(file.Name())
		_, err = file.WriteString(message)
		err = errors.Join(err, file.Close())
	}
	if err != nil {
		return "", report.Fail("cannot write the commit message to a temporary file: %v", err)
	}
	if err := commitMsg(r, file.Name(), b); err != nil {
		return "", err
	}
	checked, err := os.ReadFile(file.Name())
	if err != nil {
		return "", report.Fail("cannot read the commit message back: %v", err)
	}
	return string(checked), nil
}

// preCommit is the pre-commit hook's checks of a commit on branch b.
func preCommit(r *git.Repo, o report.IO, b string, author func() (string, error)) error {
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	if err := checkScope(r, o, c, b); err != nil {
		return err
	}
	a, err := author()
	if err != nil {
		return err
	}
	if err := plan.RequireAuthor(r, a); err != nil {
		return err
	}
	if err := r.SecretScan(o, "--staged"); err != nil {
		return err
	}
	return checkFormat(r, o, c)
}

// commitBranch is the branch a commit lands on: the checkout's, or, while koryph rebase stops on a detached HEAD,
// the branch being rebased.
func commitBranch(r *git.Repo) (string, error) {
	b, err := r.Branch()
	if err != nil || b != "(detached)" {
		return b, err
	}
	if rebased, err := r.Rebasing(r.Top); err != nil || rebased != "" {
		return rebased, err
	}
	return b, nil
}

// staged is the paths git diff --cached names with args, NUL-separated, or nil when it names none.
func staged(r *git.Repo, args ...string) ([]string, error) {
	out, err := r.Must(append([]string{"diff", "--cached", "--name-only", "-z", "--no-renames"}, args...)...)
	if out == "" || err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00"), nil
}

// checkScope refuses a commit of a path under .koryph/, on a branch b that is neither main nor an approved plan's, or
// of a path out of the branch's scope.
func checkScope(r *git.Repo, o report.IO, c settings.Config, b string) error {
	// koryph enter writes .koryph/; a commit may only delete what an earlier release had committed there.
	generated, err := staged(r, "--diff-filter=d", "--", ".koryph/")
	if err != nil {
		return err
	}
	if generated != nil {
		p := generated[0]
		return report.Refuse(
			"the commit",
			p+" is under .koryph/, which koryph writes and no project commits",
			"git restore --staged "+p,
			"you",
		)
	}
	slug, onPlan := strings.CutPrefix(b, "plan/")
	if onPlan {
		if err := plan.RequireSlug("the commit", slug); err != nil {
			return err
		}
	}
	// --no-renames: a rename must show its source too, or moving a protected file looks like an add.
	// A submodule's ignore setting must not hide a staged gitlink.
	paths, err := staged(r, "--ignore-submodules=none")
	if err != nil || paths == nil {
		return err
	}
	switch {
	case b == r.Main:
		return checkMain(r, o, paths, c.Workflow.DirectOnMain)
	case onPlan:
		p, err := plan.Approved(r, slug, c)
		if err != nil {
			return err
		}
		return plan.Check(r, o, slug, p, paths)
	}
	return report.Refuse("the commit", "commits go only on "+r.Main+" or on plan/<slug> branches, not on '"+b+"'",
		"commit on plan/<slug>, where <slug> names the approved plan", "you")
}

// checkFormat refuses a commit whose staged files the formatters and the commit tools do not pass.
func checkFormat(r *git.Repo, o report.IO, c settings.Config) error {
	// The check reads what is committed, not the working tree: the staged content, exported with its paths.
	paths, err := staged(r, "--diff-filter=ACMRT")
	if err != nil || paths == nil {
		return err
	}
	index, err := os.MkdirTemp("", "koryph-index")
	if err != nil {
		return report.Fail("cannot make a temporary directory: %v", err)
	}
	defer os.RemoveAll(index)
	if _, err := r.Must(append([]string{"checkout-index", "--prefix=" + index + "/", "--"}, paths...)...); err != nil {
		return err
	}
	commit := slices.DeleteFunc(slices.Clone(c.Tool), func(k settings.Tool) bool { return !k.Commit })
	fetched, err := settings.FetchedGlobs(r, "")
	if err != nil {
		return err
	}
	why, next, err := format.Run(o, index, paths, false, commit, fetched)
	if err != nil || why == nil {
		return err
	}
	for i := range why {
		why[i] = "staged " + why[i]
	}
	return report.Refuse(
		"the commit",
		strings.Join(why, "; "),
		strings.Join(next, ", then ")+" and stage the result",
		"you",
	)
}

func checkMain(r *git.Repo, o report.IO, paths, direct []string) error {
	bad := false
	for _, p := range paths {
		if !settings.DirectOnMain(p, direct) {
			fmt.Fprintf(o.Err, "%s cannot be committed directly on %s\n", p, r.Main)
			bad = true
		}
	}
	if !bad {
		return nil
	}
	allowed := strings.Join(direct, " ")
	if allowed == "" {
		allowed = "nothing"
	}
	return report.Refuse("the commit", "on "+r.Main+" only "+allowed+" change directly (workflow.direct_on_main)",
		"commit the other files on the plan/<slug> branch of an approved plan", "you")
}
