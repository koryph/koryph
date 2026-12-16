// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package hook

import (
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
func PreCommit(r *git.Repo, o report.IO, author func() string) func() {
	return func() {
		c := settings.Load(r)
		// koryph enter writes .koryph/; a commit may only delete what an earlier release had committed there.
		if p, _, _ := strings.Cut(
			r.Must("diff", "--cached", "--name-only", "-z", "--no-renames", "--diff-filter=d", "--", ".koryph/"),
			"\x00",
		); p != "" {
			report.Refuse(
				"the commit",
				p+" is under .koryph/, which koryph writes and no project commits",
				"git restore --staged "+p,
				"you",
			)
		}
		b := r.Branch()
		slug, onPlan := strings.CutPrefix(b, "plan/")
		if onPlan {
			plan.RequireSlug("the commit", slug)
		}
		// --no-renames: a rename must show its source too, or moving a protected file looks like an add.
		// A submodule's ignore setting must not hide a staged gitlink.
		if staged := r.Must(
			"diff",
			"--cached",
			"--name-only",
			"-z",
			"--no-renames",
			"--ignore-submodules=none",
		); staged != "" {
			paths := strings.Split(strings.TrimSuffix(staged, "\x00"), "\x00")
			switch {
			case b == r.Main:
				checkMain(r, o, paths, c.Workflow.DirectOnMain)
			case onPlan:
				plan.Check(r, o, slug, plan.Approved(r, slug, c), paths)
			default:
				report.Refuse("the commit", "commits go only on "+r.Main+" or on plan/<slug> branches, not on '"+b+"'",
					"commit on plan/<slug>, where <slug> names the approved plan", "you")
			}
		}
		plan.RequireAuthor(r, author())
		secretScan(r, o, "--staged")
		// The check reads what is committed, not the working tree: the staged content, exported with its paths.
		if staged := r.Must("diff", "--cached", "--name-only", "-z", "--no-renames", "--diff-filter=ACMRT"); staged != "" {
			paths := strings.Split(strings.TrimSuffix(staged, "\x00"), "\x00")
			index, err := os.MkdirTemp("", "koryph-index")
			if err != nil {
				report.Fail("cannot make a temporary directory: %v", err)
			}
			defer os.RemoveAll(index)
			r.Must(append([]string{"checkout-index", "--prefix=" + index + "/", "--"}, paths...)...)
			commit := slices.DeleteFunc(slices.Clone(c.Tool), func(k settings.Tool) bool { return !k.Commit })
			if why, next := format.Run(o, index, paths, false, commit, settings.FetchedGlobs(r, "")); why != nil {
				for i := range why {
					why[i] = "staged " + why[i]
				}
				report.Refuse("the commit", strings.Join(why, "; "), strings.Join(next, ", then ")+" and stage the result", "you")
			}
		}
	}
}

func checkMain(r *git.Repo, o report.IO, paths, direct []string) {
	bad := false
	for _, p := range paths {
		if !settings.DirectOnMain(p, direct) {
			fmt.Fprintf(o.Err, "%s cannot be committed directly on %s\n", p, r.Main)
			bad = true
		}
	}
	if bad {
		allowed := strings.Join(direct, " ")
		if allowed == "" {
			allowed = "nothing"
		}
		report.Refuse("the commit", "on "+r.Main+" only "+allowed+" change directly (workflow.direct_on_main)",
			"commit the other files on the plan/<slug> branch of an approved plan", "you")
	}
}
