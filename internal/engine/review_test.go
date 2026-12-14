// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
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
	plan := "---\nstatus: draft\nsize: 10\nverify: []\nfiles:\n  - docs/user/*\n---\n"
	r.stage("plans/k.md", plan)
	r.stage("docs/user/b.md", "one\ntwo\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(plans): add k")
	r.ok(t, approveAs("key", "k")...)
	r.git("switch", "-q", "-c", "plan/k")
	r.stage("docs/user/k.md", strings.Repeat("line\n", 13))
	r.stage("docs/user/b.md", "one\n")
	r.stage("docs/user/new\nline.md", "x\n")
	r.ok(t, "commit", "-q", "-m", "docs(user): add k")
	r.stage("Makefile", "all:\n#\n")
	r.git("commit", "-q", "--no-verify", "-m", "build: outside the plan") // setup only
	r.stage("plans/k.md", strings.TrimSuffix(plan, "---\n")+"  - Makefile\n---\n\nmore\ntext\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(plans): widen k\x1b[2J") // setup only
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
	// Without koryph.toml Markdown is a doc: +13 in k.md and +1 in new\nline.md are docs, +1 in Makefile is
	// product, -1 in b.md; the branch's plan edit is left out.
	t.Run("the card shows actual against expected size", func(t *testing.T) {
		shows(
			t,
			card,
			`^size +1 product lines added, 0\.10x of the expected 10; tests \+0, docs \+14, removed -1; `+
				`the tip holds 8 product lines$`,
		)
	})
	t.Run("the card shows the fix cycles allowed", func(t *testing.T) {
		shows(t, card, `^cycles +3 allowed by refinement\.fix_cycles; more need a 'Past the cycles:' line in the note$`)
	})
	t.Run("every changed file, marked against files:", func(t *testing.T) {
		shows(t, card, `^  in +docs/user/k.md$`, `^  in +docs/user/b.md$`, `^  OUT +Makefile$`, `^  OUT +plans/k.md$`)
	})
	t.Run(
		"the commits",
		func(t *testing.T) { shows(t, card, `^  [0-9a-f]{12} build: outside the plan$`, `docs\(user\): add k$`) },
	)
	t.Run("that the merge will rebase", func(t *testing.T) { shows(t, card, `^rebase .*koryph merge rebases`) })
	t.Run("that there is no note", func(t *testing.T) { shows(t, card, `^claims +none: no note`) })
	t.Run("the approval line with the tip's short id", func(t *testing.T) {
		shows(
			t,
			card,
			"^approve .*plans/k.md at "+tip+": koryph merge k <NOTE>; in owner mode the rebase gives a new id to confirm$",
		)
	})
	t.Run("and changes nothing", func(t *testing.T) {
		if after := state(); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})

	r.write("note.md", "round 2\n")
	t.Run("the card shows the latest note under claims", func(t *testing.T) {
		shows(t, r.ok(t, "koryph", "review", "k", "note.md"),
			`^claims .*koryph does not check that its claims are true:$`, `^  round 2$`)
	})
	t.Run("review run from a subdirectory prints the same card", func(t *testing.T) {
		cmd := exec.Command("koryph", "review", "k", "../../note.md")
		cmd.Dir = filepath.Join(r.dir, "docs", "user")
		if out, _ := cmd.CombinedOutput(); string(out) != r.ok(t, "koryph", "review", "k", "note.md") {
			t.Errorf("from docs/user:\n%s", out)
		}
	})
	r.write("note.md", "a\033]0;t\007b\r\tc\u009b\n")
	t.Run("the note is printed without terminal control characters", func(t *testing.T) {
		card := r.ok(t, "koryph", "review", "k", "note.md")
		shows(t, card, "^  a\\]0;tb\tc$", `^  in +docs/user/newline.md$`, `^  `+tip+` docs\(plans\): widen k\[2J$`)
		if regexp.MustCompile(`[^\P{Cc}\t\n]`).MatchString(card) {
			t.Errorf("control characters in:\n%q", card)
		}
	})
	t.Run("review refuses a branch that does not exist and a note that is not a file", func(t *testing.T) {
		r.fails(t, "there is no branch plan/x", refusal, "koryph", "review", "x")
		r.fails(t, "/missing.md' is not a readable file", refusal, "koryph", "review", "k", "missing.md")
		r.fails(t, "/docs' is not a readable file", refusal, "koryph", "review", "k", "docs")
	})
	r.git("branch", "-f", "plan/k", "main")
	t.Run("a branch on top of main needs no rebase and names the id to confirm", func(t *testing.T) {
		id := strings.TrimSpace(r.ok(t, "rev-parse", "--short=12", "main"))
		shows(
			t,
			r.ok(t, "koryph", "review", "k"),
			`^rebase +none needed`,
			"^approve .*plans/k.md at "+id+": koryph merge k <NOTE>, or in owner mode with CONFIRM="+id+"$",
		)
	})
	r.stage("koryph.toml", "[refinement]\nfix_cycles = 1\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: allow one fix cycle") // setup only
	t.Run("a changed fix_cycles changes the allowance", func(t *testing.T) {
		shows(t, r.ok(t, "koryph", "review", "k"), `^cycles +1 allowed by refinement\.fix_cycles;`)
	})
	r.write("note.md", "Fix cycles: 1\n")
	t.Run("a note at fix_cycles puts no warning on the card", func(t *testing.T) {
		if card := r.ok(t, "koryph", "review", "k", "note.md"); strings.Contains(card, "warning") {
			t.Errorf("a warning:\n%s", card)
		}
	})
	r.write("note.md", "Fix cycles: 1\nPast the cycles: work after no finding was open\n")
	t.Run("a reason within fix_cycles puts a warning on the card", func(t *testing.T) {
		shows(t, r.ok(t, "koryph", "review", "k", "note.md"),
			`^warning +the note holds a 'Past the cycles:' reason$`)
	})
	r.write("note.md", "Fix cycles: 2\nPast the cycles: a second race\n\nProposed, not built\n- a --dry-run option\n")
	card = r.ok(t, "koryph", "review", "k", "note.md")
	t.Run("a note over fix_cycles puts a warning with both numbers on the card", func(t *testing.T) {
		shows(t, card, `^warning +the note states 2 fix cycles, over refinement\.fix_cycles: 1$`)
	})
	t.Run("the card shows the note's Proposed, not built part", func(t *testing.T) {
		shows(t, card, `^  Proposed, not built$`, `^  - a --dry-run option$`)
	})
}
