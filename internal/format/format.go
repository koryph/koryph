// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package format runs the built-in formatters and the [[tool]] entries, lint and the width check.
package format

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
)

// kinds are the built-in formatters, each file going to the first that matches; the first also
// takes an extensionless shell script.
var kinds = []settings.Formatter{
	{Glob: "*.sh", Check: []string{"shfmt", "-i", "2", "-ci", "-d"}, Write: []string{"shfmt", "-i", "2", "-ci", "-w"}},
	{Glob: "*.nix", Check: []string{"nixfmt", "--check"}, Write: []string{"nixfmt"}},
	{
		Glob:  "*.md",
		Check: []string{"mdformat", "--wrap", "keep", "--number", "--check"},
		Write: []string{"mdformat", "--wrap", "keep", "--number"},
	},
}

var shebang = regexp.MustCompile(`^#!.*[/ ](ba)?sh(\s|$)`)

// Run checks, or with write rewrites, the regular files at the paths rel under dir: one
// command per built-in kind, then each tool in order on the files its glob matches. It returns
// why the checks that failed did and what to do next, or the error of a command that could not
// run. Files under .koryph/ keep their release's format, which the project's tools may not match,
// and files fetched matches keep their source's.
func Run(
	o report.IO,
	dir string,
	rel []string,
	write bool,
	tools []settings.Tool,
	fetched []string,
) (why, next []string, err error) {
	var project []string
	files := make([][]string, len(kinds))
	for _, p := range rel {
		f := filepath.Join(dir, p)
		if info, err := os.Lstat(f); err != nil || !info.Mode().IsRegular() || strings.HasPrefix(p, ".koryph/") ||
			settings.Matches(p, fetched) {
			continue
		}
		project = append(project, p)
		i := slices.IndexFunc(kinds, func(k settings.Formatter) bool { return settings.Matches(p, []string{k.Glob}) })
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
	unformatted := false
	for i, k := range kinds {
		if files[i] == nil {
			continue
		}
		passed, err := runFormatter(o, "to format", dir, "", k, files[i], write)
		if err != nil {
			return nil, nil, err
		}
		unformatted = unformatted || !passed
	}
	if unformatted {
		why = append(why, "files are not formatted")
	}
	for _, k := range tools {
		var mine []string
		for _, p := range project {
			if settings.Matches(p, []string{k.Glob}) {
				mine = append(mine, p)
			}
		}
		if write && len(k.Write) == 0 || k.Glob != "" && mine == nil {
			continue
		}
		passed, err := runFormatter(o, "to run "+k.Name, dir, k.Name, k.Formatter, mine, write)
		if err != nil {
			return nil, nil, err
		}
		if passed {
			continue
		}
		if len(k.Write) > 0 {
			unformatted = true
			why = append(why, "files are not formatted by "+k.Name)
		} else {
			why, next = append(why, "files fail "+k.Name), append(next, "fix what "+k.Name+" reports")
		}
	}
	if unformatted {
		next = append([]string{"run koryph fmt"}, next...)
	}
	return why, next, nil
}

// runFormatter runs k's check, or with write its write, from dir with files appended, and reports
// whether it passed. Its record names the [[tool]] tool, or holds the command of a built-in kind's, tool empty.
func runFormatter(o report.IO, what, dir, tool string, k settings.Formatter, files []string, write bool) (bool, error) {
	args := k.Check
	if write {
		args = k.Write
	}
	cmd := exec.Command(args[0], slices.Concat(args[1:], files)...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, o.Out, o.Err
	c := report.Exec(cmd)
	var quoted *report.Command
	if tool != "" {
		c = report.Tool(dir, tool)
		quoted = &c
	}
	if cmd.Err != nil {
		return false, report.Refusal{
			What: what, Why: args[0] + " is not on PATH", Next: "enter the dev shell", Who: "you", Quoted: quoted,
		}
	}
	done := o.Child(c)
	// In a check a command's own exit status means a finding; anything else is a failure.
	err := cmd.Run()
	done(err)
	if err != nil && (write || !errors.As(err, new(*exec.ExitError))) {
		return false, report.Fail("%s failed: %v", strings.Join(args, " "), err)
	}
	return err == nil, nil
}

func projectFiles(r *git.Repo) ([]string, error) {
	out, err := r.Must("ls-files", "-z", "--cached", "--others", "--exclude-standard")
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00"), err
}

func Files(r *git.Repo, o report.IO, args []string) error {
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	var files []string
	top, err := r.Must("rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	top = strings.TrimSpace(top)
	for _, a := range args {
		// git's top has its symlinks resolved, so a path must too to be relative to it.
		if real, err := filepath.EvalSymlinks(a); err == nil {
			a = real
		}
		rel, _ := filepath.Rel(top, a)
		files = append(files, rel)
	}
	tools := c.Tool
	if files == nil {
		if files, err = projectFiles(r); err != nil {
			return err
		}
	} else {
		// Paths given limit each tool to them, so a tool that takes no files is left out.
		tools = slices.DeleteFunc(slices.Clone(tools), func(k settings.Tool) bool { return k.Glob == "" })
	}
	fetched, err := settings.FetchedGlobs(r, "")
	if err != nil {
		return err
	}
	_, _, err = Run(o, top, files, true, tools, fetched)
	return err
}

func Lint(r *git.Repo, o report.IO) error {
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	fetched, err := settings.FetchedGlobs(r, "")
	if err != nil {
		return err
	}
	files, err := projectFiles(r)
	if err != nil {
		return err
	}
	files = slices.DeleteFunc(files, func(p string) bool { return settings.Matches(p, fetched) })
	why, next, err := Run(o, r.Top, files, false, c.Tool, nil)
	if err != nil {
		return err
	}
	gaps, err := docsIndex(r.Top)
	if err != nil {
		return err
	}
	if gaps != nil {
		why, next = append(why, gaps...), append(next, "add the links")
	}
	var wide []string
	for _, p := range files {
		b, err := os.ReadFile(filepath.Join(r.Top, p))
		// Markdown's line breaks are its built-in formatter's; a file that is not UTF-8 text has no lines.
		if err != nil || !utf8.Valid(b) || path.Ext(p) == ".md" || strings.HasPrefix(p, "plans/") ||
			settings.Matches(p, c.Refinement.Docs) || settings.Matches(p, c.Refinement.Uncounted) {
			continue
		}
		for i, line := range strings.Split(string(b), "\n") {
			if utf8.RuneCountInString(line) > c.Lint.Width {
				wide = append(wide, fmt.Sprintf("%s:%d is wider than lint.width %d", p, i+1, c.Lint.Width))
			}
		}
	}
	if wide != nil {
		why, next = append(why, wide...), append(next, "split the wide lines")
	}
	if why != nil {
		return report.Refuse("the check", strings.Join(why, "; "), strings.Join(next, ", then "), "you")
	}
	return nil
}

var (
	fence    = regexp.MustCompile("^ {0,3}(```|~~~)")
	codeSpan = regexp.MustCompile("`[^`]*`")
	link     = regexp.MustCompile(`\]\(([^)]*)\)`)
)

// docsIndex lists each page under docs/ at top that the README.md beside it does not link, and each
// directory's README.md that its parent's does not; docs/README.md needs no link.
func docsIndex(top string) (gaps []string, err error) {
	err = filepath.WalkDir(filepath.Join(top, "docs"), func(file string, d fs.DirEntry, err error) error {
		p, _ := filepath.Rel(top, file)
		if err != nil || d.IsDir() || path.Ext(p) != ".md" || p == "docs/README.md" {
			return err
		}
		dir, want := path.Split(filepath.ToSlash(p))
		if want == "README.md" {
			parent, name := path.Split(strings.TrimSuffix(dir, "/"))
			dir, want = parent, name+"/README.md"
		}
		b, _ := os.ReadFile(filepath.Join(top, dir+"README.md"))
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
		return nil, report.Fail("cannot read docs/: %v", err)
	}
	return gaps, nil
}
