// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"encoding/json"
	"io/fs"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/koryph/koryph/assets"
	"go.yaml.in/yaml/v3"
)

var (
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
			front, ok := frontMatter(string(text))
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

// guideFront is the covers: patterns and the description of the embedded guide page.
func guideFront(page string) (covers []string, description string) {
	text, _ := fs.ReadFile(assets.FS, page)
	front, _ := frontMatter(string(text))
	var g struct {
		Covers      []string
		Description string
	}
	_ = yaml.Unmarshal([]byte(front), &g)
	return g.Covers, g.Description
}

// guideElement is the element a start holds for the installed guide name, not replaced: the page less its front
// matter and licence lines, each relative link leading from the project's top.
func guideElement(name string) string {
	text, _ := fs.ReadFile(assets.FS, "docs/guides/"+name+".md")
	_, body, _ := strings.Cut(string(text), "\n---\n")
	body = regexp.MustCompile(`(?m)^<!-- SPDX-.*-->\n+`).ReplaceAllString(body, "")
	body = regexp.MustCompile(`\]\([^)#:][^):]*\)`).ReplaceAllStringFunc(body, func(link string) string {
		return "](" + path.Join(".koryph/docs/guides", link[2:len(link)-1]) + ")"
	})
	return "\n<page path=\".koryph/docs/guides/" + name + ".md\">\n" + strings.TrimSpace(body) + "\n</page>\n"
}

// guideLine is the planner's index line for the embedded guide page, marked off when off.
func guideLine(page string, off bool) string {
	covers, description := guideFront(page)
	name := strings.TrimSuffix(path.Base(page), ".md")
	if off {
		name += " (off)"
	}
	return "- " + name + ": `" + strings.Join(covers, "`, `") + "`. " + description + "\n"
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
	out = c.ok(t, append(append(slices.Clone(env), "koryph", "brief"), args...)...)
	instr, _, _ = strings.Cut(out, "\n<task>\n")
	return out, instr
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
			covers, _ := guideFront(page)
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
					if _, instr := brief(t, c, env, "planner"); !strings.Contains(instr, "\n"+guideLine(page, false)) {
						t.Errorf("the planner's index lacks %q:\n%s", guideLine(page, false), instr)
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
		setConfig("")
		guidePlan(c, "ten", "approved", []string{"*.go"}, "skills: [x]\n")
		added := func(text string) bool {
			return strings.Contains(text, `path=".koryph/docs/guides/go.md"`) || strings.Contains(text, skillLine("x"))
		}
		for _, args := range [][]string{
			{"planner", "ten"}, {"designer", "ten"}, {"supervisor", "ten"}, {"auditor", "ten"}, {"implementer"}, {"reviewer"},
		} {
			if out, _ := brief(t, c, env, args...); added(out) {
				t.Errorf("koryph brief %v holds what the plan adds:\n%s", args, out)
			}
		}
		c.ok(t, append(slices.Clone(env), "koryph", "role", "supervisor", "ten")...)
		var agents map[string]agent
		if _, got := started(c); len(got) < 2 || json.Unmarshal([]byte(got[1]), &agents) != nil {
			t.Fatalf("koryph role supervisor ten: %q", got)
		}
		for _, a := range []string{"koryph-implementer", "koryph-reviewer"} {
			if p := agents[a].Prompt; p == "" || added(p) {
				t.Errorf("the supervisor's %s prompt holds what the plan adds, or is empty:\n%s", a, p)
			}
		}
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
			want += guideLine(p, p == "docs/guides/go.md")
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
			"in `koryph.toml` as the main branch holds it; and use each skill its `skills:` names: invoke it by its " +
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
				"`koryph brief implementer <slug>` shows them. `skills:` names at most three skills of " +
				"`.agents/skills/`; `koryph role` and `koryph brief` refuse to start the implementer or the reviewer " +
				"of a plan that names more, or one not installed.",
		},
		"AC33 roles/auditor.md": {"Read each guide page's sources again, compare the toolchain versions the page states " +
			"with the languages' current releases, and report each guide that is behind; a release that adds " +
			"idioms is a plan that edits one guide."},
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
			covers, _ := guideFront("docs/guides/" + n + ".md")
			files = append(files, covers[0])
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
				if strings.Count(instr, skillLine(s)) != 1 {
					t.Errorf("koryph brief %s forty-one does not hold the line of skill %s once:\n%s", r, s, instr)
				}
			}
		}
	})
}
