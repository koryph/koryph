// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package roles reads the user's settings and composes a role from its pages, with independence and
// the harness's start.
package roles

import (
	"cmp"
	"encoding/json"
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
	"strings"
	"syscall"

	"github.com/BurntSushi/toml"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
	"go.yaml.in/yaml/v3"
)

// Settings is the user's tiers.toml: the harnesses they have, the model each tier means in each, the harness that runs
// each role (the first known listed one when its own is not), their Orca settings, and the warnings for what was left
// out.
type Settings struct {
	Harnesses           []string
	Claude, Codex, Grok map[string]string
	Roles               map[string]string
	Orca                struct {
		Enabled            bool
		Configure          bool
		Reviewer           string
		SupervisorApproves bool `toml:"supervisor_approves"`
	}
	File     string   `toml:"-"`
	Warnings []string `toml:"-"`
	// pages are the role pages, whose tiers model reads.
	pages map[string]rolePage
}

// UserSettings reads tiers.toml in the user's settings directory user, against the role pages in assets.
func UserSettings(user string, assets fs.FS) (Settings, error) {
	pages, err := rolePages(assets)
	if err != nil {
		return Settings{}, err
	}
	s := Settings{File: filepath.Join(user, "tiers.toml"), pages: pages}
	s.Orca.SupervisorApproves, s.Orca.Configure = true, true
	meta, err := toml.DecodeFile(s.File, &s)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Settings{}, report.Fail("%s does not parse", s.File)
	}
	known, listed := []string{"claude", "codex", "grok"}, s.Harnesses
	var unread []string
	for _, k := range meta.Undecoded() {
		// A table named after a listed harness koryph does not know belongs to that harness, which is left out;
		// [orca] is koryph's own.
		if k[0] == "orca" || !slices.Contains(listed, k[0]) {
			unread = append(unread, k.String())
		}
	}
	for table, keys := range map[string]map[string]string{
		"roles": s.Roles, "claude": s.Claude, "codex": s.Codex, "grok": s.Grok,
	} {
		for k := range keys {
			if _, role := pages[k]; !role && (table == "roles" || !slices.Contains(tiers, k)) {
				unread = append(unread, table+"."+k)
			}
		}
	}
	if slices.Sort(unread); unread != nil {
		return Settings{}, report.Refuse(
			"to use "+s.File,
			"it has keys koryph does not read: "+strings.Join(unread, ", "),
			"correct them in "+s.File,
			"you",
		)
	}
	if s.Orca.Reviewer != "" && s.Orca.Reviewer != "job" {
		return Settings{}, report.Refuse(
			"to use "+s.File,
			"orca.reviewer is '"+s.Orca.Reviewer+"'; it takes only \"job\"",
			"correct it in "+s.File,
			"you",
		)
	}
	s.Harnesses = slices.DeleteFunc(slices.Clone(listed), func(h string) bool { return !slices.Contains(known, h) })
	for _, h := range listed {
		if !slices.Contains(known, h) {
			s.Warnings = append(
				s.Warnings,
				"harnesses in "+s.File+" names '"+h+"', which koryph does not know (claude, codex, grok); it uses "+cmp.Or(
					strings.Join(s.Harnesses, ", "),
					"none",
				),
			)
		}
	}
	if len(s.Harnesses) == 0 {
		return Settings{Orca: s.Orca, File: s.File, Warnings: s.Warnings}, nil
	}
	resolved, unset := map[string]string{}, []string{}
	for _, r := range slices.Sorted(maps.Keys(pages)) {
		h, set := s.Roles[r]
		if !slices.Contains(s.Harnesses, h) {
			if set {
				s.Warnings = append(
					s.Warnings,
					"roles."+r+" in "+s.File+" names '"+h+"', which is not among the known harnesses it lists; "+
						r+" runs in "+s.Harnesses[0],
				)
			} else if len(s.Harnesses) > 1 {
				unset = append(unset, "roles."+r)
			}
			h = s.Harnesses[0]
		}
		resolved[r] = h
	}
	if len(unset) > 0 {
		s.Warnings = append(
			s.Warnings,
			s.File+" lists several harnesses and sets no "+strings.Join(unset, ", ")+"; those roles run in "+s.Harnesses[0],
		)
	}
	s.Roles = resolved
	return s, nil
}

// model is role's model in harness h: its own, else its tier's.
func (s Settings) model(h, role string) string {
	m := map[string]map[string]string{"claude": s.Claude, "codex": s.Codex, "grok": s.Grok}[h]
	return cmp.Or(m[role], m[s.pages[role].Tier])
}

// Independence is the level the user's settings give a review, the line that states it, and the
// next step when they give no harness.
func (s Settings) Independence() (level int, line, next string) {
	hi, hr := s.Roles["implementer"], s.Roles["reviewer"]
	mi, mr := s.model(hi, "implementer"), s.model(hr, "reviewer")
	switch {
	case hi == "":
		next = "set harnesses in " + s.File
	case hi != hr:
		level = 2
	case mi != "" && mr != "" && mi != mr:
		level = 1
	}
	var known []string
	for _, r := range [][2]string{{"implementer", hi + " " + mi}, {"reviewer", hr + " " + mr}} {
		if d := strings.TrimSpace(r[1]); d != "" {
			known = append(known, r[0]+" "+d)
		}
	}
	if line = settings.Levels[level]; known != nil {
		line += " (" + strings.Join(known, ", ") + ")"
	}
	return level, report.Printable(line, ""), next
}

// RequireIndependence refuses what below the project's floor and returns the line.
func RequireIndependence(r *git.Repo, what string, c settings.Config, s Settings) (string, error) {
	level, line, next := s.Independence()
	if floor := c.Review.Independence; level < slices.Index(settings.Levels, floor) {
		lack := map[string]string{
			"harness": "another harness for the reviewer",
			"model":   "a model of its own for the reviewer beside a named one for the implementer",
		}[floor]
		return "", report.Refuse(
			what,
			"the settings reach "+line+", below review.independence "+floor+" on "+r.Main,
			cmp.Or(next, "set "+lack+" in "+s.File),
			"you",
		)
	}
	return line, nil
}

var tiers = []string{"planning", "standard", "fast"}

type rolePage struct {
	Description, Tier string
	Write             bool
	// The roles it starts, which Claude Code gets as its sub-agents.
	Starts []string
}

func rolePages(assets fs.FS) (map[string]rolePage, error) {
	roles := map[string]rolePage{}
	pages, _ := fs.Glob(assets, "roles/*.md")
	for _, page := range pages {
		text, _ := fs.ReadFile(assets, page)
		var r rolePage
		front, _, _ := strings.Cut(strings.TrimPrefix(string(text), "---\n"), "\n---\n")
		if yaml.Unmarshal([]byte(front), &r) != nil || r.Description == "" || !slices.Contains(tiers, r.Tier) {
			return nil, report.Fail("%s has no description or no tier planning, standard or fast in its front matter", page)
		}
		roles[strings.TrimSuffix(path.Base(page), ".md")] = r
	}
	return roles, nil
}

// readFirst is each page the "Read first:" list of text, the page at from, links to, as a path from the project's top.
func readFirst(text, from string) []string {
	_, list, _ := strings.Cut(text, "\nRead first:\n\n")
	list, _, _ = strings.Cut(list, "\n\n")
	var pages []string
	for _, m := range regexp.MustCompile(`\]\(([^)#]*)`).FindAllStringSubmatch(list, -1) {
		pages = append(pages, path.Join(path.Dir(from), m[1]))
	}
	return pages
}

// Sources is what a role is composed from: this koryph's pages, [instructions] of koryph.toml on main and the guides
// its [guides] turns off.
type Sources struct {
	added         map[string][]string
	replaced      map[string]string
	text          map[string]string
	Listed, Wrong []string
	off           []string
	// assets holds the installed pages, and guides are its guides, which the planner's index lists.
	assets fs.FS
	guides []Guide
}

// page is the text of the page at p, a path from the project's top: a project page as the checkout held it when
// checked, an installed page as this koryph holds it; and whether there is one.
func (s Sources) page(p string) (string, bool) {
	if text, ok := s.text[p]; ok {
		return text, true
	}
	installed, ok := strings.CutPrefix(p, ".koryph/")
	b, err := fs.ReadFile(s.assets, installed)
	return string(b), ok && err == nil && path.Ext(p) == ".md"
}

// ProjectPages checks [instructions] of c, keeping the text of each project page it names.
func ProjectPages(r *git.Repo, c settings.Config, assets fs.FS) (Sources, error) {
	s := Sources{
		added:    map[string][]string{},
		replaced: map[string]string{},
		text:     map[string]string{},
		off:      c.Guides.Off,
		assets:   assets,
	}
	roles, err := rolePages(assets)
	if err != nil {
		return Sources{}, err
	}
	composed := []string{".koryph/AGENTS.md"}
	for r := range roles {
		own := ".koryph/roles/" + r + ".md"
		text, _ := s.page(own)
		composed = append(append(composed, own), readFirst(text, own)...)
	}
	if s.guides, err = InstalledGuides(assets); err != nil {
		return Sources{}, err
	}
	for _, g := range s.guides {
		composed = append(composed, g.path)
		for _, v := range g.pages {
			composed = append(composed, v.path)
		}
	}
	// Pages are read through the checkout's top, so no link leads outside it.
	top, err := os.OpenRoot(r.Top)
	if err != nil {
		return Sources{}, report.Fail("cannot open the checkout: %v", err)
	}
	defer top.Close()
	// project keeps the text of f if it is the exact path of a tracked file read as a regular file inside the checkout,
	// and says whether it is.
	project := func(f any) (bool, error) {
		p, _ := f.(string)
		out, code, err := r.Run("ls-files", "-z", "--", ":(literal)"+p)
		if err != nil || code != 0 || out != p+"\x00" {
			return false, err
		}
		info, err := top.Stat(p)
		if err != nil || !info.Mode().IsRegular() {
			return false, nil
		}
		b, err := top.ReadFile(p)
		if err == nil {
			s.text[p] = string(b)
		}
		return err == nil, nil
	}
	for _, k := range slices.Sorted(maps.Keys(c.Instructions)) {
		entry := "instructions." + k
		list, isList := c.Instructions[k].([]any)
		table, isTable := c.Instructions[k].(map[string]any)
		_, isRole := roles[k]
		switch {
		case k == "replace" && isTable:
			for _, installed := range slices.Sorted(maps.Keys(table)) {
				at, by, wrongBefore := ".koryph/"+installed, table[installed], len(s.Wrong)
				if !slices.Contains(composed, at) {
					s.Wrong = append(s.Wrong, entry+" "+installed+" is no page a role is composed from")
				}
				if tracked, err := project(by); err != nil {
					return Sources{}, err
				} else if !tracked {
					s.Wrong = append(s.Wrong, fmt.Sprintf("%s %s %v is not a tracked file the checkout reads", entry, installed, by))
					continue
				}
				s.replaced[at] = by.(string)
				for _, t := range readFirst(s.text[s.replaced[at]], s.replaced[at]) {
					if _, known := s.page(t); !strings.HasPrefix(installed, "roles/") || known {
						continue
					}
					tracked := false
					if !strings.HasPrefix(t, ".koryph/") {
						if tracked, err = project(t); err != nil {
							return Sources{}, err
						}
					}
					if !tracked {
						s.Wrong = append(s.Wrong, entry+" "+installed+": its Read first: list links to "+t+
							", which is neither installed nor a tracked file the checkout reads")
					}
				}
				if len(s.Wrong) == wrongBefore {
					s.Listed = append(s.Listed, at+" is replaced by "+s.replaced[at])
				}
			}
		case (k == "all" || isRole) && isList:
			for _, f := range list {
				p, _ := f.(string)
				tracked, err := project(f)
				if err != nil {
					return Sources{}, err
				}
				if !tracked {
					s.Wrong = append(s.Wrong, fmt.Sprintf("%s %v is not a tracked file the checkout reads", entry, f))
				} else if !slices.Contains(s.added[k], p) {
					s.added[k] = append(s.added[k], p)
					s.Listed = append(s.Listed, k+" adds "+p)
				}
			}
		default:
			s.Wrong = append(s.Wrong, entry+" is not all or a role with a list, or replace with a table")
		}
	}
	return s, nil
}

// Require refuses while the check of [instructions] names an entry.
func (s Sources) Require(r *git.Repo) error {
	if s.Wrong != nil {
		return report.Refuse(
			"to use [instructions] of koryph.toml on "+r.Main,
			strings.Join(s.Wrong, "; "),
			"restore each page in the checkout, or ask the owner to correct koryph.toml on "+r.Main,
			"you",
		)
	}
	return nil
}

// instructions is role's instructions in full: the shared rules, the project pages added for all, the guides its plan
// loads, each page its "Read first:" list links to, its own page, then the project pages added for it, each once and
// each guide followed by its version pages in versions; then the planner's index of the guides, a line for each skill
// its plan names, and for the supervisor of a user with Orca enabled their orca.supervisor_approves. A replaced page's
// text is its replacement's, whose relative links lead from where it is.
func instructions(
	role string,
	s Sources,
	u Settings,
	guides []string,
	versions map[string][]string,
	skills []string,
) string {
	own := ".koryph/roles/" + role + ".md"
	ownFrom := cmp.Or(s.replaced[own], own)
	ownText, _ := s.page(ownFrom)
	first := readFirst(ownText, ownFrom)
	// A guide the role's page reads first stays where that list puts it.
	guides = slices.DeleteFunc(slices.Clone(guides), func(g string) bool { return slices.Contains(first, g) })
	var order, selected []string
	for _, pages := range versions {
		selected = append(selected, pages...)
	}
	for _, p := range slices.Concat(
		[]string{".koryph/AGENTS.md"},
		s.added["all"],
		guides,
		first,
		[]string{own},
		s.added[role],
	) {
		// A version page the plan selects stands right after its guide, even where a page reads it first; any other
		// page keeps its first place.
		if slices.Contains(selected, p) {
			continue
		}
		for _, q := range append([]string{p}, versions[p]...) {
			if !slices.Contains(order, q) {
				order = append(order, q)
			}
		}
	}
	b := "These are your instructions as koryph's " + role +
		" in full; the project's own `AGENTS.md` comes from the harness.\n"
	for i, p := range order {
		tag, attr, from := map[bool]string{true: "page", false: "shared-rules"}[i > 0], "", cmp.Or(s.replaced[p], p)
		if p == own {
			tag = "role"
		}
		if from != p {
			attr = " replaced-by=\"" + from + "\""
		}
		// The page whole but for its front matter and licence lines, each relative link leading from the project's top.
		text, _ := s.page(from)
		if strings.HasPrefix(text, "---\n") {
			_, text, _ = strings.Cut(text, "\n---\n")
		}
		text = regexp.MustCompile(`(?m)^<!-- SPDX-.*-->\n+`).ReplaceAllString(text, "")
		// A target with a colon is a URL, and one that starts with # a place in the same page: both stay.
		text = regexp.MustCompile(`\]\([^)#:][^):]*\)`).ReplaceAllStringFunc(text, func(link string) string {
			return "](" + path.Join(path.Dir(from), link[2:len(link)-1]) + ")"
		})
		b += "\n<" + tag + " path=\"" + p + "\"" + attr + ">\n" + strings.TrimSpace(text) + "\n</" + tag + ">\n"
	}
	if role == "planner" {
		b += guideIndex(s.guides, s.off)
	}
	if len(skills) > 0 {
		b += "\n"
	}
	for _, name := range skills {
		b += SkillLine(name) + "\n"
	}
	// The supervisor gets at launch the one setting its rule 12 needs.
	if role == "supervisor" && u.Orca.Enabled {
		on := map[bool]string{true: "on", false: "off"}[u.Orca.SupervisorApproves]
		b += "\nUnder Orca, the user's orca.supervisor_approves is " + on + ": follow rule 12 of .koryph/docs/orca.md.\n"
	}
	return b
}

// task is plan slug's task as the main branch holds it, and the plan; a plan main does not hold is refused.
func task(r *git.Repo, slug string) (string, plan.Plan, error) {
	if err := plan.RequireSlug("the task", slug); err != nil {
		return "", plan.Plan{}, err
	}
	p, err := plan.Read(r, slug)
	if err != nil {
		return "", plan.Plan{}, err
	}
	text, _, err := r.OnMain("plans/" + slug + ".md")
	if err != nil {
		return "", plan.Plan{}, err
	}
	worktree, err := r.Must("for-each-ref", "--format=%(worktreepath)", "refs/heads/plan/"+slug)
	if err != nil {
		return "", plan.Plan{}, err
	}
	where := "no worktree has it checked out"
	if wt := strings.TrimSpace(worktree); wt != "" {
		where = "checked out in " + wt
	}
	return "<task>\nplan: plans/" + slug + ".md, status " + p.Status + ", as " + r.Main + " holds it\nspec: " +
		p.Spec + "\nbranch: plan/" + slug + ", " + where + "\nmain branch: " + r.Main + "\n\n" +
		strings.TrimRight(text, "\n") + "\n</task>\n", p, nil
}

// Run starts ROLE [PLAN] in its harness in koryph's place; as brief it prints the text instead and starts nothing.
func Run(r *git.Repo, o report.IO, assets fs.FS, user, command string, args []string) error {
	// Joined, a missing or extra argument is refused as a role.
	name, slug := strings.Join(args, " "), ""
	if len(args) == 2 {
		name, slug = args[0], args[1]
	}
	roles, err := rolePages(assets)
	if err != nil {
		return err
	}
	page, ok := roles[name]
	if !ok {
		return report.Refuse(
			"to start a role",
			"there is no role '"+name+"'; the roles are "+strings.Join(slices.Sorted(maps.Keys(roles)), ", "),
			"koryph "+command+" ROLE [PLAN]",
			"you",
		)
	}
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	src, err := ProjectPages(r, c, assets)
	if err != nil {
		return err
	}
	if err := src.Require(r); err != nil {
		return err
	}
	// The task follows the instructions after a blank line; only the implementer's and the reviewer's start loads
	// what the plan names.
	var work string
	var guides, skills []string
	var versions map[string][]string
	if slug != "" {
		text, p, err := task(r, slug)
		if err != nil {
			return err
		}
		work = "\n" + text
		if name == "implementer" || name == "reviewer" {
			if wrong := SkillsWrong(r.Top, slug, p); wrong != nil {
				return report.Refuse(
					"to start "+name,
					strings.Join(wrong, "; "),
					"correct skills: in plans/"+slug+".md on "+r.Main+", or install the skill through a plan",
					"owner",
				)
			}
			if guides, versions, err = planGuides(r, assets, p, c.Guides.Off); err != nil {
				return err
			}
			skills = p.Skills
		}
	}
	s, err := UserSettings(user, assets)
	if err != nil {
		return err
	}
	if command == "brief" {
		fmt.Fprint(o.Out, instructions(name, src, s, guides, versions, skills)+work)
		return nil
	}
	for _, w := range s.Warnings {
		fmt.Fprintln(o.Err, "koryph role: warning: "+w)
	}
	if len(s.Harnesses) == 0 {
		return report.Refuse("to start "+name, "the user lists no known harness", "set harnesses in "+s.File, "you")
	}
	h := s.Roles[name]
	var argv []string
	if h == "claude" {
		agents := map[string]any{}
		for _, a := range append([]string{name}, page.Starts...) {
			// With orca.reviewer = "job" the reviewer runs once, as a recorded job, not as a sub-agent.
			if s.Roles[a] != "claude" || a == "reviewer" && a != name && s.Orca.Reviewer == "job" {
				continue
			}
			// What the plan adds goes to the named role alone, not to the roles it starts.
			var g, k []string
			var v map[string][]string
			if a == name {
				g, v, k = guides, versions, skills
			}
			agent := map[string]any{"description": roles[a].Description, "prompt": instructions(a, src, s, g, v, k)}
			if m := s.model("claude", a); m != "" {
				agent["model"] = m
			}
			if !roles[a].Write {
				agent["tools"], agent["disallowedTools"], agent["permissionMode"] = []string{"Read", "Grep", "Glob", "Bash"},
					[]string{"Edit", "Write", "NotebookEdit"}, "dontAsk"
			}
			agents["koryph-"+a] = agent
		}
		j, _ := json.Marshal(agents)
		// One argument of a command is limited to 128 KiB on Linux.
		if len(j) > 120_000 {
			return report.Refuse(
				"to start "+name,
				fmt.Sprintf("its Claude Code agents are %d bytes, over the 120,000 one argument may hold", len(j)),
				"run the roles it starts in another harness (roles in "+s.File+")",
				"you",
			)
		}
		argv = []string{"claude", "--agents", string(j), "--agent", "koryph-" + name}
		if !page.Write {
			// The session's sandbox keeps the shell from writing to the clone or committing; it needs absolute paths.
			top, err := r.Must("rev-parse", "--show-toplevel")
			if err != nil {
				return err
			}
			common, err := r.CommonDir("")
			if err != nil {
				return err
			}
			deny := map[string]any{"denyWrite": []string{strings.TrimSpace(top), common}}
			sandbox, _ := json.Marshal(
				map[string]any{
					"sandbox": map[string]any{
						"enabled":                  true,
						"failIfUnavailable":        true,
						"allowUnsandboxedCommands": false,
						"filesystem":               deny,
					},
				},
			)
			argv = append(argv, "--settings", string(sandbox))
		}
		if work != "" {
			// The run-once form prints its verdict and exits; without a plan it would have nothing to answer.
			if name == "reviewer" && s.Orca.Reviewer == "job" {
				argv = append(argv, "--print")
			}
			argv = append(argv, strings.TrimPrefix(work, "\n"))
		}
	} else {
		// Each harness's command, its writing sandbox and what precedes the prompt.
		cmd := map[string][3]string{
			"codex": {"codex exec", "workspace-write", ""},
			"grok":  {"grok", "workspace", "--single"},
		}[h]
		argv = append(strings.Fields(cmd[0]), "--sandbox", map[bool]string{false: "read-only", true: cmd[1]}[page.Write])
		if m := s.model(h, name); m != "" {
			argv = append(argv, "--model", m)
		}
		argv = append(append(argv, strings.Fields(cmd[2])...), instructions(name, src, s, guides, versions, skills)+work)
	}
	bin, err := exec.LookPath(argv[0])
	if err == nil {
		// The harness takes koryph's place, and its working directory with it.
		if err := os.Chdir(r.Top); err != nil {
			return report.Fail("cannot change to the repository's top: %v", err)
		}
		err = syscall.Exec(bin, argv, os.Environ())
	}
	return report.Fail("cannot start %s: %v", argv[0], err)
}
