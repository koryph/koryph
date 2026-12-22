// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package job

import (
	"archive/tar"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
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
	status, err := Remote(
		git.Open(dir, "", report.Diagnostics{}),
		report.IO{Out: &out, Err: &out},
		user,
		flock,
		"probe",
		"local",
		"any",
		"",
	)
	// A refusal or failure panicked out of the test before; it ends it as surely now.
	if err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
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

func TestUnpackStaysUnderItsDirectory(t *testing.T) {
	entry := func(h tar.Header, body string) string {
		var b bytes.Buffer
		w := tar.NewWriter(&b)
		h.Mode, h.Size = 0o644, int64(len(body))
		_ = w.WriteHeader(&h)
		_, _ = w.Write([]byte(body))
		_ = w.Flush()
		return b.String()
	}
	trailer := strings.Repeat("\x00", 1024) + filesEnd
	file := entry(tar.Header{Name: "./file", Typeflag: tar.TypeReg}, "text")
	link := entry(tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: ".."}, "")
	// forge puts field at byte at of an entry's header, for what tar.Writer refuses to write.
	forge := func(entry string, at int, field string) string {
		b := []byte(entry)
		copy(b[at:], field)
		copy(b[148:156], "        ")
		sum := 0
		for _, c := range b[:512] {
			sum += int(c)
		}
		copy(b[148:], fmt.Sprintf("%06o\x00", sum))
		return string(b)
	}
	// As macOS's tar sends a file with a hole: a record of the hole and the size before the file's own entry.
	hole := entry(tar.Header{Name: "hole", Typeflag: tar.TypeReg}, "22 GNU.sparse.major=0\n22 GNU.sparse.minor=1\n"+
		"28 GNU.sparse.name=./sparse\n27 GNU.sparse.size=1048576\n26 GNU.sparse.numblocks=1\n22 GNU.sparse.map=0,0\n")
	sparse := forge(hole, 156, string(tar.TypeXHeader)) + entry(tar.Header{Name: "sparse", Typeflag: tar.TypeReg}, "")
	// The size field holds -1<<30.
	negative := forge(entry(tar.Header{Name: "dir/", Typeflag: tar.TypeDir}, ""), 124,
		strings.Repeat("\xff", 8)+"\xc0\x00\x00\x00")
	for _, c := range []struct{ name, archive, refused string }{
		{"a file and a link: the link is left out", link + file + trailer, ""},
		{"a name that leaves it", entry(tar.Header{Name: "../out", Typeflag: tar.TypeReg}, "text") + trailer, "escapes"},
		{"an archive cut between entries", file, "not whole"},
		{"nothing at all", "", "not whole"},
		{"more after its end", file + strings.Repeat("\x00", 512) + trailer, "not whole"},
		{"a byte over the limit", file + trailer, "over"},
		{"a file whose hole takes it over the limit, after a negative size", negative + sparse + trailer, "over"},
	} {
		t.Run(c.name, func(t *testing.T) {
			tmp := t.TempDir()
			top := filepath.Join(tmp, "top")
			_ = os.Mkdir(top, 0o700)
			// Each archive but the one a byte over it is as long as the limit.
			limit := int64(len(c.archive))
			if c.archive == file+trailer {
				limit--
			}
			err := unpack(top, strings.NewReader(c.archive), limit)
			if (err == nil) != (c.refused == "") || err != nil && !strings.Contains(err.Error(), c.refused) {
				t.Errorf("%v, not %q", err, c.refused)
			}
			if _, err := os.Lstat(filepath.Join(top, "link")); err == nil {
				t.Error("the link was made")
			}
			if _, err := os.Stat(filepath.Join(tmp, "out")); err == nil {
				t.Error("a file was written outside")
			}
		})
	}
}
