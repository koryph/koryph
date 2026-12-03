// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiff(t *testing.T) {
	r, stub := newRepo(t), t.TempDir()
	_ = os.WriteFile(filepath.Join(stub, "delta"), []byte("#!/bin/sh\necho \"$@\" >"+stub+"/args\ncat >"+stub+"/input\n"), 0o755)
	read := func(name string) string { b, _ := os.ReadFile(filepath.Join(stub, name)); return string(b) }
	path := "PATH=" + stub + string(os.PathListSeparator) + os.Getenv("PATH")
	r.git("config", "color.diff", "always")
	r.startBranch("k")
	r.git("commit", "-q", "--no-verify", "-m", "docs(user): k") // setup only
	r.git("switch", "-q", "main")
	r.stage("docs/user/later.md", "later\n")
	r.git("commit", "-q", "--no-verify", "-m", "docs(user): later") // setup only

	r.ok(t, path, "koryph", "diff", "k")
	shown := read("input")
	t.Run("diff runs delta side by side on the plan's diff alone", func(t *testing.T) {
		if args := read("args"); args != "--side-by-side\n" {
			t.Errorf("delta's arguments: %q", args)
		}
		if !strings.Contains(shown, "+++ b/docs/user/k.md\n") || strings.Contains(shown, "later") || strings.Contains(shown, "\x1b") {
			t.Errorf("delta's input:\n%q", shown)
		}
	})
	t.Run("on main without a slug it is refused", func(t *testing.T) {
		r.fails(t, `checkout is on 'main', not a plan branch.*Next: name the plan: koryph diff <slug>`, refusal, path, "koryph", "diff")
	})
	r.git("switch", "-q", "plan/k")
	_ = os.Remove(filepath.Join(stub, "input"))
	r.ok(t, path, "koryph", "diff")
	t.Run("without a slug on plan/k it shows plan/k", func(t *testing.T) {
		if again := read("input"); again != shown {
			t.Errorf("delta's input:\n%q\nwanted:\n%q", again, shown)
		}
	})
	t.Run("without delta it is refused", func(t *testing.T) {
		r.fails(t, `delta is not on PATH.*Next: enter the dev shell`, refusal, "PATH="+t.TempDir(), "koryph", "diff", "k")
	})
}
