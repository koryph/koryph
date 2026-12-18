// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package release holds release, release next, outdated, upgrade and koryph stats, with the version
// order.
package release

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
)

// Run tags main as release v, signed, and pushes the tag once the owner confirms it.
func Run(r *git.Repo, o report.IO, v string) error {
	if _, err := settings.Load(r); err != nil {
		return err
	}
	if !regexp.MustCompile(`^` + VersionNumber + PreRelease + `$`).MatchString(v) {
		return report.Refuse(
			"the release",
			"'"+v+"' is not a version MAJOR.MINOR.PATCH with an optional -pre.release part",
			"koryph release <version>",
			"owner",
		)
	}
	tag := "v" + v
	if err := r.RequireCleanMain("the release"); err != nil {
		return err
	}
	remote, unreached, err := r.LsRemote("origin", r.MainRef())
	switch {
	case err != nil:
		return err
	case unreached != "":
		return report.Refuse(
			"the release",
			"origin cannot be reached ("+unreached+")",
			"check the network and origin's URL, then koryph release "+v+" again",
			"owner",
		)
	case !strings.Contains("\n"+remote, "\n"+r.MainID+"\t"+r.MainRef()+"\n"):
		return report.Refuse(
			"the release",
			r.Main+" is not equal to origin/"+r.Main,
			"koryph push first, or fetch what origin has",
			"owner",
		)
	}
	file, ok, err := r.OnMain("VERSION")
	if err != nil {
		return err
	}
	if ok && strings.TrimRight(file, "\n") != v {
		return report.Refuse("the release", "'"+v+"' is not VERSION ("+strings.TrimRight(file, "\n")+")",
			"set VERSION in a plan, merge and push it, then koryph release $(cat VERSION)", "owner")
	}
	if exists, err := tagged(r, tag); err != nil {
		return err
	} else if exists {
		return report.Refuse(
			"the release",
			"the tag "+tag+" already exists",
			"bump VERSION in a plan; a released tag is never moved",
			"owner",
		)
	}
	key, err := r.SigningKey("the release")
	if err != nil {
		return err
	}
	cmd := exec.Command("git", "-c", "gpg.format=ssh", "-c", "user.signingkey="+key, "tag", "-s", "-m", v, tag, r.MainID)
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = r.Top, os.Stdin, o.Out, o.Err
	report.Progress(o.Err, o.Log, "release", "signing the tag "+tag)
	if err := o.Run(cmd); err != nil {
		return report.Fail("the signed tag %s failed (%v)", tag, err)
	}
	// From here every way out but a pushed tag deletes the tag this run made, and reports a deletion that fails.
	untag := func() error {
		_, err := r.Must("tag", "-d", tag)
		return err
	}
	if err := verifyTag(r, o, tag); err != nil {
		return report.Undone(err, untag(), "the tag "+tag)
	}
	cmd = exec.Command("git", "push", "origin", "refs/tags/"+tag)
	cmd.Dir, cmd.Stdout, cmd.Stderr = r.Top, o.Out, o.Err
	report.Progress(o.Err, o.Log, "release", "pushing the tag "+tag+" to origin")
	if err := o.Run(cmd); err != nil {
		undo := untag()
		why := "git push did not succeed (output above)"
		if undo == nil {
			why += ", so no tag is left here"
		}
		refusal := report.Refuse("the release", why, "fix what it reports, then koryph release "+v+" again", "owner")
		return report.Undone(refusal, undo, "the tag "+tag)
	}
	return nil
}

// tagged is whether tag exists here or, failing that, on origin.
func tagged(r *git.Repo, tag string) (bool, error) {
	if here, err := r.Must("tag", "--list", tag); here != "" || err != nil {
		return here != "", err
	}
	there, err := r.Must("ls-remote", "--tags", "origin", "refs/tags/"+tag)
	return there != "", err
}

// verifyTag refuses tag unless its signature verifies against the approvers on main, and then unless the owner,
// shown it, confirms its push.
func verifyTag(r *git.Repo, o report.IO, tag string) error {
	// The approvers alone: no [autonomy] setting lets a delegate's key count.
	approvers, _, err := r.OnMain("trust/approvers")
	if err != nil {
		return err
	}
	if _, code, err := r.WithSigners(approvers, "tag", "-v", tag); err != nil {
		return err
	} else if code != 0 {
		return report.Refuse(
			"the release",
			"the tag's signature does not verify against trust/approvers on "+r.Main,
			"sign with a key listed there",
			"owner",
		)
	}
	shown, err := r.Must("--no-pager", "show", "--no-patch", tag)
	if err != nil {
		return err
	}
	fmt.Fprint(o.Out, shown)
	return report.Confirm(o, "the release", r.MainID, "Push tag "+tag+"?")
}
