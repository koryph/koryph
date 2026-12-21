// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package workflow

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
)

// dropBranch deletes plan/<slug>, which main holds as rebased copies, so git calls it unmerged, at tip, where the
// merge read it; the worktree that has it checked out is removed first when it has no changes. A report.Refusal says
// why the branch is kept, and any other error is a failure of git. No lock: each change is preceded by a fresh check.
func dropBranch(r *git.Repo, o report.IO, c settings.Config, slug, tip string) error {
	branch := "plan/" + slug
	keep := func(why, first string) error {
		return report.Refuse("the merge", why, first+"koryph merge "+slug+" again", "you")
	}
	// held is the worktree that has the branch, refused while the branch is being rebased or has moved from tip.
	held := func() (string, error) {
		wt, rebasing, err := planWorktree(r, slug)
		if err != nil {
			return "", err
		}
		if rebasing {
			return "", report.Refuse("the merge", branch+" is being rebased in "+wt,
				"koryph rebase --abort "+slug+", then koryph merge "+slug+" again", mergeWho(c))
		}
		if now, err := tipNow(r, slug); err != nil {
			return "", err
		} else if now != tip {
			return "", report.Refuse("the merge", fmt.Sprintf("%s moved from %.12s, where the merge left it", branch, tip),
				"the owner deletes it: git branch -D "+branch, "owner")
		}
		return wt, nil
	}
	wt, err := held()
	if err != nil {
		return err
	}
	if wt != "" {
		// The checkout the clone's git directory sits in, or one holding the directory koryph runs in.
		if in, err := filepath.Rel(wt, r.Top); wt == filepath.Dir(r.Common) ||
			err == nil && in != ".." && !strings.HasPrefix(in, ".."+string(filepath.Separator)) {
			return keep(branch+" is checked out in "+wt+", the clone's own checkout",
				"switch "+wt+" to another branch or detach it (git -C "+wt+" switch --detach), then ")
		}
		status, err := r.Must("-C", wt, "status", "--porcelain=v1", "-z", "--no-renames")
		if err != nil {
			return err
		}
		if status != "" {
			var files []string
			for _, entry := range strings.FieldsFunc(status, func(r rune) bool { return r == 0 }) {
				files = append(files, entry[3:])
			}
			return keep(wt+", which has "+branch+" checked out, has changes in "+strings.Join(files, ", "),
				"move what is needed out of "+wt+" and restore the rest, then ")
		}
		if now, err := held(); err != nil {
			return err
		} else if now != wt {
			return keep(wt+" no longer has "+branch+" checked out", "")
		}
		if _, err := r.Must("worktree", "remove", wt); err != nil {
			return keep("git could not remove "+wt+": "+report.Why(err), "fix what git reports, then ")
		}
		fmt.Fprintf(o.Out, "removed %s, the worktree of %s\n", wt, branch)
	}
	if now, err := held(); err != nil {
		return err
	} else if now != "" {
		return keep(branch+" is checked out in "+now+" now", "")
	}
	// git deletes the branch only at tip.
	if _, err := r.Must("update-ref", "-d", "refs/heads/"+branch, tip); err != nil {
		if _, moved := held(); moved != nil {
			return moved
		}
		return err
	}
	return nil
}

// dropMerged deletes plan/<slug> of a plan already done, as its merge would have, when its done commit counts and
// records as Branch: the tip the branch is still at. main stays as it is; nothing is signed or asked.
func dropMerged(r *git.Repo, o report.IO, c settings.Config, slug string) error {
	tip, err := plan.MergedTip(r, slug)
	if err != nil {
		return err
	}
	if tip == "" {
		return plan.RefuseMergedKept(r, slug)
	}
	err = dropBranch(r, o, c, slug, tip)
	var kept report.Refusal
	if errors.As(err, &kept) {
		kept.Why = plan.MergedWhy(r, slug) + ", but plan/" + slug + " is kept: " + kept.Why
		return kept
	}
	if err == nil {
		fmt.Fprintf(o.Out, "deleted plan/%s, which its merge left at %.12s\n", slug, tip)
	}
	return err
}
