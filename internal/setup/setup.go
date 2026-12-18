// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package setup installs the hooks and enters the dev shell: the generated files and their drift.
package setup

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
)

// legacyRoles are the roles of koryph 0.1.0, which wrote .claude/agents/koryph-<role>.md for each, and
// their descriptions then. Entry removes such a file only when its whole text is what 0.1.0 wrote: one
// that differs anywhere but in its model is a contributor's.
var legacyRoles = map[string]string{
	"auditor":     "Audits the whole project before a release and returns its trim plan; changes nothing.",
	"designer":    "Turns the owner's request into a spec, asking the owner what it does not know.",
	"implementer": "Implements one approved plan on its branch and reports the real verify output.",
	"planner":     "Turns an approved spec into the one plan that is next to be built.",
	"reviewer":    "Reviews one plan branch against its spec, plan and the review rules; changes nothing.",
	"supervisor":  "Runs one approved plan through implementation, review and its fix cycles, and keeps its record.",
}

var hookNames = []string{"pre-commit", "commit-msg", "pre-push", "pre-applypatch", "applypatch-msg"}

func hookCall(name string) string { return "#!/bin/sh\nexec koryph hook " + name + " \"$@\"\n" }

func hooksPath(r *git.Repo) (value, origin string, err error) {
	out, _, err := r.Run("config", "--show-origin", "--get", "core.hooksPath")
	origin, value, _ = strings.Cut(strings.TrimSpace(out), "\t")
	return value, origin, err
}

// readHook says whether hook name exists in dir, holds koryph's call, and may be run: git skips
// a hook without its execute bit.
func readHook(dir, name string) (exists, ours, runs bool) {
	info, err := os.Stat(filepath.Join(dir, name))
	b, _ := os.ReadFile(filepath.Join(dir, name))
	return err == nil, string(b) == hookCall(name), err == nil && info.Mode()&0o100 != 0
}

func HooksInstalled(r *git.Repo, dir string) (bool, error) {
	if p, _, err := hooksPath(r); err != nil || p != "" && p != dir {
		return false, err
	}
	for _, h := range hookNames {
		if _, ours, runs := readHook(dir, h); !ours || !runs {
			return false, nil
		}
	}
	return true, nil
}

func InstallHooks(r *git.Repo, o report.IO, args []string) error {
	if len(args) > 1 {
		return report.Refuse(
			"the setup",
			"it takes at most one argument, the main branch's name",
			"koryph setup [<branch>]",
			"owner",
		)
	}
	if len(args) == 1 {
		if err := setMain(r, args[0]); err != nil {
			return err
		}
	}
	dir, err := r.CommonDir("hooks")
	if err != nil {
		return err
	}
	installed, err := HooksInstalled(r, dir)
	if err != nil {
		return err
	}
	if installed {
		fmt.Fprintln(o.Out, "hooks already installed: "+dir)
		return nil
	}
	p, origin, err := hooksPath(r)
	if err != nil {
		return err
	}
	if p != "" && p != dir {
		return report.Refuse(
			"the setup",
			"core.hooksPath is set to "+p+" ("+origin+"), so git would not run the hooks in "+dir,
			"remove core.hooksPath from that configuration",
			"owner",
		)
	}
	for _, h := range hookNames {
		if exists, ours, _ := readHook(dir, h); exists && !ours {
			return report.Refuse("the setup", filepath.Join(dir, h)+" exists and is not koryph's", "remove or move it", "owner")
		}
	}
	if err := wrote(dir, os.MkdirAll(dir, 0o755)); err != nil {
		return err
	}
	for _, h := range hookNames {
		if exists, _, runs := readHook(dir, h); !exists {
			err = wrote(dir, os.WriteFile(filepath.Join(dir, h), []byte(hookCall(h)), 0o755))
		} else if !runs {
			err = wrote(dir, os.Chmod(filepath.Join(dir, h), 0o755))
		}
		if err != nil {
			return err
		}
	}
	fmt.Fprintln(o.Out, "hooks installed: "+dir)
	return nil
}

// setMain records branch, which must exist here, as koryph.main in the clone's own config.
func setMain(r *git.Repo, branch string) error {
	_, code, err := r.Run("show-ref", "--verify", "--quiet", "refs/heads/"+branch)
	if err != nil {
		return err
	}
	if code != 0 {
		return report.Refuse(
			"the setup",
			"there is no branch '"+branch+"' here",
			"name a local branch, or create it first",
			"owner",
		)
	}
	out, _, err := r.Run("config", "--local", "--get", "koryph.main")
	if err != nil || strings.TrimSpace(out) == branch {
		return err
	}
	_, err = r.Must("config", "--local", "koryph.main", branch)
	return err
}

// wrote is the failure of writing path, or nil when err is nil.
func wrote(path string, err error) error {
	if err != nil {
		return report.Fail("cannot write %s: %v", path, err)
	}
	return nil
}

// Generate writes .koryph/ at top as entry does, refusing what, for reason why, when top tracks files there.
func Generate(r *git.Repo, assets fs.FS, stamp, top, what, why string) error {
	dir := filepath.Join(top, ".koryph")
	if Drift(assets, stamp, dir) == "" {
		return nil
	}
	tracked, err := r.Must("-C", top, "ls-files", "--", ".koryph")
	if err != nil {
		return err
	}
	if tracked != "" {
		return report.Refuse(what, why, "remove them from the repository through a plan first", "owner")
	}
	if err := wrote(dir, os.RemoveAll(dir)); err != nil {
		return err
	}
	if err := wrote(dir, os.CopyFS(dir, assets)); err != nil {
		return err
	}
	// VERSION last: a write cut short is redone at the next entry.
	return wrote(dir, os.WriteFile(filepath.Join(dir, "VERSION"), []byte(stamp+"\n"), 0o644))
}

// Enter is what a dev shell runs on entry; Command ignores its status so the shell never fails.
func Enter(r *git.Repo, o report.IO, assets fs.FS, stamp string) error {
	top, code, err := r.Run("rev-parse", "--show-toplevel")
	if err != nil || code != 0 {
		return err
	}
	err = Generate(
		r,
		assets,
		stamp,
		strings.TrimSpace(top),
		"the entry",
		".koryph/ holds files tracked in this repository, which entering would replace",
	)
	if err != nil {
		return err
	}
	if err := exclude(r, "/.koryph/"); err != nil {
		return err
	}
	if _, err := settings.Load(r); err != nil {
		return err
	}
	if err := removeLegacyRoles(r); err != nil {
		return err
	}
	dir, err := r.CommonDir("hooks")
	if err != nil {
		return err
	}
	installed, err := HooksInstalled(r, dir)
	if err != nil {
		return err
	}
	if !installed {
		fmt.Fprintln(o.Err, "koryph: the hooks are not enabled in this clone. Next: koryph setup (owner)")
	}
	return nil
}

// removeLegacyRoles removes each untracked .claude/agents/koryph-<role>.md whose text is what 0.1.0 wrote.
func removeLegacyRoles(r *git.Repo) error {
	// Untracked files, ignored ones included; the glob's * does not cross a /.
	untracked, err := r.Must("ls-files", "-o", "-z", "--", ":(glob).claude/agents/koryph-*.md")
	if err != nil {
		return err
	}
	for _, p := range strings.Split(untracked, "\x00") {
		role := strings.TrimSuffix(strings.TrimPrefix(p, ".claude/agents/koryph-"), ".md")
		description, ok := legacyRoles[role]
		file := filepath.Join(r.Top, p)
		// 0.1.0 wrote regular files; a link is a contributor's, whatever it leads to.
		if info, err := os.Lstat(file); !ok || err != nil || !info.Mode().IsRegular() {
			continue
		}
		front := "---\nname: koryph-" + role + "\ndescription: " + description + "\n"
		rest := "---\n\nRead and follow `.koryph/roles/" + role + ".md`.\n"
		if role == "auditor" || role == "reviewer" {
			rest = "tools: Read, Grep, Glob, Bash\ndisallowedTools: Edit, Write, NotebookEdit\npermissionMode: dontAsk\n" + rest
		}
		written := regexp.MustCompile(`\A` + regexp.QuoteMeta(front) + "(model: .*\n)?" + regexp.QuoteMeta(rest) + `\z`)
		if text, _ := os.ReadFile(file); written.Match(text) {
			if err := wrote(p, os.Remove(file)); err != nil {
				return err
			}
		}
	}
	return nil
}

// Drift is the first path, in sorted order, at which dir differs from what enter writes: each embedded file, VERSION
// holding this build's stamp, and no other file. It is "" when there is none.
func Drift(assets fs.FS, stamp, dir string) string {
	paths := []string{"VERSION"}
	for _, root := range []fs.FS{assets, os.DirFS(dir)} {
		_ = fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				paths = append(paths, p)
			}
			return nil
		})
	}
	slices.Sort(paths)
	for _, p := range slices.Compact(paths) {
		want, err := []byte(stamp+"\n"), error(nil)
		if p != "VERSION" {
			want, err = fs.ReadFile(assets, p)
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

func exclude(r *git.Repo, line string) error {
	file, err := r.CommonDir("info/exclude")
	if err != nil {
		return err
	}
	text, _ := os.ReadFile(file)
	lines := strings.Split(string(text), "\n")
	if slices.Contains(lines, line) {
		return nil
	}
	if lines[len(lines)-1] != "" {
		text = append(text, '\n')
	}
	if err := wrote(file, os.MkdirAll(filepath.Dir(file), 0o755)); err != nil {
		return err
	}
	return wrote(file, os.WriteFile(file, append(text, line+"\n"...), 0o644))
}
