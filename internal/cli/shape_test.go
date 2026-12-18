// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestVerifyShape follows a plan approved before koryph approve checked verify:, whose verify: is one string. Its
// refusals are TestApprove's and TestMerge's.
func TestVerifyShape(t *testing.T) {
	r := newRepo(t)
	r.write("note.md", "fine\nFix cycles: 0\n")
	approveOld := func(slug string) {
		front := "---\nstatus: %s\nsize: 1000\nfiles:\n  - docs/user/*\nverify: test -n ok\n---\n"
		r.stage("plans/"+slug+".md", strings.Replace(front, "%s", "draft", 1))
		r.git("commit", "-q", "--no-verify", "-m", "docs(plans): add "+slug)
		r.stage("plans/"+slug+".md", strings.Replace(front, "%s", "approved", 1))
		r.git("-c", "gpg.format=ssh", "-c", "user.signingkey="+filepath.Join(keys, "key"), "commit", "-q", "-S",
			"--no-verify", "-m", "docs(plans): approve "+slug)
	}
	approveOld("s")
	r.startBranch("s")
	r.commit(t)
	r.git("switch", "-q", "main")
	tip := r.id(t, "plan/s")
	t.Run("review shows its card", func(t *testing.T) {
		shows(t, r.ok(t, "koryph", "review", "s"), `^plan/s against main$`, `^rebase   none needed`)
	})
	t.Run("on the main branch's tip it merges", func(t *testing.T) {
		r.ok(t, merging("s", "CONFIRM="+tip[:12])...)
		if r.id(t, "main~1") != tip {
			t.Errorf("main~1 is not %s:\n%s", tip, r.ok(t, "log", "-3", "--oneline", "main"))
		}
	})

	approveOld("b")
	r.behind(t, "b")
	main := r.id(t, "main")
	t.Run("behind the main branch its refused merge leaves main unchanged", func(t *testing.T) {
		if out, err := r.try(merging("b", "CONFIRM=x")...); err == nil {
			t.Errorf("merged:\n%s", out)
		}
		if r.id(t, "main") != main {
			t.Errorf("main moved to %s", r.id(t, "main"))
		}
	})
}

// TestInstructionsShape is how [instructions] values of no page's shape are named, each as TOML prints it.
func TestInstructionsShape(t *testing.T) {
	r := newRepo(t)
	untracked := " is not a tracked file the checkout reads"
	shape := "is not all or a role with a list, or replace with a table"
	for _, c := range []struct{ toml, why string }{
		{"[instructions]\nall = [5, \"docs/user/.gitkeep\"]\n", "instructions.all 5" + untracked},
		{"[instructions.replace]\n\"AGENTS.md\" = true\n", "instructions.replace AGENTS.md true" + untracked},
		{"[instructions]\nall = \"docs/user/.gitkeep\"\n", "instructions.all " + shape},
		{"[instructions]\nreplace = [\"docs/user/.gitkeep\"]\n", "instructions.replace " + shape},
		{"[[instructions.all]]\npage = \"docs/user/.gitkeep\"\n", "instructions.all " + shape},
	} {
		r.onMain("koryph.toml", c.toml)
		t.Run(c.why, func(t *testing.T) {
			r.fails(t, `: `+regexp.QuoteMeta(c.why)+`\. Next: `, refusal, "koryph", "brief", "planner")
		})
	}
}
