// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The project's flake takes the tag of a local repository, owner/koryph, which this test's koryph is linked
// to, and a second local repository, both as non-flake inputs, so nix flake lock reaches no network.
func TestUpgrade(t *testing.T) {
	tmp := t.TempDir()
	rel, other, bin := filepath.Join(tmp, "owner", "koryph"), filepath.Join(tmp, "other"), filepath.Join(tmp, "koryph")
	flags := "-X main.version=1.2.3 -X main.commit=c0ffee -X 'main.repository=" + rel + "'"
	if out, err := exec.Command("go", "build", "-ldflags", flags, "-o", bin, "../../cmd/koryph").
		CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	tags, side := &repo{t, rel}, &repo{t, other}
	for _, d := range []*repo{tags, side} {
		if err := os.MkdirAll(d.dir, 0o755); err != nil {
			t.Fatal(err)
		}
		d.git("init", "-q")
		d.git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "--allow-empty", "-m", "r")
	}
	for _, tag := range []string{"v1.2.3", "v1.3.0", "v1.10.0", "v2.0.0-rc.1"} {
		tags.git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "--allow-empty", "-m", tag)
		tags.git("tag", tag)
	}
	input := "git+file://" + rel + "?ref=refs/tags/v"
	flake := func(v string) string {
		return "{\n  inputs.koryph = {\n    url = \"" + input + v + "\";\n    flake = false;\n  };\n" +
			"  inputs.other = {\n    url = \"git+file://" + other + "\";\n    flake = false;\n  };\n  outputs = _: { };\n}\n"
	}
	r := newRepo(t)
	r.plan("u", "approved", true, "flake.nix", "flake.lock", "docs/user/*")
	r.stage("flake.nix", flake("1.2.3"))
	lock := exec.Command("nix", "--extra-experimental-features", "nix-command flakes", "flake", "lock")
	if lock.Dir = r.dir; lock.Run() != nil {
		t.Fatal("nix flake lock failed")
	}
	r.git("add", "flake.lock")
	r.git("commit", "-q", "--no-verify", "-m", "build: flake")
	r.git("switch", "-q", "-c", "plan/u")
	// A new commit on the other input's branch: locking it again would move its entry.
	side.git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "--allow-empty", "-m", "o")

	upgrade := func(args ...string) (string, error) {
		cmd := exec.Command(bin, append([]string{"upgrade"}, args...)...)
		cmd.Dir = r.dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	head := func() string { return strings.TrimSpace(r.ok(t, "rev-parse", "HEAD")) }
	// unchanged runs the upgrade, which must be refused for reason why with flake.nix, flake.lock and HEAD
	// as they were.
	unchanged := func(t *testing.T, why string, args ...string) {
		before, lock, id := r.read("flake.nix"), r.read("flake.lock"), head()
		out, err := upgrade(args...)
		if err == nil || !regexp.MustCompile(why).MatchString(out) || !refusal.MatchString(out) {
			t.Errorf("upgrade %v: %v, not refused with /%s/:\n%s", args, err, why, out)
		}
		if r.read("flake.nix") != before || r.read("flake.lock") != lock || head() != id {
			t.Errorf("upgrade %v changed flake.nix, flake.lock or HEAD", args)
		}
	}
	node := func(name string) string {
		var lock struct{ Nodes map[string]json.RawMessage }
		_ = json.Unmarshal([]byte(r.read("flake.lock")), &lock)
		return string(lock.Nodes[name])
	}
	// upgraded runs the upgrade, which must move koryph's input from old to v in one commit of the two files.
	upgraded := func(t *testing.T, old, v string, args ...string) {
		before, koryph, side := r.read("flake.nix"), node("koryph"), node("other")
		out, err := upgrade(args...)
		if want := "upgraded: koryph v" + old + " to v" + v + " in commit "; err != nil || !strings.Contains(out, want) {
			t.Errorf("upgrade %v: %v, not %q:\n%s", args, err, want, out)
		}
		if after := r.read("flake.nix"); after != strings.Replace(before, input+old+`"`, input+v+`"`, 1) {
			t.Errorf("flake.nix:\n%s", after)
		}
		if node("koryph") == koryph || !strings.Contains(node("koryph"), `"ref": "refs/tags/v`+v+`"`) ||
			node("other") != side {
			t.Errorf("flake.lock:\n%s", r.read("flake.lock"))
		}
		if got := r.ok(t, "show", "--name-only", "--format=%s%n%(trailers:key=Plan)", "HEAD"); got !=
			"build(deps): koryph v"+old+" to v"+v+"\nPlan: plans/u.md\n\n\nflake.lock\nflake.nix\n" {
			t.Errorf("the commit:\n%s", got)
		}
	}

	t.Run("refused with the repository unreachable", func(t *testing.T) {
		if err := os.Rename(rel, rel+".away"); err != nil {
			t.Fatal(err)
		}
		defer os.Rename(rel+".away", rel)
		unchanged(t, "koryph's repository "+regexp.QuoteMeta(rel)+" cannot be reached")
	})
	r.git("switch", "-q", "main")
	t.Run("refused on the main branch", func(t *testing.T) { unchanged(t, "the checkout is on main") })
	r.git("switch", "-q", "plan/u")
	r.write("flake.nix", flake("1.2.3")+"# edited\n")
	t.Run("refused with a change to flake.nix", func(t *testing.T) { unchanged(t, "uncommitted changes") })
	r.git("checkout", "--", "flake.nix")
	r.stage("flake.lock", r.read("flake.lock")+"\n")
	t.Run("refused with a staged change to flake.lock", func(t *testing.T) { unchanged(t, "uncommitted changes") })
	r.git("reset", "-q", "--hard")
	t.Run("a version with no release is refused", func(t *testing.T) {
		unchanged(t, "has no release v9\\.9\\.9", "9.9.9")
	})
	for _, c := range []struct{ name, text string }{
		{"no", "{ outputs = _: { }; }\n"},
		{"two", strings.Replace(flake("1.2.3"), "  outputs", "  inputs.again.url = \""+input+"1.2.3\";\n  outputs", 1)},
	} {
		r.stage("flake.nix", c.text)
		r.git("commit", "-q", "--no-verify", "-m", "build: flake")
		t.Run("refused with "+c.name+" matching strings in flake.nix", func(t *testing.T) {
			unchanged(t, "strings naming owner/koryph at a release tag, not one. Next: write koryph's input as one string")
		})
		r.git("reset", "-q", "--hard", "HEAD~")
	}

	r.stage("docs/user/s.md", "staged\n")
	t.Run("a named version is taken, other staged files staying staged", func(t *testing.T) {
		upgraded(t, "1.2.3", "1.3.0", "1.3.0")
		if staged := r.ok(t, "diff", "--cached", "--name-only"); staged != "docs/user/s.md\n" {
			t.Errorf("staged after the upgrade: %q", staged)
		}
	})
	t.Run("the newest release is taken", func(t *testing.T) { upgraded(t, "1.3.0", "1.10.0") })
	t.Run("at that release already it says so and makes no commit", func(t *testing.T) {
		id := head()
		if out, err := upgrade(); err != nil || out != "at koryph v1.10.0 already: nothing changed\n" || head() != id {
			t.Errorf("upgrade: %v\n%s", err, out)
		}
	})
	t.Run("an older release named is taken", func(t *testing.T) { upgraded(t, "1.10.0", "1.2.3", "1.2.3") })

	r.stage("flake.nix", strings.Replace(flake("1.2.3"), "outputs = _: { };", "outputs = _: { ;", 1))
	r.git("commit", "-q", "--no-verify", "-m", "build: flake")
	t.Run("a lock that cannot be updated leaves both files as they were", func(t *testing.T) {
		unchanged(t, "nix flake lock failed \\(output above\\)", "1.3.0")
	})
	r.git("reset", "-q", "--hard", "HEAD~")
	r.git("switch", "-q", "main")
	r.plan("x", "approved", true, "flake.nix")
	r.git("switch", "-q", "-c", "plan/x", "plan/u")
	t.Run("a commit the scope guard refuses leaves both files as they were", func(t *testing.T) {
		unchanged(t, "(?s)flake.lock is outside plans/x.md.*the commit was refused \\(output above\\)", "1.3.0")
	})
}
