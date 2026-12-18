// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"strings"
	"testing"
)

// history is a project whose commits are made in order with the messages given; an argument starting with v
// tags the commit before it.
func history(t *testing.T, messages ...string) *repo {
	r := newRepo(t)
	for _, m := range messages {
		if strings.HasPrefix(m, "v") {
			r.git("tag", m)
		} else {
			r.git("commit", "-q", "--no-verify", "--allow-empty", "-m", m)
		}
	}
	return r
}

// version is the first line koryph release next prints.
func (r *repo) version(t *testing.T, args ...string) string {
	out := r.ok(t, append([]string{"koryph", "release", "next"}, args...)...)
	line, _, _ := strings.Cut(out, "\n")
	return line
}

func TestReleaseNextCalculates(t *testing.T) {
	for _, c := range []struct {
		name, last string
		messages   []string
		want       string
	}{
		{"a fix gives the next patch", "0.2.0", []string{"fix: a"}, "0.2.1"},
		{"a feat gives the next minor", "0.2.0", []string{"feat: a"}, "0.3.0"},
		{"a feat beside a fix gives the next minor", "0.2.0", []string{"fix: a", "feat(x): b", "fix: c"}, "0.3.0"},
		{"a breaking change below 1.0.0 gives the next minor", "0.2.0", []string{"refactor!: a"}, "0.3.0"},
		{"a breaking change beside a fix below 1.0.0 gives the next minor", "0.2.0",
			[]string{"fix: a", "refactor(x)!: b"}, "0.3.0"},
		{"a breaking footer below 1.0.0 gives the next minor", "0.2.0",
			[]string{"chore: a\n\nBREAKING CHANGE: b"}, "0.3.0"},
		{"a fix from 1.0.0 gives the next patch", "1.0.0", []string{"fix: a"}, "1.0.1"},
		{"a feat from 1.2.3 gives the next minor", "1.2.3", []string{"feat: a"}, "1.3.0"},
		{"a feat beside a fix from 1.2.3 gives the next minor", "1.2.3", []string{"feat: a", "fix(x): b"}, "1.3.0"},
		{"a breaking mark from 1.2.3 gives the next major", "1.2.3", []string{"feat!: a"}, "2.0.0"},
		{"a breaking change beside a feat and a fix gives the next major", "1.2.3",
			[]string{"fix: a", "feat(x)!: b", "feat: c"}, "2.0.0"},
		{"a breaking mark on a type with a digit counts", "1.2.3", []string{"build2!: a"}, "2.0.0"},
		{"a BREAKING CHANGE footer gives the next major", "1.2.3", []string{"docs: a\n\nBREAKING CHANGE: b"}, "2.0.0"},
		{"a BREAKING-CHANGE footer beside a feat gives the next major", "1.2.3",
			[]string{"fix: a\n\nbody\nBREAKING-CHANGE: b", "feat: c"}, "2.0.0"},
		{"other types and other subjects count as nothing", "1.2.3",
			[]string{"Merge branch 'x'", "docs: a", "fix b", "Fix: c", "fix: d", "chore: BREAKING CHANGE: e"}, "1.2.4"},
	} {
		t.Run(c.name, func(t *testing.T) {
			// The breaking change before the release is not counted.
			r := history(t, append([]string{"feat!: before", "v" + c.last}, c.messages...)...)
			if got := r.version(t); got != "version "+c.want {
				t.Errorf("got %q, want version %s", got, c.want)
			}
		})
	}
}

func TestReleaseNextRefuses(t *testing.T) {
	// The shared history: v0.2.0 and v0.9.0 both tag HEAD's parent, and v5.0.0 tags a commit off main.
	r := history(t, "feat: a", "v0.2.0", "fix: b")
	r.git("tag", "v0.9.0", "HEAD~1")
	r.git("switch", "-q", "-c", "side")
	r.git("commit", "-q", "--no-verify", "--allow-empty", "-m", "fix: off main")
	r.git("tag", "v5.0.0")
	r.git("switch", "-q", "main")
	malformed := `is not a version MAJOR\.MINOR\.PATCH with an optional -pre\.release part`
	for _, row := range []struct {
		name     string
		messages []string // the row's own history, or none for the shared one
		version  string   // the version named, if any
		refusal  string
	}{
		{
			name:     "a project with no release is refused, asking for a version",
			messages: []string{"feat: a", "v0.1.0-rc.1", "feat: b"},
			refusal:  `has no release tag .*Next: name the version: koryph release next <version>`,
		},
		{
			name:     "no releasing commit since the release is refused, asking for a version",
			messages: []string{"feat: a", "v1.0.0", "docs: b", "chore(x): c"},
			refusal:  `no commit since v1\.0\.0 is a feat, a fix or a breaking change`,
		},
		{
			name:     "a release tag on HEAD itself, with no commit after it, is refused",
			messages: []string{"feat: a", "v1.0.0"},
			refusal:  `no commit since v1\.0\.0 is a feat, a fix or a breaking change`,
		},
		{name: "the malformed version 'v0.3.0' is refused", version: "v0.3.0", refusal: malformed},
		{name: "the malformed version '1.2' is refused", version: "1.2", refusal: malformed},
		{name: "the malformed version '1.2.3+build' is refused", version: "1.2.3+build", refusal: malformed},
		{name: "the malformed version '01.2.3' is refused", version: "01.2.3", refusal: malformed},
		{name: "the malformed version '1.2.3-01' is refused", version: "1.2.3-01", refusal: malformed},
		{name: "the malformed version '1.2.3-rc..1' is refused", version: "1.2.3-rc..1", refusal: malformed},
		{name: "the malformed version '0.3.0 x' is refused", version: "0.3.0 x", refusal: malformed},
		{name: "the named version 0.2.0 is refused", version: "0.2.0", refusal: `the tag v0\.2\.0 already exists`},
		{name: "the named version 5.0.0 is refused", version: "5.0.0", refusal: `the tag v5\.0\.0 already exists`},
		{
			name:    "the named version 0.2.1 is refused",
			version: "0.2.1",
			refusal: `0\.2\.1 is not greater than the release tag v0\.9\.0 merged into HEAD`,
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			on := r
			if row.messages != nil {
				on = history(t, row.messages...)
			}
			args := []string{"koryph", "release", "next"}
			if row.version != "" {
				args = append(args, row.version)
			}
			on.fails(t, row.refusal, refusal, args...)
		})
	}
}

func TestReleaseNextPreRelease(t *testing.T) {
	r := history(t, "v0.2.0", "feat: a")
	t.Run("a named pre-release greater than the release is taken", func(t *testing.T) {
		if got := r.version(t, "0.3.0-rc.1"); got != "version 0.3.0-rc.1" {
			t.Errorf("got %q", got)
		}
	})
	r.git("tag", "v0.3.0-rc.1")
	t.Run("the release after its own pre-release is taken", func(t *testing.T) {
		if got := r.version(t, "0.3.0"); got != "version 0.3.0" {
			t.Errorf("got %q", got)
		}
	})
	t.Run("a pre-release before the tagged one is refused", func(t *testing.T) {
		r.fails(t, `0\.3\.0-rc\.0 is not greater than the release tag v0\.3\.0-rc\.1`, refusal,
			"koryph", "release", "next", "0.3.0-rc.0")
	})
	t.Run("the calculation counts from the release, not the pre-release", func(t *testing.T) {
		if got := r.version(t); got != "version 0.3.0" {
			t.Errorf("got %q", got)
		}
	})
	fixed := history(t, "v0.2.0", "v0.3.0-rc.1", "fix: a")
	t.Run("a calculated version a pre-release exceeds is refused", func(t *testing.T) {
		fixed.fails(t, `0\.2\.1 is not greater than the release tag v0\.3\.0-rc\.1 merged into HEAD`, refusal,
			"koryph", "release", "next")
	})
}

func TestReleaseNextNotes(t *testing.T) {
	r := history(t, "feat: before", "v1.0.0")
	ids := map[string]string{}
	for _, m := range []string{"feat(engine): add a", "fix: mend b", "docs: c", "Merge branch 'x'",
		"refactor(cli)!: drop d", "chore: e\n\nBREAKING CHANGE: f", "feat: g", "test(engine): h"} {
		r.git("commit", "-q", "--no-verify", "--allow-empty", "-m", m)
		ids[m[:strings.IndexAny(m+"\n", "\n")]] = strings.TrimSpace(r.ok(t, "log", "-1", "--format=%h"))
	}
	want := "version 2.0.0\n\n### Breaking changes\n\n- e (" + ids["chore: e"] + ")\n- **cli:** drop d (" +
		ids["refactor(cli)!: drop d"] + ")\n\n### Features\n\n- g (" + ids["feat: g"] + ")\n- **engine:** add a (" +
		ids["feat(engine): add a"] + ")\n\n### Fixes\n\n- mend b (" + ids["fix: mend b"] + ")\n"
	t.Run("the notes list each kind under its heading, newest first, with scope and id", func(t *testing.T) {
		if out := r.ok(t, "koryph", "release", "next"); out != want {
			t.Errorf("got:\n%s\nwant:\n%s", out, want)
		}
	})
	t.Run("a named version over commits of no kind says so", func(t *testing.T) {
		quiet := history(t, "v1.0.0", "docs: a")
		if out := quiet.ok(t, "koryph", "release", "next", "1.0.1"); out !=
			"version 1.0.1\n\nNo breaking changes, features or fixes in this release.\n" {
			t.Errorf("got:\n%s", out)
		}
	})
	t.Run("a named version with no release lists every commit", func(t *testing.T) {
		first := history(t, "fix: a")
		if out := first.ok(t, "koryph", "release", "next", "0.1.0"); out != "version 0.1.0\n\n### Fixes\n\n- a ("+
			strings.TrimSpace(first.ok(t, "log", "-1", "--format=%h"))+")\n" {
			t.Errorf("got:\n%s", out)
		}
	})
}
