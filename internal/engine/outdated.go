// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Repository and Release are set by main: koryph's repository address, and the running version in a build
// from a commit, empty in a development build.
var Repository, Release string

// releaseTag matches a whole line of git ls-remote's output that names a release tag v<MAJOR.MINOR.PATCH>.
var releaseTag = regexp.MustCompile(
	`(?m)^[0-9a-f]+\trefs/tags/v((?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*))$`,
)

// compareVersions compares versions a and b number by number. The numbers have no leading zeros, so the
// longer is the larger and digit strings of one length compare as numbers, however long.
func compareVersions(a, b string) int {
	return slices.CompareFunc(strings.Split(a, "."), strings.Split(b, "."), func(x, y string) int {
		return cmp.Or(cmp.Compare(len(x), len(y)), strings.Compare(x, y))
	})
}

func checkRelease() {
	if Repository == "" {
		refuse("the release check", "this build names no repository", "use a koryph built by its flake", "you")
	}
	out, code := git("ls-remote", "--refs", "--tags", Repository)
	if code != 0 {
		refuse("the release check", "koryph's repository "+Repository+" cannot be reached",
			"check the network, then koryph outdated again", "you")
	}
	newest := ""
	for _, m := range releaseTag.FindAllStringSubmatch(out, -1) {
		if newest == "" || compareVersions(m[1], newest) > 0 {
			newest = m[1]
		}
	}
	fmt.Printf("running  %s\nnewest   %s\n", cmp.Or(Release, "development build, no release to compare"),
		cmp.Or(newest, "none, the repository has no release"))
	if Release != "" {
		// A running pre-release (1.2.0-rc.1) is older than the release of the same number.
		number, _, _ := strings.Cut(Release, "-")
		c := compareVersions(newest, number)
		newer := newest != "" && (c > 0 || c == 0 && number != Release)
		fmt.Printf("newer    %s\n", map[bool]string{true: "yes", false: "no"}[newer])
	}
}
