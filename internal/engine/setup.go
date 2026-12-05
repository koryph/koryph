// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Assets and Stamp are set by main: the embedded files, and the version and a piece of the
// filtered source's store-path hash.
var Assets fs.FS
var Stamp string

var hookNames = []string{"pre-commit", "commit-msg", "pre-push", "pre-applypatch", "applypatch-msg"}

func hookCall(name string) string { return "#!/bin/sh\nexec koryph hook " + name + " \"$@\"\n" }

// commonDir is path in the clone's git directory, which every worktree shares.
func commonDir(path string) string {
	return filepath.Join(strings.TrimSpace(must("rev-parse", "--path-format=absolute", "--git-common-dir")), path)
}

func hooksPath() (value, origin string) {
	out, _ := git("config", "--show-origin", "--get", "core.hooksPath")
	origin, value, _ = strings.Cut(strings.TrimSpace(out), "\t")
	return value, origin
}

// readHook says whether hook name exists in dir, holds koryph's call, and may be run: git skips
// a hook without its execute bit.
func readHook(dir, name string) (exists, ours, runs bool) {
	info, err := os.Stat(filepath.Join(dir, name))
	b, _ := os.ReadFile(filepath.Join(dir, name))
	return err == nil, string(b) == hookCall(name), err == nil && info.Mode()&0o100 != 0
}

func hooksInstalled(dir string) bool {
	if p, _ := hooksPath(); p != "" && p != dir {
		return false
	}
	for _, h := range hookNames {
		if _, ours, runs := readHook(dir, h); !ours || !runs {
			return false
		}
	}
	return true
}

func installHooks(args []string) {
	if len(args) > 1 {
		refuse("the setup", "it takes at most one argument, the main branch's name", "koryph setup [<branch>]", "owner")
	}
	if len(args) == 1 {
		if _, code := git("show-ref", "--verify", "--quiet", "refs/heads/"+args[0]); code != 0 {
			refuse("the setup", "there is no branch '"+args[0]+"' here", "name a local branch, or create it first", "owner")
		}
		if out, _ := git("config", "--local", "--get", "koryph.main"); strings.TrimSpace(out) != args[0] {
			must("config", "--local", "koryph.main", args[0])
		}
	}
	dir := commonDir("hooks")
	if hooksInstalled(dir) {
		fmt.Println("hooks already installed: " + dir)
		return
	}
	if p, origin := hooksPath(); p != "" && p != dir {
		refuse("the setup", "core.hooksPath is set to "+p+" ("+origin+"), so git would not run the hooks in "+dir,
			"git config --unset core.hooksPath", "owner")
	}
	for _, h := range hookNames {
		if exists, ours, _ := readHook(dir, h); exists && !ours {
			refuse("the setup", filepath.Join(dir, h)+" exists and is not koryph's", "remove or move it", "owner")
		}
	}
	wrote(dir, os.MkdirAll(dir, 0o755))
	for _, h := range hookNames {
		if exists, _, runs := readHook(dir, h); !exists {
			wrote(dir, os.WriteFile(filepath.Join(dir, h), []byte(hookCall(h)), 0o755))
		} else if !runs {
			wrote(dir, os.Chmod(filepath.Join(dir, h), 0o755))
		}
	}
	fmt.Println("hooks installed: " + dir)
}

func wrote(path string, err error) {
	if err != nil {
		fail("cannot write %s: %v", path, err)
	}
}

// enter is what a dev shell runs on entry; Command ignores its status so the shell never fails.
func enter() {
	top, code := git("rev-parse", "--show-toplevel")
	if code != 0 {
		return
	}
	generate(
		strings.TrimSpace(top),
		"the entry",
		".koryph/ holds files tracked in this repository, which entering would replace",
	)
	exclude("/.koryph/")
	// loadConfig also moves to the top, where the definitions' paths start.
	loadConfig()
	defs := map[string]string{}
	if s := userSettings(); slices.Contains(s.Harnesses, "claude") {
		exclude("/.claude/agents/koryph-*.md")
		defs = definitions(s)
	}
	for _, p := range outdated(defs) {
		wrote(p, os.MkdirAll(filepath.Dir(p), 0o755))
		wrote(p, os.WriteFile(p, []byte(defs[p]), 0o644))
	}
	if !hooksInstalled(commonDir("hooks")) {
		fmt.Fprintln(os.Stderr, "koryph: the hooks are not enabled in this clone. Next: koryph setup (owner)")
	}
}

// generate writes .koryph/ in the worktree at top unless it is current; when the worktree tracks files there,
// what is refused, for reason why.
func generate(top, what, why string) {
	dir := filepath.Join(top, ".koryph")
	if drift(dir) != "" {
		if must("-C", top, "ls-files", "--", ".koryph") != "" {
			refuse(what, why, "remove them from the repository through a plan first", "owner")
		}
		wrote(dir, os.RemoveAll(dir))
		wrote(dir, os.CopyFS(dir, Assets))
		// VERSION last: a write cut short is redone at the next entry.
		wrote(dir, os.WriteFile(filepath.Join(dir, "VERSION"), []byte(Stamp+"\n"), 0o644))
	}
}

// drift is the first path, in sorted order, at which dir differs from what enter writes: each embedded file, VERSION
// holding this build's stamp, and no other file. It is "" when there is none.
func drift(dir string) string {
	paths := []string{"VERSION"}
	for _, root := range []fs.FS{Assets, os.DirFS(dir)} {
		_ = fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				paths = append(paths, p)
			}
			return nil
		})
	}
	slices.Sort(paths)
	for _, p := range slices.Compact(paths) {
		want, err := []byte(Stamp+"\n"), error(nil)
		if p != "VERSION" {
			want, err = fs.ReadFile(Assets, p)
		}
		// Nothing is expected at p, so the file there is not read.
		if err != nil {
			return p
		}
		if have, err := os.ReadFile(filepath.Join(dir, p)); err != nil || !bytes.Equal(have, want) {
			return p
		}
	}
	return ""
}

func exclude(line string) {
	file := commonDir("info/exclude")
	text, _ := os.ReadFile(file)
	if lines := strings.Split(string(text), "\n"); !slices.Contains(lines, line) {
		if lines[len(lines)-1] != "" {
			text = append(text, '\n')
		}
		wrote(file, os.MkdirAll(filepath.Dir(file), 0o755))
		wrote(file, os.WriteFile(file, append(text, line+"\n"...), 0o644))
	}
}
