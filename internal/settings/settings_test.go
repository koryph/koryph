// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package settings

import (
	"slices"
	"testing"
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
			if got := ReachesProtected(row.glob); got != row.listed {
				t.Errorf("%s reaches the protected list: %v", row.glob, got)
			}
			for _, p := range all {
				protected = []string{p}
				if got := ReachesProtected(row.glob); got != slices.Contains(row.reaches, p) {
					t.Errorf("%s reaches %s: %v", row.glob, p, got)
				}
			}
		})
	}
}

// TestLockDiagnostic pins the words a lock that is not TOML of [[skill]] tables is refused with, as they were
// before the reader moved here.
func TestLockDiagnostic(t *testing.T) {
	_, err := ParseLock(nil, "skill = [\"bad\"]\n")
	want := `it is not TOML of [[skill]] tables (toml: line 1 (last key "skill"): type mismatch for engine.pin: ` +
		`expected table but found string)`
	if err == nil || err.Error() != want {
		t.Errorf("error %v, not %s", err, want)
	}
}
