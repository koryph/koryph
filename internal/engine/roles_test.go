// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"encoding/json"
	"fmt"
	"io/fs"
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

var roles = []string{"auditor", "designer", "implementer", "planner", "reviewer", "supervisor"}

// roled is a doctored clone with the baseline as its Claude settings, and the environment that puts the user's
// home, configuration and Codex home beside it; tiers, if any, is the user's tiers.toml.
func roled(t *testing.T, tiers string) (*repo, []string) {
	c := doctored(t)
	c.onMain(".claude/settings.json", c.read(".koryph/harness/claude/settings.json"))
	if tiers != "" {
		c.write("../config/koryph/tiers.toml", tiers)
	}
	return c, []string{"HOME=" + filepath.Join(c.dir, "../home"), "XDG_CONFIG_HOME=" + filepath.Join(c.dir, "../config"),
		"CODEX_HOME=" + filepath.Join(c.dir, "../codex")}
}

func description(text string) string {
	var f struct{ Description string }
	front, _, _ := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
	_ = yaml.Unmarshal([]byte(front), &f)
	return f.Description
}

func TestRoles(t *testing.T) {
	c, env := roled(t, "harnesses = [\"claude\"]\n[claude]\nplanning = \"big\"\n")
	outside := func() string { return c.state("../home", "../config", "../codex") }
	before := outside()
	c.ok(t, append(env, "koryph", "enter")...)
	claude := func(role string) string { return c.read(".claude/agents/koryph-" + role + ".md") }
	t.Run(
		"with only claude listed, entering writes the sub-agent files and nothing outside the clone",
		func(t *testing.T) {
			for _, r := range roles {
				page, _ := fs.ReadFile(assets.FS, "roles/"+r+".md")
				if d := description(
					claude(r),
				); d == "" || d != description(string(page)) ||
					!strings.Contains(claude(r), "name: koryph-"+r+"\n") {
					t.Errorf("%s:\n%s", r, claude(r))
				}
				out := c.ok(t, append(env, "koryph", "role", r)...)
				if command, _, sandboxed := strings.Cut(
					out,
					" --settings ",
				); strings.TrimSuffix(command, "\n") != "claude --agent koryph-"+r ||
					sandboxed != (r == "reviewer" || r == "auditor") {
					t.Errorf("koryph role %s:\n%s", r, out)
				}
			}
		},
	)
	t.Run("the reviewer's and auditor's cannot write and the others can", func(t *testing.T) {
		for _, r := range roles {
			readOnly := r == "reviewer" || r == "auditor"
			for _, line := range []string{
				"\ntools: Read, Grep, Glob, Bash\n",
				"\ndisallowedTools: Edit, Write, NotebookEdit\n",
				"\npermissionMode: dontAsk\n",
			} {
				if strings.Contains(claude(r), line) != readOnly {
					t.Errorf("%s:\n%s", r, claude(r))
				}
			}
		}
	})
	t.Run("a tier in the user's file becomes the model and a missing one leaves it out", func(t *testing.T) {
		if !strings.Contains(claude("designer"), "\nmodel: big\n") || strings.Contains(claude("implementer"), "model") {
			t.Errorf("%s\n%s", claude("designer"), claude("implementer"))
		}
	})
	t.Run("a second entry changes nothing", func(t *testing.T) {
		before := c.state(".claude", ".git/info")
		c.ok(t, append(env, "koryph", "enter")...)
		if after := c.state(".claude", ".git/info"); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})
	t.Run("git status stays clean", func(t *testing.T) {
		if out := c.ok(t, "status", "--porcelain", "--untracked-files=all"); out != "" {
			t.Errorf("git status:\n%s", out)
		}
	})
	t.Run("doctor fails when a definition is removed", func(t *testing.T) {
		if out := c.healthy(
			t,
			env...); !strings.Contains(out, "\nok    pointer\nok    harnesses: claude\n"+
			"ok    roles:claude\nok    harness:claude\n") ||
			outside() != before {
			t.Errorf("doctor:\n%s", out)
		}
		_ = os.Remove(filepath.Join(c.dir, ".claude/agents/koryph-planner.md"))
		c.broken(
			t,
			`roles:claude: 1 role definitions are missing or out of date: \.claude/agents/koryph-planner\.md\. `+
				`Next: enter the dev shell \(koryph enter\) \(you\)$`,
			env...)
	})
	t.Run(
		"the reviewer's and auditor's sandbox denies writes to the top and the common git directory, in a worktree too",
		func(t *testing.T) {
			c.git("worktree", "add", "-q", "-b", "plan/w", filepath.Join(c.dir, "../w"))
			top, _ := filepath.EvalSymlinks(c.dir)
			worktree, _ := filepath.EvalSymlinks(filepath.Join(c.dir, "../w"))
			for _, at := range []*repo{{t, top}, {t, worktree}} {
				for _, r := range []string{"reviewer", "auditor"} {
					out := at.ok(t, append(env, "koryph", "role", r)...)
					_, quoted, _ := strings.Cut(out, " --settings '")
					var s struct{ Sandbox map[string]any }
					err := json.Unmarshal([]byte(strings.TrimSuffix(quoted, "'\n")), &s)
					b := s.Sandbox
					deny := fmt.Sprint(map[string]any{"denyWrite": []string{at.dir, filepath.Join(top, ".git")}})
					if err != nil || b["enabled"] != true || b["failIfUnavailable"] != true ||
						b["allowUnsandboxedCommands"] != false ||
						fmt.Sprint(b["filesystem"]) != deny {
						t.Errorf("koryph role %s in %s:\n%s", r, at.dir, out)
					}
				}
			}
		},
	)
	file := filepath.Join(c.dir, "../config/koryph/tiers.toml")
	refused := func(t *testing.T, want string, args ...string) {
		out, err := c.try(append(env, append([]string{"koryph"}, args...)...)...)
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 3 || out != want {
			t.Errorf("koryph %v (%v):\n%s", args, err, out)
		}
	}
	t.Run("an unknown role is refused listing the roles", func(t *testing.T) {
		for _, args := range [][]string{{"role", "tester"}, {"role"}} {
			refused(t, "koryph role: refused to start a role: there is no role '"+strings.Join(args[1:], "")+"'; the roles are "+
				strings.Join(roles, ", ")+". Next: koryph role ROLE (you)\n", args...)
		}
	})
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
	falls := func(t *testing.T, role, names, stdout string, warnings ...string) {
		if out, errs := split(
			t,
			"role",
			role,
		); !strings.HasPrefix(out, stdout) ||
			errs != "koryph role: warning: "+strings.Join(warnings, "\nkoryph role: warning: ")+"\n" {
			t.Errorf("koryph role %s:\n%s\nstderr:\n%s", role, out, errs)
		}
		if out, _ := c.try(
			append(env, "koryph", "doctor")...); !strings.Contains(
			out,
			"\nok    harnesses: "+names+"; "+strings.Join(warnings, "; ")+"\n",
		) {
			t.Errorf("doctor:\n%s", out)
		}
	}
	reviewer := c.ok(t, append(env, "koryph", "role", "reviewer")...)
	c.write("../config/koryph/tiers.toml", "harnesses = [\"claude\"]\n[roles]\nreviewer = \"codex\"\n")
	t.Run("an entry naming an unlisted harness warns and falls back", func(t *testing.T) {
		falls(
			t,
			"reviewer",
			"claude",
			reviewer,
			"roles.reviewer in "+file+" names 'codex', which is not among the known harnesses it lists; reviewer runs in claude",
		)
	})
	c.write(
		"../config/koryph/tiers.toml",
		"harnesses = [\"claude\", \"codex\"]\n[codex]\nstandard = \"o'big\"\n[roles]\nreviewer = \"codex\"\n",
	)
	t.Run(
		"with both and reviewer on codex, koryph role reviewer prints a read-only codex line with its tier's model",
		func(t *testing.T) {
			if out, _ := split(
				t,
				"role",
				"reviewer",
			); out != `codex exec --sandbox read-only --model 'o'\''big' 'Read and follow .koryph/roles/reviewer.md.'`+"\n" {
				t.Errorf("koryph role reviewer:\n%s", out)
			}
		},
	)
	t.Run(
		"with two harnesses and no entry the role runs in the first with the warning, "+
			"and its command is the only line on standard output",
		func(t *testing.T) {
			falls(
				t,
				"implementer",
				"claude, codex",
				"claude --agent koryph-implementer\n",
				file+" lists several harnesses and sets no roles.auditor, roles.designer, roles.implementer, "+
					"roles.planner, roles.supervisor; those roles run in claude",
			)
		},
	)
	c.write(
		"../config/koryph/tiers.toml",
		"harnesses = [\"claude\", \"codex\"]\n[cdoex]\nstandard = \"mid\"\n[roles]\nreveiwer = \"codex\"\n",
	)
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
	c.write(
		"../config/koryph/tiers.toml",
		"harnesses = [\"claude\", \"gork\"]\n[gork]\nstandard = \"mid\"\n[roles]\nreviewer = \"gork\"\n",
	)
	t.Run(
		"a listed name koryph does not know warns, a role entry naming it falls back, "+
			"and a table named after it is not refused",
		func(t *testing.T) {
			falls(
				t,
				"reviewer",
				"claude",
				reviewer,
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
	c.write("../config/koryph/tiers.toml", "harnesses = [\"claude\"]\n[claude]\nstandard = \"mid\"\nreviewer = \"big\"\n")
	c.ok(t, append(env, "koryph", "enter")...)
	t.Run(
		"one harness with a model of its own for the reviewer and a named one for the implementer gives model",
		func(t *testing.T) {
			level(t, "ok    review: model (implementer claude mid, reviewer claude big)")
			if !strings.Contains(claude("reviewer"), "\nmodel: big\n") ||
				!strings.Contains(claude("implementer"), "\nmodel: mid\n") {
				t.Errorf("%s\n%s", claude("reviewer"), claude("implementer"))
			}
		},
	)
	c.write("../config/koryph/tiers.toml", "harnesses = [\"claude\"]\n[claude]\nstandard = \"mid\"\nreviewer = \"mid\"\n")
	t.Run(
		"the same model gives session",
		func(t *testing.T) { level(t, "ok    review: session (implementer claude mid, reviewer claude mid)") },
	)
	c.write("../config/koryph/tiers.toml", "harnesses = [\"claude\"]\n[claude]\nreviewer = \"big\"\n")
	t.Run(
		"no model named for the implementer gives session",
		func(t *testing.T) { level(t, "ok    review: session (implementer claude, reviewer claude big)") },
	)
	c.write("../config/koryph/tiers.toml", "harnesses = [\"claude\"]\n[claude]\nimplementer = \"mid\"\n")
	t.Run(
		"no model named for the reviewer gives session",
		func(t *testing.T) { level(t, "ok    review: session (implementer claude mid, reviewer claude)") },
	)
	c.write(
		"../config/koryph/tiers.toml",
		"harnesses = [\"claude\", \"codex\"]\n[codex]\nreviewer = \"big\"\n"+
			"[roles]\nimplementer = \"claude\"\nreviewer = \"codex\"\n",
	)
	t.Run(
		"the reviewer in another harness gives harness",
		func(t *testing.T) { level(t, "ok    review: harness (implementer claude, reviewer codex big)") },
	)
	c.write(
		"../config/koryph/tiers.toml",
		"harnesses = [\"claude\", \"grok\"]\n[roles]\nimplementer = \"claude\"\nreviewer = \"grok\"\n",
	)
	t.Run(
		"the reviewer in grok and the implementer in claude give harness",
		func(t *testing.T) { level(t, "ok    review: harness (implementer claude, reviewer grok)") },
	)
	c.write("../config/koryph/tiers.toml", "harnesses = [\"claude\"]\n[claude]\nstandrad = \"mid\"\n")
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
	t.Run(
		"with only codex listed, every role's command is a codex exec line and no file is written; "+
			"a model of its own for the reviewer gives model",
		func(t *testing.T) {
			before := outside()
			c.ok(t, append(env, "koryph", "enter")...)
			for _, r := range roles {
				if out := c.ok(
					t,
					append(env, "koryph", "role", r)...); !strings.HasPrefix(out, "codex exec --sandbox ") ||
					strings.Count(out, "\n") != 1 {
					t.Errorf("koryph role %s:\n%s", r, out)
				}
			}
			if out := c.ok(
				t,
				append(
					env,
					"koryph",
					"role",
					"implementer",
				)...); out != "codex exec --sandbox workspace-write --model 'mid' "+
				"'Read and follow .koryph/roles/implementer.md.'\n" {
				t.Errorf("koryph role implementer:\n%s", out)
			}
			if out := c.ok(
				t,
				append(
					env,
					"koryph",
					"role",
					"reviewer",
				)...); out != "codex exec --sandbox read-only --model 'big' 'Read and follow .koryph/roles/reviewer.md.'\n" {
				t.Errorf("koryph role reviewer:\n%s", out)
			}
			if out := c.healthy(
				t,
				env...); !strings.Contains(out, "\nok    harnesses: codex\n"+
				"ok    review: model (implementer codex mid, reviewer codex big)\nowner signing-key") ||
				outside() != before ||
				c.read(".claude/agents/koryph-reviewer.md") != "" {
				t.Errorf("doctor:\n%s", out)
			}
		},
	)

	c, env = roled(t, "harnesses = [\"grok\"]\n[grok]\nstandard = \"mid\"\nreviewer = \"o'big\"\n")
	t.Run(
		"with only grok listed every role's command is a grok line with the sandbox its writing allows, "+
			"a role's own model reaches it, and no file is written",
		func(t *testing.T) {
			before := outside()
			c.ok(t, append(env, "koryph", "enter")...)
			for _, r := range roles {
				sandbox, model := map[bool]string{false: "read-only", true: "workspace"}[r != "reviewer" && r != "auditor"],
					map[string]string{"implementer": " --model 'mid'", "reviewer": ` --model 'o'\''big'`}[r]
				if out := c.ok(
					t,
					append(
						env,
						"koryph",
						"role",
						r,
					)...); out != "grok --sandbox "+sandbox+model+" --single 'Read and follow .koryph/roles/"+r+".md.'\n" {
					t.Errorf("koryph role %s:\n%s", r, out)
				}
			}
			if outside() != before || c.state(".grok") != "" || c.read(".claude/agents/koryph-reviewer.md") != "" {
				t.Errorf("beside the clone:\n%s", outside())
			}
		},
	)

	c, env = roled(t, "")
	t.Run("with no harness listed nothing is written and doctor skips the role and harness checks", func(t *testing.T) {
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
		) + ", so no role or harness check runs\nok    review: session\nowner signing-key"
		if out := c.healthy(t, env...); !strings.Contains(out, want) {
			t.Errorf("doctor:\n%s", out)
		}
		refused(t, "koryph role: refused to start planner: the user lists no known harness. Next: set harnesses in "+
			filepath.Join(c.dir, "../config/koryph/tiers.toml")+" (you)\n", "role", "planner")
	})
	c.write("../config/koryph/tiers.toml", "harnesses = [\"gork\"]\n")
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
		if len(pages) != len(roles) {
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
	t.Run("each role page lists what it reads between its opening sentence and its own instructions", func(t *testing.T) {
		reads := map[string][]string{
			"designer": {"specs.md"}, "planner": {"plans.md"}, "implementer": {"review.md", "testing.md"},
			"reviewer": {"review.md", "testing.md"}, "auditor": {"review.md"}, "supervisor": {"workflow.md", "review.md"},
		}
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
