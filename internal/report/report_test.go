// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"strings"
	"testing"
)

// TestStops pins each stop's line on standard error and its exit status, under a command and under enter, where
// every stop is a warning. Each returned error gives the same line and status through Exit as through Run.
func TestStops(t *testing.T) {
	refusal := Refuse("the push", "it was not confirmed", "run it again", "owner")
	failure := Fail("cannot write %s", "the note")
	undo := Fail("git reset failed with exit status 128: fatal: bad object")
	for _, c := range []struct {
		name, command string
		err           error
		crash         any
		line          string
		status        int
	}{
		{
			name: "a refusal", command: "push", err: refusal, status: Refused,
			line: "koryph push: refused the push: it was not confirmed. Next: run it again (owner)\n",
		},
		{
			name: "a failure", command: "push", err: failure, status: Failed,
			line: "koryph push: cannot write the note. Next: koryph doctor\n",
		},
		{
			name: "a crash", command: "push", crash: "index out of range", status: Failed,
			line: "koryph push: stopped unexpectedly (index out of range). Next: koryph doctor\n",
		},
		{
			name: "a refusal under enter", command: "enter", err: refusal, status: Refused,
			line: "koryph enter: warning: it was not confirmed. Next: run it again (owner)\n",
		},
		{
			name: "a failure under enter", command: "enter", err: failure, status: Failed,
			line: "koryph enter: warning: cannot write the note. Next: koryph doctor\n",
		},
		{
			name: "a crash under enter", command: "enter", crash: "index out of range", status: Failed,
			line: "koryph enter: warning: stopped unexpectedly (index out of range). Next: koryph doctor\n",
		},
		{
			name: "a refusal whose undoing fails", command: "approve", err: Undone(refusal, undo, "main"),
			status: Refused,
			line: "koryph approve: refused the push: it was not confirmed; the undoing failed too, so main may " +
				"not be as before: git reset failed with exit status 128: fatal: bad object. Next: run it again (owner)\n",
		},
		{
			name: "a failure whose undoing fails", command: "approve", err: Undone(failure, undo, "main"),
			status: Failed,
			line: "koryph approve: cannot write the note; the undoing failed too, so main may not be as before: " +
				"git reset failed with exit status 128: fatal: bad object. Next: koryph doctor\n",
		},
		{
			name: "an undoing that does not fail", command: "approve", err: Undone(failure, nil, "main"),
			status: Failed, line: "koryph approve: cannot write the note. Next: koryph doctor\n",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			var errs strings.Builder
			status := Run(IO{Err: &errs}, c.command, func() error {
				if c.crash != nil {
					panic(c.crash)
				}
				return c.err
			})
			if errs.String() != c.line || status != c.status {
				t.Errorf("Run: %q, status %d; want %q, status %d", errs.String(), status, c.line, c.status)
			}
			if c.err == nil {
				return
			}
			errs.Reset()
			if status := Exit(IO{Err: &errs}, c.command, c.err); errs.String() != c.line || status != c.status {
				t.Errorf("Exit: %q, status %d; want %q, status %d", errs.String(), status, c.line, c.status)
			}
		})
	}
	t.Run("no error", func(t *testing.T) {
		var errs strings.Builder
		if status := Exit(IO{Err: &errs}, "push", nil); errs.Len() != 0 || status != 0 {
			t.Errorf("Exit: %q, status %d; want nothing, status 0", errs.String(), status)
		}
	})
}
