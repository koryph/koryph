// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"encoding/json"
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

// settings is the user's tiers.toml: the harnesses they have, the model each tier means in each, the harness that runs
// each role (the first known listed one when its own is not), and the warnings for what was left out.
type settings struct {
	Harnesses           []string
	Claude, Codex, Grok map[string]string
	Roles               map[string]string
	file                string
	warnings            []string
}

func userSettings() settings {
	s := settings{
		file: filepath.Join(
			cmp.Or(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(os.Getenv("HOME"), ".config")),
			"koryph",
			"tiers.toml",
		),
	}
	meta, err := toml.DecodeFile(s.file, &s)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		fail("%s does not parse", s.file)
	}
	known, listed := []string{"claude", "codex", "grok"}, s.Harnesses
	var unread []string
	for _, k := range meta.Undecoded() {
		// A table named after a listed harness koryph does not know belongs to that harness, which is left out.
		if !slices.Contains(listed, k[0]) {
			unread = append(unread, k.String())
		}
	}
	pages := rolePages()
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
		refuse(
			"to use "+s.file,
			"it has keys koryph does not read: "+strings.Join(unread, ", "),
			"correct them in "+s.file,
			"you",
		)
	}
	s.Harnesses = slices.DeleteFunc(slices.Clone(listed), func(h string) bool { return !slices.Contains(known, h) })
	for _, h := range listed {
		if !slices.Contains(known, h) {
			s.warnings = append(
				s.warnings,
				"harnesses in "+s.file+" names '"+h+"', which koryph does not know (claude, codex, grok); it uses "+cmp.Or(
					strings.Join(s.Harnesses, ", "),
					"none",
				),
			)
		}
	}
	if len(s.Harnesses) == 0 {
		return settings{file: s.file, warnings: s.warnings}
	}
	resolved, unset := map[string]string{}, []string{}
	for _, r := range slices.Sorted(maps.Keys(pages)) {
		h, set := s.Roles[r]
		if !slices.Contains(s.Harnesses, h) {
			if set {
				s.warnings = append(
					s.warnings,
					"roles."+r+" in "+s.file+" names '"+h+"', which is not among the known harnesses it lists; "+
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
		s.warnings = append(
			s.warnings,
			s.file+" lists several harnesses and sets no "+strings.Join(unset, ", ")+"; those roles run in "+s.Harnesses[0],
		)
	}
	s.Roles = resolved
	return s
}

// model is role's model in harness h: its own, else its tier's.
func (s settings) model(h, role string) string {
	m := map[string]map[string]string{"claude": s.Claude, "codex": s.Codex, "grok": s.Grok}[h]
	return cmp.Or(m[role], m[rolePages()[role].Tier])
}

// levels are a review's independence, weakest first.
var levels = []string{"session", "model", "harness"}

// independence is the level the user's settings give a review, the line that states it, and the
// next step when they give no harness.
func (s settings) independence() (level int, line, next string) {
	hi, hr := s.Roles["implementer"], s.Roles["reviewer"]
	mi, mr := s.model(hi, "implementer"), s.model(hr, "reviewer")
	switch {
	case hi == "":
		next = "set harnesses in " + s.file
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
	return level, printable(line, ""), next
}

// requireIndependence refuses what below the project's floor and returns the line.
func requireIndependence(what string, c config, s settings) string {
	level, line, next := s.independence()
	if floor := c.Review.Independence; level < slices.Index(levels, floor) {
		lack := map[string]string{
			"harness": "another harness for the reviewer",
			"model":   "a model of its own for the reviewer beside a named one for the implementer",
		}[floor]
		refuse(
			what,
			"the settings reach "+line+", below review.independence "+floor+" on "+mainBranch(),
			cmp.Or(next, "set "+lack+" in "+s.file),
			"you",
		)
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

// definitions maps each file a harness of the user's loads for a role, relative to the top, to its
// content: Claude's sub-agents.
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
		defs[".claude/agents/koryph-"+role+".md"] = "---\n" + string(
			front,
		) + "---\n\nRead and follow `.koryph/roles/" + role + ".md`.\n"
	}
	return defs
}

func role(args []string) {
	roles := rolePages()
	// Joined, a missing or extra argument is refused as a role.
	name := strings.Join(args, " ")
	r, ok := roles[name]
	if !ok {
		refuse(
			"to start a role",
			"there is no role '"+name+"'; the roles are "+strings.Join(slices.Sorted(maps.Keys(roles)), ", "),
			"koryph role ROLE",
			"you",
		)
	}
	s := userSettings()
	for _, w := range s.warnings {
		fmt.Fprintln(os.Stderr, "koryph role: warning: "+w)
	}
	if len(s.Harnesses) == 0 {
		refuse("to start "+name, "the user lists no known harness", "set harnesses in "+s.file, "you")
	}
	h := s.Roles[name]
	// Single quotes keep the line one shell word per argument when pasted.
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
	if h == "claude" {
		line := "claude --agent koryph-" + name
		if !r.Write {
			// The session's sandbox keeps the shell from writing to the clone or committing; it needs absolute paths.
			deny := map[string]any{"denyWrite": []string{strings.TrimSpace(must("rev-parse", "--show-toplevel")), commonDir("")}}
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
			line += " --settings " + quote(string(sandbox))
		}
		fmt.Println(line)
		return
	}
	// Each harness's command, its writing sandbox and what precedes the prompt.
	cmd := map[string][3]string{
		"codex": {"codex exec", "workspace-write", ""},
		"grok":  {"grok", "workspace", " --single"},
	}[h]
	line := cmd[0] + " --sandbox " + map[bool]string{false: "read-only", true: cmd[1]}[r.Write]
	if m := s.model(h, name); m != "" {
		line += " --model " + quote(m)
	}
	fmt.Println(line + cmd[2] + " " + quote("Read and follow .koryph/roles/"+name+".md."))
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
