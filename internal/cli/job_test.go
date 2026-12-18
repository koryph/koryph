// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// record reads the files of job name's record, a missing one as "-".
func (r *repo) record(t *testing.T, name string) string {
	dir := filepath.Join(strings.TrimSpace(r.ok(t, "rev-parse", "--path-format=absolute", "--git-common-dir")),
		"koryph", "jobs", name)
	var files []string
	for _, f := range []string{"line", "commit", "output", "status"} {
		b, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			b = []byte("-")
		}
		files = append(files, f+": "+string(b))
	}
	return strings.Join(files, "\n")
}

// exits runs koryph with args and fails t unless it exits with status.
func (r *repo) exits(t *testing.T, status int, args ...string) {
	out, err := r.try(args...)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == status || err == nil && status == 0 {
		return
	}
	t.Errorf("exited with %v, not %d:\n%s", err, status, out)
}

func TestJob(t *testing.T) {
	r := newRepo(t)
	head := r.id(t, "HEAD")
	probe := t.TempDir()
	// No directory of PATH holds an orca.
	path := strings.Join(slices.DeleteFunc(filepath.SplitList(os.Getenv("PATH")), func(d string) bool {
		_, err := os.Stat(filepath.Join(d, "orca"))
		return err == nil
	}), string(os.PathListSeparator))

	t.Run("with no orca on PATH, a line that prints and exits 7 makes koryph job exit 7", func(t *testing.T) {
		r.exits(t, 7, "PATH="+path, "koryph", "job", "a", "echo", "out;", "exit", "7")
	})
	t.Run("the record holds the line, the commit, that output and 7", func(t *testing.T) {
		if got, want := r.record(
			t,
			"a",
		), "line: echo out; exit 7\n\ncommit: "+head+"\n\noutput: out\n\nstatus: 7\n"; got != want {
			t.Errorf("record:\n%s\nwant:\n%s", got, want)
		}
	})
	t.Run("a second job of that name exits 0 and replaces the record", func(t *testing.T) {
		r.exits(t, 0, "koryph", "job", "a", "echo zero")
		if got, want := r.record(t, "a"), "line: echo zero\n\ncommit: "+head+"\n\noutput: zero\n\nstatus: 0\n"; got != want {
			t.Errorf("record:\n%s\nwant:\n%s", got, want)
		}
	})
	t.Run("a shell killed by a signal leaves no status and exits 128 plus its number", func(t *testing.T) {
		r.exits(t, 137, "koryph", "job", "killed", "kill -KILL $$")
		if got := r.record(t, "killed"); !strings.HasSuffix(got, "status: -") {
			t.Errorf("record:\n%s", got)
		}
	})

	// limited runs job name's line under /bin/sh's limit of blocks on the size of a file, past which a write fails.
	limited := func(blocks, name, line string) (string, int) {
		out, err := r.try("/bin/sh", "-c", `ulimit -f "$1"; exec koryph job "$2" "$3"`, "sh", blocks, name, line)
		return out, exitStatus(err)
	}
	t.Run("a job whose output cannot all be written shows it all, fails and has no status", func(t *testing.T) {
		out, code := limited("1", "full", "printf %04096d 0")
		if code != 4 || !strings.Contains(out, strings.Repeat("0", 4096)) ||
			!strings.Contains(out, "cannot write the record of job full: ") {
			t.Errorf("status %d:\n%s", code, out)
		}
		if got := r.record(t, "full"); !strings.HasSuffix(got, "status: -") {
			t.Errorf("record:\n%s", got)
		}
	})
	t.Run("a job whose record cannot be started fails, and the old record's status is gone", func(t *testing.T) {
		if out, code := limited("0", "a", "true"); code != 4 ||
			!strings.Contains(out, "cannot write the record of job a: ") {
			t.Errorf("status %d:\n%s", code, out)
		}
		if got := r.record(t, "a"); !strings.HasSuffix(got, "\noutput: -\nstatus: -") {
			t.Errorf("record:\n%s", got)
		}
	})

	// Each child waits on a FIFO that nothing writes.
	fifo, left := filepath.Join(probe, "fifo"), filepath.Join(probe, "left")
	for _, f := range []string{fifo, left} {
		if err := syscall.Mkfifo(f, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("a child left holding the output does not keep the job from ending", func(t *testing.T) {
		r.exits(t, 7, "FIFO="+left, "koryph", "job", "left", `cat "$FIFO" & echo "$!"; exit 7`)
		got := r.record(t, "left")
		if !strings.HasSuffix(got, "status: 7\n") {
			t.Errorf("record:\n%s", got)
		}
		child, _ := strconv.Atoi(strings.TrimPrefix(strings.Split(got, "\n")[4], "output: "))
		if child <= 1 || syscall.Kill(child, syscall.SIGKILL) != nil {
			t.Errorf("no child %d to end", child)
		}
	})

	// The shell's trap reaps its child before the shell ends, so the group is empty once koryph job
	// has reaped the shell; forwarding the signal to the shell alone would leave the child waiting.
	line := `trap 'wait; exit 143' TERM; cat "$FIFO" & echo "partial $$"; wait`
	cmd := exec.Command("koryph", "job", "build", line)
	cmd.Dir, cmd.Env = r.dir, append(os.Environ(), "FIFO="+fifo)
	stdout, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// koryph job writes the record before the terminal, so a line seen here is in the record.
	first, _ := bufio.NewReader(stdout).ReadString('\n')
	pgid, _ := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(first), "partial "))
	waiting := r.record(t, "build")
	t.Run("while the line waits, its output so far is in the record", func(t *testing.T) {
		if want := "line: " + line + "\n\ncommit: " + head + "\n\noutput: " + first +
			"\nstatus: -"; waiting != want {
			t.Errorf("record:\n%s\nwant:\n%s", waiting, want)
		}
	})
	t.Run("koryph job lists it running", func(t *testing.T) {
		shows(t, r.ok(t, "koryph", "job"), `^build `+head+` running$`)
	})
	t.Run("a second job of that name is refused and changes nothing", func(t *testing.T) {
		r.fails(t, "job build is running", refusal, "koryph", "job", "build", "true")
		if got := r.record(t, "build"); got != waiting {
			t.Errorf("record:\n%s", got)
		}
	})
	t.Run("a job named build.lock runs beside it", func(t *testing.T) {
		r.exits(t, 0, "koryph", "job", "build.lock", "true")
	})
	t.Run("its process group is live while it waits", func(t *testing.T) {
		if pgid <= 1 || syscall.Kill(-pgid, 0) != nil {
			t.Errorf("no process group %d", pgid)
		}
	})
	_ = cmd.Process.Signal(syscall.SIGTERM)
	err := cmd.Wait()
	t.Run("a termination makes koryph job exit 143", func(t *testing.T) {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 143 {
			t.Errorf("exited %v", err)
		}
	})
	t.Run("and ends the line's process too", func(t *testing.T) {
		if pgid <= 1 || syscall.Kill(-pgid, 0) != syscall.ESRCH {
			t.Errorf("process group %d is left", pgid)
		}
	})
	t.Run("it leaves no status, and lists the job not finished", func(t *testing.T) {
		if got := r.record(t, "build"); !strings.HasSuffix(got, "status: -") {
			t.Errorf("record:\n%s", got)
		}
		shows(t, r.ok(t, "koryph", "job"), `^build `+head+` not finished$`, `^build\.lock `+head+` exit 0$`)
	})
	t.Run("a job of that name then runs", func(t *testing.T) {
		r.exits(t, 0, "koryph", "job", "build", "true")
	})

	wt := filepath.Join(t.TempDir(), "wt")
	r.git("worktree", "add", "-q", "--detach", wt)
	w := &repo{t, wt}
	t.Run("the record is the same seen from a linked worktree", func(t *testing.T) {
		if mine, theirs := r.ok(t, "koryph", "job"), w.ok(t, "koryph", "job"); mine != theirs || mine == "" {
			t.Errorf("clone:\n%s\nworktree:\n%s", mine, theirs)
		}
	})
	t.Run("and git status there and in the clone is clean", func(t *testing.T) {
		for _, c := range []*repo{r, w} {
			if out := c.ok(t, "status", "--porcelain", "--untracked-files=all", "--ignored"); out != "" {
				t.Errorf("%s:\n%s", c.dir, out)
			}
		}
	})

	for _, name := range []string{".", "..", "a/b", "a b"} {
		t.Run("the name '"+name+"' is refused", func(t *testing.T) {
			r.fails(t, "bad job name", refusal, "koryph", "job", name, "true")
		})
	}
}
