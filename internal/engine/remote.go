// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
)

// jobScript runs on the host: it receives the bundle on stdin, runs the target in a fresh clone
// and removes it. It is POSIX sh, which every host has before the clone's dev shell exists.
const jobScript = `set -eu
command -v nix >/dev/null || PATH=/nix/var/nix/profiles/default/bin:$HOME/.nix-profile/bin:$PATH
target=$1
jobs="$HOME/koryph-jobs"
mkdir -p "$jobs"
dir=$(mktemp -d "$jobs/job.XXXXXX")
trap 'rm -rf "$dir"' EXIT
trap 'exit 143' TERM INT HUP
cat >"$dir/head.bundle"
git -c advice.detachedHead=false clone --quiet "$dir/head.bundle" "$dir/src"
cd "$dir/src"
# The guards read policy such as koryph.toml from main.
git update-ref refs/heads/main refs/remotes/origin/main
echo "remote: make $target at $(git rev-parse --short HEAD)" >&2
nix develop --command make -- "$target"
`

// places is the pool file in the user's configuration and the slot locks' directory in the user's cache.
func places() (pool, slots string) {
	home := os.Getenv("HOME")
	slots = filepath.Join(cmp.Or(os.Getenv("XDG_CACHE_HOME"), filepath.Join(home, ".cache")), "koryph", "slots")
	_ = os.MkdirAll(slots, 0o755) // a failure shows as the lock file's
	return filepath.Join(cmp.Or(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(home, ".config")), "koryph", "hosts"), slots
}

// pool is the pool file's lines without comments and blank lines.
func pool(file string) []string {
	text, err := os.ReadFile(file)
	if err != nil {
		refuse("the job", "there is no host pool at "+file, "create it as .koryph/docs/compute.md shows", "owner")
	}
	var lines []string
	for _, line := range strings.Split(string(text), "\n") {
		if line, _, _ = strings.Cut(line, "#"); strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// lock flocks file with how and keeps it open; nil when a non-blocking lock is held elsewhere.
func lock(file string, how int) *os.File {
	f, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fail("cannot open %s: %v", file, err)
	}
	if syscall.Flock(int(f.Fd()), how) != nil {
		f.Close()
		return nil
	}
	return f
}

// remote runs make target on the committed HEAD on a free slot of an enabled host matching want and platform.
func remote(target, want, platform string) int {
	if !regexp.MustCompile(`^[A-Za-z0-9_.-]+$`).MatchString(target) {
		refuse("the job", "bad target name '"+target+"'", "name a make target (letters, digits, _ . -)", "you")
	}
	if _, code := git("rev-parse", "-q", "--verify", "refs/heads/main"); code != 0 {
		refuse("the job", "there is no main branch to send with it", "create main from the project's main branch (git branch main origin/main)", "you")
	}
	file, slots := places()
	for {
		first := ""
		for _, line := range pool(file) {
			f := append(strings.Fields(line), "", "", "")
			if f[2] != "on" || want != "auto" && want != f[0] || platform != "any" && platform != f[1] {
				continue
			}
			if !regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(cmp.Or(f[3], "1")) {
				refuse("the job", "bad slot count '"+f[3]+"' for "+f[0]+" in "+file, "correct that line of the pool", "owner")
			}
			n, _ := strconv.Atoi(cmp.Or(f[3], "1"))
			for i := 1; i <= n; i++ {
				if l := lock(filepath.Join(slots, f[0]+"."+strconv.Itoa(i)+".lock"), syscall.LOCK_EX|syscall.LOCK_NB); l != nil {
					defer l.Close()
					return job(f[0], target)
				}
			}
			first = cmp.Or(first, f[0])
		}
		if first == "" {
			refuse("the job", "no enabled host matches host '"+want+"', platform '"+platform+"'",
				"choose another HOST or PLATFORM, or enable a host (koryph host)", "owner")
		}
		fmt.Fprintln(os.Stderr, "remote: every slot is busy; waiting for "+first)
		l := lock(filepath.Join(slots, first+".1.lock"), syscall.LOCK_EX)
		// The owner may have disabled the host meanwhile; then choose again.
		for _, line := range pool(file) {
			if f := append(strings.Fields(line), "", ""); f[0] == first && f[2] == "on" && (platform == "any" || f[1] == platform) {
				defer l.Close()
				return job(first, target)
			}
		}
		l.Close()
	}
}

// job pipes a bundle of HEAD and main into the job script on host and returns its exit status.
func job(host, target string) int {
	fmt.Fprintln(os.Stderr, "remote: job on "+host)
	cmd := exec.Command("sh", "-c", jobScript, "job", target)
	if host != "local" {
		// base64 keeps the script intact whatever the remote login shell is; the target is validated.
		cmd = exec.Command("ssh", host, `sh -c "$(echo `+base64.StdEncoding.EncodeToString([]byte(jobScript))+` | base64 -d)" job `+target)
	}
	bundle := exec.Command("git", "bundle", "create", "-", "HEAD", "refs/heads/main")
	cmd.Stdin, _ = bundle.StdoutPipe()
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = bundle.Start()
	if err := cmd.Run(); cmd.ProcessState == nil {
		fail("cannot run %s: %v", cmd.Path, err)
	}
	_ = bundle.Wait()
	return cmd.ProcessState.ExitCode()
}

// setHost sets the state of host name in the pool, changing nothing else in the file.
func setHost(name, state string) {
	if state != "on" && state != "off" {
		refuse("the pool change", "the state must be on or off, not '"+state+"'", "use koryph host NAME on or koryph host NAME off", "you")
	}
	file, slots := places()
	// Concurrent edits each read the pool only after the previous one renamed its copy in.
	defer lock(filepath.Join(slots, "pool.lock"), syscall.LOCK_EX).Close()
	pool(file)
	text, _ := os.ReadFile(file)
	line := regexp.MustCompile(`(?m)^([ \t]*` + regexp.QuoteMeta(name) + `[ \t]+[^\s#]+[ \t]+)[^\s#]+`)
	if !line.Match(text) {
		refuse("the pool change", "there is no host '"+name+"' in "+file, "name a host that koryph hosts lists", "you")
	}
	info, _ := os.Stat(file)
	tmp, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+".*")
	if err != nil {
		fail("cannot write %s: %v", file, err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(line.ReplaceAll(text, []byte("${1}"+state))); err != nil || tmp.Chmod(info.Mode().Perm()) != nil ||
		tmp.Close() != nil || os.Rename(tmp.Name(), file) != nil {
		fail("cannot write %s", file)
	}
	fmt.Println("remote: " + name + " is " + state)
}
