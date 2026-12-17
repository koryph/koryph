// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/koryph/koryph/assets"
)

var (
	// A rule is a list item, or a table row below its header and separator, outside fenced code.
	listItem  = regexp.MustCompile(`^[ \t]*([-*+]|\d+[.)])[ \t]`)
	separator = regexp.MustCompile(`^\|([ \t]*:?-+:?[ \t]*\|)+$`)
	// A backtick fence's line holds no other backtick, so a code span at the start of a line opens none.
	codeFence = regexp.MustCompile("^[ \t]*((?:[-*+]|\\d+[.)])[ \t]+)?(?:(`{3,})[^`]*|(~{3,}).*)$")
	// koryph brief composes each page between a line that opens its element and one that closes it.
	element = regexp.MustCompile(`^<(shared-rules|page|role) path="([^"]*)"(?: replaced-by="([^"]*)")?>$`)
)

// measure is role's start, as koryph brief printed it, against the ceilings of specs/language-guides.md F18: a line
// of the report, and each ceiling it passes.
func measure(role, start string) (string, []string) {
	lines := strings.Count(start, "\n")
	// Only the lines that open and close elements count as composed, so a tag a page quotes in code is not; what
	// every role gets is the shared rules' element, as koryph ships no page for [instructions].all.
	var open, fenced, prev string
	sharedLines, rules, table := 0, 0, false
	times := map[string]int{}
	for _, line := range strings.Split(start, "\n") {
		shared := open == "shared-rules"
		m := element.FindStringSubmatch(line)
		t := strings.TrimSpace(line)
		switch {
		case open == "":
			if m != nil {
				open = m[1]
				times[cmp.Or(m[3], m[2])]++
			}
		case fenced != "":
			// A fence closes on a line of its own character, at least as long, and nothing else.
			if strings.HasPrefix(t, fenced) && strings.Trim(t, fenced[:1]) == "" {
				fenced = ""
			}
		case line == "</"+open+">":
			open = ""
		case codeFence.MatchString(line):
			// A list item may open a fence on its own line: the item is a rule, its code is not.
			f := codeFence.FindStringSubmatch(line)
			fenced = cmp.Or(f[2], f[3])
			if f[1] != "" {
				rules++
			}
		case listItem.MatchString(line):
			rules++
		// A table may be indented under a list item; inside one, a row of dashes is a row, not a separator.
		case !table && separator.MatchString(t) && strings.HasPrefix(prev, "|"):
			table = true
		case table && strings.HasPrefix(t, "|"):
			rules++
		}
		if shared || open == "shared-rules" {
			sharedLines++
		}
		table = table && strings.HasPrefix(t, "|")
		prev = t
	}
	var twice []string
	for p, n := range times {
		if n > 1 {
			twice = append(twice, p)
		}
	}
	slices.Sort(twice)
	var over []string
	for _, c := range []struct {
		what    string
		n, most int
		ceiling string
	}{
		{"what every role gets is", sharedLines, 200, "200 lines"},
		{"its start without a plan is", lines, 500, "500 lines"},
		{"its start without a plan is", len(start), 32768, "32,768 bytes"},
	} {
		if c.n > c.most {
			over = append(over, fmt.Sprintf("%s: %s %d, over the ceiling of %s", role, c.what, c.n, c.ceiling))
		}
	}
	return fmt.Sprintf("%s: %d lines, %d bytes, %d rules; the shared rules %d lines; composed more than once: %s",
		role, lines, len(start), rules, sharedLines, cmp.Or(strings.Join(twice, ", "), "none")), over
}

// every reports the implementer's and the reviewer's start, printed by the koryph at bin in c, with every guide and
// version page of fsys composed in, and the lines of each version page; it requires each page once and checks no
// ceiling (specs/language-guides.md AC23).
func every(t *testing.T, c *repo, bin string, fsys fs.FS) {
	t.Helper()
	guides, _ := fs.Glob(fsys, "docs/guides/*.md")
	text := "---\nspec: specs/x.md\nstatus: approved\nfiles:\n"
	var pages []string
	// Each declaring file's document, by its path: the first field of each source holds the first major of that
	// source of every page, so every page applies at the path its guide's first pattern matches.
	declared := map[string]map[string]any{}
	for _, g := range guides {
		front := guideFront(fsys, g)
		for _, pattern := range front.Covers {
			text += "  - " + strconv.Quote(pattern) + "\n"
		}
		listed := versionPages(fsys, strings.TrimSuffix(path.Base(g), ".md"))
		if listed == nil {
			continue
		}
		at := strings.NewReplacer("*", "x", "?", "x").Replace(front.Covers[0])
		text += "  - " + strconv.Quote(at) + "\n"
		for _, src := range front.Versions {
			var ranges []string
			for _, p := range listed {
				if i := slices.IndexFunc(p.lists, func(l string) bool { return strings.HasPrefix(l, src.Name+" ") }); i >= 0 {
					ranges = append(ranges, "^"+strings.TrimPrefix(p.lists[i], src.Name+" ")+".0.0")
				}
			}
			if ranges == nil {
				continue
			}
			file := path.Join(path.Dir(at), src.File)
			if declared[file] == nil {
				declared[file] = map[string]any{}
			}
			doc, keys := declared[file], strings.Split(src.Fields[0], ".")
			for _, k := range keys[:len(keys)-1] {
				if doc[k] == nil {
					doc[k] = map[string]any{}
				}
				doc = doc[k].(map[string]any)
			}
			// Guides that share the file and field declare the union of their ranges.
			if earlier, ok := doc[keys[len(keys)-1]].(string); ok {
				ranges = append([]string{earlier}, ranges...)
			}
			doc[keys[len(keys)-1]] = strings.Join(ranges, " || ")
		}
		for _, p := range listed {
			pages = append(pages, p.path)
		}
	}
	for _, file := range slices.Sorted(maps.Keys(declared)) {
		var b bytes.Buffer
		if path.Ext(file) == ".toml" {
			_ = toml.NewEncoder(&b).Encode(declared[file])
		} else {
			_ = json.NewEncoder(&b).Encode(declared[file])
		}
		c.onMain(file, b.String())
	}
	c.onMain("plans/every.md", text+"---\n\n# Every guide\n")
	for _, r := range []string{"implementer", "reviewer"} {
		instr, _, _ := strings.Cut(c.ok(t, bin, "brief", r, "every"), "\n<task>\n")
		for _, p := range append(slices.Clone(guides), pages...) {
			if strings.Count(instr, pageElement(fsys, p)) != 1 {
				t.Errorf("koryph brief %s every does not hold %s once", r, p)
			}
		}
		report, _ := measure(r, instr)
		t.Log("budget: " + r + " with every guide and version page: " + strings.TrimPrefix(report, r+": "))
	}
	for _, p := range pages {
		t.Logf("budget: %s: %d lines", p, strings.Count(pageElement(fsys, p), "\n")-1)
	}
}

// TestBudget measures each role's start without a plan, printed by koryph brief over the pages koryph ships, and
// fails for each ceiling one passes.
func TestBudget(t *testing.T) {
	c := doctored(t)
	pages, _ := fs.Glob(assets.FS, "roles/*.md")
	for _, page := range pages {
		r := strings.TrimSuffix(path.Base(page), ".md")
		report, over := measure(r, c.ok(t, "koryph", "brief", r))
		t.Log("budget: " + report)
		for _, o := range over {
			t.Error(o)
		}
	}
	every(t, c, "koryph", assets.FS)
	bin := guided(t, "zz 1")
	gc, _ := guidedRepo(t, bin, "")
	every(t, gc, bin, zzFS("zz 1"))
	t.Run("a start at its ceilings is within them, and one past each fails", func(t *testing.T) {
		start := func(shared, lines, bytes int) string {
			s := "\n<shared-rules path=\"a\">\n" + strings.Repeat("\n", shared-2) + "</shared-rules>\n" +
				strings.Repeat("\n", lines-shared-1)
			return s + strings.Repeat("x", bytes-len(s))
		}
		for _, n := range []struct{ shared, lines, bytes, over int }{
			{200, 500, 32768, 0}, {201, 500, 32768, 1}, {200, 501, 32768, 1}, {200, 500, 32769, 1},
		} {
			report, over := measure("r", start(n.shared, n.lines, n.bytes))
			want := fmt.Sprintf("r: %d lines, %d bytes, 0 rules; the shared rules %d lines; composed more than once: none",
				n.lines, n.bytes, n.shared)
			if len(over) != n.over || report != want {
				t.Errorf("%d shared lines, %d lines and %d bytes: %s, passing %q", n.shared, n.lines, n.bytes, report, over)
			}
		}
	})
	t.Run("a tag or a list a page quotes in code is not counted, nor a false fence or table row", func(t *testing.T) {
		start := "\n<page path=\"a.md\">\n- one\n- ```sh\n- quoted\n  ```\n````md\n```\n- quoted\n" +
			"<page path=\"a.md\">\n```\n````\n| not a table\n\n| a |\n| - |\n| two |\n| --- |\n\n" +
			"``` ` and `` ```\n- five\n- six\n  | b |\n  | - |\n  | seven |\n\n| c |\n| : |\n| not a row |\n</page>\n"
		if report, _ := measure("r", start); !strings.HasSuffix(report, " 7 rules; the shared rules 0 lines; "+
			"composed more than once: none") {
			t.Errorf("the report: %s", report)
		}
	})
	installed := func(p string) string {
		b, _ := fs.ReadFile(assets.FS, p)
		return string(b)
	}
	// Each case lengthens one installed page the planner reads, through the project page that replaces it, by more
	// than the ceiling on its own, so a later trim of the page leaves the case past it.
	for _, p := range []string{"docs/plans.md", "AGENTS.md"} {
		c.onMain("docs/dev/"+path.Base(p), installed(p))
	}
	c.onMain("koryph.toml", "[instructions.replace]\n\"docs/plans.md\" = \"docs/dev/plans.md\"\n"+
		"\"AGENTS.md\" = \"docs/dev/AGENTS.md\"\n")
	for _, tc := range []struct{ name, page, longer, want string }{
		{"a start past 500 lines", "docs/plans.md", strings.Repeat("Line.\n", 501),
			`^planner: its start without a plan is \d+, over the ceiling of 500 lines$`},
		{"a start past 32 KiB", "docs/plans.md", strings.Repeat(strings.Repeat("x", 799)+"\n", 41),
			`^planner: its start without a plan is \d+, over the ceiling of 32,768 bytes$`},
		{"the shared rules past 200 lines", "AGENTS.md", strings.Repeat("Line.\n", 201),
			`^planner: what every role gets is \d+, over the ceiling of 200 lines$`},
	} {
		t.Run(tc.name+" fails, naming the role and the ceiling", func(t *testing.T) {
			c.onMain("docs/dev/"+path.Base(tc.page), installed(tc.page)+tc.longer)
			_, over := measure("planner", c.ok(t, "koryph", "brief", "planner"))
			c.onMain("docs/dev/"+path.Base(tc.page), installed(tc.page))
			if !slices.ContainsFunc(over, regexp.MustCompile(tc.want).MatchString) {
				t.Errorf("koryph brief planner passes %q, not /%s/", over, tc.want)
			}
		})
	}
	t.Run("the report names a page composed twice", func(t *testing.T) {
		c.onMain("koryph.toml", "[instructions.replace]\n\"docs/review.md\" = \"docs/dev/plans.md\"\n"+
			"\"docs/testing.md\" = \"docs/dev/plans.md\"\n")
		report, _ := measure("implementer", c.ok(t, "koryph", "brief", "implementer"))
		if !strings.HasSuffix(report, "; composed more than once: docs/dev/plans.md") {
			t.Errorf("the implementer's report: %s", report)
		}
	})
}
