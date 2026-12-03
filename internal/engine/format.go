// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// formatter runs check or write with the files of its glob appended; no shell parses them.
type formatter struct {
	Glob         string
	Check, Write []string
}

// kinds are matched before the project's [[format]] entries; the first also takes an
// extensionless file with a shell shebang, as hooks are.
var kinds = []formatter{
	{"*.sh", []string{"shfmt", "-i", "2", "-ci", "-d"}, []string{"shfmt", "-i", "2", "-ci", "-w"}},
	{"*.nix", []string{"nixfmt", "--check"}, []string{"nixfmt"}},
	{"*.md", []string{"mdformat", "--wrap", "keep", "--number", "--check"}, []string{"mdformat", "--wrap", "keep", "--number"}},
}

var shebang = regexp.MustCompile(`^#!.*[/ ](ba)?sh(\s|$)`)

// format checks, or with write rewrites, the regular files at the paths rel under dir, one
// command per kind, and reports whether every file checked is formatted. Files under .koryph/
// keep their release's format, which the project's formatter versions may not match.
func format(dir string, rel []string, write bool, entries []formatter) bool {
	all := slices.Concat(kinds, entries)
	files := make([][]string, len(all))
	for _, p := range rel {
		f := filepath.Join(dir, p)
		if info, err := os.Lstat(f); err != nil || !info.Mode().IsRegular() || strings.HasPrefix(p, ".koryph/") {
			continue
		}
		i := slices.IndexFunc(all, func(k formatter) bool { return matches(p, []string{k.Glob}) })
		if path.Ext(p) == "" {
			// A file that does not open is a nil *os.File, which reads nothing.
			h, _ := os.Open(f)
			head := make([]byte, 128)
			n, _ := h.Read(head)
			h.Close()
			if shebang.Match(head[:n]) {
				i = 0
			}
		}
		if i >= 0 {
			files[i] = append(files[i], p)
		}
	}
	formatted := true
	for i, k := range all {
		if files[i] == nil {
			continue
		}
		args := k.Check
		if write {
			args = k.Write
		}
		cmd := exec.Command(args[0], slices.Concat(args[1:], files[i])...)
		if cmd.Err != nil {
			refuse("to format", args[0]+" is not on PATH", "enter the dev shell", "you")
		}
		cmd.Dir, cmd.Stdout, cmd.Stderr = dir, os.Stdout, os.Stderr
		// In a check a formatter's own exit status means unformatted files; anything else is a failure.
		if err := cmd.Run(); err != nil && (write || !errors.As(err, new(*exec.ExitError))) {
			fail("%s failed: %v", strings.Join(args, " "), err)
		} else if err != nil {
			formatted = false
		}
	}
	return formatted
}

// projectFiles are the tracked and new files that git does not ignore.
func projectFiles() []string {
	return strings.Split(strings.TrimSuffix(must("ls-files", "-z", "--cached", "--others", "--exclude-standard"), "\x00"), "\x00")
}

// fmtFiles formats the files at the absolute paths args, or every project file without them.
func fmtFiles(args []string) {
	c := loadConfig()
	var files []string
	top := strings.TrimSpace(must("rev-parse", "--show-toplevel"))
	for _, a := range args {
		// git's top has its symlinks resolved, so a path must too to be relative to it.
		if real, err := filepath.EvalSymlinks(a); err == nil {
			a = real
		}
		rel, _ := filepath.Rel(top, a)
		files = append(files, rel)
	}
	if files == nil {
		files = projectFiles()
	}
	format(".", files, true, c.Format)
}

// lint checks the project's files and that every page under docs/ is linked from an index.
func lint() {
	c := loadConfig()
	var why, next []string
	if !format(".", projectFiles(), false, c.Format) {
		why, next = append(why, "files are not formatted (shown above)"), append(next, "run koryph fmt")
	}
	if gaps := docsIndex(); gaps != nil {
		why, next = append(why, gaps...), append(next, "add the links")
	}
	if why != nil {
		refuse("the check", strings.Join(why, "; "), strings.Join(next, ", then "), "you")
	}
}

var (
	fence    = regexp.MustCompile("^ {0,3}(```|~~~)")
	codeSpan = regexp.MustCompile("`[^`]*`")
	link     = regexp.MustCompile(`\]\(([^)]*)\)`)
)

// docsIndex lists each page under docs/ that the README.md beside it does not link, and each
// directory's README.md that its parent's does not; the root index needs no link. Agents load
// indexes, not directories, so an unlisted page is invisible to them.
func docsIndex() (gaps []string) {
	err := filepath.WalkDir("docs", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(p) != ".md" || p == "docs/README.md" {
			return err
		}
		dir, want := path.Split(filepath.ToSlash(p))
		if want == "README.md" {
			parent, name := path.Split(strings.TrimSuffix(dir, "/"))
			dir, want = parent, name+"/README.md"
		}
		b, _ := os.ReadFile(dir + "README.md")
		var links []string
		fenced := false
		// Link-shaped text in a fenced block or a code span is an example, not a link.
		for _, line := range strings.Split(string(b), "\n") {
			if fence.MatchString(line) {
				fenced = !fenced
			} else if !fenced {
				for _, m := range link.FindAllStringSubmatch(codeSpan.ReplaceAllString(line, ""), -1) {
					links = append(links, m[1])
				}
			}
		}
		if !slices.Contains(links, want) {
			gaps = append(gaps, dir+"README.md does not link "+want)
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		fail("cannot read docs/: %v", err)
	}
	return gaps
}
