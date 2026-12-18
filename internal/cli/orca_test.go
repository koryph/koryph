// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"maps"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
)

// orcaDB is where doctor reads Orca's settings, under the home folder.
const orcaDB = "Library/Application Support/Orca/profiles/local-default/profile-state.db"

// orcaRig is a doctored clone and what each of its doctor runs gets: a home folder, a settings folder, an empty
// temporary folder, and a PATH of one folder that links git, gitleaks and ssh-keygen beside the stand-ins.
type orcaRig struct {
	c                            *repo
	bin, home, config, tmp, file string
	clone, sqlite                string
}

func newOrcaRig(t *testing.T) *orcaRig {
	if orcaMinimumErr != nil {
		t.Fatal(orcaMinimumErr)
	}
	r := &orcaRig{c: doctored(t), bin: t.TempDir(), home: t.TempDir(), config: t.TempDir(), tmp: t.TempDir()}
	r.file = filepath.Join(r.config, "koryph", "tiers.toml")
	for _, p := range []string{"git", "gitleaks", "ssh-keygen", "sqlite3"} {
		target, err := exec.LookPath(p)
		if err != nil {
			t.Fatal(err)
		}
		if p == "sqlite3" {
			r.sqlite = target
		} else if err := os.Symlink(target, filepath.Join(r.bin, p)); err != nil {
			t.Fatal(err)
		}
	}
	first, _, _ := strings.Cut(r.c.ok(t, "worktree", "list", "--porcelain"), "\n")
	r.clone = strings.TrimPrefix(first, "worktree ")
	r.settings(t, "[orca]\nenabled = true\n")
	r.standIn(t, "orca", r.status("", "ready", r.listed("show")), 0)
	r.standIn(t, "sqlite3", orcaPayload, 0)
	r.standIn(t, "ps", "", 0)
	(&repo{t, r.home}).write(orcaDB, "the database\n")
	(&repo{t, r.home}).write(orcaDB+"-wal", "its log\n")
	return r
}

func (r *orcaRig) settings(t *testing.T, text string) {
	(&repo{t, r.config}).write("koryph/tiers.toml", text)
}

// standIn makes name in the rig's PATH a sh script of builtins that appends its arguments to "$0.args", one call to a
// line, prints out and exits with status.
func (r *orcaRig) standIn(t *testing.T, name, out string, status int) {
	script := "#!/bin/sh\n{ printf '%s\\0' \"$@\"; echo; } >>\"$0.args\"\nprintf '%s' '" +
		strings.ReplaceAll(out, "'", `'\''`) + "'\nexit " + strconv.Itoa(status) + "\n"
	if err := os.WriteFile(filepath.Join(r.bin, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

// calls are the argument lists name was run with since the last doctor run began.
func (r *orcaRig) calls(name string) [][]string {
	b, _ := os.ReadFile(filepath.Join(r.bin, name+".args"))
	var calls [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		if line != "" {
			calls = append(calls, strings.Split(strings.TrimSuffix(line, "\x00"), "\x00"))
		}
	}
	return calls
}

// status is orca's output: a status whose runtime holds version (the repository's minimum when empty) and state, and
// the repository list repos.
func (r *orcaRig) status(version, state, repos string) string {
	if version == "" {
		version = orcaMinimum
	}
	return `{"result":{"runtime":{"appVersion":"` + version + `","state":"` + state + `"},"repos":[` + repos + `]}}`
}

// listed is the clone's entry in Orca's repository list with its visibility, none when empty.
func (r *orcaRig) listed(visibility string) string {
	entry := `{"id":"r7","path":"` + r.clone + `"`
	if visibility != "" {
		entry += `,"externalWorktreeVisibility":"` + visibility + `"`
	}
	return `{"id":"r1","path":"/elsewhere"},` + entry + "}"
}

// doctor runs koryph doctor in dir, the clone when empty, with the rig's environment and env, after forgetting the
// stand-ins' calls, and returns its output.
func (r *orcaRig) doctor(t *testing.T, dir string, env ...string) string {
	for _, n := range []string{"orca", "sqlite3", "ps"} {
		_ = os.Remove(filepath.Join(r.bin, n+".args"))
	}
	run := r.c
	if dir != "" {
		run = &repo{t, dir}
	}
	out, _ := run.try(append([]string{"HOME=" + r.home, "XDG_CONFIG_HOME=" + r.config, "TMPDIR=" + r.tmp,
		"PATH=" + r.bin}, append(env, "koryph", "doctor")...)...)
	return out
}

// has fails t unless out holds a whole line matching each pattern.
func has(t *testing.T, out string, patterns ...string) {
	t.Helper()
	for _, p := range patterns {
		if !regexp.MustCompile(`(?m)^` + p + `$`).MatchString(out) {
			t.Errorf("no line /%s/ in doctor's output:\n%s", p, out)
		}
	}
}

// untouched snapshots the rig's home folder and returns the check of what every run leaves: the home folder as it
// was, an empty TMPDIR, and sqlite3 given a path outside the home folder.
func (r *orcaRig) untouched(t *testing.T) func(*testing.T) {
	home := &repo{t, r.home}
	tree := home.state(".")
	return func(t *testing.T) {
		if now := home.state("."); now != tree {
			t.Errorf("the home folder changed:\n%s\n%s", tree, now)
		}
		if left, _ := os.ReadDir(r.tmp); len(left) > 0 {
			t.Errorf("TMPDIR holds %v", left)
		}
		for _, call := range r.calls("sqlite3") {
			if len(call) != 4 || call[0] != "-init" || call[1] != os.DevNull || strings.HasPrefix(call[2], r.home) ||
				!strings.HasPrefix(call[2], r.tmp) {
				t.Errorf("sqlite3 got %q", call)
			}
		}
	}
}

// orcaMinimum is the minimum the repository's range file names, and orcaMinimumErr why that file was not read.
var orcaMinimum, orcaMinimumErr = func() (string, error) {
	var r struct{ Minimum string }
	_, err := toml.DecodeFile("../doctor/orca-versions.toml", &r)
	return r.Minimum, err
}()

// orcaPatch is the minimum with by added to its patch number.
func orcaPatch(by int) string {
	numbers := strings.Split(orcaMinimum, ".")
	patch, _ := strconv.Atoi(numbers[2])
	return numbers[0] + "." + numbers[1] + "." + strconv.Itoa(patch+by)
}

// orcaPayload is a settings document that passes, with keys doctor does not print.
const orcaPayload = `{"agentPermissionDefault":"own","agentPermissionOverrides":{"grok":"own","claude":"ask"},` +
	`"telemetry":{"optedIn":false,"installId":"id-7f3a"},"automaticUpdates":false,` +
	`"orchestrationCoordinatorApprovalsEnabled":true,"theme":"solarized"}`

func TestOrcaOff(t *testing.T) {
	r := newOrcaRig(t)
	for _, text := range []string{"", "[orca]\nenabled = false\n"} {
		r.settings(t, text)
		t.Run("with "+strconv.Quote(text)+" no line names orca and no stand-in runs", func(t *testing.T) {
			if out := r.doctor(t, ""); regexp.MustCompile(`(?m)^\S+ +orca`).MatchString(out) {
				t.Errorf("doctor:\n%s", out)
			}
			for _, n := range []string{"orca", "sqlite3", "ps"} {
				if calls := r.calls(n); calls != nil {
					t.Errorf("%s ran: %q", n, calls)
				}
			}
		})
	}
	for _, text := range []string{"", "harnesses = [\"orca\"]\n"} {
		r.settings(t, text+"[orca]\nenabled = true\nother = 1\n")
		t.Run("[orca] with another key is refused, naming it, with "+strconv.Quote(text), func(t *testing.T) {
			has(t, r.doctor(t, ""), `FAIL  harnesses: refused to use .*: it has keys koryph does not read: orca\.other\..*`)
		})
	}
}

func TestOrcaVersion(t *testing.T) {
	r := newOrcaRig(t)
	minimum := regexp.QuoteMeta(orcaMinimum)
	c := r.c
	snapshot := func() string {
		return c.state(".git/config", ".git/index", ".git/hooks", ".koryph") +
			c.ok(t, "--no-optional-locks", "status", "--porcelain") + c.ok(t, "for-each-ref")
	}
	before := snapshot()
	t.Run("at the minimum, with no harness listed, every Orca line is ok", func(t *testing.T) {
		out := r.doctor(t, "")
		has(
			t,
			out,
			"ok    orca: "+minimum+", minimum "+minimum+"; runtime ready",
			"ok    orca:settings: .*",
			"ok    orca:processes",
			"ok    orca:clone: .* is listed, with the worktrees git made shown",
			"installation OK: a refusal is policy, not breakage",
		)
		if calls := r.calls("orca"); len(calls) != 2 || strings.Join(calls[0], " ") != "status --json" ||
			strings.Join(calls[1], " ") != "repo list --json" {
			t.Errorf("orca ran: %q", calls)
		}
	})
	t.Run("doctor changed no file, index, ref or git config of the clone", func(t *testing.T) {
		if after := snapshot(); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})
	above, below := orcaPatch(1), orcaPatch(-1)
	r.standIn(t, "orca", r.status(above, "ready", r.listed("show")), 0)
	t.Run("one patch above the minimum is ok", func(t *testing.T) {
		has(t, r.doctor(t, ""), "ok    orca: "+regexp.QuoteMeta(above)+", minimum "+minimum+"; runtime ready")
	})
	r.standIn(t, "orca", r.status(below, "ready", r.listed("show")), 0)
	t.Run("one patch below the minimum is FAIL and names both", func(t *testing.T) {
		has(t, r.doctor(t, ""), "FAIL  orca: "+regexp.QuoteMeta(below)+", minimum "+minimum+
			`; runtime ready: Orca is below the minimum\. Next: install an Orca within the range \(you\)`)
	})
	r.standIn(t, "orca", r.status("", "stopped", r.listed("show")), 0)
	t.Run("a runtime that is not ready is FAIL, names starting Orca, and skips the clone", func(t *testing.T) {
		has(t, r.doctor(t, ""), "FAIL  orca: "+minimum+", minimum "+minimum+
			`; runtime stopped: Orca's runtime is not ready\. Next: start Orca \(you\)`,
			"skip  orca:clone: Orca's runtime is not ready")
		if calls := r.calls("orca"); len(calls) != 1 {
			t.Errorf("orca ran: %q", calls)
		}
	})
	r.standIn(t, "orca", r.status("", "ready", r.listed("show")), 3)
	t.Run("a status that fails, though it prints ready, is FAIL and skips the clone", func(t *testing.T) {
		has(t, r.doctor(t, ""), `FAIL  orca: orca status --json gave no status \(exit status 3\)\. Next: start Orca \(you\)`,
			"skip  orca:clone: Orca's runtime is not ready")
		if calls := r.calls("orca"); len(calls) != 1 {
			t.Errorf("orca ran: %q", calls)
		}
	})
	_ = os.Remove(filepath.Join(r.bin, "orca"))
	t.Run("without orca on PATH it is FAIL and names installing Orca or turning it off", func(t *testing.T) {
		has(t, r.doctor(t, ""), `FAIL  orca: orca is not on PATH\. Next: install Orca and launch it once, `+
			`or turn orca\.enabled off in `+regexp.QuoteMeta(r.file)+` \(you\)`, "skip  orca:clone: .*")
		if _, err := os.Stat(filepath.Join(r.bin, "orca.args")); err == nil {
			t.Error("orca ran")
		}
	})
}

func TestOrcaClone(t *testing.T) {
	r := newOrcaRig(t)
	clone := regexp.QuoteMeta(r.clone)
	r.standIn(t, "orca", r.status("", "ready", `{"id":"r1","path":"/elsewhere"}`), 0)
	t.Run("a list without the clone is warn naming repo add", func(t *testing.T) {
		has(t, r.doctor(t, ""), "warn  orca:clone: Orca does not list "+clone+"; to list it: orca repo add --path "+
			clone+" --json")
	})
	for _, v := range []string{"hide", ""} {
		r.standIn(t, "orca", r.status("", "ready", r.listed(v)), 0)
		t.Run("the clone listed with visibility '"+v+"' is warn naming repo set and its id", func(t *testing.T) {
			has(t, r.doctor(t, ""), "warn  orca:clone: Orca hides the worktrees git made in "+clone+
				"; to show them: orca repo set --repo id:r7 --external-worktree-visibility show")
		})
	}
	r.standIn(t, "orca", r.status("", "ready", r.listed("show")), 0)
	w := &repo{t, filepath.Join(t.TempDir(), "wt")}
	r.c.git("worktree", "add", "-q", "--detach", w.dir)
	w.git("koryph", "enter")
	t.Run("at show it is ok, also in a linked worktree", func(t *testing.T) {
		has(t, r.doctor(t, w.dir), "ok    orca:clone: "+clone+" is listed, with the worktrees git made shown")
	})
	r.c.onMain("koryph.toml", "[[doctor.skip]]\ncheck = \"orca\"\nreason = \"testing\"\n")
	t.Run("with orca skipped by [[doctor.skip]] the status is read once and the clone's line printed", func(t *testing.T) {
		has(t, r.doctor(t, ""), "skip  orca: testing", "ok    orca:clone: .*")
		if calls := r.calls("orca"); len(calls) != 2 || calls[0][0] != "status" {
			t.Errorf("orca ran: %q", calls)
		}
	})
}

func TestOrcaSettings(t *testing.T) {
	r := newOrcaRig(t)
	after := r.untouched(t)
	keys := `agentPermissionDefault="own" agentPermissionOverrides={"claude":"ask","grok":"own"} ` +
		`telemetry.optedIn=false automaticUpdates=false artifactSharingEnabled=missing ` +
		`orchestrationCoordinatorApprovalsEnabled=true`
	t.Run("the line holds the six keys and no other part of the document", func(t *testing.T) {
		out := r.doctor(t, "")
		has(t, out, "ok    orca:settings: "+regexp.QuoteMeta(keys))
		for _, other := range []string{"installId", "id-7f3a", "theme", "solarized"} {
			if strings.Contains(out, other) {
				t.Errorf("doctor printed %s:\n%s", other, out)
			}
		}
		if len(r.calls("sqlite3")) != 1 {
			t.Errorf("sqlite3 ran: %q", r.calls("sqlite3"))
		}
		after(t)
	})
	set := func(from, to string) string { return strings.Replace(orcaPayload, from, to, 1) }
	overrides := `{"grok":"own","claude":"ask"}`
	above := orcaPatch(1)
	r.standIn(t, "orca", r.status(above, "ready", r.listed("show")), 0)
	on := ` on Orca ` + regexp.QuoteMeta(above)
	// Each case's line is FAIL with why, Orca's version and a next step, or ok or warn ending in why.
	for _, c := range []struct{ name, payload, label, why string }{
		{"full-access as the default", set(`"own",`, `"full-access",`), "FAIL", `agentPermissionDefault is full-access`},
		{"claude at full-access", set(`"claude":"ask"`, `"claude":"full-access"`), "FAIL", `claude is at full-access`},
		{"codex at full-access", set(`"claude":"ask"`, `"codex":"full-access"`), "FAIL", `codex is at full-access`},
		{"grok at full-access", set(`"grok":"own"`, `"grok":"full-access"`), "FAIL", `grok is at full-access`},
		{"another agent at full-access", set(`"grok":"own"`, `"gemini":"full-access"`), "warn", `gemini is at full-access`},
		{"telemetry on", set(`"optedIn":false`, `"optedIn":true`), "warn", `telemetry\.optedIn is on`},
		{"artifact sharing on", set(`"theme"`, `"artifactSharingEnabled":true,"theme"`), "warn",
			`artifactSharingEnabled is on`},
		{"automatic updates on", set(`"automaticUpdates":false`, `"automaticUpdates":true`), "ok",
			`automaticUpdates=true artifactSharingEnabled=missing orchestrationCoordinatorApprovalsEnabled=true`},
		{"a warning beside a failure",
			strings.Replace(set(`"optedIn":false`, `"optedIn":true`), `"claude":"ask"`, `"claude":"full-access"`, 1),
			"FAIL", `; telemetry\.optedIn is on; claude is at full-access`},
		{"no row", "", "FAIL", ` holds no settings document`},
		{"text that is no JSON", "not json", "FAIL", ` holds no settings document`},
		{"the default missing", set(`"agentPermissionDefault":"own",`, ``), "FAIL", `agentPermissionDefault is no string`},
		{"the default null", set(`"own",`, `null,`), "FAIL", `agentPermissionDefault is no string`},
		{"the default a number", set(`"own",`, `3,`), "FAIL", `agentPermissionDefault is no string`},
		{"the default no choice koryph knows", set(`"own",`, `"always",`), "FAIL",
			`agentPermissionDefault is no choice koryph knows`},
		{"the default a number beside an approvals mismatch",
			strings.Replace(set(`"own",`, `3,`), `ApprovalsEnabled":true`, `ApprovalsEnabled":false`, 1), "FAIL",
			`agentPermissionDefault is no string; orchestrationCoordinatorApprovalsEnabled differs from ` +
				`orca\.supervisor_approves \(true\)`},
		{"the overrides missing", set(`"agentPermissionOverrides":`+overrides+`,`, ``), "FAIL",
			`agentPermissionOverrides is no object`},
		{"the overrides null", set(overrides, `null`), "FAIL", `agentPermissionOverrides is no object`},
		{"the overrides a string", set(overrides, `"own"`), "FAIL", `agentPermissionOverrides is no object`},
		{"an override no string", set(`"claude":"ask"`, `"claude":1`), "FAIL", `the override of claude is no string`},
	} {
		r.standIn(t, "sqlite3", c.payload, 0)
		t.Run(c.name, func(t *testing.T) {
			out := r.doctor(t, "")
			if c.label == "FAIL" {
				has(t, out, `FAIL  orca:settings: .*`+c.why+on+`\. Next: .*`)
				if regexp.MustCompile(`(?m)^ok    orca:settings`).MatchString(out) {
					t.Errorf("doctor:\n%s", out)
				}
			} else {
				has(t, out, c.label+` +orca:settings: .*`+c.why)
			}
			after(t)
		})
	}
	r.standIn(t, "sqlite3", orcaPayload, 0)
	_ = os.Remove(filepath.Join(r.bin, "sqlite3"))
	t.Run("no sqlite3 on PATH", func(t *testing.T) {
		has(t, r.doctor(t, ""), `FAIL  orca:settings: sqlite3 cannot read a copy of .*`+on+`\. Next: enter the dev shell, `+
			`which has sqlite3 \(you\)`)
		if calls := r.calls("sqlite3"); calls != nil {
			t.Errorf("sqlite3 ran: %q", calls)
		}
		after(t)
	})
	r.standIn(t, "sqlite3", orcaPayload, 0)
	_ = os.Rename(filepath.Join(r.home, orcaDB), filepath.Join(r.home, "db"))
	after = r.untouched(t)
	t.Run("no database", func(t *testing.T) {
		has(t, r.doctor(t, ""), `FAIL  orca:settings: Orca's settings cannot be read \(.*\)`+on+`\. Next: launch Orca once, `+
			`or turn orca\.enabled off in `+regexp.QuoteMeta(r.file)+` \(you\)`)
		if calls := r.calls("sqlite3"); calls != nil {
			t.Errorf("sqlite3 ran: %q", calls)
		}
		after(t)
	})

	// The dev shell's own sqlite3 reads a database whose update is only in its -wal.
	_ = os.Remove(filepath.Join(r.home, "db"))
	_ = os.Remove(filepath.Join(r.home, orcaDB+"-wal"))
	_ = os.Remove(filepath.Join(r.bin, "sqlite3"))
	if err := os.Symlink(r.sqlite, filepath.Join(r.bin, "sqlite3")); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(r.home, orcaDB)
	cmd := exec.Command(r.sqlite, db)
	cmd.Env = append(os.Environ(), "HOME="+t.TempDir())
	cmd.Stdin = strings.NewReader(".dbconfig no_ckpt_on_close on\nPRAGMA journal_mode=WAL;\n" +
		"CREATE TABLE profile_state_documents(domain TEXT PRIMARY KEY, payload TEXT);\n" +
		`INSERT INTO profile_state_documents VALUES('settings', '{"agentPermissionDefault":"own",` +
		`"agentPermissionOverrides":{}}');` + "\nPRAGMA wal_checkpoint(TRUNCATE);\n" +
		`UPDATE profile_state_documents SET payload = '{"agentPermissionDefault":"full-access",` +
		`"agentPermissionOverrides":{},"orchestrationCoordinatorApprovalsEnabled":true}';` + "\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	_ = os.Remove(db + "-shm")
	file, _ := os.ReadFile(db)
	wal, _ := os.ReadFile(db + "-wal")
	if !strings.Contains(string(file), `"own"`) || strings.Contains(string(file), "full-access") ||
		!strings.Contains(string(wal), "full-access") {
		t.Fatal("the database does not hold own with full-access only in its -wal")
	}
	// A startup file in the run's XDG_CONFIG_HOME that writes a marker whenever sqlite3 reads it; the control shows
	// that it does.
	marker := filepath.Join(t.TempDir(), "marker.db")
	(&repo{t, r.config}).write("sqlite3/sqliterc", "ATTACH '"+marker+"' AS m;\nCREATE TABLE m.t(x);\n")
	control := exec.Command(r.sqlite, ":memory:", "select 1")
	control.Env = append(os.Environ(), "HOME="+r.home, "XDG_CONFIG_HOME="+r.config)
	if out, err := control.CombinedOutput(); err != nil || os.Remove(marker) != nil {
		t.Fatalf("the startup file wrote no marker (%v): %s", err, out)
	}
	after = r.untouched(t)
	t.Run("the real sqlite3 reads the update in the -wal and leaves both files as they were", func(t *testing.T) {
		has(t, r.doctor(t, ""), `FAIL  orca:settings: agentPermissionDefault="full-access" .*; `+
			`agentPermissionDefault is full-access`+on+`\. Next: .*`)
		if _, err := os.Stat(db + "-shm"); err == nil {
			t.Error("a -shm is beside the database")
		}
		if _, err := os.Stat(marker); err == nil {
			t.Error("sqlite3 ran the user's startup file")
		}
		after(t)
	})
}

func TestOrcaProcesses(t *testing.T) {
	r := newOrcaRig(t)
	// The spellings of the approved plan's table, kept apart from the code's own.
	spellings := map[string][]string{
		"claude": {"--dangerously-skip-permissions", "--permission-mode bypassPermissions",
			"--permission-mode=bypassPermissions"},
		"codex": {"--dangerously-bypass-approvals-and-sandbox", "--yolo", "--sandbox danger-full-access",
			"--sandbox=danger-full-access", "-s danger-full-access", "-s=danger-full-access", "-sdanger-full-access"},
		"grok": {"--always-approve", "--yolo", "--dangerously-skip-permissions", "--permission-mode bypassPermissions",
			"--permission-mode=bypassPermissions", "--sandbox off", "--sandbox=off", "--sandbox none", "--sandbox=none"},
	}
	for _, h := range slices.Sorted(maps.Keys(spellings)) {
		for _, s := range spellings[h] {
			r.standIn(t, "ps", "    1 /sbin/init\n 4242 /opt/bin/"+h+" --model m "+s+" -p secret-prompt\n", 0)
			t.Run(h+" carrying "+s+" is FAIL naming the process", func(t *testing.T) {
				out := r.doctor(t, "")
				has(t, out, `FAIL  orca:processes: process 4242 \(`+h+`\) carries `+regexp.QuoteMeta(s)+`\. Next: .*`)
				if strings.Contains(out, "secret-prompt") {
					t.Errorf("doctor printed another argument:\n%s", out)
				}
			})
		}
	}
	r.standIn(t, "ps", "   10 /usr/bin/codex --sandbox read-only\n   11 grok --sandbox enabled\n"+
		"   12 /x/claude --permission-mode acceptEdits\n   13 /usr/bin/vim --dangerously-skip-permissions\n"+
		"   14 claude -p never pass--dangerously-skip-permissions or-the --yolo-flag\n", 0)
	t.Run("harnesses without a bypass flag pass", func(t *testing.T) {
		has(t, r.doctor(t, ""), "ok    orca:processes")
		if calls := r.calls("ps"); len(calls) != 1 || strings.Join(calls[0], " ") != "-A -ww -o pid= -o args=" {
			t.Errorf("ps ran: %q", calls)
		}
	})
	r.standIn(t, "ps", "", 1)
	t.Run("ps failing is FAIL", func(t *testing.T) {
		has(t, r.doctor(t, ""), `FAIL  orca:processes: ps failed \(exit status 1\)\. Next: .*`)
	})
}

func TestOrcaSupervisorApproves(t *testing.T) {
	r := newOrcaRig(t)
	above := orcaPatch(1)
	r.standIn(t, "orca", r.status(above, "ready", r.listed("show")), 0)
	set := func(v string) string {
		return strings.Replace(orcaPayload, `"orchestrationCoordinatorApprovalsEnabled":true,`, v, 1)
	}
	differs := `FAIL  orca:settings: .*; orchestrationCoordinatorApprovalsEnabled differs from orca\.supervisor_approves `
	fix := func(orca, koryph string) string {
		next := ` on Orca ` + regexp.QuoteMeta(
			above,
		) + `\. Next: turn ` + orca + ` Let coordinators approve worker permission prompts in Orca's settings`
		if koryph != "" {
			next += `, or set orca\.supervisor_approves = ` + koryph + ` in ` + regexp.QuoteMeta(r.file)
		}
		return next + ` \(you\)`
	}
	for _, c := range []struct{ name, key, payload, want string }{
		{"the key absent reads as on and agrees with Orca's on", "", orcaPayload,
			`ok    orca:settings: .*orchestrationCoordinatorApprovalsEnabled=true`},
		{"on agrees with Orca's on", "supervisor_approves = true\n", orcaPayload,
			`ok    orca:settings: .*orchestrationCoordinatorApprovalsEnabled=true`},
		{"off agrees with Orca's off", "supervisor_approves = false\n",
			set(`"orchestrationCoordinatorApprovalsEnabled":false,`),
			`ok    orca:settings: .*orchestrationCoordinatorApprovalsEnabled=false`},
		{"off disagrees with Orca's on", "supervisor_approves = false\n", orcaPayload,
			differs + `\(false\)` + fix("off", "true")},
		{"the key absent disagrees with Orca's off", "", set(`"orchestrationCoordinatorApprovalsEnabled":false,`),
			differs + `\(true\)` + fix("on", "false")},
		{"Orca's key missing names only Orca's fix", "", set(``), differs + `\(true\)` + fix("on", "")},
		{"Orca's key no boolean names only Orca's fix", "supervisor_approves = false\n",
			set(`"orchestrationCoordinatorApprovalsEnabled":"off",`), differs + `\(false\)` + fix("off", "")},
		{"a key that is no boolean is refused", "supervisor_approves = \"yes\"\n", orcaPayload,
			`FAIL  harnesses: .*does not parse.*`},
	} {
		r.settings(t, "[orca]\nenabled = true\n"+c.key)
		r.standIn(t, "sqlite3", c.payload, 0)
		t.Run(c.name, func(t *testing.T) { has(t, r.doctor(t, ""), c.want) })
	}
}

// orcaRuntimeFile is where Orca's runtime names its socket and token, under the home folder.
const orcaRuntimeFile = "Library/Application Support/Orca/orca-runtime.json"

// runtime is a fake Orca runtime: it writes the runtime file under the rig's home, then answers each connection's one
// request line with the next of replies, %s replaced by the request's id and nothing for an empty one, and closes it.
// Just before the last answer it puts the stand-in sqlite3.last, when there is one, in sqlite3's place.
// The function it returns gives the request lines received so far.
func (r *orcaRig) runtime(t *testing.T, replies ...string) func() []string {
	// macOS caps a socket's path at 104 bytes, which t.TempDir() can pass.
	dir, err := os.MkdirTemp("", "o")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "s.sock")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	(&repo{t, r.home}).write(orcaRuntimeFile, `{"runtimeId":"rt-1","transports":[{"kind":"unix","endpoint":"`+sock+
		`"},{"kind":"websocket","endpoint":"ws://127.0.0.1:1"}],"authToken":"test-token"}`)
	// A fixed past time lets the snapshot catch setup touching the file within the clock's tick.
	if past := time.Unix(1e9, 0); os.Chtimes(filepath.Join(r.home, orcaRuntimeFile), past, past) != nil {
		t.Fatal(orcaRuntimeFile)
	}
	var mu sync.Mutex
	var lines []string
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			s := bufio.NewScanner(conn)
			s.Buffer(nil, 1<<20)
			if s.Scan() {
				var request struct{ ID string }
				_ = json.Unmarshal(s.Bytes(), &request)
				mu.Lock()
				lines = append(lines, s.Text())
				reply := ""
				if len(lines) <= len(replies) {
					reply = replies[len(lines)-1]
				}
				last := len(lines) == len(replies)
				mu.Unlock()
				if last {
					_ = os.Rename(filepath.Join(r.bin, "sqlite3.last"), filepath.Join(r.bin, "sqlite3"))
				}
				if reply != "" {
					_, _ = conn.Write([]byte(strings.ReplaceAll(reply, "%s", request.ID) + "\n"))
				}
			}
			_ = conn.Close()
		}
	}()
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(lines)
	}
}

// launch is a settings.getAgentLaunch answer with the agent permission default def and the overrides, the inside of
// a JSON object, beside a key koryph ignores.
func launch(def, overrides string) string {
	return `{"id":"%s","ok":true,"result":{"settings":{"permissionMode":"mixed","agentPermission":{"default":"` + def +
		`","overrides":{` + overrides + `}}}},"_meta":{"runtimeId":"rt-1"}}`
}

// stored is the settings document of a store with the agent permissions of answer, one of the runtime's.
func stored(answer string) string {
	var a struct {
		Result struct {
			Settings struct {
				AgentPermission struct{ Default, Overrides json.RawMessage }
			}
		}
	}
	_ = json.Unmarshal([]byte(answer), &a)
	p := a.Result.Settings.AgentPermission
	return `{"agentPermissionDefault":` + string(p.Default) + `,"agentPermissionOverrides":` + string(p.Overrides) +
		`,"orchestrationCoordinatorApprovalsEnabled":true}`
}

func TestOrcaConfigure(t *testing.T) {
	r := newOrcaRig(t)
	below := orcaPatch(-1)
	read := `{"id":"ID","authToken":"test-token","method":"settings.getAgentLaunch"}`
	change := func(agent string) string {
		if agent != "" {
			agent = `"agent":"` + agent + `",`
		}
		return `{"id":"ID","authToken":"test-token","method":"settings.mutateAgentLaunch","params":{` + agent +
			`"choice":"own","type":"permission"}}`
	}
	refusedVersion := func(why string) string {
		return "koryph setup: refused to set Orca's settings: " + why +
			". Next: run koryph doctor, and set in Orca's settings what it names (owner)"
	}
	refused := func(why string) string { return refusedVersion(why + " on Orca " + orcaMinimum) }
	unreachable := "koryph setup: refused to set Orca's settings: Orca's runtime cannot be reached (…) " +
		"on Orca " + orcaMinimum + ". Next: start Orca, then run koryph setup again (owner)"
	all := `"claude":"full-access","codex":"full-access","cursor":"full-access","grok":"full-access"`
	changed := "Orca's agentPermissionDefault: full-access -> own"
	// Each row's output after the hooks line is want, a line at a time, … standing for any text. Orca's store holds
	// first until the runtime's last answer and last from then on, by default what its first and last answers say.
	// A refusal comes after reads reads of the store; a success always takes two.
	for _, c := range []struct {
		name, settings, version, status string
		off, noRuntime                  bool
		replies                         []string
		first, last                     string
		code, reads                     int
		want, requests                  []string
	}{
		{name: "enabled off", settings: "enabled = false\n", off: true},
		{name: "configure off", settings: "enabled = true\nconfigure = false\n", off: true},
		{name: "the default, claude, codex and grok at full-access, cursor too", version: orcaPatch(1), replies: []string{
			launch("full-access", all),
			launch("own", all),
			launch("own", strings.Replace(all, `"claude":"full-access"`, `"claude":"own"`, 1)),
			launch("own", `"claude":"own","codex":"own","cursor":"full-access","grok":"full-access"`),
			launch("own", `"claude":"own","codex":"own","cursor":"full-access","grok":"own"`),
		}, want: []string{
			changed,
			"Orca's agentPermissionOverrides.claude: full-access -> own",
			"Orca's agentPermissionOverrides.codex: full-access -> own",
			"Orca's agentPermissionOverrides.grok: full-access -> own",
		}, requests: []string{read, change(""), change("claude"), change("codex"), change("grok")}},
		{name: "nothing koryph moves at full-access",
			replies:  []string{launch("ask", `"grok":"own","cursor":"full-access"`)},
			requests: []string{read}},
		{name: "Orca's approvals switch differs", settings: "enabled = true\nsupervisor_approves = false\n",
			replies: []string{launch("ask", "")}, want: []string{"Orca's orchestrationCoordinatorApprovalsEnabled: " +
				"turn off Let coordinators approve worker permission prompts in Orca's settings, " +
				"as orca.supervisor_approves is false; no call of Orca's runtime sets it"}, requests: []string{read}},
		{name: "one patch below the minimum", version: below, replies: []string{launch("ask", "")},
			code: 3, want: []string{refusedVersion(below + ", minimum " + orcaMinimum +
				"; runtime ready: Orca is below the minimum")}},
		{name: "the minimum followed by a dash", version: orcaMinimum + "-", replies: []string{launch("ask", "")},
			code: 3, want: []string{refusedVersion(orcaMinimum + "-, minimum " + orcaMinimum +
				"; runtime ready: Orca's version is not a version")}},
		{name: "a stopped runtime, with no version",
			status:  `{"result":{"runtime":{"appVersion":"","state":"stopped"},"repos":[]}}`,
			replies: []string{launch("ask", "")}, code: 3,
			want: []string{"koryph setup: refused to set Orca's settings: Orca's runtime cannot be reached " +
				"(runtime stopped). Next: start Orca, then run koryph setup again (owner)"}},
		{name: "a status whose runtime is no object", status: `{"result":{"runtime":"x"}}`,
			replies: []string{launch("ask", "")}, code: 3,
			want: []string{"koryph setup: refused to set Orca's settings: Orca's runtime cannot be reached " +
				"(json: cannot unmarshal string into Go struct field .result.runtime of type doctor.orcaStatus). " +
				"Next: start Orca, then run koryph setup again (owner)"}},
		{name: "no runtime file", noRuntime: true, code: 3, want: []string{unreachable}},
		{name: "an answer with no agent permissions",
			replies: []string{`{"id":"%s","ok":true,"result":{"settings":{}}}`}, code: 3,
			want:     []string{refused("Orca's runtime answered settings.getAgentLaunch with no agent permissions")},
			requests: []string{read}},
		{name: "an answer with a default and no overrides",
			replies: []string{`{"id":"%s","ok":true,"result":{"settings":{"agentPermission":{"default":"own"}}}}`}, code: 3,
			want:     []string{refused("Orca's runtime answered settings.getAgentLaunch with no agentPermissionOverrides")},
			requests: []string{read}},
		{name: "an answer with an unknown choice", replies: []string{launch("own", `"codex":"always"`)}, code: 3,
			want: []string{refused("Orca's runtime answered settings.getAgentLaunch with " +
				"codex at no choice koryph knows")},
			requests: []string{read}},
		{name: "a store that differs from the runtime before any change",
			replies: []string{launch("full-access", ""), launch("own", "")}, first: stored(launch("own", "")),
			code: 3, reads: 1, want: []string{refused("Orca's store and its runtime differ on the agent permissions")},
			requests: []string{read}},
		{name: "a change the store never shows",
			replies: []string{launch("full-access", ""), launch("own", "")}, last: stored(launch("full-access", "")),
			code: 3, reads: 2,
			want:     []string{changed, refused("Orca's store and its runtime differ on the agent permissions")},
			requests: []string{read, change("")}},
		{name: "a store that cannot be read after the change",
			replies: []string{launch("full-access", ""), launch("own", "")}, last: "not json", code: 3, reads: 2,
			want: []string{changed, refused("… holds no settings document")}, requests: []string{read, change("")}},
		{name: "a change whose answer does not show it",
			replies: []string{launch("full-access", ""), launch("full-access", "")}, code: 3, reads: 1,
			want: []string{refused("Orca's runtime answered settings.mutateAgentLaunch with agentPermissionDefault not own " +
				"or another permission changed")},
			requests: []string{read, change("")}},
		{name: "a change whose answer shows another agent at full-access", replies: []string{
			launch("own", `"claude":"full-access","codex":"own"`), launch("own", `"claude":"own","codex":"full-access"`),
		}, code: 3, reads: 1, want: []string{refused("Orca's runtime answered settings.mutateAgentLaunch with " +
			"agentPermissionOverrides.claude not own or another permission changed")},
			requests: []string{read, change("claude")}},
		{name: "a change refused with the token in Orca's error", replies: []string{
			launch("full-access", ""),
			`{"id":"%s","ok":false,"error":{"code":"runtime_error test-token","message":"Bad token test-token"}}`,
		}, code: 3, reads: 1, want: []string{refused("Orca's runtime refused settings.mutateAgentLaunch")},
			requests: []string{read, change("")}},
		{name: "an answer to another request", replies: []string{strings.Replace(launch("ask", ""), "%s", "x", 1)},
			code: 3, want: []string{refused("Orca's runtime answered settings.getAgentLaunch for another request")},
			requests: []string{read}},
		{name: "an answer cut off", replies: []string{"{"}, code: 3,
			want:     []string{refused("Orca's runtime gave no answer to settings.getAgentLaunch (…)")},
			requests: []string{read}},
		{name: "no answer", replies: []string{""}, code: 3,
			want:     []string{refused("Orca's runtime gave no answer to settings.getAgentLaunch (EOF)")},
			requests: []string{read}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r.settings(t, "[orca]\n"+cmp.Or(c.settings, "enabled = true\n"))
			r.standIn(t, "orca", cmp.Or(c.status, r.status(c.version, "ready", "")), 0)
			if len(c.replies) > 0 {
				r.standIn(t, "sqlite3", cmp.Or(c.first, stored(c.replies[0])), 0)
				r.standIn(t, "sqlite3.last", cmp.Or(c.last, stored(c.replies[len(c.replies)-1])), 0)
			}
			received := func() []string { return nil }
			if c.noRuntime {
				if err := os.Remove(filepath.Join(r.home, orcaRuntimeFile)); err != nil && !errors.Is(err, os.ErrNotExist) {
					t.Fatal(err)
				}
			} else {
				received = r.runtime(t, c.replies...)
			}
			after := r.untouched(t)
			for _, n := range []string{"orca", "sqlite3"} {
				_ = os.Remove(filepath.Join(r.bin, n+".args"))
			}
			out, err := r.c.try("HOME="+r.home, "XDG_CONFIG_HOME="+r.config, "TMPDIR="+r.tmp, "PATH="+r.bin,
				"koryph", "setup")
			code := 0
			if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
				code = exit.ExitCode()
			}
			if code != c.code {
				t.Errorf("setup exited %d:\n%s", code, out)
			}
			want := "hooks already installed: " + regexp.QuoteMeta(filepath.Join(r.clone, ".git/hooks")) + "\n"
			for _, line := range c.want {
				want += strings.ReplaceAll(regexp.QuoteMeta(line), "…", ".*") + "\n"
			}
			if !regexp.MustCompile(`^` + want + `$`).MatchString(out) {
				t.Errorf("setup printed:\n%s\nwanted:\n%s", out, want)
			}
			if strings.Contains(out, "test-token") {
				t.Errorf("setup printed the token:\n%s", out)
			}
			var requests []string
			for _, line := range received() {
				requests = append(requests, regexp.MustCompile(`^\{"id":"[^"]*"`).ReplaceAllString(line, `{"id":"ID"`))
			}
			if !slices.Equal(requests, c.requests) {
				t.Errorf("the runtime got:\n%s\nwanted:\n%s", strings.Join(requests, "\n"), strings.Join(c.requests, "\n"))
			}
			after(t)
			if ran := r.calls("orca") != nil; ran == c.off {
				t.Errorf("orca ran: %q", r.calls("orca"))
			}
			reads := c.reads
			if !c.off && c.code == 0 {
				reads = 2
			}
			if calls := r.calls("sqlite3"); len(calls) != reads {
				t.Errorf("sqlite3 ran %d times, want %d: %q", len(calls), reads, calls)
			}
		})
	}
}

// JSON's decoder names the type it decodes into, with its package, in the two refusals below.
func TestOrcaTypeNames(t *testing.T) {
	r := newOrcaRig(t)
	r.settings(t, "[orca]\nenabled = true\n")
	r.standIn(t, "orca", r.status("", "ready", ""), 0)
	for _, c := range []struct{ name, file, reply, want string }{
		{"a runtime file that is no object", "[]", "", "koryph setup: refused to set Orca's settings: " +
			"Orca's runtime cannot be reached (json: cannot unmarshal array into Go value of type " +
			"doctor.orcaRuntime) on Orca " + orcaMinimum + ". Next: start Orca, then run koryph setup again (owner)"},
		{"an answer whose result is no object", "", `{"id":"%s","ok":true,"result":"x"}`, "koryph setup: " +
			"refused to set Orca's settings: Orca's runtime gave no answer to settings.getAgentLaunch " +
			"(json: cannot unmarshal string into Go struct field .result of type doctor.launch) " +
			"on Orca " + orcaMinimum + ". Next: run koryph doctor, and set in Orca's settings what it names (owner)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r.runtime(t, c.reply)
			if c.file != "" {
				(&repo{t, r.home}).write(orcaRuntimeFile, c.file)
			}
			out, err := r.c.try("HOME="+r.home, "XDG_CONFIG_HOME="+r.config, "TMPDIR="+r.tmp, "PATH="+r.bin,
				"koryph", "setup")
			code := 0
			if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
				code = exit.ExitCode()
			}
			if code != 3 || !slices.Contains(strings.Split(out, "\n"), c.want) {
				t.Errorf("setup exited %d and printed:\n%s\nwanted exit 3 and the line:\n%s", code, out, c.want)
			}
		})
	}
}
