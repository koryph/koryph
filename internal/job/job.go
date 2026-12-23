// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package job runs recorded jobs, koryph remote on the compute hosts and the actions that use credentials, and gives
// a verify: line its environment.
package job

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
)

// named reports whether s can name a job, a target or a host.
func named(s string) bool { return settings.Named(s) }

// Run runs job name's command line, words joined, recording it, and returns its exit status.
func Run(repo *git.Repo, o report.IO, name string, words []string) (int, error) {
	if !named(name) {
		return 0, report.Refuse(
			"the job",
			"bad job name '"+name+"'",
			"name it with letters, digits, _ . - (not . or ..)",
			"you",
		)
	}
	if len(words) == 0 {
		return 0, report.Refuse(
			"the job",
			"no command line was given",
			"koryph job "+name+" LINE..., or '' for an empty one",
			"you",
		)
	}
	line := strings.Join(words, " ")
	locks, err := repo.CommonDir("koryph/job-locks")
	if err != nil {
		return 0, err
	}
	_ = os.MkdirAll(locks, 0o755)
	held, err := os.OpenFile(filepath.Join(locks, name), os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, report.Fail("cannot open the lock of job %s: %v", name, err)
	}
	// Open until the job returns: closing it, as the garbage collector would, drops the lock.
	defer held.Close()
	// A POSIX lock, unlike flock, can be read without being taken, so listing never refuses a job.
	err = syscall.FcntlFlock(held.Fd(), syscall.F_SETLK, &syscall.Flock_t{Type: syscall.F_WRLCK})
	if errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EACCES) {
		return 0, report.Refuse("the job", "job "+name+" is running", "wait for it to end, or choose another name", "you")
	} else if err != nil {
		return 0, report.Fail("cannot lock job %s: %v", name, err)
	}
	dir, err := repo.CommonDir("koryph/jobs/" + name)
	if err != nil {
		return 0, err
	}
	commit, code, err := repo.Run("rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil {
		return 0, err
	}
	if code != 0 {
		commit = "none\n"
	}
	unwritten := func(err error) error { return report.Fail("cannot write the record of job %s: %v", name, err) }
	if err := os.RemoveAll(dir); err != nil {
		return 0, unwritten(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, unwritten(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "line"), []byte(line+"\n"), 0o644); err != nil {
		return 0, unwritten(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "commit"), []byte(commit), 0o644); err != nil {
		return 0, unwritten(err)
	}
	out, err := os.Create(filepath.Join(dir, "output"))
	if err != nil {
		return 0, unwritten(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		return 0, report.Fail("cannot make a pipe for job %s: %v", name, err)
	}
	cmd := exec.Command("sh", "-c", line)
	// One pipe for both streams keeps their order. Diagnostics are off in the line: a koryph it runs would write its
	// records into the job's output.
	cmd.Env, cmd.Stdout, cmd.Stderr = append(VerifyEnv(), "KORYPH_DEBUG="), w, w
	// In a group of its own, the line gets the terminal's signals only through koryph job.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	signals := catch()
	buf, shown := make([]byte, 64<<10), true
	var lost error // the first failed write of the output, after which the file takes no more
	keep := func(b []byte) {
		if lost == nil {
			_, lost = out.Write(b)
		}
		if shown {
			_, err := o.Out.Write(b)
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
	code, stopped, err := run(o, report.Job(repo.Dir, name), cmd, signals)
	w.Close()
	if err != nil {
		return 0, report.Fail("cannot run job %s: %v", name, err)
	}
	// All the shell wrote is in the pipe now, but a process it left may hold the pipe open and
	// keep writing: take what is queued, at most a default pipe's 64 KiB, and stop.
	_ = r.SetReadDeadline(time.Now())
	<-copied
	_ = r.SetReadDeadline(time.Time{})
	raw, _ := r.SyscallConn()
	_ = raw.Read(func(fd uintptr) bool {
		for budget := len(buf); budget > 0; {
			n, _ := syscall.Read(int(fd), buf[:budget])
			if n <= 0 {
				break
			}
			keep(buf[:n])
			budget -= n
		}
		return true
	})
	// A signal that came before the status is written stops the job too.
	select {
	case stop := <-signals:
		return 128 + int(stop.(syscall.Signal)), nil
	default:
	}
	if stopped {
		return code, nil
	}
	// A status says the rest of the record was written, so with output lost there is none.
	if err := cmp.Or(lost, out.Close()); err != nil {
		return 0, unwritten(err)
	}
	status := filepath.Join(dir, "status")
	if err := os.WriteFile(status, []byte(strconv.Itoa(code)+"\n"), 0o644); err != nil {
		_ = os.Remove(status)
		return 0, unwritten(err)
	}
	return code, nil
}

// catch gives the signals that stop a job or an action, which koryph passes on to the child that runs.
func catch() chan os.Signal {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	// Handled rather than ignored, which a child would inherit: a terminal that is gone fails a write instead of
	// killing koryph.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	return signals
}

// run starts cmd, which leads a process group of its own, passes that group each of signals and waits for cmd. It
// returns cmd's exit status or, when a signal stopped it, 128 plus the signal's number. what is cmd's record.
func run(
	o report.IO,
	what report.Command,
	cmd *exec.Cmd,
	signals <-chan os.Signal,
) (code int, stopped bool, err error) {
	done := o.Child(what)
	if err := cmd.Start(); err != nil {
		done(err)
		return 0, false, err
	}
	ended := make(chan *os.ProcessState)
	go func() {
		state, _ := cmd.Process.Wait()
		ended <- state
	}()
	var stop os.Signal
	var state *os.ProcessState
	for state == nil {
		select {
		case stop = <-signals:
			_ = syscall.Kill(-cmd.Process.Pid, stop.(syscall.Signal))
		case state = <-ended:
		}
	}
	var waited error
	if !state.Success() {
		waited = &exec.ExitError{ProcessState: state}
	}
	done(waited)
	exit := state.Sys().(syscall.WaitStatus)
	switch {
	case stop != nil:
		return 128 + int(stop.(syscall.Signal)), true, nil
	case exit.Signaled():
		return 128 + int(exit.Signal()), true, nil
	}
	return exit.ExitStatus(), false, nil
}

// List prints each recorded job: its name, its commit and its state.
func List(r *git.Repo, o report.IO) error {
	records, err := r.CommonDir("koryph/jobs")
	if err != nil {
		return err
	}
	locks, err := r.CommonDir("koryph/job-locks")
	if err != nil {
		return err
	}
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
		fmt.Fprintln(o.Out, e.Name(), strings.TrimSpace(string(commit)), state)
	}
	return nil
}

// VerifyEnv is the environment of a verify: line, as the owner would type it: the merge's own
// settings and make's, CONFIRM above all, stay out.
func VerifyEnv() []string {
	return slices.DeleteFunc(os.Environ(), func(v string) bool {
		return slices.Contains(
			[]string{"CONFIRM", "OVERSIZE", "P", "FILE", "MAKEFLAGS", "MFLAGS", "MAKEOVERRIDES", "MAKELEVEL"},
			strings.SplitN(v, "=", 2)[0],
		)
	})
}
