// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package koryph

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

type ver [3]int

func semver(s string) ver {
	var v ver
	fmt.Sscanf(s, "%d.%d.%d", &v[0], &v[1], &v[2])
	return v
}

func (a ver) less(b ver) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// withinPin reports whether v is the pinned version, or a patch of the pinned release line.
func withinPin(pin, v string) bool { return v == pin || strings.HasPrefix(v, pin+".") }

// ReadPin returns koryph.pin as committed on main, so an uncommitted or branch edit has no
// effect. No main or no file means no pin.
func ReadPin(dir string) string {
	data, err := exec.Command("git", "-C", dir, "show", "main:koryph.toml").Output()
	if err != nil {
		return ""
	}
	var c struct {
		Koryph struct{ Pin string }
	}
	toml.Decode(string(data), &c)
	return c.Koryph.Pin
}

func refuse(why, next string) error { return fmt.Errorf("refused: %s. Next: %s", why, next) }

// Update makes dir's installed files match the release: it adds, replaces and removes files and
// rewrites the lock and checksums. It never commits.
func Update(r Release, dir string, dryRun bool, out io.Writer) error {
	root := filepath.Join(dir, installDir)
	l, err := readLock(dir)
	if err != nil {
		return err
	}
	if l.Version == r.Version {
		fmt.Fprintf(out, "already at version %s; nothing to do\n", l.Version)
		return nil
	}
	sums, err := readSums(root)
	if err != nil {
		return err
	}
	status, err := exec.Command("git", "-C", dir, "status", "--porcelain").Output()
	if err != nil {
		return err
	}
	if len(status) > 0 {
		return refuse("the working tree has uncommitted changes", "commit or stash them")
	}
	found, err := drift(root, sums)
	if err != nil {
		return err
	}
	if len(found) > 0 {
		return refuse("installed files differ from SHA256SUMS: "+strings.Join(found, ", "), "make repair")
	}
	if semver(r.Version).less(semver(l.Version)) {
		return refuse(fmt.Sprintf("this CLI (%s) is older than the lock (%s), and downgrades are not supported", r.Version, l.Version), "use a CLI at least as new as the lock")
	}
	if pin := ReadPin(dir); pin != "" && !withinPin(pin, r.Version) {
		return refuse(fmt.Sprintf("version %s is outside koryph.pin %q on main", r.Version, pin), "changing the pin takes a plan (owner)")
	}
	files, err := r.files()
	if err != nil {
		return err
	}
	type change struct {
		verb string
		file
	}
	var changes []change
	kept := map[string]bool{}
	for _, f := range files {
		kept[f.path] = true
		if old, ok := sums[f.path]; !ok {
			changes = append(changes, change{"add", f})
		} else if old != sum(f.data) {
			changes = append(changes, change{"replace", f})
		}
	}
	for p := range sums {
		if !kept[p] {
			changes = append(changes, change{"remove", file{path: p}})
		}
	}
	for _, f := range r.bookkeeping(files) {
		changes = append(changes, change{"replace", f})
	}
	sort.SliceStable(changes, func(i, j int) bool { return changes[i].path < changes[j].path })
	prefix := ""
	if dryRun {
		prefix = "would "
	}
	for _, c := range changes {
		if !dryRun {
			target := filepath.Join(root, filepath.FromSlash(c.path))
			if c.verb == "remove" {
				err = os.Remove(target)
			} else {
				err = writeFile(dir, c.file)
			}
			if err != nil {
				return err
			}
		}
		fmt.Fprintf(out, "%s%s %s\n", prefix, c.verb, path.Join(installDir, c.path))
	}
	fmt.Fprintf(out, "%sbring .koryph/ from %s to %s. Next: review and commit it through a plan\n", prefix, l.Version, r.Version)
	return nil
}
