// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package koryph installs the workflow assets into a project and checks them.
package koryph

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// Release is one version of koryph: its assets and what the lock records about it.
type Release struct {
	Version, Commit, OrcaMin string
	Assets                   fs.FS
}

type lock struct {
	Version string `toml:"version"`
	Commit  string `toml:"commit"`
	OrcaMin string `toml:"orca_min"`
}

const (
	installDir = ".koryph"
	lockFile   = "lock.toml"
	sumsFile   = "SHA256SUMS"
	// embedFile is the Go file that embeds the assets; it is source, not an asset.
	embedFile = "embed.go"
)

type file struct {
	path string // slash-separated, relative to .koryph/
	data []byte
	mode os.FileMode
}

func sum(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// files lists the release's assets with their checksums. embed.FS reports no modes, so a file
// that starts with a shebang is the executable one.
func (r Release) files() ([]file, error) {
	var list []file
	err := fs.WalkDir(r.Assets, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || p == embedFile {
			return err
		}
		data, err := fs.ReadFile(r.Assets, p)
		if err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if bytes.HasPrefix(data, []byte("#!")) {
			mode = 0o755
		}
		list = append(list, file{p, data, mode})
		return nil
	})
	return list, err
}

func sumsOf(files []file) []byte {
	var b bytes.Buffer
	for _, f := range files {
		fmt.Fprintf(&b, "%s  %s\n", sum(f.data), f.path)
	}
	return b.Bytes()
}

func readLock(dir string) (lock, error) {
	var l lock
	_, err := toml.DecodeFile(filepath.Join(dir, installDir, lockFile), &l)
	return l, err
}

// bookkeeping is the lock and the checksums that describe an installation of files.
func (r Release) bookkeeping(files []file) []file {
	lockData := fmt.Sprintf("version = %q\ncommit = %q\norca_min = %q\n", r.Version, r.Commit, r.OrcaMin)
	return []file{{lockFile, []byte(lockData), 0o644}, {sumsFile, sumsOf(files), 0o644}}
}

func writeFile(dir string, f file) error {
	target := filepath.Join(dir, installDir, filepath.FromSlash(f.path))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, f.data, f.mode)
}

// Init installs the release into dir/.koryph and creates nothing else. A project that already
// has .koryph/ is left as it is.
func Init(r Release, dir string, dryRun bool, out io.Writer) error {
	if _, err := os.Stat(filepath.Join(dir, installDir)); err == nil {
		l, err := readLock(dir)
		if err != nil {
			return err
		}
		next := "koryph check"
		if semver(l.Version).less(semver(r.Version)) {
			next = "koryph update"
		}
		fmt.Fprintf(out, "already installed at version %s; nothing written. Next: %s\n", l.Version, next)
		return nil
	}
	files, err := r.files()
	if err != nil {
		return err
	}
	verb := "wrote"
	if dryRun {
		verb = "would write"
	}
	for _, f := range append(files, r.bookkeeping(files)...) {
		if !dryRun {
			if err := writeFile(dir, f); err != nil {
				return err
			}
		}
		fmt.Fprintf(out, "%s %s\n", verb, path.Join(installDir, f.path))
	}
	fmt.Fprint(out, `
Next, in the project:
  1. include .koryph/workflow.mk in the Makefile
  2. use packages = import ./.koryph/nix/tools.nix pkgs in the flake's dev shell
  3. add to AGENTS.md the line
       Shared agent rules: .koryph/AGENTS.md
     and to CLAUDE.md the lines
       @.koryph/AGENTS.md
       @AGENTS.md
  4. list the signing keys in trust/approvers and trust/authors
  5. make setup
`)
	return nil
}

// Check compares the installed files with SHA256SUMS and, at the CLI's own version, with the
// release. Each finding is printed; the error says how many.
func Check(r Release, dir string, out io.Writer) error {
	root := filepath.Join(dir, installDir)
	l, err := readLock(dir)
	if err != nil {
		return err
	}
	sums, err := readSums(root)
	if err != nil {
		return err
	}
	found, err := drift(root, sums)
	if err != nil {
		return err
	}
	if l.Version == r.Version {
		files, err := r.files()
		if err != nil {
			return err
		}
		for _, f := range files {
			if sums[f.path] != sum(f.data) {
				found = append(found, fmt.Sprintf("%s: differs from release %s", f.path, r.Version))
			}
		}
	}
	sort.Strings(found)
	for _, f := range found {
		fmt.Fprintf(out, "koryph check: %s\n", f)
	}
	if len(found) > 0 {
		return fmt.Errorf("%d findings", len(found))
	}
	return nil
}

func readSums(root string) (map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(root, sumsFile))
	if err != nil {
		return nil, err
	}
	sums := map[string]string{}
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		hash, p, ok := strings.Cut(line, "  ")
		if !ok {
			return nil, fmt.Errorf("%s: malformed line %q", sumsFile, line)
		}
		sums[p] = hash
	}
	return sums, nil
}

// drift lists the installed files that are missing, modified or extra against sums.
func drift(root string, sums map[string]string) ([]string, error) {
	var found []string
	for p, want := range sums {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			found = append(found, p+": missing")
		case err != nil:
			return nil, err
		case sum(data) != want:
			found = append(found, p+": modified")
		}
	}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if _, listed := sums[rel]; !listed && rel != lockFile && rel != sumsFile {
			found = append(found, rel+": extra")
		}
		return nil
	})
	return found, err
}
