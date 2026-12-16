// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
	ksetup "github.com/koryph/koryph/internal/setup"
)

func push(r *git.Repo, o report.IO) {
	c := ksettings.Load(r)
	r.RequireCleanMain("the push")
	if !ksetup.HooksInstalled(r, r.CommonDir("hooks")) {
		report.Refuse(
			"the push",
			"the hooks are not enabled in this clone, so the pre-push hook would not check the merge records",
			"koryph setup",
			"owner",
		)
	}
	// git's own output tells an unreachable origin from a rejected key.
	fetch := exec.Command("git", "fetch", "--quiet", "origin")
	fetch.Dir, fetch.Stderr = r.Top, o.Err
	if err := fetch.Run(); err != nil {
		report.Refuse(
			"the push",
			"git fetch origin did not succeed (output above)",
			"fix what it reports, then koryph push again",
			"owner",
		)
	}
	// All of main before the first push.
	rng := r.MainID
	if remote, code := r.Run("rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+r.Main); code == 0 {
		rng = strings.TrimSpace(remote) + ".." + r.MainID
	}
	if r.Must("rev-list", rng) == "" {
		fmt.Fprintln(o.Out, "nothing to push")
		return
	}
	approvers, _ := r.OnMain("trust/approvers")
	delegates, _ := r.OnMain("trust/delegates")
	listing, code := r.WithSigners(approvers+"\n"+delegates, "log", "--abbrev=12", "--format=  %h %G? %s", rng)
	if code != 0 {
		report.Fail("git log of the commits to push failed with exit status %d", code)
	}
	fmt.Fprint(o.Out, "Commits to push (signature: G good, N none):\n"+listing)
	if c.Autonomy["push"] == "owner" {
		report.Confirm(o, "the push", r.MainID, "Push these to origin/"+r.Main+"?")
	}
	// The confirmed commit, not whatever main points at by now.
	cmd := exec.Command("git", "push", "origin", r.MainID+":"+r.MainRef())
	cmd.Dir, cmd.Stdout, cmd.Stderr = r.Top, o.Out, o.Err
	if err := cmd.Run(); err != nil {
		report.Refuse(
			"the push",
			"git push did not succeed (output above)",
			"fix what it reports, then koryph push again",
			"owner",
		)
	}
}
