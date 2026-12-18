// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package workflow

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
	"github.com/koryph/koryph/internal/setup"
)

// Push lists main's commits that origin does not have, with their signatures, and pushes them once confirmed where
// autonomy.push is owner.
func Push(r *git.Repo, o report.IO) error {
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	if err := r.RequireCleanMain("the push"); err != nil {
		return err
	}
	hooks, err := r.CommonDir("hooks")
	if err != nil {
		return err
	}
	if installed, err := setup.HooksInstalled(r, hooks); err != nil {
		return err
	} else if !installed {
		return report.Refuse(
			"the push",
			"the hooks are not enabled in this clone, so the pre-push hook would not check the merge records",
			"koryph setup",
			"owner",
		)
	}
	// git's own output tells an unreachable origin from a rejected key.
	fetch := exec.Command("git", "fetch", "--quiet", "origin")
	fetch.Dir, fetch.Stderr = r.Top, o.Err
	if err := o.Run(fetch); err != nil {
		return report.Refuse("the push", "git fetch origin did not succeed (output above)",
			"fix what it reports, then koryph push again", "owner")
	}
	// All of main before the first push.
	rng := r.MainID
	if remote, code, err := r.Run("rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+r.Main); err != nil {
		return err
	} else if code == 0 {
		rng = strings.TrimSpace(remote) + ".." + r.MainID
	}
	if pending, err := r.Must("rev-list", rng); err != nil {
		return err
	} else if pending == "" {
		fmt.Fprintln(o.Out, "nothing to push")
		return nil
	}
	approvers, _, err := r.OnMain("trust/approvers")
	if err != nil {
		return err
	}
	delegates, _, err := r.OnMain("trust/delegates")
	if err != nil {
		return err
	}
	listing, err := r.MustWithSigners(approvers+"\n"+delegates, "log", "--abbrev=12", "--format=  %h %G? %s", rng)
	if err != nil {
		return err
	}
	fmt.Fprint(o.Out, "Commits to push (signature: G good, N none):\n"+listing)
	if c.Autonomy["push"] == "owner" {
		if err := report.Confirm(o, "the push", r.MainID, "Push these to origin/"+r.Main+"?"); err != nil {
			return err
		}
	}
	// The confirmed commit, not whatever main points at by now.
	cmd := exec.Command("git", "push", "origin", r.MainID+":"+r.MainRef())
	cmd.Dir, cmd.Stdout, cmd.Stderr = r.Top, o.Out, o.Err
	if err := o.Run(cmd); err != nil {
		return report.Refuse("the push", "git push did not succeed (output above)",
			"fix what it reports, then koryph push again", "owner")
	}
	return nil
}
