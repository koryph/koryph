// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package settings reads koryph.toml as the main branch holds it, with the globs, tool entries, scope grammar and
// independence levels it is checked with.
package settings

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/BurntSushi/toml"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
)

// Eps absorbs float error: a decimal setting times a whole size can land just under the whole
// number it means.
const Eps = 1e-9

// Config is koryph.toml as committed on main, so a branch or an uncommitted edit cannot change
// a setting.
type Config struct {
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
		Skip []Skip
	}
	Harness struct {
		Waive []Waiver
	}
	Skill struct {
		Allow []struct {
			Name, Reason string
			May          []string
		}
		// The git repositories skills may be fetched from, each one exact address.
		Sources []string
	}
	// The least independence a review must reach: one of Levels.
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
	Tool []Tool
	// all, each role's name and replace, which roles.ProjectPages checks.
	Instructions map[string]Instruction
	// The installed guides no plan's files load (specs/language-guides.md F24).
	Guides struct {
		Off []string
	}
	// The commands koryph use runs with credentials, by name.
	Action map[string]Action
}

// Action is an entry of [action]: its command, every file of the project that command runs or reads as code, and the
// names of the credentials it is given, each that of an environment variable.
type Action struct{ Command, Files, Credentials []string }

type Skip struct{ Check, Reason string }

// Instruction is the value of one key of [instructions]: a list of pages, a table of pages, or neither.
type Instruction struct {
	// Non-nil when the value is an array, even an empty one.
	List []Page
	// Non-nil when the value is a table.
	Table map[string]Page
}

// Page is an entry of [instructions]: the path a string names, empty for an entry of another type, and the entry as
// printed.
type Page struct{ Path, Printed string }

// UnmarshalTOML never fails, so koryph.toml loads whatever a key of [instructions] holds and roles.ProjectPages names
// what is wrong. data is the TOML library's own value.
func (in *Instruction) UnmarshalTOML(data any) error {
	page := func(v any) Page {
		path, _ := v.(string)
		return Page{path, fmt.Sprint(v)}
	}
	switch v := data.(type) {
	case []any:
		in.List = make([]Page, 0, len(v))
		for _, e := range v {
			in.List = append(in.List, page(e))
		}
	case map[string]any:
		in.Table = map[string]Page{}
		for k, e := range v {
			in.Table[k] = page(e)
		}
	}
	return nil
}

type Waiver struct{ Harness, Rule, Reason string }

func configRefuse(repo *git.Repo, why string) error {
	return report.Refuse("to use koryph.toml", why, "ask the owner to correct koryph.toml on "+repo.Main, "owner")
}

// Load reads koryph.toml from main and sets repo.MainID. No file is the defaults; no main is the defaults only
// before the first commit, so a clone without main cannot fall back to them.
func Load(repo *git.Repo) (Config, error) {
	id, code, err := repo.Run("rev-parse", "-q", "--verify", repo.MainRef()+"^{commit}")
	if err != nil {
		return Config{}, err
	}
	if repo.MainID = strings.TrimSpace(id); code != 0 {
		if _, code, err := repo.Run("rev-parse", "-q", "--verify", "HEAD"); err != nil {
			return Config{}, err
		} else if code == 0 {
			return Config{}, report.Refuse("to read koryph.toml", "there is no branch "+repo.Main+" to read it from",
				"create it from origin's (git branch "+repo.Main+" origin/"+repo.Main+")", "you")
		}
	}
	c, meta, err := Policy(repo)
	if err != nil {
		return Config{}, err
	}
	// Only main's own policy is refused for a key koryph does not know: a done commit's Base: keeps
	// the keys the koryph of its merge ignored.
	var unknown []string
	for _, k := range meta.Undecoded() {
		// A table inside an [instructions] value can be counted as unread; roles.ProjectPages names what is wrong there.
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
		return Config{}, configRefuse(repo, strings.Join(unknown, ", "))
	}
	return c, nil
}

// Policy is koryph.toml as main has it at repo.MainID, checked but for unknown keys, with the
// decoding's metadata; the defaults without the file.
func Policy(repo *git.Repo) (Config, toml.MetaData, error) {
	c, meta, err := decode(repo)
	if err != nil {
		return c, meta, err
	}
	return c, meta, validate(repo, c)
}

// decode is koryph.toml as main has it at repo.MainID over the defaults, unchecked but for the types of its values.
func decode(repo *git.Repo) (Config, toml.MetaData, error) {
	var c Config
	c.Workflow.DirectOnMain = []string{"specs/*", "plans/*", "docs/*"}
	c.Commit.Types = strings.Fields("feat fix docs style refactor perf test build ci chore revert")
	c.Commit.SubjectMax = 72
	c.Autonomy = map[string]string{"approve": "owner", "merge": "owner", "push": "owner"}
	c.Review.Independence = "session"
	r := &c.Refinement
	r.SizeCap, r.FixCycles, r.Docs = 2, 3, []string{"*.md"}
	c.Lint.Width = 120
	text, ok, err := repo.OnMain("koryph.toml")
	if !ok {
		return c, toml.MetaData{}, err
	}
	// Decoding replaces the defaults only when the key is set; an empty list is a value.
	meta, err := toml.Decode(text, &c)
	if errors.As(err, new(toml.ParseError)) {
		return c, meta, report.Fail("koryph.toml on %s does not parse", repo.Main)
	} else if err != nil {
		// A value of the wrong type; the message names the key.
		return c, meta, configRefuse(repo, strings.TrimPrefix(err.Error(), "toml: "))
	}
	return c, meta, nil
}

// validate refuses a setting of c outside what it may hold.
func validate(repo *git.Repo, c Config) error {
	for _, g := range c.Workflow.DirectOnMain {
		if g == "" || strings.Contains(g, "\n") {
			return configRefuse(
				repo,
				"every item of workflow.direct_on_main on "+repo.Main+" must be a non-empty one-line string",
			)
		}
	}
	// Types and scopes are spliced into a regex or matched whole, so each must be a plain word.
	word := regexp.MustCompile(`^[a-z0-9-]+$`)
	if len(c.Commit.Types) == 0 ||
		slices.ContainsFunc(c.Commit.Types, func(t string) bool { return !word.MatchString(t) }) {
		return configRefuse(repo, "commit.types on "+repo.Main+" must be lowercase words")
	}
	if slices.ContainsFunc(
		c.Commit.Scopes,
		func(s string) bool { return !regexp.MustCompile(`^` + Scope + `$`).MatchString(s) },
	) {
		return configRefuse(repo, "commit.scopes on "+repo.Main+" must be scope names")
	}
	if c.Commit.SubjectMax < 0 {
		return configRefuse(repo, "commit.subject_max on "+repo.Main+" must be a number")
	}
	for _, step := range []string{"approve", "merge", "push"} {
		if c.Autonomy[step] != "owner" && c.Autonomy[step] != "delegate" {
			return configRefuse(repo, "autonomy."+step+" on "+repo.Main+" must be owner or delegate")
		}
	}
	if !slices.Contains(Levels, c.Review.Independence) {
		return configRefuse(repo, "review.independence on "+repo.Main+" must be harness, model or session")
	}
	for i, k := range c.Tool {
		// An entry without a name is named by its place among the entries.
		entry := "the [[tool]] entry " + cmp.Or(k.Name, strconv.Itoa(i+1)) + " in koryph.toml on " + repo.Main
		switch {
		case k.Name == "":
			return configRefuse(repo, entry+" needs a name")
		case len(k.Check) == 0 || k.Check[0] == "":
			return configRefuse(repo, entry+" needs a check")
		case slices.ContainsFunc(c.Tool[:i], func(o Tool) bool { return o.Name == k.Name }):
			return configRefuse(repo, entry+" has the name of an earlier entry")
		case strings.ContainsAny(k.Glob, "[]"):
			return configRefuse(repo, entry+" has a glob, which takes only * and ?, not brackets")
		case k.Commit && k.Glob == "":
			// The commit guard holds only the staged files, so a tool that takes none cannot run there.
			return configRefuse(repo, entry+" runs in the commit guard only with a glob")
		}
	}
	for i, a := range c.Skill.Allow {
		entry := "the [[skill.allow]] entry " + cmp.Or(a.Name, strconv.Itoa(i+1)) + " in koryph.toml on " + repo.Main
		kinds := []string{"scripts", "allowed-tools", "hooks", "shell"}
		switch {
		case a.Name == "":
			return configRefuse(repo, entry+" needs a name")
		case len(a.May) == 0 || slices.ContainsFunc(a.May, func(m string) bool { return !slices.Contains(kinds, m) }):
			return configRefuse(repo, entry+" needs may: one or more of "+strings.Join(kinds, ", "))
		}
	}
	for i, address := range c.Skill.Sources {
		why := sourceFault(address)
		if why == "" && slices.Contains(c.Skill.Sources[:i], address) {
			why = "is listed twice"
		}
		if why != "" {
			return configRefuse(repo, fmt.Sprintf("the skill.sources entry %d on %s %s", i+1, repo.Main, why))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(c.Action)) {
		if why := actionFault(name, c.Action[name]); why != "" {
			return configRefuse(repo, fmt.Sprintf("the action %q on %s %s", name, repo.Main, why))
		}
	}
	// The float ranges are negated so NaN, which TOML allows, is refused too.
	for _, bad := range []struct {
		key, rng string
		out      bool
	}{
		{"size_cap", "at least 1", !(c.Refinement.SizeCap >= 1)},
		{"fix_cycles", "above 0", c.Refinement.FixCycles <= 0},
		{"ceiling", "at least 0", c.Refinement.Ceiling < 0},
	} {
		if bad.out {
			return configRefuse(repo, "refinement."+bad.key+" on "+repo.Main+" must be "+bad.rng)
		}
	}
	if c.Lint.Width <= 0 {
		return configRefuse(repo, "lint.width on "+repo.Main+" must be above 0")
	}
	return nil
}

var jobName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// Named reports whether s can name an action, a job, a target or a host, each also the name of a directory.
func Named(s string) bool { return jobName.MatchString(s) && s != "." && s != ".." }

// actionFault is why the action name cannot be a, or "" when it can.
func actionFault(name string, a Action) string {
	switch {
	case !Named(name):
		return "needs a name of letters, digits, _ . - (not . or ..)"
	case len(a.Command) == 0 || a.Command[0] == "":
		return "needs a command"
	case len(a.Credentials) == 0:
		return "needs credentials; a command without them is no action"
	}
	for i, credential := range a.Credentials {
		// The value is not printed: it may be a credential put here by mistake.
		if !regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`).MatchString(credential) {
			return fmt.Sprintf("has a credential, number %d, that is no name of capitals, digits and _", i+1)
		}
		if SetByKoryph(credential) || shellsOwn.MatchString(credential) {
			return "has the credential " + credential + ", a variable koryph, a shell or the loader sets"
		}
	}
	for _, file := range a.Files {
		if !filepath.IsLocal(file) || filepath.Clean(file) != file {
			return "has the file '" + file + "', which is no clean path inside the project"
		}
	}
	// Only a leading ./ is taken off: past a link, bin/../run.sh is another file than run.sh.
	if word := a.Command[0]; strings.Contains(word, "/") && !slices.Contains(a.Files, strings.TrimPrefix(word, "./")) {
		return "runs " + word + ", which its files do not list"
	}
	return ""
}

// shellsOwn matches the variables a shell or the loader keeps for itself, or in which sh cannot hold any value.
var shellsOwn = regexp.MustCompile(`^(UID|EUID|PPID|GROUPS|IFS|ENV|PWD|OLDPWD|SHELLOPTS|SHLVL|S?RANDOM|SECONDS|` +
	`EPOCHSECONDS|EPOCHREALTIME|LINENO|HISTCMD|OPTIND|OPTERR|PS[12]|COMP_WORDBREAKS|(BASH|LD_|DYLD_|NIX_).*)$`)

// SetByKoryph reports whether koryph use itself sets the variable name for an action's command.
func SetByKoryph(name string) bool {
	return strings.HasPrefix(name, "KORYPH_") || slices.Contains([]string{"PATH", "HOME", "USER", "LOGNAME", "LANG",
		"TERM", "TMP", "TEMP", "TMPDIR", "TEMPDIR"}, name)
}

// sourceFault is why address is not one git repository's exact address, or "" when it is: an absolute https, ssh
// or file URL, with a host for https and ssh, a path, and no password, query or fragment.
func sourceFault(address string) string {
	u, err := url.Parse(address)
	switch {
	case strings.HasPrefix(address, "-"):
		return "starts with -"
	case strings.ContainsFunc(address, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }):
		return "holds white space or a control character"
	case err != nil || !slices.Contains([]string{"https", "ssh", "file"}, u.Scheme) ||
		!strings.HasPrefix(address, u.Scheme+"://"):
		return "is not an absolute https, ssh or file URL"
	case u.Scheme != "file" && u.Hostname() == "":
		return "names no host"
	case u.Path == "" || u.Path == "/":
		return "names no repository path"
	}
	if _, password := u.User.Password(); password {
		return "holds a password"
	}
	if strings.ContainsAny(address, "?#") {
		return "holds a query or a fragment"
	}
	return ""
}

const Scope = `[a-z0-9][a-z0-9._/-]*`

// Levels are a review's independence, weakest first.
var Levels = []string{"session", "model", "harness"}

// Formatter runs check or write with the files of its glob appended; no shell parses them.
type Formatter struct {
	Glob         string
	Check, Write []string
}

// Tool is a [[tool]] entry of koryph.toml; without a glob it runs once, with no files appended.
type Tool struct {
	Name string
	Formatter
	Commit bool
}

// Matches reports whether path matches a glob; unlike path.Match, * matches across directories.
func Matches(path string, globs []string) bool {
	for _, g := range globs {
		pattern := strings.NewReplacer(`\*`, ".*", `\?`, ".").Replace(regexp.QuoteMeta(g))
		if regexp.MustCompile(`(?s)^` + pattern + `$`).MatchString(path) {
			return true
		}
	}
	return false
}

// DirectOnMain reports whether path may change on main without a plan; a protected path never may.
func (c Config) DirectOnMain(path string) bool {
	return !c.ReachesProtected(path) && Matches(path, c.Workflow.DirectOnMain)
}

// protected are the paths only a plan an approver's key signs may change: the policy, the trust
// lists, the skills and the two attribute files that can change how git shows a skill's files. A
// path ending in / is a directory. The skills directory's own entry is listed too: a submodule
// entry or a file in its place is no path under it. While the project has an action, its files and the flake of its
// dev shell join them.
var protected = []string{
	"koryph.toml", "trust/", SkillsDir, ".agents/skills", ".agents/skills.lock", SkillsLink, ".gitattributes",
	".agents/.gitattributes",
}

// ReachesProtected reports whether glob, by the rules of Matches, can match a protected path: a
// file when the glob matches it, a directory when some path under it could match the glob.
func (c Config) ReachesProtected(glob string) bool {
	paths := protected
	if len(c.Action) > 0 {
		paths = append(slices.Clone(paths), "flake.nix", "flake.lock")
	}
	for _, a := range c.Action {
		paths = append(paths, a.Files...)
	}
	before, _, star := strings.Cut(glob, "*")
	// Runes, as ? takes one: a cut inside a character would not compile as a pattern.
	head := []rune(before)
	return slices.ContainsFunc(paths, func(p string) bool {
		if !strings.HasSuffix(p, "/") {
			return Matches(p, []string{glob})
		}
		// Past its first * a glob can take any rest of the path, so only the text before it must agree with
		// the directory; without a * the glob must also go past the directory to name a path under it.
		dir := []rune(p)
		n := min(len(head), len(dir))
		return (star || len(head) > len(dir)) && Matches(string(dir[:n]), []string{string(head[:n])})
	})
}

// A project's skills are the folders in SkillsDir; Claude Code reads them through SkillsLink.
const (
	SkillsDir  = ".agents/skills/"
	SkillsLink = ".claude/skills"
)
