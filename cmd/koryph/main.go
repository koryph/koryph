// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Command koryph runs the workflow's guards and steps in a project.
package main

import (
	"cmp"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/koryph/koryph/assets"
	"github.com/koryph/koryph/internal/cli"
)

// Set by the flake's linker flags; date is the commit's, in UTC, source a piece of the
// filtered source's store-path hash, tools the directories of the tools the commands run, and
// repository koryph's repository address.
var version, commit, date, source, nixpkgs, tools, repository string

func main() {
	// SplitList gives no entry for an unset PATH, as an empty entry would name the current directory.
	sep, path := string(os.PathListSeparator), os.Getenv("PATH")
	if tools != "" && !strings.HasPrefix(path+sep, tools+sep) {
		os.Setenv("PATH", strings.Join(append([]string{tools}, filepath.SplitList(path)...), sep))
	}
	b := cli.Build{
		Assets:     assets.FS,
		Stamp:      version + " " + source,
		Repository: repository,
		Version:    versionText(),
		Now:        time.Now,
		Tools:      tools,
		User:       systemRecord,
	}
	if commit != "" {
		b.Release = version
	}
	os.Exit(cli.Command(os.Args[1:], b, os.Stdout, os.Stderr))
}

// systemRecord is the system's record of the user koryph runs as, an error without one.
func systemRecord() (*user.User, error) {
	// In a build without cgo os/user makes up a missing record from USER and HOME.
	if name, set := os.LookupEnv("USER"); set {
		os.Unsetenv("USER")
		defer os.Setenv("USER", name)
	}
	return user.LookupId(strconv.Itoa(os.Getuid()))
}

// versionText is what koryph version prints: the version, then a line for each fact the build holds.
func versionText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "koryph %s\n", version)
	for _, fact := range [][2]string{
		{"commit", cmp.Or(commit, "development build")},
		{"date", date},
		{"source", source},
		{"go", runtime.Version()},
		{"system", runtime.GOOS + "/" + runtime.GOARCH},
		{"nixpkgs", nixpkgs},
	} {
		if fact[1] != "" {
			fmt.Fprintf(&b, "%-8s %s\n", fact[0], fact[1])
		}
	}
	return b.String()
}
