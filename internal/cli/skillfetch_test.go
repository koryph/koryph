// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/koryph/koryph/assets"
)

// marker is in a published skill's description, its body and one file's name; no fetch may print it.
const marker = "zq-marker"

// safe matches a message that calls a skill safe.
var safe = regexp.MustCompile(`(?i)\bsafe\b`)

// network matches, in GIT_TRACE's output, a git command or helper that reaches another repository.
var network = regexp.MustCompile(`\bgit[- ](fetch|ls-remote|remote-[a-z]+|upload-pack)\b`)

// source is a publisher's repository at a file:// address; base is the commit publish starts from.
type source struct {
	*repo
	address, base string
}

// published is a source whose base holds the skill good under skills/, with a reference and an image, and a
// README outside it.
func published(t *testing.T) *source {
	s := &source{repo: &repo{t, t.TempDir()}}
	s.address = "file://" + s.dir
	s.git("init", "-q", "-b", "main")
	s.git("config", "user.name", "publisher")
	s.git("config", "user.email", "publisher@example.com")
	s.write("README.md", "# Skills\n")
	s.write("skills/good/SKILL.md", skill("good", "Checks the fixture "+marker+".", "# Good\n\n"+marker+"\n"))
	s.write("skills/good/references/"+marker+".md", "# Guide\n")
	s.write("skills/good/assets/logo.png", png)
	s.git("add", "-A")
	s.git("commit", "-q", "-m", "skills")
	s.base = s.id(t, "HEAD")
	return s
}

// publish commits change on the source's base and returns the new commit.
func (s *source) publish(change func()) string {
	s.git("reset", "-q", "--hard", s.base)
	s.git("clean", "-q", "-fdx")
	change()
	s.git("add", "-A")
	s.git("commit", "-q", "--allow-empty", "-m", "change")
	return s.id(s.t, "HEAD")
}

// sourced is a doctored clone whose main lists s's address in skill.sources.
func sourced(t *testing.T) (*repo, *source) {
	c, s := doctored(t), published(t)
	c.onMain("koryph.toml", "[skill]\nsources = [\""+s.address+"\"]\n")
	return c, s
}

// fetched runs koryph skill fetch in r with args, leading KEY=value arguments its environment, and returns its
// output and exit status.
func (r *repo) fetched(args ...string) (string, int) {
	i := slices.IndexFunc(args, func(a string) bool { return !strings.Contains(a, "=") || strings.HasPrefix(a, "-") })
	out, err := r.try(slices.Concat(args[:i], []string{"koryph", "skill", "fetch"}, args[i:])...)
	return out, exitStatus(err)
}

func exitStatus(err error) int {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	return 0
}

// pinned is the pins: block a fetch printed, and its commit and tree.
func pinned(t *testing.T, out string) (block, commit, tree string) {
	block = regexp.MustCompile(`(?m)^pins:\n(?:  .*\n)+`).FindString(out)
	if block == "" {
		t.Fatalf("no pins: block in:\n%s", out)
	}
	return block, pinField(block, "commit"), pinField(block, "tree")
}

// pinField is the value of key in a pins: block's first pin.
func pinField(block, key string) string {
	m := regexp.MustCompile(`(?m)^  (?:- |  )` + key + `: (.*)$`).FindStringSubmatch(block)
	if m == nil {
		return ""
	}
	return strings.Trim(m[1], `"'`)
}

// readers are the two git commands a fetch printed, each without its leading git.
func readers(out string) [][]string {
	var commands [][]string
	for _, m := range regexp.MustCompile(`(?m)^  git (.*)$`).FindAllStringSubmatch(out, -1) {
		commands = append(commands, strings.Fields(m[1]))
	}
	return commands
}

// objects is git count-objects' report of r's object store.
func (r *repo) objects(t *testing.T) string { return r.ok(t, "count-objects", "-v") }

// pinPlan commits on main a draft plan slug listing files and carrying the pins: block, and approves it with our
// approver's key.
func (r *repo) pinPlan(t *testing.T, slug string, files []string, block string) {
	r.onMain("plans/"+slug+".md", "---\nissue: none\nspec: none\nstatus: draft\nsize: 100\nfiles:\n  - "+
		strings.Join(files, "\n  - ")+"\n"+block+"verify: []\n---\n\n# "+slug+"\n")
	r.ok(t, approveAs("key", slug)...)
}

// install commits on main, past the guards, the tree a pins: block names as skill name with its lock entry and
// the link.
func (r *repo) install(t *testing.T, name, block string) {
	r.git("read-tree", "--prefix=.agents/skills/"+name+"/", "-u", pinField(block, "tree"))
	r.write(".agents/skills.lock", lockEntry(name, pinField(block, "source"), pinField(block, "path"),
		pinField(block, "ref"), pinField(block, "commit"), pinField(block, "tree")))
	if _, err := os.Lstat(filepath.Join(r.dir, ".claude/skills")); err != nil {
		r.link("../.agents/skills", ".claude/skills")
	}
	r.git("add", ".agents", ".claude")
	r.git("commit", "-q", "--no-verify", "-m", "test: install "+name)
}

func TestSkillSources(t *testing.T) {
	c, s := doctored(t), published(t)
	c.plan("p", "draft", false)
	for _, bad := range []struct {
		name, entries string
		place         int
	}{
		{"an scp-like address", `"git@example.com:skills.git"`, 1},
		{"a relative path", `"skills.git"`, 1},
		{"an http address", `"http://example.com/skills.git"`, 1},
		{"an ext:: address", `"ext::git-remote-x"`, 1},
		{"a leading -", `"--upload-pack=x"`, 1},
		{"a password", `"https://user:secret@example.com/skills.git"`, 1},
		{"a query", `"https://example.com/skills.git?x=1"`, 1},
		{"white space", `"https://example.com/my skills.git"`, 1},
		{"a duplicate", `"https://example.com/skills.git", "https://example.com/skills.git"`, 2},
	} {
		c.onMain("koryph.toml", "[skill]\nsources = ["+bad.entries+"]\n")
		t.Run(bad.name+" fails doctor's config check and the approval", func(t *testing.T) {
			why := fmt.Sprintf(`refused to use koryph\.toml: the skill\.sources entry %d on main `, bad.place)
			out := c.broken(t, "config: "+why)
			c.fails(t, why, refusal, approveAs("key", "p")...)
			if strings.Contains(out, "secret") {
				t.Errorf("doctor prints the password:\n%s", out)
			}
		})
	}
	c.onMain("koryph.toml", "[skill]\nsources = [\"https://example.com/skills.git\", "+
		"\"ssh://git@example.com/skills.git\", \"file:///srv/skills.git\"]\n")
	t.Run("an https, an ssh and a file address load", func(t *testing.T) {
		if out := c.ok(t, "koryph", "doctor"); !regexp.MustCompile(`(?m)^ok    config: `).MatchString(out) {
			t.Errorf("doctor:\n%s", out)
		}
	})

	c.git("rm", "-q", "koryph.toml")
	c.git("commit", "-q", "--no-verify", "-m", "test: no koryph.toml")
	t.Run("with no koryph.toml no source is listed and a fetch is refused, saying so", func(t *testing.T) {
		if out, code := c.fetched(s.address, "skills/good"); code != 3 ||
			!regexp.MustCompile(`refused the fetch: skill\.sources on main lists no source`).MatchString(out) {
			t.Errorf("status %d:\n%s", code, out)
		}
	})
	c.onMain("koryph.toml", "[skill]\nsources = [\"https://example.com/skills.git\"]\n")
	c.git("switch", "-q", "-c", "plan/b")
	c.stage("koryph.toml", "[skill]\nsources = [\""+s.address+"\"]\n")
	c.git("commit", "-q", "--no-verify", "-m", "test: a source on a plan's branch")
	before := c.objects(t)
	t.Run("a source listed only on a plan's branch is refused and fetches nothing", func(t *testing.T) {
		if out, code := c.fetched(s.address, "skills/good"); code != 3 ||
			!strings.Contains(out, `skill.sources on main does not list the source of skill "good"`) ||
			strings.Contains(out, s.address) {
			t.Errorf("status %d:\n%s", code, out)
		}
		if after := c.objects(t); after != before {
			t.Errorf("objects before:\n%s\nafter:\n%s", before, after)
		}
	})
	c.git("switch", "-q", "main")

	c.onMain("koryph.toml", "[skill]\nsources = [\""+s.address+"\"]\n")
	before = c.objects(t)
	global := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(global, []byte("[url \"https://127.0.0.1:9/\"]\n\tinsteadOf = "+s.address+"\n"),
		0o644); err != nil {
		t.Fatal(err)
	}
	t.Run("a listed source that the user's git configuration rewrites to another scheme is refused", func(t *testing.T) {
		out, code := c.fetched("GIT_CONFIG_GLOBAL="+global, s.address, "skills/good")
		if code != 3 || !strings.Contains(out, "transport 'https' not allowed") {
			t.Errorf("status %d:\n%s", code, out)
		}
		if after := c.objects(t); after != before {
			t.Errorf("objects before:\n%s\nafter:\n%s", before, after)
		}
	})
	trace := filepath.Join(t.TempDir(), "trace")
	for _, ref := range []string{"--upload-pack=x", "a..b"} {
		t.Run("the ref "+ref+" is refused before git reaches the source", func(t *testing.T) {
			out, code := c.fetched("GIT_TRACE="+trace, s.address, "skills/good", ref)
			if code != 3 || !strings.Contains(out, "is not a ref") {
				t.Errorf("status %d:\n%s", code, out)
			}
			if b, err := os.ReadFile(trace); err != nil || network.Match(b) {
				t.Errorf("trace (%v):\n%s", err, b)
			}
			_ = os.Remove(trace)
		})
	}
}

func TestSkillFetch(t *testing.T) {
	c, s := sourced(t)
	w := &repo{t, filepath.Join(t.TempDir(), "w")}
	c.git("worktree", "add", "-q", "-b", "w", w.dir)
	refsAndConfig := func() string { return c.ok(t, "for-each-ref") + c.ok(t, "config", "--list", "--local") }
	before := refsAndConfig()
	out, code := w.fetched(s.address, "skills/good")
	block, commit, tree := pinned(t, out)
	t.Run("a passing skill prints its pin, of ref HEAD, and no text of its content", func(t *testing.T) {
		if code != 0 || tree != s.id(t, "HEAD:skills/good") || commit != s.id(t, "HEAD") ||
			pinField(block, "ref") != "HEAD" || pinField(block, "name") != "good" ||
			pinField(block, "source") != s.address || pinField(block, "path") != "skills/good" {
			t.Errorf("status %d:\n%s", code, out)
		}
		if strings.Contains(out, marker) || safe.MatchString(out) {
			t.Errorf("the output holds content or calls the skill safe:\n%s", out)
		}
	})
	for _, call := range []string{"cat-file --batch", "check-attr"} {
		t.Run("git "+call+" that fails is a failure in git's words", func(t *testing.T) {
			sub, _, _ := strings.Cut(call, " ")
			out, code := c.fetched("PATH="+standIn(t, "'"+call+"'*"), s.address, "skills/good")
			if code != 4 || !strings.Contains(out, "git "+sub+" failed with exit status 1: the stand-in fails this") {
				t.Errorf("status %d:\n%s", code, out)
			}
		})
	}
	t.Run("no file of the skill is in a checkout, and no ref, setting or depth changed", func(t *testing.T) {
		for _, r := range []*repo{c, w} {
			if status := r.ok(t, "status", "--porcelain"); status != "" {
				t.Errorf("%s: status:\n%s", r.dir, status)
			}
			_ = filepath.WalkDir(r.dir, func(p string, d fs.DirEntry, err error) error {
				if err == nil && d.Name() == ".git" {
					return fs.SkipDir
				}
				if err == nil && (strings.Contains(d.Name(), marker) || d.Name() == "good") {
					t.Errorf("%s is in a checkout", p)
				}
				return nil
			})
		}
		if after := refsAndConfig(); after != before {
			t.Errorf("refs and config before:\n%s\nafter:\n%s", before, after)
		}
		if shallow := c.ok(t, "rev-parse", "--is-shallow-repository"); shallow != "false\n" {
			t.Errorf("shallow: %s", shallow)
		}
	})
	t.Run("the two commands, run, list every file of the tree and show each as added", func(t *testing.T) {
		commands := readers(out)
		if len(commands) != 2 {
			t.Fatalf("commands:\n%s", out)
		}
		listed, shown := c.ok(t, commands[0]...), c.ok(t, commands[1]...)
		files := strings.Fields(s.ok(t, "ls-tree", "-r", "--name-only", "HEAD:skills/good"))
		for _, f := range files {
			if !strings.Contains(listed, "\t"+f+"\n") || !strings.Contains(shown, " b/"+f+"\n") {
				t.Errorf("%s is not in the listing or the diff:\n%s\n%s", f, listed, shown)
			}
		}
		if strings.Count(shown, "\nnew file mode ") != len(files) {
			t.Errorf("diff:\n%s", shown)
		}
	})
	s.git("tag", "-a", "-m", "v1", "v1", s.base)
	t.Run("an annotated tag pins the commit it names, not the tag", func(t *testing.T) {
		out, code := c.fetched(s.address, "skills/good", "v1")
		if block, commit, _ := pinned(t, out); code != 0 || commit != s.base || pinField(block, "ref") != "v1" {
			t.Errorf("status %d, commit %s, not %s:\n%s", code, commit, s.base, out)
		}
	})

	md := "skills/good/SKILL.md"
	blob := func(rel string) string { return "the file with blob " + s.id(t, "HEAD:skills/good/"+rel) }
	front := func(key string) func() {
		return func() { s.write(md, "---\nname: good\ndescription: Good.\n"+key+": x\n---\n") }
	}
	executable := func() {
		s.write("skills/good/references/run", "run\n")
		if err := os.Chmod(filepath.Join(s.dir, "skills/good/references/run"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, k := range []struct {
		name, kind, rel string
		change          func()
		why             func() string
	}{
		{"allowed-tools", "allowed-tools", "", front("allowed-tools"),
			func() string { return `skill "good" declares allowed-tools` }},
		{"hooks", "hooks", "", front("hooks"), func() string { return `skill "good" declares hooks` }},
		{"inline shell", "shell", "", func() { s.write(md, skill("good", "Good.", "!`date`\n")) },
			func() string { return `skill "good" holds inline shell` }},
		{"a file under scripts/", "scripts", "scripts/notes.txt",
			func() { s.write("skills/good/scripts/notes.txt", "notes\n") },
			func() string { return blob("scripts/notes.txt") + " is a script" }},
		{"an executable file", "scripts", "references/run", executable,
			func() string { return blob("references/run") + " is a script" }},
		{"a #! first line", "scripts", "references/tool.txt",
			func() { s.write("skills/good/references/tool.txt", "#!/bin/sh\n") },
			func() string { return blob("references/tool.txt") + " is a script" }},
		{"agents/openai.yaml", "allowed-tools", "agents/openai.yaml",
			func() { s.write("skills/good/agents/openai.yaml", "dependencies: {}\n") },
			func() string { return blob("agents/openai.yaml") + " declares tool dependencies" }},
		{"the key shell", "", "", front("shell"), func() string { return `skill "good" declares shell` }},
		{"the key context", "", "", front("context"), func() string { return `skill "good" declares context` }},
		{"the key agent", "", "", front("agent"), func() string { return `skill "good" declares agent` }},
		{"the key model", "", "", front("model"), func() string { return `skill "good" declares model` }},
		{"a symbolic link", "", "references/link", func() { s.link("../SKILL.md", "skills/good/references/link") },
			func() string { return blob("references/link") + " is a symbolic link" }},
		{"a submodule entry", "", "", func() {
			if err := os.MkdirAll(filepath.Join(s.dir, "skills/good/sub"), 0o755); err != nil {
				t.Fatal(err)
			}
			s.git("update-index", "--add", "--cacheinfo", "160000,"+s.base+",skills/good/sub")
		}, func() string { return "the entry of commit " + s.base + " is a submodule entry" }},
		{"a .gitattributes", "", ".gitattributes", func() { s.write("skills/good/.gitattributes", "*.md diff\n") },
			func() string { return blob(".gitattributes") + " can change how git shows the skill's files" }},
		{"a name other than the folder's", "", "", func() { s.write(md, skill("other", "Good.", "")) },
			func() string { return `skill "good"'s name is not its folder's name` }},
		{"a description of 1,025 characters", "", "", func() { s.write(md, skill("good", strings.Repeat("d", 1025), "")) },
			func() string { return `skill "good"'s description is over 1,024 characters` }},
	} {
		s.publish(k.change)
		t.Run(k.name+" is refused, naming the finding and no path", func(t *testing.T) {
			out, code := c.fetched(s.address, "skills/good")
			if code != 3 || !strings.Contains(out, k.why()) || k.rel != "" && strings.Contains(out, k.rel) {
				t.Errorf("status %d, not %q:\n%s", code, k.why(), out)
			}
		})
		if k.kind == "" {
			continue
		}
		other := map[bool]string{true: "hooks", false: "scripts"}[k.kind == "scripts"]
		for _, may := range []string{k.kind, other} {
			c.onMain("koryph.toml", "[skill]\nsources = [\""+s.address+"\"]\n"+
				"[[skill.allow]]\nname = \"good\"\nmay = [\""+may+"\"]\nreason = \"r\"\n")
			t.Run(k.name+" with an exception to "+may, func(t *testing.T) {
				if out, code := c.fetched(s.address, "skills/good"); code != map[bool]int{true: 0, false: 3}[may == k.kind] {
					t.Errorf("status %d:\n%s", code, out)
				}
			})
		}
		c.onMain("koryph.toml", "[skill]\nsources = [\""+s.address+"\"]\n")
	}
	for _, h := range []struct{ name, text, code string }{
		{"a tag character", "a\U000E0041b", "E0041"},
		{"a zero-width space", "a\u200bb", "200B"},
		{"a right-to-left override", "a\u202eb", "202E"},
		{"an escape character", "a\x1b[2Jb", "001B"},
	} {
		s.publish(func() { s.write("skills/good/references/"+marker+".md", h.text) })
		t.Run(h.name+" in a text file is refused", func(t *testing.T) {
			why := blob("references/"+marker+".md") + " holds U+" + h.code
			if out, code := c.fetched(s.address, "skills/good"); code != 3 || !strings.Contains(out, why) {
				t.Errorf("status %d, not %q:\n%s", code, why, out)
			}
		})
	}
	s.publish(func() { s.write("skills/good/references/"+marker+".md", "a\u200bb\n") })
	c.onMain(".gitattributes", ".agents/skills/** -diff\n")
	t.Run("U+200B in a file main's .gitattributes gives -diff by its installed path is refused", func(t *testing.T) {
		if out, code := c.fetched(s.address, "skills/good"); code != 3 || !strings.Contains(out, "holds U+200B") {
			t.Errorf("status %d:\n%s", code, out)
		}
	})
	c.onMain(".gitattributes", "")
	s.publish(func() { s.write("skills/good/references/"+marker+".md", "\x00a\u200bb\n") })
	t.Run("a file with a NUL among its first bytes holding U+200B passes", func(t *testing.T) {
		if out, code := c.fetched(s.address, "skills/good"); code != 0 {
			t.Errorf("status %d:\n%s", code, out)
		}
	})
	s.publish(func() { s.write("skills/good/references/"+marker+".md", "<!-- x -->\n[x](https://example.com)\n") })
	t.Run("an HTML comment and a remote link are reported and pass", func(t *testing.T) {
		out, code := c.fetched(s.address, "skills/good")
		file := blob("references/" + marker + ".md")
		if code != 0 || !strings.Contains(out, file+" holds an HTML comment") ||
			!strings.Contains(out, file+" holds a remote link") {
			t.Errorf("status %d:\n%s", code, out)
		}
	})
	s.publish(func() { s.write(md, skill("good", "Good.", strings.Repeat("line\n", 496))) })
	t.Run("a SKILL.md of 501 lines warns and passes", func(t *testing.T) {
		out, code := c.fetched(s.address, "skills/good")
		if code != 0 || !strings.Contains(out, `skill "good"'s SKILL.md is over 500 lines`) {
			t.Errorf("status %d:\n%s", code, out)
		}
	})
	c.onMain(".agents/skills/big/SKILL.md", skill("big", strings.Repeat("d", 7000), ""))
	s.publish(func() { s.write(md, skill("good", strings.Repeat("d", 1001), "")) })
	t.Run("descriptions of 8,001 characters with the installed skills' warn and pass", func(t *testing.T) {
		out, code := c.fetched(s.address, "skills/good")
		if code != 0 || !strings.Contains(out, "the skills' descriptions hold 8001 characters together, over 8,000") {
			t.Errorf("status %d:\n%s", code, out)
		}
	})
	t.Run("an update of a skill with no lock entry is refused", func(t *testing.T) {
		if out, code := c.fetched("big"); code != 3 || !strings.Contains(out, `skill "big" has no lock entry`) {
			t.Errorf("status %d:\n%s", code, out)
		}
	})
	t.Run("a name already installed is refused", func(t *testing.T) {
		s.publish(func() { s.write("skills/big/SKILL.md", skill("big", "Big.", "")) })
		if out, code := c.fetched(s.address, "skills/big"); code != 3 ||
			!strings.Contains(out, `skill "big" is already installed`) {
			t.Errorf("status %d:\n%s", code, out)
		}
	})
	c.git("rm", "-q", "-r", ".agents/skills/big")
	c.git("commit", "-q", "--no-verify", "-m", "test: remove big")

	gone := filepath.Join(t.TempDir(), "gone")
	c.onMain("koryph.toml", "[skill]\nsources = [\""+s.address+"\", \"file://"+gone+"\"]\n")
	s.git("switch", "-q", "-c", "gone")
	s.git("commit", "-q", "--allow-empty", "-m", "gone")
	unheld := s.id(t, "HEAD")
	s.git("switch", "-q", "main")
	s.git("branch", "-q", "-D", "gone")
	s.git("reflog", "expire", "--expire=now", "--all")
	s.git("gc", "-q", "--prune=now")
	for _, r := range []struct{ name, why string }{
		{"a path the source lacks", "holds no folder skills/none at"},
		{"an unknown ref", "has no branch or tag nosuch"},
		{"a commit the source no longer holds", "no longer holds commit " + unheld},
		{"an address that does not exist", "cannot be reached"},
	} {
		args := map[string][]string{
			"a path the source lacks":             {s.address, "skills/none"},
			"an unknown ref":                      {s.address, "skills/good", "nosuch"},
			"a commit the source no longer holds": {s.address, "skills/good", unheld},
			"an address that does not exist":      {"file://" + gone, "skills/good"},
		}[r.name]
		t.Run(r.name+" is refused, saying so", func(t *testing.T) {
			if out, code := c.fetched(args...); code != 3 || !strings.Contains(out, r.why) {
				t.Errorf("status %d, not %q:\n%s", code, r.why, out)
			}
		})
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "https://"+req.Host+"/elsewhere"+req.URL.Path, http.StatusFound)
	}))
	defer server.Close()
	c.onMain("koryph.toml", "[skill]\nsources = [\""+server.URL+"/skills.git\"]\n")
	before = c.objects(t)
	t.Run("a source that redirects is refused and fetches nothing", func(t *testing.T) {
		out, code := c.fetched("GIT_SSL_NO_VERIFY=true", "HTTPS_PROXY=", "https_proxy=", "ALL_PROXY=", "all_proxy=",
			"NO_PROXY=*", server.URL+"/skills.git", "skills/good")
		if code != 3 || !strings.Contains(out, "cannot be reached") {
			t.Errorf("status %d:\n%s", code, out)
		}
		if after := c.objects(t); after != before {
			t.Errorf("objects before:\n%s\nafter:\n%s", before, after)
		}
	})

	c.onMain("koryph.toml", "[skill]\nsources = [\""+s.address+"\"]\n")
	c.install(t, "good", block)
	installed := c.id(t, "HEAD")
	unchanged := func(t *testing.T) {
		if status := c.ok(t, "status", "--porcelain"); status != "" || c.id(t, "HEAD") != installed {
			t.Errorf("the checkout changed: %s", status)
		}
	}
	s.publish(func() { s.write("README.md", "# Changed\n") })
	t.Run("an update whose folder is unchanged at the source says so", func(t *testing.T) {
		if out, code := c.fetched("good"); code != 0 || !strings.Contains(out, "unchanged: skill good") ||
			strings.Contains(out, "pins:") {
			t.Errorf("status %d:\n%s", code, out)
		}
	})
	head := s.publish(func() { s.write(md, skill("good", "Changed.", "")) })
	t.Run("a change on the default branch prints a pin of ref HEAD and the new commit", func(t *testing.T) {
		out, code := c.fetched("good")
		if block, commit, _ := pinned(t, out); code != 0 || commit != head || pinField(block, "ref") != "HEAD" {
			t.Errorf("status %d:\n%s", code, out)
		}
		unchanged(t)
	})
	s.publish(func() {
		s.write("skills/good/references/new.md", "# New\n")
		s.remove("skills/good/assets/logo.png")
		s.write("skills/good/references/"+marker+".md", "# Changed\n")
	})
	var moved string
	t.Run("an update's diff command shows every file added, removed and changed", func(t *testing.T) {
		out, code := c.fetched("good")
		_, _, moved = pinned(t, out)
		commands := readers(out)
		if code != 0 || len(commands) != 2 {
			t.Fatalf("status %d:\n%s", code, out)
		}
		shown := c.ok(t, commands[1]...)
		if strings.Count(shown, "diff --git ") != 3 || strings.Count(shown, "\nnew file mode ") != 1 ||
			strings.Count(shown, "\ndeleted file mode ") != 1 {
			t.Errorf("diff:\n%s", shown)
		}
		unchanged(t)
	})
	s.publish(func() { s.write("skills/good/scripts/run.txt", "run\n") })
	t.Run("an update that adds a script is refused", func(t *testing.T) {
		if out, code := c.fetched("good"); code != 3 || !strings.Contains(out, " is a script") {
			t.Errorf("status %d:\n%s", code, out)
		}
	})
	c.onMain(".agents/skills.lock", lockEntry("good", s.address, "skills/good", "HEAD", commit, moved))
	t.Run("an update of a skill whose installed tree is not its lock's is refused", func(t *testing.T) {
		if out, code := c.fetched("good"); code != 3 || !strings.Contains(out, "is not its lock entry's") {
			t.Errorf("status %d:\n%s", code, out)
		}
	})
}

func TestSkillApply(t *testing.T) {
	c, s := sourced(t)
	// A SKILL.md mdformat would rewrite, a reference line wider than lint.width, and a file with CRLF line ends.
	s.base = s.publish(func() {
		s.write("skills/good/SKILL.md", skill("good", "Checks the fixture.", "* one\n* two\n"))
		s.write("skills/good/references/wide.txt", strings.Repeat("x", 130)+"\n")
		s.write("skills/good/references/crlf.txt", "one\r\ntwo\r\n")
	})
	out, _ := c.fetched(s.address, "skills/good")
	block, _, tree := pinned(t, out)
	all := []string{".agents/skills/good/*", ".agents/skills.lock", ".claude/skills"}
	c.pinPlan(t, "place", all, block)
	c.pinPlan(t, "nolink", all[:2], block)
	c.onMain("plans/draft.md", "---\nstatus: draft\nsize: 1\nfiles:\n  - "+strings.Join(all, "\n  - ")+"\n"+
		block+"verify: []\n---\n")
	c.plan("nopin", "approved", true, all...)
	s.publish(func() { s.write("skills/bad/SKILL.md", skill("bad", "Bad.", "!`date`\n")) })
	badBlock := "pins:\n  - name: bad\n    source: " + s.address + "\n    path: skills/bad\n    ref: HEAD\n" +
		"    commit: " + s.id(t, "HEAD") + "\n    tree: " + s.id(t, "HEAD:skills/bad") + "\n"
	_, _ = c.fetched(s.address, "skills/bad")
	c.pinPlan(t, "bad", []string{".agents/skills/bad/*", ".agents/skills.lock", ".claude/skills"}, badBlock)

	// refused runs apply, with env, which must be refused with why and leave the checkout as it was.
	refused := func(t *testing.T, why string, env ...string) string {
		t.Helper()
		before := c.ok(t, "status", "--porcelain") + c.id(t, "HEAD")
		out, err := c.try(append(env, "koryph", "skill", "apply")...)
		if exitStatus(err) != 3 || !strings.Contains(out, why) {
			t.Errorf("not refused with %q (%v):\n%s", why, err, out)
		}
		if after := c.ok(t, "status", "--porcelain") + c.id(t, "HEAD"); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
		return out
	}
	// info writes the clone's own info/<name>, of attributes or of ignored paths.
	info := func(name, content string) {
		c.write(strings.TrimSpace(c.ok(t, "rev-parse", "--git-path", "info/"+name)), content)
	}
	t.Run("on the main branch apply is refused", func(t *testing.T) { refused(t, "not a plan's branch") })
	for _, p := range []struct{ slug, why string }{
		{"draft", "not 'approved'"},
		{"nopin", "carries no pin"},
		{"nolink", "files: do not match .claude/skills"},
		{"bad", `skill "bad" holds inline shell`},
	} {
		c.git("switch", "-q", "-c", "plan/"+p.slug, "main")
		t.Run("under plan "+p.slug+" apply is refused with nothing placed", func(t *testing.T) { refused(t, p.why) })
		c.git("switch", "-q", "main")
	}
	c.git("switch", "-q", "-c", "plan/place")
	c.write(".claude/skills/mine/SKILL.md", skill("mine", "Mine.", ""))
	t.Run(".claude/skills as a real directory is refused, its files untouched", func(t *testing.T) {
		before := c.state(".claude")
		refused(t, "is a real directory: move its skills into .agents/skills/ in a plan")
		if after := c.state(".claude"); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})
	c.remove(".claude/skills")
	t.Run("a commit the hooks refuse leaves nothing apply placed", func(t *testing.T) {
		refused(t, "the commit was refused", "GIT_AUTHOR_EMAIL=nobody@example.com")
		for _, p := range []string{".agents/skills/good", ".claude/skills"} {
			if _, err := os.Lstat(filepath.Join(c.dir, p)); err == nil {
				t.Errorf("%s is left", p)
			}
		}
	})

	total := c.doctorTotal(t)
	// A project's text eol=lf would rewrite the CRLF file were apply to add it from the working tree again.
	info("attributes", "*.txt text eol=lf\n")
	c.stage("docs/user/staged.md", "staged\n")
	out, err := c.try("koryph", "skill", "apply")
	staged := c.ok(t, "diff", "--cached", "--name-only")
	info("attributes", "")
	c.git("rm", "-q", "--cached", "docs/user/staged.md")
	c.remove("docs/user/staged.md")
	lock := c.read(".agents/skills.lock")
	t.Run("apply commits the pinned tree, the lock entry and the link alone", func(t *testing.T) {
		if err != nil || !strings.Contains(out, "placed: good at tree "+tree) || safe.MatchString(out) {
			t.Fatalf("apply (%v):\n%s", err, out)
		}
		if got := c.id(t, "HEAD:.agents/skills/good"); got != tree {
			t.Errorf("committed tree %s, not %s", got, tree)
		}
		for _, key := range []string{"name", "source", "path", "ref", "commit", "tree"} {
			if !strings.Contains(lock, key+" = \""+pinField(block, key)+"\"\n") {
				t.Errorf("lock lacks %s:\n%s", key, lock)
			}
		}
		want := ".agents/skills.lock\n.agents/skills/good/SKILL.md\n.agents/skills/good/assets/logo.png\n" +
			".agents/skills/good/references/crlf.txt\n.agents/skills/good/references/wide.txt\n" +
			".agents/skills/good/references/" + marker + ".md\n.claude/skills\n"
		if got := c.ok(t, "show", "--name-only", "--format=", "HEAD"); got != want {
			t.Errorf("the commit holds:\n%s", got)
		}
		if subject := c.ok(t, "log", "-1", "--format=%s"); subject != "chore(skills): place fetched skills\n" {
			t.Errorf("subject %q", subject)
		}
		if staged != "docs/user/staged.md\n" {
			t.Errorf("staged after the apply:\n%s", staged)
		}
	})
	t.Run("lint passes and fmt leaves the fetched files as they were", func(t *testing.T) {
		c.ok(t, "koryph", "lint")
		before := c.state(".agents")
		c.ok(t, "koryph", "fmt")
		if after := c.state(".agents"); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})
	t.Run("doctor's product total rises by the lock's lines and the link's one line", func(t *testing.T) {
		if got, want := c.doctorTotal(t)-total, strings.Count(lock, "\n")+1; got != want {
			t.Errorf("the total rose by %d, not %d", got, want)
		}
	})
	c.git("switch", "-q", "main")

	long := strings.Repeat("a", 64)
	s.publish(func() {
		s.write("skills/other/SKILL.md", skill("other", "Other.", ""))
		s.write("skills/"+long+"/SKILL.md", skill(long, "Long.", ""))
	})
	first, _ := c.fetched(s.address, "skills/other")
	second, _ := c.fetched(s.address, "skills/"+long)
	firstBlock, _, _ := pinned(t, first)
	secondBlock, _, _ := pinned(t, second)
	c.pinPlan(t, "two", []string{".agents/skills/other/*", ".agents/skills/" + long + "/*", ".agents/skills.lock",
		".claude/skills"}, firstBlock+strings.TrimPrefix(secondBlock, "pins:\n"))
	c.git("switch", "-q", "-c", "plan/two")
	t.Run("two pins, one of a 64-character name, are placed in one commit", func(t *testing.T) {
		c.ok(t, "koryph", "skill", "apply")
		if subject := c.ok(t, "log", "--format=%s", "main..HEAD"); subject != "chore(skills): place fetched skills\n" {
			t.Errorf("commits:\n%s", subject)
		}
		if c.id(t, "HEAD:.agents/skills/"+long) != pinField(secondBlock, "tree") {
			t.Errorf("the long skill is not placed")
		}
	})
	c.git("switch", "-q", "main")

	c.install(t, "good", block)
	s.publish(func() {
		s.write("skills/good/references/new.md", "# New\n")
		s.remove("skills/good/references/wide.txt")
	})
	out, _ = c.fetched("good")
	update, commit, moved := pinned(t, out)
	good := ".agents/skills/good/"
	c.pinPlan(t, "narrow", []string{good + "SKILL.md", good + "assets/*", good + "references/new.md",
		good + "references/crlf.txt", good + "references/" + marker + ".md", ".agents/skills.lock"}, update)
	c.git("switch", "-q", "-c", "plan/narrow")
	t.Run("an update whose files: miss a file it removes is refused, naming the file by its blob", func(t *testing.T) {
		out := refused(t, "files: do not match the file with blob "+c.id(t, "HEAD:"+good+"references/wide.txt"))
		if strings.Contains(out, "wide.txt") {
			t.Errorf("the refusal names a fetched path:\n%s", out)
		}
	})
	c.git("switch", "-q", "main")
	c.pinPlan(t, "update", all[:2], update)
	c.git("gc", "-q", "--prune=now")
	c.git("switch", "-q", "-c", "plan/update")
	c.remove(".claude/skills")
	c.link("elsewhere", ".claude/skills")
	t.Run("a changed link is refused before anything changes", func(t *testing.T) { refused(t, "uncommitted changes") })
	c.git("checkout", "--", ".claude/skills")
	info("exclude", "*.local\n")
	c.write(good+"notes.local", "mine\n")
	t.Run("an ignored file in the skill's folder is refused before anything changes", func(t *testing.T) {
		refused(t, "uncommitted changes")
	})
	c.remove(good + "notes.local")
	before := c.objects(t)
	fetch := "koryph skill fetch " + s.address + " skills/good " + commit
	t.Run("an update whose tree was pruned is refused, naming the fetch that brings it back", func(t *testing.T) {
		refused(t, fetch)
		if after := c.objects(t); after != before {
			t.Errorf("objects before:\n%s\nafter:\n%s", before, after)
		}
	})
	t.Run("that fetch is refused for the name installed, and apply then places the update", func(t *testing.T) {
		if out, code := c.fetched(s.address, "skills/good", commit); code != 3 ||
			!strings.Contains(out, `skill "good" is already installed`) {
			t.Errorf("status %d:\n%s", code, out)
		}
		c.ok(t, "koryph", "skill", "apply")
		files := c.ok(t, "ls-tree", "-r", "--name-only", "HEAD", ".agents/skills/good/")
		if c.id(t, "HEAD:.agents/skills/good") != moved || strings.Contains(files, "wide.txt") ||
			!strings.Contains(files, "new.md") {
			t.Errorf("placed:\n%s", files)
		}
		if _, err := os.Stat(filepath.Join(c.dir, ".agents/skills/good/references/wide.txt")); err == nil {
			t.Errorf("the old tree's file is still in the working tree")
		}
	})
	c.git("switch", "-q", "main")

	s.publish(func() { s.write("skills/pruned/SKILL.md", skill("pruned", "Pruned.", "")) })
	out, _ = c.fetched(s.address, "skills/pruned")
	prunedBlock, commit, tree := pinned(t, out)
	c.pinPlan(t, "pruned", []string{".agents/skills/pruned/*", ".agents/skills.lock"}, prunedBlock)
	c.git("gc", "-q", "--prune=now")
	c.git("switch", "-q", "-c", "plan/pruned")
	t.Run("a new skill whose tree was pruned is refused; the fetch it names brings back the same pin", func(t *testing.T) {
		refused(t, "koryph skill fetch "+s.address+" skills/pruned "+commit)
		out, code := c.fetched(s.address, "skills/pruned", commit)
		if again, againCommit, againTree := pinned(t, out); code != 0 || againCommit != commit || againTree != tree ||
			pinField(again, "ref") != commit {
			t.Errorf("status %d:\n%s", code, out)
		}
		c.ok(t, "koryph", "skill", "apply")
		placed := regexp.MustCompile(`(?m)^name = "pruned"\nsource = .*\npath = .*\nref = "HEAD"$`)
		if lock := c.read(".agents/skills.lock"); !placed.MatchString(lock) {
			t.Errorf("the approved pin was not placed:\n%s", lock)
		}
	})
	c.git("switch", "-q", "main")

	twice := prunedBlock + strings.TrimPrefix(prunedBlock, "pins:\n")
	for _, p := range []struct{ name, block string }{
		{"a ref --upload-pack=x", strings.Replace(prunedBlock, "ref: HEAD", "ref: --upload-pack=x", 1)},
		{"files: without the lock", prunedBlock},
		{"the name of an earlier pin", twice},
	} {
		files := []string{".agents/skills/pruned/*", ".agents/skills.lock"}
		if p.block == prunedBlock {
			files = files[:1]
		}
		c.onMain("plans/refused.md", "---\nstatus: draft\nsize: 1\nfiles:\n  - "+strings.Join(files, "\n  - ")+"\n"+
			p.block+"verify: []\n---\n")
		t.Run("approve refuses a plan whose pin has "+p.name, func(t *testing.T) {
			c.fails(t, "refused the approval: .*pin", refusal, approveAs("key", "refused")...)
		})
	}
	front := "---\nstatus: %s\nsize: 1\nfiles:\n  - .agents/skills/pruned/*\n  - .agents/skills.lock\n" + twice +
		"verify: []\n---\n"
	c.onMain("plans/twice.md", fmt.Sprintf(front, "draft"))
	c.stage("plans/twice.md", fmt.Sprintf(front, "approved"))
	c.git("-c", "gpg.format=ssh", "-c", "user.signingkey="+filepath.Join(keys, "key"), "commit", "-q", "-S",
		"--no-verify", "-m", "docs(plans): approve twice")
	c.git("switch", "-q", "-c", "plan/twice")
	t.Run("apply refuses an approved plan whose two pins name one skill", func(t *testing.T) {
		refused(t, `pin 2 names the skill "pruned" again`)
	})
	c.git("switch", "-q", "main")

	// shaped publishes skill name with a reference at rel, fetches it with args and returns the pins: block.
	shaped := func(name, rel string, args ...string) string {
		s.publish(func() {
			s.write("skills/"+name+"/SKILL.md", skill(name, "Shaped.", ""))
			s.write("skills/"+name+"/references/"+rel, "# Topic\n")
		})
		out, _ := c.fetched(args...)
		block, _, _ := pinned(t, out)
		return block
	}
	c.install(t, "tofile", shaped("tofile", "topic/notes.md", s.address, "skills/tofile"))
	fileBlock := shaped("tofile", "topic", "tofile")
	c.pinPlan(t, "tofile", []string{".agents/skills/tofile/*", ".agents/skills.lock"}, fileBlock)
	c.git("switch", "-q", "-c", "plan/tofile")
	t.Run("an update that makes a folder a file is placed", func(t *testing.T) {
		out, err := c.try("koryph", "skill", "apply")
		if err != nil || c.id(t, "HEAD:.agents/skills/tofile") != pinField(fileBlock, "tree") {
			t.Errorf("apply (%v):\n%s", err, out)
		}
	})
	c.git("switch", "-q", "main")
	c.install(t, "todir", shaped("todir", "topic", s.address, "skills/todir"))
	dirBlock := shaped("todir", "topic/notes.md", "todir")
	c.pinPlan(t, "todir", []string{".agents/skills/todir/*", ".agents/skills.lock"}, dirBlock)
	c.git("switch", "-q", "-c", "plan/todir")
	t.Run("a refused commit of an update that makes a file a folder leaves nothing staged", func(t *testing.T) {
		refused(t, "the commit was refused", "GIT_AUTHOR_EMAIL=nobody@example.com")
		if staged := c.ok(t, "diff", "--cached", "--name-only"); staged != "" {
			t.Errorf("staged after the rollback:\n%s", staged)
		}
	})
}

func TestSkillsUncounted(t *testing.T) {
	c, s := sourced(t)
	out, _ := c.fetched(s.address, "skills/good")
	block, _, _ := pinned(t, out)
	c.pinPlan(t, "fetched", []string{".agents/skills/good/*", ".agents/skills.lock", ".claude/skills"}, block)
	c.git("switch", "-q", "-c", "plan/fetched")
	c.ok(t, "koryph", "skill", "apply")
	c.git("switch", "-q", "main")
	size := regexp.MustCompile(`size     ([0-9]+) product lines added, .*; tests \+([0-9]+), docs \+([0-9]+),`)
	t.Run("a fetched skill's lines count nowhere; the lock's and the link's are product", func(t *testing.T) {
		m := size.FindStringSubmatch(c.ok(t, "koryph", "review", "fetched"))
		want := fmt.Sprint(strings.Count(c.ok(t, "show", "plan/fetched:.agents/skills.lock"), "\n") + 1)
		if m == nil || m[1] != want || m[2] != "0" || m[3] != "0" {
			t.Errorf("size: %q, want %s product lines", m, want)
		}
	})

	c.plan("hand", "approved", true, ".agents/skills/hand/*")
	c.git("switch", "-q", "-c", "plan/hand")
	c.stage(".agents/skills/hand/SKILL.md", "---\nname: hand\ndescription: Hand.\n---\n\n# Hand\n")
	c.commit(t)
	c.git("switch", "-q", "main")
	t.Run("a hand-written skill's Markdown counts as docs", func(t *testing.T) {
		if m := size.FindStringSubmatch(c.ok(t, "koryph", "review", "hand")); m == nil || m[1] != "0" || m[3] != "6" {
			t.Errorf("size: %q", m)
		}
	})
}

func TestNoSkillShipped(t *testing.T) {
	value := regexp.MustCompile(`(?s)\[skill\][^\[]*sources\s*=\s*\[\s*["']|skill\.sources\s*=\s*\[\s*["']`)
	err := fs.WalkDir(assets.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == "SKILL.md" || d.IsDir() && d.Name() == "skills" {
			t.Errorf("%s is a skill or a skills directory", p)
		}
		if !d.IsDir() {
			if b, _ := fs.ReadFile(assets.FS, p); value.Match(b) {
				t.Errorf("%s holds skill.sources with a value", p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSkillNetwork(t *testing.T) {
	c, s := sourced(t)
	out, _ := c.fetched(s.address, "skills/good")
	block, _, _ := pinned(t, out)
	c.pinPlan(t, "fetched", []string{".agents/skills/good/*", ".agents/skills.lock", ".claude/skills"}, block)
	c.git("switch", "-q", "-c", "plan/fetched")
	if err := os.RemoveAll(s.dir); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(t.TempDir(), "trace")
	for _, args := range [][]string{{"skill", "apply"}, {"doctor"}, {"enter"}} {
		t.Run("koryph "+strings.Join(args, " ")+" reaches no other repository", func(t *testing.T) {
			out, _ := c.try(append([]string{"GIT_TRACE=" + trace, "koryph"}, args...)...)
			if b, err := os.ReadFile(trace); err != nil || network.Match(b) {
				t.Errorf("trace (%v): %s\n%s", err, network.FindAll(b, -1), out)
			}
			_ = os.Remove(trace)
		})
	}
	if c.id(t, "HEAD:.agents/skills/good") != pinField(block, "tree") {
		t.Errorf("apply placed nothing")
	}
}
