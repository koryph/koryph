// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

// preCommit is the pre-commit hook: the staged paths must be in scope for the branch, the
// author in main's trust lists, and the index free of secrets and formatted.
func preCommit(author func() string) func() {
	return func() {
		c := loadConfig()
		// koryph enter writes .koryph/; a commit may only delete what an earlier release had committed there.
		if p, _, _ := strings.Cut(
			must("diff", "--cached", "--name-only", "-z", "--no-renames", "--diff-filter=d", "--", ".koryph/"),
			"\x00",
		); p != "" {
			refuse(
				"the commit",
				p+" is under .koryph/, which koryph writes and no project commits",
				"git restore --staged "+p,
				"you",
			)
		}
		b := branch()
		slug, onPlan := strings.CutPrefix(b, "plan/")
		if onPlan {
			requireSlug("the commit", slug)
		}
		// --no-renames: a rename must show its source too, or moving a protected file looks like an add.
		// A submodule's ignore setting must not hide a staged gitlink.
		if staged := must("diff", "--cached", "--name-only", "-z", "--no-renames", "--ignore-submodules=none"); staged != "" {
			paths := strings.Split(strings.TrimSuffix(staged, "\x00"), "\x00")
			switch {
			case b == mainBranch():
				checkMain(paths, c.Workflow.DirectOnMain)
			case onPlan:
				checkPlan(slug, approvedPlan(slug, c), paths)
			default:
				refuse("the commit", "commits go only on "+mainBranch()+" or on plan/<slug> branches, not on '"+b+"'",
					"commit on plan/<slug>, where <slug> names the approved plan", "you")
			}
		}
		requireAuthor(author())
		secretScan("--staged")
		// The check reads what is committed, not the working tree: the staged content, exported with its paths.
		if staged := must("diff", "--cached", "--name-only", "-z", "--no-renames", "--diff-filter=ACMRT"); staged != "" {
			paths := strings.Split(strings.TrimSuffix(staged, "\x00"), "\x00")
			index, err := os.MkdirTemp("", "koryph-index")
			if err != nil {
				fail("cannot make a temporary directory: %v", err)
			}
			defer os.RemoveAll(index)
			must(append([]string{"checkout-index", "--prefix=" + index + "/", "--"}, paths...)...)
			commit := slices.DeleteFunc(slices.Clone(c.Tool), func(k projectTool) bool { return !k.Commit })
			if why, next := format(index, paths, false, commit); why != nil {
				for i := range why {
					why[i] = "staged " + why[i]
				}
				refuse("the commit", strings.Join(why, "; "), strings.Join(next, ", then ")+" and stage the result", "you")
			}
		}
	}
}

// identAuthor is the author git exports to the hook's environment, --author included.
func identAuthor() string {
	_, rest, _ := strings.Cut(must("var", "GIT_AUTHOR_IDENT"), "<")
	email, _, _ := strings.Cut(rest, ">")
	return email
}

// branch is the checkout's branch, or (detached).
func branch() string {
	ref, code := git("symbolic-ref", "--quiet", "HEAD")
	switch code {
	case 0:
		return strings.TrimPrefix(strings.TrimSpace(ref), "refs/heads/")
	case 1:
		return "(detached)"
	}
	fail("cannot read the checkout's branch (git exit status %d)", code)
	return ""
}

// matches reports whether path matches a glob; unlike path.Match, * matches across directories.
func matches(path string, globs []string) bool {
	for _, g := range globs {
		pattern := strings.NewReplacer(`\*`, ".*", `\?`, ".").Replace(regexp.QuoteMeta(g))
		if regexp.MustCompile(`(?s)^` + pattern + `$`).MatchString(path) {
			return true
		}
	}
	return false
}

// directOnMain reports whether path may change on main without a plan; the policy and trust/ never may.
func directOnMain(path string, direct []string) bool {
	return path != "koryph.toml" && !strings.HasPrefix(path, "trust/") && matches(path, direct)
}

func checkMain(paths, direct []string) {
	bad := false
	for _, p := range paths {
		if !directOnMain(p, direct) {
			fmt.Fprintf(os.Stderr, "%s cannot be committed directly on %s\n", p, mainBranch())
			bad = true
		}
	}
	if bad {
		allowed := strings.Join(direct, " ")
		if allowed == "" {
			allowed = "nothing"
		}
		refuse("the commit", "on "+mainBranch()+" only "+allowed+" change directly (workflow.direct_on_main)",
			"commit the other files on the plan/<slug> branch of an approved plan", "you")
	}
}

// checkPlan refuses paths outside the files: of plan p, the approved plan of slug.
func checkPlan(slug string, p plan, paths []string) {
	if len(p.Files) == 0 {
		refuse("work on plan/"+slug, "plans/"+slug+".md lists no files", "ask the owner to list the plan's files", "owner")
	}
	bad := false
	for _, path := range paths {
		if !matches(path, p.Files) {
			fmt.Fprintf(os.Stderr, "%s is outside plans/%s.md files:\n", path, slug)
			bad = true
		}
	}
	if bad {
		refuse("the change", "files outside plans/"+slug+".md are listed above",
			"leave them out, or ask the owner to amend the plan on "+mainBranch(), "owner")
	}
}
