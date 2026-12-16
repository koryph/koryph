// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"cmp"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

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
			var g struct {
				Covers      []string
				Description string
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
			for _, link := range guideLinks(string(text)) {
				target, anchor, _ := strings.Cut(link, "#")
				// A URL leaves the embedded files.
				if linkURL.MatchString(target) {
					continue
				}
				linked := text
				if target != "" {
					var err error
					if linked, err = fs.ReadFile(assets.FS, path.Join("docs/guides", target)); err != nil {
						t.Errorf("%s does not resolve inside the embedded files: %v", link, err)
						continue
					}
				}
				named := func(h []string) bool {
					return strings.ReplaceAll(anchorPunct.ReplaceAllString(strings.ToLower(h[1]), ""), " ", "-") == anchor
				}
				if anchor != "" && !slices.ContainsFunc(guideHeading.FindAllStringSubmatch(string(linked), -1), named) {
					t.Errorf("%s names no heading of %s", link, cmp.Or(target, page))
				}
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
