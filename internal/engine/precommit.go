// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
)

// preCommit is the pre-commit hook: the staged paths must be in scope for the branch, the
// author in main's trust lists, and the index free of secrets and formatted.
func preCommit(author func() string) func() {
	return func() {
		c := ksettings.Load()
		// koryph enter writes .koryph/; a commit may only delete what an earlier release had committed there.
		if p, _, _ := strings.Cut(
			git.Must("diff", "--cached", "--name-only", "-z", "--no-renames", "--diff-filter=d", "--", ".koryph/"),
			"\x00",
		); p != "" {
			report.Refuse(
				"the commit",
				p+" is under .koryph/, which koryph writes and no project commits",
				"git restore --staged "+p,
				"you",
			)
		}
		b := git.Branch()
		slug, onPlan := strings.CutPrefix(b, "plan/")
		if onPlan {
			requireSlug("the commit", slug)
		}
		// --no-renames: a rename must show its source too, or moving a protected file looks like an add.
		// A submodule's ignore setting must not hide a staged gitlink.
		if staged := git.Must(
			"diff",
			"--cached",
			"--name-only",
			"-z",
			"--no-renames",
			"--ignore-submodules=none",
		); staged != "" {
			paths := strings.Split(strings.TrimSuffix(staged, "\x00"), "\x00")
			switch {
			case b == git.MainBranch():
				checkMain(paths, c.Workflow.DirectOnMain)
			case onPlan:
				checkPlan(slug, approvedPlan(slug, c), paths)
			default:
				report.Refuse("the commit", "commits go only on "+git.MainBranch()+" or on plan/<slug> branches, not on '"+b+"'",
					"commit on plan/<slug>, where <slug> names the approved plan", "you")
			}
		}
		requireAuthor(author())
		secretScan("--staged")
		// The check reads what is committed, not the working tree: the staged content, exported with its paths.
		if staged := git.Must("diff", "--cached", "--name-only", "-z", "--no-renames", "--diff-filter=ACMRT"); staged != "" {
			paths := strings.Split(strings.TrimSuffix(staged, "\x00"), "\x00")
			index, err := os.MkdirTemp("", "koryph-index")
			if err != nil {
				report.Fail("cannot make a temporary directory: %v", err)
			}
			defer os.RemoveAll(index)
			git.Must(append([]string{"checkout-index", "--prefix=" + index + "/", "--"}, paths...)...)
			commit := slices.DeleteFunc(slices.Clone(c.Tool), func(k ksettings.Tool) bool { return !k.Commit })
			if why, next := format(index, paths, false, commit); why != nil {
				for i := range why {
					why[i] = "staged " + why[i]
				}
				report.Refuse("the commit", strings.Join(why, "; "), strings.Join(next, ", then ")+" and stage the result", "you")
			}
		}
	}
}

func checkMain(paths, direct []string) {
	bad := false
	for _, p := range paths {
		if !ksettings.DirectOnMain(p, direct) {
			fmt.Fprintf(os.Stderr, "%s cannot be committed directly on %s\n", p, git.MainBranch())
			bad = true
		}
	}
	if bad {
		allowed := strings.Join(direct, " ")
		if allowed == "" {
			allowed = "nothing"
		}
		report.Refuse("the commit", "on "+git.MainBranch()+" only "+allowed+" change directly (workflow.direct_on_main)",
			"commit the other files on the plan/<slug> branch of an approved plan", "you")
	}
}

// checkPlan refuses paths outside the files: of plan p, the approved plan of slug.
func checkPlan(slug string, p plan, paths []string) {
	if len(p.Files) == 0 {
		report.Refuse(
			"work on plan/"+slug,
			"plans/"+slug+".md lists no files",
			"ask the owner to list the plan's files",
			"owner",
		)
	}
	bad := false
	for _, path := range paths {
		if !ksettings.Matches(path, p.Files) {
			fmt.Fprintf(os.Stderr, "%s is outside plans/%s.md files:\n", path, slug)
			bad = true
		}
	}
	if bad {
		report.Refuse("the change", "files outside plans/"+slug+".md are listed above",
			"leave them out, or ask the owner to amend the plan on "+git.MainBranch(), "owner")
	}
}
