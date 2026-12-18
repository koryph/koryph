// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/koryph/koryph/assets"
	"github.com/koryph/koryph/internal/plan"
	kroles "github.com/koryph/koryph/internal/roles"
	"go.yaml.in/yaml/v3"
)

// guideFrontMatter is what a guide page's front matter holds.
type guideFrontMatter struct {
	Covers      []string
	Description string
	Versions    []struct {
		Name, File string
		Fields     []string
	}
}

// guideFront is the front matter of the guide page in fsys.
func guideFront(fsys fs.FS, page string) guideFrontMatter {
	text, _ := fs.ReadFile(fsys, page)
	front, _ := plan.FrontMatter(string(text))
	var g guideFrontMatter
	_ = yaml.Unmarshal([]byte(front), &g)
	return g
}

// listedPage is a version page's embedded path and the "<source> <major>" entries its versions: lists.
type listedPage struct {
	path  string
	lists []string
}

// versionPages are the version pages of the guide name in fsys, ordered by the place of their first entry's source in
// the guide's versions:, then by its major.
func versionPages(fsys fs.FS, name string) []listedPage {
	var order []string
	for _, src := range guideFront(fsys, "docs/guides/"+name+".md").Versions {
		order = append(order, src.Name)
	}
	paths, _ := fs.Glob(fsys, "docs/guides/"+name+"/*.md")
	var pages []listedPage
	for _, p := range paths {
		text, _ := fs.ReadFile(fsys, p)
		front, _ := plan.FrontMatter(string(text))
		var v struct{ Versions []string }
		_ = yaml.Unmarshal([]byte(front), &v)
		pages = append(pages, listedPage{p, v.Versions})
	}
	key := func(p listedPage) (int, int) {
		source, major, _ := strings.Cut(p.lists[0], " ")
		n, _ := strconv.Atoi(major)
		return slices.Index(order, source), n
	}
	slices.SortFunc(pages, func(a, b listedPage) int {
		as, am := key(a)
		bs, bm := key(b)
		return cmp.Or(cmp.Compare(as, bs), cmp.Compare(am, bm))
	})
	return pages
}

// pageElement is the element a start holds for the page at its embedded path in fsys, not replaced: the page less its
// front matter and licence lines, each relative link leading from the project's top.
func pageElement(fsys fs.FS, page string) string {
	text, _ := fs.ReadFile(fsys, page)
	_, body, _ := strings.Cut(string(text), "\n---\n")
	body = regexp.MustCompile(`(?m)^<!-- SPDX-.*-->\n+`).ReplaceAllString(body, "")
	body = regexp.MustCompile(`\]\([^)#:][^):]*\)`).ReplaceAllStringFunc(body, func(link string) string {
		return "](" + path.Join(path.Dir(".koryph/"+page), link[2:len(link)-1]) + ")"
	})
	return "\n<page path=\".koryph/" + page + "\">\n" + strings.TrimSpace(body) + "\n</page>\n"
}

// guideElement is the element a start holds for the installed guide name, not replaced.
func guideElement(name string) string { return pageElement(assets.FS, "docs/guides/"+name+".md") }

// guideLine is the planner's index line for the guide page in fsys, marked off when off, with the majors its version
// pages list.
func guideLine(fsys fs.FS, page string, off bool) string {
	g := guideFront(fsys, page)
	name := strings.TrimSuffix(path.Base(page), ".md")
	if off {
		name += " (off)"
	}
	line := "- " + name + ": `" + strings.Join(g.Covers, "`, `") + "`. " + g.Description
	var listed []string
	for _, v := range versionPages(fsys, strings.TrimSuffix(path.Base(page), ".md")) {
		listed = append(listed, v.lists...)
	}
	if listed != nil {
		line += " Version pages: " + strings.Join(listed, ", ") + "."
	}
	return line + "\n"
}

// zzPages are the embedded paths and texts of the test guide zz and of each version page named "<source> <major>".
func zzPages(pages ...string) map[string]string {
	files := map[string]string{
		"docs/guides/zz.md": "---\ncovers: [\"*.zz\", \"*.zz?\"]\ndescription: A page added for the test.\nversions:\n" +
			"  - name: zz\n    file: zz.json\n    fields: [dependencies.zz, devDependencies.zz, peerDependencies.zz]\n" +
			"  - name: yy\n    file: zz.json\n    fields: [dependencies.yy]\n---\n\n# Zz\n",
	}
	for _, p := range pages {
		source, major, _ := strings.Cut(p, " ")
		files["docs/guides/zz/"+source+"-"+major+".md"] = "---\ndescription: What holds only for " + p +
			".\nversions: [" + p + "]\n---\n\n# " + p + "\n\n[the guide](../zz.md)\n"
	}
	return files
}

// zzFS is the embedded files with the test guide and its pages added.
func zzFS(pages ...string) fs.FS {
	fsys := fstest.MapFS{}
	_ = fs.WalkDir(assets.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := fs.ReadFile(assets.FS, p)
			fsys[p] = &fstest.MapFile{Data: b}
		}
		return err
	})
	for p, text := range zzPages(pages...) {
		fsys[p] = &fstest.MapFile{Data: []byte(text)}
	}
	return fsys
}

// guidedBins is the koryph built for each set of the test guide's pages.
var guidedBins = map[string]string{}

// guided is the absolute path of a koryph whose embedded files hold the test guide and pages, built once per set.
func guided(t *testing.T, pages ...string) string {
	t.Helper()
	set := strings.Join(pages, ", ")
	if bin, ok := guidedBins[set]; ok {
		return bin
	}
	dir := filepath.Join(filepath.Dir(keys), "guided", strconv.Itoa(len(guidedBins)))
	module, err := filepath.Abs("../../assets")
	if err != nil {
		t.Fatal(err)
	}
	replace := map[string]string{}
	for p, text := range zzPages(pages...) {
		file := filepath.Join(dir, "assets", filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		replace[filepath.Join(module, filepath.FromSlash(p))] = file
	}
	overlay, _ := json.Marshal(map[string]any{"Replace": replace})
	if err := os.WriteFile(filepath.Join(dir, "overlay.json"), overlay, 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "koryph")
	if err := buildKoryph(bin, filepath.Join(dir, "overlay.json")); err != nil {
		t.Fatal(err)
	}
	guidedBins[set] = bin
	return bin
}

// guidedRepo is roled's clone and environment, entered with bin so that .koryph/ holds bin's files.
func guidedRepo(t *testing.T, bin, tiers string) (*repo, []string) {
	c, env := roled(t, tiers)
	c.ok(t, append(slices.Clone(env), bin, "enter")...)
	return c, env
}

// declaring commits on main dir/zz.json holding each field, such as dependencies.zz, with its value.
func declaring(c *repo, dir string, fields map[string]string) {
	doc := map[string]map[string]string{}
	for field, value := range fields {
		table, key, _ := strings.Cut(field, ".")
		if doc[table] == nil {
			doc[table] = map[string]string{}
		}
		doc[table][key] = value
	}
	b, _ := json.Marshal(doc)
	c.onMain(path.Join(dir, "zz.json"), string(b)+"\n")
}

// guidePlan commits plans/<slug>.md on main with status, files: and the front matter's further lines more.
func guidePlan(c *repo, slug, status string, files []string, more string) {
	list := ""
	for _, f := range files {
		list += "\n  - " + strconv.Quote(f)
	}
	c.onMain("plans/"+slug+".md", "---\nspec: specs/x.md\nstatus: "+status+"\nfiles:"+list+"\n"+more+
		"---\n\n# Plan "+slug+"\n")
}

// brief is koryph brief's output for args in c, and its instructions: the output up to the task.
func brief(t *testing.T, c *repo, env []string, args ...string) (out, instr string) {
	return briefWith(t, c, env, "koryph", args...)
}

// briefWith is brief run by the koryph at bin.
func briefWith(t *testing.T, c *repo, env []string, bin string, args ...string) (out, instr string) {
	out = c.ok(t, append(append(slices.Clone(env), bin, "brief"), args...)...)
	instr, _, _ = strings.Cut(out, "\n<task>\n")
	return out, instr
}

// zzHolds checks that instr's guide pages are exactly the test guide and then each of pages, such as zz-1, each
// element once as fsys composes it.
func zzHolds(t *testing.T, what, instr string, fsys fs.FS, pages ...string) {
	t.Helper()
	want := []string{"docs/guides/zz.md"}
	for _, p := range pages {
		want = append(want, "docs/guides/zz/"+p+".md")
	}
	var got []string
	for _, e := range tagged(instr) {
		if p, ok := strings.CutPrefix(e, "page .koryph/"); ok && strings.HasPrefix(p, "docs/guides/") {
			got = append(got, p)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s holds the guide pages %q, not %q:\n%s", what, got, want, instr)
	}
	for _, p := range want {
		if strings.Count(instr, pageElement(fsys, p)) != 1 {
			t.Errorf("%s does not hold %s once:\n%s", what, p, instr)
		}
	}
}

// guidesLine is the guides line of koryph doctor run by bin in c, which must exit 0 with the OK verdict.
func guidesLine(t *testing.T, c *repo, env []string, bin string) string {
	t.Helper()
	out := c.ok(t, append(slices.Clone(env), bin, "doctor")...)
	if !strings.HasSuffix(out, "\ninstallation OK: a refusal is policy, not breakage\n") {
		t.Errorf("doctor:\n%s", out)
	}
	return regexp.MustCompile(`(?m)^[a-zA-Z]+ +guides: .*$`).FindString(out)
}

// collapsed is text with each run of white space one space.
func collapsed(text string) string { return strings.Join(strings.Fields(text), " ") }

// TestGuideLoading is specs/language-guides.md's loading: the plan's guides and skills in the implementer's and the
// reviewer's start, the planner's index, [guides] off, replacement and doctor's checks.
func TestGuideLoading(t *testing.T) {
	c, env := roled(t, "harnesses = [\"claude\"]\n")
	pages, _ := fs.Glob(assets.FS, "docs/guides/*.md")
	var names []string
	for _, p := range pages {
		names = append(names, strings.TrimSuffix(path.Base(p), ".md"))
	}
	slices.Sort(names)
	c.write(".agents/skills/x/SKILL.md", skill("x", "X.", "# X\n\nThe skill's own text.\n"))
	for _, n := range []string{"a", "b", "c", "d"} {
		c.write(".agents/skills/"+n+"/SKILL.md", skill(n, "A skill.", "# "+n+"\n"))
	}
	// setConfig commits text as koryph.toml on main unless main holds it already.
	config := "unset"
	setConfig := func(text string) {
		if text != config {
			c.onMain("koryph.toml", text)
			config = text
		}
	}
	doctorOut := func() string {
		out, _ := c.try(append(slices.Clone(env), "koryph", "doctor")...)
		return out
	}
	anyGuide := `path=".koryph/docs/guides/`

	t.Run("every guide", func(t *testing.T) {
		for _, page := range pages {
			name := strings.TrimSuffix(path.Base(page), ".md")
			covers := guideFront(assets.FS, page).Covers
			t.Run(page, func(t *testing.T) {
				setConfig("")
				guidePlan(c, "every-"+name, "approved", covers, "")
				t.Run("AC6", func(t *testing.T) {
					if _, instr := brief(t, c, env, "implementer", "every-"+name); strings.Count(
						instr,
						guideElement(name),
					) != 1 {
						t.Errorf("the implementer's start for a plan of %q does not hold %s once:\n%s", covers, page, instr)
					}
				})
				t.Run("AC7", func(t *testing.T) {
					if _, instr := brief(t, c, env, "planner"); !strings.Contains(instr, "\n"+guideLine(assets.FS, page, false)) {
						t.Errorf("the planner's index lacks %q:\n%s", guideLine(assets.FS, page, false), instr)
					}
				})
				t.Run("AC36", func(t *testing.T) {
					setConfig("[guides]\noff = [\"" + name + "\"]\n")
					if out := doctorOut(); strings.Contains(out, "\nFAIL  guides") ||
						!strings.Contains(out, "\nok    guides: off: "+name+"\n") {
						t.Errorf("doctor with [guides] off naming %s:\n%s", name, out)
					}
					setConfig("")
				})
			})
		}
	})

	t.Run("AC1 the shared rules hold F1's rule with the pages the plan loads, naming no guide", func(t *testing.T) {
		text, _ := fs.ReadFile(assets.FS, "AGENTS.md")
		rule := regexp.MustCompile(`(?s)\n- (Write each language the way its own maintainers do.*?)\n- `).
			FindStringSubmatch(string(text))
		if rule == nil || !strings.Contains(collapsed(rule[1]), "and the guide pages the plan loads, with the project's") {
			t.Fatal("the shared rules hold no rule of F1 with \"the guide pages the plan loads\"")
		}
		for _, n := range names {
			if regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(n) + `\b`).MatchString(rule[1]) {
				t.Errorf("the rule of F1 names the guide %s", n)
			}
		}
	})

	for _, h := range []string{"claude", "codex", "grok"} {
		hc, henv := roled(t, "harnesses = [\""+h+"\"]\n")
		hc.onMain("docs/dev/all.md", "# All\n")
		hc.onMain("koryph.toml", "[instructions]\nall = [\"docs/dev/all.md\"]\n")
		guidePlan(hc, "nine", "approved", []string{"cmd/*.go", "scripts/*.sh"}, "")
		hc.write(".agents/skills/x/SKILL.md", skill("x", "X.", "# X\n\nMARKER of the skill's own text.\n"))
		guidePlan(hc, "eleven", "approved", []string{"docs/*.txt"}, "skills: [x]\n")
		// handed is what koryph role gave the stand-in, which must be what koryph brief printed.
		handed := func(t *testing.T, role, slug, out string) string {
			hc.ok(t, append(slices.Clone(henv), "koryph", "role", role, slug)...)
			name, got := started(hc)
			text := harnessText(h, role, slug, got)
			if name != h || text != out {
				t.Errorf("koryph role %s %s started %q with text other than brief's:\n%s", role, slug, name, text)
			}
			return text
		}
		t.Run("AC9 "+h+" the bash and go guides once each after the pages for all, from brief and role", func(t *testing.T) {
			for _, r := range []string{"implementer", "reviewer"} {
				out, instr := brief(t, hc, henv, r, "nine")
				want := []string{"shared-rules .koryph/AGENTS.md", "page docs/dev/all.md",
					"page .koryph/docs/guides/bash.md", "page .koryph/docs/guides/go.md"}
				rest := pagesOf(r)[1:]
				for i, p := range rest {
					want = append(want, map[bool]string{true: "role", false: "page"}[i == len(rest)-1]+" .koryph/"+p)
				}
				if got := tagged(instr); !slices.Equal(got, want) || strings.Count(instr, guideElement("bash")) != 1 ||
					strings.Count(instr, guideElement("go")) != 1 || strings.Contains(instr, "\ncovers:") {
					t.Errorf("koryph brief %s nine holds %q, not %q, or not each guide whole once:\n%s", r, got, want, instr)
				}
				handed(t, r, "nine", out)
			}
		})
		t.Run("AC11 "+h+" one line for the skill and none of its text", func(t *testing.T) {
			line := "\nThe plan names the skill `x`: invoke it by its name or, where this session cannot invoke skills, " +
				"read `.agents/skills/x/SKILL.md`.\n"
			for _, r := range []string{"implementer", "reviewer"} {
				out, _ := brief(t, hc, henv, r, "eleven")
				for _, text := range []string{out, handed(t, r, "eleven", out)} {
					if strings.Count(text, line) != 1 || strings.Contains(text, "MARKER") {
						t.Errorf("%s's start with skills: [x] does not hold its line once, or holds its text:\n%s", r, text)
					}
				}
			}
		})
	}

	t.Run("AC10 what a plan adds reaches only the implementer's and the reviewer's start with it", func(t *testing.T) {
		bin := guided(t, "zz 1")
		gc, genv := guidedRepo(t, bin, "harnesses = [\"claude\"]\n")
		gc.write(".agents/skills/x/SKILL.md", skill("x", "X.", "# X\n"))
		declaring(gc, ".", map[string]string{"dependencies.zz": "^1.0.0"})
		guidePlan(gc, "ten", "approved", []string{"x.zz"}, "skills: [x]\n")
		added := func(text string) bool {
			return strings.Contains(text, `path=".koryph/docs/guides/zz.md"`) ||
				strings.Contains(text, `path=".koryph/docs/guides/zz/zz-1.md"`) || strings.Contains(text, kroles.SkillLine("x"))
		}
		for _, args := range [][]string{
			{"planner", "ten"}, {"designer", "ten"}, {"supervisor", "ten"}, {"auditor", "ten"}, {"implementer"}, {"reviewer"},
		} {
			if out, _ := briefWith(t, gc, genv, bin, args...); added(out) {
				t.Errorf("koryph brief %v holds what the plan adds:\n%s", args, out)
			}
		}
		gc.ok(t, append(slices.Clone(genv), bin, "role", "supervisor", "ten")...)
		var agents map[string]agent
		if _, got := started(gc); len(got) < 2 || json.Unmarshal([]byte(got[1]), &agents) != nil {
			t.Fatalf("koryph role supervisor ten: %q", got)
		}
		for _, a := range []string{"koryph-implementer", "koryph-reviewer"} {
			if p := agents[a].Prompt; p == "" || added(p) {
				t.Errorf("the supervisor's %s prompt holds what the plan adds, or is empty:\n%s", a, p)
			}
		}
		setConfig("")
		guidePlan(c, "ten-none", "approved", []string{"docs/*.txt"}, "")
		for _, r := range []string{"implementer", "reviewer"} {
			without, _ := brief(t, c, env, r)
			if _, instr := brief(t, c, env, r, "ten-none"); instr != without {
				t.Errorf("koryph brief %s ten-none's instructions are not those without a plan:\n%s", r, instr)
			}
		}
	})

	twelve := map[string]string{"twelve-nope": "skills: [nope]\n", "twelve-four": "skills: [a, b, c, d]\n"}
	wrong := map[string]string{
		"twelve-nope": "plans/twelve-nope.md names the skill nope, which is not installed (no folder .agents/skills/nope/)",
		"twelve-four": "plans/twelve-four.md names 4 skills under skills:, over the three a plan may name",
	}
	for slug, more := range twelve {
		guidePlan(c, slug, "approved", []string{"docs/*.txt"}, more)
	}
	t.Run("AC12 a skill not installed, or four, is refused and starts nothing", func(t *testing.T) {
		setConfig("")
		for slug := range twelve {
			for _, command := range []string{"brief", "role"} {
				for _, r := range []string{"implementer", "reviewer"} {
					out, err := c.try(append(slices.Clone(env), "koryph", command, r, slug)...)
					want := "koryph " + command + ": refused to start " + r + ": " + wrong[slug] +
						". Next: correct skills: in plans/" + slug + ".md on main, or install the skill through a plan (owner)\n"
					if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 3 || !refusal.MatchString(out) ||
						out != want {
						t.Errorf("koryph %s %s %s (%v), not %q:\n%s", command, r, slug, err, want, out)
					}
					if h, _ := started(c); h != "" {
						t.Errorf("koryph %s %s %s started %s", command, r, slug, h)
					}
				}
			}
		}
	})

	t.Run("AC13 doctor fails for those plans unless done", func(t *testing.T) {
		setConfig("")
		c.broken(t, `plan-skills: `+regexp.QuoteMeta(wrong["twelve-four"]+"; "+wrong["twelve-nope"])+
			`\. Next: correct skills: in the plan on main, or install the skill through a plan \(owner\)$`, env...)
		for slug, more := range twelve {
			guidePlan(c, slug, "done", []string{"docs/*.txt"}, more)
		}
		if out := doctorOut(); strings.Contains(out, "\nFAIL  plan-skills") {
			t.Errorf("doctor fails a done plan's skills:\n%s", out)
		}
		// A plan whose front matter never closes cannot be read, so its skills cannot be checked.
		c.onMain("plans/thirteen-open.md", "---\nstatus: draft\nskills: [nope]\n\n# Plan thirteen-open\n")
		c.broken(t, `plan-skills: plans/thirteen-open\.md on main opens its front matter and never closes it\. `, env...)
		guidePlan(c, "thirteen-open", "done", []string{"docs/*.txt"}, "")
	})

	t.Run("AC14 the planner's index holds a line for each guide, off marked, and no guide's page", func(t *testing.T) {
		setConfig("[guides]\noff = [\"go\"]\n")
		want := "\n<guides>\nThe guide pages, each at .koryph/docs/guides/<name>.md. A plan's files: load each guide " +
			"that is not off and one of whose patterns matches an entry read as a path, or a file tracked on the main " +
			"branch that an entry matches.\n\n"
		for _, p := range pages {
			want += guideLine(assets.FS, p, p == "docs/guides/go.md")
		}
		want += "</guides>\n"
		_, instr := brief(t, c, env, "planner")
		if !strings.Contains(instr, want) || strings.Contains(instr, anyGuide) {
			t.Errorf("koryph brief planner lacks the index %q, or holds a guide:\n%s", want, instr)
		}
		for _, n := range names {
			text, _ := fs.ReadFile(assets.FS, "docs/guides/"+n+".md")
			if h := regexp.MustCompile(`(?m)^# .*$`).FindString(string(text)); strings.Contains(instr, "\n"+h+"\n") {
				t.Errorf("koryph brief planner holds the heading %q of the %s guide", h, n)
			}
		}
		setConfig("")
		bin := guided(t, "zz 1", "zz 2")
		gc, genv := guidedRepo(t, bin, "harnesses = [\"claude\"]\n")
		line := guideLine(zzFS("zz 1", "zz 2"), "docs/guides/zz.md", false)
		_, instr = briefWith(t, gc, genv, bin, "planner")
		if !strings.HasSuffix(line, " Version pages: zz 1, zz 2.\n") || !strings.Contains(instr, "\n"+line) ||
			strings.Contains(instr, `path=".koryph/docs/guides/zz/`) || strings.Contains(instr, "\n# zz 1\n") ||
			strings.Contains(instr, "\n# zz 2\n") {
			t.Errorf("koryph brief planner lacks the line %q, or holds a version page:\n%s", line, instr)
		}
	})

	c.onMain("docs/dev/go.md", "# Our Go\n")
	c.onMain("docs/dev/impl.md", "# Our implementer\n\nRead first:\n\n- [testing](../../.koryph/docs/testing.md)\n"+
		"- [go](../../.koryph/docs/guides/go.md)\n\n"+
		"Implement.\n")
	replaceGo := "[instructions.replace]\n\"docs/guides/go.md\" = \"docs/dev/go.md\"\n"
	replaceImpl := "[instructions.replace]\n\"roles/implementer.md\" = \"docs/dev/impl.md\"\n"
	ourGo := "\n<page path=\".koryph/docs/guides/go.md\" replaced-by=\"docs/dev/go.md\">\n# Our Go\n</page>\n"
	guidePlan(c, "go", "approved", []string{"*.go"}, "")

	t.Run("AC15 a replaced guide gives the project's page in its place", func(t *testing.T) {
		setConfig(replaceGo)
		if _, instr := brief(t, c, env, "implementer", "go"); !strings.Contains(instr, ourGo) ||
			strings.Contains(instr, "\n# Go\n") {
			t.Errorf("koryph brief implementer go:\n%s", instr)
		}
	})

	t.Run("AC16 doctor lists the guide's replacement", func(t *testing.T) {
		setConfig(replaceGo)
		if out := doctorOut(); !strings.Contains(out,
			"\nok    instructions: .koryph/docs/guides/go.md is replaced by docs/dev/go.md\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})

	t.Run("AC17 a guide the role's project page reads first stays where that list puts it, once", func(t *testing.T) {
		setConfig(replaceImpl)
		want := []string{"shared-rules .koryph/AGENTS.md", "page .koryph/docs/testing.md", "page .koryph/docs/guides/go.md",
			"role .koryph/roles/implementer.md replaced-by=\"docs/dev/impl.md\""}
		for _, args := range [][]string{{"implementer"}, {"implementer", "go"}} {
			if _, instr := brief(t, c, env, args...); !slices.Equal(tagged(instr), want) ||
				strings.Count(instr, guideElement("go")) != 1 {
				t.Errorf("koryph brief %v holds %q, not %q:\n%s", args, tagged(instr), want, instr)
			}
		}
	})

	// sentence is F15's sentence in the implementer's and the reviewer's page.
	sentence := func(act string) string {
		return "When you were started without a plan, your start holds no guide and no skill's line that a plan " +
			"added. Before " + act + ", read in `.koryph/docs/guides/` the page of each guide, the file named for " +
			"the guide with `.md`, one of whose `covers:` patterns matches one of the plan's `files:` entries read " +
			"as a path, or a file tracked on the main branch that an entry matches, less those `[guides] off` names " +
			"in `koryph.toml` as the main branch holds it; for a guide with version pages, also read each page in the " +
			"guide's folder in `.koryph/docs/guides/` that applies. For each `files:` entry, start from the directory " +
			"of the entry itself when it has no wildcard and the guide covers it; from the directory of each file " +
			"tracked on the main branch that it matches and the guide covers; or, when it matches no tracked file at " +
			"all and the guide covers it read as a path, from the directory its path segments before the first " +
			"segment holding a wildcard make, the top of the checkout when there are none. From each start, go up the " +
			"tree, for each source the guide's `versions:` names, to the first file of that source's name, tracked on " +
			"the main branch, that holds one of its fields or does not parse, and stop there. If that file does not " +
			"parse, or a field it holds is anything but versions of one major each, such as `5.1.0`, `5.x`, `^5.1.0` " +
			"or `~5.1`, separated by `||`, no page of that source applies. Otherwise each version declares its major, " +
			"and for each, the page whose `versions:` lists it, or else the one for " +
			"the nearest older major, applies; and use each skill its `skills:` names: invoke it by its " +
			"name or, where you cannot, read `.agents/skills/<name>/SKILL.md`. A guide your start holds for another " +
			"reason, as one a project's page reads first, changes none of this."
	}
	// Each key is the subtest's criterion, then the page it reads.
	for name, want := range map[string][]string{
		"AC19 docs/plans.md": {
			"skills: [] # at most three of the project's installed skills the work needs",
			"A plan's `files:` load its guides: each guide under `.koryph/docs/guides/` that `[guides] off` in " +
				"`koryph.toml` does not name and one of whose `covers:` patterns matches an entry read as a path, " +
				"such as `web/*.svelte` for `*.svelte`, or a file tracked on `main` that an entry matches; " +
				"`koryph brief implementer <slug>` shows them. Each brings after it the version pages that apply to " +
				"the majors declared nearest the plan's files: the nearest file up the tree, as `main` holds it, that " +
				"holds a field the guide's `versions:` names. `skills:` names at most three skills of " +
				"`.agents/skills/`; `koryph role` and `koryph brief` refuse to start the implementer or the reviewer " +
				"of a plan that names more, or one not installed.",
		},
		"AC33 roles/auditor.md": {"Read each guide page's sources again, compare the toolchain versions the page states " +
			"with the languages' current releases, and report each guide that is behind and each new major of a " +
			"language or of a package a guide covers whose idioms differ from the previous one's; a release that adds " +
			"idioms is a plan that edits one guide, and such a new major is a plan that adds its version page and " +
			"removes the page for the major before the previous."},
		"AC35 roles/planner.md": {"Write `files:` so that each path the work changes or creates matches the guide that " +
			"covers it, as the index of guides in your start shows: `web/*.svelte`, not `web/*`, for a file not yet " +
			"tracked. Name under `skills:` the project's installed skills the work needs, three at most. For a " +
			"language or SDK that no guide, project page or `[[tool]]` entry covers, say so and plan the page or the " +
			"tool as its own plan; a guide marked off is the project's choice, not a gap."},
		"AC37 roles/implementer.md": {sentence("writing code")},
		"AC37 roles/reviewer.md":    {sentence("reviewing it")},
	} {
		page := strings.Fields(name)[1]
		t.Run(name+" holds the plan's text", func(t *testing.T) {
			text, _ := fs.ReadFile(assets.FS, page)
			for _, w := range want {
				if !strings.Contains(collapsed(string(text)), w) {
					t.Errorf("%s does not say %q", page, w)
				}
			}
		})
	}

	t.Run(
		"AC38 a guide off loads for no plan, replaced or not, but a page that reads it first keeps it",
		func(t *testing.T) {
			setConfig("[guides]\noff = [\"go\"]\n" + replaceGo)
			for _, r := range []string{"implementer", "reviewer"} {
				if _, instr := brief(t, c, env, r, "go"); strings.Contains(instr, `path=".koryph/docs/guides/go.md"`) ||
					strings.Contains(instr, "\n# Our Go\n") {
					t.Errorf("koryph brief %s go with go off:\n%s", r, instr)
				}
			}
			if _, instr := brief(t, c, env, "planner"); !strings.Contains(instr, "\n- go (off): ") {
				t.Errorf("the planner's index does not mark go off:\n%s", instr)
			}
			setConfig(replaceGo)
			if _, instr := brief(t, c, env, "implementer", "go"); !strings.Contains(instr, ourGo) {
				t.Errorf("koryph brief implementer go with go on and replaced:\n%s", instr)
			}
			setConfig("[guides]\noff = [\"go\"]\n" + replaceImpl)
			if _, instr := brief(t, c, env, "implementer", "go"); strings.Count(instr, guideElement("go")) != 1 {
				t.Errorf("koryph brief implementer go with go off, read first by the role's page:\n%s", instr)
			}
		},
	)

	t.Run("AC39 doctor fails for a name in [guides] off that is no installed guide", func(t *testing.T) {
		setConfig("[guides]\noff = [\"nope\"]\n")
		c.broken(t, regexp.QuoteMeta("guides: [guides] off in koryph.toml on main names nope, which is no installed "+
			"guide; the guides are "+strings.Join(names, ", ")+". Next: ask the owner to correct koryph.toml on main "+
			"(owner)"), env...)
		setConfig("[guides]\noff = [\"go\"]\n")
		if out := doctorOut(); strings.Contains(out, "\nFAIL  guides") {
			t.Errorf("doctor with off = [\"go\"]:\n%s", out)
		}
	})

	t.Run("AC40 an entry read as a path, or a tracked file it matches, loads a guide", func(t *testing.T) {
		setConfig("")
		guidePlan(c, "forty-sh", "approved", []string{"scripts/*.sh"}, "")
		guidePlan(c, "forty", "approved", []string{"scripts/*"}, "")
		if _, instr := brief(t, c, env, "implementer", "forty-sh"); strings.Count(instr, guideElement("bash")) != 1 {
			t.Errorf("scripts/*.sh with nothing tracked under scripts/:\n%s", instr)
		}
		c.onMain("scripts/a.txt", "text\n")
		// Off main, so the match reads main's tree and not the checkout's: here the branch alone holds scripts/a.sh.
		c.git("switch", "-q", "-c", "forty-off")
		c.onMain("scripts/a.sh", "#!/bin/sh\n")
		if _, instr := brief(t, c, env, "implementer", "forty"); strings.Contains(instr, anyGuide) {
			t.Errorf("scripts/* with only scripts/a.txt tracked on main:\n%s", instr)
		}
		c.git("switch", "-q", "main")
		c.onMain("scripts/a.sh", "#!/bin/sh\n")
		c.git("switch", "-q", "--detach", "HEAD~1")
		if _, instr := brief(t, c, env, "implementer", "forty"); strings.Count(instr, guideElement("bash")) != 1 {
			t.Errorf("scripts/* with scripts/a.sh tracked on main and not in the checkout:\n%s", instr)
		}
		c.git("switch", "-q", "main")
	})

	t.Run("AC41 four guides by name and three skills' lines", func(t *testing.T) {
		if len(names) < 4 {
			t.Fatalf("koryph ships %d guides, fewer than four", len(names))
		}
		setConfig("")
		var files, want []string
		for _, n := range names[:4] {
			// One pattern each: all of svelte's would also load typescript, whose *.ts matches *.svelte.ts.
			files = append(files, guideFront(assets.FS, "docs/guides/"+n+".md").Covers[0])
			want = append(want, "page .koryph/docs/guides/"+n+".md")
		}
		guidePlan(c, "forty-one", "approved", files, "skills: [a, b, c]\n")
		for _, r := range []string{"implementer", "reviewer"} {
			_, instr := brief(t, c, env, r, "forty-one")
			got := slices.DeleteFunc(tagged(instr), func(e string) bool { return !strings.Contains(e, " .koryph/docs/guides/") })
			if !slices.Equal(got, want) {
				t.Errorf("koryph brief %s forty-one holds the guides %q, not %q", r, got, want)
			}
			for _, n := range names[:4] {
				if strings.Count(instr, guideElement(n)) != 1 {
					t.Errorf("koryph brief %s forty-one does not hold the %s guide whole once", r, n)
				}
			}
			for _, s := range []string{"a", "b", "c"} {
				if strings.Count(instr, kroles.SkillLine(s)) != 1 {
					t.Errorf("koryph brief %s forty-one does not hold the line of skill %s once:\n%s", r, s, instr)
				}
			}
		}
	})

	declares := func(n string) map[string]string { return map[string]string{"dependencies.zz": "^" + n + ".0.0"} }
	gap := func(file, majors, page string) string {
		applies := "; no page applies"
		if page != "" {
			applies = "; .koryph/docs/guides/zz/" + page + ".md applies in its place"
		}
		return file + " declares zz " + majors + ", which no page of the zz guide lists" + applies
	}
	const none = "ok    guides: none off"
	warns := func(w ...string) string { return "warn  guides: none off; " + strings.Join(w, "; ") }

	t.Run("AC43 the guide, then its version page, reach each harness", func(t *testing.T) {
		bin := guided(t, "zz 1")
		for _, h := range []string{"claude", "codex", "grok"} {
			gc, genv := guidedRepo(t, bin, "harnesses = [\""+h+"\"]\n")
			declaring(gc, ".", declares("1"))
			guidePlan(gc, "forty-three", "approved", []string{"x.zz"}, "")
			for _, r := range []string{"implementer", "reviewer"} {
				out, instr := briefWith(t, gc, genv, bin, r, "forty-three")
				zzHolds(t, h+" "+r, instr, zzFS("zz 1"), "zz-1")
				if strings.Contains(instr, "\ndescription:") || strings.Contains(instr, "\nversions:") {
					t.Errorf("%s's start holds front matter:\n%s", r, instr)
				}
				gc.ok(t, append(slices.Clone(genv), bin, "role", r, "forty-three")...)
				if name, got := started(gc); name != h || harnessText(h, r, "forty-three", got) != out {
					t.Errorf("koryph role %s forty-three started %q with text other than brief's", r, name)
				}
			}
		}
	})

	t.Run("AC44 each path's nearest declaring file chooses its pages", func(t *testing.T) {
		bin := guided(t, "zz 1", "zz 2")
		gc, genv := guidedRepo(t, bin, "harnesses = [\"claude\"]\n")
		declaring(gc, ".", declares("1"))
		for _, dir := range []string{"b", "p/w", "q", "r"} {
			declaring(gc, dir, declares("2"))
		}
		gc.onMain("b/c/zz.json", "{\"name\": \"c\"}\n")
		for _, f := range []string{"a/x.zz", "b/c/y.zz", "c/z.zz", "p/w/s/x.zz", "p/v/s/y.ts", "r/a.zz.txt"} {
			gc.onMain(f, "text\n")
		}
		for i, tc := range []struct {
			files, pages []string
		}{
			{[]string{"a/*.zz"}, []string{"zz-1"}},
			{[]string{"b/*"}, []string{"zz-2"}},
			{[]string{"c/*.zz"}, []string{"zz-1"}},
			{[]string{"a/*.zz", "b/*"}, []string{"zz-1", "zz-2"}},
			{[]string{"p/*/s/*.zz"}, []string{"zz-2"}},
			{[]string{"q/*.zz"}, []string{"zz-2"}},
			{[]string{"n/new/*.zz"}, []string{"zz-1"}},
			// The entry read as a path matches *.zz?, but the tracked file it matches is not the guide's.
			{[]string{"r/*.zz*"}, nil},
		} {
			slug := "forty-four-" + strconv.Itoa(i)
			guidePlan(gc, slug, "approved", tc.files, "")
			_, instr := briefWith(t, gc, genv, bin, "implementer", slug)
			zzHolds(t, fmt.Sprintf("a plan of %q", tc.files), instr, zzFS("zz 1", "zz 2"), tc.pages...)
		}
	})

	t.Run("AC45 a major no page lists takes the nearest older page or none, and doctor warns", func(t *testing.T) {
		bin := guided(t, "zz 1", "zz 2")
		gc, genv := guidedRepo(t, bin, "harnesses = [\"claude\"]\n")
		fsys := zzFS("zz 1", "zz 2")
		guidePlan(gc, "forty-five", "approved", []string{"x.zz"}, "")
		for _, tc := range []struct {
			major string
			pages []string
			page  string
		}{{"3", []string{"zz-2"}, "zz-2"}, {"0", nil, ""}} {
			declaring(gc, ".", declares(tc.major))
			_, instr := briefWith(t, gc, genv, bin, "implementer", "forty-five")
			zzHolds(t, "declaring "+tc.major, instr, fsys, tc.pages...)
			if got, want := guidesLine(t, gc, genv, bin), warns(gap("zz.json", "major "+tc.major, tc.page)); got != want {
				t.Errorf("doctor with zz.json declaring %s: %q, not %q", tc.major, got, want)
			}
		}
		declaring(gc, ".", declares("1"))
		declaring(gc, "o", declares("3"))
		gc.onMain("o/y.zz", "text\n")
		out, instr := briefWith(t, gc, genv, bin, "implementer", "forty-five")
		zzHolds(t, "with o/zz.json declaring 3", instr, fsys, "zz-1")
		role := gc.ok(t, append(slices.Clone(genv), bin, "role", "implementer", "forty-five")...)
		_, got := started(gc)
		for _, text := range append([]string{out, role}, got...) {
			if strings.Contains(text, "o/zz.json") || strings.Contains(text, "major 3") {
				t.Errorf("the start names o/zz.json's gap:\n%s", text)
			}
		}
		if got, want := guidesLine(t, gc, genv, bin), warns(gap("o/zz.json", "major 3", "zz-2")); got != want {
			t.Errorf("doctor with o/zz.json declaring 3: %q, not %q", got, want)
		}
		declaring(gc, "o", declares("2"))
		if got := guidesLine(t, gc, genv, bin); got != none {
			t.Errorf("doctor with every major listed: %q, not %q", got, none)
		}
	})

	t.Run("AC46 no declaring file, or no version pages: the guide alone, and no warning", func(t *testing.T) {
		bin := guided(t, "zz 1", "zz 2")
		gc, genv := guidedRepo(t, bin, "harnesses = [\"claude\"]\n")
		guidePlan(gc, "forty-six", "approved", []string{"n/x.zz"}, "")
		_, instr := briefWith(t, gc, genv, bin, "implementer", "forty-six")
		zzHolds(t, "no zz.json", instr, zzFS("zz 1", "zz 2"))
		if got := guidesLine(t, gc, genv, bin); got != none {
			t.Errorf("doctor with no zz.json: %q, not %q", got, none)
		}
		sc, senv := roled(t, "harnesses = [\"claude\"]\n")
		sc.onMain("go.mod", "module example.com/x\n\ngo 1.27\n")
		guidePlan(sc, "forty-six", "approved", []string{"*.go"}, "")
		_, instr = brief(t, sc, senv, "implementer", "forty-six")
		if got := slices.DeleteFunc(tagged(instr), func(e string) bool {
			return !strings.Contains(e, " .koryph/docs/guides/")
		}); !slices.Equal(got, []string{"page .koryph/docs/guides/go.md"}) {
			t.Errorf("a plan of *.go holds the guide pages %q, not the go guide alone", got)
		}
		if got := guidesLine(t, sc, senv, "koryph"); got != none {
			t.Errorf("doctor with a tracked go.mod: %q, not %q", got, none)
		}
	})

	t.Run("AC47 off, replacement and a role's page reading the guide first", func(t *testing.T) {
		bin := guided(t, "zz 2")
		gc, genv := guidedRepo(t, bin, "harnesses = [\"claude\"]\n")
		fsys := zzFS("zz 2")
		declaring(gc, ".", declares("3"))
		guidePlan(gc, "forty-seven", "approved", []string{"x.zz"}, "")
		gc.onMain("docs/dev/zz2.md", "# Our zz 2\n")
		gc.onMain("docs/dev/impl.md", "# Our implementer\n\nRead first:\n\n- [zz](../../.koryph/docs/guides/zz.md)\n\n"+
			"Implement.\n")
		replace2 := "[instructions.replace]\n\"docs/guides/zz/zz-2.md\" = \"docs/dev/zz2.md\"\n"
		replaceImpl := "[instructions.replace]\n\"roles/implementer.md\" = \"docs/dev/impl.md\"\n"
		off := "[guides]\noff = [\"zz\"]\n"
		start := func(config string) string {
			gc.onMain("koryph.toml", config)
			_, instr := briefWith(t, gc, genv, bin, "implementer", "forty-seven")
			return instr
		}
		zzHolds(t, "with the guide on", start(""), fsys, "zz-2")
		if got, want := guidesLine(t, gc, genv, bin), warns(gap("zz.json", "major 3", "zz-2")); got != want {
			t.Errorf("doctor with the guide on: %q, not %q", got, want)
		}
		if instr := start(off); strings.Contains(instr, `path=".koryph/docs/guides/zz`) {
			t.Errorf("the start with zz off holds the guide or a page of it:\n%s", instr)
		}
		if got := guidesLine(t, gc, genv, bin); got != "ok    guides: off: zz" {
			t.Errorf("doctor with zz off: %q", got)
		}
		if got := tagged(start(replace2)); len(got) < 3 || !slices.Equal(got[1:3], []string{"page .koryph/docs/guides/zz.md",
			"page .koryph/docs/guides/zz/zz-2.md replaced-by=\"docs/dev/zz2.md\""}) {
			t.Errorf("with page 2 replaced the start holds %q", got)
		}
		if instr := start(off + replace2); strings.Contains(instr, `path=".koryph/docs/guides/zz`) ||
			strings.Contains(instr, "# Our zz 2") {
			t.Errorf("with page 2 replaced and zz off, the start holds the guide, page 2 or its replacement:\n%s", instr)
		}
		role := "role .koryph/roles/implementer.md replaced-by=\"docs/dev/impl.md\""
		for _, tc := range []struct {
			config string
			want   []string
		}{
			{replaceImpl, []string{"shared-rules .koryph/AGENTS.md", "page .koryph/docs/guides/zz.md",
				"page .koryph/docs/guides/zz/zz-2.md", role}},
			{off + replaceImpl, []string{"shared-rules .koryph/AGENTS.md", "page .koryph/docs/guides/zz.md", role}},
		} {
			instr := start(tc.config)
			if got := tagged(instr); !slices.Equal(got, tc.want) {
				t.Errorf("with koryph.toml %q the start holds %q, not %q", tc.config, got, tc.want)
			}
			for _, p := range tc.want[1 : len(tc.want)-1] {
				if page := strings.TrimPrefix(p, "page .koryph/"); strings.Count(instr, pageElement(fsys, page)) != 1 {
					t.Errorf("with koryph.toml %q the start does not hold %s once", tc.config, page)
				}
			}
		}
		// A page read first that is also a version page the plan selects follows its guide.
		gc.onMain("docs/dev/impl2.md", "# Our implementer\n\nRead first:\n\n- [zz 2](../../.koryph/docs/guides/zz/zz-2.md)\n"+
			"- [zz](../../.koryph/docs/guides/zz.md)\n\nImplement.\n")
		want := []string{"shared-rules .koryph/AGENTS.md", "page .koryph/docs/guides/zz.md",
			"page .koryph/docs/guides/zz/zz-2.md", "role .koryph/roles/implementer.md replaced-by=\"docs/dev/impl2.md\""}
		if got := tagged(start("[instructions.replace]\n\"roles/implementer.md\" = \"docs/dev/impl2.md\"\n")); !slices.Equal(
			got, want) {
			t.Errorf("with page 2 read before the guide the start holds %q, not %q", got, want)
		}
	})

	t.Run("AC49 the fields of the nearest declaring file, read as ranges", func(t *testing.T) {
		bin := guided(t, "zz 4", "zz 5")
		gc, genv := guidedRepo(t, bin, "harnesses = [\"claude\"]\n")
		fsys := zzFS("zz 4", "zz 5")
		declaring(gc, ".", declares("4"))
		gc.onMain("app/x.zz", "text\n")
		guidePlan(gc, "forty-nine", "approved", []string{"app/x.zz"}, "")
		unreadable := func(field, text string) string {
			return "app/zz.json gives " + field + " as \"" + text + "\", which the zz guide cannot read as versions " +
				"of one major each; no page of zz applies"
		}
		for _, tc := range []struct {
			fields map[string]string
			pages  []string
			doctor string
		}{
			{map[string]string{"devDependencies.zz": "^5.1.0"}, []string{"zz-5"}, none},
			{map[string]string{"peerDependencies.zz": "^4 || ^5"}, []string{"zz-4", "zz-5"}, none},
			{map[string]string{"dependencies.zz": "^5.0.0", "overrides.zz": "^4.0.0"}, []string{"zz-5"}, none},
			{map[string]string{"overrides.zz": "^5.0.0"}, []string{"zz-4"}, none},
			{map[string]string{"dependencies.zz": ">=4"}, nil, warns(unreadable("dependencies.zz", ">=4"))},
			{
				map[string]string{"dependencies.zz": "^6 || ^7"}, []string{"zz-5"},
				warns(gap("app/zz.json", "majors 6 to 7", "zz-5")),
			},
			{map[string]string{"dependencies.zz": "workspace:*"}, nil, warns(unreadable("dependencies.zz", "workspace:*"))},
			{
				map[string]string{"dependencies.zz": "^5.0.0", "peerDependencies.zz": "workspace:*"}, nil,
				warns(unreadable("peerDependencies.zz", "workspace:*")),
			},
			{
				map[string]string{"dependencies.zz": "latest", "devDependencies.zz": "next"}, nil,
				warns(unreadable("dependencies.zz", "latest"), unreadable("devDependencies.zz", "next")),
			},
		} {
			declaring(gc, "app", tc.fields)
			_, instr := briefWith(t, gc, genv, bin, "implementer", "forty-nine")
			zzHolds(t, fmt.Sprintf("app/zz.json holding %q", tc.fields), instr, fsys, tc.pages...)
			if got := guidesLine(t, gc, genv, bin); got != tc.doctor {
				t.Errorf("doctor with app/zz.json holding %q: %q, not %q", tc.fields, got, tc.doctor)
			}
		}
		gc.onMain("app/zz.json", "{\"dependencies\":\n")
		_, instr := briefWith(t, gc, genv, bin, "implementer", "forty-nine")
		zzHolds(t, "app/zz.json not parsing", instr, fsys)
		want := warns("app/zz.json does not parse as JSON, so the zz guide reads no version from it")
		if got := guidesLine(t, gc, genv, bin); got != want {
			t.Errorf("doctor with app/zz.json not parsing: %q, not %q", got, want)
		}
		// A field present as null is present and unreadable: the search stops at app/zz.json.
		gc.onMain("app/zz.json", "{\"dependencies\": {\"zz\": null}}\n")
		_, instr = briefWith(t, gc, genv, bin, "implementer", "forty-nine")
		zzHolds(t, "app/zz.json holding null", instr, fsys)
		if got, want := guidesLine(t, gc, genv, bin), warns(unreadable("dependencies.zz", "null")); got != want {
			t.Errorf("doctor with dependencies.zz null: %q, not %q", got, want)
		}
	})

	t.Run("AC13 order: a guide's version pages by source, then by major", func(t *testing.T) {
		bin := guided(t, "zz 3", "yy 2")
		gc, genv := guidedRepo(t, bin, "harnesses = [\"claude\"]\n")
		declaring(gc, ".", map[string]string{"dependencies.zz": "^3.0.0", "dependencies.yy": "^2.0.0"})
		guidePlan(gc, "order", "approved", []string{"x.zz"}, "")
		_, instr := briefWith(t, gc, genv, bin, "implementer", "order")
		zzHolds(t, "zz 3 and yy 2", instr, zzFS("zz 3", "yy 2"), "zz-3", "yy-2")
		if got := guidesLine(t, gc, genv, bin); got != none {
			t.Errorf("doctor: %q, not %q", got, none)
		}
	})
}
