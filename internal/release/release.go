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

func Run(r *git.Repo, o report.IO, v string) {
	settings.Load(r)
	if !regexp.MustCompile(`^` + VersionNumber + PreRelease + `$`).MatchString(v) {
		report.Refuse(
			"the release",
			"'"+v+"' is not a version MAJOR.MINOR.PATCH with an optional -pre.release part",
			"koryph release <version>",
			"owner",
		)
	}
	tag := "v" + v
	r.RequireCleanMain("the release")
	if remote, code := r.Run("ls-remote", "origin", r.MainRef()); code != 0 {
		report.Refuse(
			"the release",
			"origin cannot be reached",
			"check the network and origin's URL, then koryph release "+v+" again",
			"owner",
		)
	} else if !strings.Contains("\n"+remote, "\n"+r.MainID+"\t"+r.MainRef()+"\n") {
		report.Refuse(
			"the release",
			r.Main+" is not equal to origin/"+r.Main,
			"koryph push first, or fetch what origin has",
			"owner",
		)
	}
	if file, ok := r.OnMain("VERSION"); ok && strings.TrimRight(file, "\n") != v {
		report.Refuse("the release", "'"+v+"' is not VERSION ("+strings.TrimRight(file, "\n")+")",
			"set VERSION in a plan, merge and push it, then koryph release $(cat VERSION)", "owner")
	}
	if r.Must("tag", "--list", tag) != "" || r.Must("ls-remote", "--tags", "origin", "refs/tags/"+tag) != "" {
		report.Refuse(
			"the release",
			"the tag "+tag+" already exists",
			"bump VERSION in a plan; a released tag is never moved",
			"owner",
		)
	}
	cmd := exec.Command(
		"git",
		"-c",
		"gpg.format=ssh",
		"-c",
		"user.signingkey="+r.SigningKey("the release"),
		"tag",
		"-s",
		"-m",
		v,
		tag,
		r.MainID,
	)
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = r.Top, os.Stdin, o.Out, o.Err
	if err := cmd.Run(); err != nil {
		report.Fail("the signed tag %s failed (%v)", tag, err)
	}
	// From here every way out but a pushed tag runs git tag -d on the tag this run made; refusals unwind by panic too.
	pushed := false
	defer func() {
		if !pushed {
			r.Run("tag", "-d", tag)
		}
	}()
	// The approvers alone: no [autonomy] setting lets a delegate's key count.
	approvers, _ := r.OnMain("trust/approvers")
	if _, code := r.WithSigners(approvers, "tag", "-v", tag); code != 0 {
		report.Refuse(
			"the release",
			"the tag's signature does not verify against trust/approvers on "+r.Main,
			"sign with a key listed there",
			"owner",
		)
	}
	fmt.Fprint(o.Out, r.Must("--no-pager", "show", "--no-patch", tag))
	report.Confirm(o, "the release", r.MainID, "Push tag "+tag+"?")
	cmd = exec.Command("git", "push", "origin", "refs/tags/"+tag)
	cmd.Dir, cmd.Stdout, cmd.Stderr = r.Top, o.Out, o.Err
	if err := cmd.Run(); err != nil {
		report.Refuse(
			"the release",
			"git push did not succeed (output above), so no tag is left here",
			"fix what it reports, then koryph release "+v+" again",
			"owner",
		)
	}
	pushed = true
}
