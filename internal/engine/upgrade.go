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
	if b := branch(); !strings.HasPrefix(b, "plan/") {
		refuse("the upgrade", "the checkout is on '"+b+"', not a plan's branch",
			"run koryph upgrade on the plan/<slug> branch of an approved plan", "you")
	}
	if must("status", "--porcelain=v1", "--", "flake.nix", "flake.lock") != "" {
		refuse("the upgrade", "flake.nix or flake.lock has uncommitted changes",
			"commit or discard them, then koryph upgrade again", "you")
	}
	// With no uncommitted change, a file git lists is as committed, so the restore below can take it from HEAD.
	for _, f := range []string{"flake.nix", "flake.lock"} {
		if must("ls-files", "--", f) == "" {
			refuse("the upgrade", f+" is not committed", "lock koryph's input and commit flake.nix and flake.lock first", "you")
		}
	}
	if v != "" && !regexp.MustCompile(`^`+versionNumber+`$`).MatchString(v) {
		refuse("the upgrade", "'"+v+"' is not a version MAJOR.MINOR.PATCH, written without a leading v",
			"koryph upgrade [<version>]", "you")
	}
	newest, all := releaseTags("the upgrade", "upgrade")
	if v = cmp.Or(v, newest); !slices.Contains(all, v) {
		refuse("the upgrade", "koryph's repository "+Repository+" has no release"+map[bool]string{true: " v" + v}[v != ""],
			"name a released version, or wait for one (koryph outdated shows the newest)", "you")
	}
	// koryph's input is the one string ending in the repository's owner/name and a release tag:
	// github:owner/name/v<version>, or a git URL's ?ref=v<version> or ?ref=refs/tags/v<version>.
	repo := strings.TrimSuffix(strings.TrimSuffix(Repository, "/"), ".git")
	name := path.Base(path.Dir(repo)) + "/" + path.Base(repo)
	text, _ := os.ReadFile("flake.nix")
	found := regexp.MustCompile(`"[^"\n]*[:/]`+regexp.QuoteMeta(name)+`(?:\.git)?(?:/|\?ref=(?:refs/tags/)?)v(`+
		versionNumber+`)"`).FindAllSubmatchIndex(text, -1)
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
		if err := cmd.Run(); err != nil {
			refuse("the upgrade", why+" ("+err.Error()+", output above), so flake.nix and flake.lock are as they were",
				"fix what it reports, then koryph upgrade again", "you")
		}
	}
	step("nix flake lock failed", "nix", "--extra-experimental-features", "nix-command flakes", "flake", "lock")
	// A commit naming paths takes those alone; anything else staged stays staged.
	step("the commit was refused", "git", "commit", "-q", "-m", "build(deps): koryph v"+old+" to v"+v,
		"--", "flake.nix", "flake.lock")
	fmt.Printf("upgraded: koryph v%s to v%s\n", old, v)
}
