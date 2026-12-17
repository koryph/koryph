// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"cmp"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/koryph/koryph/assets"
	"go.yaml.in/yaml/v3"
)

var (
	// A backtick fence's line holds no other backtick, so a code span at the start of a line opens none.
	codeFence = regexp.MustCompile("^[ \t]*((?:[-*+]|\\d+[.)])[ \t]+)?(?:(`{3,})[^`]*|(~{3,}).*)$")
	// An inline link's destination, in angle brackets or bare, and a reference definition's, at a line's start after
	// spaces, block quote marks or a list marker, its destination on the same line or the next.
	guideLink = regexp.MustCompile(
		`(?m)\]\([ \t]*(?:<([^<>\n]*)>|([^)\s<]*))[^)]*\)` +
			`|^(?:[ \t>]|[-+*][ \t]|\d+[.)][ \t])*\[[^\]]+\]:[ \t]*(?:\n[ \t>]*)?(?:<([^<>\n]*)>|([^\s<>]+))`,
	)
	linkURL      = regexp.MustCompile(`^[a-z]+:`)
	guideHeading = regexp.MustCompile(`(?m)^#+ (.*)$`)
	// A heading's anchor as GitHub makes it: lowercase, punctuation dropped, spaces as dashes.
	anchorPunct = regexp.MustCompile(`[^a-z0-9 _-]`)
)

// guideLinks is each link destination in text outside fenced code, a fence as the budget test reads one; a reference
// label holding an escaped bracket is not read.
func guideLinks(text string) []string {
	lines := strings.Split(text, "\n")
	fenced := ""
	for i, line := range lines {
		t := strings.TrimSpace(line)
		switch {
		case fenced != "":
			if strings.HasPrefix(t, fenced) && strings.Trim(t, fenced[:1]) == "" {
				fenced = ""
			}
			lines[i] = ""
		case codeFence.MatchString(line):
			f := codeFence.FindStringSubmatch(line)
			fenced, lines[i] = f[2]+f[3], ""
		}
	}
	var links []string
	for _, m := range guideLink.FindAllStringSubmatch(strings.Join(lines, "\n"), -1) {
		links = append(links, m[1]+m[2]+m[3]+m[4])
	}
	return links
}

// linkProblems is what is wrong with the links of text, the page at page in fsys: each relative link that does not
// resolve inside fsys from the page's folder, and each anchor that names no heading.
func linkProblems(fsys fs.FS, page, text string) []string {
	var problems []string
	for _, link := range guideLinks(text) {
		target, anchor, _ := strings.Cut(link, "#")
		// A URL leaves the embedded files.
		if linkURL.MatchString(target) {
			continue
		}
		linked := text
		if target != "" {
			b, err := fs.ReadFile(fsys, path.Join(path.Dir(page), target))
			if err != nil {
				problems = append(problems, fmt.Sprintf("%s does not resolve inside the embedded files: %v", link, err))
				continue
			}
			linked = string(b)
		}
		named := func(h []string) bool {
			return strings.ReplaceAll(anchorPunct.ReplaceAllString(strings.ToLower(h[1]), ""), " ", "-") == anchor
		}
		if anchor != "" && !slices.ContainsFunc(guideHeading.FindAllStringSubmatch(linked, -1), named) {
			problems = append(problems, fmt.Sprintf("%s names no heading of %s", link, cmp.Or(target, page)))
		}
	}
	return problems
}

// TestGuides is the one test of every guide page: adding a guide adds its file and nothing here.
func TestGuides(t *testing.T) {
	pages, _ := fs.Glob(assets.FS, "docs/guides/*.md")
	if len(pages) == 0 {
		t.Fatal("no guide under docs/guides/")
	}
	for _, page := range pages {
		t.Run(page, func(t *testing.T) {
			text, _ := fs.ReadFile(assets.FS, page)
			front, ok := FrontMatter(string(text))
			// versions: is decoded as koryph reads it, so a source it cannot read fails here.
			var g struct {
				Covers      []string
				Description string
				Versions    []struct {
					Name, File string
					Fields     []string
				}
			}
			if err := yaml.Unmarshal([]byte(front), &g); !ok || err != nil {
				t.Fatalf("no front matter, or it does not parse: %v", err)
			}
			if len(g.Covers) == 0 || slices.ContainsFunc(g.Covers, func(c string) bool { return strings.TrimSpace(c) == "" }) {
				t.Errorf("covers: %q holds no pattern", g.Covers)
			}
			if s := strings.TrimSpace(g.Description); s == "" || strings.Contains(s, "\n") {
				t.Errorf("description: %q is not one line", g.Description)
			}
			for _, p := range linkProblems(assets.FS, page, string(text)) {
				t.Error(p)
			}
		})
	}
	t.Run("links", func(t *testing.T) {
		for _, c := range []struct{ text, want string }{
			{"[a](../review.md#verdict)", "../review.md#verdict"},
			{`[a](../review.md "title")`, "../review.md"},
			{"[a](<../review.md#verdict>)", "../review.md#verdict"},
			{"[a](<../a b.md>)", "../a b.md"},
			{"[a][r]\n\n[r]: ../a.md", "../a.md"},
			{"   [r]: <../a b.md>", "../a b.md"},
			{"> > [r]:\n> >   ../a.md", "../a.md"},
			{"- [r]: ../a.md\n1. [s]:\n   <../b.md>", "../a.md ../b.md"},
			{"```\n[r]: ../a.md\n[a](../b.md)\n```\n[c](../c.md)", "../c.md"},
			{"~~~ text\n[a](../a.md)\n~~~~\n[r]: ../c.md", "../c.md"},
			{"````md\n```\n[a](../a.md)\n```\n````\n[c](../c.md)", "../c.md"},
			{"- ```toml\n  [r]: ../a.md\n  ```\n- [c](../c.md)", "../c.md"},
			{"```\n[a](../a.md)", ""},
			{"``` `x` ```\n[a](../a.md)", "../a.md"},
		} {
			if got := strings.Join(guideLinks(c.text), " "); got != c.want {
				t.Errorf("guideLinks(%q) = %q, want %q", c.text, got, c.want)
			}
		}
	})
}

// versionProblems is every version page in fsys, docs/guides/<guide>/*.md, and each problem with one of them or with
// its guide's versions:, naming the page.
func versionProblems(fsys fs.FS) (pages, problems []string) {
	guides, _ := fs.Glob(fsys, "docs/guides/*.md")
	// The source names of each guide's versions:, by the guide's folder.
	sources := map[string][]string{}
	for _, g := range guides {
		text, _ := fs.ReadFile(fsys, g)
		front, _ := FrontMatter(string(text))
		var v struct {
			Versions []struct {
				Name, File string
				Fields     []string
			}
		}
		if err := yaml.Unmarshal([]byte(front), &v); err != nil {
			problems = append(problems, fmt.Sprintf("%s: its versions: does not decode: %v", g, err))
		}
		for _, src := range v.Versions {
			if src.Name == "" || !strings.HasSuffix(src.File, ".json") && !strings.HasSuffix(src.File, ".toml") ||
				len(src.Fields) == 0 {
				problems = append(problems, fmt.Sprintf("%s: the source %q under versions: lacks a name, a file whose "+
					"name ends in .json or .toml, or a field", g, src.Name))
			}
			sources[strings.TrimSuffix(g, ".md")] = append(sources[strings.TrimSuffix(g, ".md")], src.Name)
		}
	}
	pages, _ = fs.Glob(fsys, "docs/guides/*/*.md")
	// The page that lists each guide's source and major.
	listed := map[string]string{}
	for _, page := range pages {
		problem := func(format string, args ...any) { problems = append(problems, page+": "+fmt.Sprintf(format, args...)) }
		guide := path.Dir(page)
		if !slices.Contains(guides, guide+".md") {
			problem("there is no guide page %s.md beside its folder", guide)
		}
		text, _ := fs.ReadFile(fsys, page)
		front, ok := FrontMatter(string(text))
		var keys map[string]any
		var v struct {
			Description string
			Versions    []string
		}
		if !ok || yaml.Unmarshal([]byte(front), &keys) != nil || yaml.Unmarshal([]byte(front), &v) != nil {
			problem("no front matter, or it does not parse")
			continue
		}
		if _, ok := keys["covers"]; ok {
			problem("its front matter holds covers:, which only a guide page holds")
		}
		if s := strings.TrimSpace(v.Description); s == "" || strings.Contains(s, "\n") {
			problem("description: %q is not one line", v.Description)
		}
		if len(v.Versions) == 0 {
			problem("versions: lists no major")
		}
		for _, entry := range v.Versions {
			source, major, _ := strings.Cut(entry, " ")
			n, err := strconv.Atoi(major)
			switch {
			case err != nil || n < 0 || strconv.Itoa(n) != major || !slices.Contains(sources[guide], source):
				problem("versions: lists %q, not a source the guide's versions: names and a whole number", entry)
			case listed[guide+" "+entry] != "":
				problem("versions: lists %q, as %s does", entry, listed[guide+" "+entry])
			default:
				listed[guide+" "+entry] = page
			}
		}
		for _, p := range linkProblems(fsys, page, string(text)) {
			problem("%s", p)
		}
	}
	return pages, problems
}

// withZZ is the embedded files with the test guide zz and, as docs/guides/zz/zz-1.md, page.
func withZZ(page string) fs.FS {
	fsys := fstest.MapFS{}
	_ = fs.WalkDir(assets.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := fs.ReadFile(assets.FS, p)
			fsys[p] = &fstest.MapFile{Data: b}
		}
		return err
	})
	fsys["docs/guides/zz.md"] = &fstest.MapFile{Data: []byte("---\ncovers: [\"*.zz\", \"*.zz?\"]\n" +
		"description: A page added for the test.\nversions:\n" +
		"  - name: zz\n    file: zz.json\n    fields: [dependencies.zz, devDependencies.zz, peerDependencies.zz]\n" +
		"  - name: yy\n    file: zz.json\n    fields: [dependencies.yy]\n---\n\n# Zz\n")}
	fsys["docs/guides/zz/zz-1.md"] = &fstest.MapFile{Data: []byte(page)}
	return fsys
}

// TestVersionPages is the one test of every version page (specs/language-guides.md AC42).
func TestVersionPages(t *testing.T) {
	pages, problems := versionProblems(assets.FS)
	for _, page := range pages {
		t.Run(page, func(t *testing.T) {
			for _, p := range problems {
				if strings.HasPrefix(p, page+": ") {
					t.Error(p)
				}
			}
		})
	}
	for _, p := range problems {
		if !slices.ContainsFunc(pages, func(page string) bool { return strings.HasPrefix(p, page+": ") }) {
			t.Error(p)
		}
	}
	const zz1 = "description: What holds only for zz 1.\nversions: [zz 1]\n---\n\n# zz 1\n\n[the guide](../zz.md)\n"
	t.Run("synthetic", func(t *testing.T) {
		if pages, problems := versionProblems(withZZ("---\n" + zz1)); !slices.Contains(pages, "docs/guides/zz/zz-1.md") ||
			problems != nil {
			t.Errorf("the synthetic page zz 1: pages %q, problems %q", pages, problems)
		}
	})
	t.Run("synthetic with covers", func(t *testing.T) {
		_, problems := versionProblems(withZZ("---\ncovers: [\"*.zz\"]\n" + zz1))
		if len(problems) != 1 || !strings.HasPrefix(problems[0], "docs/guides/zz/zz-1.md: ") ||
			!strings.Contains(problems[0], "covers:") {
			t.Errorf("the synthetic page zz 1 with covers: has the problems %q, not one naming it and covers:", problems)
		}
	})
}
