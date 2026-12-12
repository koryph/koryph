// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package engine holds koryph's guards and workflow steps.
package engine

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Exit statuses: a refusal is a policy decision, a failure means the installation may be at fault.
const (
	refused = 3
	failed  = 4
)

// stop ends a command where it is found; run prints it and returns its status.
type stop struct {
	msg    string
	status int
}

// refuse stops on a policy decision, saying what to do next and who does it (owner or you).
func refuse(what, why, next, who string) {
	panic(stop{fmt.Sprintf("refused %s: %s. Next: %s (%s)", what, why, next, who), refused})
}

func fail(format string, a ...any) {
	panic(stop{fmt.Sprintf(format, a...) + ". Next: koryph doctor", failed})
}

// run runs command's body and returns its exit status; any other panic is a failure too.
func run(command string, body func()) (status int) {
	// The shell hook runs enter, whose status Command drops, so every stop there is a warning.
	prefix := "koryph " + command + ": "
	if command == "enter" {
		prefix += "warning: "
	}
	defer func() {
		switch r := recover().(type) {
		case nil:
		case stop:
			msg := r.msg
			// A warning names no refusal, so it loses the "refused <what>: ".
			if command == "enter" && r.status == refused {
				_, msg, _ = strings.Cut(msg, ": ")
			}
			fmt.Fprintf(os.Stderr, "%s%s\n", prefix, msg)
			status = r.status
		default:
			fmt.Fprintf(os.Stderr, "%sstopped unexpectedly (%v). Next: koryph doctor\n", prefix, r)
			status = failed
		}
	}()
	body()
	return 0
}

// git runs git in the working directory and returns its standard output and exit status.
func git(args ...string) (string, int) {
	out, err := exec.Command("git", args...).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return string(out), exit.ExitCode()
	}
	if err != nil {
		fail("cannot run git: %v", err)
	}
	return string(out), 0
}

// must runs git and fails unless it succeeds.
func must(args ...string) string {
	out, code := git(args...)
	if code != 0 {
		fail("git %s failed with exit status %d", args[0], code)
	}
	return out
}
