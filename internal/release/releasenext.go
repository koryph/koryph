// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package release

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
)

// conventional matches a Conventional Commit subject: its type, scope, breaking mark and description.
var conventional = regexp.MustCompile(`^([a-z0-9-]+)(?:\(([^()]+)\))?(!?): (.+)$`)

// Next prints the next version, v when named, and the notes of the commits since the last release.
func Next(r *git.Repo, o report.IO, v string) error {
	if v != "" && !regexp.MustCompile(`^`+VersionNumber+PreRelease+`$`).MatchString(v) {
		return report.Refuse("the next release", "'"+v+"' is not a version MAJOR.MINOR.PATCH with an optional "+
			"-pre.release part, written without a leading v", "koryph release next [<version>]", "owner")
	}
	last, newest, err := mergedReleaseTags(r, "HEAD")
	if err != nil {
		return err
	}
	since := "HEAD"
	if last != "" {
		since = "v" + last + "..HEAD"
	}
	// Newest commit first; a message holds no NUL, and an abbreviated id no unit separator.
	notes := map[string][]string{}
	log, err := r.Must("log", "-z", "--format=%h%x1f%B", since)
	if err != nil {
		return err
	}
	for _, record := range strings.Split(log, "\x00") {
		id, message, _ := strings.Cut(record, "\x1f")
		subject, body, _ := strings.Cut(message, "\n")
		m := conventional.FindStringSubmatch(subject)
		if m == nil {
			continue
		}
		line := "- " + m[4] + " (" + id + ")"
		if m[2] != "" {
			line = "- **" + m[2] + ":** " + m[4] + " (" + id + ")"
		}
		switch {
		case m[3] == "!" || regexp.MustCompile(`(?m)^BREAKING[ -]CHANGE:`).MatchString(body):
			notes["Breaking changes"] = append(notes["Breaking changes"], line)
		case m[1] == "feat":
			notes["Features"] = append(notes["Features"], line)
		case m[1] == "fix":
			notes["Fixes"] = append(notes["Fixes"], line)
		}
	}
	if v == "" {
		if v, err = nextVersion(last, notes); err != nil {
			return err
		}
	}
	if tag, err := r.Must("tag", "--list", "v"+v); err != nil {
		return err
	} else if tag != "" {
		return report.Refuse("the next release", "the tag v"+v+" already exists",
			"name a version that has no tag: koryph release next <version>", "owner")
	}
	if newest != "" && CompareVersions(v, newest) <= 0 {
		return report.Refuse("the next release", v+" is not greater than the release tag v"+newest+" merged into HEAD",
			"name a version greater than "+newest+": koryph release next <version>", "owner")
	}
	text := ""
	for _, heading := range []string{"Breaking changes", "Features", "Fixes"} {
		if len(notes[heading]) > 0 {
			text += "\n### " + heading + "\n\n" + strings.Join(notes[heading], "\n") + "\n"
		}
	}
	if text == "" {
		text = "\nNo breaking changes, features or fixes in this release.\n"
	}
	fmt.Fprint(o.Out, "version "+v+"\n"+text)
	return nil
}

// mergedReleaseTags returns the newest release tag merged into rev that is not a pre-release, and the
// newest of them all, as versions without the leading v; empty when there is none.
func mergedReleaseTags(r *git.Repo, rev string) (last, newest string, err error) {
	merged, err := r.Must("tag", "--merged", rev)
	if err != nil {
		return "", "", err
	}
	tags := regexp.MustCompile(`(?m)^v(` + VersionNumber + PreRelease + `)$`)
	for _, m := range tags.FindAllStringSubmatch(merged, -1) {
		if !strings.Contains(m[1], "-") && (last == "" || CompareVersions(m[1], last) > 0) {
			last = m[1]
		}
		if newest == "" || CompareVersions(m[1], newest) > 0 {
			newest = m[1]
		}
	}
	return last, newest, nil
}

// nextVersion calculates the version after release last from the notes of the commits since it.
func nextVersion(last string, notes map[string][]string) (string, error) {
	if last == "" {
		return "", report.Refuse(
			"the next release",
			"the project has no release tag v<MAJOR.MINOR.PATCH> merged into HEAD to count from",
			"name the version: koryph release next <version>",
			"owner",
		)
	}
	n := strings.Split(last, ".")
	// Numbers of any length, as tags may hold.
	increment := func(number string) string {
		i, _ := new(big.Int).SetString(number, 10)
		return i.Add(i, big.NewInt(1)).String()
	}
	switch {
	case len(notes["Breaking changes"]) > 0 && n[0] != "0":
		return increment(n[0]) + ".0.0", nil
	case len(notes["Breaking changes"]) > 0 || len(notes["Features"]) > 0:
		return n[0] + "." + increment(n[1]) + ".0", nil
	case len(notes["Fixes"]) > 0:
		return n[0] + "." + n[1] + "." + increment(n[2]), nil
	}
	return "", report.Refuse("the next release", "no commit since v"+last+" is a feat, a fix or a breaking change",
		"name the version: koryph release next <version>", "owner")
}
