// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package release

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
)

// VersionNumber is a release's number MAJOR.MINOR.PATCH, without leading zeros.
const VersionNumber = `(?:0|[1-9]\d*)\.(?:0|[1-9]\d*)\.(?:0|[1-9]\d*)`

// releaseTag matches a whole line of git ls-remote's output that names a release tag v<MAJOR.MINOR.PATCH>.
var releaseTag = regexp.MustCompile(`(?m)^[0-9a-f]+\trefs/tags/v(` + VersionNumber + `)$`)

// identifier is one dot-separated part of a pre-release: a number without leading zeros, or a word.
const identifier = `(?:0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*)`

// PreRelease is a version's optional pre-release part, such as -rc.1.
const PreRelease = `(?:-` + identifier + `(?:\.` + identifier + `)*)?`

// CompareVersions compares versions by semantic versioning's precedence: number by number, then a pre-release
// before its release, then pre-releases part by part, numbers before words and fewer parts first.
func CompareVersions(a, b string) int {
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
// returns the newest release, empty when there is none, every release, why the repository cannot be reached, empty when
// it was, and the failure of git that cannot run.
func koryphReleases(r *git.Repo, repository, what string) (newest string, all []string, unreached string, err error) {
	if repository == "" {
		return "", nil, "", report.Refuse(what, "this build names no repository", "use a koryph built by its flake", "you")
	}
	out, unreached, err := r.LsRemote("--refs", "--tags", repository)
	switch {
	case err != nil:
		return "", nil, "", err
	case unreached != "":
		return "", nil, "koryph's repository " + repository + " cannot be reached (" + unreached + ")", nil
	}
	all = []string{}
	for _, m := range releaseTag.FindAllStringSubmatch(out, -1) {
		all = append(all, m[1])
		if newest == "" || CompareVersions(m[1], newest) > 0 {
			newest = m[1]
		}
	}
	return newest, all, "", nil
}

// releaseTags is koryphReleases for command, refused as what when the repository cannot be reached.
func releaseTags(r *git.Repo, repository, what, command string) (string, []string, error) {
	newest, all, unreached, err := koryphReleases(r, repository, what)
	if unreached != "" {
		err = report.Refuse(what, unreached, "check the network, then koryph "+command+" again", "you")
	}
	return newest, all, err
}

// newerRelease is whether newest is a release newer than the running koryph's; never in a development build.
func newerRelease(running, newest string) bool {
	return running != "" && newest != "" && CompareVersions(newest, running) > 0
}

// Check prints the running koryph's release, the newest in koryph's repository, and whether that one is newer.
func Check(r *git.Repo, o report.IO, repository, running string) error {
	newest, _, err := releaseTags(r, repository, "the release check", "outdated")
	if err != nil {
		return err
	}
	fmt.Fprintf(o.Out, "running  %s\nnewest   %s\n", cmp.Or(running, "development build, no release to compare"),
		cmp.Or(newest, "none, the repository has no release"))
	if running != "" {
		fmt.Fprintf(o.Out, "newer    %s\n", map[bool]string{true: "yes", false: "no"}[newerRelease(running, newest)])
	}
	return nil
}
