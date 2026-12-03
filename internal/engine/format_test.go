// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import "testing"

const unformatted, formatted = "# Title\n\n* bullet\n", "# Title\n\n- bullet\n"

func TestFormat(t *testing.T) {
	r := newRepo(t)
	r.stage("docs/user/fmt.md", unformatted)
	r.write("docs/user/fmt.md", formatted)
	t.Run("format check judges what is staged, not the working tree", func(t *testing.T) {
		r.refused(t, `staged files are not formatted.*Next: run koryph fmt and stage the result`, refusal)
		r.stage("docs/user/fmt.md", formatted)
		r.write("docs/user/fmt.md", unformatted)
		r.commit(t)
	})

	r = newRepo(t)
	r.write("koryph.toml", "[commit]\ntypes = [\"oops\"]\n[[format]]\nglob = \"*.bash\"\ncheck = [\"false\"]\nwrite = [\"false\"]\n")
	r.stage("docs/user/w.bash", "echo ok\n")
	t.Run("a koryph.toml in the working tree changes neither the commit rules nor the formatters", func(t *testing.T) { r.commit(t) })
	r.plan("b", "approved", true)
	r.git("switch", "-q", "-c", "plan/b")
	r.git("add", "koryph.toml")
	r.git("commit", "-q", "--no-verify", "-m", "chore: loosen koryph.toml on the branch")
	r.stage("docs/user/b.bash", "echo ok\n")
	t.Run("a koryph.toml committed on a plan branch is ignored too", func(t *testing.T) { r.commit(t) })

	r = newRepo(t)
	r.stage("koryph.toml", "[[format]]\nglob = \"*.bash\"\ncheck = [\"grep\", \"-qx\", \"ok\"]\nwrite = [\"true\"]\n")
	r.git("commit", "-q", "--no-verify", "-m", "chore: koryph.toml")
	r.stage("docs/user/u.bash", "nok\n")
	t.Run("a [[format]] entry makes the hook refuse an unformatted file of its glob", func(t *testing.T) {
		r.refused(t, "staged files are not formatted", refusal)
		r.stage("docs/user/u.bash", "ok\n")
		r.commit(t)
	})
	for _, c := range [][3]string{
		{"a [[format]] entry without write is refused", "glob = \"*.bash\"\ncheck = [\"true\"]", "needs glob, check and write"},
		{"a [[format]] glob with brackets is refused", "glob = \"*.[ch]\"\ncheck = [\"true\"]\nwrite = [\"true\"]", "not brackets"},
		{"a [[format]] check given as a string is refused", "glob = \"*.bash\"\ncheck = \"true\"\nwrite = [\"true\"]", `"format.check".*incompatible types`},
	} {
		r.stage("koryph.toml", "[[format]]\n"+c[1]+"\n")
		r.git("commit", "-q", "--no-verify", "-m", "chore: koryph.toml", "--", "koryph.toml")
		r.stage("docs/user/v.c", "v\n")
		t.Run(c[0], func(t *testing.T) { r.refused(t, c[2], refusal) })
	}
}

func TestLint(t *testing.T) {
	r := newRepo(t)
	r.write("unformatted.md", unformatted)
	r.write(".koryph/unformatted.md", unformatted)
	r.write("hook", "#!/bin/sh\nif true;then echo x;fi\n")
	t.Run("lint finds an unformatted project file", func(t *testing.T) {
		r.fails(t, `files are not formatted.*Next: run koryph fmt`, refusal, "koryph", "lint")
	})
	t.Run("fmt formats it and a shell hook and leaves the file under .koryph/ as it is", func(t *testing.T) {
		r.ok(t, "koryph", "fmt", ".koryph/unformatted.md", "unformatted.md", "hook")
		if r.read("unformatted.md") != formatted || r.read(".koryph/unformatted.md") != unformatted ||
			r.read("hook") != "#!/bin/sh\nif true; then echo x; fi\n" {
			t.Errorf("after fmt:\n%s\n.koryph/:\n%s", r.read("unformatted.md"), r.read(".koryph/unformatted.md"))
		}
	})
	r.write(".koryph/unformatted.md", unformatted)
	t.Run("lint ignores an unformatted file under .koryph/", func(t *testing.T) { r.ok(t, "koryph", "lint") })

	r.write("docs/README.md", "# Docs\n\n- [User](user/README.md)\n")
	r.write("docs/user/README.md", "# User\n\n`[Orphan](orphan.md)`\n\n```\n[Orphan](orphan.md)\n```\n")
	r.write("docs/user/orphan.md", "# Orphan\n")
	t.Run("lint refuses an unlisted docs page, though code names it", func(t *testing.T) {
		r.fails(t, "docs/user/README.md does not link orphan.md", refusal, "koryph", "lint")
	})
	r.write("docs/user/README.md", "# User\n\n- [Orphan](orphan.md)\n")
	t.Run("a real link satisfies the index", func(t *testing.T) { r.ok(t, "koryph", "lint") })
}
