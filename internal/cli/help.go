// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"fmt"
	"strings"
)

// commandList is what koryph alone and koryph help print on standard output, and a name that is no command on
// standard error: every command of the table with its summary (F13).
func commandList() string {
	table, width := commandTable(), 0
	for _, c := range table {
		width = max(width, len(c.name))
	}
	var b strings.Builder
	b.WriteString("usage: koryph COMMAND\n")
	for _, c := range table {
		fmt.Fprintf(&b, "  %-*s  %s\n", width, c.name, c.summary)
	}
	b.WriteString("koryph help COMMAND, or koryph COMMAND -h, prints a command's help.\n")
	return b.String()
}

// usageLines are the command's usage lines: koryph, the name, each flag in brackets, then one line's operands.
func (c command) usageLines() []string {
	head := "koryph " + c.name
	for _, f := range c.flags {
		head += " [" + f.spelling + "]"
	}
	if len(c.operands) == 0 {
		return []string{head}
	}
	lines := make([]string, len(c.operands))
	for i, operands := range c.operands {
		lines[i] = strings.TrimSpace(head + " " + operands)
	}
	return lines
}

// usage is what a usage error of the command prints on standard error, as today: each usage line after usage:.
func (c command) usage() string {
	var b strings.Builder
	for _, line := range c.usageLines() {
		b.WriteString("usage: " + line + "\n")
	}
	return b.String()
}

// flagLines are the help's lines for the flags, one each, their meanings aligned.
func (c command) flagLines() string {
	width := 0
	for _, f := range c.flags {
		width = max(width, len(f.spelling))
	}
	var b strings.Builder
	for _, f := range c.flags {
		fmt.Fprintf(&b, "  %-*s  %s\n", width, f.spelling, f.meaning)
	}
	return b.String()
}

// helpText is what koryph help NAME and koryph NAME -h print: the usage lines, the flags, the operands, the
// environment variables the command reads and its exit statuses (F13, F14).
func (c command) helpText() string {
	return c.usage() + c.flagLines() + wrapped(c.help)
}

// helpWidth is the width a help's sentences wrap at. Stats' help, which TestStats holds byte for byte, fits in it.
const helpWidth = 100

// wrapped is text with each of its lines broken between words so that none is wider than helpWidth, unless one
// word is.
func wrapped(text string) string {
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		width := 0
		for i, word := range strings.Fields(line) {
			switch {
			case i == 0:
			case width+1+len(word) > helpWidth:
				b.WriteString("\n")
				width = 0
			default:
				b.WriteString(" ")
				width++
			}
			b.WriteString(word)
			width += len(word)
		}
		b.WriteString("\n")
	}
	return b.String()
}
