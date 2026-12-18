// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/koryph/koryph/internal/report"
)

// The tests' koryph, version 1.2.3, is linked to the repository releases, which this test creates; each step
// adds tags, and koryph runs outside any git repository.
func TestOutdated(t *testing.T) {
	away, tags := &repo{t, t.TempDir()}, &repo{t, releases}
	says := func(t *testing.T, want string) {
		if out := away.ok(t, "koryph", "outdated"); out != want {
			t.Errorf("outdated:\n%s", out)
		}
	}
	t.Run("an unreachable repository is refused", func(t *testing.T) {
		away.fails(t, "refused the release check: koryph's repository "+releases+
			` cannot be reached \(git ls-remote failed with exit status 128: fatal: .*\)`, refusal, "koryph", "outdated")
		if _, err := away.try("koryph", "outdated"); !errors.As(err, new(*exec.ExitError)) ||
			err.(*exec.ExitError).ExitCode() != report.Refused {
			t.Errorf("outdated: %v, not exit status %d", err, report.Refused)
		}
	})
	away.git("init", "-q", releases)
	tags.git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "--allow-empty", "-m", "r")
	t.Run("a repository with no release says so", func(t *testing.T) {
		says(t, "running  1.2.3\nnewest   none, the repository has no release\nnewer    no\n")
	})
	ignored := []string{"v1.3.0-rc.1", "1.4.0", "v1.4", "v1.4.0.1", "release-1.4.0", "v1.2.3x", "v01.2.3"}
	for _, tag := range append(ignored, "v0.9.0") {
		tags.git("tag", tag)
	}
	// An annotated tag is listed twice, the second time peeled (v1.2.3^{}).
	tags.git("-c", "user.name=test", "-c", "user.email=test@example.com", "tag", "-a", "-m", "1.2.3", "v1.2.3")
	t.Run("pre-release and other tags are ignored, so the newest release is current", func(t *testing.T) {
		says(t, "running  1.2.3\nnewest   1.2.3\nnewer    no\n")
	})
	tags.git("tag", "v1.9.0")
	t.Run("a newer release is reported", func(t *testing.T) {
		says(t, "running  1.2.3\nnewest   1.9.0\nnewer    yes\n")
	})
	tags.git("tag", "v1.10.0")
	t.Run("versions compare by number, so 1.10.0 is newer than 1.9.0", func(t *testing.T) {
		says(t, "running  1.2.3\nnewest   1.10.0\nnewer    yes\n")
	})
	tags.git("tag", "v1000000000.0.0")
	t.Run("a number longer than nine digits compares by number too", func(t *testing.T) {
		says(t, "running  1.2.3\nnewest   1000000000.0.0\nnewer    yes\n")
	})
	t.Run("a build with no commit prints the newest release only", func(t *testing.T) {
		bin := filepath.Join(t.TempDir(), "koryph")
		if out, err := exec.Command("go", "build", "-ldflags", "-X main.version=1.2.3 -X 'main.repository="+releases+"'",
			"-o", bin, "../../cmd/koryph").CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		if out, err := exec.Command(bin, "outdated").CombinedOutput(); err != nil ||
			string(out) != "running  development build, no release to compare\nnewest   1000000000.0.0\n" {
			t.Errorf("outdated: %v\n%s", err, out)
		}
	})
}

func TestNoNetworkClient(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "../../cmd/koryph").Output()
	if err != nil || strings.Contains("\n"+string(out), "\nnet/http\n") {
		t.Errorf("go list -deps: %v\n%s", err, out)
	}
}
