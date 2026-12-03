// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/koryph/koryph/assets"
	"go.yaml.in/yaml/v3"
)

var roles = []string{"auditor", "designer", "implementer", "planner", "reviewer", "supervisor"}

// roled is a doctored clone whose koryph.toml on main lists harnesses, with the baseline as its
// Claude settings, and the environment that puts the user's home, configuration and Codex home in
// directories beside the clone.
func roled(t *testing.T, harnesses string) (*repo, []string) {
	c := doctored(t)
	if harnesses != "" {
		c.onMain("koryph.toml", "[koryph]\nharnesses = ["+harnesses+"]\n")
		c.onMain(".claude/settings.json", c.read(".koryph/harness/claude/settings.json"))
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
	c, env := roled(t, `"claude", "codex"`)
	c.write("../config/koryph/tiers.toml", "[claude]\nplanning = \"big\"\n[codex]\nstandard = \"mid\"\n")
	c.ok(t, append(env, "koryph", "enter")...)
	claude := func(role string) string { return c.read(".claude/agents/koryph-" + role + ".md") }
	codex := func(role string) string { return c.read("../codex/koryph-" + role + ".config.toml") }
	t.Run("with both harnesses listed the entry writes six definitions for each", func(t *testing.T) {
		agents, _ := os.ReadDir(filepath.Join(c.dir, ".claude/agents"))
		profiles, _ := os.ReadDir(filepath.Join(c.dir, "../codex"))
		if len(agents) != 6 || len(profiles) != 6 {
			t.Errorf("%d Claude and %d Codex definitions", len(agents), len(profiles))
		}
		for _, r := range roles {
			page, _ := fs.ReadFile(assets.FS, "roles/"+r+".md")
			if d := description(claude(r)); d == "" || d != description(string(page)) || !strings.Contains(claude(r), "name: koryph-"+r+"\n") ||
				!strings.Contains(codex(r), "in .koryph/roles/"+r+".md\n") {
				t.Errorf("%s:\n%s\n%s", r, claude(r), codex(r))
			}
		}
	})
	t.Run("the reviewer's and auditor's cannot write and the others can", func(t *testing.T) {
		for _, r := range roles {
			readOnly := r == "reviewer" || r == "auditor"
			for _, line := range []string{"\ntools: Read, Grep, Glob, Bash\n", "\ndisallowedTools: Edit, Write, NotebookEdit\n", "\npermissionMode: dontAsk\n"} {
				if strings.Contains(claude(r), line) != readOnly {
					t.Errorf("%s:\n%s", r, claude(r))
				}
			}
			if sandbox := map[bool]string{true: "read-only", false: "workspace-write"}[readOnly]; !strings.Contains(codex(r), "\napproval_policy = \"never\"\nsandbox_mode = \""+sandbox+"\"\n") {
				t.Errorf("%s:\n%s", r, codex(r))
			}
		}
	})
	t.Run("a tier in the user's file becomes the model and a missing one leaves it out", func(t *testing.T) {
		if !strings.Contains(claude("designer"), "\nmodel: big\n") || strings.Contains(claude("implementer"), "model") ||
			!strings.Contains(codex("implementer"), "\nmodel = \"mid\"\n") || strings.Contains(codex("designer"), "model") {
			t.Errorf("%s\n%s\n%s\n%s", claude("designer"), claude("implementer"), codex("implementer"), codex("designer"))
		}
	})
	t.Run("a second entry changes nothing", func(t *testing.T) {
		before := c.state(".claude", ".git/info", "../codex")
		c.ok(t, append(env, "koryph", "enter")...)
		if after := c.state(".claude", ".git/info", "../codex"); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})
	t.Run("git status stays clean", func(t *testing.T) {
		if out := c.ok(t, "status", "--porcelain", "--untracked-files=all"); out != "" {
			t.Errorf("git status:\n%s", out)
		}
	})
	t.Run("doctor fails when a definition is removed", func(t *testing.T) {
		if out := c.healthy(t, env...); !strings.Contains(out, "\nok    pointer\nok    roles:claude\nok    roles:codex\n") {
			t.Errorf("doctor:\n%s", out)
		}
		_ = os.Remove(filepath.Join(c.dir, ".claude/agents/koryph-planner.md"))
		c.broken(t, `roles:claude: 1 role definitions are missing or out of date: \.claude/agents/koryph-planner\.md\. Next: enter the dev shell \(koryph enter\) \(you\)$`, env...)
	})

	c, env = roled(t, `"claude", "grok"`)
	t.Run("an unknown harness name is refused", func(t *testing.T) {
		if out := c.ok(t, append(env, "koryph", "enter")...); out != "koryph enter: refused to use koryph.toml: koryph.harnesses on main names 'grok'; "+
			"koryph writes roles for claude and codex. Next: ask the owner to correct koryph.toml on main (owner)\n" {
			t.Errorf("enter:\n%s", out)
		}
		c.broken(t, `config: refused to use koryph\.toml: koryph\.harnesses on main names 'grok'`, env...)
	})

	c, env = roled(t, "")
	t.Run("with no harness listed nothing is written", func(t *testing.T) {
		c.ok(t, append(env, "koryph", "enter")...)
		beside, _ := os.ReadDir(filepath.Dir(c.dir))
		if _, err := os.Stat(filepath.Join(c.dir, ".claude")); err == nil || len(beside) != 1 || strings.Contains(c.read(".git/info/exclude"), ".claude") {
			t.Errorf("%d entries beside the clone; .claude: %v", len(beside), err)
		}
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
				target, _, _ := strings.Cut(m[1], "#")
				if _, err := fs.Stat(assets.FS, path.Join("roles", target)); err != nil {
					t.Errorf("%s: %s does not resolve: %v", page, m[1], err)
				}
			}
		}
	})
}
