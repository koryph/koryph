// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package release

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
	"github.com/koryph/koryph/internal/settings"
)

// Upgrade moves the flake's koryph input to release v, the newest when v is empty, and commits the two flake files.
func Upgrade(r *git.Repo, o report.IO, repository, v string) error {
	if _, err := settings.Load(r); err != nil {
		return err
	}
	if b, err := r.Branch(); err != nil {
		return err
	} else if !strings.HasPrefix(b, "plan/") {
		return report.Refuse("the upgrade", "the checkout is on '"+b+"', not a plan's branch",
			"run koryph upgrade on the plan/<slug> branch of an approved plan", "you")
	}
	if changed, err := r.Must("status", "--porcelain=v1", "--", "flake.nix", "flake.lock"); err != nil {
		return err
	} else if changed != "" {
		return report.Refuse("the upgrade", "flake.nix or flake.lock has uncommitted changes",
			"commit or discard them, then koryph upgrade again", "you")
	}
	// With no uncommitted change, a file git lists is as committed, so the restore below can take it from HEAD.
	for _, f := range []string{"flake.nix", "flake.lock"} {
		if listed, err := r.Must("ls-files", "--", f); err != nil {
			return err
		} else if listed == "" {
			return report.Refuse(
				"the upgrade",
				f+" is not committed",
				"lock koryph's input and commit flake.nix and flake.lock first",
				"you",
			)
		}
	}
	if v != "" && !regexp.MustCompile(`^`+VersionNumber+`$`).MatchString(v) {
		return report.Refuse("the upgrade", "'"+v+"' is not a version MAJOR.MINOR.PATCH, written without a leading v",
			"koryph upgrade [<version>]", "you")
	}
	newest, all, err := releaseTags(r, repository, "the upgrade", "upgrade")
	if err != nil {
		return err
	}
	if v = cmp.Or(v, newest); !slices.Contains(all, v) {
		return report.Refuse(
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
		VersionNumber+`)"`).FindAllSubmatchIndex(text, -1)
	if len(found) != 1 {
		return report.Refuse(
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
		return nil
	}
	// Both files were as committed, so whatever stops the upgrade from here puts them back from HEAD.
	restore := func() error {
		_, err := r.Must("checkout", "HEAD", "--", "flake.nix", "flake.lock")
		return err
	}
	// refuse is the upgrade's refusal for why after both files are put back; joined by joint, its why says they are
	// as they were only when the restore succeeded.
	refuse := func(why, joint, next string) error {
		undo := restore()
		if undo == nil {
			why += joint + "flake.nix and flake.lock are as they were"
		}
		return report.Undone(report.Refuse("the upgrade", why, next, "you"), undo, "flake.nix and flake.lock")
	}
	if err := os.WriteFile(
		filepath.Join(r.Top, "flake.nix"),
		slices.Concat(text[:at], []byte(v), text[end:]),
		0o644,
	); err != nil {
		return report.Undone(report.Fail("cannot write flake.nix: %v", err), restore(), "flake.nix and flake.lock")
	}
	step := func(why string, args ...string) error {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir, cmd.Stdout, cmd.Stderr = r.Top, o.Out, o.Err
		if err := o.Run(cmd); err != nil {
			return refuse(why+" ("+err.Error()+", output above)", ", so ", "fix what it reports, then koryph upgrade again")
		}
		return nil
	}
	report.Progress(o.Err, o.Log, "upgrade", "locking koryph v"+v+" with nix")
	if err := step(
		"nix flake lock failed",
		"nix",
		"--extra-experimental-features",
		"nix-command flakes",
		"flake",
		"lock",
	); err != nil {
		return err
	}
	if !lockedAt(r, name, v) {
		return refuse("flake.lock holds no direct input naming "+name+" at v"+v+" after nix flake lock, "+
			"so the string rewritten in flake.nix is not the input nix locks", ", and ",
			"write koryph's input as one string such as \"github:"+name+"/v"+v+"\" and remove any other, "+
				"a commented-out one included")
	}
	// A commit naming paths takes those alone; anything else staged stays staged.
	if err := step("the commit was refused", "git", "commit", "-q", "-m", "build(deps): koryph v"+old+" to v"+v,
		"--", "flake.nix", "flake.lock"); err != nil {
		return err
	}
	fmt.Fprintf(o.Out, "upgraded: koryph v%s to v%s\n", old, v)
	return nil
}

// lockedAt is whether one of the inputs flake.nix names directly is locked at release v of koryph's repository name
// in flake.lock: the string rewritten moved koryph's input only then, as a string nix does not lock, such as one in
// a comment, moves none.
func lockedAt(r *git.Repo, name, v string) bool {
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
	return tagged
}
