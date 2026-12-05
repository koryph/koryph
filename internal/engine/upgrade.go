// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"
)

// upgrade moves the project's flake input for koryph to release v, the newest when v is empty, and commits
// flake.nix and flake.lock alone.
func upgrade(v string) {
	loadConfig()
	if b := branch(); b == mainBranch() {
		refuse("the upgrade", "the checkout is on "+b+", which changes only through a plan",
			"run koryph upgrade on the plan's branch", "you")
	}
	if must("status", "--porcelain=v1", "--", "flake.nix", "flake.lock") != "" {
		refuse("the upgrade", "flake.nix or flake.lock has uncommitted changes",
			"commit or discard them, then koryph upgrade again", "you")
	}
	if v != "" && !regexp.MustCompile(`^`+versionNumber+`$`).MatchString(v) {
		refuse("the upgrade", "'"+v+"' is not a version MAJOR.MINOR.PATCH, written without a leading v",
			"koryph upgrade [<version>]", "you")
	}
	newest, all := releaseTags("the upgrade", "upgrade")
	if v == "" && newest == "" {
		refuse("the upgrade", "koryph's repository "+Repository+" has no release", "wait for a release", "you")
	}
	if v = cmp.Or(v, newest); !slices.Contains(all, v) {
		refuse("the upgrade", "koryph's repository "+Repository+" has no release v"+v,
			"name a released version (koryph outdated shows the newest)", "you")
	}
	// koryph's input is the one string naming the repository's owner and name and ending in a release tag.
	name := path.Base(path.Dir(Repository)) + "/" + path.Base(Repository)
	text, _ := os.ReadFile("flake.nix")
	found := regexp.MustCompile(`"[^"\n]*`+regexp.QuoteMeta(name)+`[^"\n]*/v(`+versionNumber+`)"`).
		FindAllSubmatchIndex(text, -1)
	if len(found) != 1 {
		refuse("the upgrade", fmt.Sprintf("flake.nix has %d strings naming %s at a release tag, not one", len(found), name),
			"write koryph's input as one string such as \"github:"+name+"/v"+v+"\"", "you")
	}
	at, end := found[0][2], found[0][3]
	old := string(text[at:end])
	if old == v {
		fmt.Println("at koryph v" + v + " already: nothing changed")
		return
	}
	if _, err := exec.LookPath("nix"); err != nil {
		refuse("the upgrade", "nix is not on PATH", "enter a shell that has nix, then koryph upgrade again", "you")
	}
	// Both files were as committed, so whatever stops the upgrade from here puts them back from HEAD.
	defer func() {
		if r := recover(); r != nil {
			must("checkout", "HEAD", "--", "flake.nix", "flake.lock")
			panic(r)
		}
	}()
	if err := os.WriteFile("flake.nix", slices.Concat(text[:at], []byte(v), text[end:]), 0o644); err != nil {
		fail("cannot write flake.nix: %v", err)
	}
	step := func(why string, args ...string) {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if cmd.Run() != nil {
			refuse("the upgrade", why+" (output above), so flake.nix and flake.lock are as they were",
				"fix what it reports, then koryph upgrade again", "you")
		}
	}
	step("nix flake lock failed", "nix", "--extra-experimental-features", "nix-command flakes", "flake", "lock")
	// A commit naming paths takes those alone; anything else staged stays staged.
	step("the commit was refused", "git", "commit", "-q", "-m", "build(deps): koryph v"+old+" to v"+v,
		"--", "flake.nix", "flake.lock")
	id := strings.TrimSpace(must("rev-parse", "--short", "HEAD"))
	fmt.Printf("upgraded: koryph v%s to v%s in commit %s\n", old, v, id)
}
