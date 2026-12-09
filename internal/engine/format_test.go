// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"os"
	"path/filepath"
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
		"[commit]\ntypes = [\"oops\"]\n[[tool]]\nname = \"f\"\nglob = \"*.bash\"\ncheck = [\"false\"]\nwrite = [\"false\"]\n"+
			"commit = true\n",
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
	r.stage(
		"koryph.toml",
		"[[tool]]\nname = \"u\"\nglob = \"*.bash\"\ncheck = [\"grep\", \"-qx\", \"ok\"]\nwrite = [\"true\"]\ncommit = true\n",
	)
	r.git("commit", "-q", "--no-verify", "-m", "chore: koryph.toml")
	r.stage("docs/user/u.bash", "nok\n")
	t.Run("a [[tool]] entry with commit = true makes the hook refuse an unformatted file of its glob", func(t *testing.T) {
		r.refused(t, "staged files are not formatted", refusal)
		r.stage("docs/user/u.bash", "ok\n")
		r.commit(t)
	})
	for _, c := range [][3]string{
		{"a [[tool]] entry without check is refused", "glob = \"*.bash\"\nwrite = [\"true\"]",
			"the \\[\\[tool\\]\\] entry v in koryph.toml on main needs a check"},
		{"a [[tool]] check that names no command is refused", "glob = \"*.bash\"\ncheck = [\"\"]",
			"the \\[\\[tool\\]\\] entry v in koryph.toml on main needs a check"},
		{"a [[tool]] glob with brackets is refused", "glob = \"*.[ch]\"\ncheck = [\"true\"]\nwrite = [\"true\"]",
			"the \\[\\[tool\\]\\] entry v in koryph.toml on main has a glob, which takes only \\* and \\?, not brackets"},
		{"a [[tool]] command is a list, not a shell line", "glob = \"*.bash\"\ncheck = \"true\"\nwrite = [\"true\"]",
			`"tool.check".*incompatible types`},
	} {
		r.stage("koryph.toml", "[[tool]]\nname = \"v\"\n"+c[1]+"\n")
		r.git("commit", "-q", "--no-verify", "-m", "chore: koryph.toml", "--", "koryph.toml")
		r.stage("docs/user/v.c", "v\n")
		t.Run(c[0], func(t *testing.T) { r.refused(t, c[2], refusal) })
	}
}

func TestTools(t *testing.T) {
	r := newRepo(t)
	// say is a command that appends what, then the files it was given, to .git/log, relative so the
	// fixture's lines stay within lint.width wherever the temporary directory is.
	say := func(what string) string {
		return fmt.Sprintf(`["sh", "-c", 'echo "%s [$*]" >> .git/log', "sh"]`, what)
	}
	log := filepath.Join(r.dir, ".git", "log")
	r.onMain("koryph.toml", "[[tool]]\nname = \"x\"\nglob = \"*.x\"\ncheck = "+say("check x")+"\nwrite = "+say("write x")+
		"\n[[tool]]\nname = \"y\"\nglob = \"*.x\"\ncheck = "+say("check y")+
		"\n[[tool]]\nname = \"none\"\nglob = \"*.none\"\ncheck = [\"false\"]\nwrite = [\"false\"]"+
		"\n[[tool]]\nname = \"top\"\ncheck = "+say("check top")+"\nwrite = "+say("write top")+"\n")
	r.write("a.x", "a\n")
	r.write("sub/b.x", "b\n")
	r.write("c.y", "c\n")
	r.write(".koryph/d.x", "d\n")
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"lint runs every check in order: two tools take one file, a tool without a glob takes none and one " +
			"whose glob matches nothing is skipped",
			[]string{"lint"}, "check x [a.x sub/b.x]\ncheck y [a.x sub/b.x]\ncheck top []\n"},
		{"fmt runs each write and not a check-only tool", []string{"fmt"}, "write x [a.x sub/b.x]\nwrite top []\n"},
		{"fmt with paths runs a tool only on those its glob matches and leaves out a tool without a glob",
			[]string{"fmt", "a.x", "c.y"}, "write x [a.x]\n"},
	} {
		os.Remove(log)
		t.Run(c.name, func(t *testing.T) {
			r.ok(t, append([]string{"koryph"}, c.args...)...)
			if got, _ := os.ReadFile(log); string(got) != c.want {
				t.Errorf("ran:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}

	r.onMain("koryph.toml", "[[tool]]\nname = \"w\"\nglob = \"*.x\"\ncheck = [\"false\"]\nwrite = [\"true\"]\n"+
		"[[tool]]\nname = \"v\"\ncheck = [\"false\"]\n")
	t.Run("a failing check is refused naming the tool, with koryph fmt next only when it has a write", func(t *testing.T) {
		r.fails(t, `(?m)refused the check: files are not formatted by w; files fail v\. `+
			`Next: run koryph fmt, then fix what v reports \(you\)$`, refusal, "koryph", "lint")
	})
	r.onMain("koryph.toml", "[[tool]]\nname = \"gone\"\ncheck = [\"koryph-no-such-tool\"]\n")
	t.Run("a command not on PATH is refused naming the tool", func(t *testing.T) {
		r.fails(t, `(?m)refused to run gone: koryph-no-such-tool is not on PATH\. Next: enter the dev shell \(you\)$`,
			refusal, "koryph", "lint")
	})

	r.onMain("koryph.toml", "[[tool]]\nname = \"ok\"\nglob = \"*.ok\"\ncheck = [\"grep\", \"-qx\", \"ok\"]\n"+
		"write = [\"true\"]\ncommit = true\n"+
		"[[tool]]\nname = \"vet\"\nglob = \"*.ok\"\ncheck = [\"grep\", \"-qv\", \"bad\"]\ncommit = true\n"+
		"[[tool]]\nname = \"never\"\nglob = \"*.ok\"\ncheck = [\"false\"]\n")
	r.stage("docs/user/a.ok", "bad\n")
	r.write("docs/user/a.ok", "ok\n")
	t.Run("the commit guard runs each commit = true tool on the staged content", func(t *testing.T) {
		r.refused(t, `(?m)refused the commit: staged files are not formatted by ok; staged files fail vet\. `+
			`Next: run koryph fmt, then fix what vet reports and stage the result \(you\)$`, refusal)
	})
	r.stage("docs/user/a.ok", "ok\n")
	r.write("docs/user/a.ok", "bad\n")
	t.Run("and not a tool without commit = true", func(t *testing.T) { r.commit(t) })

	for _, c := range [][3]string{
		{"an entry without a name is refused, naming its place", "[[tool]]\nname = \"a\"\ncheck = [\"true\"]\n" +
			"[[tool]]\ncheck = [\"true\"]\n", `the \[\[tool\]\] entry 2 in koryph\.toml on main needs a name`},
		{"two entries with one name are refused", "[[tool]]\nname = \"a\"\ncheck = [\"true\"]\n" +
			"[[tool]]\nname = \"a\"\ncheck = [\"false\"]\n",
			`the \[\[tool\]\] entry a in koryph\.toml on main has the name of an earlier entry`},
		{"commit = true without a glob is refused", "[[tool]]\nname = \"a\"\ncheck = [\"true\"]\ncommit = true\n",
			`the \[\[tool\]\] entry a in koryph\.toml on main runs in the commit guard only with a glob`},
	} {
		r.onMain("koryph.toml", c[1])
		t.Run(c[0], func(t *testing.T) {
			r.fails(t, `refused to use koryph\.toml: `+c[2]+`\. Next: ask the owner`, refusal, "koryph", "lint")
		})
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
