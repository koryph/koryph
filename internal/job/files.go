// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package job

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
)

const (
	// filesLimit is the most bytes a job's files may take, on their way back and once here.
	filesLimit = 1 << 30
	// filesEnd follows the archive in the job script, so one cut short is never taken for a whole one.
	filesEnd = "koryph: end of files\n"
)

// files is where a job's directory goes: into fresh as it arrives, and from there to kept once it is whole.
type files struct{ lock, fresh, kept string }

func newFiles(r *git.Repo, target, host string) (files, error) {
	if !named(host) {
		return files{}, report.Refuse("the job", "the host name '"+host+"' cannot name a directory",
			"give the host an alias of letters, digits, _ . - in your ssh configuration and the pool", "owner")
	}
	dir, err := r.Must("rev-parse", "--absolute-git-dir")
	if err != nil {
		return files{}, err
	}
	dir = filepath.Join(strings.TrimSpace(dir), "koryph")
	f := files{lock: filepath.Join(dir, "remote.lock"), kept: filepath.Join(dir, "remote", target, host)}
	if err = os.MkdirAll(filepath.Dir(f.kept), 0o700); err == nil {
		f.fresh, err = os.MkdirTemp(dir, "remote-")
	}
	if err != nil {
		return files{}, report.Fail("cannot make a place for the job's files: %v", err)
	}
	return f, nil
}

func (f files) keep(flock func(fd, how int) error) error {
	l, err := lock(flock, f.lock, syscall.LOCK_EX)
	if err != nil {
		return err
	}
	defer l.Close()
	if err := errors.Join(os.RemoveAll(f.kept), os.Rename(f.fresh, f.kept)); err != nil {
		return report.Fail("cannot keep the job's files in %s: %v", f.kept, err)
	}
	return nil
}

var (
	// errCut is an archive that ended early, as when the connection did.
	errCut = errors.New("the archive is not whole")
	// errOver is files that take more than the limit once unpacked.
	errOver = errors.New("the files are over the limit")
)

// unpack writes the directories and regular files of the archive from under top, reading and writing at most limit
// bytes.
func unpack(top string, from io.Reader, limit int64) error {
	root, err := os.OpenRoot(top)
	if err != nil {
		return err
	}
	defer root.Close()
	in := &io.LimitedReader{R: from, N: limit + 1}
	var end []byte
	if err = entries(root, tar.NewReader(in), limit); err == nil {
		end, err = io.ReadAll(io.LimitReader(in, int64(len(filesEnd))+1))
	}
	switch {
	case in.N <= 0, errors.Is(err, errOver):
		return fmt.Errorf("they are over %d MiB", limit>>20)
	case errors.Is(err, io.ErrUnexpectedEOF), err == nil && string(end) != filesEnd:
		return errCut
	}
	return err
}

// entries writes each entry of t under root, which refuses a name that leaves it, and stops before the files take more
// than limit bytes. A link is left out.
func entries(root *os.Root, t *tar.Reader, limit int64) error {
	for {
		h, err := t.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		// A file with holes, which macOS's tar sends without them, is larger here than on its way.
		if limit -= h.Size; limit < 0 {
			return errOver
		}
		switch h.Typeflag {
		case tar.TypeDir:
			err = root.MkdirAll(h.Name, 0o700)
		case tar.TypeReg:
			var f *os.File
			if f, err = root.OpenFile(h.Name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600); err == nil {
				_, err = io.Copy(f, t)
				err = errors.Join(err, f.Close())
			}
		}
		if err != nil {
			return err
		}
	}
}
