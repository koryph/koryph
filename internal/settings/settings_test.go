// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package settings

import (
	"slices"
	"testing"
)

func TestProtected(t *testing.T) {
	for _, glob := range []string{".agents/skills", ".agents/skill?"} {
		if !ReachesProtected(glob) {
			t.Errorf("%s reaches no protected path", glob)
		}
	}
	saved := protected
	t.Cleanup(func() { protected = saved })
	all := []string{
		"koryph.toml", "trust/", ".agents/skills/", ".agents/skills.lock", ".claude/skills", ".gitattributes",
		".agents/.gitattributes",
	}
	// Each glob and the protected paths it can match; * matches across directories.
	reaches := map[string][]string{
		".agents/skills/x/*":    {".agents/skills/"},
		".agents/*":             {".agents/skills/", ".agents/skills.lock", ".agents/.gitattributes"},
		".git*":                 {".gitattributes"},
		"*":                     all,
		"*.md":                  {"trust/", ".agents/skills/"},
		"*/SKILL.md":            {"trust/", ".agents/skills/"},
		".claude/skill?":        {".claude/skills"},
		"trust/approvers":       {"trust/"},
		"internal/*.go":         nil,
		".agents/skills.md":     nil,
		"docs/*":                nil,
		".claude/settings.json": nil,
		".agents/skills?":       nil,
		".agents/skillsé/*":     nil,
		".gitattributes.md":     nil,
		"docs/.gitattributes":   nil,
	}
	for _, p := range all {
		protected = []string{p}
		for glob, want := range reaches {
			if got := ReachesProtected(glob); got != slices.Contains(want, p) {
				t.Errorf("%s reaches %s: %v", glob, p, got)
			}
		}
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
