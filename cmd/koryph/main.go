// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Command koryph runs the workflow's guards and steps in a project.
package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/koryph/koryph/assets"
	"github.com/koryph/koryph/internal/engine"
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
	b := engine.Build{Assets: assets.FS, Stamp: version + " " + source, Repository: repository}
	if commit != "" {
		b.Release = version
	}
	if len(os.Args) > 2 && os.Args[1] == "hook" {
		os.Exit(engine.Hook(os.Args[2], os.Args[3:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Printf("koryph %s\n", version)
		for _, l := range [][2]string{{"commit", cmp.Or(commit, "development build")}, {"date", date}, {"source", source},
			{"go", runtime.Version()}, {"system", runtime.GOOS + "/" + runtime.GOARCH}, {"nixpkgs", nixpkgs}} {
			if l[1] != "" {
				fmt.Printf("%-8s %s\n", l[0], l[1])
			}
		}
		return
	}
	out, status := os.Stdout, 0
	if len(os.Args) > 1 {
		if status, ok := engine.Command(os.Args[1], os.Args[2:], b, os.Stdout, os.Stderr); ok {
			os.Exit(status)
		}
		out, status = os.Stderr, 2
	}
	fmt.Fprintln(out, "usage: koryph COMMAND\n  version\n  hook NAME [ARG...]")
	for _, line := range engine.Usage {
		fmt.Fprintln(out, "  "+line)
	}
	os.Exit(status)
}
