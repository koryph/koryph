// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestRelease(t *testing.T) {
	r := newRepo(t)
	r.remote(t, "origin")
	origin := strings.TrimSpace(r.ok(t, "remote", "get-url", "origin"))
	r.onMain("VERSION", "1.2.3\n")
	r.git("push", "-q", "--no-verify", "origin", "main")
	release := func(v, key string, env ...string) []string {
		return append(append([]string{"PLAN_SIGNING_KEY=" + filepath.Join(keys, key)}, env...), "koryph", "release", v)
	}
	token := func() string { return "CONFIRM=" + r.id(t, "main")[:12] }
	untagged := func(tag string) func(t *testing.T) {
		return func(t *testing.T) {
			if out := r.ok(t, "tag", "--list", tag) + r.ok(t, "ls-remote", "--tags", "origin", tag); out != "" {
				t.Errorf("tags left:\n%s", out)
			}
		}
	}

	r.git("switch", "-q", "-c", "side")
	t.Run(
		"release refuses off main",
		func(t *testing.T) { r.fails(t, "'side', not main", refusal, release("1.2.3", "key")...) },
	)
	r.git("switch", "-q", "main")
	r.write("Makefile", "all:\n# changed\n")
	t.Run("release refuses a change in the working tree", func(t *testing.T) {
		r.fails(t, "working tree has changes", refusal, release("1.2.3", "key")...)
	})
	r.git("checkout", "-q", "--", "Makefile")
	r.git("commit", "-q", "--no-verify", "--allow-empty", "-m", "chore: ahead")
	t.Run("release refuses main ahead of origin/main", func(t *testing.T) {
		r.fails(t, "main is not equal to origin/main", refusal, release("1.2.3", "key")...)
	})
	r.git("reset", "-q", "--hard", "origin/main")
	r.git("remote", "set-url", "origin", origin+"-absent")
	t.Run("release refuses an origin that cannot be reached, in git's words", func(t *testing.T) {
		r.fails(t, `origin cannot be reached \(git ls-remote failed with exit status 128: fatal: .*\)`, refusal,
			release("1.2.3", "key")...)
	})
	r.git("remote", "set-url", "origin", origin)
	for _, v := range []string{"1.2", "0.03.0", "1.2.3-01"} {
		t.Run("release refuses the version "+v+", not in the form", func(t *testing.T) {
			r.fails(t, "'"+regexp.QuoteMeta(v)+"' is not a version MAJOR\\.MINOR\\.PATCH", refusal, release(v, "key")...)
		})
	}
	t.Run("release refuses a version that is not VERSION and leaves no tag here or on origin", func(t *testing.T) {
		r.fails(t, `'1\.2\.4' is not VERSION \(1\.2\.3\)`, refusal, release("1.2.4", "key", token())...)
		untagged("v1.2.4")(t)
	})
	t.Run("a wrong CONFIRM is refused", func(t *testing.T) {
		r.fails(t, "does not match", refusal, release("1.2.3", "key", "CONFIRM=000000000000")...)
	})
	t.Run("and leaves no tag", untagged("v1.2.3"))
	t.Run("release with its token pushes the tag, saying when it signs and when it pushes", func(t *testing.T) {
		shows(t, r.ok(t, release("1.2.3", "key", token())...),
			`^koryph release: signing the tag v1\.2\.3$`, `^koryph release: pushing the tag v1\.2\.3 to origin$`)
	})
	t.Run("the tag as origin holds it verifies against trust/approvers", func(t *testing.T) {
		signers := filepath.Join(t.TempDir(), "signers")
		if err := os.WriteFile(signers, []byte(r.ok(t, "show", "main:trust/approvers")), 0o644); err != nil {
			t.Fatal(err)
		}
		r.ok(t, "-C", origin, "-c", "gpg.ssh.allowedSignersFile="+signers, "tag", "-v", "v1.2.3")
		if peeled := r.ok(t, "-C", origin, "rev-parse", "v1.2.3^{commit}"); peeled != r.id(t, "main")+"\n" {
			t.Errorf("origin's tag peels to %s", peeled)
		}
		if out := r.ok(
			t,
			"-C",
			origin,
			"tag",
			"--list",
			"--format=%(contents)",
			"v1.2.3",
		); !strings.HasPrefix(
			out,
			"1.2.3\n-----BEGIN SSH SIGNATURE",
		) {
			t.Errorf("message:\n%s", out)
		}
	})

	r.git("tag", "-d", "v1.2.3")
	t.Run("release refuses a tag only origin has", func(t *testing.T) {
		r.fails(t, "the tag v1.2.3 already exists", refusal, release("1.2.3", "key", token())...)
	})
	t.Run("and made no local tag", func(t *testing.T) {
		if out := r.ok(t, "tag"); out != "" {
			t.Errorf("tags:\n%s", out)
		}
	})
	r.git("push", "-q", "--no-verify", "origin", ":refs/tags/v1.2.3")
	r.git("tag", "v1.2.3")
	tagged := r.id(t, "refs/tags/v1.2.3")
	t.Run("release refuses a tag only here", func(t *testing.T) {
		r.fails(t, "the tag v1.2.3 already exists", refusal, release("1.2.3", "key", token())...)
		if r.id(t, "refs/tags/v1.2.3") != tagged {
			t.Error("the existing tag v1.2.3 was replaced")
		}
	})
	r.onMain("VERSION", "1.2.3 \n")
	r.git("push", "-q", "--no-verify", "origin", "main")
	r.fails(t, `'1\.2\.3' is not VERSION \(1\.2\.3 \)`, refusal, release("1.2.3", "key", token())...)

	r.git("rm", "-q", "VERSION")
	r.git("commit", "-q", "--no-verify", "-m", "chore: no VERSION")
	r.git("push", "-q", "--no-verify", "origin", "main")
	t.Run("a project without a VERSION file releases the version given", func(t *testing.T) {
		r.ok(t, release("2.0.0-rc.1", "key", token())...)
		if out := r.ok(t, "ls-remote", "--tags", "origin", "v2.0.0-rc.1"); out == "" {
			t.Error("origin has no tag v2.0.0-rc.1")
		}
	})

	r.stage("trust/delegates", signer(t, "bot@example.com", "delegate"))
	r.stage(
		"koryph.toml",
		"[autonomy]\napprove = \"delegate\"\nmerge = \"delegate\"\npush = \"delegate\"\n",
	)
	r.git("commit", "-q", "--no-verify", "-m", "chore: delegate every step")
	r.git("push", "-q", "--no-verify", "origin", "main")
	t.Run("a tag signed by a delegate's key is refused", func(t *testing.T) {
		r.fails(
			t,
			"the tag's signature does not verify against trust/approvers on main",
			refusal,
			release("2.0.1", "delegate", token())...)
		untagged("v2.0.1")(t)
	})

	hook := "#!/bin/sh\nif grep -q ' refs/tags/'; then echo 'tags are protected here' >&2; exit 1; fi\n"
	if err := os.WriteFile(filepath.Join(origin, "hooks", "pre-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Run("a remote that refuses the tag is a refusal that leaves no tag here", func(t *testing.T) {
		r.fails(t, "(?s)tags are protected here.*git push did not succeed", refusal, release("2.0.1", "key", token())...)
		untagged("v2.0.1")(t)
	})

	_ = os.Remove(filepath.Join(origin, "hooks", "pre-receive"))
	r.git("branch", "-M", "trunk")
	r.git("config", "koryph.main", "trunk")
	r.git("commit", "-q", "--no-verify", "--allow-empty", "-m", "chore: on trunk")
	r.git("push", "-q", "--no-verify", "origin", "trunk")
	t.Run("in a clone whose main branch is trunk, release tags trunk against origin's trunk", func(t *testing.T) {
		r.ok(t, release("2.0.1", "key", "CONFIRM="+r.id(t, "trunk")[:12])...)
		if out := r.ok(t, "ls-remote", "origin", "refs/tags/v2.0.1^{}"); !strings.HasPrefix(out, r.id(t, "trunk")) {
			t.Errorf("origin's tag:\n%s", out)
		}
	})
}
