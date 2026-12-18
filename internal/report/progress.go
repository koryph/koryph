// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"context"
	"fmt"
	"io"
	"log/slog"
)

// Progress says on w, standard error, that command's long step text starts: one line
// `koryph <command>: <text>`, with no redraw and no colour. With log in JSON mode the line is a
// record instead, through the masking.
func Progress(w io.Writer, log *slog.Logger, command, text string) {
	if jsonMode(log) {
		log.LogAttrs(context.Background(), slog.LevelInfo, "progress",
			slog.String("command", command), slog.String("text", text))
		return
	}
	fmt.Fprintf(w, "koryph %s: %s\n", command, text)
}

// ProgressOf is Progress for a step that runs step, a line from a file the user writes: the line
// shows text, the command as today, but a JSON record names step in its place and holds no text.
func ProgressOf(w io.Writer, log *slog.Logger, command, text string, step Command) {
	if jsonMode(log) {
		attrs := append([]slog.Attr{slog.String("command", command)}, step.named...)
		log.LogAttrs(context.Background(), slog.LevelInfo, "progress", attrs...)
		return
	}
	fmt.Fprintf(w, "koryph %s: %s\n", command, text)
}
