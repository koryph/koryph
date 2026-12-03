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

// Assets and Stamp are set by main: the embedded files, and the version and a piece of the filtered source's store-path hash.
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

// readHook says whether hook name exists in dir, holds koryph's call, and may be run: git skips a hook without its execute bit.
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

// setupClone records the main branch's name in the clone's git config when the owner gives one, then
// installs the hooks.
func setupClone(args []string) {
	if len(args) > 1 {
		refuse("the setup", "it takes at most one argument, the main branch's name", "koryph setup [<branch>]", "owner")
	}
	if len(args) == 1 {
		if _, code := git("show-ref", "--verify", "--quiet", "refs/heads/"+args[0]); code != 0 {
			refuse("the setup", "there is no branch '"+args[0]+"' here", "name a local branch, or create it first", "owner")
		}
		must("config", "--local", "koryph.main", args[0])
	}
	installHooks()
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
	dir := filepath.Join(strings.TrimSpace(top), ".koryph")
	if b, err := os.ReadFile(filepath.Join(dir, "VERSION")); err != nil || string(b) != Stamp+"\n" {
		wrote(dir, os.RemoveAll(dir))
		// Until the cutover deletes the rest of assets/, only roles, docs, Claude's baseline and the shared rules are written.
		for _, root := range []string{"roles", "docs", "harness/claude"} {
			sub, _ := fs.Sub(Assets, root)
			wrote(dir, os.CopyFS(filepath.Join(dir, root), sub))
		}
		rules, _ := fs.ReadFile(Assets, "AGENTS.md")
		wrote(dir, os.WriteFile(filepath.Join(dir, "AGENTS.md"), rules, 0o644))
		// VERSION last: a write cut short is redone at the next entry.
		wrote(dir, os.WriteFile(filepath.Join(dir, "VERSION"), []byte(Stamp+"\n"), 0o644))
	}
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
