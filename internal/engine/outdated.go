// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
)

// Repository and Release are set by main: koryph's repository address, and the running version in a build
// from a commit, empty in a development build.
var Repository, Release string

// versionNumber is a release's number MAJOR.MINOR.PATCH, without leading zeros.
const versionNumber = `(?:0|[1-9]\d*)\.(?:0|[1-9]\d*)\.(?:0|[1-9]\d*)`

// releaseTag matches a whole line of git ls-remote's output that names a release tag v<MAJOR.MINOR.PATCH>.
var releaseTag = regexp.MustCompile(`(?m)^[0-9a-f]+\trefs/tags/v(` + versionNumber + `)$`)

// identifier is one dot-separated part of a pre-release: a number without leading zeros, or a word.
const identifier = `(?:0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*)`

// preRelease is a version's optional pre-release part, such as -rc.1.
const preRelease = `(?:-` + identifier + `(?:\.` + identifier + `)*)?`

// compareVersions compares versions by semantic versioning's precedence: number by number, then a pre-release
// before its release, then pre-releases part by part, numbers before words and fewer parts first.
func compareVersions(a, b string) int {
	// Without leading zeros the longer number is larger, so numbers of any length compare as text.
	numbers := func(x, y string) int { return cmp.Or(cmp.Compare(len(x), len(y)), strings.Compare(x, y)) }
	aNumber, aPre, _ := strings.Cut(a, "-")
	bNumber, bPre, _ := strings.Cut(b, "-")
	c := slices.CompareFunc(strings.Split(aNumber, "."), strings.Split(bNumber, "."), numbers)
	switch {
	case c != 0 || aPre == bPre:
		return c
	case aPre == "":
		return 1
	case bPre == "":
		return -1
	}
	return slices.CompareFunc(strings.Split(aPre, "."), strings.Split(bPre, "."), func(x, y string) int {
		xNumber, yNumber := strings.Trim(x, "0123456789") == "", strings.Trim(y, "0123456789") == ""
		switch {
		case xNumber && yNumber:
			return numbers(x, y)
		case xNumber:
			return -1
		case yNumber:
			return 1
		}
		return strings.Compare(x, y)
	})
}

// koryphReleases reads the release tags of koryph's repository, refused as what when this build names none; it
// returns the newest release, empty when there is none, every release, and whether the repository was reached.
func koryphReleases(what string) (newest string, all []string, reached bool) {
	if Repository == "" {
		report.Refuse(what, "this build names no repository", "use a koryph built by its flake", "you")
	}
	out, code := git.Run("ls-remote", "--refs", "--tags", Repository)
	if code != 0 {
		return "", nil, false
	}
	all = []string{}
	for _, m := range releaseTag.FindAllStringSubmatch(out, -1) {
		all = append(all, m[1])
		if newest == "" || compareVersions(m[1], newest) > 0 {
			newest = m[1]
		}
	}
	return newest, all, true
}

// releaseTags is koryphReleases for command, refused as what when the repository cannot be reached.
func releaseTags(what, command string) (string, []string) {
	newest, all, reached := koryphReleases(what)
	if !reached {
		report.Refuse(what, "koryph's repository "+Repository+" cannot be reached",
			"check the network, then koryph "+command+" again", "you")
	}
	return newest, all
}

// newerRelease is whether newest is a release newer than the running koryph's; never in a development build.
func newerRelease(newest string) bool {
	return Release != "" && newest != "" && compareVersions(newest, Release) > 0
}

func checkRelease() {
	newest, _ := releaseTags("the release check", "outdated")
	fmt.Printf("running  %s\nnewest   %s\n", cmp.Or(Release, "development build, no release to compare"),
		cmp.Or(newest, "none, the repository has no release"))
	if Release != "" {
		fmt.Printf("newer    %s\n", map[bool]string{true: "yes", false: "no"}[newerRelease(newest)])
	}
}
