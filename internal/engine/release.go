// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

func release(v string) {
	loadConfig()
	if !regexp.MustCompile(`^` + versionNumber + preRelease + `$`).MatchString(v) {
		refuse(
			"the release",
			"'"+v+"' is not a version MAJOR.MINOR.PATCH with an optional -pre.release part",
			"koryph release <version>",
			"owner",
		)
	}
	tag := "v" + v
	requireCleanMain("the release")
	if remote, code := git("ls-remote", "origin", mainRef()); code != 0 {
		refuse(
			"the release",
			"origin cannot be reached",
			"check the network and origin's URL, then koryph release "+v+" again",
			"owner",
		)
	} else if !strings.Contains("\n"+remote, "\n"+mainID+"\t"+mainRef()+"\n") {
		refuse(
			"the release",
			mainBranch()+" is not equal to origin/"+mainBranch(),
			"koryph push first, or fetch what origin has",
			"owner",
		)
	}
	if file, ok := onMain("VERSION"); ok && strings.TrimRight(file, "\n") != v {
		refuse("the release", "'"+v+"' is not VERSION ("+strings.TrimRight(file, "\n")+")",
			"set VERSION in a plan, merge and push it, then koryph release $(cat VERSION)", "owner")
	}
	if must("tag", "--list", tag) != "" || must("ls-remote", "--tags", "origin", "refs/tags/"+tag) != "" {
		refuse(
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
		"user.signingkey="+signingKey("the release"),
		"tag",
		"-s",
		"-m",
		v,
		tag,
		mainID,
	)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fail("the signed tag %s failed (%v)", tag, err)
	}
	// From here every way out but a pushed tag runs git tag -d on the tag this run made; refusals unwind by panic too.
	pushed := false
	defer func() {
		if !pushed {
			git("tag", "-d", tag)
		}
	}()
	// The approvers alone: no [autonomy] setting lets a delegate's key count.
	approvers, _ := onMain("trust/approvers")
	if _, code := withSigners(approvers, "tag", "-v", tag); code != 0 {
		refuse(
			"the release",
			"the tag's signature does not verify against trust/approvers on "+mainBranch(),
			"sign with a key listed there",
			"owner",
		)
	}
	fmt.Print(must("--no-pager", "show", "--no-patch", tag))
	confirm("the release", mainID, "Push tag "+tag+"?")
	cmd = exec.Command("git", "push", "origin", "refs/tags/"+tag)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		refuse(
			"the release",
			"git push did not succeed (output above), so no tag is left here",
			"fix what it reports, then koryph release "+v+" again",
			"owner",
		)
	}
	pushed = true
}
