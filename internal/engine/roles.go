// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
	"go.yaml.in/yaml/v3"
)

// settings is the user's tiers.toml: the harnesses they have, the model each tier means in each, and the harness that runs a role.
type settings struct {
	Harnesses     []string
	Claude, Codex map[string]string
	Roles         map[string]string
	file          string
}

func userSettings() settings {
	s := settings{file: filepath.Join(cmp.Or(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(os.Getenv("HOME"), ".config")), "koryph", "tiers.toml")}
	meta, err := toml.DecodeFile(s.file, &s)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		fail("%s does not parse", s.file)
	}
	var unread []string
	for _, k := range meta.Undecoded() {
		unread = append(unread, k.String())
	}
	for r := range s.Roles {
		if _, ok := rolePages()[r]; !ok {
			unread = append(unread, "roles."+r)
		}
	}
	if slices.Sort(unread); unread != nil {
		refuse("to use "+s.file, "it has keys koryph does not read: "+strings.Join(unread, ", "), "correct them in "+s.file, "you")
	}
	for _, h := range s.Harnesses {
		if h != "claude" && h != "codex" {
			refuse("to use "+s.file, "harnesses names '"+h+"'; koryph knows claude and codex", "correct harnesses in "+s.file, "you")
		}
	}
	return s
}

func (s settings) harness(role string) string {
	h, set := s.Roles[role]
	switch {
	case set && !slices.Contains(s.Harnesses, h):
		refuse("to start "+role, "roles."+role+" in "+s.file+" names '"+h+"', which harnesses there does not list", "correct roles."+role+" in "+s.file, "you")
	case set:
		return h
	case len(s.Harnesses) == 1:
		return s.Harnesses[0]
	case len(s.Harnesses) == 0:
		refuse("to start "+role, "the user lists no harness", "set harnesses in "+s.file, "you")
	}
	refuse("to start "+role, "the user lists several harnesses and no roles."+role, "set roles."+role+" in "+s.file, "you")
	return ""
}

type rolePage struct {
	Description, Tier string
	Write             bool
}

func rolePages() map[string]rolePage {
	roles := map[string]rolePage{}
	pages, _ := fs.Glob(Assets, "roles/*.md")
	for _, page := range pages {
		text, _ := fs.ReadFile(Assets, page)
		var r rolePage
		front, _, _ := strings.Cut(strings.TrimPrefix(string(text), "---\n"), "\n---\n")
		if yaml.Unmarshal([]byte(front), &r) != nil || r.Description == "" || !slices.Contains([]string{"planning", "standard", "fast"}, r.Tier) {
			fail("%s has no description or no tier planning, standard or fast in its front matter", page)
		}
		roles[strings.TrimSuffix(path.Base(page), ".md")] = r
	}
	return roles
}

// definitions maps each file a harness of the user's loads for a role, relative to the top, to its content: Claude's sub-agents.
func definitions(tiers map[string]string) map[string]string {
	defs := map[string]string{}
	for role, r := range rolePages() {
		a := struct {
			Name        string `yaml:"name"`
			Description string `yaml:"description"`
			Model       string `yaml:"model,omitempty"`
			Tools       string `yaml:"tools,omitempty"`
			Disallowed  string `yaml:"disallowedTools,omitempty"`
			Mode        string `yaml:"permissionMode,omitempty"`
		}{Name: "koryph-" + role, Description: r.Description, Model: tiers[r.Tier]}
		if !r.Write {
			a.Tools, a.Disallowed, a.Mode = "Read, Grep, Glob, Bash", "Edit, Write, NotebookEdit", "dontAsk"
		}
		front, _ := yaml.Marshal(a)
		defs[".claude/agents/koryph-"+role+".md"] = "---\n" + string(front) + "---\n\nRead and follow `.koryph/roles/" + role + ".md`.\n"
	}
	return defs
}

func role(args []string) {
	roles := rolePages()
	// Joined, a missing or extra argument is refused as a role.
	name := strings.Join(args, " ")
	r, ok := roles[name]
	if !ok {
		refuse("to start a role", "there is no role '"+name+"'; the roles are "+strings.Join(slices.Sorted(maps.Keys(roles)), ", "), "koryph role ROLE", "you")
	}
	s := userSettings()
	if s.harness(name) == "claude" {
		fmt.Println("claude --agent koryph-" + name)
		return
	}
	// Single quotes keep the line one shell word per argument when pasted.
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
	line := "codex exec --sandbox " + map[bool]string{false: "read-only", true: "workspace-write"}[r.Write]
	if m := s.Codex[r.Tier]; m != "" {
		line += " --model " + quote(m)
	}
	fmt.Println(line + " " + quote("Read and follow .koryph/roles/"+name+".md."))
}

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
