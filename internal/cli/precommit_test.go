// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/koryph/koryph/assets"
)

// Every refusal says what to do next and who does it.
var refusal = regexp.MustCompile(`(?m)^koryph [a-z-]+: refused [^:]+: .+\. Next: .+ \((owner|you)\)$`)

// keys holds the throwaway SSH keys, hooks the one-line hooks, and releases the path of the repository the
// tests' koryph is linked to as its own.
var keys, hooks, releases string

func TestMain(m *testing.M) {
	// A test that runs its own binary as koryph gives it the user's home directory and the tools' directories.
	if home := os.Getenv("TEST_KORYPH_HOME"); home != "" {
		b := Build{Assets: assets.FS, Now: time.Now, Tools: os.Getenv("TEST_KORYPH_TOOLS"),
			User: func() (*user.User, error) { return &user.User{Username: "tester", HomeDir: home}, nil }}
		os.Exit(Command(os.Args[1:], b, os.Stdout, os.Stderr))
	}
	tmp, err := os.MkdirTemp("", "koryph-engine")
	if err == nil {
		err = setupSuite(tmp)
	}
	status := 1
	if err == nil {
		status = m.Run()
	} else {
		fmt.Fprintln(os.Stderr, err)
	}
	os.RemoveAll(tmp)
	os.Exit(status)
}

// setupSuite builds koryph once, writes the hook and the keys, and isolates git from the host.
func setupSuite(tmp string) error {
	keys, hooks, releases = filepath.Join(tmp, "keys"), filepath.Join(tmp, "hooks"), filepath.Join(tmp, "releases")
	bin := filepath.Join(tmp, "bin")
	for _, v := range []string{"GIT_CONFIG_COUNT", "GIT_CONFIG_PARAMETERS", "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE",
		"GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL", "GIT_CONFIG", "GIT_TEMPLATE_DIR",
		"GITLEAKS_CONFIG", "GITLEAKS_CONFIG_TOML", "CONFIRM", "OVERSIZE", "PLAN_SIGNING_KEY",
		"KORYPH_DEBUG"} {
		os.Unsetenv(v)
	}
	os.Setenv("GIT_AUTHOR_DATE", "2026-01-01T00:00:00Z")
	os.Setenv("GIT_COMMITTER_DATE", "2026-01-01T00:00:00Z")
	os.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(tmp, "gitconfig"))
	os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	// No test reads the user's own koryph settings; a test that needs them sets its own.
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "config"))
	os.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, d := range []string{keys, hooks} {
		if err := os.Mkdir(d, 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(tmp, "gitconfig"), nil, 0o644); err != nil {
		return err
	}
	for _, h := range []string{"pre-commit", "commit-msg", "pre-push", "pre-applypatch", "applypatch-msg"} {
		if err := os.WriteFile(
			filepath.Join(hooks, h),
			[]byte("#!/bin/sh\nexec koryph hook "+h+" \"$@\"\n"),
			0o755,
		); err != nil {
			return err
		}
	}
	if err := buildKoryph(filepath.Join(bin, "koryph"), ""); err != nil {
		return err
	}
	for _, k := range []string{"key", "other1", "other2", "stranger", "author", "delegate"} {
		if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", k, "-f", filepath.Join(keys, k)).
			CombinedOutput(); err != nil {
			return fmt.Errorf("%v: %s", err, out)
		}
	}
	return nil
}

// buildKoryph builds koryph at out, with the go build overlay file overlay when it is not empty.
func buildKoryph(out, overlay string) error {
	args := []string{
		"build",
		"-ldflags",
		"-X main.version=1.2.3 -X main.commit=c0ffee -X main.source=abc1234 -X 'main.repository=" + releases + "'",
		"-o",
		out,
	}
	if overlay != "" {
		args = append(args, "-overlay", overlay)
	}
	if b, err := exec.Command("go", append(args, "../../cmd/koryph")...).CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, b)
	}
	return nil
}

type repo struct {
	t   *testing.T
	dir string
}

// signer is one trust-list line: principals and key's public half.
func signer(t *testing.T, principals, key string) string {
	pub, err := os.ReadFile(filepath.Join(keys, key+".pub"))
	if err != nil {
		t.Fatal(err)
	}
	f := strings.Fields(string(pub))
	return principals + " " + f[0] + " " + f[1] + "\n"
}

// newRepo is a project on main with several approvers, ours last, and one author.
func newRepo(t *testing.T) *repo {
	r := &repo{t, t.TempDir()}
	r.git("init", "-q", "-b", "main")
	r.git("config", "core.hooksPath", hooks)
	r.git("config", "user.name", "test")
	r.git("config", "user.email", "test@example.com")
	r.write("Makefile", "all:\n")
	r.write("docs/user/.gitkeep", "")
	r.write("plans/.gitkeep", "")
	r.write("trust/approvers", "# approvers\n"+signer(t, "ssh-bot@example.com", "other1")+
		signer(t, "a@example.com,b@example.com", "other2")+signer(t, "test@example.com", "key"))
	r.write("trust/authors", "# authors\n"+signer(t, "dev@example.com", "author"))
	r.git("add", "-A")
	r.git("commit", "-q", "--no-verify", "-m", "test: throwaway keys")
	return r
}

func (r *repo) write(path, content string) {
	path = filepath.Join(r.dir, path)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// command is git, or koryph, make or a program at an absolute path when that is the first argument, to run in r;
// leading KEY=value arguments are added to its environment.
func (r *repo) command(args ...string) *exec.Cmd {
	env := append(os.Environ(), "MAKEFLAGS=", "MFLAGS=", "MAKELEVEL=", "LC_ALL=C")
	for ; strings.Contains(args[0], "="); args = args[1:] {
		env = append(env, args[0])
	}
	if args[0] != "koryph" && args[0] != "make" && !filepath.IsAbs(args[0]) {
		args = append([]string{"git"}, args...)
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir, cmd.Env = r.dir, env
	// Without a controlling terminal a confirmation is refused, never waited for.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd
}

// try runs command's args and returns its output, both streams in one.
func (r *repo) try(args ...string) (string, error) {
	out, err := r.command(args...).CombinedOutput()
	return string(out), err
}

func (r *repo) git(args ...string) {
	if out, err := r.try(args...); err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// plan commits plans/slug.md on main, a status other than draft over a draft as koryph approve does;
// signed makes that commit an approval by our approver's key.
func (r *repo) plan(slug, status string, signed bool, files ...string) {
	if len(files) == 0 {
		files = []string{"docs/user/*"}
	}
	if status != "draft" {
		r.plan(slug, "draft", false, files...)
	}
	r.stage(
		"plans/"+slug+".md",
		fmt.Sprintf("---\nissue: none\nspec: none\nstatus: %s\nsize: 1000\nfiles:\n  - %s\nverify: []\n---\n\n# %s\n",
			status, strings.Join(files, "\n  - "), slug),
	)
	if signed {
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
			"docs(plans): approve "+slug,
		)
	} else {
		r.git(
			"commit",
			"-q",
			"--no-verify",
			"-m",
			"docs(plans): "+map[bool]string{true: "add ", false: "approve "}[status == "draft"]+slug,
		)
	}
}

// startBranch switches to plan/slug with docs/user/slug.md staged.
func (r *repo) startBranch(slug string) {
	r.git("switch", "-q", "-c", "plan/"+slug)
	r.stage("docs/user/"+slug+".md", slug+"\n")
}

func (r *repo) stage(path, content string) {
	r.write(path, content)
	r.git("add", path)
}

// commit runs a guarded commit that must succeed; env sets variables such as GIT_AUTHOR_EMAIL.
func (r *repo) commit(t *testing.T, env ...string) {
	r.ok(t, append(env, "commit", "-q", "-m", "docs(user): change")...)
}

// ok runs a guarded git command that must succeed and returns its output.
func (r *repo) ok(t *testing.T, args ...string) string {
	out, err := r.try(args...)
	if err != nil {
		t.Errorf("refused: %v\n%s", err, out)
	}
	return out
}

// refused runs a guarded commit that must fail for reason why, in form unless form is nil.
func (r *repo) refused(t *testing.T, why string, form *regexp.Regexp, env ...string) {
	r.fails(t, why, form, append(env, "commit", "-q", "-m", "docs(user): change")...)
}

// fails runs a guarded git command that must fail for reason why, in form unless form is nil.
func (r *repo) fails(t *testing.T, why string, form *regexp.Regexp, args ...string) {
	out, err := r.try(args...)
	if err == nil {
		t.Errorf("was allowed:\n%s", out)
	} else if !regexp.MustCompile(why).MatchString(out) {
		t.Errorf("failed, but not with /%s/:\n%s", why, out)
	} else if form != nil && !form.MatchString(out) {
		t.Errorf("failed, but not in the form /%s/:\n%s", form, out)
	}
}

func TestScopeGuard(t *testing.T) {
	r := newRepo(t)
	r.plan("n", "approved", false)
	r.startBranch("n")
	t.Run(
		"scope guard refuses work under an unsigned approval",
		func(t *testing.T) { r.refused(t, "not signed", refusal) },
	)
	r.git("switch", "-q", "-c", "plan/ghost")
	t.Run("scope guard refuses work without a plan on main", func(t *testing.T) {
		r.refused(t, "no plans/ghost.md on main", refusal)
	})

	r = newRepo(t)
	r.plan("t", "approved", true)
	r.startBranch("t")
	t.Run("scope guard accepts work under a signed approval", func(t *testing.T) { r.commit(t) })
	r.stage("Makefile", "all:\n#\n")
	t.Run(
		"scope guard still refuses files outside the plan",
		func(t *testing.T) { r.refused(t, "Makefile is outside", refusal) },
	)
	r.git("reset", "-q", "--hard")
	r.git("switch", "-q", "main")
	r.write("plans/t.md", strings.Replace(r.read("plans/t.md"), "issue: none", "issue: other", 1))
	r.git(
		"-c",
		"gpg.format=ssh",
		"-c",
		"user.signingkey="+filepath.Join(keys, "key"),
		"commit",
		"-q",
		"-S",
		"--no-verify",
		"--amend",
		"--no-edit",
		"-a",
	)
	r.git("switch", "-q", "plan/t")
	r.stage("docs/user/t2.md", "t2\n")
	t.Run(
		"a signed edit amended into the approval does not carry it",
		func(t *testing.T) { r.refused(t, "which is not its approval", refusal) },
	)
	r.git("reset", "-q", "--hard")
	r.git("switch", "-q", "main")
	r.write("plans/t.md", strings.Replace(r.read("plans/t.md"), "size: 1000", "size: 2000", 1))
	r.git(
		"-c",
		"gpg.format=ssh",
		"-c",
		"user.signingkey="+filepath.Join(keys, "key"),
		"commit",
		"-q",
		"-S",
		"--no-verify",
		"-am",
		"docs(plans): widen t",
	)
	r.git("switch", "-q", "plan/t")
	r.stage("docs/user/t2.md", "t2\n")
	t.Run("a signed edit of an approved plan does not carry its approval", func(t *testing.T) {
		r.refused(
			t,
			`last changed by [0-9a-f]{7}, which is not its approval\. `+
				`Next: set status: draft in plans/t\.md and commit it, then koryph approve t \(owner\)`,
			refusal,
		)
	})
	r.git("reset", "-q", "--hard")
	r.git("switch", "-q", "main")
	r.write("plans/t.md", strings.Replace(r.read("plans/t.md"), "status: approved", "status: draft", 1))
	r.git("commit", "-q", "--no-verify", "-am", "docs(plans): draft t")
	r.ok(t, approveAs("key", "t")...)
	r.git("switch", "-q", "plan/t")
	r.stage("docs/user/t2.md", "t2\n")
	t.Run("and the step it names approves it again", func(t *testing.T) { r.commit(t) })

	r = newRepo(t)
	r.plan("r", "approved", true)
	r.git("switch", "-q", "-c", "plan/r")
	r.git("mv", "trust/approvers", "docs/user/moved")
	t.Run(
		"scope guard sees the source of a rename",
		func(t *testing.T) { r.refused(t, "trust/approvers is outside", refusal) },
	)

	r = newRepo(t)
	r.plan("m", "approved", true)
	r.git("rm", "-q", "trust/approvers")
	r.git("commit", "-q", "--no-verify", "-m", "test: drop approvers")
	r.startBranch("m")
	t.Run("no trust/approvers on main: work is refused, naming the bootstrap", func(t *testing.T) {
		r.refused(
			t,
			`no trust/approvers on main, so no approval can be verified\. Next: the owner commits trust/approvers on `+
				`main in a clone where koryph setup has not yet run \(owner\)`,
			refusal,
		)
	})

	r = newRepo(t)
	r.git("switch", "-q", "-c", "feature/x")
	r.stage("docs/user/s.md", "s\n")
	t.Run("a commit on a branch that is neither main nor plan/<slug> is refused", func(t *testing.T) {
		r.refused(t, "not on 'feature/x'", refusal)
	})
	r.git("switch", "-q", "--detach")
	t.Run("a commit on a detached HEAD is refused", func(t *testing.T) { r.refused(t, `not on '\(detached\)'`, refusal) })

	r = newRepo(t)
	r.stage(".gitmodules", "[submodule \"lib\"]\n\tpath = trust/lib\n\turl = ./lib\n\tignore = all\n")
	r.plan("g", "approved", true)
	r.git("switch", "-q", "-c", "plan/g")
	r.git("update-index", "--add", "--cacheinfo", "160000,"+strings.Repeat("1", 40)+",trust/lib")
	t.Run("a staged submodule update is not hidden by its ignore setting", func(t *testing.T) {
		r.refused(t, "trust/lib is outside", refusal)
	})
}

func TestConfig(t *testing.T) {
	r := newRepo(t)
	r.stage("Makefile", "all:\n#\n")
	t.Run("without koryph.toml, the Makefile cannot change on main", func(t *testing.T) {
		r.refused(t, "cannot be committed directly on main", refusal)
	})
	r.write("koryph.toml", "[workflow]\ndirect_on_main = [\"*\"]\n")
	t.Run("a working-tree koryph.toml does not widen direct_on_main", func(t *testing.T) {
		r.refused(t, "cannot be committed directly on main", refusal)
	})

	r.onMain("koryph.toml", "[workflow]\ndirect_on_main = [\"docs/*\", \"Makefile\", \"*.toml\"]\n")
	r.stage("Makefile", "all:\n##\n")
	t.Run("direct_on_main on main lets the Makefile change on main", func(t *testing.T) { r.commit(t) })
	r.stage("koryph.toml", "#\n")
	t.Run("koryph.toml takes a plan even when direct_on_main matches it", func(t *testing.T) {
		r.refused(t, "koryph.toml cannot be committed directly", refusal)
	})
	r.git("checkout", "-q", "HEAD", "koryph.toml")
	r.git("rm", "-q", "koryph.toml")
	t.Run("so does deleting it", func(t *testing.T) { r.refused(t, "koryph.toml cannot be committed directly", refusal) })

	r = newRepo(t)
	r.onMain("koryph.toml", "[workflow]\ndirect_on_main = [\"*\"]\n")
	r.stage("trust/delegates", "# delegates\n")
	t.Run("a trust/ change takes a plan even when direct_on_main is everything", func(t *testing.T) {
		r.refused(t, "trust/delegates cannot be committed directly", refusal)
	})

	r = newRepo(t)
	r.onMain("koryph.toml", "[workflow]\ndirect_on_main = [\".agents/*\", \".claude/*\", \".git*\"]\n")
	for _, p := range []string{
		".agents/skills", ".agents/skills/x/SKILL.md", ".agents/skills.lock", ".claude/skills", ".gitattributes",
		".agents/.gitattributes",
	} {
		r.stage(p, "x\n")
		t.Run(p+" takes a plan even when direct_on_main matches it", func(t *testing.T) {
			r.refused(t, p+" cannot be committed directly", refusal)
		})
		r.git("reset", "-q", "--hard")
	}
	r.stage(".agents/notes.md", "x\n")
	t.Run("another path direct_on_main matches still changes directly", func(t *testing.T) { r.commit(t) })

	r = newRepo(t)
	r.onMain("koryph.toml", "[workflow]\ndirect_on_main = [\"*\"]\n"+deploying)
	for _, p := range []string{"scripts/lib.sh", "flake.nix", "flake.lock"} {
		r.stage(p, "x\n")
		t.Run(p+" takes a plan in a project with an action", func(t *testing.T) {
			r.refused(t, p+" cannot be committed directly", refusal)
		})
		r.git("reset", "-q", "--hard")
	}

	r = newRepo(t)
	r.onMain("koryph.toml", "[workflow]\ndirect_on_main = []\n")
	r.stage("docs/user/e.md", "e\n")
	t.Run("an empty direct_on_main on main lets nothing change directly", func(t *testing.T) {
		r.refused(t, "on main only nothing change directly", refusal)
	})
	r.onMain("koryph.toml", "[workflow]\ndirect_on_main = \"docs/*\"\n")
	t.Run("a direct_on_main that is not a list is refused, naming the key", func(t *testing.T) {
		r.refused(t, "direct_on_main", refusal)
	})

	r = newRepo(t)
	r.git("switch", "-q", "-c", "plan/nomain")
	r.git("update-ref", "-d", "refs/heads/main")
	r.stage("docs/user/v.md", "v\n")
	t.Run(
		"without main, config is not taken as the defaults",
		func(t *testing.T) { r.refused(t, "no branch main to read", refusal) },
	)

	r = newRepo(t)
	r.onMain("koryph.toml", "[commit\n")
	r.stage("docs/user/p.md", "p\n")
	t.Run("an unparseable koryph.toml on main fails closed", func(t *testing.T) {
		r.refused(t, "does not parse.*Next: koryph doctor", nil)
	})
}

func TestAuthors(t *testing.T) {
	r := newRepo(t)
	r.stage("docs/user/o.md", "o\n")
	t.Run("an author in neither list cannot commit", func(t *testing.T) {
		r.refused(
			t,
			"nobody@example.com is not in trust/approvers or trust/authors",
			refusal,
			"GIT_AUTHOR_EMAIL=nobody@example.com",
		)
	})
	t.Run("an author only in trust/authors can", func(t *testing.T) { r.commit(t, "GIT_AUTHOR_EMAIL=dev@example.com") })

	r.plan("j", "approved", true, "trust/*", "docs/user/*")
	r.git("switch", "-q", "-c", "plan/j")
	r.stage("trust/authors", "# authors\n"+signer(t, "dev@example.com", "author")+signer(t, "new@example.com", "stranger"))
	r.git("commit", "-q", "-m", "chore(trust): add a contributor")
	r.stage("docs/user/j.md", "j\n")
	t.Run("a contributor a plan adds cannot commit before it merges", func(t *testing.T) {
		r.refused(t, "new@example.com is not in", refusal, "GIT_AUTHOR_EMAIL=new@example.com")
	})

	r.git("reset", "-q", "--hard")
	r.git("switch", "-q", "main")
	r.cleanNote()
	r.ok(t, merging("j", "CONFIRM="+r.id(t, "plan/j")[:12])...)
	r.stage("docs/user/j.md", "j\n")
	t.Run(
		"a contributor a plan adds can commit once it has merged",
		func(t *testing.T) { r.commit(t, "GIT_AUTHOR_EMAIL=new@example.com") },
	)
}
