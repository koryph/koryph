// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package koryph

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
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
	for _, want := range []string{"0.1.0", "koryph update"} {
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

// releaseOf is a release whose assets are exactly files.
func releaseOf(version string, files map[string]string) Release {
	m := fstest.MapFS{"embed.go": {Data: []byte("package assets\n")}}
	for p, data := range files {
		m[p] = &fstest.MapFile{Data: []byte(data)}
	}
	return Release{Version: version, Commit: "abc123", OrcaMin: "none", Assets: m}
}

var (
	older = releaseOf("0.1.0", map[string]string{"workflow.mk": "all:\n", "gone.sh": "#!/bin/sh\n"})
	newer = releaseOf("0.2.0", map[string]string{"workflow.mk": "all: new\n", "added.sh": "#!/bin/sh\n"})
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// installed is a committed project holding the release, on main.
func installed(t *testing.T, r Release) string {
	t.Helper()
	dir := t.TempDir()
	if err := Init(r, dir, false, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "install")
	return dir
}

func snapshot(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	filepath.WalkDir(filepath.Join(dir, installDir), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			data, _ := os.ReadFile(p)
			fmt.Fprintf(&b, "%s=%s\n", p, data)
		}
		return nil
	})
	return b.String()
}

func TestUpdateAddsReplacesAndRemoves(t *testing.T) {
	dir := installed(t, older)
	var out bytes.Buffer
	if err := Update(newer, dir, false, &out); err != nil {
		t.Fatal(err)
	}
	kdir := filepath.Join(dir, installDir)
	if read(t, filepath.Join(kdir, "workflow.mk")) != "all: new\n" || read(t, filepath.Join(kdir, "added.sh")) != "#!/bin/sh\n" {
		t.Error("files were not replaced and added")
	}
	if _, err := os.Stat(filepath.Join(kdir, "gone.sh")); err == nil {
		t.Error("gone.sh was not removed")
	}
	if !strings.Contains(read(t, filepath.Join(kdir, "lock.toml")), `version = "0.2.0"`) {
		t.Error("lock not rewritten")
	}
	if err := Check(newer, dir, &bytes.Buffer{}); err != nil {
		t.Errorf("check after update: %v", err)
	}
	for _, want := range []string{"add .koryph/added.sh", "replace .koryph/workflow.mk", "remove .koryph/gone.sh"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

func TestUpdateDryRunWritesNothing(t *testing.T) {
	dir := installed(t, older)
	before := snapshot(t, dir)
	var out bytes.Buffer
	if err := Update(newer, dir, true, &out); err != nil {
		t.Fatal(err)
	}
	if snapshot(t, dir) != before {
		t.Error("dry run wrote")
	}
	if !strings.Contains(out.String(), "would add .koryph/added.sh") || !strings.Contains(out.String(), "would remove .koryph/gone.sh") {
		t.Errorf("output:\n%s", out.String())
	}
}

func TestUpdateSameVersionDoesNothing(t *testing.T) {
	dir := installed(t, older)
	os.WriteFile(filepath.Join(dir, "untracked"), nil, 0o644) // would refuse at another version
	before := snapshot(t, dir)
	var out bytes.Buffer
	if err := Update(older, dir, false, &out); err != nil || snapshot(t, dir) != before {
		t.Errorf("err %v, changed %v", err, snapshot(t, dir) != before)
	}
	if !strings.Contains(out.String(), "nothing to do") {
		t.Errorf("output:\n%s", out.String())
	}
}

func setPin(t *testing.T, dir, pin string) {
	os.WriteFile(filepath.Join(dir, "koryph.toml"), []byte("[koryph]\npin = \""+pin+"\"\n"), 0o644)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "pin")
}

func TestUpdateRefusals(t *testing.T) {
	for _, c := range []struct {
		name, want string
		cli        Release
		damage     func(t *testing.T, dir string)
	}{
		{"uncommitted changes", "uncommitted changes", newer, func(t *testing.T, dir string) {
			os.WriteFile(filepath.Join(dir, "notes"), []byte("x"), 0o644)
		}},
		{"a drifted installed file", "workflow.mk: modified", newer, func(t *testing.T, dir string) {
			os.WriteFile(filepath.Join(dir, installDir, "workflow.mk"), []byte("x\n"), 0o644)
			git(t, dir, "commit", "-q", "-a", "-m", "edit")
		}},
		{"a CLI older than the lock", "older than the lock", releaseOf("0.0.9", nil), func(t *testing.T, dir string) {}},
		{"a version outside an exact pin", `outside koryph.pin "0.3.0"`, newer, func(t *testing.T, dir string) { setPin(t, dir, "0.3.0") }},
		{"a version outside a release line", `outside koryph.pin "0.1"`, newer, func(t *testing.T, dir string) { setPin(t, dir, "0.1") }},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := installed(t, older)
			c.damage(t, dir)
			before := snapshot(t, dir)
			err := Update(c.cli, dir, false, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "Next:") {
				t.Errorf("err = %v; want refusal naming %q", err, c.want)
			}
			if snapshot(t, dir) != before {
				t.Error("a refused update wrote")
			}
		})
	}
}

func TestUpdatePin(t *testing.T) {
	for _, c := range []struct{ pin, version string }{{"0.2.0", "0.2.0"}, {"0.2", "0.2.1"}} {
		dir := installed(t, older)
		setPin(t, dir, c.pin)
		r := releaseOf(c.version, map[string]string{"workflow.mk": "new\n"})
		if err := Update(r, dir, false, &bytes.Buffer{}); err != nil {
			t.Errorf("pin %s, version %s: %v", c.pin, c.version, err)
		}
	}
	dir := installed(t, older)
	git(t, dir, "switch", "-q", "-c", "plan/x")
	setPin(t, dir, "0.1")
	if err := Update(newer, dir, false, &bytes.Buffer{}); err != nil {
		t.Errorf("a pin that is not on main held the update back: %v", err)
	}
}

func TestNotice(t *testing.T) {
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	lookups := 0
	tags := "a\trefs/tags/v0.9.0\nb\trefs/tags/v0.10.0\nc\trefs/tags/v0.10.0^{}\nd\trefs/tags/v0.11.0-rc1\ne\trefs/tags/nightly\n"
	c := Cache{File: filepath.Join(t.TempDir(), "koryph", "latest"), Now: func() time.Time { return now },
		Tags: func() ([]byte, error) { lookups++; return []byte(tags), nil }}
	if got := c.Latest(); got != "0.10.0" || lookups != 1 {
		t.Errorf("latest %q after %d lookups", got, lookups)
	}
	now = now.Add(23 * time.Hour)
	if got := c.Latest(); got != "0.10.0" || lookups != 1 {
		t.Errorf("within a day: latest %q after %d lookups", got, lookups)
	}
	now = now.Add(2 * time.Hour)
	c.Latest()
	if lookups != 2 {
		t.Errorf("after a day: %d lookups", lookups)
	}
	var out bytes.Buffer
	Notice(&out, "0.9.0", "", "0.10.0")
	if !strings.Contains(out.String(), "0.10.0 is available") || strings.Count(out.String(), "\n") != 1 {
		t.Errorf("notice:\n%s", out.String())
	}
	for _, c := range []struct{ current, pin, latest, want string }{
		{"0.10.0", "", "0.10.0", ""},
		{"0.9.0", "0.9", "0.10.0", "pinned to 0.9"},
		{"0.9.0", "0.10", "0.10.0", "is available"},
	} {
		out.Reset()
		Notice(&out, c.current, c.pin, c.latest)
		if !strings.Contains(out.String(), c.want) || (c.want == "" && out.Len() > 0) {
			t.Errorf("%+v: %q", c, out.String())
		}
	}
}

func TestNoticeUnreachableIsSilent(t *testing.T) {
	c := Cache{File: filepath.Join(t.TempDir(), "koryph", "latest"), Now: time.Now,
		Tags: func() ([]byte, error) { return nil, errors.New("offline") }}
	var out bytes.Buffer
	Notice(&out, "0.1.0", "", c.Latest())
	if out.Len() > 0 {
		t.Errorf("printed %q", out.String())
	}
}
