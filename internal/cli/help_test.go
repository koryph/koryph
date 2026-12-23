// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// helpEnvironment is the environment variables of koryph's that each command reads beside KORYPH_DEBUG, which every
// command reads, written here apart from the table so that a help naming the wrong ones fails.
var helpEnvironment = map[string][]string{
	"version":    nil,
	"hook":       nil,
	"approve":    {"PLAN_SIGNING_KEY", "HOME"},
	"review":     {"XDG_CONFIG_HOME", "HOME"},
	"merge":      {"CONFIRM", "OVERSIZE", "PLAN_SIGNING_KEY", "XDG_CONFIG_HOME", "HOME"},
	"rebase":     {"CONFIRM"},
	"diff":       nil,
	"status":     nil,
	"push":       {"CONFIRM"},
	"fmt":        nil,
	"lint":       nil,
	"doctor":     {"PLAN_SIGNING_KEY", "XDG_CONFIG_HOME", "HOME"},
	"setup":      {"XDG_CONFIG_HOME", "HOME"},
	"onboard":    {"CONFIRM", "PLAN_SIGNING_KEY", "HOME"},
	"enter":      nil,
	"role":       {"XDG_CONFIG_HOME", "HOME"},
	"brief":      {"XDG_CONFIG_HOME", "HOME"},
	"remote":     {"XDG_CONFIG_HOME", "XDG_CACHE_HOME", "HOME"},
	"job":        nil,
	"use":        nil,
	"hosts":      {"XDG_CONFIG_HOME", "HOME"},
	"host":       {"XDG_CONFIG_HOME", "XDG_CACHE_HOME", "HOME"},
	"release":    {"CONFIRM", "PLAN_SIGNING_KEY", "HOME"},
	"outdated":   nil,
	"upgrade":    nil,
	"skill":      nil,
	"stats":      nil,
	"help":       nil,
	"completion": nil,
}

// koryphEnvironment is every variable a help may name, each matched as a whole word.
var koryphEnvironment = []string{"CONFIRM", "OVERSIZE", "PLAN_SIGNING_KEY", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "HOME",
	"KORYPH_DEBUG"}

// AC14: each command's help, by koryph help and by -h, outside a repository.
func TestHelp(t *testing.T) {
	dir := t.TempDir()
	var names []string
	for _, c := range commandTable() {
		names = append(names, c.name)
	}
	for name := range helpEnvironment {
		if !slices.Contains(names, name) {
			t.Errorf("the test names %s, which the table does not hold", name)
		}
	}
	for _, c := range commandTable() {
		t.Run(c.name, func(t *testing.T) {
			want := c.helpText()
			for _, args := range [][]string{{"help", c.name}, {c.name, "-h"}} {
				out, errOut, code := stdoutOf(t, dir, "koryph", args...)
				if code != 0 || errOut != "" || out != want {
					t.Errorf("koryph %q: status %d, standard error %q, standard output\n%s\nwant\n%s",
						args, code, errOut, out, want)
				}
			}
			// The body is what follows the usage and flag lines: the operands, the variables and the statuses.
			body := want[len(c.usage())+len(c.flagLines()):]
			for _, line := range c.usageLines() {
				for _, operand := range regexp.MustCompile(`[A-Z][A-Z_]*`).FindAllString(line, -1) {
					if !regexp.MustCompile(`\b` + operand + `\b`).MatchString(body) {
						t.Errorf("the help does not name the operand %s:\n%s", operand, want)
					}
				}
			}
			reads, listed := helpEnvironment[c.name]
			if !listed {
				t.Fatalf("the test lists no environment for %s", c.name)
			}
			for _, v := range koryphEnvironment {
				named := regexp.MustCompile(`\b` + v + `\b`).MatchString(body)
				if named != (v == "KORYPH_DEBUG" || slices.Contains(reads, v)) {
					t.Errorf("the help names %s: %v, the command reads it: %v:\n%s", v, named, !named, want)
				}
			}
			if !regexp.MustCompile(`(?s)(^|\n)Exit status: .+\.\n$`).MatchString(body) {
				t.Errorf("the help does not end with its exit statuses:\n%s", want)
			}
		})
	}
}

// AC15: the list of commands with their summaries, and the words starting with - that are usage errors. koryph
// alone and a name that is no command print the list too, as rows of TestOperands.
func TestCommandList(t *testing.T) {
	dir, list := t.TempDir(), commandList()
	for _, c := range commandTable() {
		if !regexp.MustCompile(`(?m)^  ` + regexp.QuoteMeta(c.name) + ` +` + regexp.QuoteMeta(c.summary) + `$`).
			MatchString(list) {
			t.Errorf("the list has no line for %s with its summary %q:\n%s", c.name, c.summary, list)
		}
	}
	for _, row := range []struct {
		args        []string
		code        int
		out, errOut string
	}{
		{[]string{"help"}, 0, list, ""},
		{[]string{"help", "nosuch"}, 2, "", list},
	} {
		t.Run(fmt.Sprintf("koryph %q prints the list", row.args), func(t *testing.T) {
			if out, errOut, code := stdoutOf(t, dir, "koryph", row.args...); code != row.code || out != row.out ||
				errOut != row.errOut {
				t.Errorf("status %d, standard output\n%s\nstandard error\n%s\nwant status %d and\n%s",
					code, out, errOut, row.code, list)
			}
		})
	}
	for _, args := range [][]string{
		{"status", "--bogus"}, {"approve", "--dry-run"}, {"diff", "-"},
		{"review", "--", "p"}, {"version", "-x"}, {"job", "-x", "true"}, {"lint", "-h", "-x"},
	} {
		t.Run(strings.Join(args, " ")+" is a usage error", func(t *testing.T) {
			c, _ := findCommand(args[0])
			out, errOut, code := stdoutOf(t, dir, "koryph", args...)
			if code != 2 || out != "" || errOut != c.usage() {
				t.Errorf("status %d, standard output %q, standard error %q", code, out, errOut)
			}
		})
	}
}

// AC18: each shell's script offers the table's commands, and the project's plans where a command takes one.
func TestCompletion(t *testing.T) {
	project := newRepo(t)
	project.plan("alpha", "draft", false)
	project.plan("beta", "approved", true)
	// koryph status adds a note to the line of an approval that does not count.
	project.plan("gamma", "approved", false)
	outside, scripts := t.TempDir(), t.TempDir()
	var names []string
	for _, c := range commandTable() {
		names = append(names, c.name)
	}
	plans := []string{"alpha", "beta", "gamma"}
	cases := []struct {
		line          []string
		inside, alone []string
	}{
		{[]string{"koryph", ""}, names, names},
		{[]string{"koryph", "approve", ""}, plans, nil},
		{[]string{"koryph", "merge", ""}, plans, nil},
		{[]string{"koryph", "rebase", ""}, plans, nil},
		{[]string{"koryph", "rebase", "--abort", ""}, plans, nil},
		{[]string{"koryph", "review", ""}, plans, nil},
		{[]string{"koryph", "diff", ""}, plans, nil},
		{[]string{"koryph", "role", "implementer", ""}, plans, nil},
		{[]string{"koryph", "brief", "implementer", ""}, plans, nil},
		{[]string{"koryph", "role", ""}, nil, nil},
		{[]string{"koryph", "status", ""}, nil, nil},
		{[]string{"koryph", "merge", "alpha", ""}, nil, nil},
	}
	// Each driver loads the script, sets the line as the shell's completion would, and prints the words offered.
	drivers := map[string][]string{
		"bash": {"bash", "--norc", "--noprofile", "-c",
			`source "$1"; shift; COMP_WORDS=("$@"); COMP_CWORD=$(($# - 1)); _koryph; printf '%s\n' "${COMPREPLY[@]}"`,
			"bash"},
		"zsh": {"zsh", "-f", "-c",
			`compdef() { :; }; compadd() { [[ $1 == -- ]] && shift; print -rl -- "$@"; }
source "$1"; shift; words=("$@"); CURRENT=$#; _koryph`,
			"zsh"},
	}
	for _, shell := range []string{"bash", "zsh"} {
		t.Run(shell, func(t *testing.T) {
			script, errOut, code := stdoutOf(t, outside, "koryph", "completion", shell)
			if code != 0 || errOut != "" || script == "" {
				t.Fatalf("koryph completion %s: status %d, standard error %q", shell, code, errOut)
			}
			file := filepath.Join(scripts, shell)
			if err := os.WriteFile(file, []byte(script), 0o644); err != nil {
				t.Fatal(err)
			}
			for _, tc := range cases {
				for where, dir := range map[string]string{"in a project": project.dir, "outside": outside} {
					offered := map[bool][]string{true: tc.inside, false: tc.alone}[dir == project.dir]
					t.Run(strings.Join(tc.line, " ")+" "+where, func(t *testing.T) {
						args := append(append(slices.Clone(drivers[shell]), file), tc.line...)
						cmd := exec.Command(args[0], args[1:]...)
						cmd.Dir = dir
						out, err := cmd.CombinedOutput()
						if err != nil {
							t.Fatalf("%v: %s", err, out)
						}
						got := strings.Fields(string(out))
						slices.Sort(got)
						want := slices.Sorted(slices.Values(offered))
						if !slices.Equal(got, want) {
							t.Errorf("offered %q, want %q", got, want)
						}
					})
				}
			}
		})
	}
	t.Run("another shell is refused, naming the two", func(t *testing.T) {
		for _, args := range [][]string{{"completion", "fish"}, {"completion"}} {
			out, errOut, code := stdoutOf(t, outside, "koryph", args...)
			if code != 3 || out != "" || !refusal.MatchString(errOut) ||
				!strings.Contains(errOut, "bash") || !strings.Contains(errOut, "zsh") {
				t.Errorf("koryph %q: status %d, standard output %q, standard error %q", args, code, out, errOut)
			}
		}
	})
}

// childPool is the host pool of commandRig: one host in use, and an indented line, which an empty name would match.
const childPool = "box-x x86_64-linux on 3\n  box-i x86_64-linux off 1\n"

// commandRig is a project on main, and a worktree of it on plan/u, an approved plan's branch with one
// commit. The host pool is childPool, the user lists no harness, and delta and ssh are stand-ins: delta prints what
// it reads and exits with $DELTA_EXIT, and ssh is sshStub.
func commandRig(t *testing.T) (project, branch *repo) {
	tmp := t.TempDir()
	home := &repo{t, tmp}
	home.write("config/koryph/hosts", childPool)
	home.write("config/koryph/tiers.toml", "")
	home.write("stub/delta", "#!/bin/sh\ncat\nexit \"${DELTA_EXIT:-0}\"\n")
	home.write("stub/ssh", sshStub)
	for _, name := range []string{"delta", "ssh"} {
		if err := os.Chmod(filepath.Join(tmp, "stub", name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, value := range map[string]string{
		"HOME":             tmp,
		"XDG_CONFIG_HOME":  filepath.Join(tmp, "config"),
		"XDG_CACHE_HOME":   filepath.Join(tmp, "cache"),
		"PROBE":            tmp,
		"PLAN_SIGNING_KEY": filepath.Join(keys, "key"),
		"PATH":             filepath.Join(tmp, "stub") + string(os.PathListSeparator) + os.Getenv("PATH"),
	} {
		t.Setenv(name, value)
	}
	project = newRepo(t)
	project.approved(t, "u", plain)
	branch = &repo{t, filepath.Join(t.TempDir(), "u")}
	project.git("worktree", "add", "-q", "-b", "plan/u", branch.dir)
	branch.stage("docs/user/u.md", "u\n")
	branch.commit(t)
	return project, branch
}

// AC16: every row of F16's table, in its order. A row's call ends with code, and what it prints matches want or,
// where like is set, is what the call like prints.
func TestOperands(t *testing.T) {
	r, branch := commandRig(t)
	r.git("tag", "v0.1.0")
	r.git("commit", "-q", "--no-verify", "--allow-empty", "-m", "feat: a")
	r.onMain("flake.nix", "{ outputs = _: { }; }\n")
	r.onMain("flake.lock", "{}\n")
	branch.git("rebase", "-q", "main")
	branch.write("u.md", "*  item\n")
	pool := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "koryph/hosts")
	poolIs := func(want string) func(*testing.T) {
		return func(t *testing.T) {
			if b, _ := os.ReadFile(pool); string(b) != want {
				t.Errorf("the pool is now:\n%s", b)
			}
		}
	}
	var recorded string
	list := `^` + regexp.QuoteMeta(commandList()) + `$`
	usage := func(lines ...string) string {
		return `^usage: ` + regexp.QuoteMeta(strings.Join(lines, "\nusage: ")) + `\n$`
	}
	approve, diff, rebase := usage(
		"koryph approve PLAN",
	), usage(
		"koryph diff [PLAN]",
	), usage(
		"koryph rebase [--abort] PLAN",
	)
	skill := usage("koryph skill fetch SOURCE PATH [REF]", "koryph skill fetch NAME", "koryph skill apply")
	noRole := func(command, name string) string {
		return `^koryph ` + command + `: refused to start a role: there is no role '` + name + `'; the roles are ` +
			strings.Join(roleNames, ", ") + `\. Next: koryph ` + command + ` ROLE \[PLAN\] \(you\)\n$`
	}

	for _, row := range []struct {
		args  []string
		code  int
		want  string
		like  []string
		in    *repo // the project on main, unless set
		after func(t *testing.T)
	}{
		{args: nil, code: 0, want: list},
		{args: []string{"nosuch"}, code: 2, want: list},
		{args: []string{""}, code: 2, want: list},
		{args: []string{"hook"}, code: 2, want: list},
		{args: []string{"hook", "nosuch"}, code: 4, want: `there is no hook nosuch\. Next: koryph doctor`},
		{args: []string{"hook", ""}, code: 4, want: `there is no hook \. Next: koryph doctor`},

		{args: []string{"approve"}, code: 2, want: approve},
		{args: []string{"approve", "a", "b"}, code: 2, want: approve},
		{args: []string{"approve", "a", "--help"}, code: 2, want: approve},
		{args: []string{"approve", "--help"}, code: 2, want: approve},
		{args: []string{"approve", ""}, code: 3, want: `'' is not a plan name`},

		{args: []string{"release"}, code: 3, want: `'' is not a version`},
		{args: []string{"release", ""}, code: 3, want: `'' is not a version`},
		{args: []string{"release", "1.2.3", "x"}, code: 3, want: `'1\.2\.3 x' is not a version`},

		{args: []string{"diff"}, code: 0, want: `^diff --git a/docs/user/u\.md`, in: branch},
		{args: []string{"diff", ""}, code: 0, like: []string{"diff"}, in: branch},
		{args: []string{"diff", "a", "b"}, code: 2, want: diff},
		{args: []string{"diff", "--help"}, code: 2, want: diff},
		{args: []string{"diff", "--stat"}, code: 2, want: diff},

		{args: []string{"upgrade"}, code: 3, want: `koryph's repository .* cannot be reached`, in: branch},
		{args: []string{"upgrade", ""}, code: 3, like: []string{"upgrade"}, in: branch},
		{args: []string{"upgrade", "1.2.3", "x"}, code: 3, want: `'1\.2\.3 x' is not a version`, in: branch},
		{args: []string{"release", "next"}, code: 0, want: `^version 0\.2\.0\n`},
		{args: []string{"release", "next", ""}, code: 0, like: []string{"release", "next"}},
		{args: []string{"release", "next", "0.3.0", "x"}, code: 3, want: `'0\.3\.0 x' is not a version`},

		{args: []string{"skill"}, code: 2, want: skill},
		{args: []string{"skill", "nosuch"}, code: 2, want: skill},
		{args: []string{"skill", "fetch"}, code: 2, want: skill},
		{args: []string{"skill", "fetch", "name"}, code: 3, want: `lists no source`},
		{args: []string{"skill", "fetch", "source", "path"}, code: 3, want: `lists no source`},
		{args: []string{"skill", "fetch", "source", "path", "ref"}, code: 3, want: `lists no source`},
		{args: []string{"skill", "fetch", "source", "path", "ref", "x"}, code: 2, want: skill},
		{args: []string{"skill", "apply"}, code: 3, want: `plans/u\.md carries no pin`, in: branch},
		{args: []string{"skill", "apply", "x"}, code: 2, want: skill, in: branch},

		{args: []string{"review"}, code: 3, want: `'' is not a plan name`},
		{args: []string{"review", ""}, code: 3, want: `'' is not a plan name`},
		{args: []string{"review", "u", "no.md", "x"}, code: 3, want: `/no\.md' is not a readable file`},
		{args: []string{"merge"}, code: 3, want: `'' is not a plan name`},
		{args: []string{"merge", "", "no.md"}, code: 3, want: `'' is not a plan name`},
		{args: []string{"merge", "u"}, code: 3, want: `no note was given`},
		{args: []string{"merge", "u", ""}, code: 3, want: `no note was given`},
		{args: []string{"merge", "u", "no.md", "x"}, code: 3, want: `/no\.md' is not a readable file`},
		{args: []string{"rebase"}, code: 2, want: rebase},
		{args: []string{"rebase", "a", "b"}, code: 2, want: rebase},
		{args: []string{"rebase", "--abort"}, code: 2, want: rebase},
		{args: []string{"rebase", "--bogus", "a"}, code: 2,
			want: `^koryph rebase: --bogus is not a flag of rebase\. Next: koryph rebase -h\n$`},
		{args: []string{"rebase", ""}, code: 3, want: `'' is not a plan name`},

		{args: []string{"role"}, code: 3, want: noRole("role", "")},
		{args: []string{"role", ""}, code: 3, want: noRole("role", "")},
		{args: []string{"role", "planner", "u", "x"}, code: 3, want: noRole("role", "planner u x")},
		{args: []string{"role", "planner", ""}, code: 3, like: []string{"role", "planner"}},
		{args: []string{"brief"}, code: 3, want: noRole("brief", "")},
		{args: []string{"brief", ""}, code: 3, want: noRole("brief", "")},
		{args: []string{"brief", "planner", "u", "x"}, code: 3, want: noRole("brief", "planner u x")},
		{args: []string{"brief", "planner", ""}, code: 0, like: []string{"brief", "planner"}},

		{args: []string{"setup", "main", "x"}, code: 3, want: `at most one argument`},
		{args: []string{"setup", ""}, code: 3, want: `there is no branch '' here`, after: func(t *testing.T) {
			if main, _ := r.try("config", "--get", "koryph.main"); main != "" {
				t.Errorf("koryph.main is %q", main)
			}
		}},

		{args: []string{"onboard", "x"}, code: 2, want: usage("koryph onboard")},

		{args: []string{"remote"}, code: 3, want: `bad target name ''`},
		{args: []string{"remote", ""}, code: 3, want: `bad target name ''`},
		{args: []string{"remote", "all", "", "", "", "x"}, code: 0, want: `remote: job on box-x`},

		{args: []string{"host"}, code: 3, want: `the state must be on or off, not ''`},
		{args: []string{"host", "", "on"}, code: 3, want: `the host name is empty`, after: poolIs(childPool)},
		{args: []string{"host", " ", "on"}, code: 3, want: `the host name is empty`, after: poolIs(childPool)},
		{args: []string{"host", "box-x"}, code: 3, want: `the state must be on or off, not ''`},
		{args: []string{"host", "box-x", ""}, code: 3, want: `the state must be on or off, not ''`},
		{args: []string{"host", "box-y", "on"}, code: 3, want: `there is no host 'box-y'`, after: poolIs(childPool)},
		{args: []string{"host", "box-x", "off", "x"}, code: 0, want: `box-x is off`,
			after: poolIs(strings.Replace(childPool, "on", "off", 1))},

		{args: []string{"job", "t", ""}, code: 0, want: `^$`, after: func(t *testing.T) {
			if recorded = r.record(t, "t"); !strings.HasSuffix(recorded, "\nstatus: 0\n") {
				t.Errorf("record:\n%s", recorded)
			}
		}},
		{args: []string{"job", "t"}, code: 3, want: `no command line was given`, after: func(t *testing.T) {
			if now := r.record(t, "t"); now != recorded {
				t.Errorf("record:\n%s\nwant it unchanged:\n%s", now, recorded)
			}
		}},
		{args: []string{"job"}, code: 0, want: `^t [0-9a-f]+ exit 0\n$`},
		{args: []string{"job", ""}, code: 3, want: `bad job name ''`},

		{args: []string{"use"}, code: 3, want: `this clone knows no branch main of origin`},
		{args: []string{"use", "a", "x"}, code: 3, want: `it takes no arguments`},
		{args: []string{"use", "--bogus"}, code: 2, want: usage("koryph use ACTION")},

		{args: []string{"fmt", "", "nosuch", "u.md"}, code: 0, want: `^$`, in: branch, after: func(t *testing.T) {
			if text := branch.read("u.md"); text != "- item\n" {
				t.Errorf("u.md:\n%s", text)
			}
		}},

		{args: []string{"status", "x"}, code: 0, like: []string{"status"}},
		{args: []string{"stats", "x"}, code: 0, like: []string{"stats"}},
		{args: []string{"push", "x"}, code: 3, like: []string{"push"}},
		{args: []string{"lint", "x"}, code: 0, like: []string{"lint"}},
		{args: []string{"doctor", "x"}, code: 1, like: []string{"doctor"}},
		{args: []string{"outdated", "x"}, code: 3, like: []string{"outdated"}},
		{args: []string{"enter", "x"}, code: 0, like: []string{"enter"}},
		{args: []string{"hosts", "x"}, code: 0, like: []string{"hosts"}},
		{args: []string{"version", "x"}, code: 0, like: []string{"version"}},
	} {
		t.Run(fmt.Sprintf("koryph %q", row.args), func(t *testing.T) {
			in := r
			if row.in != nil {
				in = row.in
			}
			want := row.want
			if row.like != nil {
				out, errOut, _ := stdoutOf(t, in.dir, "koryph", row.like...)
				want = `^` + regexp.QuoteMeta(out+errOut) + `$`
			}
			out, errOut, code := stdoutOf(t, in.dir, "koryph", row.args...)
			if code != row.code || !regexp.MustCompile(want).MatchString(out+errOut) {
				t.Errorf("status %d, want %d; output\n%s%s\nwant /%s/", code, row.code, out, errOut, want)
			}
			if code == 2 && out != "" {
				t.Errorf("a usage error printed on standard output:\n%s", out)
			}
			if code == 3 && !refusal.MatchString(errOut) {
				t.Errorf("not in the form of a refusal:\n%s", errOut)
			}
			if row.after != nil {
				row.after(t)
			}
		})
	}
}

// AC17: a job's line and a hook's arguments are passed on as they are, and each gets the standard input it should.
func TestRawTails(t *testing.T) {
	r := newRepo(t)
	stub := t.TempDir()
	if err := os.WriteFile(filepath.Join(stub, "go"), []byte("#!/bin/sh\necho \"go got: $*\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", stub+string(os.PathListSeparator)+os.Getenv("PATH"))
	// given runs koryph with input on its standard input.
	given := func(t *testing.T, input string, args ...string) (string, string, int) {
		cmd := exec.Command("koryph", args...)
		var out, errOut strings.Builder
		cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = r.dir, strings.NewReader(input), &out, &errOut
		if err := cmd.Run(); cmd.ProcessState == nil {
			t.Fatal(err)
		}
		return out.String(), errOut.String(), cmd.ProcessState.ExitCode()
	}

	for _, row := range []struct {
		name, job, output string
		line              []string
	}{
		{"a job's line keeps its flags", "flags", "go got: test -run X\n", []string{"go", "test", "-run", "X"}},
		{"a job's line reads end of file, and its two streams are one, in order", "streams", "1\n2\n3\n4\n",
			[]string{"cat; echo 1; echo 2 >&2; echo 3; echo 4 >&2"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			out, errOut, code := given(t, "koryph's own input\n", append([]string{"job", row.job}, row.line...)...)
			if code != 0 || out != row.output || errOut != "" {
				t.Errorf("status %d, standard output %q, standard error %q", code, out, errOut)
			}
			want := "line: " + strings.Join(row.line, " ") + "\n\ncommit: " + r.id(t, "HEAD") + "\n\noutput: " +
				row.output + "\nstatus: 0\n"
			if got := r.record(t, row.job); got != want {
				t.Errorf("record:\n%s\nwant:\n%s", got, want)
			}
		})
	}

	r.write("-msg", "added a file\n")
	main := r.id(t, "HEAD")
	for _, row := range []struct {
		name, input, want string
		args              []string
	}{
		{"a hook gets an argument that starts with -", "", `got: 'added a file'`, []string{"commit-msg", "-msg"}},
		{"a hook reads the lines git gives on standard input",
			"(delete) " + strings.Repeat("0", 40) + " refs/heads/main " + main + "\n",
			`deleting main on the remote is not allowed`, []string{"pre-push", "origin", "ssh://git@origin.invalid/p.git"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			_, errOut, code := given(t, row.input, append([]string{"hook"}, row.args...)...)
			if code != 3 || !refusal.MatchString(errOut) || !strings.Contains(errOut, row.want) {
				t.Errorf("status %d, standard error\n%s\nwant a refusal with %q", code, errOut, row.want)
			}
		})
	}
}

// AC19: the exit statuses of F16, each from a command that gives it.
func TestStatuses(t *testing.T) {
	r, branch := commandRig(t)
	broken := newRepo(t)
	broken.onMain("koryph.toml", "nosuch = 1\n")
	outside := &repo{t, t.TempDir()}
	for _, row := range []struct {
		name string
		in   *repo
		code int
		args []string
	}{
		{"success is 0", r, 0, []string{"koryph", "status"}},
		{"doctor with a failing check is 1", r, 1, []string{"koryph", "doctor"}},
		{"a usage error is 2, for enter too", r, 2, []string{"koryph", "enter", "-x"}},
		{"a refusal is 3", r, 3, []string{"koryph", "diff"}},
		{"a failure is 4", outside, 4, []string{"koryph", "job"}},
		{"diff's is delta's own", branch, 5, []string{"DELTA_EXIT=5", "koryph", "diff"}},
		{"remote's is the job's own", r, 7, []string{"SSH_FAIL=7", "koryph", "remote", "all"}},
		{"a host remote cannot reach is 3", r, 3, []string{"SSH_FAIL=255", "koryph", "remote", "all"}},
		{"job's is the line's own", r, 9, []string{"koryph", "job", "t", "exit 9"}},
		{"enter is 0 when a step fails", broken, 0, []string{"koryph", "enter"}},
	} {
		t.Run(row.name, func(t *testing.T) { row.in.exits(t, row.code, row.args...) })
	}
}
