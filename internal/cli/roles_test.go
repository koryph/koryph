// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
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
	"testing"

	"github.com/koryph/koryph/assets"
	"go.yaml.in/yaml/v3"
)

var roleNames = []string{
	"auditor",
	"designer",
	"implementer",
	"onboarder",
	"planner",
	"reviewer",
	"steward",
	"supervisor",
}

// reads is the docs each role's page lists under "Read first:" after the shared rules.
var reads = map[string][]string{
	"designer": {"specs.md"}, "planner": {"plans.md"}, "implementer": {"review.md", "testing.md"},
	"reviewer": {"review.md", "testing.md"}, "auditor": {"review.md"}, "supervisor": {"workflow.md", "review.md"},
	"onboarder": {"specs.md"}, "steward": nil,
}

// firstTurns is the first turn of each role that talks with the owner, when it is started without a plan; Claude Code
// gets the onboarder's and the steward's alone.
var firstTurns = map[string]string{
	"onboarder": "Begin with step 1 of your page.",
	"steward":   "Begin with step 1 of your page.",
	"designer": "You have no request yet. Read nothing and change nothing. Say that you are ready and end your turn; " +
		"the next message is the request.",
	"planner": "You have no request yet. Read nothing and change nothing. Say that you are ready and end your turn; " +
		"the next message is the request.",
}

func readOnly(role string) bool { return role == "reviewer" || role == "auditor" }

// roled is a doctored clone with the baseline as its Claude settings, and the environment that puts the user's
// home, configuration and Codex home beside it and a stand-in for each harness first on PATH; tiers, if any, is
// the user's tiers.toml.
func roled(t *testing.T, tiers string) (*repo, []string) {
	c := doctored(t)
	c.onMain(".claude/settings.json", c.read(".koryph/harness/claude/settings.json"))
	if tiers != "" {
		c.tiers(tiers)
	}
	stub := filepath.Join(c.dir, "../stub")
	for _, h := range []string{"claude", "codex", "grok"} {
		c.write("../stub/"+h, "#!/bin/sh\nprintf '%s\\0' \"$@\" >\"$0.args\"\n")
		if err := os.Chmod(filepath.Join(stub, h), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return c, []string{"HOME=" + filepath.Join(c.dir, "../home"), "XDG_CONFIG_HOME=" + filepath.Join(c.dir, "../config"),
		"CODEX_HOME=" + filepath.Join(c.dir, "../codex"), "PATH=" + stub + string(os.PathListSeparator) + os.Getenv("PATH")}
}

// started is the stand-in that was started and the arguments it got, which it forgets.
func started(c *repo) (string, []string) {
	for _, h := range []string{"claude", "codex", "grok"} {
		file := filepath.Join(c.dir, "../stub", h+".args")
		if b, err := os.ReadFile(file); err == nil {
			_ = os.Remove(file)
			return h, strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00")
		}
	}
	return "", nil
}

func description(text string) string {
	var f struct{ Description string }
	front, _, _ := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
	_ = yaml.Unmarshal([]byte(front), &f)
	return f.Description
}

// pagesOf is the installed pages role's instructions hold, in order.
func pagesOf(role string) []string {
	pages := []string{"AGENTS.md"}
	for _, d := range reads[role] {
		pages = append(pages, "docs/"+d)
	}
	return append(pages, "roles/"+role+".md")
}

// holds reports what text lacks: each first heading of role's pages and, unless empty, title, each exactly once.
func holds(text, role, title string) []string {
	var want, lacks []string
	for _, p := range pagesOf(role) {
		page, _ := fs.ReadFile(assets.FS, p)
		want = append(want, regexp.MustCompile(`(?m)^# .*$`).FindString(string(page)))
	}
	if title != "" {
		want = append(want, title)
	}
	for _, w := range want {
		if strings.Count(text, "\n"+w+"\n") != 1 {
			lacks = append(lacks, w)
		}
	}
	return lacks
}

const planQ = "---\nspec: specs/x.md\nstatus: approved\n---\n\n# Plan q\n\nSteps.\n"

// wantTask is the task brief gives for planQ, whose branch is checked out where it says.
func wantTask(where string) string {
	return "\n<task>\nplan: plans/q.md, status approved, as main holds it\nspec: specs/x.md\nbranch: plan/q, " + where +
		"\nmain branch: main\n\n" + strings.TrimSuffix(planQ, "\n") + "\n</task>\n"
}

func TestRoleInstructions(t *testing.T) {
	c, env := roled(t, "")
	for _, r := range roleNames {
		t.Run(r+": the shared rules, the pages read first and the role's page, each once and in order", func(t *testing.T) {
			out := c.ok(t, append(env, "koryph", "brief", r)...)
			if h, _ := started(c); h != "" {
				t.Errorf("koryph brief %s started %s", r, h)
			}
			pages, at := pagesOf(r), -1
			for i, p := range pages {
				tag := map[bool]string{true: "page", false: "shared-rules"}[i > 0]
				if i == len(pages)-1 {
					tag = "role"
				}
				next := strings.Index(out, "\n<"+tag+" path=\".koryph/"+p+"\">\n")
				if next <= at || strings.Count(out, "\".koryph/"+p+"\"") != 1 || !strings.Contains(out, "\n</"+tag+">\n") {
					t.Errorf("%s is not there once after the page before it:\n%s", p, out)
				}
				at = next
			}
			if lacks := holds(out, r, ""); lacks != nil || strings.Count(out, " path=") != len(pages) ||
				!strings.HasPrefix(out, "These are your instructions as koryph's "+r+
					" in full; the project's own `AGENTS.md` comes from the harness.\n") {
				t.Errorf("lacks %q, or holds other pages:\n%s", lacks, out)
			}
		})
		t.Run(r+": no front matter, licence line or relative link", func(t *testing.T) {
			out := c.ok(t, append(env, "koryph", "brief", r)...)
			if strings.Contains(out, "<!-- SPDX-") || strings.Contains(out, "\ntier: ") ||
				strings.Contains(out, "\ndescription: ") {
				t.Errorf("koryph brief %s:\n%s", r, out)
			}
			for _, m := range regexp.MustCompile(`\]\(([^)]*)\)`).FindAllStringSubmatch(out, -1) {
				if !strings.HasPrefix(m[1], ".koryph/") && !strings.HasPrefix(m[1], "#") {
					t.Errorf("koryph brief %s: the link %s is relative to its page", r, m[0])
				}
			}
		})
	}
}

func TestRoleTask(t *testing.T) {
	c, env := roled(t, "")
	c.onMain("plans/q.md", planQ)
	instr := c.ok(t, append(env, "koryph", "brief", "implementer")...)
	t.Run("the task follows the instructions and names the plan, its spec, the branch and main", func(t *testing.T) {
		if out := c.ok(
			t,
			append(env, "koryph", "brief", "implementer", "q")...); out != instr+wantTask("no worktree has it checked out") {
			t.Errorf("koryph brief implementer q:\n%s", out)
		}
	})
	c.git("worktree", "add", "-q", "-b", "plan/q", filepath.Join(c.dir, "../wq"))
	wq, _ := filepath.EvalSymlinks(filepath.Join(c.dir, "../wq"))
	w := &repo{t, wq}
	w.write("plans/q.md", "# Changed in the checkout\n")
	t.Run("from the worktree it names it and holds the plan as main holds it", func(t *testing.T) {
		if out := w.ok(t, append(env, "koryph", "brief", "implementer", "q")...); out != instr+wantTask(
			"checked out in "+wq,
		) {
			t.Errorf("koryph brief implementer q:\n%s", out)
		}
	})
}

// agent is a role's sub-agent in the JSON koryph role gives Claude Code.
type agent struct {
	Description, Prompt, Model, PermissionMode string
	Tools, DisallowedTools                     []string
}

// harnessText is what harness h's stand-in, started for role with plan slug or none, reads from its arguments got:
// the last one for Codex and Grok; for Claude Code the role's sub-agent prompt, then with a plan its task.
func harnessText(h, role, slug string, got []string) string {
	if h != "claude" {
		if len(got) == 0 {
			return ""
		}
		return got[len(got)-1]
	}
	var agents map[string]agent
	if len(got) < 2 || json.Unmarshal([]byte(got[1]), &agents) != nil {
		return ""
	}
	text := agents["koryph-"+role].Prompt
	if slug != "" {
		text += "\n" + got[len(got)-1]
	}
	return text
}

func TestRoleStart(t *testing.T) {
	models := map[string]string{
		"implementer": "mid", "reviewer": "o'big",
		"onboarder": "big", "steward": "big", "designer": "big", "planner": "big",
	}
	for _, h := range []string{"claude", "codex", "grok"} {
		c, env := roled(t, "harnesses = [\""+h+"\"]\n["+h+"]\nstandard = \"mid\"\nreviewer = \"o'big\"\n"+
			"onboarder = \"big\"\nsteward = \"big\"\ndesigner = \"big\"\nplanner = \"big\"\n")
		c.onMain("plans/q.md", planQ)
		before := c.state("../home", "../config", "../codex", ".claude", ".grok")
		for _, r := range roleNames {
			for _, slug := range []string{"", "q"} {
				t.Run(h+": koryph role "+r+" "+slug+" starts it with its permissions, model and text", func(t *testing.T) {
					args := append(env, "koryph", "role", r)
					if slug != "" {
						args = append(args, slug)
					}
					c.ok(t, args...)
					name, got := started(c)
					sandbox := map[bool]string{true: "read-only", false: map[string]string{
						"codex": "workspace-write", "grok": "workspace",
					}[h]}[readOnly(r)]
					_, interactive := firstTurns[r]
					var want []string
					switch h {
					case "codex":
						if !interactive {
							want = []string{"exec"}
						}
						want = append(want, "--sandbox", sandbox)
					case "grok":
						want = []string{"--sandbox", sandbox}
					case "claude":
						want = []string{"--agents", "<JSON>", "--agent", "koryph-" + r}
						if readOnly(r) {
							want = append(want, "--settings", "<sandbox>")
						}
					}
					if m := models[r]; m != "" && h != "claude" {
						want = append(want, "--model", m)
					}
					if h == "grok" && !interactive {
						want = append(want, "--single")
					}
					text := harnessText(h, r, slug, got)
					last := len(got) - 1
					switch {
					case h != "claude" && last >= 0:
						got[last] = "<text>"
						want = append(want, "<text>")
					case h == "claude":
						if len(got) > 1 && json.Valid([]byte(got[1])) {
							got[1] = "<JSON>"
						}
						if readOnly(r) && len(got) > 5 {
							got[5] = "<sandbox>"
						}
						if slug != "" && last >= 0 {
							got[last] = "<task>"
							want = append(want, "<task>")
						}
						if slug == "" && (r == "onboarder" || r == "steward") {
							want = append(want, firstTurns[r])
						}
					}
					title := map[string]string{"q": "# Plan q"}[slug]
					if lacks := holds(text, r, title); name != h || !slices.Equal(got, want) || lacks != nil {
						t.Errorf("started %s with %q, not %q; its text lacks %q", name, got, want, lacks)
					}
				})
			}
		}
		t.Run(h+": no file is written for the harness", func(t *testing.T) {
			if after := c.state("../home", "../config", "../codex", ".claude", ".grok"); after != before {
				t.Errorf("before:\n%s\nafter:\n%s", before, after)
			}
		})
		t.Run(h+": koryph brief starts nothing and prints what the harness got but for the first turn", func(t *testing.T) {
			for _, r := range roleNames {
				for _, plan := range [][]string{{"q"}, nil} {
					if h == "claude" && plan == nil {
						continue
					}
					c.ok(t, append(append(env, "koryph", "role", r), plan...)...)
					_, got := started(c)
					out := c.ok(t, append(append(env, "koryph", "brief", r), plan...)...)
					name, _ := started(c)
					last, want := got[len(got)-1], out
					if h == "claude" {
						var agents map[string]agent
						_ = json.Unmarshal([]byte(got[1]), &agents)
						last = agents["koryph-"+r].Prompt + "\n" + last
					}
					if turn := firstTurns[r]; plan == nil && turn != "" {
						want += "\n" + turn + "\n"
					}
					if name != "" || last != want {
						t.Errorf("koryph brief %s %q started %q; the harness got:\n%s\nnot:\n%s", r, plan, name, last, want)
					}
				}
			}
		})
	}
}

func TestRoleClaudeAgents(t *testing.T) {
	c, env := roled(t, "harnesses = [\"claude\"]\n[claude]\nplanning = \"big\"\nreviewer = \"o'big\"\n")
	agents := func(t *testing.T, role string) map[string]agent {
		c.ok(t, append(env, "koryph", "role", role)...)
		var a map[string]agent
		if _, got := started(c); len(got) < 2 || json.Unmarshal([]byte(got[1]), &a) != nil {
			t.Errorf("koryph role %s: %q", role, got)
		}
		return a
	}
	models := map[string]string{
		"auditor": "big", "designer": "big", "planner": "big", "reviewer": "o'big", "supervisor": "big",
		"onboarder": "big", "steward": "big",
	}
	for _, r := range roleNames {
		t.Run(r+": its description, instructions, model and tools", func(t *testing.T) {
			a := agents(t, r)
			names := []string{"koryph-" + r}
			if r == "supervisor" {
				names = append(names, "koryph-implementer", "koryph-reviewer")
			}
			for _, name := range names {
				role := strings.TrimPrefix(name, "koryph-")
				page, _ := fs.ReadFile(assets.FS, "roles/"+role+".md")
				g, tools := a[name], map[bool][]string{true: {"Read", "Grep", "Glob", "Bash"}}[readOnly(role)]
				if g.Description != description(string(page)) || holds(g.Prompt, role, "") != nil || g.Model != models[role] ||
					!slices.Equal(g.Tools, tools) ||
					!slices.Equal(g.DisallowedTools, map[bool][]string{true: {"Edit", "Write", "NotebookEdit"}}[readOnly(role)]) ||
					g.PermissionMode != map[bool]string{true: "dontAsk"}[readOnly(role)] {
					t.Errorf("%s: %+v", name, g)
				}
			}
			if len(a) != len(names) {
				t.Errorf("koryph role %s gives agents beside %q: %v", r, names, slices.Collect(maps.Keys(a)))
			}
		})
	}
	c.tiers("harnesses = [\"claude\", \"codex\"]\n[roles]\nsupervisor = \"claude\"\nimplementer = \"claude\"\n" +
		"reviewer = \"codex\"\n" +
		"auditor = \"claude\"\ndesigner = \"claude\"\nplanner = \"claude\"\n",
	)
	t.Run("the supervisor's leaves out the reviewer the settings run in codex", func(t *testing.T) {
		if a := agents(t, "supervisor"); len(a) != 2 || a["koryph-supervisor"].Prompt == "" ||
			a["koryph-implementer"].Prompt == "" {
			t.Errorf("koryph role supervisor: %v", a)
		}
	})
	t.Run(
		"the reviewer's and auditor's sandbox denies writes to the top and the common git directory, in a worktree too",
		func(t *testing.T) {
			c.tiers("harnesses = [\"claude\"]\n")
			c.git("worktree", "add", "-q", "-b", "plan/w", filepath.Join(c.dir, "../w"))
			top, _ := filepath.EvalSymlinks(c.dir)
			worktree, _ := filepath.EvalSymlinks(filepath.Join(c.dir, "../w"))
			for _, at := range []*repo{{t, top}, {t, worktree}} {
				for _, r := range []string{"reviewer", "auditor"} {
					at.ok(t, append(env, "koryph", "role", r)...)
					_, got := started(c)
					var s struct{ Sandbox map[string]any }
					err := json.Unmarshal([]byte(got[len(got)-1]), &s)
					b := s.Sandbox
					deny := fmt.Sprint(map[string]any{"denyWrite": []string{at.dir, filepath.Join(top, ".git")}})
					if err != nil || got[len(got)-2] != "--settings" || b["enabled"] != true || b["failIfUnavailable"] != true ||
						b["allowUnsandboxedCommands"] != false ||
						fmt.Sprint(b["filesystem"]) != deny {
						t.Errorf("koryph role %s in %s: %q", r, at.dir, got)
					}
				}
			}
		},
	)
}

func TestRoleRefusals(t *testing.T) {
	c, env := roled(t, "harnesses = [\"claude\"]\n")
	c.onMain("plans/q.md", planQ)
	file := filepath.Join(c.dir, "../config/koryph/tiers.toml")
	// refused runs koryph, which must refuse with want and start no stand-in.
	refused := func(t *testing.T, want string, args ...string) {
		out, err := c.try(append(env, append([]string{"koryph"}, args...)...)...)
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 3 || !regexp.MustCompile(want).MatchString(out) {
			t.Errorf("koryph %v (%v), not /%s/:\n%s", args, err, want, out)
		}
		if h, _ := started(c); h != "" {
			t.Errorf("koryph %v started %s", args, h)
		}
	}
	t.Run("an unknown role is refused listing the roles", func(t *testing.T) {
		for name, args := range map[string][]string{"tester": {"role", "tester"}, "nobody": {"brief", "nobody", "q"}} {
			refused(t, `^koryph `+args[0]+`: refused to start a role: there is no role '`+name+`'; the roles are `+
				strings.Join(roleNames, ", ")+`\. Next: koryph `+args[0]+` ROLE \[PLAN\] \(you\)\n$`, args...)
		}
	})
	t.Run("a plan the main branch does not hold is refused", func(t *testing.T) {
		c.write("plans/new.md", planQ)
		for _, command := range []string{"role", "brief"} {
			refused(
				t,
				`^koryph `+command+`: refused work on plan/new: there is no plans/new\.md on main\.`,
				command,
				"planner",
				"new",
			)
		}
	})
	t.Run("agents over 120,000 bytes are refused naming their size", func(t *testing.T) {
		c.tiers("harnesses = [\"claude\"]\n[claude]\nplanning = \"" + strings.Repeat("m", 120_000) + "\"\n")
		refused(t, `^koryph role: refused to start planner: its Claude Code agents are 1[0-9]{5} bytes, over the 120,000 `+
			`one argument may hold\. Next: run the roles it starts in another harness \(roles in `+
			regexp.QuoteMeta(file)+`\) \(you\)\n$`,
			"role", "planner")
	})
	c.tiers("")
	t.Run("with no harness listed koryph role is refused", func(t *testing.T) {
		refused(t, `^koryph role: refused to start planner: the user lists no known harness\. Next: set harnesses in `+
			regexp.QuoteMeta(file)+` \(you\)\n$`, "role", "planner", "q")
	})
}

func TestRoles(t *testing.T) {
	c, env := roled(t, "harnesses = [\"claude\"]\n[claude]\nplanning = \"big\"\n")
	outside := func() string { return c.state("../home", "../config", "../codex") }
	before := outside()
	claude := c.state(".claude")
	c.ok(t, append(env, "koryph", "enter")...)
	t.Run("entering writes no file for a harness", func(t *testing.T) {
		if after := c.state(".claude"); after != claude {
			t.Errorf("before:\n%s\nafter:\n%s", claude, after)
		}
	})
	t.Run("entering changes nothing outside the clone", func(t *testing.T) {
		if outside() != before {
			t.Error("outside the clone changed")
		}
	})
	t.Run("git status stays clean", func(t *testing.T) {
		if out := c.ok(t, "status", "--porcelain", "--untracked-files=all"); out != "" {
			t.Errorf("git status:\n%s", out)
		}
	})
	t.Run("a second entry changes nothing", func(t *testing.T) {
		before := c.state(".claude", ".git/info")
		c.ok(t, append(env, "koryph", "enter")...)
		if after := c.state(".claude", ".git/info"); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})
	file := filepath.Join(c.dir, "../config/koryph/tiers.toml")
	refused := func(t *testing.T, want string, args ...string) {
		out, err := c.try(append(env, append([]string{"koryph"}, args...)...)...)
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 3 || out != want {
			t.Errorf("koryph %v (%v):\n%s", args, err, out)
		}
		if h, _ := started(c); h != "" {
			t.Errorf("koryph %v started %s", args, h)
		}
	}
	// split runs koryph, which must succeed, and returns its standard output and standard error apart.
	split := func(t *testing.T, args ...string) (string, string) {
		var stderr strings.Builder
		cmd := exec.Command("koryph", args...)
		cmd.Dir, cmd.Env, cmd.Stderr = c.dir, append(os.Environ(), env...), &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Errorf("koryph %v: %v\n%s", args, err, stderr.String())
		}
		return string(out), stderr.String()
	}
	// falls checks that koryph role starts role in harness with the warnings, and that doctor shows them.
	falls := func(t *testing.T, role, names, harness string, warnings ...string) {
		if _, errs := split(t, "role", role); errs != "koryph role: warning: "+
			strings.Join(warnings, "\nkoryph role: warning: ")+"\n" {
			t.Errorf("koryph role %s: stderr:\n%s", role, errs)
		}
		if h, got := started(c); h != harness {
			t.Errorf("koryph role %s started %s %q", role, h, got)
		}
		if out, _ := c.try(
			append(env, "koryph", "doctor")...); !strings.Contains(
			out,
			"\nok    harnesses: "+names+"; "+strings.Join(warnings, "; ")+"\n",
		) {
			t.Errorf("doctor:\n%s", out)
		}
	}
	c.tiers("harnesses = [\"claude\"]\n[roles]\nreviewer = \"codex\"\n")
	t.Run("an entry naming an unlisted harness warns and falls back", func(t *testing.T) {
		falls(
			t,
			"reviewer",
			"claude",
			"claude",
			"roles.reviewer in "+file+" names 'codex', which is not among the known harnesses it lists; reviewer runs in claude",
		)
	})
	c.tiers("harnesses = [\"claude\", \"codex\"]\n[codex]\nstandard = \"o'big\"\n[roles]\nreviewer = \"codex\"\n")
	t.Run(
		"with both and reviewer on codex, koryph role reviewer starts a read-only codex with its tier's model",
		func(t *testing.T) {
			if out, _ := split(t, "role", "reviewer"); out != "" {
				t.Errorf("koryph role reviewer printed:\n%s", out)
			}
			if h, got := started(c); h != "codex" || len(got) != 6 ||
				!slices.Equal(got[:5], []string{"exec", "--sandbox", "read-only", "--model", "o'big"}) {
				t.Errorf("koryph role reviewer started %s %q", h, got)
			}
		},
	)
	t.Run("with two harnesses and no entry the role runs in the first with the warning", func(t *testing.T) {
		falls(
			t,
			"implementer",
			"claude, codex",
			"claude",
			file+" lists several harnesses and sets no roles.auditor, roles.designer, roles.implementer, "+
				"roles.onboarder, roles.planner, roles.steward, roles.supervisor; those roles run in claude",
		)
	})
	c.tiers("harnesses = [\"claude\", \"codex\"]\n[cdoex]\nstandard = \"mid\"\n[roles]\nreveiwer = \"codex\"\n")
	t.Run(
		"a misspelt table that names no listed harness, or a role key, fails doctor and koryph role",
		func(t *testing.T) {
			refused(
				t,
				"koryph role: refused to use "+file+": it has keys koryph does not read: cdoex, cdoex.standard, roles.reveiwer. "+
					"Next: correct them in "+file+" (you)\n",
				"role",
				"reviewer",
			)
			c.broken(
				t,
				`harnesses: refused to use .*: it has keys koryph does not read: cdoex, cdoex\.standard, roles\.reveiwer\.`,
				env...)
		},
	)
	c.tiers("harnesses = [\"claude\", \"gork\"]\n[gork]\nstandard = \"mid\"\n[roles]\nreviewer = \"gork\"\n")
	t.Run(
		"a listed name koryph does not know warns, a role entry naming it falls back, "+
			"and a table named after it is not refused",
		func(t *testing.T) {
			falls(
				t,
				"reviewer",
				"claude",
				"claude",
				"harnesses in "+file+" names 'gork', which koryph does not know (claude, codex, grok); it uses claude",
				"roles.reviewer in "+file+" names 'gork', which is not among the known harnesses it lists; reviewer runs in claude",
			)
		},
	)
	level := func(t *testing.T, want string) {
		if out, _ := c.try(append(env, "koryph", "doctor")...); !strings.Contains(out, "\n"+want+"\n") {
			t.Errorf("doctor, not %q:\n%s", want, out)
		}
	}
	c.tiers("harnesses = [\"claude\"]\n[claude]\nstandard = \"mid\"\nreviewer = \"big\"\n")
	t.Run(
		"one harness with a model of its own for the reviewer and a named one for the implementer gives model",
		func(t *testing.T) { level(t, "ok    review: model (implementer claude mid, reviewer claude big)") },
	)
	c.tiers("harnesses = [\"claude\"]\n[claude]\nstandard = \"mid\"\nreviewer = \"mid\"\n")
	t.Run(
		"the same model gives session",
		func(t *testing.T) { level(t, "ok    review: session (implementer claude mid, reviewer claude mid)") },
	)
	c.tiers("harnesses = [\"claude\"]\n[claude]\nreviewer = \"big\"\n")
	t.Run(
		"no model named for the implementer gives session",
		func(t *testing.T) { level(t, "ok    review: session (implementer claude, reviewer claude big)") },
	)
	c.tiers("harnesses = [\"claude\"]\n[claude]\nimplementer = \"mid\"\n")
	t.Run(
		"no model named for the reviewer gives session",
		func(t *testing.T) { level(t, "ok    review: session (implementer claude mid, reviewer claude)") },
	)
	c.tiers("harnesses = [\"claude\", \"codex\"]\n[codex]\nreviewer = \"big\"\n" +
		"[roles]\nimplementer = \"claude\"\nreviewer = \"codex\"\n",
	)
	t.Run(
		"the reviewer in another harness gives harness",
		func(t *testing.T) { level(t, "ok    review: harness (implementer claude, reviewer codex big)") },
	)
	c.tiers("harnesses = [\"claude\", \"grok\"]\n[roles]\nimplementer = \"claude\"\nreviewer = \"grok\"\n")
	t.Run(
		"the reviewer in grok and the implementer in claude give harness",
		func(t *testing.T) { level(t, "ok    review: harness (implementer claude, reviewer grok)") },
	)
	c.tiers("harnesses = [\"claude\"]\n[claude]\nstandrad = \"mid\"\n")
	t.Run("a misspelt tier in a harness's table is refused", func(t *testing.T) {
		refused(
			t,
			"koryph role: refused to use "+file+": it has keys koryph does not read: claude.standrad. "+
				"Next: correct them in "+file+" (you)\n",
			"role",
			"reviewer",
		)
		c.broken(t, `harnesses: refused to use .*: it has keys koryph does not read: claude\.standrad\.`, env...)
	})
	c.onMain("koryph.toml", "[koryph]\nharnesses = [\"claude\"]\n")
	t.Run("koryph.toml with koryph.harnesses is refused as an unknown key", func(t *testing.T) {
		c.broken(t, `config: refused to use koryph\.toml: unknown key koryph, unknown key koryph\.harnesses\.`, env...)
	})

	c, env = roled(t, "harnesses = [\"codex\"]\n[codex]\nstandard = \"mid\"\nreviewer = \"big\"\n")
	t.Run("with only codex listed, a model of its own for the reviewer gives model", func(t *testing.T) {
		c.ok(t, append(env, "koryph", "enter")...)
		if out := c.healthy(
			t,
			env...); !strings.Contains(out, "\nok    harnesses: codex\n"+
			"ok    review: model (implementer codex mid, reviewer codex big)\nowner signing-key") {
			t.Errorf("doctor:\n%s", out)
		}
	})

	c, env = roled(t, "")
	t.Run("with no harness listed nothing is written and doctor skips the harness checks", func(t *testing.T) {
		c.ok(t, append(env, "koryph", "enter")...)
		if _, err := os.Stat(
			filepath.Join(c.dir, ".claude/agents"),
		); err == nil || outside() != "" ||
			strings.Contains(c.read(".git/info/exclude"), ".claude") {
			t.Errorf(".claude/agents: %v; beside the clone: %s", err, outside())
		}
		want := "\nskip  harnesses: the user lists no known harness in " + filepath.Join(
			c.dir,
			"../config/koryph/tiers.toml",
		) + ", so no harness check runs\nok    review: session\nowner signing-key"
		if out := c.healthy(t, env...); !strings.Contains(out, want) {
			t.Errorf("doctor:\n%s", out)
		}
	})
	c.tiers("harnesses = [\"gork\"]\n")
	t.Run("a user listing only an unknown name is refused", func(t *testing.T) {
		file := filepath.Join(c.dir, "../config/koryph/tiers.toml")
		refused(
			t,
			"koryph role: warning: harnesses in "+file+" names 'gork', "+
				"which koryph does not know (claude, codex, grok); it uses none\n"+
				"koryph role: refused to start planner: the user lists no known harness. Next: set harnesses in "+file+" (you)\n",
			"role",
			"planner",
		)
	})
}

func TestRoleLinks(t *testing.T) {
	t.Run("every link in a role page resolves inside the embedded files", func(t *testing.T) {
		pages, _ := fs.Glob(assets.FS, "roles/*.md")
		if len(pages) != len(roleNames) {
			t.Errorf("role pages: %v", pages)
		}
		for _, page := range pages {
			text, _ := fs.ReadFile(assets.FS, page)
			for _, m := range regexp.MustCompile(`\]\(([^)]*)\)`).FindAllStringSubmatch(string(text), -1) {
				target, heading, _ := strings.Cut(m[1], "#")
				linked, err := fs.ReadFile(assets.FS, path.Join("roles", target))
				if err != nil {
					t.Errorf("%s: %s does not resolve: %v", page, m[1], err)
				}
				// A heading's anchor as GitHub makes it: lowercase, punctuation dropped, spaces as dashes.
				anchor := func(h []string) bool {
					return strings.ReplaceAll(
						regexp.MustCompile(`[^a-z0-9 _-]`).ReplaceAllString(strings.ToLower(h[1]), ""),
						" ",
						"-",
					) == heading
				}
				if heading != "" &&
					!slices.ContainsFunc(regexp.MustCompile(`(?m)^#+ (.*)$`).FindAllStringSubmatch(string(linked), -1), anchor) {
					t.Errorf("%s: %s names no heading of %s", page, m[1], target)
				}
			}
		}
	})
	t.Run("the shared rules say where skills are, and the planner and the implementer what to do", func(t *testing.T) {
		for page, want := range map[string]string{
			"AGENTS.md": "The project's skills are in `.agents/skills/`. Use one that fits the work; without one, " +
				"go on and report the gap. Take a skill from outside the project only through koryph's fetch, never " +
				"by copying it in. Place or change a skill only on the branch of an approved plan, which takes an " +
				"approver's key ([autonomy](docs/workflow.md#autonomy)). Never read fetched content that is " +
				"waiting for approval, unless you are the reviewer of the plan that pins it.",
			"roles/implementer.md": "When no skill of the project fits the work, report the gap under `Proposed, not built`.",
			"roles/planner.md": "Plan a skill change as its own plan. Its `files:` list the skill's folder as " +
				"`.agents/skills/<name>/*`, and `.claude/skills` too while that link is missing",
		} {
			text, _ := fs.ReadFile(assets.FS, page)
			if !strings.Contains(strings.Join(strings.Fields(string(text)), " "), want) {
				t.Errorf("%s does not say %q", page, want)
			}
		}
		// The link the rule adds leads to the workflow page's Autonomy heading.
		if workflow, _ := fs.ReadFile(assets.FS, "docs/workflow.md"); !strings.Contains(string(workflow), "\n## Autonomy\n") {
			t.Error("docs/workflow.md has no Autonomy heading for the shared rules' link")
		}
	})
	t.Run("the planner sizes from directories it may read, including what the idiom needs", func(t *testing.T) {
		for page, want := range map[string]string{
			"AGENTS.md": "Read or write no local directory outside the project and its plan's worktrees unless the " +
				"owner authorizes it or a plan references it; temporary directories and the files koryph and the " +
				"dev shell's tools use themselves are not covered.",
			"roles/planner.md": "Argue `size:` from the measured lines of comparable work in this project; when it " +
				"has none, measure comparable code in widely used public open-source projects in the project's " +
				"language (many stars, an active community) and name them. Never measure another local directory " +
				"unless the owner authorizes it or the plans reference it. Include the structure the language's " +
				"idiom needs: packages, returned errors, help, diagnostics.",
			"docs/review.md": "`S` includes the structure the language's idiom needs: packages, returned errors, help, " +
				"diagnostics. An overrun is judged by what its lines are for: readability and ease of debugging are " +
				"not traded for size, and a line no step or the spec names, or a test that covers nothing required, " +
				"stays a gating finding ([verdict](#verdict)).",
		} {
			text, _ := fs.ReadFile(assets.FS, page)
			if !strings.Contains(strings.Join(strings.Fields(string(text)), " "), want) {
				t.Errorf("%s does not say %q", page, want)
			}
		}
	})
	t.Run("the shared rules, the implementer and the review ask for the language's idiom", func(t *testing.T) {
		for page, want := range map[string]string{
			"AGENTS.md": "Write each language the way its own maintainers do: follow its authoritative style guide, " +
				"its standard formatter, linters and fixers, and the guide pages the plan loads, with the " +
				"project's own pages winning where they differ. Read the toolchain version the project declares " +
				"and use the idioms that version allows, not older ones. In code a step changes, prefer the idiom " +
				"to an older pattern nearby; leave code no step names alone. A language or SDK the project uses " +
				"with no guide page or linter is a gap to report under `Proposed, not built`.",
			"roles/implementer.md": "Prefer the language's idiom to a habit from another language, and run the " +
				"fixers and checks the plan's guides name before reporting.",
		} {
			text, _ := fs.ReadFile(assets.FS, page)
			if !strings.Contains(strings.Join(strings.Fields(string(text)), " "), want) {
				t.Errorf("%s does not say %q", page, want)
			}
		}
		review, _ := fs.ReadFile(assets.FS, "docs/review.md")
		row := regexp.MustCompile(`(?m)^\| Understandable.*$`).Find(review)
		want := "; the code follows its language's idiom as the plan's guide pages state it, beyond what its " +
			"tools already check"
		if !strings.Contains(strings.Join(strings.Fields(string(row)), " "), want) {
			t.Errorf("docs/review.md's Understandable row does not say %q", want)
		}
	})
	for _, tc := range []struct{ name, page, want string }{
		{"the onboarder finds new mode", "roles/onboarder.md",
			"Work in **new** mode when git tracks nothing but these files: `flake.nix`, `flake.lock`, `AGENTS.md`, " +
				"`CLAUDE.md`, `.claude/settings.json`, `trust/approvers` and `trust/authors`."},
		{"the onboarder finds adopt mode", "roles/onboarder.md", "Otherwise work in **adopt** mode."},
		{"the onboarder writes one file and refuses a spec or a plan", "roles/onboarder.md",
			"You write `specs/project.md` and no other file, and you start no role. When the owner asks for a " +
				"feature spec or a plan, refuse and name the steward"},
		{"the onboarder checks approved steering against what changed", "roles/onboarder.md",
			"Check each approved statement that a change bears on, whether or not it cites the changed file. Where " +
				"the file or the tracker now says otherwise, correct the statement. - Add a statement only for what a " +
				"change itself brought"},
		{"the onboarder ends with the approval", "roles/onboarder.md",
			"Report and end: you are done when the owner has approved."},
		{"the onboarder shows the page as it will be committed", "roles/onboarder.md",
			"Show the owner the result; before each showing, format the page with `koryph fmt specs/project.md`."},
		{"the steward reads little to start", "roles/steward.md",
			"To start, read these and nothing else: - the [steering](../docs/specs.md#steering) sections of " +
				"`specs/project.md`, as the main branch holds them; - the ready work, by the tracker command the " +
				"project names; when it names none, work from the open plans alone; - the front matter of each plan " +
				"in `plans/` that is not `done`; - the git log; - the output of `koryph doctor`; - your host's page:"},
		{"the steward tells its host by two variables", "roles/steward.md",
			"first run `printenv REX_BLOCK`, which Rex sets in each of its panes, then `printenv ORCA_TERMINAL_HANDLE`, " +
				"which Orca may set in its terminals, each alone. When only the first prints a value, read " +
				"[`.koryph/docs/rex.md`](../docs/rex.md); when only the second does, " +
				"[`.koryph/docs/orca-steward.md`](../docs/orca-steward.md). When both do, ask the owner which host " +
				"holds this pane and read no host page until they answer. When neither does, read " +
				"[`.koryph/docs/terminal.md`](../docs/terminal.md) and tell the owner that you found no Rex pane or " +
				"Orca terminal; if they correct you, read that host's page instead."},
		{"the steward never writes, reads the work or decides", "roles/steward.md",
			"Never write or commit anything. Never read a feature spec, a diff or code. Never compact your context. " +
				"Never approve, merge, rebase or push, whatever `[autonomy]` delegates."},
		{"the steward's milestones", "roles/steward.md",
			"A milestone is a merged plan, a new day, or your context past half."},
		{"the steward refuses design without approved steering", "roles/steward.md",
			"Start either only when the line says `ok`. At `warn`, at `skip` or without the line, start neither"},
		{"the steward refuses another role's work", "roles/steward.md",
			"When the owner asks you to write a spec, a plan or code, or asks what only a feature spec, a diff or " +
				"code shows, refuse and offer the role that does it."},
		{"the steward refuses a plan not approved", "roles/steward.md",
			"Do not start one when: - `koryph status` does not list the plan as `approved`, or says on its line that " +
				"the approval does not count"},
		{"the steward asks nothing for a designer or a planner", "roles/steward.md",
			"Where your host's page hands over, give a designer or a planner the owner's request word for word, with " +
				"all they ask it to ask them. Ask the owner nothing on its behalf and act on no answer meant for it: " +
				"tell the owner to give that answer in the role's own terminal."},
		{"the steward starts no second supervisor", "roles/steward.md",
			"the branch `plan/<slug>` exists, or your host lists a supervisor for the plan: one may already run, so " +
				"start no second one"},
		{"the steward starts no overlapping plan", "roles/steward.md",
			"its `files:` overlap those of an unfinished plan, whoever started it; - your host's page allows no more " +
				"supervisors at once."},
		{"the steward starts no supervisor without the hooks", "roles/steward.md",
			"the `hooks` line of `koryph doctor`, run now, does not say `ok`: tell the owner to run `koryph setup` first"},
		{"the steward starts a planner for a plan changed or dropped", "roles/steward.md",
			"Then start a planner with their words: it commits the edit on the main branch with `status: draft`, " +
				"so that the plan is approved again, or the plan's deletion with the reason in the commit's message. " +
				"A kept plan needs no record."},
		{"the owner decides what happens to an unfinished plan that changes", "roles/steward.md",
			"Before one that is in work changes or is dropped, have them end its supervisor and close its pane or " +
				"tab, which would block a new one. Where the branch `plan/<slug>` exists, name its commits " +
				"(`git log --oneline <main>..plan/<slug>`) and what its worktree holds beside them " +
				"(`git status --short --ignored` there), and ask whether to set the work aside or remove it. Give " +
				"the owner the command, filled in, and go on only when it succeeded: - aside, under a name no branch " +
				"or folder has: `git worktree move <path> <path>-aside && git branch -m plan/<slug> aside/<slug>`; " +
				"- removed for good, all that `git status` showed with it: " +
				"`git worktree remove --force <path> && git branch -D plan/<slug>`."},
		{"the steward quotes the plans a steering change affects", "roles/steward.md",
			"read the list of affected plans in the message body of its commit. Quote the list to the owner word for " +
				"word, every line as it stands, before anything you add. Where it ended without such a commit, say so; " +
				"when the change waits for a planner, ask the owner for the list in the designer's report and quote that."},
		{"Rex starts a supervisor under its plan's label, without the plan", "docs/rex.md",
			"with `--label supervisor-<slug>`, ended `koryph role supervisor`, without the plan"},
		{"Rex lists the panes", "docs/rex.md",
			"`rex --autostart=false block ls -s <S> --json` lists each pane's `block_id` and `label`."},
		{"Rex hands a supervisor its plan and both IDs", "docs/rex.md",
			"Run the plan <slug>. Read it in plans/<slug>.md as the main branch holds it. Report the plan's end to " +
				"the steward, and send it each question that is for the owner, with env -u REX_SERVER rex " +
				"--autostart=false send -s <S> -b <steward ID> <<'REPORT' && env -u REX_SERVER rex --autostart=false " +
				"send-key -s <S> -b <steward ID> enter From supervisor <slug>: <your text, on as many lines as it needs> " +
				"REPORT Never pass -S, never run the send-key alone,"},
		{"Rex submits the steward's start only once it is sent", "docs/rex.md",
			"send -s <S> -b <ID> 'koryph role steward' && rex --autostart=false send-key -s <S> -b <ID> enter`."},
		{"Rex submits a text only once it is sent", "docs/rex.md",
			"send -s <S> -b <ID> <<'TASK' && rex --autostart=false send-key -s <S> -b <ID> enter`, then the text and a " +
				"line `TASK`."},
		{"Rex ends a handed text by a line the text does not hold", "docs/rex.md",
			"When the text itself holds a line `TASK`, put another word in both places."},
		{"a supervisor in Rex ends its report by a line the report does not hold", "docs/rex.md",
			"When a text of yours itself holds a line REPORT, put another word in both places."},
		{"a supervisor in Rex runs its reviewer as a recorded job", "docs/rex.md",
			"Run a reviewer that is not your sub-agent in the plan's worktree, never in a pane of its own, as koryph job " +
				"review-<slug>-<n> 'koryph role reviewer <slug>', <n> being 1 for the first review and one more for each " +
				"later one. Read its verdict in the job's record. When the owner has answered you, pass the answers to " +
				"the reviewer inside that job line, as \"The owner's answers\" in .koryph/docs/plans.md says."},
		{"Rex checks that a sent text started a turn", "docs/rex.md",
			"The Enter follows only a send that worked, since alone it would submit what the owner left in the input. " +
				"Text without it stays there: check that the turn started"},
		{"Rex keeps a supervisor on the steward's server", "docs/rex.md",
			"start each text with \"From supervisor <slug>:\". Before each send, env -u REX_SERVER rex " +
				"--autostart=false whoami --json must name the endpoint <endpoint>."},
		{"Rex's steward acts on no owner text joined to a report", "docs/rex.md",
			"What follows `From supervisor <slug>:` is the supervisor's report. Text before it, or of uncertain " +
				"origin, may be unfinished: act on none of it until the owner confirms it."},
		{"Rex hands over in Codex and Grok only to a role that said it is ready", "docs/rex.md",
			"Hand over only once `rex --autostart=false capture -s <S> -b <ID>` shows its reply that it is ready"},
		{"Rex hands a designer or a planner the request word for word", "docs/rex.md",
			"A designer or a planner gets the owner's request word for word, a supervisor the"},
		{"Rex looks at a new pane without a loop", "docs/rex.md",
			"While the role is still starting, run that command again, alone and never in a shell loop, which Grok's " +
				"auto-review puts to the owner. When the start has ended without that reply, or the pane shows a " +
				"question of the harness, hand nothing over. Send the owner to the pane, or tell them that it closed; " +
				"in Grok, add the remedy of the last bullet here, as a possible cause is a folder not yet trusted."},
		{"the steward reads itself without sub-agents", "roles/steward.md",
			"Where you can start no sub-agents, read them yourself"},
		{"the onboarder reads itself without sub-agents", "roles/onboarder.md",
			"Where you can start no sub-agents, read the areas yourself"},
		{"Orca's steward takes up the Run of the one before", "docs/orca-steward.md",
			"Take the first Run whose objective is `steward <clone>` and [take it up](#take-up-the-run)."},
		{"Orca's steward recovers a question its predecessor read", "docs/orca-steward.md",
			"It returns one batch: run it again until it returns none. 2. The steward before you may have read a " +
				"question and not answered it. Read `orca orchestration inbox --terminal run:<run> --limit 50 --full " +
				"--json`, and for each question the mailbox of the Run it names, `--terminal run:<supervisor's Run>`, " +
				"for a mail with the subject `steward: answer to <message>`, the question's id. It shows only that an " +
				"answer was sent. 3. Put each question to the owner that has no such mail, or where it is unclear that " +
				"the supervisor got it: they may have answered in its terminal. When the inbox returned 50 messages, " +
				"older ones are missing: ask the owner about those too."},
		{"Orca's steward starts no second terminal when a start went wrong", "docs/orca-steward.md",
			"**A terminal was created:** send the owner to it, with the text you meant to hand over, and start no other"},
		{"Orca's steward answers with the mail type a run saw wake", "docs/orca-steward.md",
			"`orca orchestration send --to run:<supervisor's Run> --type handoff --subject 'steward: answer to <message>'"},
		{"Orca's steward keeps a designer's report before closing", "docs/orca-steward.md",
			"When a designer ended without a steering commit, first have the owner keep its report"},
		{"Orca's steward looks for a supervisor by its tab", "docs/orca-steward.md",
			"read the tab titles under `visualLayouts`. Read it before you start a supervisor."},
		{"Orca starts a supervisor under its plan's title, without the plan", "docs/orca-steward.md",
			"for a supervisor `supervisor-<slug>`; name no plan in the command."},
		{"Orca hands a designer or a planner the request word for word", "docs/orca-steward.md",
			"A designer or a planner gets the owner's request word for word, a supervisor the"},
		{"Orca hands a supervisor its plan and the steward's Run", "docs/orca-steward.md",
			"Run the plan <slug>. Read it in plans/<slug>.md as the main branch holds it. Make your own Run for it, as " +
				".koryph/docs/orca.md says. You are no worker of the steward's Run. Report the plan's end to the " +
				"steward, and send it each question that is for the owner, with orca orchestration send --to run:<run> " +
				"--type handoff --subject 'supervisor <slug>: <report or question>' --body 'From run:<your own Run>. " +
				"<your text>' --json " +
				"Use no other type and never orca orchestration ask. Write each ' in your text as '\\''. After a " +
				"question keep the message id that the send printed and end your turn. The answer is a mail with the " +
				"subject \"steward: answer to <that id>\", or the owner's own words here; nothing else is one. Once a " +
				"question is answered, ignore a later mail that answers it"},
		{"an owner-only answer can be corrected later in Orca", "docs/orca-steward.md",
			"unless it corrects who typed the answer: then the question may be open again."},
		{"an owner-only answer counts in one form", "docs/plans.md",
			"An answer only the owner may give counts in this form, written by the session it was typed into, which " +
				"is the steward's or the supervisor's: `The owner typed in the <role>'s session at <time>: <their " +
				"exact words>` The time is what `date` printed as soon as the answer came. Ask for no other proof. " +
				"When the user says, then or later, that they are not the owner, the answer does not count. The form " +
				"then begins `A user who is not the owner typed`, and what they said about it follows. When an answer " +
				"does not count, or stops counting, its question is open and work that rests on it stops. Once a " +
				"valid answer has come, a review that rested on the old one is run again. The supervisor gives the " +
				"reviewer each such answer in this form: in a sub-agent's task, else on standard input. A recorded " +
				"job passes none on, so the redirection stands inside the job's own line: " +
				"`koryph job <name> 'koryph role reviewer <slug> < <file>'`."},
		{"an owner-only answer is judged by that form", "roles/reviewer.md",
			"Judge an answer only the owner may give by [the owner's answers](../docs/plans.md#the-owners-answers); " +
				"read that section first."},
		{"an owner-only answer is sent in that form", "roles/steward.md",
			"Run `date` as soon as an answer comes and send it in the form of " +
				"[the owner's answers](../docs/plans.md#the-owners-answers); read that section first. When the user " +
				"says only later that they are not the owner, send that too. Never suggest a sentence in which the " +
				"user claims to be the owner."},
		{"an owner-only answer is checked before work rests on it", "roles/supervisor.md",
			"Before acting on an answer only the owner may give, read and apply " +
				"[the owner's answers](../docs/plans.md#the-owners-answers)."},
		{"an owner-only answer goes with a sub-agent's task", "roles/supervisor.md",
			"its worktree and its branch, the owner's answers, and in"},
		{"Orca's steward acts on no owner text joined to a note", "docs/orca-steward.md",
			"Text before the note may be unfinished: act on none of it until the owner confirms it"},
		{"Orca's steward starts no worker", "docs/orca-steward.md",
			"You start no worker: never run `task-create`, `worker-start`, `dispatch` or `agent launch`"},
		{"the designer changes the steering", "roles/designer.md",
			"Commit that page alone on the main branch once the owner approves."},
		{"the designer names the plans a change affects", "roles/designer.md",
			"In the commit message's body, list each plan not `done` whose spec rests on a changed section, one line " +
				"each, `- plans/<slug>.md: <reason>`, or say that none does."},
		{"the designer reports the list without a commit too", "roles/designer.md",
			"Committed or not, your report of an approved change holds the same list."},
		{"the designer shows the page as it will be committed", "roles/designer.md",
			"Show them to the owner; before each showing, format the page with `koryph fmt specs/project.md`."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text, _ := fs.ReadFile(assets.FS, tc.page)
			if !strings.Contains(strings.Join(strings.Fields(string(text)), " "), tc.want) {
				t.Errorf("%s does not say %q", tc.page, tc.want)
			}
		})
	}
	t.Run("each role page lists what it reads between its opening sentence and its own instructions", func(t *testing.T) {
		for r, docs := range reads {
			want := []string{"The project's `AGENTS.md`", "[`.koryph/AGENTS.md`](../AGENTS.md)"}
			for _, d := range docs {
				want = append(want, "[`.koryph/docs/"+d+"`](../docs/"+d+")")
			}
			text, _ := fs.ReadFile(assets.FS, "roles/"+r+".md")
			_, body, _ := strings.Cut(string(text), "\n# ")
			// The title, the opening sentence, "Read first:", then the list.
			paragraphs := strings.Split(body, "\n\n")
			entries := strings.Split(strings.TrimPrefix(paragraphs[3], "- "), "\n- ")
			listed := paragraphs[2] == "Read first:" && strings.HasPrefix(paragraphs[3], "- ") && len(entries) == len(want)
			for i := range min(len(entries), len(want)) {
				listed = listed && strings.HasPrefix(entries[i], want[i])
			}
			if !listed {
				t.Errorf("roles/%s.md does not list %q right after its opening sentence", r, want)
			}
		}
	})
	t.Run("every installed path a page names exists and no link text is a path outside .koryph/", func(t *testing.T) {
		pages, _ := fs.Glob(assets.FS, "roles/*.md")
		for _, page := range append(pages, "AGENTS.md") {
			text, _ := fs.ReadFile(assets.FS, page)
			for _, m := range regexp.MustCompile("`\\.koryph/([^`]*)`").FindAllStringSubmatch(string(text), -1) {
				if _, err := fs.Stat(assets.FS, path.Clean(m[1])); err != nil {
					t.Errorf("%s names %s, which is not installed", page, m[0])
				}
			}
			installedLink := regexp.MustCompile("\\[`\\.koryph/([^`]*)`\\]\\(([^)#]*)")
			for _, m := range installedLink.FindAllStringSubmatch(string(text), -1) {
				if path.Clean(m[1]) != path.Join(path.Dir(page), m[2]) {
					t.Errorf("%s: link text .koryph/%s leads to %s", page, m[1], m[2])
				}
			}
			for _, m := range regexp.MustCompile(`\[([^]]*)\]\(`).FindAllStringSubmatch(string(text), -1) {
				if label := strings.Trim(m[1], "`"); strings.HasPrefix(label, "docs/") ||
					strings.HasPrefix(label, "roles/") {
					t.Errorf("%s: link text %s reads as the project's own folder", page, m[1])
				}
			}
		}
	})
	t.Run("no role page or the shared rules tell an agent to recall a rule from memory", func(t *testing.T) {
		pages, _ := fs.Glob(assets.FS, "roles/*.md")
		for _, page := range append(pages, "AGENTS.md") {
			if text, _ := fs.ReadFile(
				assets.FS,
				page,
			); regexp.MustCompile(`(?im)(^|[.:]\s+|^[-*]\s+)(use|recall|remember|rely on|consult)\b[^.\n]*\bmemory`).
				Match(text) {
				t.Errorf("%s mentions memory", page)
			}
		}
	})
}

// tagged is each page text holds, as its tag, its path and any replacement.
func tagged(text string) []string {
	var got []string
	for _, m := range regexp.MustCompile(`\n<([a-z-]+) path="([^"]*)"([^>]*)>\n`).FindAllStringSubmatch(text, -1) {
		got = append(got, m[1]+" "+m[2]+m[3])
	}
	return got
}

const projectTable = "[instructions]\nall = [\"docs/dev/conventions.md\", \"docs/dev/go.md\"]\n" +
	"implementer = [\"docs/dev/impl.md\", \"docs/dev/go.md\", \"docs/dev/impl.md\"]\n" +
	"[instructions.replace]\n\"AGENTS.md\" = \"docs/dev/rules.md\"\n\"docs/testing.md\" = \"docs/dev/testing.md\"\n" +
	"\"roles/reviewer.md\" = \"docs/dev/reviewer.md\"\n"

func TestRoleProject(t *testing.T) {
	c, env := roled(t, "harnesses = [\"codex\"]\n")
	for p, text := range map[string]string{
		"docs/dev/rules.md":       "# Our rules\n\nFollow [the conventions](conventions.md).\n",
		"docs/dev/conventions.md": "# Conventions\n",
		"docs/dev/go.md":          "# Go\n",
		"docs/dev/impl.md":        "# Implementing here\n",
		"docs/dev/testing.md":     "# Our testing\n",
		"docs/dev/reviewer.md": "---\ntier: fast\nwrite: true\n---\n\n# Our reviewer\n\nRead first:\n\n" +
			"- [specs](../../.koryph/docs/specs.md)\n\nReview [the plan](../../plans/q.md).\n",
		"docs/dev/lost.md": "# Lost\n\nRead first:\n\n- [go](go.md)\n- [nope](../../.koryph/docs/nope.md)\n" +
			"- [make](../../.koryph/koryph.mk)\n",
	} {
		c.onMain(p, text)
	}
	c.onMain("koryph.toml", projectTable)
	// composed is role's text as koryph brief prints it in at, which must be what koryph role gives the stand-in, but
	// for the first turn after it.
	composed := func(t *testing.T, at *repo, role string) string {
		out := at.ok(t, append(env, "koryph", "brief", role)...)
		want := out
		if turn := firstTurns[role]; turn != "" {
			want += "\n" + turn + "\n"
		}
		at.ok(t, append(env, "koryph", "role", role)...)
		if _, got := started(c); len(got) == 0 || got[len(got)-1] != want {
			t.Errorf("koryph role %s gave %q, not:\n%s", role, got, want)
		}
		return out
	}
	rules := "shared-rules .koryph/AGENTS.md replaced-by=\"docs/dev/rules.md\""
	want := map[string][]string{
		"implementer": {rules, "page docs/dev/conventions.md", "page docs/dev/go.md", "page .koryph/docs/review.md",
			"page .koryph/docs/testing.md replaced-by=\"docs/dev/testing.md\"", "role .koryph/roles/implementer.md",
			"page docs/dev/impl.md"},
		"planner": {rules, "page docs/dev/conventions.md", "page docs/dev/go.md", "page .koryph/docs/plans.md",
			"role .koryph/roles/planner.md"},
		"reviewer": {rules, "page docs/dev/conventions.md", "page docs/dev/go.md", "page .koryph/docs/specs.md",
			"role .koryph/roles/reviewer.md replaced-by=\"docs/dev/reviewer.md\""},
	}
	for r, pages := range want {
		t.Run(r+": the pages for all and its own, each once and in order, and no other role's", func(t *testing.T) {
			if out := composed(t, c, r); !slices.Equal(tagged(out), pages) {
				t.Errorf("koryph brief %s holds %q, not %q:\n%s", r, tagged(out), pages, out)
			}
		})
	}
	t.Run("a replaced page gives its replacement's text, its links leading from the project's top", func(t *testing.T) {
		implementer, reviewer := composed(t, c, "implementer"), composed(t, c, "reviewer")
		for _, w := range []string{"# Our rules", "# Our testing", "# Go", "# Implementing here",
			"Follow [the conventions](docs/dev/conventions.md)."} {
			if strings.Count(implementer, "\n"+w+"\n") != 1 {
				t.Errorf("the implementer's text holds %q other than once:\n%s", w, implementer)
			}
		}
		for _, w := range []string{"\n# Agent rules\n", "\n# Testing rules\n"} {
			if strings.Contains(implementer, w) {
				t.Errorf("the implementer's text holds the installed %q", w)
			}
		}
		if !strings.Contains(reviewer, "\n# Our reviewer\n") || strings.Contains(reviewer, "\n# Reviewer\n") ||
			!strings.Contains(reviewer, "Review [the plan](plans/q.md).") || strings.Contains(reviewer, "tier: fast") {
			t.Errorf("the reviewer's text:\n%s", reviewer)
		}
	})
	t.Run("a replaced role page keeps koryph's tier and tools", func(t *testing.T) {
		c.tiers("harnesses = [\"claude\"]\n[claude]\nstandard = \"mid\"\nfast = \"quick\"\n")
		out := c.ok(t, append(env, "koryph", "brief", "reviewer")...)
		c.ok(t, append(env, "koryph", "role", "reviewer")...)
		var agents map[string]agent
		if _, got := started(c); len(got) < 2 || json.Unmarshal([]byte(got[1]), &agents) != nil ||
			agents["koryph-reviewer"].Model != "mid" || agents["koryph-reviewer"].Prompt != out ||
			!slices.Equal(agents["koryph-reviewer"].Tools, []string{"Read", "Grep", "Glob", "Bash"}) ||
			got[len(got)-2] != "--settings" {
			t.Errorf("koryph role reviewer: %q", got)
		}
		c.tiers("harnesses = [\"codex\"]\n")
	})
	c.git("worktree", "add", "-q", "-b", "plan/w", filepath.Join(c.dir, "../w"))
	wt, _ := filepath.EvalSymlinks(filepath.Join(c.dir, "../w"))
	w := &repo{t, wt}
	w.write("docs/dev/testing.md", "# Testing in the worktree\n")
	t.Run("a role started in a linked worktree gets the worktree's replacement", func(t *testing.T) {
		if out := composed(t, w, "implementer"); !strings.Contains(out, "\n# Testing in the worktree\n") ||
			strings.Contains(out, "\n# Our testing\n") {
			t.Errorf("koryph brief implementer in the worktree:\n%s", out)
		}
		if out := composed(t, c, "implementer"); !strings.Contains(out, "\n# Our testing\n") {
			t.Errorf("koryph brief implementer in the clone:\n%s", out)
		}
	})
	w.stage("koryph.toml", "[instructions]\nall = [\"docs/dev/nowhere.md\"]\nplanner = [\"docs/dev/impl.md\"]\n")
	w.git("commit", "-q", "--no-verify", "-m", "test: koryph.toml")
	t.Run("a table on the plan's branch alone changes nothing", func(t *testing.T) {
		if out := composed(t, w, "planner"); !slices.Equal(tagged(out), want["planner"]) {
			t.Errorf("koryph brief planner on plan/w:\n%s", out)
		}
	})
	t.Run("doctor lists each addition and replacement, also for a user with no harness", func(t *testing.T) {
		for _, tiers := range []string{"harnesses = [\"codex\"]\n", ""} {
			c.tiers(tiers)
			lines := "\nok    instructions: all adds docs/dev/conventions.md\nok    instructions: all adds docs/dev/go.md\n" +
				"ok    instructions: implementer adds docs/dev/impl.md\nok    instructions: implementer adds docs/dev/go.md\n" +
				"ok    instructions: .koryph/AGENTS.md is replaced by docs/dev/rules.md\n" +
				"ok    instructions: .koryph/docs/testing.md is replaced by docs/dev/testing.md\n" +
				"ok    instructions: .koryph/roles/reviewer.md is replaced by docs/dev/reviewer.md\n"
			if out := c.healthy(t, env...); !strings.Contains(out, lines) {
				t.Errorf("doctor with %q:\n%s", tiers, out)
			}
		}
		c.tiers("harnesses = [\"codex\"]\n")
	})
	c.write("docs/dev/new.md", "# New\n")
	outside := filepath.Join(filepath.Dir(c.dir), "outside.md")
	c.write("../outside.md", "# Outside\n")
	untracked := " is not a tracked file the checkout reads"
	// A tracked link to a page outside the checkout, and a tracked page whose folder the checkout has replaced by a
	// link to a folder outside.
	c.link("../../../outside.md", "docs/dev/away.md")
	c.git("add", "docs/dev/away.md")
	c.git("commit", "-q", "--no-verify", "-m", "test: links")
	c.onMain("docs/ext/page.md", "# Ext\n")
	c.write("../ext/page.md", "# Outside\n")
	c.remove("docs/ext")
	c.link("../../ext", "docs/ext")
	lost := func(link string) string {
		return "instructions.replace roles/reviewer.md: its Read first: list links to " + link +
			", which is neither installed nor a tracked file the checkout reads"
	}
	for _, bad := range []struct {
		table, entries, listed string
		deleted                bool
	}{
		{"tester = [\"docs/dev/go.md\"]",
			"instructions.tester is not all or a role with a list, or replace with a table", "", false},
		{"all = [\"docs/dev/go.md\", \"docs/dev/new.md\"]", "instructions.all docs/dev/new.md" + untracked,
			"all adds docs/dev/go.md", false},
		{"all = [\"docs/dev/*.md\"]", "instructions.all docs/dev/*.md" + untracked, "", false},
		{"all = [\"" + outside + "\", \"docs/dev/new.md\"]",
			"instructions.all " + outside + untracked + "; instructions.all docs/dev/new.md" + untracked, "", false},
		{"replace = {\"docs/compute.md\" = \"docs/dev/go.md\"}",
			"instructions.replace docs/compute.md is no page a role is composed from",
			"", false},
		{"planner = [\"docs/dev/go.md\"]", "instructions.planner docs/dev/go.md" + untracked, "", true},
		{"replace = {\"roles/reviewer.md\" = \"docs/dev/lost.md\"}",
			lost("docs/dev/go.md") + "; " + lost(".koryph/docs/nope.md") + "; " + lost(".koryph/koryph.mk"), "", true},
		{"all = [\"docs/dev/away.md\"]", "instructions.all docs/dev/away.md" + untracked, "", false},
		{"replace = {\"docs/plans.md\" = \"docs/dev/away.md\"}",
			"instructions.replace docs/plans.md docs/dev/away.md" + untracked, "", false},
		{"all = [\"docs/ext/page.md\"]", "instructions.all docs/ext/page.md" + untracked, "", false},
	} {
		c.onMain("koryph.toml", "[instructions]\n"+bad.table+"\n")
		if bad.deleted {
			if err := os.Remove(filepath.Join(c.dir, "docs/dev/go.md")); err != nil {
				t.Fatal(err)
			}
		}
		why := `refused to use \[instructions\] of koryph\.toml on main: ` + regexp.QuoteMeta(bad.entries) + `\. `
		t.Run("refused, naming "+bad.entries+", and no stand-in starts", func(t *testing.T) {
			for _, command := range []string{"role", "brief"} {
				out, err := c.try(append(env, "koryph", command, "planner")...)
				if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 3 || !regexp.MustCompile(
					`^koryph `+command+`: `+why+
						`Next: restore each page in the checkout, or ask the owner to correct koryph\.toml on main \(you\)\n$`,
				).MatchString(out) {
					t.Errorf("koryph %s planner (%v):\n%s", command, err, out)
				}
				if h, _ := started(c); h != "" {
					t.Errorf("koryph %s planner started %s", command, h)
				}
			}
			out := c.broken(t, `instructions: `+why, env...)
			// Only an entry that passes has a row.
			rows := strings.Count(out, "\nok    instructions: ")
			if bad.listed != "" && (rows != 1 || !strings.Contains(out, "\nok    instructions: "+bad.listed+"\n")) ||
				bad.listed == "" && rows != 0 {
				t.Errorf("doctor does not list only %q beside the failure:\n%s", bad.listed, out)
			}
		})
		c.git("checkout", "--", "docs/dev/go.md")
	}
}

func TestRoleOrcaReviewer(t *testing.T) {
	c, env := roled(t, "harnesses = [\"claude\"]\n[orca]\nreviewer = \"job\"\n")
	c.onMain("plans/q.md", planQ)
	t.Run("with a plan the reviewer runs once: read-only, --print, then the task", func(t *testing.T) {
		c.ok(t, append(env, "koryph", "role", "reviewer", "q")...)
		_, got := started(c)
		var agents map[string]agent
		top, _ := filepath.EvalSymlinks(c.dir)
		sandbox := `{"sandbox":{"allowUnsandboxedCommands":false,"enabled":true,"failIfUnavailable":true,` +
			`"filesystem":{"denyWrite":["` + top + `","` + filepath.Join(top, ".git") + `"]}}}`
		if len(got) != 8 || got[0] != "--agents" || json.Unmarshal([]byte(got[1]), &agents) != nil ||
			!slices.Equal(got[2:7], []string{"--agent", "koryph-reviewer", "--settings", sandbox, "--print"}) ||
			"\n"+got[7] != wantTask("no worktree has it checked out") {
			t.Fatalf("koryph role reviewer q: %q", got)
		}
		if g := agents["koryph-reviewer"]; !slices.Equal(g.Tools, []string{"Read", "Grep", "Glob", "Bash"}) ||
			!slices.Equal(g.DisallowedTools, []string{"Edit", "Write", "NotebookEdit"}) || g.PermissionMode != "dontAsk" {
			t.Errorf("koryph-reviewer: %+v", g)
		}
	})
	t.Run("without a plan the reviewer starts interactive", func(t *testing.T) {
		c.ok(t, append(env, "koryph", "role", "reviewer")...)
		if _, got := started(c); len(got) != 6 || got[0] != "--agents" || slices.Contains(got, "--print") {
			t.Errorf("koryph role reviewer: %q", got)
		}
	})
	t.Run("the supervisor gets no reviewer sub-agent", func(t *testing.T) {
		c.ok(t, append(env, "koryph", "role", "supervisor", "q")...)
		var agents map[string]agent
		if _, got := started(c); len(got) < 2 || got[0] != "--agents" || json.Unmarshal([]byte(got[1]), &agents) != nil ||
			!slices.Equal(slices.Sorted(maps.Keys(agents)), []string{"koryph-implementer", "koryph-supervisor"}) {
			t.Errorf("koryph role supervisor q: %q", got)
		}
	})
	file := filepath.Join(c.dir, "../config/koryph/tiers.toml")
	c.tiers("harnesses = [\"claude\"]\n[orca]\nreviewer = \"agent\"\n")
	t.Run("any other value is refused and starts nothing", func(t *testing.T) {
		out, err := c.try(append(env, "koryph", "role", "reviewer", "q")...)
		want := "koryph role: refused to use " + file + ": orca.reviewer is 'agent'; it takes only \"job\". " +
			"Next: correct it in " + file + " (you)\n"
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 3 || out != want {
			t.Errorf("koryph role reviewer q (%v), not %q:\n%s", err, want, out)
		}
		if h, _ := started(c); h != "" {
			t.Errorf("koryph role reviewer q started %s", h)
		}
	})
}

func TestRoleOrcaPage(t *testing.T) {
	c := doctored(t)
	for _, name := range []string{"orca.md", "orca-steward.md"} {
		t.Run(name+" is installed and each link resolves inside .koryph/", func(t *testing.T) {
			page := c.read(".koryph/docs/" + name)
			links := regexp.MustCompile(`\]\(([^)]*)\)`).FindAllStringSubmatch(page, -1)
			if page == "" || links == nil {
				t.Fatalf(".koryph/docs/%s is missing or has no link:\n%s", name, page)
			}
			for _, m := range links {
				target, heading, _ := strings.Cut(m[1], "#")
				if target == "" {
					target = name // a heading of the page itself
				}
				p := path.Join(".koryph/docs", target)
				linked, err := os.ReadFile(filepath.Join(c.dir, p))
				// A leading slash is a link from the site's root, or with two a link to another host.
				if strings.Contains(m[1], ":") || strings.HasPrefix(target, "/") || !strings.HasPrefix(p, ".koryph/") ||
					err != nil {
					t.Errorf("%s does not resolve inside .koryph/: %v", m[1], err)
				}
				// The anchor GitHub makes of a heading: lowercase, punctuation dropped, spaces as dashes.
				anchor := func(h []string) bool {
					return strings.ReplaceAll(
						regexp.MustCompile(`[^a-z0-9 _-]`).ReplaceAllString(strings.ToLower(h[1]), ""),
						" ",
						"-",
					) ==
						heading
				}
				if heading != "" &&
					!slices.ContainsFunc(regexp.MustCompile(`(?m)^#+ (.*)$`).FindAllStringSubmatch(string(linked), -1), anchor) {
					t.Errorf("%s names no heading of %s", m[1], p)
				}
			}
		})
	}
	t.Run("the supervisor and the steward each link their own Orca page alone", func(t *testing.T) {
		for owner, page := range map[string]string{"supervisor": "docs/orca.md", "steward": "docs/orca-steward.md"} {
			for _, r := range roleNames {
				if links := strings.Contains(c.read(".koryph/roles/"+r+".md"), "](../"+page+")"); links != (r == owner) {
					t.Errorf(".koryph/roles/%s.md links %s: %v", r, page, links)
				}
			}
		}
	})
}

// TestRoleFromSubdirectory runs koryph role from docs/user: the harness starts in the checkout's top, and its exit
// status is the command's.
func TestRoleFromSubdirectory(t *testing.T) {
	c, env := roled(t, "harnesses = [\"codex\"]\n")
	c.write("../stub/codex", "#!/bin/sh\npwd -P >\"$0.dir\"\nexit 7\n")
	cmd := exec.Command("koryph", "role", "implementer")
	cmd.Dir, cmd.Env = filepath.Join(c.dir, "docs", "user"), append(os.Environ(), env...)
	var exit *exec.ExitError
	if out, err := cmd.CombinedOutput(); !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Errorf("koryph role from docs/user: %v, not exit status 7\n%s", err, out)
	}
	if top, _ := filepath.EvalSymlinks(c.dir); strings.TrimSpace(c.read("../stub/codex.dir")) != top {
		t.Errorf("the harness started in %q, not %s", c.read("../stub/codex.dir"), top)
	}
}

func TestRoleOrcaApprovals(t *testing.T) {
	const line = "\nUnder Orca, the user's orca.supervisor_approves is %s: follow rule 12 of .koryph/docs/orca.md.\n"
	for _, row := range []struct{ name, orca, want string }{
		{"absent is on", "enabled = true\n", fmt.Sprintf(line, "on")},
		{"on", "enabled = true\nsupervisor_approves = true\n", fmt.Sprintf(line, "on")},
		{"off", "enabled = true\nsupervisor_approves = false\n", fmt.Sprintf(line, "off")},
		{"Orca not enabled", "", ""},
	} {
		for _, h := range []string{"claude", "codex", "grok"} {
			t.Run(h+": "+row.name, func(t *testing.T) {
				c, env := roled(t, "harnesses = [\""+h+"\"]\n[orca]\n"+row.orca)
				// texts is each role's text as its harness gets it: a Claude Code sub-agent's prompt, else the last
				// argument; brief's output stands for the roles koryph role started no harness for.
				texts := map[string]string{}
				c.ok(t, append(env, "koryph", "role", "supervisor")...)
				name, got := started(c)
				if name != h {
					t.Fatalf("koryph role supervisor started %q, not %s: %q", name, h, got)
				}
				if h == "claude" {
					var agents map[string]agent
					if len(got) < 2 || json.Unmarshal([]byte(got[1]), &agents) != nil {
						t.Fatalf("koryph role supervisor gave Claude Code no agents: %q", got)
					}
					for _, r := range []string{"supervisor", "implementer", "reviewer"} {
						a, ok := agents["koryph-"+r]
						if !ok {
							t.Fatalf("Claude Code got no koryph-%s agent: %q", r, got)
						}
						texts[r] = a.Prompt
					}
				} else {
					texts["supervisor"] = got[len(got)-1]
				}
				for _, r := range roleNames {
					out := c.ok(t, append(env, "koryph", "brief", r)...)
					if text, ok := texts[r]; ok && text != out {
						t.Errorf("koryph brief %s is not what %s got:\n%s", r, h, out)
					}
					texts[r] = out
				}
				for r, text := range texts {
					want := map[bool]string{true: row.want}[r == "supervisor"]
					if want != "" && !strings.HasSuffix(text, "</role>\n"+want) ||
						strings.Contains(text, "orca.supervisor_approves is") != (want != "") {
						t.Errorf("%s's text does not end with %q:\n%s", r, want, text)
					}
				}
			})
		}
	}
}
