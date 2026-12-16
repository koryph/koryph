// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiff(t *testing.T) {
	r, stub := newRepo(t), t.TempDir()
	_ = os.WriteFile(
		filepath.Join(stub, "delta"),
		[]byte("#!/bin/sh\necho \"$@\" >"+stub+"/args\ntee "+stub+"/input\n"),
		0o755,
	)
	read := func(name string) string { b, _ := os.ReadFile(filepath.Join(stub, name)); return string(b) }
	path := "PATH=" + stub + string(os.PathListSeparator) + os.Getenv("PATH")
	r.git("config", "color.diff", "always")
	r.startBranch("k")
	r.git("commit", "-q", "--no-verify", "-m", "docs(user): k") // setup only
	r.git("switch", "-q", "main")
	r.stage("docs/user/later.md", "later\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(user): later") // setup only

	want := r.ok(t, "diff", "--no-color", "--no-ext-diff", "main...plan/k")
	out := r.ok(t, path, "koryph", "diff", "k")
	t.Run("diff runs delta side by side on the plan's diff alone", func(t *testing.T) {
		if args, in := read("args"), read("input"); args != "--side-by-side\n" || in != want || out != want {
			t.Errorf("delta's arguments %q, input:\n%s\noutput:\n%s\nwanted:\n%s", args, in, out, want)
		}
	})
	t.Run("on main without a slug it is refused", func(t *testing.T) {
		r.fails(
			t,
			`checkout is on 'main', not a plan branch.*Next: name the plan: koryph diff <slug>`,
			refusal,
			path,
			"koryph",
			"diff",
		)
	})
	r.git("switch", "-q", "plan/k")
	_ = os.Remove(filepath.Join(stub, "input"))
	out = r.ok(t, path, "koryph", "diff")
	t.Run("without a slug on plan/k it shows plan/k", func(t *testing.T) {
		if in := read("input"); in != want || out != want {
			t.Errorf("delta's input:\n%s\noutput:\n%s\nwanted:\n%s", in, out, want)
		}
	})
	t.Run("without delta it is refused", func(t *testing.T) {
		r.fails(t, `delta is not on PATH.*Next: enter the dev shell`, refusal, "PATH="+t.TempDir(), "koryph", "diff", "k")
	})
}

func TestDiffUsage(t *testing.T) {
	usageCases(t, "usage: koryph diff [PLAN]",
		[]string{"diff", "a", "b"}, []string{"diff", "--help"}, []string{"diff", "-h"}, []string{"diff", "--stat"})
}
