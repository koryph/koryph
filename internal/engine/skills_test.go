// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
)

// skill is a SKILL.md with front matter of name and description and a body.
func skill(name, description, body string) string {
	return "---\nname: " + name + "\ndescription: " + description + "\n---\n\n" + body
}

// A PNG's first bytes: its NUL makes git show the file as binary.
const png = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"

// skilled is a doctored clone whose main holds the skill good, a reference, an image and the link,
// and a linked worktree of it, entered, on the branch work.
func skilled(t *testing.T) (c, w *repo) {
	c = doctored(t)
	c.write(".agents/skills/good/SKILL.md", skill("good", "Checks the fixture.", "# Good\n\nRead the guide.\n"))
	c.write(".agents/skills/good/references/guide.md", "# Guide\n")
	c.write(".agents/skills/good/assets/logo.png", png)
	c.link("../.agents/skills", ".claude/skills")
	c.git("add", ".agents", ".claude")
	c.git("commit", "-q", "--no-verify", "-m", "test: the skill good")
	w = &repo{t, filepath.Join(t.TempDir(), "work")}
	c.git("worktree", "add", "-q", "-b", "work", w.dir)
	w.git("koryph", "enter")
	return c, w
}

// lockEntry is a lock's [[skill]] table for one fetched skill.
func lockEntry(name, source, path, ref, commit, tree string) string {
	return fmt.Sprintf("[[skill]]\nname = %q\nsource = %q\npath = %q\nref = %q\ncommit = %q\ntree = %q\n",
		name, source, path, ref, commit, tree)
}

// link makes path in r a symbolic link to target.
func (r *repo) link(target, path string) {
	if err := os.MkdirAll(filepath.Join(r.dir, filepath.Dir(path)), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(r.dir, path)); err != nil {
		r.t.Fatal(err)
	}
}

func (r *repo) remove(path string) {
	if err := os.RemoveAll(filepath.Join(r.dir, path)); err != nil {
		r.t.Fatal(err)
	}
}

// skillsLine runs doctor in r and returns its skills line; doctor must exit 0 with the OK verdict.
func (r *repo) skillsLine(t *testing.T) string {
	return regexp.MustCompile(`(?m)^.{6}skills.*$`).FindString(r.healthy(t))
}

// skillsFail runs doctor in r, whose skills line must be FAIL with why, and returns that line.
func (r *repo) skillsFail(t *testing.T, why string) string {
	return regexp.MustCompile(`(?m)^FAIL  skills.*$`).FindString(r.broken(t, "skills: .*"+why))
}

// reset returns the worktree to the fixture's commit, untracked files removed and .koryph/ kept.
func (r *repo) reset() {
	r.git("reset", "-q", "--hard", "main^{/^test: the skill good}")
	r.git("clean", "-q", "-fd")
}

func TestSkills(t *testing.T) {
	c, w := skilled(t)
	md := ".agents/skills/good/SKILL.md"
	t.Run("a skill written by hand, with no lock and no command, and an untracked one pass", func(t *testing.T) {
		w.write(".agents/skills/second/SKILL.md", skill("second", "Second.", "# Second\n"))
		if line := w.skillsLine(t); line != "ok    skills: good, second" {
			t.Errorf("skills: %q", line)
		}
	})
	w.reset()

	// Each refused content, the kind of exception that lifts it and the finding's text.
	contents := []struct {
		name, kind, why string
		change          func()
	}{
		{"the key allowed-tools", "allowed-tools", `skill "good" declares allowed-tools`, func() {
			w.write(md, "---\nname: good\ndescription: Good.\nallowed-tools: Bash\n---\n")
		}},
		{"the key hooks", "hooks", `skill "good" declares hooks`, func() {
			w.write(md, "---\nname: good\ndescription: Good.\nhooks: {}\n---\n")
		}},
		{"inline shell at a line's start", "shell", `skill "good" holds inline shell`, func() {
			w.write(md, skill("good", "Good.", "!`date`\n"))
		}},
		{"inline shell after a space", "shell", `skill "good" holds inline shell`, func() {
			w.write(md, skill("good", "Good.", "Today is !`date`\n"))
		}},
		{"inline shell after a tab", "shell", `skill "good" holds inline shell`, func() {
			w.write(md, skill("good", "Good.", "Today:\t!`date\n"))
		}},
		{"inline shell after a no-break space", "shell", `skill "good" holds inline shell`, func() {
			w.write(md, skill("good", "Good.", "Today\u00a0!`date`\n"))
		}},
		{"an indented ```! fence", "shell", `skill "good" holds inline shell`, func() {
			w.write(md, skill("good", "Good.", "  ```!\n  date\n  ```\n"))
		}},
		{"a file under scripts/", "scripts", `scripts/notes.txt" is a script`, func() {
			w.write(".agents/skills/good/scripts/notes.txt", "notes\n")
		}},
		{"an untracked file with an execute bit", "scripts", `references/run" is a script`, func() {
			w.write(".agents/skills/good/references/run", "run\n")
			if err := os.Chmod(filepath.Join(w.dir, ".agents/skills/good/references/run"), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{"a file the index holds as 100755", "scripts", `references/guide.md" is a script`, func() {
			w.git("update-index", "--chmod=+x", ".agents/skills/good/references/guide.md")
		}},
		{"a first line #!/bin/sh", "scripts", `references/tool.txt" is a script`, func() {
			w.write(".agents/skills/good/references/tool.txt", "#!/bin/sh\n")
		}},
		{"agents/openai.yaml", "allowed-tools", `agents/openai.yaml" declares tool dependencies`, func() {
			w.write(".agents/skills/good/agents/openai.yaml", "dependencies: {}\n")
		}},
	}
	for _, k := range contents {
		k.change()
		t.Run(k.name+" fails without an exception", func(t *testing.T) { w.skillsFail(t, regexp.QuoteMeta(k.why)) })
		other := map[bool]string{true: "hooks", false: "scripts"}[k.kind == "scripts"]
		for _, a := range []struct{ name, may, want string }{
			{"good", k.kind, ""}, {"good", other, k.why}, {"other", k.kind, k.why},
		} {
			c.onMain("koryph.toml", fmt.Sprintf("[[skill.allow]]\nname = %q\nmay = [%q]\nreason = \"r\"\n", a.name, a.may))
			t.Run(k.name+" with an exception for "+a.name+" to "+a.may, func(t *testing.T) {
				if a.want == "" {
					if line := w.skillsLine(t); line != "ok    skills: good" {
						t.Errorf("skills: %q", line)
					}
				} else {
					w.skillsFail(t, regexp.QuoteMeta(a.want))
				}
			})
		}
		c.onMain("koryph.toml", "")
		w.write("koryph.toml", fmt.Sprintf("[[skill.allow]]\nname = \"good\"\nmay = [%q]\nreason = \"r\"\n", k.kind))
		w.git("add", "koryph.toml")
		w.git("commit", "-q", "--no-verify", "-m", "test: an exception on the branch")
		t.Run(k.name+" with the exception committed only on the worktree's branch", func(t *testing.T) {
			w.skillsFail(t, regexp.QuoteMeta(k.why))
		})
		w.reset()
	}
	w.write(md, skill("good", "Good.", "KEY=!`x`\n"))
	t.Run("!` after another character is text", func(t *testing.T) {
		if line := w.skillsLine(t); line != "ok    skills: good" {
			t.Errorf("skills: %q", line)
		}
	})
	w.reset()
	c.onMain(
		"koryph.toml",
		"[[skill.allow]]\nname = \"good\"\nmay = [\"scripts\", \"allowed-tools\", \"hooks\", \"shell\"]\n"+
			"reason = \"r\"\n",
	)
	for _, key := range []string{"shell", "context", "agent", "model"} {
		w.write(md, "---\nname: good\ndescription: Good.\n"+key+": x\n---\n")
		t.Run("the key "+key+" fails with every kind allowed", func(t *testing.T) {
			w.skillsFail(t, `skill "good" declares `+key)
		})
	}
	c.onMain("koryph.toml", "")
	w.reset()
}

func TestSkillsHidden(t *testing.T) {
	_, w := skilled(t)
	guide := ".agents/skills/good/references/guide.md"
	w.write("outside.sh", "#!/bin/sh\n")
	w.link("../../../../outside.sh", ".agents/skills/good/references/run")
	t.Run("a link to a file that would fail names the link alone", func(t *testing.T) {
		if line := w.skillsFail(
			t,
			`"\.agents/skills/good/references/run" is a symbolic link`,
		); strings.Contains(
			line,
			"script",
		) {
			t.Errorf("skills: %q", line)
		}
	})
	w.reset()
	w.link("../../docs", ".agents/skills/linked")
	t.Run("a link in place of a skill's folder", func(t *testing.T) {
		w.skillsFail(t, `"\.agents/skills/linked" is a symbolic link`)
	})
	w.reset()
	w.write(".agents/skills/good/sub/run", "#!/bin/sh\n")
	w.git("update-index", "--add", "--cacheinfo", "160000,"+w.id(t, "HEAD")+",.agents/skills/good/sub")
	t.Run("a submodule entry names the entry alone", func(t *testing.T) {
		if line := w.skillsFail(t, `"\.agents/skills/good/sub" is a submodule entry`); strings.Contains(line, "script") {
			t.Errorf("skills: %q", line)
		}
	})
	w.reset()
	w.git("rm", "-r", "-q", "--cached", ".agents/skills")
	w.git("update-index", "--add", "--cacheinfo", "160000,"+w.id(t, "HEAD")+",.agents/skills")
	w.write(".agents/skills/good/run", "#!/bin/sh\n")
	t.Run("a submodule entry at .agents/skills itself names the entry alone", func(t *testing.T) {
		line := w.skillsFail(t, `"\.agents/skills" is a submodule entry`)
		if strings.Contains(line, "script") || strings.Contains(line, ".claude/skills") {
			t.Errorf("skills: %q", line)
		}
	})
	w.reset()
	for _, p := range []string{".agents/skills/good/.gitattributes", ".agents/skills/good/references/.gitattributes"} {
		w.write(p, "*.md diff\n")
		t.Run("a .gitattributes in the skill at "+p, func(t *testing.T) {
			w.skillsFail(t, regexp.QuoteMeta(fmt.Sprintf("%q can change how git shows the skill's files", p)))
		})
		w.reset()
	}
	for _, h := range []struct{ name, text, code string }{
		{"a tag character", "a\U000E0041b", "E0041"},
		{"a zero-width space", "a\u200bb", "200B"},
		{"a zero-width non-joiner", "a\u200cb", "200C"},
		{"a zero-width joiner", "a\u200db", "200D"},
		{"a byte order mark", "a\ufeffb", "FEFF"},
		{"a right-to-left override", "a\u202eb", "202E"},
		{"an escape character", "a\x1b[2Jb", "001B"},
		{"a lone carriage return", "safe\rhidden\n", "000D"},
		{"a NUL after 8,000 bytes", strings.Repeat("a", 8000) + "\x00", "0000"},
	} {
		w.write(guide, h.text)
		t.Run(h.name+" in a text file", func(t *testing.T) {
			w.skillsFail(t, regexp.QuoteMeta(fmt.Sprintf("%q holds U+%s", guide, h.code)))
		})
	}
	w.write(guide, "a\tb\r\nc\r\n")
	t.Run("tabs and CR LF line ends pass", func(t *testing.T) {
		if line := w.skillsLine(t); line != "ok    skills: good" {
			t.Errorf("skills: %q", line)
		}
	})
	w.reset()

	data := ".agents/skills/good/references/data.txt"
	hidden := "a\u200bb\x1bc\n"
	for _, b := range []struct{ name, attributes, content string }{
		{"a NUL among its first 8,000 bytes", "", "\x00" + hidden},
		{"-diff in the root .gitattributes", data + " -diff\n", hidden},
		{"binary in the root .gitattributes", data + " binary\n", hidden},
	} {
		w.write(".gitattributes", b.attributes)
		w.write(data, b.content)
		t.Run("a file git shows as binary for "+b.name+" passes", func(t *testing.T) {
			if line := w.skillsLine(t); line != "ok    skills: good" {
				t.Errorf("skills: %q", line)
			}
		})
	}
	w.write(".gitattributes", data+" diff\n")
	w.write(data, "\x00"+hidden)
	t.Run("a file with a NUL that the root .gitattributes gives diff is text", func(t *testing.T) {
		w.skillsFail(t, regexp.QuoteMeta(fmt.Sprintf("%q holds U+0000", data)))
	})
	w.reset()

	pipe := ".agents/skills/good/references/pipe"
	if err := syscall.Mkfifo(filepath.Join(w.dir, pipe), 0o644); err != nil {
		t.Fatal(err)
	}
	// Opening the pipe would block doctor, so a result shows it was not opened.
	t.Run("a named pipe fails, naming it", func(t *testing.T) {
		w.skillsFail(t, regexp.QuoteMeta(fmt.Sprintf("%q is not a file, a directory or a link", pipe)))
	})
	w.reset()
}

func TestSkillsFormat(t *testing.T) {
	_, w := skilled(t)
	md := ".agents/skills/good/SKILL.md"
	long := func(n int, s string) string { return strings.Repeat(s, n) }
	for _, f := range []struct{ name, folder, content, why string }{
		{"no SKILL.md", "good", "", `skill "good" has no SKILL.md`},
		{"no front matter", "good", "# Good\n", `skill "good"'s SKILL.md opens with no front matter`},
		{"front matter that is not YAML", "good", "---\nname: good: x\n---\n", `skill "good"'s front matter does not parse`},
		{"a duplicated name", "good", "---\nname: good\nname: good\ndescription: Good.\n---\n", "does not parse"},
		{
			"a key that is not a string", "good", "---\nname: good\ndescription: Good.\n123: value\n---\n",
			`skill "good"'s front matter has a key that is not a string`,
		},
		{"no name", "good", "---\ndescription: Good.\n---\n", `skill "good" has no name that is a string`},
		{"name: 123 in a folder 123", "123", skill("123", "Good.", ""), `skill "123" has no name that is a string`},
		{
			"a name other than the folder's", "good", skill("other", "Good.", ""),
			`skill "good"'s name is not its folder's name`,
		},
		{"an upper-case name", "good", skill("Good", "Good.", ""), `skill "good"'s name is not 1 to 64 characters`},
		{"a name of 65 characters", "good", skill(long(65, "a"), "Good.", ""), `skill "good"'s name is not 1 to 64`},
		{"no description", "good", "---\nname: good\n---\n", `skill "good" has no description that is a string`},
		{"description: true", "good", skill("good", "true", ""), `skill "good" has no description that is a string`},
		{"an empty description", "good", skill("good", `""`, ""), `skill "good"'s description is empty`},
		{"a description of 1,025 characters", "good", skill("good", long(1025, "a"), ""), "over 1,024 characters"},
	} {
		if f.content == "" {
			w.remove(md)
		} else {
			w.write(".agents/skills/"+f.folder+"/SKILL.md", f.content)
		}
		t.Run(f.name+" fails", func(t *testing.T) { w.skillsFail(t, regexp.QuoteMeta(f.why)) })
		w.reset()
	}
	name := long(64, "a")
	w.write(".agents/skills/"+name+"/SKILL.md", skill(name, long(1024, "\u00e9"), ""))
	t.Run("a name of 64 characters and a description of 1,024 two-byte characters pass", func(t *testing.T) {
		if line := w.skillsLine(t); line != "ok    skills: "+name+", good" {
			t.Errorf("skills: %q", line)
		}
	})
	w.reset()

	for _, n := range []struct {
		lines int
		want  string
	}{{500, "ok    skills: good"}, {501, `warn  skills: skill "good"'s SKILL.md is over 500 lines`}} {
		w.write(md, skill("good", "Good.", long(n.lines-5, "line\n")))
		t.Run(fmt.Sprintf("a SKILL.md of %d lines", n.lines), func(t *testing.T) {
			if line := w.skillsLine(t); line != n.want {
				t.Errorf("skills: %q", line)
			}
		})
	}
	for _, n := range []struct {
		total int
		want  string
	}{{8000, "ok    skills: good, s1, s2, s3, s4, s5, s6, s7"}, {
		8001,
		"warn  skills: the skills' descriptions hold 8001 characters together, over 8,000",
	}} {
		w.write(md, skill("good", long(n.total-7000, "d"), ""))
		for i := 1; i <= 7; i++ {
			w.write(fmt.Sprintf(".agents/skills/s%d/SKILL.md", i), skill(fmt.Sprintf("s%d", i), long(1000, "d"), ""))
		}
		t.Run(fmt.Sprintf("eight skills whose descriptions hold %d characters", n.total), func(t *testing.T) {
			if line := w.skillsLine(t); line != n.want {
				t.Errorf("skills: %q", line)
			}
		})
	}
	w.reset()
}

func TestSkillsLink(t *testing.T) {
	c, w := skilled(t)
	for _, l := range []struct {
		name, why string
		change    func()
	}{
		{"missing", `is missing: make it with ln -s \.\./\.agents/skills \.claude/skills`, func() {
			w.remove(".claude/skills")
		}},
		{"a real directory", `is a real directory: move its skills into \.agents/skills/ in a plan`, func() {
			w.remove(".claude/skills")
			w.write(".claude/skills/good/SKILL.md", skill("good", "Good.", ""))
		}},
		{"a link to another directory", `links to "\.\./docs", not \.\./\.agents/skills`, func() {
			w.remove(".claude/skills")
			w.link("../docs", ".claude/skills")
		}},
		{"a link to the absolute path of .agents/skills", `links to "/.*", not \.\./\.agents/skills`, func() {
			w.remove(".claude/skills")
			w.link(filepath.Join(w.dir, ".agents/skills"), ".claude/skills")
		}},
		{"the right link untracked", "is not tracked as a symbolic link", func() {
			w.git("rm", "-q", "--cached", ".claude/skills")
		}},
		{"a plain file the index holds as 100644", "is not a symbolic link", func() {
			w.remove(".claude/skills")
			w.write(".claude/skills", "../.agents/skills")
			w.git("add", ".claude/skills")
		}},
		{"an untracked plain file", "is not a symbolic link", func() {
			w.git("rm", "-q", ".claude/skills")
			w.write(".claude/skills", "../.agents/skills")
		}},
	} {
		l.change()
		t.Run(".claude/skills "+l.name+" fails", func(t *testing.T) { w.skillsFail(t, `\.claude/skills `+l.why) })
		w.reset()
	}
	w.git("rm", "-q", "-r", ".agents", ".claude")
	t.Run("with no skill and no link the check passes", func(t *testing.T) {
		if line := w.skillsLine(t); line != "ok    skills: none" {
			t.Errorf("skills: %q", line)
		}
	})
	w.reset()

	t.Run("doctor names the skill and changes no file, index, ref or git config", func(t *testing.T) {
		snapshot := func() string {
			return c.state(".git/config", ".git/index", ".agents", ".claude") +
				c.ok(t, "--no-optional-locks", "status", "--porcelain") + c.ok(t, "for-each-ref")
		}
		before := snapshot()
		if line := c.skillsLine(t); line != "ok    skills: good" {
			t.Errorf("skills: %q", line)
		}
		if after := snapshot(); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})

	cloned := func(symlinks string) *repo {
		r := &repo{t, filepath.Join(t.TempDir(), "clone")}
		c.git("clone", "-q", "-c", "core.symlinks="+symlinks, c.dir, r.dir)
		r.git("config", "user.name", "test")
		r.git("config", "user.email", "test@example.com")
		r.git("koryph", "setup")
		r.git("koryph", "enter")
		return r
	}
	linked := cloned("true")
	fresh := &repo{t, filepath.Join(t.TempDir(), "fresh")}
	linked.git("worktree", "add", "-q", "-b", "fresh", fresh.dir)
	fresh.git("koryph", "enter")
	for _, r := range []*repo{linked, fresh} {
		t.Run(
			"a checkout with links holds the link and each file once, and passes: "+filepath.Base(r.dir),
			func(t *testing.T) {
				if mode := r.ok(t, "ls-files", "-s", ".claude/skills"); !strings.HasPrefix(mode, "120000 ") {
					t.Errorf(".claude/skills: %q", mode)
				}
				via, _ := filepath.EvalSymlinks(filepath.Join(r.dir, ".claude/skills"))
				direct, _ := filepath.EvalSymlinks(filepath.Join(r.dir, ".agents/skills"))
				if via != direct || direct == "" {
					t.Errorf(".claude/skills resolves to %q, not %q", via, direct)
				}
				if files := r.ok(t, "ls-files", ".agents", ".claude"); files != ".agents/skills/good/SKILL.md\n"+
					".agents/skills/good/assets/logo.png\n.agents/skills/good/references/guide.md\n.claude/skills\n" {
					t.Errorf("ls-files:\n%s", files)
				}
				if line := r.skillsLine(t); line != "ok    skills: good" {
					t.Errorf("skills: %q", line)
				}
			},
		)
	}
	t.Run("a checkout without symbolic links fails and says so", func(t *testing.T) {
		cloned("false").skillsFail(t, `\.claude/skills is a plain file: the checkout has no symbolic links and is not served`)
	})
}

func TestSkillLock(t *testing.T) {
	_, w := skilled(t)
	lock := ".agents/skills.lock"
	tree, commit := w.id(t, "HEAD:.agents/skills/good"), w.id(t, "HEAD")
	entry := func(name, tree string) string {
		return lockEntry(name, "https://example.com/skills.git", "skills/"+name, "HEAD", commit, tree)
	}
	w.write(lock, entry("good", tree))
	t.Run("a placed skill whose committed tree is its lock entry's passes", func(t *testing.T) {
		if line := w.skillsLine(t); line != "ok    skills: good" {
			t.Errorf("skills: %q", line)
		}
	})
	w.write(lock, entry("good", tree)+entry("gone", tree))
	t.Run("a lock entry whose folder is gone fails, naming the skill", func(t *testing.T) {
		w.skillsFail(t, `skill "gone" has a lock entry and no folder`)
	})
	w.write(lock, entry("good", w.id(t, "HEAD^{tree}")))
	t.Run("a committed folder whose tree is not its lock entry's fails, naming the skill", func(t *testing.T) {
		w.skillsFail(t, `skill "good"'s committed tree is not its lock entry's`)
	})
	w.write(lock, "[[skill]]\nname = \"good\"\n")
	t.Run("a lock that does not read fails", func(t *testing.T) { w.skillsFail(t, `\.agents/skills\.lock does not read`) })
	w.reset()
}
