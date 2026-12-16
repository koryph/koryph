// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
)

// upgrade moves the flake's koryph input to release v, the newest when v is empty, and commits the two flake files.
func upgrade(r *git.Repo, o report.IO, repository, v string) {
	ksettings.Load(r)
	if b := r.Branch(); !strings.HasPrefix(b, "plan/") {
		report.Refuse("the upgrade", "the checkout is on '"+b+"', not a plan's branch",
			"run koryph upgrade on the plan/<slug> branch of an approved plan", "you")
	}
	if r.Must("status", "--porcelain=v1", "--", "flake.nix", "flake.lock") != "" {
		report.Refuse("the upgrade", "flake.nix or flake.lock has uncommitted changes",
			"commit or discard them, then koryph upgrade again", "you")
	}
	// With no uncommitted change, a file git lists is as committed, so the restore below can take it from HEAD.
	for _, f := range []string{"flake.nix", "flake.lock"} {
		if r.Must("ls-files", "--", f) == "" {
			report.Refuse(
				"the upgrade",
				f+" is not committed",
				"lock koryph's input and commit flake.nix and flake.lock first",
				"you",
			)
		}
	}
	if v != "" && !regexp.MustCompile(`^`+versionNumber+`$`).MatchString(v) {
		report.Refuse("the upgrade", "'"+v+"' is not a version MAJOR.MINOR.PATCH, written without a leading v",
			"koryph upgrade [<version>]", "you")
	}
	newest, all := releaseTags(r, repository, "the upgrade", "upgrade")
	if v = cmp.Or(v, newest); !slices.Contains(all, v) {
		report.Refuse(
			"the upgrade",
			"koryph's repository "+repository+" has no release"+map[bool]string{true: " v" + v}[v != ""],
			"name a released version, or wait for one (koryph outdated shows the newest)",
			"you",
		)
	}
	// koryph's input is the one string ending in the repository's owner/name and a release tag:
	// github:owner/name/v<version>, or a git URL's ?ref=v<version> or ?ref=refs/tags/v<version>.
	repo := strings.TrimSuffix(strings.TrimSuffix(repository, "/"), ".git")
	name := path.Base(path.Dir(repo)) + "/" + path.Base(repo)
	text, _ := os.ReadFile(filepath.Join(r.Top, "flake.nix"))
	found := regexp.MustCompile(`"[^"\n]*[:/]`+regexp.QuoteMeta(name)+`(?:\.git)?(?:/|\?ref=(?:refs/tags/)?)v(`+
		versionNumber+`)"`).FindAllSubmatchIndex(text, -1)
	if len(found) != 1 {
		report.Refuse(
			"the upgrade",
			fmt.Sprintf("flake.nix has %d strings naming %s at a release tag, not one", len(found), name),
			"write koryph's input as one string such as \"github:"+name+"/v"+v+"\"",
			"you",
		)
	}
	at, end := found[0][2], found[0][3]
	old := string(text[at:end])
	if old == v {
		fmt.Fprintln(o.Out, "at koryph v"+v+" already: nothing changed")
		return
	}
	// Both files were as committed, so whatever stops the upgrade from here puts them back from HEAD.
	defer func() {
		if stopped := recover(); stopped != nil {
			r.Must("checkout", "HEAD", "--", "flake.nix", "flake.lock")
			panic(stopped)
		}
	}()
	if err := os.WriteFile(
		filepath.Join(r.Top, "flake.nix"),
		slices.Concat(text[:at], []byte(v), text[end:]),
		0o644,
	); err != nil {
		report.Fail("cannot write flake.nix: %v", err)
	}
	step := func(why string, args ...string) {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir, cmd.Stdout, cmd.Stderr = r.Top, o.Out, o.Err
		if err := cmd.Run(); err != nil {
			report.Refuse("the upgrade", why+" ("+err.Error()+", output above), so flake.nix and flake.lock are as they were",
				"fix what it reports, then koryph upgrade again", "you")
		}
	}
	step("nix flake lock failed", "nix", "--extra-experimental-features", "nix-command flakes", "flake", "lock")
	// The string rewritten moved koryph's input only when one of the inputs flake.nix names directly is now
	// locked at the tag: a string nix does not lock, such as one in a comment, moves none.
	var lock struct {
		Root  string
		Nodes map[string]struct {
			Inputs   map[string]any
			Original struct{ Owner, Repo, URL, Ref string }
		}
	}
	data, _ := os.ReadFile(filepath.Join(r.Top, "flake.lock"))
	_ = json.Unmarshal(data, &lock)
	ends := regexp.MustCompile(`[:/]` + regexp.QuoteMeta(name) + `(?:\.git)?$`)
	tagged := false
	for _, input := range lock.Nodes[lock.Root].Inputs {
		// A string names the input's node; a list follows another input.
		node, direct := input.(string)
		o := lock.Nodes[node].Original
		tagged = tagged || direct && (o.Ref == "v"+v || o.Ref == "refs/tags/v"+v) &&
			(o.Owner+"/"+o.Repo == name || ends.MatchString(o.URL))
	}
	if !tagged {
		report.Refuse("the upgrade", "flake.lock holds no direct input naming "+name+" at v"+v+" after nix flake lock, "+
			"so the string rewritten in flake.nix is not the input nix locks, and flake.nix and flake.lock are as they were",
			"write koryph's input as one string such as \"github:"+name+"/v"+v+"\" and remove any other, "+
				"a commented-out one included", "you")
	}
	// A commit naming paths takes those alone; anything else staged stays staged.
	step("the commit was refused", "git", "commit", "-q", "-m", "build(deps): koryph v"+old+" to v"+v,
		"--", "flake.nix", "flake.lock")
	fmt.Fprintf(o.Out, "upgraded: koryph v%s to v%s\n", old, v)
}
