// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package roles

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
	"go.yaml.in/yaml/v3"
)

// Guide is an installed guide page: its name, its installed path, the file patterns it covers and its summary.
type Guide struct {
	Name, path string
	covers     []string
	summary    string
}

// InstalledGuides are the guide pages this koryph embeds, in name order.
func InstalledGuides(assets fs.FS) []Guide {
	pages, _ := fs.Glob(assets, "docs/guides/*.md")
	var guides []Guide
	for _, page := range pages {
		text, _ := fs.ReadFile(assets, page)
		var g struct {
			Covers      []string
			Description string
		}
		front, ok := plan.FrontMatter(string(text))
		if !ok || yaml.Unmarshal([]byte(front), &g) != nil {
			report.Fail("%s has no front matter that parses", page)
		}
		name := strings.TrimSuffix(path.Base(page), ".md")
		guides = append(guides, Guide{name, ".koryph/" + page, g.Covers, g.Description})
	}
	// File order and name order differ for a name such as a-b.
	slices.SortFunc(guides, func(a, b Guide) int { return strings.Compare(a.Name, b.Name) })
	return guides
}

// planGuides are the installed paths of the plan's guides, in name order: each guide off does not name with a pattern
// that matches one of the plan's files: entries read as a path, or a file tracked on main that an entry matches.
func planGuides(r *git.Repo, assets fs.FS, p plan.Plan, off []string) []string {
	paths := slices.Clone(p.Files)
	if r.MainID != "" {
		tracked := strings.TrimSuffix(r.Must("ls-tree", "-r", "-z", "--name-only", r.MainID), "\x00")
		for _, f := range strings.Split(tracked, "\x00") {
			if settings.Matches(f, p.Files) {
				paths = append(paths, f)
			}
		}
	}
	var loaded []string
	for _, g := range InstalledGuides(assets) {
		if !slices.Contains(off, g.Name) &&
			slices.ContainsFunc(paths, func(f string) bool { return settings.Matches(f, g.covers) }) {
			loaded = append(loaded, g.path)
		}
	}
	return loaded
}

// guideIndex is the planner's index of the installed guides, one line each, those off names marked.
func guideIndex(assets fs.FS, off []string) string {
	b := "\n<guides>\nThe guide pages, each at .koryph/docs/guides/<name>.md. A plan's files: load each guide that " +
		"is not off and one of whose patterns matches an entry read as a path, or a file tracked on the main branch " +
		"that an entry matches.\n\n"
	for _, g := range InstalledGuides(assets) {
		name := g.Name
		if slices.Contains(off, g.Name) {
			name += " (off)"
		}
		b += "- " + name + ": `" + strings.Join(g.covers, "`, `") + "`. " + g.summary + "\n"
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
