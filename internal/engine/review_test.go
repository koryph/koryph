// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// shows checks that card has a line matching each pattern.
func shows(t *testing.T, card string, patterns ...string) {
	for _, p := range patterns {
		if !regexp.MustCompile(`(?m)` + p).MatchString(card) {
			t.Errorf("no line matches /%s/:\n%s", p, card)
		}
	}
}

func TestReview(t *testing.T) {
	r := newRepo(t)
	r.stage("plans/k.md", "---\nstatus: draft\nsize: 10\nfiles:\n  - docs/user/*\n---\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(plans): add k")
	r.ok(t, approveAs("key", "k")...)
	r.git("switch", "-q", "-c", "plan/k")
	r.stage("docs/user/k.md", strings.Repeat("line\n", 13))
	r.ok(t, "commit", "-q", "-m", "docs(user): add k")
	r.stage("Makefile", "all:\n#\n")
	r.git("commit", "-q", "--no-verify", "-m", "build: outside the plan") // setup only
	tip := strings.TrimSpace(r.ok(t, "rev-parse", "--short=12", "plan/k"))
	r.git("switch", "-q", "main")
	r.stage("docs/user/a.md", "more\n")
	r.commit(t)

	state := func() string {
		index, err := os.ReadFile(filepath.Join(r.dir, ".git", "index"))
		if err != nil {
			t.Fatal(err)
		}
		return r.ok(t, "rev-parse", "HEAD") + r.ok(t, "for-each-ref") + r.ok(t, "status", "--porcelain") +
			r.ok(t, "worktree", "list") + fmt.Sprintf("%x", sha256.Sum256(index))
	}
	before := state()
	card := r.ok(t, "koryph", "review", "k")
	// 14 lines changed: 13 in k.md and 1 in Makefile; the plan file's lines are left out.
	t.Run("the card shows actual against expected size", func(t *testing.T) {
		shows(t, card, `^size .* 14 lines \(\+14 -0\), 1\.40x of the expected 10$`)
	})
	t.Run("every changed file, marked against files:", func(t *testing.T) {
		shows(t, card, `^  in +docs/user/k.md$`, `^  OUT +Makefile$`)
	})
	t.Run("the commits", func(t *testing.T) { shows(t, card, "^  "+tip+" build: outside the plan$", `docs\(user\): add k$`) })
	t.Run("that the merge will rebase", func(t *testing.T) { shows(t, card, `^rebase .*koryph merge rebases`) })
	t.Run("that there is no note", func(t *testing.T) { shows(t, card, `^claims +none: no note`) })
	t.Run("the approval line with the tip's short id", func(t *testing.T) {
		shows(t, card, "^approve .*plans/k.md at "+tip+": koryph merge k")
	})
	t.Run("and changes nothing", func(t *testing.T) {
		if after := state(); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})

	r.write("note.md", "round 2\n")
	t.Run("the card shows the latest note under claims", func(t *testing.T) {
		shows(t, r.ok(t, "koryph", "review", "k", "note.md"), `^claims .*not checked`, `^  round 2$`)
	})
	r.write("note.md", "a\033]0;t\007b\r\tc\n")
	t.Run("the note is printed without terminal control characters", func(t *testing.T) {
		card := r.ok(t, "koryph", "review", "k", "note.md")
		shows(t, card, "^  a\\]0;tb\tc$")
		if regexp.MustCompile(`[\x00-\x08\x0b-\x1f\x7f]`).MatchString(card) {
			t.Errorf("control characters in:\n%q", card)
		}
	})
	t.Run("review refuses a branch that does not exist and a note that is not a file", func(t *testing.T) {
		r.fails(t, "there is no branch plan/x", refusal, "koryph", "review", "x")
		r.fails(t, "'missing.md' is not a readable file", refusal, "koryph", "review", "k", "missing.md")
		r.fails(t, "'docs' is not a readable file", refusal, "koryph", "review", "k", "docs")
	})
}
