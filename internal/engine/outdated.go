// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
)

// Repository and Release are set by main: koryph's repository address, and the running version in a build
// from a commit, empty in a development build.
var Repository, Release string

// releaseTag matches a release in git ls-remote's output; nine digits at most keep each number an int.
var releaseTag = regexp.MustCompile(`(?m)\trefs/tags/v([0-9]{1,9}\.[0-9]{1,9}\.[0-9]{1,9})$`)

// semver is version's MAJOR, MINOR and PATCH; a -suffix is not read.
func semver(version string) []int {
	n := make([]int, 3)
	fmt.Sscanf(version, "%d.%d.%d", &n[0], &n[1], &n[2])
	return n
}

func checkRelease() {
	if Repository == "" {
		refuse("the release check", "this build names no repository", "use a koryph built by its flake", "you")
	}
	out, code := git("ls-remote", "--tags", Repository)
	if code != 0 {
		refuse("the release check", "koryph's repository "+Repository+" cannot be reached",
			"check the network, then koryph outdated again", "you")
	}
	newest := ""
	for _, m := range releaseTag.FindAllStringSubmatch(out, -1) {
		if newest == "" || slices.Compare(semver(m[1]), semver(newest)) > 0 {
			newest = m[1]
		}
	}
	fmt.Printf("running  %s\nnewest   %s\n", cmp.Or(Release, "development build, no release to compare"),
		cmp.Or(newest, "none, the repository has no release"))
	if Release != "" {
		// A running pre-release (1.2.0-rc.1) is older than the release of the same number.
		c := slices.Compare(semver(newest), semver(Release))
		newer := newest != "" && (c > 0 || c == 0 && newest != Release)
		fmt.Printf("newer    %s\n", map[bool]string{true: "yes", false: "no"}[newer])
	}
}
