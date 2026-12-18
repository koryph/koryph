// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// approveAs is the arguments that run koryph approve slug, signing with throwaway key.
func approveAs(key, slug string) []string {
	return []string{"PLAN_SIGNING_KEY=" + filepath.Join(keys, key), "koryph", "approve", slug}
}

func TestApprove(t *testing.T) {
	r := newRepo(t)
	r.plan("t", "draft", false)
	t.Run("make approve signs the approval", func(t *testing.T) { r.ok(t, approveAs("key", "t")...) })
	t.Run("approval commit verifies as G", func(t *testing.T) {
		if out := r.ok(t, "-c", "gpg.ssh.allowedSignersFile=trust/approvers", "log", "-1", "--format=%G?"); out != "G\n" {
			t.Errorf("signature status: %s", out)
		}
	})
	t.Run("only the status line changes, and an approver's approval is not marked delegated", func(t *testing.T) {
		draft := strings.Replace(r.ok(t, "show", "HEAD~:plans/t.md"), "status: draft", "status: approved", 1)
		if out := r.ok(t, "show", "HEAD:plans/t.md"); out != draft {
			t.Errorf("plan:\n%s", out)
		}
		if out := r.ok(t, "log", "-1", "--format=%B"); out != "docs(plans): approve t\n\n" {
			t.Errorf("message:\n%s", out)
		}
	})
	approved := r.ok(t, "rev-parse", "main")
	t.Run("approving it again is refused, and main is unchanged", func(t *testing.T) {
		r.fails(t, `plans/t\.md on main already has status: approved`, refusal, approveAs("key", "t")...)
		if out := r.ok(t, "rev-parse", "main"); out != approved {
			t.Errorf("main moved to %s", out)
		}
	})

	r = newRepo(t)
	r.plan("k", "draft", false)
	draft := r.ok(t, "rev-parse", "HEAD")
	t.Run("approval signed by an unlisted SSH key is refused", func(t *testing.T) {
		r.fails(t, "not signed by a key in trust/approvers", refusal, approveAs("stranger", "k")...)
	})
	t.Run("approval signed by a key only in trust/authors is refused", func(t *testing.T) {
		r.fails(t, "not signed by a key in trust/approvers", refusal, approveAs("author", "k")...)
	})
	t.Run("a refused approval leaves main, the index and the plan unchanged", func(t *testing.T) {
		head, out, tree := r.ok(t, "rev-parse", "HEAD"), r.ok(t, "koryph", "status"), r.ok(t, "status", "--porcelain")
		if head != draft || out != "draft      plans/k.md\n" || tree != "" {
			t.Errorf("HEAD %s (was %s), status:\n%s\ngit status:\n%s", head, draft, out, tree)
		}
	})

	r.stage("plans/kXmd", "x")
	t.Run("make approve refuses when anything else is staged", func(t *testing.T) {
		r.fails(t, "changes in plans/kXmd", refusal, approveAs("key", "k")...)
	})
	r.git("reset", "-q", "--hard")
	r.write("plans/k.md", "x")
	t.Run("make approve refuses a working-tree-only change", func(t *testing.T) {
		r.fails(t, "changes in plans/k.md", refusal, approveAs("key", "k")...)
	})
	r.git("reset", "-q", "--hard")
	text := r.ok(t, "show", "HEAD:plans/k.md")
	r.stage("plans/k.md", "x")
	r.write("plans/k.md", text)
	t.Run("make approve refuses a staged edit the working tree undoes", func(t *testing.T) {
		r.fails(t, "changes in plans/k.md", refusal, approveAs("key", "k")...)
	})
	r.git("reset", "-q", "--hard")

	sizes := [][2]string{{"nosize", ""}, {"half", "size: 1.5\n"}, {"zero", "size: 0\n"}}
	for _, s := range sizes {
		r.stage("plans/"+s[0]+".md", "---\nstatus: draft\n"+s[1]+"files:\n  - docs/user/*\n---\n")
	}
	r.git("commit", "-q", "--no-verify", "-m", "docs(plans): add plans without a valid size")
	t.Run("make approve refuses a plan without size", func(t *testing.T) {
		for _, s := range sizes {
			r.fails(t, "states no size", refusal, approveAs("key", s[0])...)
		}
	})

	verifies := [][2]string{
		{"mapping", "verify:\n  - grep -q 'AC17: recorded run' f\n"},
		{"scalar", "verify: make test\n"},
		{"number", "verify:\n  - 1\n"},
		{"absent", ""},
	}
	for _, v := range verifies {
		r.stage("plans/"+v[0]+".md", "---\nstatus: draft\nsize: 1\nfiles:\n  - docs/user/*\n"+v[1]+"---\n")
	}
	r.stage("plans/quoted.md", "---\nstatus: draft\nsize: 1\nfiles:\n  - docs/user/*\n"+
		"verify:\n  - \"grep -q 'AC17: recorded run' f\"\n---\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(plans): add plans with each shape of verify:")
	before := r.id(t, "main")
	t.Run("make approve refuses a verify: that is not a list of strings, and main is unchanged", func(t *testing.T) {
		for _, v := range verifies {
			r.fails(t, `plans/`+v[0]+`\.md's verify: is not a list of commands`, refusal, approveAs("key", v[0])...)
		}
		if r.id(t, "main") != before {
			t.Errorf("main moved to %s", r.id(t, "main"))
		}
	})
	t.Run("a quoted entry holding ': ' is one command", func(t *testing.T) { r.ok(t, approveAs("key", "quoted")...) })
}

func TestDelegate(t *testing.T) {
	// delegating is a project whose trust/delegates lists the delegate's key and whose autonomy.approve on main
	// is setting.
	delegating := func(t *testing.T, setting string) *repo {
		r := newRepo(t)
		r.stage("trust/delegates", signer(t, "bot@example.com", "delegate"))
		r.onMain("koryph.toml", "[autonomy]\napprove = \""+setting+"\"\n")
		return r
	}
	for _, row := range []struct {
		name    string
		setting string // autonomy.approve on main
		key     string
		refusal string // the refusal expected, or "" when the key approves
	}{
		{name: "a delegate's key approves when autonomy.approve on main is delegate", setting: "delegate", key: "delegate"},
		{
			name:    "the same key is refused while the setting is owner",
			setting: "owner", key: "delegate", refusal: "not signed by a key in trust/approvers",
		},
		{
			name:    "an autonomy.approve other than owner or delegate is refused, naming the key",
			setting: "anyone", key: "key", refusal: "autonomy.approve on main must be owner or delegate",
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			r := delegating(t, row.setting)
			r.plan("d", "draft", false)
			if row.refusal != "" {
				r.fails(t, row.refusal, refusal, approveAs(row.key, "d")...)
				return
			}
			r.ok(t, approveAs(row.key, "d")...)
			t.Run("and the approval commit carries the Delegated trailer", func(t *testing.T) {
				if out := r.ok(t, "log", "-1", "--format=%(trailers:only)"); out != "Delegated: approve\n\n" {
					t.Errorf("trailers:\n%s", out)
				}
			})
		})
	}

	// Work under a delegate's approval, once autonomy.approve on main is owner again.
	r := delegating(t, "delegate")
	r.plan("d", "draft", false)
	r.ok(t, approveAs("delegate", "d")...)
	r.onMain("koryph.toml", "[autonomy]\napprove = \"owner\"\n")
	r.startBranch("d")
	for _, row := range []struct{ name, tree string }{
		{"work under a delegated approval is refused once the setting on main is owner again", ""},
		{"an autonomy setting in the working tree changes nothing", "[autonomy]\napprove = \"delegate\"\n"},
	} {
		if row.tree != "" {
			r.write("koryph.toml", row.tree)
		}
		t.Run(row.name, func(t *testing.T) { r.refused(t, "not signed by a key in trust/approvers", refusal) })
	}

	// The globs that reach a protected path are TestProtected's; this is the approve step's one row.
	r = delegating(t, "delegate")
	r.plan("p", "draft", false, "docs/user/*", "trust/*")
	t.Run("a delegate cannot approve a plan whose files reach trust/", func(t *testing.T) {
		r.fails(t, "not signed by a key in trust/approvers", refusal, approveAs("delegate", "p")...)
	})
}

// usageCases runs koryph with each of cases' arguments outside any clone and checks that each prints
// only line on standard error, with exit status 2.
func usageCases(t *testing.T, line string, cases ...[]string) {
	for _, args := range cases {
		t.Run(fmt.Sprintf("%q is refused with the usage line", args), func(t *testing.T) {
			out, errOut, code := stdoutOf(t, t.TempDir(), "koryph", args...)
			if code != 2 || out != "" || errOut != line+"\n" {
				t.Errorf("status %d, standard output %q, standard error %q", code, out, errOut)
			}
		})
	}
}

func TestApproveUsage(t *testing.T) {
	usageCases(t, "usage: koryph approve PLAN",
		[]string{"approve"}, []string{"approve", "a", "b"}, []string{"approve", "--help"}, []string{"approve", "-h"},
		[]string{"approve", "a", "--help"}, []string{"approve", "--dry-run"})
}
