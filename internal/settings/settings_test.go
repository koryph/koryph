// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package settings

import (
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
)

func TestProtected(t *testing.T) {
	saved := protected
	t.Cleanup(func() { protected = saved })
	all := []string{
		"koryph.toml", "trust/", ".agents/skills/", ".agents/skills.lock", ".claude/skills", ".gitattributes",
		".agents/.gitattributes",
	}
	// Each glob, whether it reaches the protected list as it stands, and the paths of all it can match alone; *
	// matches across directories. The skills directory's own entry, .agents/skills, is in the list and not in all.
	for _, row := range []struct {
		glob    string
		listed  bool
		reaches []string
	}{
		{".agents/skills", true, nil},
		{".agents/skill?", true, nil},
		{".agents/skills/x/*", true, []string{".agents/skills/"}},
		{".agents/*", true, []string{".agents/skills/", ".agents/skills.lock", ".agents/.gitattributes"}},
		{".git*", true, []string{".gitattributes"}},
		{"*", true, all},
		{"*.md", true, []string{"trust/", ".agents/skills/"}},
		{"*/SKILL.md", true, []string{"trust/", ".agents/skills/"}},
		{".claude/skill?", true, []string{".claude/skills"}},
		{"trust/approvers", true, []string{"trust/"}},
		{"tru*", true, []string{"trust/"}},
		{"koryph.toml", true, []string{"koryph.toml"}},
		{"koryph.*", true, []string{"koryph.toml"}},
		{".claude/skills", true, []string{".claude/skills"}},
		{".agents/skills.lock", true, []string{".agents/skills.lock"}},
		{".gitattributes", true, []string{".gitattributes"}},
		{".agents/.gitattributes", true, []string{".agents/.gitattributes"}},
		{"internal/*.go", false, nil},
		{".agents/skills.md", false, nil},
		{"docs/*", false, nil},
		{".claude/settings.json", false, nil},
		{".agents/skills?", false, nil},
		{".agents/skillsé/*", false, nil},
		{".gitattributes.md", false, nil},
		{"docs/.gitattributes", false, nil},
	} {
		t.Run(row.glob, func(t *testing.T) {
			protected = saved
			if got := (Config{}).ReachesProtected(row.glob); got != row.listed {
				t.Errorf("%s reaches the protected list: %v", row.glob, got)
			}
			for _, p := range all {
				protected = []string{p}
				if got := (Config{}).ReachesProtected(row.glob); got != slices.Contains(row.reaches, p) {
					t.Errorf("%s reaches %s: %v", row.glob, p, got)
				}
			}
		})
	}
}

// TestAction holds each refusal of an [action] entry, by its words.
func TestAction(t *testing.T) {
	const command, files, names = "command = [\"run.sh\"]\n", "files = [\"run.sh\"]\n", "credentials = [\"TOKEN\"]\n"
	named := func(name string) string { return command + files + "credentials = [\"" + name + "\"]\n" }
	rows := []struct{ name, action, body, why string }{
		{"a whole entry", "a", "command = [\"bin/run\", \"x\"]\nfiles = [\"bin/run\"]\n" + names, ""},
		{"a script in the project's top", "a", "command = [\"./run.sh\"]\n" + files + names, ""},
		{"a name that is a path", "../a", command + files + names, "needs a name"},
		{"no command", "a", files + names, "needs a command"},
		{"an empty command", "a", "command = [\"\"]\n" + names, "needs a command"},
		{"no credentials", "a", command + files, "needs credentials"},
		{"a reference in place of a name", "a", named("vault://place/token"), "number 1, that is no name"},
		{"a lower-case name", "a", named("token"), "number 1, that is no name"},
		{"a variable koryph sets", "a", named("TMPDIR"), "the credential TMPDIR, a variable koryph"},
		{"a variable of koryph's", "a", named("KORYPH_X"), "the credential KORYPH_X, a variable koryph"},
		{"a variable a shell keeps", "a", named("UID"), "the credential UID, a variable koryph"},
		{"a variable the loader reads", "a", named("LD_PRELOAD"), "the credential LD_PRELOAD, a variable koryph"},
		{"a file outside the project", "a", command + "files = [\"../run.sh\"]\n" + names, "'../run.sh', which is no clean"},
		{"a file path that is not clean", "a", command + "files = [\"bin//run\"]\n" + names, "'bin//run', which is no clean"},
		{"a script its files lack", "a", "command = [\"bin/run\"]\n" + files + names,
			"runs bin/run, which its files do not list"},
		{"a script by way of a directory", "a", "command = [\"bin/../run.sh\"]\n" + files + names,
			"runs bin/../run.sh, which its files do not list"},
	}
	for _, name := range strings.Fields("SHLVL RANDOM SRANDOM SECONDS EPOCHSECONDS EPOCHREALTIME LINENO HISTCMD OPTIND " +
		"OPTERR PS1 PS2 COMP_WORDBREAKS") {
		rows = append(rows, struct{ name, action, body, why string }{
			"a variable sh changes, " + name, "a", named(name), "the credential " + name + ", a variable koryph"})
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			r := &git.Repo{Main: "main"}
			c, _, err := decode(r)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := toml.Decode("[action.\""+row.action+"\"]\n"+row.body, &c); err != nil {
				t.Fatal(err)
			}
			err = validate(r, c)
			if row.why == "" {
				if err != nil {
					t.Error(err)
				}
			} else if _, refused := err.(report.Refusal); !refused || !strings.Contains(err.Error(), row.why) {
				t.Errorf("%v, not a refusal with %q", err, row.why)
			}
		})
	}
}

// TestLockDiagnostic pins the words a lock that is not TOML of [[skill]] tables is refused with.
func TestLockDiagnostic(t *testing.T) {
	_, err := ParseLock(nil, "skill = [\"bad\"]\n")
	want := `it is not TOML of [[skill]] tables (toml: line 1 (last key "skill"): type mismatch for settings.Pin: ` +
		`expected table but found string)`
	if err == nil || err.Error() != want {
		t.Errorf("error %v, not %s", err, want)
	}
}
