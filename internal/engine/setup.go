// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Set by main before dispatch: the embedded files and "<version> <commit>" of the binary.
var (
	Assets fs.FS
	Stamp  string
)

var hookNames = []string{"pre-commit", "commit-msg", "pre-push", "pre-applypatch", "applypatch-msg"}

func hookCall(name string) string { return "#!/bin/sh\nexec koryph hook " + name + " \"$@\"\n" }

// commonDir is path in the clone's git directory, which every worktree shares.
func commonDir(path string) string {
	return filepath.Join(strings.TrimSpace(must("rev-parse", "--path-format=absolute", "--git-common-dir")), path)
}

// hooksPath is core.hooksPath and where it is set, both empty when it is unset.
func hooksPath() (value, origin string) {
	out, _ := git("config", "--show-origin", "--get", "core.hooksPath")
	origin, value, _ = strings.Cut(strings.TrimSpace(out), "\t")
	return value, origin
}

// hooksInstalled reports whether every hook in dir calls koryph and git runs the hooks in dir.
func hooksInstalled(dir string) bool {
	if p, _ := hooksPath(); p != "" && p != dir {
		return false
	}
	for _, h := range hookNames {
		if b, _ := os.ReadFile(filepath.Join(dir, h)); string(b) != hookCall(h) {
			return false
		}
	}
	return true
}

func installHooks() {
	dir := commonDir("hooks")
	if hooksInstalled(dir) {
		fmt.Println("hooks already installed: " + dir)
		return
	}
	if p, origin := hooksPath(); p != "" && p != dir {
		refuse("the setup", "core.hooksPath is set to "+p+" ("+origin+"), so git would not run the hooks in "+dir,
			"git config --unset core.hooksPath", "owner")
	}
	var missing []string
	for _, h := range hookNames {
		if b, err := os.ReadFile(filepath.Join(dir, h)); err != nil {
			missing = append(missing, h)
		} else if string(b) != hookCall(h) {
			refuse("the setup", filepath.Join(dir, h)+" exists and is not koryph's", "remove or move it", "owner")
		}
	}
	wrote(dir, os.MkdirAll(dir, 0o755))
	for _, h := range missing {
		wrote(dir, os.WriteFile(filepath.Join(dir, h), []byte(hookCall(h)), 0o755))
	}
	fmt.Println("hooks installed: " + dir)
}

// wrote fails unless err, from a write under path, is nil.
func wrote(path string, err error) {
	if err != nil {
		fail("cannot write %s: %v", path, err)
	}
}

// enter is what a dev shell runs on entry. It never fails the shell: whatever stops it is one line.
func enter() {
	defer func() {
		if r := recover(); r != nil {
			if s, ok := r.(stop); ok {
				r = s.msg
			}
			fmt.Fprintf(os.Stderr, "koryph: %v\n", r)
		}
	}()
	top, code := git("rev-parse", "--show-toplevel")
	if code != 0 {
		return
	}
	dir := filepath.Join(strings.TrimSpace(top), ".koryph")
	if b, err := os.ReadFile(filepath.Join(dir, "VERSION")); err != nil || string(b) != Stamp+"\n" {
		wrote(dir, os.RemoveAll(dir))
		// Until the cutover deletes the rest of assets/, only roles, docs and the shared rules are written.
		for _, root := range []string{"roles", "docs"} {
			sub, _ := fs.Sub(Assets, root)
			wrote(dir, os.CopyFS(filepath.Join(dir, root), sub))
		}
		rules, _ := fs.ReadFile(Assets, "AGENTS.md")
		wrote(dir, os.WriteFile(filepath.Join(dir, "AGENTS.md"), rules, 0o644))
		// VERSION last: a write cut short is redone at the next entry.
		wrote(dir, os.WriteFile(filepath.Join(dir, "VERSION"), []byte(Stamp+"\n"), 0o644))
	}
	exclude := commonDir("info/exclude")
	text, _ := os.ReadFile(exclude)
	if lines := strings.Split(string(text), "\n"); !slices.Contains(lines, "/.koryph/") {
		if lines[len(lines)-1] != "" {
			text = append(text, '\n')
		}
		wrote(exclude, os.MkdirAll(filepath.Dir(exclude), 0o755))
		wrote(exclude, os.WriteFile(exclude, append(text, "/.koryph/\n"...), 0o644))
	}
	if !hooksInstalled(commonDir("hooks")) {
		fmt.Fprintln(os.Stderr, "koryph: the hooks are not enabled in this clone. Next: koryph setup (owner)")
	}
}
