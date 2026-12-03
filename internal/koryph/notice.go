// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package koryph

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// Source is where koryph releases are tagged.
const Source = "https://github.com/koryph/koryph"

// Cache remembers the highest release tag, looked up at most once a day.
type Cache struct {
	File string
	Now  func() time.Time
	Tags func() ([]byte, error) // `git ls-remote --tags` output
}

var tagLine = regexp.MustCompile(`(?m)\trefs/tags/v(\d+\.\d+\.\d+)$`)

// Latest returns the cached highest version, asking Tags first when the answer is a day old.
// A failed lookup keeps the old answer and counts as today's lookup, so an offline machine
// does not retry on every command. The file is "<unix time> <version>".
func (c Cache) Latest() string {
	var stamp int64
	var latest string
	if b, err := os.ReadFile(c.File); err == nil {
		fmt.Sscanf(string(b), "%d %s", &stamp, &latest)
	}
	if c.Now().Sub(time.Unix(stamp, 0)) < 24*time.Hour {
		return latest
	}
	if out, err := c.Tags(); err == nil {
		for _, m := range tagLine.FindAllSubmatch(out, -1) {
			if latest == "" || semver(latest).less(semver(string(m[1]))) {
				latest = string(m[1])
			}
		}
	}
	os.MkdirAll(filepath.Dir(c.File), 0o755)
	os.WriteFile(c.File, []byte(fmt.Sprintf("%d %s\n", c.Now().Unix(), latest)), 0o644)
	return latest
}

// Notice prints one line when latest is newer than current: how to get it, or that the pin
// holds the project back.
func Notice(out io.Writer, current, pin, latest string) {
	switch {
	case latest == "" || !semver(current).less(semver(latest)):
	case pin != "" && !withinPin(pin, latest):
		fmt.Fprintf(out, "koryph %s is available; this project is pinned to %s\n", latest, pin)
	default:
		fmt.Fprintf(out, "koryph %s is available (this is %s): build it from the signed tag v%s, then run koryph update\n", latest, current, latest)
	}
}
