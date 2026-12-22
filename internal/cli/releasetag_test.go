// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The release workflow's tag check, run as the workflow runs it.
func TestReleaseTagCheck(t *testing.T) {
	script, err := filepath.Abs("../../.github/release-tag.sh")
	if err != nil {
		t.Fatal(err)
	}
	r := newRepo(t)
	r.remote(t, "origin")
	before := r.id(t, "main")
	r.onMain("VERSION", "1.2.3\n")
	r.git("push", "-q", "--no-verify", "origin", "main")
	released := r.id(t, "main")
	r.git("switch", "-q", "-c", "side")
	r.git("commit", "-q", "--no-verify", "--allow-empty", "-m", "fix: off main")
	side := r.id(t, "side")

	// tag makes the annotated tag name at commit, signed with key unless key is empty.
	tag := func(name, key, commit string) {
		args := []string{"tag", "-f", "-a", "-m", name, name, commit}
		if key != "" {
			args = []string{"-c", "gpg.format=ssh", "-c", "user.signingkey=" + filepath.Join(keys, key),
				"tag", "-f", "-s", "-m", name, name, commit}
		}
		r.git(args...)
	}
	const push, byHand, main, unverified = "push", "workflow_dispatch", "refs/heads/main",
		"the signature does not verify against trust/approvers"
	for _, c := range []struct {
		name            string
		signed, key, at string // the name the tag object holds, its signing key and commit
		tag, event, ref string
		sha, refusal    string // GITHUB_SHA, and the refusal or empty when the tag passes
	}{
		{"an approver's tag pushed on main passes", "v1.2.3", "key", released, "v1.2.3", push, "refs/tags/v1.2.3", released,
			""},
		{"the same tag run by hand from main passes", "v1.2.3", "key", released, "v1.2.3", byHand, main, side, ""},
		{"a key not in trust/approvers is refused", "v1.2.3", "delegate", released, "v1.2.3", push, "refs/tags/v1.2.3",
			released, unverified},
		{"an unsigned tag is refused", "v1.2.3", "", released, "v1.2.3", push, "refs/tags/v1.2.3", released, unverified},
		{"a tag that is not VERSION is refused", "v1.2.4", "key", released, "v1.2.4", push, "refs/tags/v1.2.4", released,
			"VERSION at " + released + " is not 1.2.4"},
		{"a commit off main is refused", "v1.2.3", "key", side, "v1.2.3", push, "refs/tags/v1.2.3", side,
			side + " is not on origin/main"},
		{"a tag signed under another name is refused", "v1.2.5", "key", released, "v1.2.3", push, "refs/tags/v1.2.3",
			released, "the tag object at v1.2.3 is signed as v1.2.5"},
		{"a push that named another commit is refused", "v1.2.3", "key", released, "v1.2.3", push, "refs/tags/v1.2.3",
			before, "which the push named"},
		{"a run by hand from the tag is refused", "v1.2.3", "key", released, "v1.2.3", byHand, "refs/tags/v1.2.3", released,
			"a run by hand starts from main"},
	} {
		t.Run(c.name, func(t *testing.T) {
			tag(c.signed, c.key, c.at)
			r.git("tag", "-f", c.tag, c.signed)
			output := filepath.Join(t.TempDir(), "output")
			if err := os.WriteFile(output, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			run := []string{"TAG=" + c.tag, "GITHUB_EVENT_NAME=" + c.event, "GITHUB_REF=" + c.ref, "GITHUB_SHA=" + c.sha,
				"GITHUB_OUTPUT=" + output, "/bin/sh", script}
			want := ""
			if c.refusal == "" {
				r.ok(t, run...)
				want = "object=" + r.id(t, "refs/tags/v1.2.3") + "\ncommit=" + released + "\n"
			} else {
				r.fails(t, regexp.QuoteMeta(c.refusal), nil, run...)
			}
			if got, err := os.ReadFile(output); err != nil || string(got) != want {
				t.Errorf("output %q (%v), want %q", got, err, want)
			}
		})
	}
}
