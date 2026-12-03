// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
	"go.yaml.in/yaml/v3"
)

// definitions is every role definition koryph writes for harnesses, path to content. A Claude
// path is relative to the working tree's top, where loadConfig runs every command.
func definitions(harnesses []string) map[string]string {
	defs := map[string]string{}
	if len(harnesses) == 0 {
		return defs
	}
	home := os.Getenv("HOME")
	var tiers map[string]map[string]string
	file := filepath.Join(cmp.Or(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(home, ".config")), "koryph", "tiers.toml")
	if text, err := os.ReadFile(file); err == nil {
		if _, err := toml.Decode(string(text), &tiers); err != nil {
			fail("%s does not parse", file)
		}
	}
	pages, _ := fs.Glob(Assets, "roles/*.md")
	for _, page := range pages {
		role := strings.TrimSuffix(path.Base(page), ".md")
		text, _ := fs.ReadFile(Assets, page)
		var r struct {
			Description, Tier string
			Write             bool
		}
		front, _, _ := strings.Cut(strings.TrimPrefix(string(text), "---\n"), "\n---\n")
		if yaml.Unmarshal([]byte(front), &r) != nil || r.Description == "" || !slices.Contains([]string{"planning", "standard", "fast"}, r.Tier) {
			fail("%s has no description or no tier planning, standard or fast in its front matter", page)
		}
		for _, h := range harnesses {
			model := tiers[h][r.Tier]
			if h == "claude" {
				d := "---\nname: koryph-" + role + "\ndescription: " + r.Description + "\n"
				if model != "" {
					d += "model: " + model + "\n"
				}
				if !r.Write {
					d += "tools: Read, Grep, Glob, Bash\ndisallowedTools: Edit, Write, NotebookEdit\npermissionMode: dontAsk\n"
				}
				defs[".claude/agents/koryph-"+role+".md"] = d + "---\n\nRead and follow `.koryph/roles/" + role + ".md`.\n"
				continue
			}
			d := "# Written by koryph; the role's rules are in .koryph/roles/" + role + ".md\napproval_policy = \"never\"\n"
			d += "sandbox_mode = " + map[bool]string{false: `"read-only"`, true: `"workspace-write"`}[r.Write] + "\n"
			if model != "" {
				d += fmt.Sprintf("model = %q\n", model)
			}
			defs[filepath.Join(cmp.Or(os.Getenv("CODEX_HOME"), filepath.Join(home, ".codex")), "koryph-"+role+".config.toml")] = d
		}
	}
	return defs
}

// outdated lists, sorted, the paths in defs whose file is missing or differs.
func outdated(defs map[string]string) []string {
	var paths []string
	for p, want := range defs {
		if b, err := os.ReadFile(p); err != nil || string(b) != want {
			paths = append(paths, p)
		}
	}
	slices.Sort(paths)
	return paths
}
