// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"errors"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

var mainName, mainFrom string

func mainBranch() string {
	if mainName == "" {
		mainName, mainFrom = "main", "the default"
		if out, code := git("config", "--local", "--get", "koryph.main"); code == 0 {
			mainName, mainFrom = strings.TrimSpace(out), "koryph.main in the clone's git config"
		} else if out, code := git("symbolic-ref", "-q", "--short", "refs/remotes/origin/HEAD"); code == 0 {
			mainName, mainFrom = strings.TrimPrefix(strings.TrimSpace(out), "origin/"), "origin/HEAD"
		}
	}
	return mainName
}

// Policy is read from the main branch by its full name: a tag of that name must not stand in.
func mainRef() string { return "refs/heads/" + mainBranch() }

// mainID is main's commit, set once by loadConfig so a run reads one revision; empty without main.
// The pre-push check sets it to a done commit's Base: while it checks that commit's signature.
var mainID string

// onMain returns path as committed on main, and whether it is there. Without main it is absent;
// with main, a failed lookup or read stops the command instead of reading as absent.
func onMain(path string) (string, bool) {
	if mainID == "" || must("ls-tree", mainID, "--", path) == "" {
		return "", false
	}
	return must("show", mainID+":"+path), true
}

// eps absorbs float error: a decimal setting times a whole size can land just under the whole
// number it means.
const eps = 1e-9

// config is koryph.toml as committed on main, so a branch or an uncommitted edit cannot change
// a setting.
type config struct {
	Workflow struct {
		DirectOnMain []string `toml:"direct_on_main"`
	}
	Commit struct {
		Types      []string
		Scopes     []string
		SubjectMax int `toml:"subject_max"`
	}
	// Each step's setting: owner, or delegate to let a key in trust/delegates sign it.
	Autonomy map[string]string
	Doctor   struct {
		Skip []skip
	}
	Harness struct {
		Waive []waiver
	}
	Skill struct {
		Allow []struct {
			Name, Reason string
			May          []string
		}
	}
	// The least independence a review must reach: one of levels.
	Review struct {
		Independence string
	}
	Refinement struct {
		SizeCap   float64 `toml:"size_cap"`
		FixCycles int     `toml:"fix_cycles"`
		// The product total past which doctor and the review card warn; 0 is no ceiling.
		Ceiling int
		// Globs of paths whose lines are uncounted, tests or docs; any other path is product code.
		Uncounted, Tests, Docs []string
	}
	// The most characters koryph lint allows on a line of product or test code.
	Lint struct {
		Width int
	}
	Tool []projectTool
	// all, each role's name and replace, which projectPages reads.
	Instructions map[string]any
	// The installed guides no plan's files load (specs/language-guides.md F24).
	Guides struct {
		Off []string
	}
}

type skip struct{ Check, Reason string }

type waiver struct{ Harness, Rule, Reason string }

func configRefuse(why string) {
	refuse("to use koryph.toml", why, "ask the owner to correct koryph.toml on "+mainBranch(), "owner")
}

// loadConfig reads koryph.toml from main. No file is the defaults; no main is the defaults only
// before the first commit, so a clone without main cannot fall back to them.
func loadConfig() config {
	// git reads paths from where it runs, so every command runs from the top (a NOTE is made absolute first).
	if top, code := git("rev-parse", "--show-toplevel"); code == 0 {
		if err := os.Chdir(strings.TrimSpace(top)); err != nil {
			fail("cannot change to the repository's top: %v", err)
		}
	}
	id, code := git("rev-parse", "-q", "--verify", mainRef()+"^{commit}")
	if mainID = strings.TrimSpace(id); code != 0 {
		if _, code := git("rev-parse", "-q", "--verify", "HEAD"); code == 0 {
			refuse("to read koryph.toml", "there is no branch "+mainBranch()+" to read it from",
				"create it from origin's (git branch "+mainBranch()+" origin/"+mainBranch()+")", "you")
		}
	}
	c, meta := policy()
	// Only main's own policy is refused for a key koryph does not know: a done commit's Base: keeps
	// the keys the koryph of its merge ignored.
	var unknown []string
	for _, k := range meta.Undecoded() {
		// A table under [instructions] decodes into a map the decoder counts as unread; projectPages names its keys.
		if k[0] != "instructions" {
			unknown = append(unknown, "unknown key "+k.String())
		}
	}
	// A map takes any key, so the decoder cannot tell an unknown step from a known one.
	for step := range c.Autonomy {
		if !slices.Contains([]string{"approve", "merge", "push"}, step) {
			unknown = append(unknown, "unknown key autonomy."+step)
		}
	}
	if slices.Sort(unknown); unknown != nil {
		configRefuse(strings.Join(unknown, ", "))
	}
	return c
}

// policy is koryph.toml as main has it at mainID, checked but for unknown keys, with the
// decoding's metadata; the defaults without the file.
func policy() (config, toml.MetaData) {
	var c config
	c.Workflow.DirectOnMain = []string{"specs/*", "plans/*", "docs/*"}
	c.Commit.Types = strings.Fields("feat fix docs style refactor perf test build ci chore revert")
	c.Commit.SubjectMax = 72
	c.Autonomy = map[string]string{"approve": "owner", "merge": "owner", "push": "owner"}
	c.Review.Independence = "session"
	r := &c.Refinement
	r.SizeCap, r.FixCycles, r.Docs = 2, 3, []string{"*.md"}
	c.Lint.Width = 120
	text, ok := onMain("koryph.toml")
	if !ok {
		return c, toml.MetaData{}
	}
	// Decoding replaces the defaults only when the key is set; an empty list is a value.
	meta, err := toml.Decode(text, &c)
	if errors.As(err, new(toml.ParseError)) {
		fail("koryph.toml on %s does not parse", mainBranch())
	} else if err != nil {
		// A value of the wrong type; the message names the key.
		configRefuse(strings.TrimPrefix(err.Error(), "toml: "))
	}
	for _, g := range c.Workflow.DirectOnMain {
		if g == "" || strings.Contains(g, "\n") {
			configRefuse("every item of workflow.direct_on_main on " + mainBranch() + " must be a non-empty one-line string")
		}
	}
	// Types and scopes are spliced into a regex or matched whole, so each must be a plain word.
	word := regexp.MustCompile(`^[a-z0-9-]+$`)
	if len(c.Commit.Types) == 0 ||
		slices.ContainsFunc(c.Commit.Types, func(t string) bool { return !word.MatchString(t) }) {
		configRefuse("commit.types on " + mainBranch() + " must be lowercase words")
	}
	if slices.ContainsFunc(
		c.Commit.Scopes,
		func(s string) bool { return !regexp.MustCompile(`^` + scope + `$`).MatchString(s) },
	) {
		configRefuse("commit.scopes on " + mainBranch() + " must be scope names")
	}
	if c.Commit.SubjectMax < 0 {
		configRefuse("commit.subject_max on " + mainBranch() + " must be a number")
	}
	for _, step := range []string{"approve", "merge", "push"} {
		if c.Autonomy[step] != "owner" && c.Autonomy[step] != "delegate" {
			configRefuse("autonomy." + step + " on " + mainBranch() + " must be owner or delegate")
		}
	}
	if !slices.Contains(levels, c.Review.Independence) {
		configRefuse("review.independence on " + mainBranch() + " must be harness, model or session")
	}
	for i, k := range c.Tool {
		// An entry without a name is named by its place among the entries.
		entry := "the [[tool]] entry " + cmp.Or(k.Name, strconv.Itoa(i+1)) + " in koryph.toml on " + mainBranch()
		switch {
		case k.Name == "":
			configRefuse(entry + " needs a name")
		case len(k.Check) == 0 || k.Check[0] == "":
			configRefuse(entry + " needs a check")
		case slices.ContainsFunc(c.Tool[:i], func(o projectTool) bool { return o.Name == k.Name }):
			configRefuse(entry + " has the name of an earlier entry")
		case strings.ContainsAny(k.Glob, "[]"):
			configRefuse(entry + " has a glob, which takes only * and ?, not brackets")
		case k.Commit && k.Glob == "":
			// The commit guard holds only the staged files, so a tool that takes none cannot run there.
			configRefuse(entry + " runs in the commit guard only with a glob")
		}
	}
	for i, a := range c.Skill.Allow {
		entry := "the [[skill.allow]] entry " + cmp.Or(a.Name, strconv.Itoa(i+1)) + " in koryph.toml on " + mainBranch()
		kinds := []string{"scripts", "allowed-tools", "hooks", "shell"}
		switch {
		case a.Name == "":
			configRefuse(entry + " needs a name")
		case len(a.May) == 0 || slices.ContainsFunc(a.May, func(m string) bool { return !slices.Contains(kinds, m) }):
			configRefuse(entry + " needs may: one or more of " + strings.Join(kinds, ", "))
		}
	}
	// The float ranges are negated so NaN, which TOML allows, is refused too.
	for _, bad := range []struct {
		key, rng string
		out      bool
	}{
		{"size_cap", "at least 1", !(r.SizeCap >= 1)},
		{"fix_cycles", "above 0", r.FixCycles <= 0},
		{"ceiling", "at least 0", r.Ceiling < 0},
	} {
		if bad.out {
			configRefuse("refinement." + bad.key + " on " + mainBranch() + " must be " + bad.rng)
		}
	}
	if c.Lint.Width <= 0 {
		configRefuse("lint.width on " + mainBranch() + " must be above 0")
	}
	return c, meta
}
