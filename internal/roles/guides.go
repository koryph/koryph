// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package roles

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
	"go.yaml.in/yaml/v3"
)

// Guide is an installed guide page: its name, its installed path, the file patterns it covers, its summary, the
// sources of a project's version its versions: names and its version pages.
type Guide struct {
	Name, path string
	covers     []string
	summary    string
	sources    []source
	pages      []versionPage
}

// InstalledGuides are the guide pages this koryph embeds, in name order, each with its version pages.
func InstalledGuides(assets fs.FS) ([]Guide, error) {
	pages, _ := fs.Glob(assets, "docs/guides/*.md")
	var guides []Guide
	for _, page := range pages {
		var g struct {
			Covers      []string
			Description string
			Versions    []source
		}
		if !frontMatter(assets, page, &g) {
			return nil, report.Fail("%s has no front matter that parses", page)
		}
		name := strings.TrimSuffix(path.Base(page), ".md")
		guide := Guide{name, ".koryph/" + page, g.Covers, g.Description, g.Versions, nil}
		var err error
		if guide.pages, err = guidePages(assets, guide); err != nil {
			return nil, err
		}
		guides = append(guides, guide)
	}
	// File order and name order differ for a name such as a-b.
	slices.SortFunc(guides, func(a, b Guide) int { return strings.Compare(a.Name, b.Name) })
	return guides, nil
}

// frontMatter decodes the front matter of the embedded page into v and reports whether it parses.
func frontMatter(assets fs.FS, page string, v any) bool {
	text, _ := fs.ReadFile(assets, page)
	front, ok := plan.FrontMatter(string(text))
	return ok && yaml.Unmarshal([]byte(front), v) == nil
}

// guidePages are g's version pages, docs/guides/<name>/*.md, by the place of their first entry's source in g's
// versions:, then by its major.
func guidePages(assets fs.FS, g Guide) ([]versionPage, error) {
	paths, _ := fs.Glob(assets, "docs/guides/"+g.Name+"/*.md")
	var pages []versionPage
	for _, page := range paths {
		var v struct{ Versions []string }
		if !frontMatter(assets, page, &v) {
			return nil, report.Fail("%s has no front matter that parses", page)
		}
		p := versionPage{path: ".koryph/" + page}
		for _, entry := range v.Versions {
			src, text, _ := strings.Cut(entry, " ")
			major, err := strconv.Atoi(text)
			if err != nil || major < 0 {
				return nil, report.Fail("%s lists %q under versions:, which is not a source and a major", page, entry)
			}
			p.lists = append(p.lists, listed{src, major})
		}
		if p.lists == nil {
			return nil, report.Fail("%s lists no major under versions:", page)
		}
		pages = append(pages, p)
	}
	at := func(p versionPage) int {
		return slices.IndexFunc(g.sources, func(s source) bool { return s.Name == p.lists[0].source })
	}
	slices.SortFunc(pages, func(a, b versionPage) int {
		return cmp.Or(cmp.Compare(at(a), at(b)), cmp.Compare(a.lists[0].major, b.lists[0].major))
	})
	return pages, nil
}

// trackedOnMain is each file main's tree holds; nothing without main.
func trackedOnMain(r *git.Repo) ([]string, error) {
	if r.MainID == "" {
		return nil, nil
	}
	tracked, err := r.Must("ls-tree", "-r", "-z", "--name-only", r.MainID)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(tracked, "\x00"), "\x00"), nil
}

// planGuides are the installed paths of the plan's guides, in name order: each guide off does not name with a pattern
// that matches one of the plan's files: entries read as a path, or a file tracked on main that an entry matches; and,
// by each one's path, its version pages that apply to the plan's files.
func planGuides(
	r *git.Repo,
	assets fs.FS,
	p plan.Plan,
	off []string,
) (guides []string, versions map[string][]string, err error) {
	tracked, err := trackedOnMain(r)
	if err != nil {
		return nil, nil, err
	}
	paths := slices.Clone(p.Files)
	for _, f := range tracked {
		if settings.Matches(f, p.Files) {
			paths = append(paths, f)
		}
	}
	installed, err := InstalledGuides(assets)
	if err != nil {
		return nil, nil, err
	}
	versions = map[string][]string{}
	for _, g := range installed {
		if !slices.Contains(off, g.Name) &&
			slices.ContainsFunc(paths, func(f string) bool { return settings.Matches(f, g.covers) }) {
			guides = append(guides, g.path)
			if versions[g.path], err = planVersions(r, g, p.Files, tracked); err != nil {
				return nil, nil, err
			}
		}
	}
	return guides, versions, nil
}

// guideIndex is the planner's index of the installed guides, one line each, those off names marked, ending with the
// majors its version pages list.
func guideIndex(guides []Guide, off []string) string {
	b := "\n<guides>\nThe guide pages, each at .koryph/docs/guides/<name>.md. A plan's files: load each guide that " +
		"is not off and one of whose patterns matches an entry read as a path, or a file tracked on the main branch " +
		"that an entry matches.\n\n"
	for _, g := range guides {
		name := g.Name
		if slices.Contains(off, g.Name) {
			name += " (off)"
		}
		var listed []string
		for _, p := range g.pages {
			for _, l := range p.lists {
				listed = append(listed, l.source+" "+strconv.Itoa(l.major))
			}
		}
		line := "- " + name + ": `" + strings.Join(g.covers, "`, `") + "`. " + g.summary
		if listed != nil {
			line += " Version pages: " + strings.Join(listed, ", ") + "."
		}
		b += line + "\n"
	}
	return b + "</guides>\n"
}

// SkillsWrong is what is wrong with plan slug's skills: list: more than three names, and each name with no folder
// in the skills directory of the checkout at top.
func SkillsWrong(top, slug string, p plan.Plan) []string {
	var wrong []string
	if len(p.Skills) > 3 {
		wrong = append(wrong, fmt.Sprintf("plans/%s.md names %d skills under skills:, over the three a plan may name",
			slug, len(p.Skills)))
	}
	for _, name := range p.Skills {
		// A name that is no skill's, such as one with a slash, is not installed whatever folder it leads to.
		if info, err := os.Stat(
			filepath.Join(top, settings.SkillsDir+name),
		); !settings.SkillName.MatchString(name) || err != nil ||
			!info.IsDir() {
			wrong = append(wrong, "plans/"+slug+".md names the skill "+name+
				", which is not installed (no folder "+settings.SkillsDir+name+"/)")
		}
	}
	return wrong
}

// SkillLine is the line a start holds for a skill its plan names.
func SkillLine(name string) string {
	return "The plan names the skill `" + name + "`: invoke it by its name or, where this session cannot invoke " +
		"skills, read `" + settings.SkillsDir + name + "/SKILL.md`."
}
