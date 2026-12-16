// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
)

const hostsPool = "# alias platform state slots\n" +
	"local aarch64-darwin on 1 # this machine\n" +
	"box-x x86_64-linux on 3\n" +
	"box-a aarch64-linux off 1\n" +
	"box-b x86_64-linux on two\n"

// sshStub records the host it was asked to reach in $PROBE/ssh-host, and exits $SSH_FAIL when that is set: after
// reading the bundle for 7, a job's own status, and before it otherwise.
const sshStub = "#!/bin/sh\necho \"$1\" >\"$PROBE/ssh-host\"\n[ \"$SSH_FAIL\" != 7 ] || cat >/dev/null\n" +
	"[ -z \"$SSH_FAIL\" ] || exit \"$SSH_FAIL\"\ncat >/dev/null\n"

func TestRemote(t *testing.T) {
	r := newRepo(t)
	tmp, _ := filepath.EvalSymlinks(t.TempDir())
	home, probe, stub := filepath.Join(tmp, "home"), filepath.Join(tmp, "probe"), filepath.Join(tmp, "stub")
	env := []string{
		"HOME=" + home,
		"XDG_CONFIG_HOME=",
		"XDG_CACHE_HOME=",
		"PROBE=" + probe,
		"PATH=" + stub + ":" + os.Getenv("PATH"),
	}
	for _, d := range []string{probe, stub, filepath.Join(home, ".config/koryph")} {
		_ = os.MkdirAll(d, 0o755)
	}
	_ = os.WriteFile(
		filepath.Join(stub, "nix"),
		[]byte("#!/bin/sh\n[ \"$1 $2\" = 'develop --command' ] || exit 64\nshift 2\nexec \"$@\"\n"),
		0o755,
	)
	_ = os.WriteFile(filepath.Join(stub, "ssh"), []byte(sshStub), 0o755)
	pool := filepath.Join(home, ".config/koryph/hosts")
	_ = os.WriteFile(pool, []byte(hostsPool), 0o600)
	_ = os.Chmod(pool, 0o640)
	r.stage(
		"Makefile",
		"probe:\n\tgit rev-parse HEAD >$$PROBE/head; git status --porcelain >$$PROBE/status; pwd >$$PROBE/dir\n"+
			"broken:\n\tpwd >$$PROBE/dir; exit 3\n"+
			"trunk:\n\tgit config koryph.main >$$PROBE/main; git rev-parse trunk >$$PROBE/trunk\n",
	)
	r.git("commit", "-q", "--no-verify", "-m", "test: probe targets") // setup only
	read := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(probe, name))
		return strings.TrimSpace(string(b))
	}
	removed := func(t *testing.T) {
		if d := read(
			"dir",
		); !regexp.MustCompile(`^` + regexp.QuoteMeta(home) + `/koryph-jobs/job\.[^/]+/src$`).
			MatchString(d) {
			t.Errorf("ran in %q", d)
		} else if _, err := os.Stat(
			filepath.Dir(d),
		); err == nil {
			t.Errorf("%s is left", filepath.Dir(d))
		}
	}

	t.Run("koryph host turns a remote host off", func(t *testing.T) {
		shows(t, r.ok(t, append(env, "koryph", "host", "box-x", "off")...), `^remote: box-x is off$`)
	})
	t.Run("hosts shows it off", func(t *testing.T) {
		shows(t, r.ok(t, append(env, "koryph", "hosts")...), `^box-x x86_64-linux off 3$`)
	})
	t.Run("koryph host turns it back on", func(t *testing.T) {
		r.ok(t, append(env, "koryph", "host", "box-x", "on")...)
		if b, _ := os.ReadFile(pool); string(b) != hostsPool {
			t.Errorf("the pool is now:\n%s", b)
		}
		if info, _ := os.Stat(pool); info.Mode().Perm() != 0o640 {
			t.Errorf("the pool's mode is %v", info.Mode())
		}
	})
	indented := hostsPool + "  box-i x86_64-linux on 1\n"
	_ = os.WriteFile(pool, []byte(indented), 0o640)
	t.Run("koryph host with an empty or blank name is refused, and the pool is unchanged", func(t *testing.T) {
		for _, name := range []string{"", " "} {
			var exit *exec.ExitError
			if out, err := r.try(append(env, "koryph", "host", name, "on")...); !errors.As(err, &exit) ||
				exit.ExitCode() != report.Refused || !strings.Contains(out, "the host name is empty") {
				t.Errorf("koryph host %q (%v):\n%s", name, err, out)
			}
			if b, _ := os.ReadFile(pool); string(b) != indented {
				t.Errorf("after koryph host %q the pool is now:\n%s", name, b)
			}
		}
	})
	_ = os.WriteFile(pool, []byte(hostsPool), 0o640)

	r.write("docs/user/.gitkeep", "uncommitted\n")
	t.Run("a job on local runs the target", func(t *testing.T) {
		shows(
			t,
			r.ok(t, append(env, "koryph", "remote", "probe", "local")...),
			`^remote: job on local$`,
			`^remote: make probe at [0-9a-f]+$`,
		)
	})
	t.Run("it receives exactly the committed HEAD", func(t *testing.T) {
		if read("head") != r.id(t, "HEAD") || read("status") != "" {
			t.Errorf("head %s, status %q", read("head"), read("status"))
		}
	})
	t.Run("it runs in a job directory under ~/koryph-jobs, removed on success", removed)
	t.Run("a failing target fails the job", func(t *testing.T) {
		r.fails(t, `broken\] Error 3`, nil, append(env, "koryph", "remote", "broken", "local")...)
	})
	t.Run("its job directory is removed on failure too", removed)
	t.Run("a bad target name is refused", func(t *testing.T) {
		r.fails(t, "bad target name", refusal, append(env, "koryph", "remote", "probe;true", "local")...)
	})

	_ = os.Remove(filepath.Join(probe, "head"))
	t.Run("a platform selects a host of that platform", func(t *testing.T) {
		r.ok(t, append(env, "koryph", "remote", "probe", "auto", "x86_64-linux")...)
	})
	t.Run("that host is box-x, not local", func(t *testing.T) {
		if read("ssh-host") != "box-x" || read("head") != "" {
			t.Errorf("ssh to %q, head %q", read("ssh-host"), read("head"))
		}
	})
	t.Run("a platform with no enabled host is refused", func(t *testing.T) {
		r.fails(t, "no enabled host", refusal, append(env, "koryph", "remote", "probe", "auto", "aarch64-linux")...)
	})
	big := make([]byte, 1<<20)
	_, _ = rand.NewChaCha8([32]byte{}).Read(big)
	r.write("big", string(big))
	r.git("add", "big")
	r.git("commit", "-q", "--no-verify", "-m", "test: a bundle larger than a pipe") // setup only
	t.Run("a host that stops before reading the bundle fails the job instead of hanging", func(t *testing.T) {
		r.fails(t, "remote: job on box-x", nil, append(env, "SSH_FAIL=1", "koryph", "remote", "probe", "box-x")...)
	})
	t.Run("a host ssh cannot reach is refused, naming it", func(t *testing.T) {
		r.fails(
			t,
			"ssh could not run it on box-x .*Next: check that box-x is up, "+
				"or turn it off \\(koryph host box-x off\\) \\(owner\\)",
			refusal,
			append(env, "SSH_FAIL=255", "koryph", "remote", "probe", "box-x")...)
	})
	t.Run("a job's own exit status is returned unchanged", func(t *testing.T) {
		var exit *exec.ExitError
		if out, err := r.try(append(env, "SSH_FAIL=7", "koryph", "remote", "probe", "box-x")...); !errors.As(err, &exit) ||
			exit.ExitCode() != 7 {
			t.Errorf("koryph remote (%v):\n%s", err, out)
		}
	})
	r.git("branch", "-M", "trunk")
	r.git("config", "koryph.main", "trunk")
	t.Run("in a clone whose main branch is trunk, the job's bundle and checkout carry trunk", func(t *testing.T) {
		r.ok(t, append(env, "koryph", "remote", "trunk", "local")...)
		if read("main") != "trunk" || read("trunk") != r.id(t, "trunk") {
			t.Errorf("koryph.main %q, trunk %q", read("main"), read("trunk"))
		}
	})
}

// transport matches, in git's trace2 events, a transport command or a child git started to reach a repository.
var transport = regexp.MustCompile(
	`"name":"(fetch|push|pull|clone|ls-remote|fetch-pack|send-pack|upload-pack|receive-pack)"|"child_class":"transport/`,
)

// lsRemoteLeft checks that trace, git's trace2 events, holds one git ls-remote --refs --tags of koryph's repository,
// and returns the events of every other process.
// TestSlotLock runs remote in this process on a repository of its own, with a lock function that records each attempt:
// with every slot held the job waits on the slot lock, and runs once the lock is granted.
func TestSlotLock(t *testing.T) {
	tmp, _ := filepath.EvalSymlinks(t.TempDir())
	dir, probe, stub, user := filepath.Join(tmp, "repo"), filepath.Join(tmp, "probe"), filepath.Join(tmp, "stub"),
		filepath.Join(tmp, "config")
	for _, d := range []string{dir, probe, stub, user} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(tmp, "gitconfig"), nil, 0o644)
	for k, v := range map[string]string{
		"GIT_CONFIG_GLOBAL": filepath.Join(tmp, "gitconfig"), "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "test", "GIT_AUTHOR_EMAIL": "test@example.com",
		"GIT_COMMITTER_NAME": "test", "GIT_COMMITTER_EMAIL": "test@example.com",
		"HOME": filepath.Join(tmp, "home"), "XDG_CACHE_HOME": filepath.Join(tmp, "cache"), "PROBE": probe,
		"PATH": stub + string(os.PathListSeparator) + os.Getenv("PATH"),
	} {
		t.Setenv(k, v)
	}
	_ = os.WriteFile(
		filepath.Join(stub, "nix"),
		[]byte("#!/bin/sh\n[ \"$1 $2\" = 'develop --command' ] || exit 64\nshift 2\nexec \"$@\"\n"),
		0o755,
	)
	_ = os.WriteFile(filepath.Join(user, "hosts"), []byte("local aarch64-darwin on 1\n"), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "Makefile"), []byte("probe:\n\tgit rev-parse HEAD >$$PROBE/head\n"), 0o644)
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "Makefile"}, {"commit", "-q", "-m", "probe"}} {
		cmd := exec.Command("git", args...)
		if cmd.Dir = dir; cmd.Run() != nil {
			t.Fatalf("git %s failed", args[0])
		}
	}
	read := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(probe, name))
		return strings.TrimSpace(string(b))
	}
	var locks []string
	flock := func(fd, how int) error {
		if how&syscall.LOCK_NB != 0 {
			locks = append(locks, "try")
			return syscall.EWOULDBLOCK
		}
		locks = append(locks, "wait with head "+strconv.Quote(read("head")))
		return nil
	}
	var out strings.Builder
	status := remote(git.Open(dir, ""), report.IO{Out: &out, Err: &out}, user, flock, "probe", "local", "any")
	t.Run("with every slot held, the job blocks on the slot lock without running", func(t *testing.T) {
		if !slices.Equal(locks, []string{"try", `wait with head ""`}) {
			t.Errorf("locks: %q", locks)
		}
	})
	t.Run("it runs once the slot is released", func(t *testing.T) {
		if status != 0 {
			t.Errorf("status %d:\n%s", status, out.String())
		}
	})
	head, _ := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	t.Run("and receives the committed HEAD", func(t *testing.T) {
		if read("head") != strings.TrimSpace(string(head)) {
			t.Errorf("head %q", read("head"))
		}
	})
}

func lsRemoteLeft(t *testing.T, trace []byte) []byte {
	var sids []string
	for line := range strings.Lines(string(trace)) {
		var e struct {
			Event, Sid string
			Argv       []string
		}
		if json.Unmarshal([]byte(line), &e) == nil && e.Event == "start" && slices.Contains(e.Argv, "ls-remote") {
			if !slices.Equal(e.Argv[1:], []string{"ls-remote", "--refs", "--tags", releases}) {
				t.Errorf("stats ran %v", e.Argv)
			}
			sids = append(sids, e.Sid)
		}
	}
	if len(sids) != 1 {
		t.Fatalf("stats ran git ls-remote %d times", len(sids))
	}
	// A child's sid extends its parent's.
	return regexp.MustCompile(`(?m)^.*"sid":"`+regexp.QuoteMeta(sids[0])+`.*\n`).ReplaceAll(trace, nil)
}

// Each command Usage lists but push, release, remote, outdated and upgrade, stats --json, and each hook named here,
// runs in a clone with an origin without a git transport or ssh, but for each stats run's one git ls-remote of
// koryph's repository.
func TestNoTransportOrSSH(t *testing.T) {
	c, env := roled(t, "harnesses = [\"claude\"]\n[claude]\nplanning = \"big\"\n")
	c.ok(t, append(env, "koryph", "enter")...)
	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "ssh"), []byte(sshStub), 0o755)
	c.write("../config/koryph/hosts", hostsPool)
	c.write("../note.md", "docs(user): change\nFix cycles: 0\n")
	c.approved(t, "p", plain)
	c.startBranch("p")
	c.commit(t)
	c.git("switch", "-q", "main")
	c.git("worktree", "add", "-q", filepath.Join(tmp, "wt"), "plan/p") // so merge keeps plan/p for diff
	w := &repo{t, filepath.Join(tmp, "wt")}
	w.stage("docs/user/w.md", "docs(user): change\n")
	c.write(".git/worktrees/wt/rebase-apply/author-script", "GIT_AUTHOR_EMAIL='test@example.com'\n")
	_ = os.Remove(filepath.Join(c.dir, ".git/hooks/pre-push"))
	c.write(".koryph/VERSION", "stale\n")
	c.onMain("plans/q.md", "---\nstatus: draft\n"+plain+"---\n")
	env = append(
		env,
		"PROBE="+tmp,
		"PATH="+tmp+":"+os.Getenv("PATH"),
		"PLAN_SIGNING_KEY="+filepath.Join(keys, "key"),
		"GIT_TRACE2_EVENT="+filepath.Join(tmp, "trace"),
		"XDG_CACHE_HOME="+tmp,
	)
	args := map[string][]string{
		"approve": {"q"},
		"review":  {"p"},
		"merge":   {"p", "../note.md"},
		"diff":    {"p"},
		"role":    {"reviewer"},
		"host":    {"box-x", "off"},
	}
	runs := [][]string{
		{"hook", "pre-commit"},
		{"hook", "commit-msg", "docs/user/w.md"},
		{"hook", "pre-applypatch"},
		{"hook", "applypatch-msg", "docs/user/w.md"},
	}
	for _, line := range Usage {
		if name := strings.Fields(line)[0]; !slices.Contains(
			[]string{"push", "release", "remote", "outdated", "upgrade"},
			name,
		) {
			runs = append(runs, append([]string{name}, args[name]...))
		}
	}
	runs = append(runs, []string{"doctor"}) // again, after setup and enter have repaired the clone
	runs = append(runs, []string{"stats", "--json"})
	for _, run := range runs {
		run = append([]string{"koryph"}, run...)
		if run[1] == "merge" { // main has moved since plan/p branched, so merge confirms the rebased tip
			run = append([]string{"CONFIRM=" + c.rebased(t, "p")[:12]}, run...)
		}
		r := map[bool]*repo{false: c, true: w}[run[1] == "hook"] // hooks run in plan/p's checkout, a change staged
		out, _ := r.try(append(env, run...)...)
		trace, _ := os.ReadFile(filepath.Join(tmp, "trace"))
		if run[1] == "stats" {
			trace = lsRemoteLeft(t, trace)
		}
		if _, ssh := os.Stat(filepath.Join(tmp, "ssh-host")); transport.Match(trace) || ssh == nil {
			t.Errorf("%v ran a git transport or ssh: %s\n%s", run, transport.FindAll(trace, -1), out)
		}
		_ = os.Remove(filepath.Join(tmp, "trace"))
		_ = os.Remove(filepath.Join(tmp, "ssh-host"))
	}
}
