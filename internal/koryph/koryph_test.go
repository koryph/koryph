// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package koryph

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func release(version string) Release {
	return Release{Version: version, Commit: "abc123", OrcaMin: "none", Assets: fstest.MapFS{
		"embed.go":         {Data: []byte("package assets\n")},
		"workflow.mk":      {Data: []byte("all:\n")},
		"hooks/pre-commit": {Data: []byte("#!/usr/bin/env bash\n")},
	}}
}

func initProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := Init(release("0.1.0"), dir, false, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	return dir
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestInitInstallsAssetsLockAndSums(t *testing.T) {
	dir := initProject(t)
	if got := read(t, filepath.Join(dir, ".koryph", "workflow.mk")); got != "all:\n" {
		t.Errorf("workflow.mk = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, ".koryph", "embed.go")); err == nil {
		t.Error("embed.go was installed")
	}
	info, err := os.Stat(filepath.Join(dir, ".koryph", "hooks", "pre-commit"))
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("hook mode = %v, %v", info, err)
	}
	lock := read(t, filepath.Join(dir, ".koryph", "lock.toml"))
	for _, want := range []string{`version = "0.1.0"`, `commit = "abc123"`, `orca_min = "none"`} {
		if !strings.Contains(lock, want) {
			t.Errorf("lock.toml lacks %s:\n%s", want, lock)
		}
	}
	sums := read(t, filepath.Join(dir, ".koryph", "SHA256SUMS"))
	if strings.Count(sums, "\n") != 2 || !strings.Contains(sums, "  hooks/pre-commit\n") {
		t.Errorf("SHA256SUMS:\n%s", sums)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("init created files besides .koryph: %v", entries)
	}
}

func TestInitOnInstalledProjectWritesNothing(t *testing.T) {
	dir := initProject(t)
	path := filepath.Join(dir, ".koryph", "workflow.mk")
	if err := os.WriteFile(path, []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Init(release("0.2.0"), dir, false, &out); err != nil {
		t.Fatal(err)
	}
	if read(t, path) != "edited\n" {
		t.Error("init rewrote an installed file")
	}
	for _, want := range []string{"0.1.0", "koryph check"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

func TestInitDryRunWritesNothing(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	if err := Init(release("0.1.0"), dir, true, &out); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("dry run wrote %v", entries)
	}
	for _, want := range []string{".koryph/workflow.mk", ".koryph/lock.toml", ".koryph/SHA256SUMS", "make setup"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

func checkFinds(t *testing.T, dir, version, want string) {
	t.Helper()
	var out bytes.Buffer
	if err := Check(release(version), dir, &out); err == nil {
		t.Errorf("check passed; want a finding %q", want)
	}
	if !strings.Contains(out.String(), want) {
		t.Errorf("output lacks %q:\n%s", want, out.String())
	}
}

func TestCheck(t *testing.T) {
	t.Run("clean", func(t *testing.T) {
		if err := Check(release("0.1.0"), initProject(t), &bytes.Buffer{}); err != nil {
			t.Error(err)
		}
	})
	t.Run("edited", func(t *testing.T) {
		dir := initProject(t)
		os.WriteFile(filepath.Join(dir, ".koryph", "workflow.mk"), []byte("x\n"), 0o644)
		checkFinds(t, dir, "0.1.0", "workflow.mk: modified")
	})
	t.Run("missing", func(t *testing.T) {
		dir := initProject(t)
		os.Remove(filepath.Join(dir, ".koryph", "hooks", "pre-commit"))
		checkFinds(t, dir, "0.1.0", "hooks/pre-commit: missing")
	})
	t.Run("extra", func(t *testing.T) {
		dir := initProject(t)
		os.WriteFile(filepath.Join(dir, ".koryph", "stray"), []byte("x\n"), 0o644)
		checkFinds(t, dir, "0.1.0", "stray: extra")
	})
	t.Run("edited together with SHA256SUMS", func(t *testing.T) {
		dir := initProject(t)
		kdir := filepath.Join(dir, ".koryph")
		os.WriteFile(filepath.Join(kdir, "workflow.mk"), []byte("x\n"), 0o644)
		sums := read(t, filepath.Join(kdir, "SHA256SUMS"))
		old := fmt.Sprintf("%x", sha256.Sum256([]byte("all:\n")))
		now := fmt.Sprintf("%x", sha256.Sum256([]byte("x\n")))
		os.WriteFile(filepath.Join(kdir, "SHA256SUMS"), []byte(strings.Replace(sums, old, now, 1)), 0o644)
		checkFinds(t, dir, "0.1.0", "workflow.mk: differs from release 0.1.0")
	})
	t.Run("another version is not compared with the release", func(t *testing.T) {
		dir := initProject(t)
		if err := Check(release("0.2.0"), dir, &bytes.Buffer{}); err != nil {
			t.Error(err)
		}
	})
}
