// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"strings"
	"testing"
)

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
	r.write(
		"koryph.toml",
		"[commit]\ntypes = [\"oops\"]\n[[format]]\nglob = \"*.bash\"\ncheck = [\"false\"]\nwrite = [\"false\"]\n",
	)
	r.stage("docs/user/w.bash", "echo ok\n")
	t.Run("nor change the commit rules or formatters", func(t *testing.T) { r.commit(t) })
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
		{"a [[format]] entry without write is refused", "glob = \"*.bash\"\ncheck = [\"true\"]",
			"needs glob, check and write"},
		{"a [[format]] glob with brackets is refused", "glob = \"*.[ch]\"\ncheck = [\"true\"]\nwrite = [\"true\"]",
			"not brackets"},
		{"a [[format]] command is a list, not a shell line", "glob = \"*.bash\"\ncheck = \"true\"\nwrite = [\"true\"]",
			`"format.check".*incompatible types`},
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

func TestWidth(t *testing.T) {
	r := newRepo(t)
	globs := "[refinement]\ntests = [\"*_test.go\"]\ndocs = [\"*.txt\"]\n" +
		"uncounted = [\"vendor/*\", \"trust/*\", \"koryph.toml\"]\n"
	r.onMain("koryph.toml", globs)
	x := func(n int) string { return strings.Repeat("x", n) }
	// Each case writes its files over the last's; only the lines named in want may be refused.
	for _, c := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"a line of 121 characters in a product file and in a test file is refused, naming file and line",
			map[string]string{"src/a.go": "package a\n" + x(121) + "\n", "src/a_test.go": x(121) + "\n"},
			`src/a\.go:2 is wider than lint\.width 120; src/a_test\.go:1 is wider than lint\.width 120`},
		{"a line of 120 characters passes",
			map[string]string{"src/a.go": x(120) + "\n" + x(121) + "\n", "src/a_test.go": x(120) + "\n"},
			`src/a\.go:2 is wider than lint\.width 120`},
		{"a tab counts as one character",
			map[string]string{"src/a.go": "\t" + x(119) + "\n\t" + x(120) + "\n"},
			`src/a\.go:2 is wider than lint\.width 120`},
		{"a multi-byte character counts as one",
			map[string]string{"src/a.go": strings.Repeat("é", 120) + "\n" + strings.Repeat("é", 121) + "\n"},
			`src/a\.go:2 is wider than lint\.width 120`},
		{"a doc file, an uncounted file and a file under plans/ are not checked",
			map[string]string{
				"notes.txt":   x(121) + "\n",
				"vendor/v.go": x(121) + "\n",
				"plans/p.go":  x(121) + "\n",
				"src/a.go":    x(121) + "\n",
			},
			`src/a\.go:1 is wider than lint\.width 120`},
	} {
		for path, content := range c.files {
			r.write(path, content)
		}
		t.Run(c.name, func(t *testing.T) {
			r.fails(t, `(?m)refused the check: `+c.want+`\. Next: split the wide lines \(you\)$`, refusal, "koryph", "lint")
		})
	}

	r.onMain("koryph.toml", globs+"[lint]\nwidth = 10\n")
	r.write("src/a_test.go", "package a\n")
	r.write("src/a.go", "package a\n"+x(10)+"\n"+x(11)+"\n")
	t.Run("a changed lint.width moves the limit", func(t *testing.T) {
		r.fails(t, `(?m)refused the check: src/a\.go:3 is wider than lint\.width 10\. Next`, refusal, "koryph", "lint")
	})
	r.onMain("koryph.toml", "")
	r.write("notes.txt", "\n")
	r.write("vendor/v.go", "\n")
	r.write("README.md", x(121)+"\n")
	r.write("src/a.go", x(121)+"\n")
	t.Run("on default settings a Markdown file is not measured and a product file is", func(t *testing.T) {
		r.fails(t, `(?m)refused the check: src/a\.go:1 is wider than lint\.width 120\. Next`, refusal, "koryph", "lint")
	})
	r.onMain("koryph.toml", "[lint]\nwidth = 0\n")
	t.Run("a width of 0 is refused", func(t *testing.T) {
		r.fails(t, `refused to use koryph\.toml: lint\.width on main must be above 0\.`, refusal, "koryph", "lint")
	})
}
