// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/koryph/koryph/internal/report"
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
	r.cleanNote()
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
	r.onMain("koryph.toml", "[workflow]\ndirect_on_main = [\"*\"]\n")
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

	approvers := r.ok(t, "show", "main:trust/approvers")
	trusted := "size: 1000\nfiles:\n  - trust/approvers\nverify: []\n"
	r.approved(t, "vouch", trusted)
	r.git("switch", "-q", "-c", "plan/vouch")
	r.stage("trust/approvers", approvers+signer(t, "stranger@example.com", "stranger"))
	r.commit(t)
	r.git("switch", "-q", "main")
	r.git("merge", "-q", "--ff-only", "plan/vouch")
	r.write(
		"plans/vouch.md",
		strings.Replace(r.ok(t, "show", "main:plans/vouch.md"), "status: approved", "status: done", 1),
	)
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
		"docs(plans): mark vouch done",
		"--trailer",
		"Base: "+r.id(t, "main~1"),
	)
	t.Run("a done commit signed by a key its own plan adds to trust/approvers is refused", func(t *testing.T) {
		r.fails(
			t,
			"(?m)^koryph pre-push: refused plans/vouch.md: it was last changed by "+r.id(t, "main")[:7]+", which is not signed",
			refusal,
			r.pushing(t)...)
	})

	r.git("reset", "-q", "--hard", "origin/main")
	r.approved(t, "rotate", trusted)
	r.git("switch", "-q", "-c", "plan/rotate")
	r.stage("trust/approvers", strings.Replace(approvers, signer(t, "test@example.com", "key"),
		signer(t, "test@example.com", "stranger"), 1))
	r.commit(t)
	r.git("switch", "-q", "main")
	r.ok(t, merging("rotate", "CONFIRM="+r.id(t, "plan/rotate")[:12])...)
	t.Run("a done commit pushes after its plan replaces the key that signed it", func(t *testing.T) {
		r.ok(t, r.pushing(t)...)
	})
}

func TestPushFetch(t *testing.T) {
	r := newRepo(t)
	r.git("config", "--unset", "core.hooksPath")
	r.git("koryph", "setup")
	r.git("remote", "add", "origin", "ssh://git@origin.invalid/p.git")
	t.Run("an origin that rejects the key is refused with git's own output", func(t *testing.T) {
		r.fails(
			t,
			`(?s)Permission denied \(publickey\)\..*\n`+
				`koryph push: refused the push: git fetch origin did not succeed \(output above\)`,
			refusal,
			"GIT_SSH_COMMAND=echo 'Permission denied (publickey).' >&2; exit 255 #",
			"GIT_ALLOW_PROTOCOL=ssh",
			"koryph",
			"push",
		)
	})
	r.git("remote", "set-url", "origin", filepath.Join(r.dir, "missing"))
	t.Run("an origin that does not exist is refused with git's own output", func(t *testing.T) {
		r.fails(
			t,
			`(?s)does not appear to be a git repository.*git fetch origin did not succeed`,
			refusal,
			"GIT_ALLOW_PROTOCOL=file",
			"koryph",
			"push",
		)
	})
}

func TestPushDelegate(t *testing.T) {
	delegate := "PLAN_SIGNING_KEY=" + filepath.Join(keys, "delegate")
	both := "[autonomy]\nmerge = \"delegate\"\npush = \"delegate\"\n"
	// step runs one of a row's steps, which must succeed, and names it when it does not.
	step := func(t *testing.T, r *repo, what string, args ...string) {
		if out, err := r.try(args...); err != nil {
			t.Fatalf("%s: %v\n%s", what, err, out)
		}
	}
	for _, row := range []struct {
		name     string
		settings string // koryph.toml on main and origin before the row's steps
		// arrange takes the row's steps and gives the refusal koryph push must give, or "" when it pushes.
		arrange func(t *testing.T, r *repo) string
	}{
		{
			name:     "a delegate's done commit pushes after a later plan sets autonomy.merge to owner",
			settings: both,
			arrange: func(t *testing.T, r *repo) string {
				r.building(t, "o")
				step(t, r, "the delegate's merge of o", merging("o", delegate)...)
				r.approved(t, "owner", "size: 1000\nfiles:\n  - koryph.toml\n  - plans/o.md\nverify: []\n")
				r.git("switch", "-q", "-c", "plan/owner")
				r.stage("koryph.toml", "[autonomy]\nmerge = \"owner\"\npush = \"delegate\"\n")
				// o's plan at the tip reaches a protected path, so only o's plan at its Base: lets the delegate count.
				r.stage(
					"plans/o.md",
					strings.Replace(r.ok(t, "show", "main:plans/o.md"), "  - Makefile", "  - trust/approvers", 1),
				)
				r.commit(t)
				r.git("switch", "-q", "main")
				step(t, r, "the approver's merge of the plan that sets autonomy.merge to owner", merging("owner")...)
				return ""
			},
		},
		{
			name:     "a delegate's done commit is refused when autonomy.merge became delegate after its Base",
			settings: "[autonomy]\nmerge = \"owner\"\npush = \"delegate\"\n",
			arrange: func(t *testing.T, r *repo) string {
				r.building(t, "late")
				r.git("merge", "-q", "--ff-only", "plan/late")
				r.write(
					"plans/late.md",
					strings.Replace(r.ok(t, "show", "main:plans/late.md"), "status: approved", "status: done", 1),
				)
				r.git(
					"-c",
					"gpg.format=ssh",
					"-c",
					"user.signingkey="+filepath.Join(keys, "delegate"),
					"commit",
					"-q",
					"-S",
					"--no-verify",
					"-am",
					"docs(plans): mark late done",
					"--trailer",
					"Base: "+r.id(t, "main~1"),
				)
				done := r.id(t, "main")
				r.approved(t, "back", "size: 1000\nfiles:\n  - koryph.toml\nverify: []\n")
				r.git("switch", "-q", "-c", "plan/back")
				r.stage("koryph.toml", both)
				r.commit(t)
				r.git("switch", "-q", "main")
				r.ok(t, merging("back", "CONFIRM="+r.id(t, "plan/back")[:12])...)
				return "(?m)^koryph pre-push: refused plans/late.md: it was last changed by " + done[:7] + ", which is not signed"
			},
		},
		{
			name:     "and is refused without CONFIRM while the setting is owner",
			settings: both,
			arrange: func(t *testing.T, r *repo) string {
				r.onMain("koryph.toml", "[autonomy]\nmerge = \"delegate\"\n")
				return "there is no terminal to confirm on"
			},
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			r := newRepo(t)
			r.remote(t, "origin")
			r.git("config", "--unset", "core.hooksPath")
			r.git("koryph", "setup")
			r.cleanNote()
			r.stage("trust/delegates", signer(t, "bot@example.com", "delegate"))
			r.onMain("koryph.toml", row.settings)
			r.git("push", "-q", "--no-verify", "origin", "main")
			if why := row.arrange(t, r); why == "" {
				step(t, r, "the delegate's push, without confirming", "koryph", "push")
			} else {
				r.fails(t, why, refusal, "koryph", "push")
			}
		})
	}
}

// TestPushActions: a commit is judged at push by the actions of its parent, or of its Base:, not by today's.
func TestPushActions(t *testing.T) {
	direct, delegated := "[workflow]\ndirect_on_main = [\"*\"]\n", "[autonomy]\nmerge = \"delegate\"\n"
	for _, row := range []struct {
		name          string
		before, after string // koryph.toml before the change, and as a later plan leaves it
		delegate      bool   // the change is a plan's, its done record a delegate's; else a direct commit
		refused       bool
	}{
		{"a direct change of an action's file is refused after a later plan removed the action",
			direct + deploying, direct, false, true},
		{"a direct change passes when the action came later", direct, direct + deploying, false, false},
		{"a delegate's done record is refused after a later plan removed the action",
			delegated + deploying, delegated, true, true},
	} {
		t.Run(row.name, func(t *testing.T) {
			r := newRepo(t)
			r.remote(t, "origin")
			r.git("config", "--unset", "core.hooksPath")
			r.git("koryph", "setup")
			r.cleanNote()
			r.stage("trust/delegates", signer(t, "bot@example.com", "delegate"))
			r.onMain("koryph.toml", row.before)
			r.approved(t, "lib", "size: 1000\nfiles:\n  - scripts/*\nverify: []\n")
			r.git("push", "-q", "--no-verify", "origin", "main")
			why := " changes files outside"
			if row.delegate {
				base := r.id(t, "main")
				r.git("switch", "-q", "-c", "plan/lib")
				r.stage("scripts/lib.sh", "x\n")
				r.commit(t)
				r.git("switch", "-q", "main")
				r.git("merge", "-q", "--ff-only", "plan/lib")
				r.markedDone(t, "lib", "Base: "+base, "delegate")
				why = ", which is not signed"
			} else {
				r.onMain("scripts/lib.sh", "x\n")
			}
			changed := r.id(t, "main")[:7]
			r.approved(t, "later", "size: 1000\nfiles:\n  - koryph.toml\nverify: []\n")
			r.git("switch", "-q", "-c", "plan/later")
			r.stage("koryph.toml", row.after)
			r.commit(t)
			r.git("switch", "-q", "main")
			r.ok(t, merging("later", "CONFIRM="+r.id(t, "plan/later")[:12])...)
			if row.refused {
				r.fails(t, changed+"[0-9a-f]*"+why, refusal, r.pushing(t)...)
			} else {
				r.ok(t, r.pushing(t)...)
			}
		})
	}
}

func TestConfirmAnswer(t *testing.T) {
	// A refusal's line and status, as report.Exit maps them; nil when the answer is taken.
	type stop struct {
		Msg    string
		Status int
	}
	stopped := func(answer string) any {
		err := report.Answered("the push", strings.NewReader(answer))
		if err == nil {
			return nil
		}
		return stop{err.Error(), report.Exit(report.IO{Err: io.Discard}, "push", err)}
	}
	for _, a := range []string{"y", "Y", "yes", "YES", "Yes", " y "} {
		for _, answer := range []string{a, a + "\n"} {
			t.Run(fmt.Sprintf("%q is taken", answer), func(t *testing.T) {
				if s := stopped(answer); s != nil {
					t.Errorf("stopped with %v", s)
				}
			})
		}
	}
	want := stop{
		Msg:    "refused the push: it was not confirmed, so nothing was done. Next: run it again and answer y (owner)",
		Status: report.Refused,
	}
	for _, answer := range []string{"", "\n", "n", "no", "ye", "yy", "yess", "yes please", "n\ny"} {
		t.Run(fmt.Sprintf("%q is refused", answer), func(t *testing.T) {
			if s := stopped(answer); s != want {
				t.Errorf("stopped with %v, want %v", s, want)
			}
		})
	}
}
