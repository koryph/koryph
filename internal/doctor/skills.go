// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package doctor

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
	"go.yaml.in/yaml/v3"
)

// Claude Code's inline shell in SKILL.md: !` at a line's start or after white space, Unicode's
// included, and a line opening with ``` or more directly followed by ! (its skills page, read
// 2026-12-06).
var inlineShell = regexp.MustCompile("(?m)(?:^|[\\t\\n\\v\\f\\r\\x{85}\\p{Z}])!`|^[ \\t]*`{3,}!")

// skillFile is a regular file of a skill: its path in the checkout and in the skill's folder, and its blob's id
// when it was read from a tree.
type skillFile struct {
	path, rel, blob string
	data            []byte
	exec            bool
}

// checkSkills is doctor's skills check of the working tree, untracked files included: what the
// contents rule refuses less c's exceptions, hidden content, the format and the link. It names the
// skills, warns past the format's limits and fails on a finding. It writes nothing.
func checkSkills(r *git.Repo, c settings.Config) (string, error) {
	root := strings.TrimSuffix(settings.SkillsDir, "/")
	// <mode> <object> <stage>\t<path>; the modes say what a checkout without links or execute bits hides.
	index := map[string]string{}
	staged, err := r.Must("ls-files", "-s", "-z", "--", root, settings.SkillsLink)
	if err != nil {
		return "", err
	}
	for _, entry := range strings.Split(staged, "\x00") {
		if meta, p, ok := strings.Cut(entry, "\t"); ok {
			index[p] = meta[:6]
		}
	}
	var found, warnings []string
	for _, p := range slices.Sorted(maps.Keys(index)) {
		if index[p] == "160000" && (p == root || strings.HasPrefix(p, settings.SkillsDir)) {
			found = append(found, fmt.Sprintf("%q is a submodule entry", p))
		}
	}
	skills, unread := readSkills(r.Top, root, index)
	found = append(found, unread...)
	locks, err := lockFindings(r)
	if err != nil {
		return "", err
	}
	found = append(found, locks...)
	var paths []string
	for _, files := range skills {
		for _, f := range files {
			paths = append(paths, f.path)
		}
	}
	attrs, err := diffAttrs(r, "", paths)
	if err != nil {
		return "", err
	}
	names := slices.Sorted(maps.Keys(skills))
	total := 0
	byPath := func(f skillFile) string { return strconv.Quote(f.path) }
	for _, name := range names {
		f, description, warning := checkSkill(name, skills[name], attrs, allowedFor(c, name), byPath)
		found = append(found, f...)
		total += utf8.RuneCountInString(description)
		if warning != "" {
			warnings = append(warnings, warning)
		}
	}
	if total > 8000 {
		warnings = append(warnings, fmt.Sprintf("the skills' descriptions hold %d characters together, over 8,000", total))
	}
	if why := linkFinding(r.Top, index[settings.SkillsLink]); len(names) > 0 && why != "" {
		found = append(found, why)
	}
	if found != nil {
		return "", finding(
			strings.Join(found, "; "),
			"correct the skill through a plan, or ask the owner for an exception in koryph.toml",
			"you",
		)
	}
	if warnings != nil {
		return "", warned(strings.Join(warnings, "; "))
	}
	return cmp.Or(strings.Join(names, ", "), "none"), nil
}

// readSkills walks root in the checkout at top, following no link and entering no submodule entry, and returns each
// skill's regular files, read, and why any path could not be. A folder directly under root is a
// skill; a file there is in none and is not read.
func readSkills(top, root string, index map[string]string) (map[string][]skillFile, []string) {
	skills := map[string][]skillFile{}
	var found []string
	// A directory's SkipDir skips its contents; a file's would skip the rest of its directory.
	skip := func(d fs.DirEntry) error {
		if d.IsDir() {
			return fs.SkipDir
		}
		return nil
	}
	_ = filepath.WalkDir(filepath.Join(top, root), func(file string, d fs.DirEntry, err error) error {
		p, _ := filepath.Rel(top, file)
		if err != nil {
			if p != root || !errors.Is(err, fs.ErrNotExist) {
				found = append(found, fmt.Sprintf("cannot read %q", p))
			}
			return nil
		}
		in, under := strings.CutPrefix(p, settings.SkillsDir)
		skill, rel, nested := strings.Cut(in, "/")
		switch {
		case index[p] == "160000":
			// Reported from the index; what a submodule holds is not the project's.
			return skip(d)
		case d.Type()&fs.ModeSymlink != 0 || index[p] == "120000":
			found = append(found, fmt.Sprintf("%q is a symbolic link", p))
			return skip(d)
		case d.IsDir():
			if under && !nested {
				skills[skill] = nil
			}
		case !d.Type().IsRegular():
			found = append(found, fmt.Sprintf("%q is not a file, a directory or a link", p))
		case under && nested:
			data, err := os.ReadFile(file)
			info, infoErr := d.Info()
			if err != nil || infoErr != nil {
				found = append(found, fmt.Sprintf("cannot read %q", p))
				return nil
			}
			executable := info.Mode()&0o111 != 0 || index[p] == "100755"
			skills[skill] = append(skills[skill], skillFile{path: p, rel: rel, data: data, exec: executable})
		}
		return nil
	})
	return skills, found
}

// lockFindings are doctor's findings on the lock in the working tree at r.Top: a lock that does not read, and each
// entry whose folder is missing or whose tree as committed is not the entry's. Its error is git's that cannot run.
func lockFindings(r *git.Repo) ([]string, error) {
	text, err := os.ReadFile(filepath.Join(r.Top, settings.LockFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	var pins []settings.Pin
	if err == nil {
		pins, err = settings.ParseLock(r, string(text))
		// A failure is git's, which is no finding on the lock.
		if errors.As(err, new(report.Failure)) {
			return nil, err
		}
	}
	if err != nil {
		return []string{settings.LockFile + " does not read: " + err.Error()}, nil
	}
	var found []string
	for _, p := range pins {
		skill := fmt.Sprintf("skill %q", p.Name)
		folder := settings.SkillsDir + p.Name
		if info, err := os.Stat(filepath.Join(r.Top, folder)); err != nil || !info.IsDir() {
			found = append(found, skill+" has a lock entry and no folder")
			continue
		}
		committed, _, err := r.Run("rev-parse", "-q", "--verify", "--end-of-options", "HEAD:"+folder)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(committed) != p.Tree {
			found = append(found, skill+"'s committed tree is not its lock entry's")
		}
	}
	return found, nil
}

// allowedFor reports whether a [[skill.allow]] entry of c lets skill name hold a kind of finding.
func allowedFor(c settings.Config, name string) func(kind string) bool {
	return func(kind string) bool {
		for _, a := range c.Skill.Allow {
			if a.Name == name && slices.Contains(a.May, kind) {
				return true
			}
		}
		return false
	}
}

// diffAttrs is the value of git's diff attribute for each of paths in r's checkout, read from the working tree's
// attribute files or, when source is a revision, from that revision's.
func diffAttrs(r *git.Repo, source string, paths []string) (map[string]string, error) {
	args := []string{"check-attr", "-z", "--stdin"}
	if source != "" {
		args = append(args, "--source", source)
	}
	cmd := exec.Command("git", append(args, "diff")...)
	cmd.Dir, cmd.Stdin = r.Top, strings.NewReader(strings.Join(paths, "\x00"))
	out, err := r.Diagnostics.Output(cmd)
	if err != nil {
		return nil, report.Fail("git check-attr failed: %v", err)
	}
	// <path>\0diff\0<value>\0 for each path.
	attrs := map[string]string{}
	for f := strings.Split(string(out), "\x00"); len(f) >= 3; f = f[3:] {
		attrs[f[0]] = f[2]
	}
	return attrs, nil
}

// checkSkill returns the findings in skill name's files, its description and a warning past the
// format's line limit; attrs holds the files' diff attributes by path, allowed reports whether an
// exception lifts a kind of finding, and label names a file in a finding.
func checkSkill(
	name string,
	files []skillFile,
	attrs map[string]string,
	allowed func(kind string) bool,
	label func(skillFile) string,
) (found []string, description, warning string) {
	may := func(kind, why string) {
		if !allowed(kind) {
			found = append(found, why)
		}
	}
	var md []byte
	for _, f := range files {
		if strings.HasPrefix(f.rel, "scripts/") || f.exec || bytes.HasPrefix(f.data, []byte("#!")) {
			may("scripts", label(f)+" is a script")
		}
		if f.rel == "agents/openai.yaml" {
			may("allowed-tools", label(f)+" declares tool dependencies")
		}
		if path.Base(f.rel) == ".gitattributes" {
			found = append(found, label(f)+" can change how git shows the skill's files")
		}
		if shownAsText(f, attrs[f.path]) {
			if r, ok := hiddenRune(string(f.data)); ok {
				found = append(found, fmt.Sprintf("%s holds U+%04X", label(f), r))
			}
		}
		if f.rel == "SKILL.md" {
			md = f.data
		}
	}
	skill := fmt.Sprintf("skill %q", name)
	if md == nil {
		return append(found, skill+" has no SKILL.md"), "", ""
	}
	if inlineShell.Match(md) {
		may("shell", skill+" holds inline shell")
	}
	if strings.Count(string(md), "\n") > 500 {
		warning = skill + "'s SKILL.md is over 500 lines"
	}
	front, ok := plan.FrontMatter(string(md))
	if !ok {
		return append(found, skill+"'s SKILL.md opens with no front matter"), "", warning
	}
	var doc yaml.Node
	var keys map[string]yaml.Node
	if yaml.Unmarshal([]byte(front), &doc) != nil || doc.Decode(&keys) != nil {
		return append(found, skill+"'s front matter does not parse"), "", warning
	}
	// The map's keys are strings even where YAML's were not, such as 123, so the mapping's tags decide.
	if len(doc.Content) > 0 {
		for pair := range slices.Chunk(doc.Content[0].Content, 2) {
			if pair[0].ShortTag() != "!!str" {
				found = append(found, skill+"'s front matter has a key that is not a string")
			}
		}
	}
	for _, key := range []string{"allowed-tools", "hooks", "shell", "context", "agent", "model"} {
		// An exception of the same name lifts allowed-tools and hooks; nothing lifts the others.
		if _, declared := keys[key]; declared && !((key == "allowed-tools" || key == "hooks") && allowed(key)) {
			found = append(found, skill+" declares "+key)
		}
	}
	str := func(key string) (string, bool) {
		n := keys[key]
		return n.Value, n.Kind == yaml.ScalarNode && n.ShortTag() == "!!str"
	}
	switch n, ok := str("name"); {
	case !ok:
		found = append(found, skill+" has no name that is a string")
	case !settings.SkillName.MatchString(n):
		found = append(found, skill+"'s name is not 1 to 64 characters of a-z, 0-9 and -")
	case n != name:
		// The name is the content's text, which a fetch may not print.
		found = append(found, skill+"'s name is not its folder's name")
	}
	switch d, ok := str("description"); {
	case !ok:
		found = append(found, skill+" has no description that is a string")
	case d == "":
		found = append(found, skill+"'s description is empty")
	case utf8.RuneCountInString(d) > 1024:
		found = append(found, skill+"'s description is over 1,024 characters")
	default:
		description = d
	}
	return found, description, warning
}

// shownAsText reports whether git diff shows f as text given its diff attribute: as text when the attribute is set,
// as binary when it is unset, and otherwise as binary when a NUL is among its first 8,000 bytes.
func shownAsText(f skillFile, attr string) bool {
	return attr == "set" || attr != "unset" && bytes.IndexByte(f.data[:min(len(f.data), 8000)], 0) < 0
}

// hiddenRune is the first character of text a terminal hides or that reorders what it shows: a tag,
// zero-width or bidirectional-control character, or a control character but a tab, a line feed and
// a carriage return before a line feed.
func hiddenRune(text string) (rune, bool) {
	for i, r := range text {
		switch {
		case r >= 0xE0000 && r <= 0xE007F, r == 0x200B, r == 0x200C, r == 0x200D, r == 0xFEFF,
			unicode.Is(unicode.Bidi_Control, r):
			return r, true
		// A lone carriage return returns to the line's start, so what follows hides what came before.
		case unicode.IsControl(r) && r != '\t' && r != '\n' && (r != '\r' || !strings.HasPrefix(text[i+1:], "\n")):
			return r, true
		}
	}
	return 0, false
}

// linkFinding is what is wrong with skillsLink in the checkout at top, whose index mode is mode, or "" when it is the
// tracked relative link to skillsDir.
func linkFinding(top, mode string) string {
	want := "../" + strings.TrimSuffix(settings.SkillsDir, "/")
	info, err := os.Lstat(filepath.Join(top, settings.SkillsLink))
	target, _ := os.Readlink(filepath.Join(top, settings.SkillsLink))
	isLink := err == nil && info.Mode()&fs.ModeSymlink != 0
	switch {
	case err != nil:
		return settings.SkillsLink + " is missing: make it with ln -s " + want + " " + settings.SkillsLink
	case info.IsDir():
		return settings.SkillsLink + " is a real directory: move its skills into " + settings.SkillsDir + " in a plan"
	case isLink && target != want:
		return settings.SkillsLink + " links to " + strconv.Quote(target) + ", not " + want
	case isLink && mode != "120000":
		return settings.SkillsLink + " is not tracked as a symbolic link"
	case isLink:
		return ""
	case mode == "120000":
		return settings.SkillsLink + " is a plain file: the checkout has no symbolic links and is not served"
	}
	return settings.SkillsLink + " is not a symbolic link"
}
