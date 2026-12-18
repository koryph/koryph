// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package report returns a command's refusals and failures, maps them to its exit status, asks for confirmation and
// keeps printed text free of control characters.
package report

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

// IO is a command's standard output and standard error, the CONFIRM it was run with, and where its children's
// records go.
type IO struct {
	Out, Err io.Writer
	Confirm  string
	Diagnostics
}

// Exit statuses: a refusal is a policy decision, a failure means the installation may be at fault.
const (
	Refused = 3
	Failed  = 4
)

// Refusal is a policy decision: what was refused, why, what to do next and who does it (owner or you). Quoted, when
// set, names the line of a user's file that Why quotes: a record holds that name in place of Why.
type Refusal struct {
	What, Why, Next, Who string
	Quoted               *Command
}

func (r Refusal) Error() string {
	return fmt.Sprintf("refused %s: %s. Next: %s (%s)", r.What, r.Why, r.Next, r.Who)
}

// Failure means the installation may be at fault: why, and what to do next, which Fail makes koryph doctor; Who,
// when set, is who does it.
type Failure struct{ Why, Next, Who string }

func (f Failure) Error() string {
	line := f.Why + ". Next: " + f.Next
	if f.Who != "" {
		line += " (" + f.Who + ")"
	}
	return line
}

// Refuse is a refusal of what: why, what to do next and who does it (owner or you).
func Refuse(what, why, next, who string) error {
	return Refusal{What: what, Why: why, Next: next, Who: who}
}

// Fail is a failure whose why is format's text; its next step is koryph doctor.
func Fail(format string, a ...any) error {
	return Failure{Why: fmt.Sprintf(format, a...), Next: "koryph doctor"}
}

// Undone is first, the error a step stopped with, after which its undoing failed with undo: first's type and
// status, its why saying that what may not be as before, and why. It is first when undo is nil, and undo when first
// is nil.
func Undone(first, undo error, what string) error {
	if undo == nil {
		return first
	}
	if first == nil {
		return undo
	}
	clause := "; the undoing failed too, so " + what + " may not be as before: " + Why(undo)
	var refusal Refusal
	var failure Failure
	switch {
	case errors.As(first, &refusal):
		refusal.Why += clause
		return refusal
	case errors.As(first, &failure):
		failure.Why += clause
		return failure
	}
	return Fail("%s%s", first.Error(), clause)
}

// Why is a failure's why, without its next step, for a line that holds it; any other error is its text.
func Why(err error) string {
	var failure Failure
	if errors.As(err, &failure) {
		return failure.Why
	}
	return err.Error()
}

// stop is err's line and exit status; an error that is neither a refusal nor a failure is a failure of its text.
func stop(err error) (string, int) {
	var refusal Refusal
	if errors.As(err, &refusal) {
		return refusal.Error(), Refused
	}
	var failure Failure
	if errors.As(err, &failure) {
		return failure.Error(), Failed
	}
	return Fail("%v", err).Error(), Failed
}

// Exit writes err's line to o.Err and returns its exit status: 0 for no error, 3 for a refusal, 4 for a failure. In
// JSON mode a refusal's line is followed by its record.
func Exit(o IO, command string, err error) int {
	if err == nil {
		return 0
	}
	line, status := stop(err)
	say(o, command, line, status)
	var refusal Refusal
	if errors.As(err, &refusal) {
		refused(o.Log, command, refusal)
	}
	return status
}

// say writes command's line to o.Err and returns status. The shell hook runs enter, whose status Command drops, so
// every line there is a warning, and a warning names no refusal, so it loses the "refused <what>: ".
func say(o IO, command, line string, status int) int {
	prefix := "koryph " + command + ": "
	if command == "enter" {
		prefix += "warning: "
		if status == Refused {
			_, line, _ = strings.Cut(line, ": ")
		}
	}
	fmt.Fprintf(o.Err, "%s%s\n", prefix, line)
	return status
}

// Run runs command's body and returns its exit status through Exit. A crash in the body is a failure too, written
// as "stopped unexpectedly".
func Run(o IO, command string, body func() error) (status int) {
	defer func() {
		if r := recover(); r != nil {
			status = say(o, command, fmt.Sprintf("stopped unexpectedly (%v). Next: koryph doctor", r), Failed)
		}
	}()
	return Exit(o, command, body())
}

// Confirm refuses what unless o.Confirm is a prefix of id at least 12 characters long or, without
// it, the owner answers y or yes to question, asked on o.Err, on the terminal.
func Confirm(o IO, what, id, question string) error {
	token := id[:12]
	if c := o.Confirm; c != "" {
		if len(c) < 12 || !strings.HasPrefix(id, c) {
			return Refuse(what, "CONFIRM='"+c+"' does not match "+token+", so nothing was done",
				"check the listing above, then re-run with CONFIRM="+token, "owner")
		}
		return nil
	}
	tty, err := os.Open("/dev/tty")
	if err != nil {
		return Refuse(what, "there is no terminal to confirm on", "re-run with CONFIRM="+token, "owner")
	}
	defer tty.Close()
	fmt.Fprintf(o.Err, "%s [y/N] ", question)
	return Answered(what, tty)
}

// Answered refuses what unless the first line of in is y or yes, in either case, with space around it ignored.
func Answered(what string, in io.Reader) error {
	answer, _ := bufio.NewReader(in).ReadString('\n')
	if a := strings.TrimSpace(answer); !strings.EqualFold(a, "y") && !strings.EqualFold(a, "yes") {
		return Refuse(what, "it was not confirmed, so nothing was done", "run it again and answer y", "owner")
	}
	return nil
}

// Printable drops control characters but keep's: one could redraw or forge a row of the card.
func Printable(s, keep string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && !strings.ContainsRune(keep, r) {
			return -1
		}
		return r
	}, s)
}
