// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
)

func release(v string) {
	ksettings.Load()
	if !regexp.MustCompile(`^` + versionNumber + preRelease + `$`).MatchString(v) {
		report.Refuse(
			"the release",
			"'"+v+"' is not a version MAJOR.MINOR.PATCH with an optional -pre.release part",
			"koryph release <version>",
			"owner",
		)
	}
	tag := "v" + v
	git.RequireCleanMain("the release")
	if remote, code := git.Run("ls-remote", "origin", git.MainRef()); code != 0 {
		report.Refuse(
			"the release",
			"origin cannot be reached",
			"check the network and origin's URL, then koryph release "+v+" again",
			"owner",
		)
	} else if !strings.Contains("\n"+remote, "\n"+git.MainID+"\t"+git.MainRef()+"\n") {
		report.Refuse(
			"the release",
			git.MainBranch()+" is not equal to origin/"+git.MainBranch(),
			"koryph push first, or fetch what origin has",
			"owner",
		)
	}
	if file, ok := git.OnMain("VERSION"); ok && strings.TrimRight(file, "\n") != v {
		report.Refuse("the release", "'"+v+"' is not VERSION ("+strings.TrimRight(file, "\n")+")",
			"set VERSION in a plan, merge and push it, then koryph release $(cat VERSION)", "owner")
	}
	if git.Must("tag", "--list", tag) != "" || git.Must("ls-remote", "--tags", "origin", "refs/tags/"+tag) != "" {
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
		"user.signingkey="+git.SigningKey("the release"),
		"tag",
		"-s",
		"-m",
		v,
		tag,
		git.MainID,
	)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		report.Fail("the signed tag %s failed (%v)", tag, err)
	}
	// From here every way out but a pushed tag runs git tag -d on the tag this run made; refusals unwind by panic too.
	pushed := false
	defer func() {
		if !pushed {
			git.Run("tag", "-d", tag)
		}
	}()
	// The approvers alone: no [autonomy] setting lets a delegate's key count.
	approvers, _ := git.OnMain("trust/approvers")
	if _, code := git.WithSigners(approvers, "tag", "-v", tag); code != 0 {
		report.Refuse(
			"the release",
			"the tag's signature does not verify against trust/approvers on "+git.MainBranch(),
			"sign with a key listed there",
			"owner",
		)
	}
	fmt.Print(git.Must("--no-pager", "show", "--no-patch", tag))
	report.Confirm("the release", git.MainID, "Push tag "+tag+"?")
	cmd = exec.Command("git", "push", "origin", "refs/tags/"+tag)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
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
