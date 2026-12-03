// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Command koryph installs the shared workflow into a project and checks it.
package main

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/koryph/koryph/assets"
	"github.com/koryph/koryph/internal/engine"
	"github.com/koryph/koryph/internal/koryph"
)

// Set by the flake's linker flags; date is the commit's, in UTC, and source a piece of the
// filtered source's store-path hash.
var version, orcaMin, commit, date, source, nixpkgs string

const usage = "usage: koryph version | init [DIR] [--dry-run] | update [DIR] [--dry-run] | check [DIR]"

func main() {
	engine.Assets, engine.Stamp = assets.FS, version+" "+source
	if len(os.Args) > 2 && os.Args[1] == "hook" {
		os.Exit(engine.Hook(os.Args[2], os.Args[3:]))
	}
	if len(os.Args) > 1 {
		if status, ok := engine.Command(os.Args[1], os.Args[2:]); ok {
			os.Exit(status)
		}
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "koryph:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf(usage)
	}
	dir, dryRun := ".", false
	for _, a := range args[1:] {
		if a == "--dry-run" && (args[0] == "init" || args[0] == "update") {
			dryRun = true
		} else {
			dir = a
		}
	}
	r := koryph.Release{Version: version, Commit: commit, OrcaMin: orcaMin, Assets: assets.FS}
	var err error
	switch args[0] {
	case "version":
		fmt.Printf("koryph %s\n", version)
		for _, l := range [][2]string{{"commit", cmp.Or(commit, "development build")}, {"date", date}, {"source", source},
			{"go", runtime.Version()}, {"system", runtime.GOOS + "/" + runtime.GOARCH}, {"nixpkgs", nixpkgs}} {
			if l[1] != "" {
				fmt.Printf("%-8s %s\n", l[0], l[1])
			}
		}
		fmt.Printf("minimum Orca %s\n", orcaMin)
	case "init":
		err = koryph.Init(r, dir, dryRun, os.Stdout)
	case "update":
		err = koryph.Update(r, dir, dryRun, os.Stdout)
	case "check":
		err = koryph.Check(r, dir, os.Stdout)
	default:
		return fmt.Errorf(usage)
	}
	if os.Getenv("KORYPH_NO_UPDATE_CHECK") != "1" {
		notice(dir, os.Stdout)
	}
	return err
}

// notice prints the new-release line from the daily cache. It stays silent on any failure.
func notice(dir string, out *os.File) {
	home := os.Getenv("XDG_CACHE_HOME")
	if home == "" {
		home = filepath.Join(os.Getenv("HOME"), ".cache")
	}
	c := koryph.Cache{File: filepath.Join(home, "koryph", "latest"), Now: time.Now, Tags: func() ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "git", "ls-remote", "--tags", koryph.Source)
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
		return cmd.Output()
	}}
	koryph.Notice(out, version, koryph.ReadPin(dir), c.Latest())
}
