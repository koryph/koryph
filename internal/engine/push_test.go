// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"path/filepath"
	"strings"
	"testing"
)

// remote adds an empty bare repository to r as remote name.
func (r *repo) remote(t *testing.T, name string) {
	dir := filepath.Join(t.TempDir(), name)
	r.git("init", "-q", "--bare", dir)
	r.git("remote", "add", name, dir)
}

// pushing is the arguments that run koryph push confirming main's id.
func (r *repo) pushing(t *testing.T) []string {
	return []string{"CONFIRM=" + r.id(t, "main")[:12], "koryph", "push"}
}

// building approves plan slug, whose files are the Makefile (not direct on main), and commits a
// change to it on plan/slug.
func (r *repo) building(t *testing.T, slug string) {
	r.approved(t, slug, "size: 1000\nfiles:\n  - Makefile\nverify: []\n")
	r.git("switch", "-q", "-c", "plan/"+slug)
	r.stage("Makefile", "all:\n# "+slug+"\n")
	r.commit(t)
	r.git("switch", "-q", "main")
}

func TestPush(t *testing.T) {
	r := newRepo(t)
	r.remote(t, "origin")
	r.write("note.md", "fine\nFix cycles: 0\n")
	t.Run("koryph push without the hooks is refused before it lists anything", func(t *testing.T) {
		r.fails(
			t,
			`^koryph push: refused the push: the hooks are not enabled in this clone[^\n]*Next: koryph setup \(owner\)\n$`,
			refusal,
			r.pushing(t)...)
	})
	r.git("config", "--unset", "core.hooksPath")
	r.git("koryph", "setup")
	t.Run("make push with a wrong CONFIRM refuses", func(t *testing.T) {
		r.fails(t, "does not match", refusal, "CONFIRM=0000000", "koryph", "push")
	})
	t.Run("make push pushes a fast-forward", func(t *testing.T) { r.ok(t, r.pushing(t)...) })

	r.building(t, "p")
	r.ok(t, merging("p", "CONFIRM="+r.id(t, "plan/p")[:12])...)
	r.stage("docs/user/d.md", "d\n")
	r.ok(t, "commit", "-q", "-m", "docs(user): add d")
	t.Run("a merged plan and the owner's direct commits push", func(t *testing.T) {
		r.ok(t, r.pushing(t)...)
		if out := r.ok(t, "ls-remote", "origin", "main"); !strings.HasPrefix(out, r.id(t, "main")) {
			t.Errorf("origin has %s", out)
		}
	})
	t.Run("nothing to push says so", func(t *testing.T) {
		if out := r.ok(t, "koryph", "push"); out != "nothing to push\n" {
			t.Errorf("output:\n%s", out)
		}
	})

	r.git("switch", "-q", "-c", "side")
	r.stage("Makefile", "all:\n# side\n")
	r.git("commit", "-q", "--no-verify", "-m", "build: side")
	r.git("switch", "-q", "main")
	r.git("cherry-pick", "side")
	t.Run("a cherry-picked commit on main is refused at push, naming it", func(t *testing.T) {
		r.fails(
			t,
			"(?m)^koryph pre-push: refused the push: commit "+r.id(t, "main")[:12]+" changes files outside",
			refusal,
			r.pushing(t)...)
	})
	t.Run("a first push to an empty remote is not walked", func(t *testing.T) {
		r.remote(t, "other")
		r.ok(t, "push", "-q", "other", "main")
	})

	r.git("reset", "-q", "--hard", "origin/main")
	r.git("revert", "--no-commit", strings.TrimSpace(r.ok(t, "log", "-1", "--format=%H", "--", "Makefile")))
	r.git("commit", "-q", "--no-verify", "-m", "revert: p")
	t.Run("a reverted commit on main is refused at push", func(t *testing.T) {
		r.fails(
			t,
			"(?m)^koryph pre-push: refused the push: commit "+r.id(t, "main")[:12]+" changes files outside",
			refusal,
			"push",
			"-q",
			"origin",
			"main",
		)
	})

	r.git("reset", "-q", "--hard", "origin/main")
	r.building(t, "q")
	r.git("merge", "-q", "--ff-only", "plan/q")
	t.Run("a plan's commits without their done commit are refused", func(t *testing.T) {
		r.fails(
			t,
			"(?m)^koryph pre-push: refused the push: the commits of plans/q.md "+
				"are not followed by its signed done commit \\(at "+r.id(t, "main")[:12]+"\\)",
			refusal,
			r.pushing(t)...)
	})
	r.stage("plans/b.md", "b\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(plans): mark b done\n\nPlan: plans/q.md")
	r.stage("plans/q.md", "q\n")
	r.git(
		"-c",
		"gpg.format=ssh",
		"-c",
		"user.signingkey="+filepath.Join(keys, "key"),
		"commit",
		"-q",
		"-S",
		"--no-verify",
		"-m",
		"docs(plans): mark q done",
		"--trailer",
		"Base: "+r.id(t, "main~2"),
	)
	t.Run("a done record for another plan inside a run is refused", func(t *testing.T) {
		r.fails(
			t,
			"(?m)^koryph pre-push: refused the push: commit "+r.id(t, "main~1")[:12]+" has the subject of a done record",
			refusal,
			r.pushing(t)...)
	})

	r.git("reset", "-q", "--hard", "origin/main")
	r.building(t, "s")
	r.git("merge", "-q", "--ff-only", "plan/s")
	r.write("plans/s.md", strings.Replace(r.ok(t, "show", "main:plans/s.md"), "status: approved", "status: done", 1))
	r.git(
		"-c",
		"gpg.format=ssh",
		"-c",
		"user.signingkey="+filepath.Join(keys, "stranger"),
		"commit",
		"-q",
		"-S",
		"--no-verify",
		"-am",
		"docs(plans): mark s done",
		"--trailer",
		"Base: "+r.id(t, "main~1"),
	)
	t.Run("a done commit signed by a key in neither list is refused", func(t *testing.T) {
		r.fails(
			t,
			"(?m)^koryph pre-push: refused plans/s.md: it was last changed by "+r.id(t, "main")[:7]+", which is not signed",
			refusal,
			r.pushing(t)...)
	})
	r.git("reset", "-q", "--hard", "origin/main")
	r.approved(t, "u", plain)
	r.startBranch("u")
	r.commit(t)
	r.git("switch", "-q", "main")
	r.git("merge", "-q", "--ff-only", "plan/u")
	r.write("plans/u.md", strings.Replace(r.ok(t, "show", "main:plans/u.md"), "status: approved", "status: done", 1))
	r.git("commit", "-q", "--no-verify", "-am", "docs(plans): mark u done", "--trailer", "Base: "+r.id(t, "main~1"))
	t.Run("an unsigned done commit of a plan whose files are all direct is refused", func(t *testing.T) {
		r.fails(
			t,
			"(?m)^koryph pre-push: refused plans/u.md: it was last changed by "+r.id(t, "main")[:7]+", which is not signed",
			refusal,
			r.pushing(t)...)
	})
	r.git("reset", "-q", "--hard", "origin/main")
	r.building(t, "c")
	r.git("cherry-pick", "plan/c")
	r.ok(t, merging("c", "CONFIRM="+r.rebased(t, "c")[:12])...)
	t.Run("a commit cherry-picked from a plan branch before its merge is refused at push", func(t *testing.T) {
		r.fails(t, "(?m)^koryph pre-push: refused the push: .*plans/c.md", refusal, r.pushing(t)...)
	})

	r.git("reset", "-q", "--hard", "origin/main")
	r.stage("koryph.toml", "[workflow]\ndirect_on_main = [\"*\"]\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: everything is direct")
	r.git("push", "-q", "--no-verify", "origin", "main")
	r.stage("trust/delegates", "# delegates\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: add delegates")
	t.Run("a trust/ change on main is refused at push even when direct_on_main is everything", func(t *testing.T) {
		r.fails(
			t,
			"(?m)^koryph pre-push: refused the push: commit "+r.id(t, "main")[:12]+" changes files outside",
			refusal,
			"push",
			"-q",
			"origin",
			"main",
		)
	})

	for _, p := range []string{
		".agents/skills", ".agents/skills/x/SKILL.md", ".agents/skills.lock", ".claude/skills", ".gitattributes",
		".agents/.gitattributes",
	} {
		r.git("reset", "-q", "--hard", "origin/main")
		r.stage(p, "x\n")
		r.git("commit", "-q", "--no-verify", "-m", "chore: add "+p)
		t.Run("a commit outside a plan that changes "+p+" is refused at push", func(t *testing.T) {
			r.fails(
				t,
				"(?m)^koryph pre-push: refused the push: commit "+r.id(t, "main")[:12]+" changes files outside",
				refusal,
				"push",
				"-q",
				"origin",
				"main",
			)
		})
	}
	r.git("reset", "-q", "--hard", "origin/main")
	r.approved(t, "skill", "size: 1000\nfiles:\n  - .agents/skills/x/*\nverify: []\n")
	r.git("switch", "-q", "-c", "plan/skill")
	r.stage(".agents/skills/x/SKILL.md", "# X\n")
	r.commit(t)
	r.git("switch", "-q", "main")
	r.ok(t, merging("skill", "CONFIRM="+r.id(t, "plan/skill")[:12])...)
	t.Run("a skill merged by a plan an approver signed pushes", func(t *testing.T) { r.ok(t, r.pushing(t)...) })
}

func TestPushDelegate(t *testing.T) {
	r := newRepo(t)
	r.remote(t, "origin")
	r.git("config", "--unset", "core.hooksPath")
	r.git("koryph", "setup")
	r.write("note.md", "fine\nFix cycles: 0\n")
	r.stage("trust/delegates", signer(t, "bot@example.com", "delegate"))
	r.stage("koryph.toml", "[autonomy]\nmerge = \"delegate\"\npush = \"delegate\"\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: delegate merges and pushes")
	r.git("push", "-q", "--no-verify", "origin", "main")
	delegate := "PLAN_SIGNING_KEY=" + filepath.Join(keys, "delegate")
	r.building(t, "d")
	r.ok(t, merging("d", delegate)...)
	t.Run("a delegate pushes without confirming when autonomy.push on main is delegate", func(t *testing.T) {
		r.ok(t, "koryph", "push")
	})

	r.building(t, "o")
	r.ok(t, merging("o", delegate)...)
	done := r.id(t, "main")
	r.stage("koryph.toml", "[autonomy]\nmerge = \"owner\"\npush = \"delegate\"\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: owner merges")
	t.Run("a delegate's done commit is refused once autonomy.merge on main is owner", func(t *testing.T) {
		r.fails(
			t,
			"(?m)^koryph pre-push: refused plans/o.md: it was last changed by "+done[:7]+", which is not signed",
			refusal,
			"koryph",
			"push",
		)
	})

	r.git("reset", "-q", "--hard", "origin/main")
	r.stage("koryph.toml", "[autonomy]\nmerge = \"delegate\"\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: owner pushes")
	t.Run("and is refused without CONFIRM while the setting is owner", func(t *testing.T) {
		r.fails(t, "there is no terminal to confirm on", refusal, "koryph", "push")
	})
}
