// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package doctor

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOrcaRange(t *testing.T) {
	for _, c := range []struct {
		text, version, line string
		low, high           bool
	}{
		{"minimum = \"1.2.0\"\nmaximum = \"1.4.0\"\n", "1.4.1", "1.4.1, minimum 1.2.0, maximum 1.4.0", false, true},
		{"minimum = \"1.2.0\"\nmaximum = \"1.4.0\"\n", "1.4.0", "1.4.0, minimum 1.2.0, maximum 1.4.0", false, false},
		{"minimum = \"1.2.0\"\nmaximum = \"1.4.0\"\n", "1.1.9", "1.1.9, minimum 1.2.0, maximum 1.4.0", true, false},
		{"minimum = \"1.2.0\"\n", "99.0.0", "99.0.0, minimum 1.2.0", false, false},
	} {
		if line, low, high := orcaRange(c.text, c.version); line != c.line || low != c.low || high != c.high {
			t.Errorf("orcaRange(%q, %s) = %q, %v, %v", c.text, c.version, line, low, high)
		}
	}
}

func TestSteady(t *testing.T) {
	dir := t.TempDir()
	db, wal, then := filepath.Join(dir, "x.db"), filepath.Join(dir, "x.db-wal"), time.Unix(2e9, 0)
	// reset writes the database, and its -wal when withWal, both last modified at then.
	reset := func(withWal bool) {
		_ = os.Remove(wal)
		for _, f := range []string{db, wal}[:map[bool]int{false: 1, true: 2}[withWal]] {
			if os.WriteFile(f, []byte(f), 0o644) != nil || os.Chtimes(f, then, then) != nil {
				t.Fatal(f)
			}
		}
	}
	copyTo := t.TempDir()
	for _, c := range []struct {
		name    string
		withWal bool
		step    func() error
		same    bool
	}{
		{"a step that copies, then lengthens the -wal", true, func() error {
			_ = copyFiles(copyTo, db, wal)
			f, _ := os.OpenFile(wal, os.O_APPEND|os.O_WRONLY, 0)
			_, _ = f.WriteString("more")
			_ = f.Close()
			_ = os.Chtimes(wal, then, then)
			return nil
		}, false},
		{"a step that sets the database's modification time", true, func() error {
			_ = os.Chtimes(db, time.Unix(1e9, 0), time.Unix(1e9, 0))
			return nil
		}, false},
		{"a step that creates a -wal where there was none", false, func() error {
			_ = os.WriteFile(wal, nil, 0o644)
			return nil
		}, false},
		{"the real step, with nothing changed", true, func() error { return copyFiles(copyTo, db, wal) }, true},
	} {
		reset(c.withWal)
		t.Run(c.name, func(t *testing.T) {
			same, err := steady(c.step, db, wal)
			if err != nil {
				t.Error(err)
			}
			if same != c.same {
				t.Errorf("steady = %v", same)
			}
		})
	}
}
