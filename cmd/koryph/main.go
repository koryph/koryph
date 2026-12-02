// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Command koryph installs the shared workflow into a project and checks it.
package main

import (
	"fmt"
	"os"

	"github.com/koryph/koryph/assets"
	"github.com/koryph/koryph/internal/koryph"
)

// Set at build time from VERSION, ORCA_MIN and git.
var version, orcaMin, commit string

const usage = "usage: koryph version | init [DIR] [--dry-run] | check [DIR]"

func main() {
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
		if a == "--dry-run" && args[0] == "init" {
			dryRun = true
		} else {
			dir = a
		}
	}
	r := koryph.Release{Version: version, Commit: commit, OrcaMin: orcaMin, Assets: assets.FS}
	switch args[0] {
	case "version":
		fmt.Printf("koryph %s\ncommit %s\nminimum Orca %s\n", version, commit, orcaMin)
		return nil
	case "init":
		return koryph.Init(r, dir, dryRun, os.Stdout)
	case "check":
		return koryph.Check(r, dir, os.Stdout)
	}
	return fmt.Errorf(usage)
}
