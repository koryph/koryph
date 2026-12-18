// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// marker stands for every value koryph reads at its entry; no record may hold it.
const marker = "MARKER-5f3a"

// stepping is a clock that moves by step at each reading, so a duration it gives is known.
func stepping(step time.Duration) func() time.Time {
	t := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	return func() time.Time {
		t = t.Add(step)
		return t
	}
}

// records parses each line of b as one JSON record; a line that is not one fails the test.
func records(t *testing.T, b *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for line := range strings.Lines(b.String()) {
		var r map[string]any
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatalf("not a JSON record with no prefix: %q (%v)", line, err)
		}
		out = append(out, r)
	}
	return out
}

// TestProgress: one line `koryph <command>: <text>` with diagnostics off or in text; in JSON mode a
// record instead, which names a verify: step in place of its text.
func TestProgress(t *testing.T) {
	for _, tc := range []struct {
		name, debug string
		step        bool
		line        string
		record      map[string]any
	}{
		{name: "off", line: "koryph merge: rebasing plan/x onto main\n"},
		{name: "text", debug: "1", line: "koryph merge: rebasing plan/x onto main\n"},
		{name: "text, a step", debug: "1", step: true, line: "koryph merge: rebasing plan/x onto main\n"},
		{
			name: "json", debug: "json",
			record: map[string]any{"msg": "progress", "command": "merge", "text": "rebasing plan/x onto main"},
		},
		{
			name: "json, a step", debug: "json", step: true,
			record: map[string]any{"msg": "progress", "command": "merge", "plan": "plans/x.md", "step": 2.0},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			log := Logger(&stderr, tc.debug, nil)
			if tc.step {
				ProgressOf(&stderr, log, "merge", "rebasing plan/x onto main", VerifyStep("/repo", "plans/x.md", 2))
			} else {
				Progress(&stderr, log, "merge", "rebasing plan/x onto main")
			}
			if tc.record == nil {
				if stderr.String() != tc.line {
					t.Fatalf("got %q, want %q", stderr.String(), tc.line)
				}
				return
			}
			got := records(t, &stderr)
			if len(got) != 1 {
				t.Fatalf("want one record, got %v", got)
			}
			delete(got[0], "level")
			if !equalRecord(got[0], tc.record) {
				t.Fatalf("got %v, want %v", got[0], tc.record)
			}
		})
	}
}

func equalRecord(a, b map[string]any) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return bytes.Equal(ja, jb)
}

// TestRecords: what KORYPH_DEBUG turns on, and what a record says of a child (F21) and hides (F22).
func TestRecords(t *testing.T) {
	exit3 := exec.Command("sh", "-c", "exit 3").Run()
	long := strings.Repeat("m", 257)
	entry := []string{"", marker, "/home/u/.config/koryph", " a reason\n"}

	t.Run("off, KORYPH_DEBUG unset or empty", func(t *testing.T) {
		var stderr bytes.Buffer
		log := Logger(&stderr, "", entry)
		if log != nil {
			t.Fatal("an empty KORYPH_DEBUG gave a logger")
		}
		Child(log, func() time.Time { t.Fatal("the clock was read"); return time.Time{} },
			Program("/repo", "git", "status"))(nil)
		Launched(log, Program("/repo", "claude"))
		if stderr.Len() != 0 {
			t.Fatalf("wrote %q", stderr.String())
		}
	})

	for _, tc := range []struct {
		name  string
		debug string
		want  []string
	}{
		{"1", "1", []string{"level=INFO", "msg=child", "program=git", `args="[log --oneline [masked]]"`, "dir=/repo",
			"status=0", "duration=1.5s"}},
		{"any other value", "yes", []string{"msg=child", "program=git", "status=0", "duration=1.5s"}},
		{"JSON is exact", "JSON", []string{"msg=child", "program=git"}},
	} {
		t.Run("text "+tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			log := Logger(&stderr, tc.debug, entry)
			Child(log, stepping(1500*time.Millisecond),
				Program("/repo", "git", "log", "--oneline", "--author="+marker))(nil)
			line := stderr.String()
			if strings.Count(line, "\n") != 1 || strings.HasPrefix(line, "{") || strings.Contains(line, marker) {
				t.Fatalf("want one text record without the marker, got %q", line)
			}
			for _, w := range tc.want {
				if !strings.Contains(line, w) {
					t.Errorf("%q lacks %q", line, w)
				}
			}
			if strings.Contains(line, "time=") {
				t.Errorf("%q holds a time from no injected clock", line)
			}
		})
	}

	for _, tc := range []struct {
		name string
		run  func(log *slog.Logger)
		want map[string]any
	}{
		{
			name: "a child, its duration the clock's",
			run: func(log *slog.Logger) {
				Child(log, stepping(1500*time.Millisecond), Program("/repo", "git", "log", "--oneline"))(nil)
			},
			want: map[string]any{"msg": "child", "program": "git", "args": []any{"log", "--oneline"}, "dir": "/repo",
				"status": 0.0, "duration": 1.5e9},
		},
		{
			name: "an exit status",
			run: func(log *slog.Logger) {
				Child(log, stepping(time.Second), Program("/repo", "sh", "-c", "exit 3"))(exit3)
			},
			want: map[string]any{"msg": "child", "program": "sh", "args": []any{"-c", "exit 3"}, "dir": "/repo",
				"status": 3.0, "duration": 1e9},
		},
		{
			name: "a child that did not start",
			run: func(log *slog.Logger) {
				Child(log, stepping(time.Second), Program("/repo", "nope"))(exec.ErrNotFound)
			},
			want: map[string]any{"msg": "child", "program": "nope", "args": []any{}, "dir": "/repo", "status": -1.0,
				"error": "executable file not found in $PATH", "duration": 1e9},
		},
		{
			name: "from an exec.Cmd",
			run: func(log *slog.Logger) {
				c := exec.Command("git", "status")
				c.Dir = "/repo"
				Child(log, stepping(time.Second), Exec(c))(nil)
			},
			want: map[string]any{"msg": "child", "program": "git", "args": []any{"status"}, "dir": "/repo",
				"status": 0.0, "duration": 1e9},
		},
		{
			name: "a launch has neither status nor duration",
			run:  func(log *slog.Logger) { Launched(log, Program("/repo", "claude", "--model", "x")) },
			want: map[string]any{"msg": "launch", "program": "claude", "args": []any{"--model", "x"}, "dir": "/repo"},
		},
		{
			name: "an argument over 256 bytes is its length",
			run: func(log *slog.Logger) {
				Child(log, stepping(time.Second), Program("/repo", "git", "commit", "-m", long, "-m", long[:256]))(nil)
			},
			want: map[string]any{"msg": "child", "program": "git",
				"args": []any{"commit", "-m", "[257 bytes]", "-m", long[:256]}, "dir": "/repo", "status": 0.0,
				"duration": 1e9},
		},
		{
			name: "a verify: step by its plan's path and number",
			run: func(log *slog.Logger) {
				Child(log, stepping(time.Second), VerifyStep("/repo", "plans/0180-x.md", 2))(exit3)
			},
			want: map[string]any{"msg": "child", "plan": "plans/0180-x.md", "step": 2.0, "dir": "/repo",
				"status": 3.0, "duration": 1e9},
		},
		{
			name: "a job by its name",
			run:  func(log *slog.Logger) { Child(log, stepping(time.Second), Job("/repo", "check"))(nil) },
			want: map[string]any{"msg": "child", "job": "check", "dir": "/repo", "status": 0.0, "duration": 1e9},
		},
		{
			name: "a tool by its name",
			run:  func(log *slog.Logger) { Child(log, stepping(time.Second), Tool("/repo", "gofumpt"))(nil) },
			want: map[string]any{"msg": "child", "tool": "gofumpt", "dir": "/repo", "status": 0.0, "duration": 1e9},
		},
		{
			name: "entry values masked wherever they stand",
			run: func(log *slog.Logger) {
				Child(log, stepping(time.Second), Program("/home/u/.config/koryph/x", "git",
					"-c", "user.signingkey=/keys/"+marker+".pub", "x"+marker, "plain", long+marker, "Oversize: a reason"))(nil)
			},
			want: map[string]any{"msg": "child", "program": "git",
				"args": []any{"-c", "[masked]", "[masked]", "plain", "[masked]", "[masked]"}, "dir": "[masked]/x", "status": 0.0,
				"duration": 1e9},
		},
		{
			name: "entry values masked in a progress record",
			run:  func(log *slog.Logger) { Progress(nil, log, "approve", "signing with "+marker) },
			want: map[string]any{"msg": "progress", "command": "approve", "text": "signing with [masked]"},
		},
		{
			name: "entry values masked in any record",
			run:  func(log *slog.Logger) { log.Info("refused "+marker, "why", "CONFIRM='"+marker+"' does not match") },
			want: map[string]any{"msg": "refused [masked]", "why": "CONFIRM='[masked]' does not match"},
		},
	} {
		t.Run("json "+tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			tc.run(Logger(&stderr, "json", entry))
			if strings.Contains(stderr.String(), marker) {
				t.Fatalf("a record holds the marker: %s", stderr.String())
			}
			got := records(t, &stderr)
			if len(got) != 1 {
				t.Fatalf("want one record, got %v", got)
			}
			if got[0]["level"] != "INFO" {
				t.Errorf("level %v", got[0]["level"])
			}
			delete(got[0], "level")
			if !equalRecord(got[0], tc.want) {
				t.Fatalf("got  %v\nwant %v", got[0], tc.want)
			}
		})
	}
}
