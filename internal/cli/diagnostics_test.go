// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/koryph/koryph/internal/report"
)

// record tells a diagnostics record by its handler's start: text's level=, JSON's {"level":.
var record = regexp.MustCompile(`^(level=|\{"level":)`)

// split runs args as try does, and returns koryph's standard output, its standard error and its exit status apart.
func (r *repo) split(t *testing.T, args ...string) (stdout, stderr string, status int) {
	var out, errs bytes.Buffer
	cmd := r.command(args...)
	cmd.Stdout, cmd.Stderr = &out, &errs
	var exit *exec.ExitError
	if err := cmd.Run(); errors.As(err, &exit) {
		status = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return out.String(), errs.String(), status
}

// records are stderr's diagnostics records, and the rest are its other lines.
func records(stderr string) (recs, rest []string) {
	for line := range strings.Lines(stderr) {
		if record.MatchString(line) {
			recs = append(recs, line)
		} else {
			rest = append(rest, line)
		}
	}
	return recs, rest
}

// decoded is stderr's JSON records.
func decoded(t *testing.T, stderr string) []map[string]any {
	recs, _ := records(stderr)
	var all []map[string]any
	for _, line := range recs {
		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Errorf("a record is not JSON (%v): %s", err, line)
		}
		all = append(all, rec)
	}
	return all
}

// progress checks that stderr's progress lines of command, its refusal aside, are one for each of want, in order,
// each matching its pattern.
func progress(t *testing.T, stderr, command string, want ...string) {
	var got []string
	for line := range strings.Lines(stderr) {
		if strings.HasPrefix(line, "koryph "+command+": ") && !strings.HasPrefix(line, "koryph "+command+": refused ") {
			got = append(got, strings.TrimSuffix(line, "\n"))
		}
	}
	ok := len(got) == len(want)
	for i := 0; ok && i < len(want); i++ {
		ok = regexp.MustCompile(want[i]).MatchString(got[i])
	}
	if !ok {
		t.Errorf("progress lines %q, not one for each of %q:\n%s", got, want, stderr)
	}
}

// verifying is a project whose approved plan s, behind main, has the verify: steps given, with note.md beside it;
// it returns the project and the CONFIRM its merge takes.
func verifying(t *testing.T, steps ...string) (*repo, string) {
	r := newRepo(t)
	r.write("note.md", "fine\nFix cycles: 0\n")
	r.approved(t, "s", "size: 1000\nfiles:\n  - docs/user/*\nverify:\n  - "+strings.Join(steps, "\n  - ")+"\n")
	r.behind(t, "s")
	return r, "CONFIRM=" + r.rebased(t, "s")[:12]
}

// remoteEnv commits a probe target on main and returns the environment koryph remote runs it in: config the
// user's settings directory, whose pool is the local host with one slot, and nix a stand-in; slot is that slot's
// lock.
func (r *repo) remoteEnv(t *testing.T, config string) (env []string, slot string) {
	tmp := t.TempDir()
	stub, cache := filepath.Join(tmp, "stub"), filepath.Join(tmp, "cache")
	if err := os.MkdirAll(stub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(stub, "nix"),
		[]byte("#!/bin/sh\n[ \"$1 $2\" = 'develop --command' ] || exit 64\nshift 2\nexec \"$@\"\n"),
		0o755,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(config, "koryph"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(config, "koryph", "hosts"), []byte("local any on 1\n"), 0o600)
	r.onMain("Makefile", "all:\nprobe:\n\techo probed\n")
	return []string{
		"HOME=" + filepath.Join(tmp, "home"),
		"XDG_CONFIG_HOME=" + config,
		"XDG_CACHE_HOME=" + cache,
		"PATH=" + stub + string(
			os.PathListSeparator,
		) + os.Getenv(
			"PATH",
		),
	}, filepath.Join(cache, "koryph", "slots", "local.1.lock")
}

func TestProgressLines(t *testing.T) {
	t.Run("a merge of a behind branch: its rebase and each verify: step with its command; no verify: line on "+
		"standard output, which holds the steps' output, the card and the result", func(t *testing.T) {
		r, confirm := verifying(t, "echo one", "echo two")
		out, errs, status := r.split(t, merging("s", confirm)...)
		progress(t, errs, "merge", `rebas`, `echo one$`, `echo two$`)
		if status != 0 || !strings.HasPrefix(out, "one\ntwo\n") ||
			!strings.HasSuffix(out, "\nmerged. Push when ready: koryph push\n") ||
			regexp.MustCompile(`(?m)^verify:`).MatchString(out) {
			t.Errorf("status %d, standard output:\n%s", status, out)
		}
	})
	t.Run("a merge whose second step fails: the lines up to that step, status 3, and no card", func(t *testing.T) {
		r, _ := verifying(t, "echo one", "echo two; false", "echo three")
		out, errs, status := r.split(t, merging("s", "CONFIRM=x")...)
		progress(t, errs, "merge", `rebas`, `echo one$`, `echo two; false$`)
		if status != report.Refused || out != "one\ntwo\n" {
			t.Errorf("status %d, standard output:\n%s", status, out)
		}
	})

	r := newRepo(t)
	env, slot := r.remoteEnv(t, t.TempDir())
	t.Run("koryph remote with a free slot: the host's line alone", func(t *testing.T) {
		_, errs, status := r.split(t, append(env, "koryph", "remote", "probe", "local")...)
		if status != 0 {
			t.Errorf("status %d:\n%s", status, errs)
		}
		progress(t, errs, "remote", `^koryph remote: job on local$`)
	})
	t.Run("koryph remote with every slot busy: the wait's line, then the host's", func(t *testing.T) {
		held, err := os.OpenFile(slot, os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			err = syscall.Flock(int(held.Fd()), syscall.LOCK_EX)
		}
		if err != nil {
			t.Fatal(err)
		}
		read, write, _ := os.Pipe()
		cmd := r.command(append(env, "koryph", "remote", "probe", "local")...)
		cmd.Stderr = write
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		write.Close()
		lines := bufio.NewReader(read)
		first, _ := lines.ReadString('\n')
		held.Close() // the slot is free once koryph waits for it
		var rest bytes.Buffer
		_, _ = rest.ReadFrom(lines)
		if err := cmd.Wait(); err != nil {
			t.Errorf("%v:\n%s%s", err, first, rest.String())
		}
		progress(t, first+rest.String(), "remote",
			`^koryph remote: every slot is busy; waiting for local$`, `^koryph remote: job on local$`)
	})
	t.Run("koryph job prints none", func(t *testing.T) {
		_, errs, _ := r.split(t, "koryph", "job", "j", "echo hi")
		progress(t, errs, "job")
	})
}

// TestDiagnostics runs a refused koryph approve in-process, its clock a second later at each reading and its git a
// stand-in that counts its calls: KORYPH_DEBUG off writes the refusal's line alone, text and JSON one record for each
// git, and JSON the refusal's record after its line.
func TestDiagnostics(t *testing.T) {
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	r, stub := newRepo(t), t.TempDir()
	calls := filepath.Join(stub, "calls")
	script := "#!/bin/sh\necho call >>'" + calls + "'\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(stub, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(r.dir)
	t.Setenv("PATH", stub+string(os.PathListSeparator)+os.Getenv("PATH"))
	textRecord := regexp.MustCompile(`^level=INFO msg=child program=git args=.+ dir=\S+ status=\d+ duration=1s\n$`)
	refusalLine := regexp.MustCompile(`^koryph approve: refused .+ \(\w+\)\n$`)
	for _, mode := range []string{"", "1", "yes", "json"} {
		t.Run("KORYPH_DEBUG="+mode, func(t *testing.T) {
			t.Setenv("KORYPH_DEBUG", mode)
			_ = os.Remove(calls)
			now := time.Unix(0, 0)
			clock := func() time.Time { now = now.Add(time.Second); return now }
			var out, errs bytes.Buffer
			if status := Command([]string{"approve", "nosuch"}, Build{Now: clock}, &out, &errs); status != report.Refused {
				t.Errorf("status %d", status)
			}
			recs, rest := records(errs.String())
			if out.Len() != 0 || len(rest) != 1 || !refusalLine.MatchString(rest[0]) {
				t.Fatalf("standard output %q, standard error but its records %q", out.String(), rest)
			}
			if mode == "" {
				if len(recs) != 0 {
					t.Errorf("records with diagnostics off: %q", recs)
				}
				return
			}
			log, err := os.ReadFile(calls)
			if err != nil {
				t.Fatal(err)
			}
			want := bytes.Count(log, []byte("\n"))
			if mode != "json" {
				if len(recs) != want || slices.ContainsFunc(recs, func(rec string) bool { return !textRecord.MatchString(rec) }) {
					t.Errorf("not one text record for each of %d children:\n%s", want, errs.String())
				}
				return
			}
			all := decoded(t, errs.String())
			if len(all) != want+1 || !strings.HasSuffix(errs.String(), rest[0]+recs[want]) {
				t.Fatalf("not a record for each of %d children, then the refusal's after its line:\n%s", want, errs.String())
			}
			for _, rec := range all[:want] {
				_, args := rec["args"].([]any)
				_, status := rec["status"].(float64)
				if rec["msg"] != "child" || rec["program"] != "git" || !args || rec["dir"] == "" || !status ||
					rec["duration"] != float64(time.Second) {
					t.Errorf("a child's record: %v", rec)
				}
			}
			refused := all[want]
			line := report.Refusal{}
			line.What, _ = refused["what"].(string)
			line.Why, _ = refused["why"].(string)
			line.Next, _ = refused["next"].(string)
			line.Who, _ = refused["who"].(string)
			if refused["command"] != "approve" || refused["status"] != float64(report.Refused) ||
				rest[0] != "koryph approve: "+line.Error()+"\n" {
				t.Errorf("the refusal's record %v is not its line's: %s", refused, rest[0])
			}
		})
	}
}

func TestLaunchRecord(t *testing.T) {
	c, env := roled(t, "harnesses = [\"claude\"]\n[claude]\nplanning = \"big\"\n")
	_, errs, status := c.split(t, append(env, "KORYPH_DEBUG=json", "koryph", "role", "reviewer")...)
	var launches []map[string]any
	for _, rec := range decoded(t, errs) {
		if rec["msg"] == "launch" {
			launches = append(launches, rec)
		}
	}
	top := strings.TrimSpace(c.ok(t, "rev-parse", "--show-toplevel"))
	if status != 0 || len(launches) != 1 {
		t.Fatalf("status %d, launch records %v:\n%s", status, launches, errs)
	}
	l := launches[0]
	program, _ := l["program"].(string)
	_, hasStatus := l["status"]
	_, hasDuration := l["duration"]
	if filepath.Base(program) != "claude" || l["dir"] != top || hasStatus || hasDuration {
		t.Errorf("the launch record: %v", l)
	}
}

func TestMasking(t *testing.T) {
	// No value is the marker alone: masking that value would hide the marker wherever else it leaks.
	const marker = "M4RK3R"
	for _, mode := range []string{"1", "json"} {
		t.Run("KORYPH_DEBUG="+mode, func(t *testing.T) {
			r, _ := verifying(t, "test -n "+marker, "echo "+marker+"; false")
			tmp := filepath.Join(t.TempDir(), marker)
			key := filepath.Join(tmp, "key")
			pem, _ := os.ReadFile(filepath.Join(keys, "key"))
			if err := os.MkdirAll(tmp, 0o700); err != nil || os.WriteFile(key, pem, 0o600) != nil {
				t.Fatal("cannot copy the signing key")
			}
			// Relative, so that the path koryph signs with is composed from the value and does not hold it.
			relative, err := filepath.Rel(r.dir, key)
			if err != nil {
				t.Fatal(err)
			}
			env, _ := r.remoteEnv(t, filepath.Join(tmp, "config"))
			r.onMain("koryph.toml", "[[tool]]\nname = \"t\"\ncheck = [\"test\", \"-n\", \""+marker+"\"]\n"+
				"[[tool]]\nname = \"absent\"\ncheck = [\"./bin/check-"+marker+"\"]\n")
			r.onMain("plans/a.md", "---\nstatus: draft\n"+plain+"---\n")
			env = append(env, "KORYPH_DEBUG="+mode, "CONFIRM=x"+marker, "OVERSIZE=over "+marker, "PLAN_SIGNING_KEY="+relative)
			var errs string
			for _, run := range [][]string{
				{"approve", "a"},
				{"job", "j", "echo " + marker},
				{"lint"},
				{"remote", "probe", "local"},
				{"merge", "s", "note.md"},
			} {
				_, e, _ := r.split(t, slices.Concat(env, []string{"koryph"}, run)...)
				errs += e
			}
			recs, _ := records(errs)
			for _, rec := range recs {
				if strings.Contains(rec, marker) {
					t.Errorf("a record holds the marker: %s", rec)
				}
			}
			if len(recs) == 0 {
				t.Fatalf("no record:\n%s", errs)
			}
			if mode != "json" {
				return
			}
			all := decoded(t, errs)
			// named is whether a record has attrs' values, a nil one meaning any.
			named := func(attrs map[string]any) bool {
				return slices.ContainsFunc(all, func(rec map[string]any) bool {
					for k, v := range attrs {
						if got, ok := rec[k]; !ok || v != nil && got != v {
							return false
						}
					}
					return true
				})
			}
			// argued is whether a record's arguments hold one that is arg.
			argued := func(arg *regexp.Regexp) bool {
				return slices.ContainsFunc(all, func(rec map[string]any) bool {
					args, _ := rec["args"].([]any)
					return slices.ContainsFunc(args, func(a any) bool { s, _ := a.(string); return arg.MatchString(s) })
				})
			}
			for _, c := range []struct {
				name string
				ok   bool
			}{
				{"the refusal's record names the plan's path and the step",
					named(map[string]any{"plan": "plans/s.md", "step": 2.0, "next": nil})},
				{"the job's record names the job", named(map[string]any{"job": "j", "status": 0.0})},
				{"the tool's record names the tool", named(map[string]any{"tool": "t"})},
				{"the record of a tool that cannot start names the tool",
					named(map[string]any{"tool": "absent", "status": -1.0})},
				{"a composed argument is in its record", argued(regexp.MustCompile(`^rev-parse$`))},
				{"one over 256 bytes is there as its length", argued(regexp.MustCompile(`^\[\d+ bytes\]$`))},
			} {
				if !c.ok {
					t.Errorf("%s: no such record:\n%s", c.name, errs)
				}
			}
		})
	}
}

// TestStreamsKept runs a job whose line runs koryph too, a diff through its viewer and a merge whose verify: step
// writes to both streams, with diagnostics off, text and JSON, each in a project of its own made alike: what each
// writes and what the viewer receives are the same in all three, once the records and merge's progress lines, records
// in JSON mode, are taken from standard error.
func TestStreamsKept(t *testing.T) {
	var off []string
	for _, mode := range []string{"", "1", "json"} {
		t.Run("KORYPH_DEBUG="+mode, func(t *testing.T) {
			r, confirm := verifying(t, "echo out; echo err >&2")
			stub := t.TempDir()
			_ = os.WriteFile(filepath.Join(stub, "delta"), []byte("#!/bin/sh\ncat >"+stub+"/piped\n"), 0o755)
			env := []string{"KORYPH_DEBUG=" + mode, "PATH=" + stub + string(os.PathListSeparator) + os.Getenv("PATH")}
			// kept is stderr's lines but its records and command's progress lines.
			kept := func(stderr, command string) string {
				_, rest := records(stderr)
				return strings.Join(slices.DeleteFunc(rest, func(l string) bool {
					return strings.HasPrefix(l, "koryph "+command+": ")
				}), "")
			}
			var seen []string
			for _, run := range []struct {
				command string
				args    []string
			}{
				{"diff", []string{"koryph", "diff", "s"}},
				{"job", []string{"koryph", "job", "j", "echo hi; echo err >&2; koryph status >/dev/null"}},
				{"merge", merging("s", confirm)},
			} {
				out, errs, status := r.split(t, append(slices.Clone(env), run.args...)...)
				seen = append(seen, run.command, out, kept(errs, run.command), strconv.Itoa(status))
				if run.command == "job" && out != "hi\nerr\n" {
					t.Errorf("the job's standard output:\n%s", out)
				}
			}
			piped, _ := os.ReadFile(filepath.Join(stub, "piped"))
			output, _ := os.ReadFile(filepath.Join(r.dir, ".git", "koryph", "jobs", "j", "output"))
			if string(output) != "hi\nerr\n" {
				t.Errorf("the job's record:\n%s", output)
			}
			seen = append(seen, string(piped))
			if mode == "" {
				off = seen
			} else if !slices.Equal(seen, off) {
				t.Errorf("with KORYPH_DEBUG=%s:\n%q\nwith it off:\n%q", mode, seen, off)
			}
		})
	}
}

// TestNoFile runs a job in one project with diagnostics off, text and JSON: the clone and the user's settings
// directory hold the same files after each.
func TestNoFile(t *testing.T) {
	r, config := newRepo(t), t.TempDir()
	var off []string
	for _, mode := range []string{"", "1", "json"} {
		r.ok(t, "XDG_CONFIG_HOME="+config, "KORYPH_DEBUG="+mode, "koryph", "job", "j", "echo hi")
		var files []string
		for _, dir := range []string{r.dir, config} {
			_ = filepath.WalkDir(dir, func(path string, _ fs.DirEntry, err error) error {
				files = append(files, path)
				return err
			})
		}
		if mode == "" {
			off = files
		} else if !slices.Equal(files, off) {
			t.Errorf("with KORYPH_DEBUG=%s the files are:\n%s\nwith it off:\n%s", mode,
				strings.Join(files, "\n"), strings.Join(off, "\n"))
		}
	}
}
