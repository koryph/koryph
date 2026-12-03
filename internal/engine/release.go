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
	if !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$`).MatchString(v) {
		refuse("the release", "'"+v+"' is not a version MAJOR.MINOR.PATCH with an optional -suffix", "koryph release <version>", "owner")
	}
	tag := "v" + v
	requireCleanMain("the release")
	if _, code := git("fetch", "--quiet", "--no-tags", "origin"); code != 0 {
		refuse("the release", "origin cannot be reached", "check the network and origin's URL, then koryph release "+v+" again", "owner")
	}
	if remote, _ := git("rev-parse", "--verify", "--quiet", "refs/remotes/origin/main"); strings.TrimSpace(remote) != mainID {
		refuse("the release", "main is not equal to origin/main", "koryph push first, or fetch what origin has", "owner")
	}
	if file, ok := onMain("VERSION"); ok && strings.TrimSpace(file) != v {
		refuse("the release", "'"+v+"' is not VERSION ("+strings.TrimSpace(file)+")",
			"set VERSION in a plan, merge and push it, then koryph release $(cat VERSION)", "owner")
	}
	// With the checks above, an unchanged VERSION names a release that already exists.
	if must("tag", "--list", tag) != "" || must("ls-remote", "--tags", "origin", "refs/tags/"+tag) != "" {
		refuse("the release", "the tag "+tag+" already exists", "bump VERSION in a plan; a released tag is never moved", "owner")
	}
	key := signingKey("the release")
	// Every way out but a pushed tag, refusals and failures included (they unwind by panic), deletes the local tag.
	pushed := false
	defer func() {
		if !pushed {
			git("tag", "-d", tag)
		}
	}()
	cmd := exec.Command("git", "-c", "gpg.format=ssh", "-c", "user.signingkey="+key, "tag", "-s", "-m", v, tag, mainID)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fail("the signed tag %s failed (%v)", tag, err)
	}
	// The approvers alone: a release is the owner's, so no [autonomy] setting lets a delegate's key count.
	approvers, _ := onMain("trust/approvers")
	if _, code := withSigners(approvers, "tag", "-v", tag); code != 0 {
		refuse("the release", "the tag's signature does not verify against trust/approvers on main", "sign with a key listed there", "owner")
	}
	fmt.Print(must("--no-pager", "show", "--no-patch", tag))
	confirm("the release", mainID, "Push tag "+tag+"?")
	cmd = exec.Command("git", "push", "origin", "refs/tags/"+tag)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		refuse("the release", "git push did not succeed (output above), so no tag is left here", "fix what it reports, then koryph release "+v+" again", "owner")
	}
	pushed = true
}
