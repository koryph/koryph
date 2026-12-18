// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

// Diagnostics are records on standard error, one for each child command koryph runs, turned on
// by KORYPH_DEBUG. A nil *slog.Logger means they are off: every function here then writes
// nothing and reads no clock.

// Logger returns the logger KORYPH_DEBUG's value asks for, writing to w: nil when the value is
// empty, JSON lines with no prefix for "json", text for "1" and any other value. Its records
// hold no time of their own, since every time a record states comes from the entry's clock, and
// entry's values, those koryph read at its entry, are masked wherever they stand (see mask).
func Logger(w io.Writer, debug string, entry []string) *slog.Logger {
	if debug == "" {
		return nil
	}
	m := newMask(entry)
	options := &slog.HandlerOptions{ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
		if len(groups) == 0 && a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return m.attr(a)
	}}
	if debug == "json" {
		return slog.New(slog.NewJSONHandler(w, options))
	}
	return slog.New(slog.NewTextHandler(w, options))
}

// Diagnostics is where a command's children's records go: Log, nil when they are off, and Now, the entry's clock.
type Diagnostics struct {
	Log *slog.Logger
	Now func() time.Time
}

// Child is Child with d's logger and clock.
func (d Diagnostics) Child(c Command) func(error) { return Child(d.Log, d.Now, c) }

// Run runs cmd and writes its record.
func (d Diagnostics) Run(cmd *exec.Cmd) error {
	done := d.Child(Exec(cmd))
	err := cmd.Run()
	done(err)
	return err
}

// Output runs cmd, writes its record and returns its standard output.
func (d Diagnostics) Output(cmd *exec.Cmd) ([]byte, error) {
	done := d.Child(Exec(cmd))
	out, err := cmd.Output()
	done(err)
	return out, err
}

// jsonMode reports whether log writes JSON, where a progress line becomes a record.
func jsonMode(log *slog.Logger) bool {
	if log == nil {
		return false
	}
	_, ok := log.Handler().(*slog.JSONHandler)
	return ok
}

// A Command is what a child's record says the child is: its directory, and either its program
// and arguments or, for a line from a file the user writes, the name the line goes by.
type Command struct {
	dir     string
	program string
	args    []string
	named   []slog.Attr // in place of program and arguments, which are then never recorded
}

// Program is a child koryph composes itself: its arguments are recorded, each over 256 bytes as
// its length.
func Program(dir, program string, args ...string) Command {
	return Command{dir: dir, program: program, args: append([]string{}, args...)}
}

// Exec is the child c will run, as Program; an empty c.Dir is koryph's working directory.
func Exec(c *exec.Cmd) Command {
	dir := c.Dir
	if dir == "" {
		dir, _ = os.Getwd()
	}
	if len(c.Args) == 0 {
		return Program(dir, c.Path)
	}
	return Program(dir, c.Args[0], c.Args[1:]...)
}

// VerifyStep is a plan's verify: step, named by the plan's path and the step's number, from 1.
func VerifyStep(dir, plan string, n int) Command {
	return Command{dir: dir, named: []slog.Attr{slog.String("plan", plan), slog.Int("step", n)}}
}

// Job is a job's line, named by the job's name.
func Job(dir, name string) Command {
	return Command{dir: dir, named: []slog.Attr{slog.String("job", name)}}
}

// Tool is a [[tool]] command, named by its tool's name.
func Tool(dir, name string) Command {
	return Command{dir: dir, named: []slog.Attr{slog.String("tool", name)}}
}

// attrs are what every record of c says of it.
func (c Command) attrs() []slog.Attr {
	if c.named != nil {
		return append(slices.Clone(c.named), slog.String("dir", c.dir))
	}
	return []slog.Attr{slog.String("program", c.program), slog.Any("args", c.args), slog.String("dir", c.dir)}
}

// Child is called just before a child starts; the function it returns is called with the
// child's Wait (or Run) error just after it, and writes the child's record: c, its exit status
// and its duration from now. A child that never ran has status -1 and, unless c is named, its error, which may hold the
// user's line.
func Child(log *slog.Logger, now func() time.Time, c Command) func(error) {
	if log == nil {
		return func(error) {}
	}
	start := now()
	return func(err error) {
		attrs := append(c.attrs(), slog.Int("status", exitStatus(err)))
		var exit *exec.ExitError
		if err != nil && c.named == nil && !errors.As(err, &exit) {
			attrs = append(attrs, slog.String("error", err.Error()))
		}
		attrs = append(attrs, slog.Duration("duration", now().Sub(start)))
		log.LogAttrs(context.Background(), slog.LevelInfo, "child", attrs...)
	}
}

// Launched writes the record of the harness `koryph role` becomes, just before koryph execs it:
// c, and neither exit status nor duration, since koryph is no longer there to see them.
func Launched(log *slog.Logger, c Command) {
	if log != nil {
		log.LogAttrs(context.Background(), slog.LevelInfo, "launch", c.attrs()...)
	}
}

// refused writes, in JSON mode, the record of command's refusal r.
func refused(log *slog.Logger, command string, r Refusal) {
	if !jsonMode(log) {
		return
	}
	why := []slog.Attr{slog.String("why", r.Why)}
	if r.Quoted != nil {
		why = r.Quoted.named
	}
	attrs := slices.Concat(
		[]slog.Attr{slog.String("command", command), slog.Int("status", Refused), slog.String("what", r.What)},
		why,
		[]slog.Attr{slog.String("next", r.Next), slog.String("who", r.Who)},
	)
	log.LogAttrs(context.Background(), slog.LevelInfo, "refusal", attrs...)
}

// exitStatus is err's exit status: 0 for none, the child's own, or -1 for a child that did not
// run to an exit.
func exitStatus(err error) int {
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exit):
		return exit.ExitCode()
	default:
		return -1
	}
}

// masked stands in a record for what F22 keeps out of it.
const masked = "[masked]"

// mask keeps the values koryph read at its entry out of records: they are masked wherever they
// stand in a string, and an argument that holds one, one koryph composed from it, is masked
// whole. An argument over 256 bytes is recorded as its length.
type mask struct {
	values   []string
	replacer *strings.Replacer
}

func newMask(entry []string) mask {
	var values []string
	for _, v := range entry {
		// A command takes a value in without the space around it and its control characters.
		for _, form := range []string{v, strings.TrimSpace(Printable(v, ""))} {
			if form != "" {
				values = append(values, form)
			}
		}
	}
	// Longest first, so a value that holds another is masked whole.
	slices.SortFunc(values, func(a, b string) int { return cmp.Compare(len(b), len(a)) })
	pairs := make([]string, 0, 2*len(values))
	for _, v := range values {
		pairs = append(pairs, v, masked)
	}
	return mask{values, strings.NewReplacer(pairs...)}
}

// attr masks a's value: a string where an entry value stands, an argument list by argument.
func (m mask) attr(a slog.Attr) slog.Attr {
	switch a.Value.Kind() {
	case slog.KindString:
		a.Value = slog.StringValue(m.replacer.Replace(a.Value.String()))
	case slog.KindAny:
		if args, ok := a.Value.Any().([]string); ok {
			a.Value = slog.AnyValue(m.args(args))
		}
	}
	return a
}

func (m mask) args(args []string) []string {
	out := make([]string, len(args))
	for i, arg := range args {
		switch {
		case slices.ContainsFunc(m.values, func(v string) bool { return strings.Contains(arg, v) }):
			out[i] = masked
		case len(arg) > 256:
			out[i] = fmt.Sprintf("[%d bytes]", len(arg))
		default:
			out[i] = arg
		}
	}
	return out
}
