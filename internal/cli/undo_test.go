// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
)

// standIn writes a git that fails the calls whose arguments match pattern, a pattern of sh's case, and runs the real
// git, found on PATH after its own directory, for every other call. It returns PATH with the stand-in first.
func standIn(t *testing.T, pattern string) string {
	dir := t.TempDir()
	script := "#!/bin/sh\ncase \"$*\" in\n" + pattern + ") echo 'the stand-in fails this' >&2; exit 1 ;;\nesac\n" +
		"PATH=${PATH#'" + dir + string(os.PathListSeparator) + "'}\nexport PATH\nexec git \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir + string(os.PathListSeparator) + os.Getenv("PATH")
}

// TestUndoFails stops a step as the step's own test does, and fails its undoing, through a stand-in git where the
// undoing is git's: the line holds
// the first failure, then the undoing's, says what may not be as before and never that it was restored, and the
// status is the first's.
func TestUndoFails(t *testing.T) {
	for _, c := range []struct {
		name string
		// undo is the undoing's git arguments, as a pattern of sh's case.
		undo string
		// first is the step's own failure and undoing the undoing's, as regular expressions.
		first, undoing string
		// what is what the undoing puts back, and restored the words that say it did.
		what, restored string
		// start makes the step's stop ready, and returns its command and a check that the undoing did not happen.
		start func(t *testing.T) (*exec.Cmd, func(t *testing.T))
	}{
		{
			name:     "a release whose tag origin refuses, and whose tag cannot be deleted",
			undo:     "'tag -d '*",
			first:    `git push did not succeed \(output above\)`,
			undoing:  "git tag failed with exit status 1: the stand-in fails this",
			what:     "the tag v1.2.3",
			restored: "no tag is left here",
			start:    refusedTag,
		},
		{
			name:     "an upgrade whose lock fails, and whose flake files cannot be restored",
			undo:     "'checkout HEAD -- '*",
			first:    `nix flake lock failed \(exit status 1, output above\)`,
			undoing:  "git checkout failed with exit status 1: the stand-in fails this",
			what:     "flake.nix and flake.lock",
			restored: "are as they were",
			start:    failedLock,
		},
		{
			name:     "an approval whose signature does not count, and whose reset of main fails",
			undo:     "'reset '*",
			first:    "the signature does not verify against trust/approvers on main",
			undoing:  "git reset failed with exit status 1: the stand-in fails this",
			what:     "main",
			restored: "is unchanged",
			start:    unsignedApproval,
		},
		{
			name:     "a skill's apply whose commit a hook refuses, and whose file cannot be removed",
			undo:     "'no call: the hook makes the folder read-only'",
			first:    `the commit was refused \(exit status 1, output above\)`,
			undoing:  `remove \S+/\.agents/skills/good/SKILL\.md: permission denied`,
			what:     "the skills' folders, the lock and the link",
			restored: "nothing is placed",
			start:    refusedApply,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			cmd, notUndone := c.start(t)
			cmd.Env = append(cmd.Env, "PATH="+standIn(t, c.undo), "LC_ALL=C")
			// Without a controlling terminal a confirmation is refused, never waited for.
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 3 {
				t.Errorf("exit: %v, not the refusal's 3", err)
			}
			line := regexp.MustCompile(c.first + "; the undoing failed too, so " + regexp.QuoteMeta(c.what) +
				" may not be as before: " + c.undoing + `\. Next: `)
			if !line.Match(out) || !refusal.Match(out) {
				t.Errorf("not /%s/ in a refusal's form:\n%s", line, out)
			}
			if strings.Contains(string(out), c.restored) {
				t.Errorf("says %q:\n%s", c.restored, out)
			}
			notUndone(t)
		})
	}
}

// refusedTag is TestRelease's push of a tag that origin's hook refuses.
func refusedTag(t *testing.T) (*exec.Cmd, func(t *testing.T)) {
	r := newRepo(t)
	r.remote(t, "origin")
	origin := strings.TrimSpace(r.ok(t, "remote", "get-url", "origin"))
	r.onMain("VERSION", "1.2.3\n")
	r.git("push", "-q", "--no-verify", "origin", "main")
	hook := "#!/bin/sh\nif grep -q ' refs/tags/'; then echo 'tags are protected here' >&2; exit 1; fi\n"
	if err := os.WriteFile(filepath.Join(origin, "hooks", "pre-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("koryph", "release", "1.2.3")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "PLAN_SIGNING_KEY="+filepath.Join(keys, "key"), "CONFIRM="+r.id(t, "main")[:12])
	return cmd, func(t *testing.T) {
		if tags := r.ok(t, "tag", "--list", "v1.2.3"); tags != "v1.2.3\n" {
			t.Errorf("tags here: %q, not the tag the undoing failed to delete", tags)
		}
	}
}

// unsignedApproval is TestApprove's approval signed by a key outside trust/approvers.
func unsignedApproval(t *testing.T) (*exec.Cmd, func(t *testing.T)) {
	r := newRepo(t)
	r.plan("k", "draft", false)
	draft := r.id(t, "main")
	cmd := exec.Command("koryph", "approve", "k")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "PLAN_SIGNING_KEY="+filepath.Join(keys, "stranger"))
	return cmd, func(t *testing.T) {
		if r.id(t, "main") == draft {
			t.Errorf("main is at %s, the draft, not at the status commit the reset failed to undo", draft)
		}
	}
}

// refusedApply is TestSkillApply's commit that a hook refuses, the hook making the placed skill's folder read-only.
func refusedApply(t *testing.T) (*exec.Cmd, func(t *testing.T)) {
	c, s := sourced(t)
	out, _ := c.fetched(s.address, "skills/good")
	block, _, _ := pinned(t, out)
	c.pinPlan(t, "place", []string{".agents/skills/good/*", ".agents/skills.lock", ".claude/skills"}, block)
	c.git("switch", "-q", "-c", "plan/place")
	c.write(".git/hooks/pre-commit", "#!/bin/sh\nchmod a-w .agents/skills/good\nexit 1\n")
	folder := filepath.Join(c.dir, ".agents/skills/good")
	t.Cleanup(func() { _ = os.Chmod(folder, 0o755) })
	cmd := exec.Command("koryph", "skill", "apply")
	cmd.Dir, cmd.Env = c.dir, os.Environ()
	return cmd, func(t *testing.T) {
		if _, err := os.Stat(filepath.Join(folder, "SKILL.md")); err != nil {
			t.Errorf("the file the undoing failed to remove: %v", err)
		}
		for _, p := range []string{".agents/skills.lock", ".claude/skills"} {
			if _, err := os.Lstat(filepath.Join(c.dir, p)); err == nil {
				t.Errorf("%s is left: the undoing stopped at the file it could not remove", p)
			}
		}
	}
}

// failedLock is TestUpgrade's lock of a flake.nix that does not parse, by a koryph linked to a local repository
// owner/koryph that holds the release v1.3.0.
func failedLock(t *testing.T) (*exec.Cmd, func(t *testing.T)) {
	tmp := t.TempDir()
	rel, bin := filepath.Join(tmp, "owner", "koryph"), filepath.Join(tmp, "koryph")
	flags := "-X main.version=1.2.3 -X main.commit=c0ffee -X 'main.repository=" + rel + "'"
	if out, err := exec.Command("go", "build", "-ldflags", flags, "-o", bin, "../../cmd/koryph").
		CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	tags := &repo{t, rel}
	if err := os.MkdirAll(rel, 0o755); err != nil {
		t.Fatal(err)
	}
	tags.git("init", "-q")
	for _, tag := range []string{"v1.2.3", "v1.3.0"} {
		tags.git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "--allow-empty", "-m", tag)
		tags.git("tag", tag)
	}
	flake := "{\n  inputs.koryph = {\n    url = \"git+file://" + rel + "?ref=refs/tags/v1.2.3\";\n    flake = false;\n" +
		"  };\n  outputs = _: { };\n}\n"
	// nix reads no cache or settings of the user's: its cache starts empty, and TestMain set XDG_CONFIG_HOME.
	t.Setenv("XDG_CACHE_HOME", filepath.Join(tmp, "cache"))
	r := newRepo(t)
	r.plan("u", "approved", true, "flake.nix", "flake.lock")
	r.stage("flake.nix", flake)
	lock := exec.Command("nix", "--extra-experimental-features", "nix-command flakes", "flake", "lock")
	if lock.Dir = r.dir; lock.Run() != nil {
		t.Fatal("nix flake lock failed")
	}
	r.git("add", "flake.lock")
	r.git("commit", "-q", "--no-verify", "-m", "build: flake")
	r.git("switch", "-q", "-c", "plan/u")
	r.stage("flake.nix", strings.Replace(flake, "outputs = _: { };", "outputs = _: { ;", 1))
	r.git("commit", "-q", "--no-verify", "-m", "build: a flake that does not parse")
	cmd := exec.Command(bin, "upgrade", "1.3.0")
	cmd.Dir, cmd.Env = r.dir, os.Environ()
	return cmd, func(t *testing.T) {
		if changed := r.ok(t, "diff", "--name-only"); changed != "flake.nix\n" {
			t.Errorf("changed from HEAD: %q, not flake.nix, which the undoing failed to restore", changed)
		}
	}
}
