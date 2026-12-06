// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var jobName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// runJob runs the words, joined, as koryph merge runs a verify: line and keeps it in the record of
// job name: the line, the commit, the output as it comes, and the exit status only once the line's
// shell exits by itself.
func runJob(name string, words []string) int {
	if !jobName.MatchString(name) || name == "." || name == ".." {
		refuse("the job", "bad job name '"+name+"'", "name it with letters, digits, _ . - (not . or ..)", "you")
	}
	if len(words) == 0 {
		refuse("the job", "no command line was given", "koryph job "+name+" LINE..., or '' for an empty one", "you")
	}
	line := strings.Join(words, " ")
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
		refuse("the job", "job "+name+" is running", "wait for it to end, or choose another name", "you")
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
	r, w, err := os.Pipe()
	if err != nil {
		fail("cannot make a pipe for job %s: %v", name, err)
	}
	cmd := exec.Command("sh", "-c", line)
	// One pipe for both streams keeps their order.
	cmd.Env, cmd.Stdout, cmd.Stderr = verifyEnv(), w, w
	// In a group of its own, the line gets the terminal's signals only through koryph job.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	if err := cmd.Start(); err != nil {
		fail("cannot run job %s: %v", name, err)
	}
	w.Close()
	buf, shown := make([]byte, 64<<10), true
	// keep writes b to the record, and to the terminal until a write there fails.
	keep := func(b []byte) {
		_, _ = out.Write(b)
		if shown {
			_, err := os.Stdout.Write(b)
			shown = err == nil
		}
	}
	copied := make(chan struct{})
	go func() {
		defer close(copied)
		for {
			n, err := r.Read(buf)
			keep(buf[:n])
			if err != nil {
				return
			}
		}
	}()
	ended := make(chan *os.ProcessState)
	go func() {
		state, _ := cmd.Process.Wait()
		ended <- state
	}()
	// Only this loop sees the shell end and the signals arrive.
	var stop os.Signal
	var state *os.ProcessState
wait:
	for {
		select {
		case stop = <-signals:
			_ = syscall.Kill(-cmd.Process.Pid, stop.(syscall.Signal))
		case state = <-ended:
			break wait
		}
	}
	// A signal that came as the shell ended stops the job too.
	select {
	case stop = <-signals:
	default:
	}
	// All the shell wrote is in the pipe now, but a process it left may hold the pipe open: take
	// what is queued, without waiting for the pipe to close.
	_ = r.SetReadDeadline(time.Now())
	<-copied
	_ = r.SetReadDeadline(time.Time{})
	raw, _ := r.SyscallConn()
	_ = raw.Read(func(fd uintptr) bool {
		for n, _ := syscall.Read(int(fd), buf); n > 0; n, _ = syscall.Read(int(fd), buf) {
			keep(buf[:n])
		}
		return true
	})
	exit := state.Sys().(syscall.WaitStatus)
	if stop == nil && exit.Exited() {
		_ = os.WriteFile(filepath.Join(dir, "status"), []byte(strconv.Itoa(exit.ExitStatus())+"\n"), 0o644)
		return exit.ExitStatus()
	}
	if stop == nil {
		stop = exit.Signal()
	}
	return 128 + int(stop.(syscall.Signal))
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
