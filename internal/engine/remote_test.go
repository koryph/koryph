// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
)

const hostsPool = "# alias platform state slots\nlocal aarch64-darwin on 1 # this machine\nbox-x x86_64-linux on 3\nbox-a aarch64-linux off 1\nbox-b x86_64-linux on two\n"

func TestRemote(t *testing.T) {
	r := newRepo(t)
	tmp, _ := filepath.EvalSymlinks(t.TempDir())
	home, probe, stub := filepath.Join(tmp, "home"), filepath.Join(tmp, "probe"), filepath.Join(tmp, "stub")
	env := []string{"HOME=" + home, "XDG_CONFIG_HOME=", "XDG_CACHE_HOME=", "PROBE=" + probe, "PATH=" + stub + ":" + os.Getenv("PATH")}
	for _, d := range []string{probe, stub, filepath.Join(home, ".config/koryph")} {
		_ = os.MkdirAll(d, 0o755)
	}
	_ = os.WriteFile(filepath.Join(stub, "nix"), []byte("#!/bin/sh\n[ \"$1 $2\" = 'develop --command' ] || exit 64\nshift 2\nexec \"$@\"\n"), 0o755)
	_ = os.WriteFile(filepath.Join(stub, "ssh"), []byte("#!/bin/sh\necho \"$1\" >\"$PROBE/ssh-host\"\ncat >/dev/null\n"), 0o755)
	pool := filepath.Join(home, ".config/koryph/hosts")
	_ = os.WriteFile(pool, []byte(hostsPool), 0o600)
	r.stage("Makefile", "probe:\n\tgit rev-parse HEAD >$$PROBE/head; git status --porcelain >$$PROBE/status; pwd >$$PROBE/dir\n"+
		"broken:\n\tpwd >$$PROBE/dir; exit 3\n")
	r.git("commit", "-q", "--no-verify", "-m", "test: probe targets") // setup only
	read := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(probe, name))
		return strings.TrimSpace(string(b))
	}
	removed := func(t *testing.T) {
		if d := read("dir"); !regexp.MustCompile(`^` + regexp.QuoteMeta(home) + `/koryph-jobs/job\.[^/]+/src$`).MatchString(d) {
			t.Errorf("ran in %q", d)
		} else if _, err := os.Stat(filepath.Dir(d)); err == nil {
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
		if info, _ := os.Stat(pool); info.Mode().Perm() != 0o600 {
			t.Errorf("the pool's mode is %v", info.Mode())
		}
	})

	r.write("docs/user/.gitkeep", "uncommitted\n")
	t.Run("a job on local runs the target", func(t *testing.T) {
		shows(t, r.ok(t, append(env, "koryph", "remote", "probe", "local")...), `^remote: job on local$`, `^remote: make probe at [0-9a-f]+$`)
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
	slot, _ := os.Create(filepath.Join(home, ".cache/koryph/slots/local.1.lock"))
	_ = syscall.Flock(int(slot.Fd()), syscall.LOCK_EX)
	cmd := exec.Command("koryph", "remote", "probe", "local")
	cmd.Dir, cmd.Env = r.dir, append(os.Environ(), env...)
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewScanner(stderr)
	for lines.Scan() && lines.Text() != "remote: every slot is busy; waiting for local" {
	}
	t.Run("with every slot held, the job blocks on the slot lock without running", func(t *testing.T) {
		if lines.Text() != "remote: every slot is busy; waiting for local" || read("head") != "" {
			t.Errorf("last line %q, head %q", lines.Text(), read("head"))
		}
	})
	slot.Close()
	for lines.Scan() {
	}
	t.Run("it runs once the slot is released", func(t *testing.T) {
		if err := cmd.Wait(); err != nil || read("head") != r.id(t, "HEAD") {
			t.Errorf("%v, head %q", err, read("head"))
		}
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
}
