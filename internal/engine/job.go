// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
)

var jobName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// runJob runs line as koryph merge runs a verify: line and keeps it in the record of job name: the
// line, the commit, the output as it comes, and the exit status only once the line ends by itself.
func runJob(name, line string) int {
	if !jobName.MatchString(name) || name == "." || name == ".." {
		refuse("the job", "bad job name '"+name+"'", "name it with letters, digits, _ . - (not . or ..)", "you")
	}
	locks := commonDir("koryph/job-locks")
	_ = os.MkdirAll(locks, 0o755)
	held, err := os.OpenFile(filepath.Join(locks, name), os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fail("cannot open the lock of job %s: %v", name, err)
	}
	// Open until the job returns: closing it, as the garbage collector would, drops the lock.
	defer held.Close()
	// A POSIX lock, unlike flock, can be read without being taken, so listing never refuses a job.
	err = syscall.FcntlFlock(held.Fd(), syscall.F_SETLK, &syscall.Flock_t{Type: syscall.F_WRLCK})
	if errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EACCES) {
		refuse(
			"the job",
			"job "+name+" is running",
			"wait for it to end (koryph job lists it), or choose another name",
			"you",
		)
	} else if err != nil {
		fail("cannot lock job %s: %v", name, err)
	}
	dir := commonDir("koryph/jobs/" + name)
	commit, code := git("rev-parse", "--verify", "--quiet", "HEAD")
	if code != 0 {
		commit = "none\n"
	}
	_ = os.RemoveAll(dir)
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "line"), []byte(line+"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "commit"), []byte(commit), 0o644)
	out, err := os.Create(filepath.Join(dir, "output"))
	if err != nil {
		fail("cannot write the record of job %s: %v", name, err)
	}
	// One writer for both streams gives the line one pipe, which keeps their order; the record
	// comes first, so a terminal that is gone loses nothing of it.
	stream := io.MultiWriter(out, os.Stdout)
	cmd := exec.Command("sh", "-c", line)
	cmd.Env, cmd.Stdout, cmd.Stderr = verifyEnv(), stream, stream
	// In a group of its own, the line gets the terminal's signals only through koryph job.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	if err := cmd.Start(); err != nil {
		fail("cannot run job %s: %v", name, err)
	}
	var stopped atomic.Int32
	go func() {
		for s := range signals {
			stopped.Store(int32(s.(syscall.Signal)))
			_ = syscall.Kill(-cmd.Process.Pid, s.(syscall.Signal))
		}
	}()
	_ = cmd.Wait()
	if s := stopped.Load(); s != 0 {
		return 128 + int(s)
	}
	status := cmd.ProcessState.ExitCode()
	_ = os.WriteFile(filepath.Join(dir, "status"), []byte(strconv.Itoa(status)+"\n"), 0o644)
	return status
}

// listJobs prints each record: its name, its commit, and running, its exit status or not finished.
func listJobs() {
	records, locks := commonDir("koryph/jobs"), commonDir("koryph/job-locks")
	entries, _ := os.ReadDir(records)
	for _, e := range entries {
		commit, _ := os.ReadFile(filepath.Join(records, e.Name(), "commit"))
		state := "not finished"
		if status, err := os.ReadFile(filepath.Join(records, e.Name(), "status")); err == nil {
			state = "exit " + strings.TrimSpace(string(status))
		}
		if f, err := os.Open(filepath.Join(locks, e.Name())); err == nil {
			lk := syscall.Flock_t{Type: syscall.F_WRLCK}
			if syscall.FcntlFlock(f.Fd(), syscall.F_GETLK, &lk) == nil && lk.Type != syscall.F_UNLCK {
				state = "running"
			}
			f.Close()
		}
		fmt.Println(e.Name(), strings.TrimSpace(string(commit)), state)
	}
}
