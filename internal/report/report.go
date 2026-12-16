// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package report stops a command with a refusal or a failure, maps the stop to its exit status, asks for
// confirmation and keeps printed text free of control characters.
package report

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

// IO is a command's standard output and standard error, and the CONFIRM it was run with.
type IO struct {
	Out, Err io.Writer
	Confirm  string
}

// Exit statuses: a refusal is a policy decision, a failure means the installation may be at fault.
const (
	Refused = 3
	Failed  = 4
)

// Stop ends a command where it is found; Run prints it and returns its status.
type Stop struct {
	Msg    string
	Status int
}

// Refuse stops on a policy decision, saying what to do next and who does it (owner or you).
func Refuse(what, why, next, who string) {
	panic(Stop{fmt.Sprintf("refused %s: %s. Next: %s (%s)", what, why, next, who), Refused})
}

func Fail(format string, a ...any) {
	panic(Stop{fmt.Sprintf(format, a...) + ". Next: koryph doctor", Failed})
}

// Run runs command's body and returns its exit status, writing a stop's line to o.Err; any other
// panic is a failure too.
func Run(o IO, command string, body func()) (status int) {
	// The shell hook runs enter, whose status Command drops, so every stop there is a warning.
	prefix := "koryph " + command + ": "
	if command == "enter" {
		prefix += "warning: "
	}
	defer func() {
		switch r := recover().(type) {
		case nil:
		case Stop:
			msg := r.Msg
			// A warning names no refusal, so it loses the "refused <what>: ".
			if command == "enter" && r.Status == Refused {
				_, msg, _ = strings.Cut(msg, ": ")
			}
			fmt.Fprintf(o.Err, "%s%s\n", prefix, msg)
			status = r.Status
		default:
			fmt.Fprintf(o.Err, "%sstopped unexpectedly (%v). Next: koryph doctor\n", prefix, r)
			status = Failed
		}
	}()
	body()
	return 0
}

// Confirm refuses what unless o.Confirm is a prefix of id at least 12 characters long or, without
// it, the owner answers y or yes to question, asked on o.Err, on the terminal.
func Confirm(o IO, what, id, question string) {
	token := id[:12]
	if c := o.Confirm; c != "" {
		if len(c) < 12 || !strings.HasPrefix(id, c) {
			Refuse(what, "CONFIRM='"+c+"' does not match "+token+", so nothing was done",
				"check the listing above, then re-run with CONFIRM="+token, "owner")
		}
	} else if tty, err := os.Open("/dev/tty"); err == nil {
		defer tty.Close()
		fmt.Fprintf(o.Err, "%s [y/N] ", question)
		Answered(what, tty)
	} else {
		Refuse(what, "there is no terminal to confirm on", "re-run with CONFIRM="+token, "owner")
	}
}

// Answered refuses what unless the first line of in is y or yes, in either case, with space around it ignored.
func Answered(what string, in io.Reader) {
	answer, _ := bufio.NewReader(in).ReadString('\n')
	if a := strings.TrimSpace(answer); !strings.EqualFold(a, "y") && !strings.EqualFold(a, "yes") {
		Refuse(what, "it was not confirmed, so nothing was done", "run it again and answer y", "owner")
	}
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
