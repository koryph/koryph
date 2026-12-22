// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package job

import (
	"cmp"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
)

// jobScript runs on the host: it receives the bundle on stdin, runs the target in a fresh clone
// and removes it. It is POSIX sh, which every host has before the clone's dev shell exists. Given a third argument,
// it leaves standard output to a tar of that directory of the clone, whether the target passed or failed.
const jobScript = `set -eu
command -v nix >/dev/null || PATH=/nix/var/nix/profiles/default/bin:$HOME/.nix-profile/bin:$PATH
target=$1
main=$2
files=$3
jobs="$HOME/koryph-jobs"
mkdir -p "$jobs"
dir=$(mktemp -d "$jobs/job.XXXXXX")
trap 'rm -rf "$dir"' EXIT
trap 'exit 143' TERM INT HUP
cat >"$dir/head.bundle"
git -c advice.detachedHead=false clone --quiet "$dir/head.bundle" "$dir/src"
cd "$dir/src"
# The guards read policy such as koryph.toml from the main branch, named as in the sending clone.
git update-ref "refs/heads/$main" "refs/remotes/origin/$main"
git config koryph.main "$main"
echo "remote: make $target at $(git rev-parse --short HEAD)" >&2
[ -n "$files" ] || { nix develop --command make -- "$target"; exit; }
status=0
nix develop --command make -- "$target" >&2 || status=$?
# The directory, or what there is of its path: it is made, when absent, only where that lies in the clone.
near=./$files
until [ -e "$near" ] || [ -L "$near" ]; do near=${near%/*}; done
real=$(cd "$near" && pwd -P) || real=
top=$(pwd -P)
case $real/ in
"$top/.git/"*) real= ;;
"$top/"?*) ;;
"$top/") [ "$near" != "./$files" ] || real= ;;
*) real= ;;
esac
[ -n "$real" ] || { echo "remote: $files is not a directory of the project that can be read" >&2; exit 1; }
mkdir -p "./$files"
# Blocks of one: nothing follows the archive but the line that ends it. macOS's tar would add ._ files.
COPYFILE_DISABLE=1 tar -b 1 -cf - -C "./$files" .
echo 'koryph: end of files'
exit "$status"
`

// Places are the host pool in the user's settings directory user, and the directory of the slots' locks.
func Places(user string) (pool, slots string) {
	home := os.Getenv("HOME")
	slots = filepath.Join(cmp.Or(os.Getenv("XDG_CACHE_HOME"), filepath.Join(home, ".cache")), "koryph", "slots")
	return filepath.Join(user, "hosts"), slots
}

func readPool(file string) ([]byte, error) {
	text, err := os.ReadFile(file)
	if err != nil {
		return nil, report.Refuse(
			"the job",
			"there is no host pool at "+file,
			"create it as .koryph/docs/compute.md shows",
			"owner",
		)
	}
	return text, nil
}

// Pool is the lines of the host pool file that hold an entry, each without its comment.
func Pool(file string) ([]string, error) {
	text, err := readPool(file)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(string(text), "\n") {
		if line, _, _ = strings.Cut(line, "#"); strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

// lock locks file with how, through flock, and keeps it open; nil only when a non-blocking lock is held elsewhere.
func lock(flock func(fd, how int) error, file string, how int) (*os.File, error) {
	_ = os.MkdirAll(filepath.Dir(file), 0o755)
	f, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		err = flock(int(f.Fd()), how)
	}
	if err == syscall.EWOULDBLOCK && how&syscall.LOCK_NB != 0 {
		f.Close()
		return nil, nil
	}
	if err != nil {
		return nil, report.Fail("cannot lock %s: %v", file, err)
	}
	return f, nil
}

// Remote runs make target on a host of the pool that want and platform match, waiting for a slot when every one is
// busy, and returns the job's exit status. Given dir, it brings that directory of the job's clone back.
func Remote(
	r *git.Repo,
	o report.IO,
	user string,
	flock func(fd, how int) error,
	target, want, platform, dir string,
) (int, error) {
	if !named(target) {
		return 0, report.Refuse(
			"the job",
			"bad target name '"+target+"'",
			"name a make target (letters, digits, _ . -)",
			"you",
		)
	}
	if dir != "" {
		dir = filepath.Clean(dir)
	}
	if dir == "." || dir != "" && (!filepath.IsLocal(dir) || !regexp.MustCompile(`^[A-Za-z0-9_./-]+$`).MatchString(dir)) {
		return 0, report.Refuse(
			"the job",
			"bad directory '"+dir+"'",
			"name a directory below the project's (letters, digits, _ . / -)",
			"you",
		)
	}
	if _, code, err := r.Run("rev-parse", "-q", "--verify", r.MainRef()); err != nil {
		return 0, err
	} else if code != 0 {
		return 0, report.Refuse(
			"the job",
			"there is no branch "+r.Main+" to send with it",
			"create it from origin's (git branch "+r.Main+" origin/"+r.Main+")",
			"you",
		)
	}
	file, slots := Places(user)
	for {
		pool, err := Pool(file)
		if err != nil {
			return 0, err
		}
		first := ""
		for _, line := range pool {
			f := append(strings.Fields(line), "", "", "")
			if f[2] != "on" || want != "auto" && want != f[0] || platform != "any" && platform != f[1] {
				continue
			}
			if !regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(cmp.Or(f[3], "1")) {
				return 0, report.Refuse(
					"the job",
					"bad slot count '"+f[3]+"' for "+f[0]+" in "+file,
					"correct that line of the pool",
					"owner",
				)
			}
			n, _ := strconv.Atoi(cmp.Or(f[3], "1"))
			for i := 1; i <= n; i++ {
				l, err := lock(flock, filepath.Join(slots, f[0]+"."+strconv.Itoa(i)+".lock"), syscall.LOCK_EX|syscall.LOCK_NB)
				if err != nil {
					return 0, err
				}
				if l != nil {
					return job(r, o, flock, f[0], target, dir, l)
				}
			}
			first = cmp.Or(first, f[0])
		}
		if first == "" {
			return 0, report.Refuse("the job", "no enabled host matches host '"+want+"', platform '"+platform+"'",
				"choose another HOST or PLATFORM, or enable a host (koryph host)", "owner")
		}
		report.Progress(o.Err, o.Log, "remote", "every slot is busy; waiting for "+first)
		l, err := lock(flock, filepath.Join(slots, first+".1.lock"), syscall.LOCK_EX)
		if err != nil {
			return 0, err
		}
		// The owner may have disabled the host meanwhile; then choose again.
		if pool, err = Pool(file); err != nil {
			l.Close()
			return 0, err
		}
		for _, line := range pool {
			if f := append(
				strings.Fields(line),
				"",
				"",
			); f[0] == first && f[2] == "on" &&
				(platform == "any" || f[1] == platform) {
				return job(r, o, flock, first, target, dir, l)
			}
		}
		l.Close()
	}
}

// job pipes a bundle of HEAD and main into the job script on host and returns its exit status.
// The job's process inherits the slot lock, so a job left running keeps its slot.
func job(
	r *git.Repo,
	o report.IO,
	flock func(fd, how int) error,
	host, target, dir string,
	slot *os.File,
) (int, error) {
	report.Progress(o.Err, o.Log, "remote", "job on "+host)
	cmd := exec.Command("sh", "-c", jobScript, "job", target, r.Main, dir)
	if host != "local" {
		// The two refs the bundle holds; the option shows what a merge commit itself brought in.
		if err := r.SecretScan(o, "--log-opts=--diff-merges=first-parent HEAD "+r.MainRef()); err != nil {
			return 0, err
		}
		// base64 keeps the script intact whatever the remote login shell is; the target is validated.
		cmd = exec.Command(
			"ssh",
			host,
			`sh -c "$(echo `+base64.StdEncoding.EncodeToString(
				[]byte(jobScript),
			)+` | base64 -d)" job `+target+` "$(echo `+base64.StdEncoding.EncodeToString(
				[]byte(r.Main),
			)+` | base64 -d)" '`+dir+`'`,
		)
	}
	var back files
	if dir != "" {
		var err error
		if back, err = newFiles(r, target, host); err != nil {
			return 0, err
		}
		defer os.RemoveAll(back.fresh)
	}
	bundle := exec.Command("git", "bundle", "create", "-", "HEAD", r.MainRef())
	bundle.Dir = r.Dir
	bundled := o.Child(report.Exec(bundle))
	in, out, err := os.Pipe()
	if bundle.Stdout = out; err == nil {
		err = bundle.Start()
	}
	if err != nil {
		bundled(err)
		return 0, report.Fail("cannot start git bundle: %v", err)
	}
	out.Close()
	cmd.Stdin, cmd.Stdout, cmd.Stderr, cmd.ExtraFiles = in, o.Out, o.Err, []*os.File{slot}
	ran := o.Child(report.Exec(cmd))
	var sent io.ReadCloser
	if dir != "" {
		cmd.Stdout = nil
		sent, err = cmd.StdoutPipe()
	}
	if err == nil {
		err = cmd.Start()
	}
	var lost error
	if err == nil {
		if dir != "" {
			lost = unpack(back.fresh, sent, filesLimit)
			// Closed before the wait, so a job that still sends ends.
			sent.Close()
		}
		err = cmd.Wait()
	}
	ran(err)
	// Closing our read end lets git end when the job stopped reading early.
	in.Close()
	failed := bundle.Wait()
	bundled(failed)
	if cmd.ProcessState == nil || failed != nil && err == nil {
		return 0, report.Fail("the job on %s failed: %v", host, cmp.Or(err, failed))
	}
	// ssh exits 255 for its own errors, such as a host it cannot reach.
	if host != "local" && cmd.ProcessState.ExitCode() == 255 && (lost == nil || errors.Is(lost, errCut)) {
		return 0, report.Refuse("the job", "ssh could not run it on "+host+" (exit status 255)",
			"check that "+host+" is up, or turn it off (koryph host "+host+" off)", "owner")
	}
	code := cmd.ProcessState.ExitCode()
	if lost != nil {
		return 0, report.Fail("the job on %s exited %d and its files did not come back: %v", host, code, lost)
	}
	if dir != "" {
		if err := back.keep(flock); err != nil {
			return 0, err
		}
		report.Progress(o.Err, o.Log, "remote", "the job's files are in "+back.kept)
	}
	return code, nil
}

// SetHost turns host name of the pool on or off, as state says.
func SetHost(o report.IO, user string, flock func(fd, how int) error, name, state string) error {
	if state != "on" && state != "off" {
		return report.Refuse(
			"the pool change",
			"the state must be on or off, not '"+state+"'",
			"use koryph host NAME on or koryph host NAME off",
			"you",
		)
	}
	// An empty or blank name matches any indented entry by its indent and would rewrite that entry's platform.
	if strings.TrimSpace(name) == "" {
		return report.Refuse("the pool change", "the host name is empty", "name a host that koryph hosts lists", "you")
	}
	file, slots := Places(user)
	// Concurrent edits each read the pool only after the previous one renamed its copy in.
	held, err := lock(flock, filepath.Join(slots, "pool.lock"), syscall.LOCK_EX)
	if err != nil {
		return err
	}
	defer held.Close()
	text, err := readPool(file)
	if err != nil {
		return err
	}
	line := regexp.MustCompile(`(?m)^([ \t]*` + regexp.QuoteMeta(name) + `[ \t]+[^\s#]+[ \t]+)[^\s#]+`)
	if !line.Match(text) {
		return report.Refuse(
			"the pool change",
			"there is no host '"+name+"' in "+file,
			"name a host that koryph hosts lists",
			"you",
		)
	}
	info, _ := os.Stat(file)
	tmp, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+".*")
	if err != nil {
		return report.Fail("cannot write %s: %v", file, err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(
		line.ReplaceAll(text, []byte("${1}"+state)),
	); err != nil || tmp.Chmod(info.Mode().Perm()) != nil ||
		tmp.Close() != nil ||
		os.Rename(tmp.Name(), file) != nil {
		return report.Fail("cannot write %s", file)
	}
	fmt.Fprintln(o.Out, "remote: "+name+" is "+state)
	return nil
}
