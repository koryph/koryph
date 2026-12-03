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
	pages := rolePages()
	for table, keys := range map[string]map[string]string{"roles": s.Roles, "claude": s.Claude, "codex": s.Codex} {
		for k := range keys {
			if _, role := pages[k]; !role && (table == "roles" || !slices.Contains(tiers, k)) {
				unread = append(unread, table+"."+k)
			}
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
	for _, r := range slices.Sorted(maps.Keys(s.Roles)) {
		if !slices.Contains(s.Harnesses, s.Roles[r]) {
			refuse("to use "+s.file, "roles."+r+" names '"+s.Roles[r]+"', which harnesses there does not list", "correct roles."+r+" in "+s.file, "you")
		}
	}
	return s
}

// find is the harness that runs role, or why the user's settings name none and what to set.
func (s settings) find(role string) (h, why, next string) {
	h, set := s.Roles[role]
	switch {
	case set:
		return h, "", ""
	case len(s.Harnesses) == 1:
		return s.Harnesses[0], "", ""
	case len(s.Harnesses) == 0:
		return "", "the user lists no harness", "set harnesses in " + s.file
	}
	return "", "the user lists several harnesses and no roles." + role, "set roles." + role + " in " + s.file
}

func (s settings) harness(role string) string {
	h, why, next := s.find(role)
	if why != "" {
		refuse("to start "+role, why, next, "you")
	}
	return h
}

// model is role's model in harness h: its own, else its tier's.
func (s settings) model(h, role string) string {
	m := map[string]map[string]string{"claude": s.Claude, "codex": s.Codex}[h]
	return cmp.Or(m[role], m[rolePages()[role].Tier])
}

// levels are a review's independence, weakest first.
var levels = []string{"session", "model", "harness"}

// independence is the level the user's settings give a review, the line that states it, and the
// next step for a role they give no harness.
func (s settings) independence() (level int, line, next string) {
	hi, _, nextI := s.find("implementer")
	hr, _, nextR := s.find("reviewer")
	mi, mr := s.model(hi, "implementer"), s.model(hr, "reviewer")
	switch {
	case hi == "" || hr == "":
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
	if line = levels[level]; known != nil {
		line += " (" + strings.Join(known, ", ") + ")"
	}
	return level, printable(line, ""), cmp.Or(nextI, nextR)
}

// requireIndependence refuses what below the project's floor and returns the line.
func requireIndependence(what string, c config, s settings) string {
	level, line, next := s.independence()
	if floor := c.Review.Independence; level < slices.Index(levels, floor) {
		lack := map[string]string{"harness": "another harness for the reviewer", "model": "a model of its own for the reviewer beside a named one for the implementer"}[floor]
		refuse(what, "the settings reach "+line+", below review.independence "+floor+" on "+mainBranch(), cmp.Or(next, "set "+lack+" in "+s.file), "you")
	}
	return line
}

var tiers = []string{"planning", "standard", "fast"}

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
		if yaml.Unmarshal([]byte(front), &r) != nil || r.Description == "" || !slices.Contains(tiers, r.Tier) {
			fail("%s has no description or no tier planning, standard or fast in its front matter", page)
		}
		roles[strings.TrimSuffix(path.Base(page), ".md")] = r
	}
	return roles
}

// definitions maps each file a harness of the user's loads for a role, relative to the top, to its content: Claude's sub-agents.
func definitions(s settings) map[string]string {
	defs := map[string]string{}
	for role, r := range rolePages() {
		a := struct {
			Name        string `yaml:"name"`
			Description string `yaml:"description"`
			Model       string `yaml:"model,omitempty"`
			Tools       string `yaml:"tools,omitempty"`
			Disallowed  string `yaml:"disallowedTools,omitempty"`
			Mode        string `yaml:"permissionMode,omitempty"`
		}{Name: "koryph-" + role, Description: r.Description, Model: s.model("claude", role)}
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
	if m := s.model("codex", name); m != "" {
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
