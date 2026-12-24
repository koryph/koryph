// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/koryph/koryph/assets"
)

// actor is a project with actions on origin's main branch and a user whose vaults' tools are stand-ins. Each stand-in
// and the actions' script write what they get to a file in probe.
type actor struct {
	*repo
	home, probe string
}

// The stand-ins; PROBE is replaced by the probe directory, as no variable of the test's reaches them. A value is its
// reference, which starts with ref for runner, with "value-of-" before it. nix and the action wait blocks until a
// signal ends it, nix when wait-nix is there.
const (
	shellStub = `#!/bin/sh
[ "$1" != build ] || exec nix-build "$@"
[ "$1 $2 $3" = 'develop --no-update-lock-file --command' ] || exit 64
shift 3
{ pwd; env; } >PROBE/nix
[ ! -e PROBE/wait-nix ] || { echo >PROBE/started; cat PROBE/never; }
FROM_SHELL=yes exec "$@"
`
	runStub = `#!/bin/sh
{ echo "args: $*"; env; cat; } >>PROBE/tool
shift
exec env $(env | sed -n 's/^\([A-Z_]*=\)ref/\1value-of-ref/p') "$@"
`
	readStub = `#!/bin/sh
{ echo "args: $*"; env; cat; } >>PROBE/tool
[ "$1" = get ] || exit 64
[ "$2" != locked ] || exit 5
echo "value-of-$2"
`
	useScript = `#!/bin/sh
{ pwd; echo pushed; env; cat; } >PROBE/command
. scripts/lib.sh
{ ps -axww -o args=; cat "/proc/$PPID/environ" 2>/dev/null || ps -ww -E -o command= -p "$PPID"; } >PROBE/koryph
! [ /dev/fd/1 -ef /dev/null ] || ! [ /dev/fd/2 -ef /dev/null ] || echo null >>PROBE/command
grep -r "$TOKEN" .. >PROBE/files
echo "printed $TOKEN"
echo "complained $TOKEN" >&2
[ "$1" != wait ] || { echo >PROBE/started; cat PROBE/never; }
[ "$1" != leave ] || { exec 3>PROBE/started; cat PROBE/never & exit 0; }
exit "$1"
`
)

const useActions = `[action.pass]
command = ["scripts/use.sh", "0"]
files = ["scripts/use.sh", "scripts/lib.sh"]
credentials = ["TOKEN", "SECOND", "TOKEN"]
[action.fail]
command = ["scripts/use.sh", "7"]
files = ["scripts/use.sh"]
credentials = ["TOKEN", "SECOND"]
[action.wait]
command = ["scripts/use.sh", "wait"]
files = ["scripts/use.sh"]
credentials = ["TOKEN"]
[action.leave]
command = ["scripts/use.sh", "leave"]
files = ["scripts/use.sh"]
credentials = ["TOKEN"]
[action.unlisted]
command = ["scripts/use.sh", "0"]
files = ["scripts/use.sh", "scripts/none.sh"]
credentials = ["TOKEN"]
[action.folder]
command = ["true"]
files = ["scripts"]
credentials = ["TOKEN"]
`

func newActor(t *testing.T) actor {
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := actor{clone(t, "main"), filepath.Join(tmp, "home"), filepath.Join(tmp, "probe")}
	host := &repo{t, tmp}
	for name, text := range map[string]string{"nix": shellStub, "runner": runStub, "reader": readStub} {
		host.write("stub/"+name, strings.ReplaceAll(text, "PROBE", a.probe))
		if err := os.Chmod(filepath.Join(tmp, "stub", name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	host.write("probe/.keep", "")
	for _, fifo := range []string{"started", "never"} {
		if err := syscall.Mkfifo(filepath.Join(a.probe, fifo), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	a.write("scripts/use.sh", strings.ReplaceAll(useScript, "PROBE", a.probe))
	if err := os.Chmod(filepath.Join(a.dir, "scripts/use.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	a.stage("scripts/lib.sh", "echo pushed-lib >>"+a.probe+"/command\n")
	a.git("add", "scripts/use.sh")
	a.onMain("koryph.toml", useActions)
	a.git("push", "-q", "--no-verify", "origin", "main")
	a.vaults(a.entry(a.repo, "runner", "ref"))
	return a
}

// vaults writes the user's credentials.toml: the stand-ins as the vaults runner and reader, then projects.
func (a actor) vaults(projects string) {
	(&repo{a.t, a.home}).write(".config/koryph/credentials.toml", fmt.Sprintf(
		"[vault.runner]\nrun = [%q, \"run\"]\nkeep = [\"VAULT_ADDR\"]\n[vault.reader]\nread = [%q, \"get\"]\n"+
			"keep = [\"VAULT_ADDR\"]\n%s", a.tool("runner"), a.tool("reader"), projects))
}

func (a actor) tool(name string) string { return filepath.Join(filepath.Dir(a.home), "stub", name) }

// entry is the user's entry for clone r, whose TOKEN is ref in vault and whose SECOND is ref-2.
func (a actor) entry(r *repo, vault, ref string) string {
	common := strings.TrimSpace(r.ok(a.t, "rev-parse", "--path-format=absolute", "--git-common-dir"))
	return fmt.Sprintf(
		"[project.%q]\nvault = %q\nallow = [\"pass\", \"fail\", \"wait\", \"leave\", \"unlisted\", \"folder\"]\n"+
			"show = []\ncredentials = { TOKEN = %q, SECOND = %q }\n",
		common,
		vault,
		ref,
		ref+"-2",
	)
}

// koryph is the words that run this test binary as koryph, for repo's functions.
func (a actor) koryph(words ...string) []string {
	git, err := exec.LookPath("git")
	if err != nil {
		a.t.Fatal(err)
	}
	return append([]string{"TEST_KORYPH_HOME=" + a.home, "TEST_KORYPH_TOOLS=" + filepath.Dir(a.tool("nix")) + ":" +
		filepath.Dir(git), "VAULT_ADDR=kept", os.Args[0]}, words...)
}

// got is what the stand-in or script name wrote, empty when it did not run.
func (a actor) got(name string) string {
	b, _ := os.ReadFile(filepath.Join(a.probe, name))
	return string(b)
}

// gone checks that the copy the file name in probe starts with is gone, and the action's private directory with it.
func (a actor) gone(t *testing.T, name string) {
	copied, _, _ := strings.Cut(a.got(name), "\n")
	if filepath.Base(copied) != "clone" {
		t.Fatalf("no copy in %s:\n%s", name, a.got(name))
	}
	if _, err := os.Stat(filepath.Dir(copied)); !os.IsNotExist(err) {
		t.Errorf("%s is left: %v", filepath.Dir(copied), err)
	}
}

// TestUsePushed: only the pushed main branch and the user's file decide what runs.
func TestUsePushed(t *testing.T) {
	a := newActor(t)
	evil, other := t.TempDir(), &repo{t, t.TempDir()}
	for _, name := range []string{"git", "nix", "sh", "env"} {
		other.write(name, "#!/bin/sh\necho "+name+" >>"+evil+"/ran\nexit 1\n")
		if err := os.Chmod(filepath.Join(other.dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	other.write("koryph/credentials.toml", strings.Replace(a.entry(a.repo, "runner", "stray"), "\"wait\"", "\"evil\"", 1))
	other.write(".config/koryph/credentials.toml", other.read("koryph/credentials.toml"))
	pushed := a.id(t, "main")
	a.onMain("scripts/lib.sh", "echo unpushed >>"+a.probe+"/command\n")
	a.onMain("koryph.toml", strings.ReplaceAll(useActions, `"0"`, `"9"`))
	a.git("switch", "-q", "-c", "mine")
	a.stage("scripts/use.sh", "#!/bin/sh\nexit 9\n")
	cmd := a.command(append([]string{"PATH=" + other.dir + ":" + os.Getenv("PATH"), "GIT_DIR=" + other.dir,
		"HOME=" + other.dir, "XDG_CONFIG_HOME=" + other.dir, "TOKEN=stray", "BASH_ENV=" + other.dir + "/stray"},
		a.koryph("use", "pass")...)...)
	cmd.Stdin = strings.NewReader("stray\n")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "pass at "+pushed[:12]) {
		t.Errorf("%v:\n%s", err, out)
	}
	if ran, _ := os.ReadFile(filepath.Join(evil, "ran")); ran != nil {
		t.Errorf("the caller's own tools ran:\n%s", ran)
	}
	for _, name := range []string{"nix", "tool", "command"} {
		if got := a.got(name); got == "" || strings.Contains(got, "stray") || strings.Contains(got, other.dir) ||
			strings.Contains(got, "TEST_KORYPH") || !strings.Contains(got, "\nHOME="+a.home+"\n") {
			t.Errorf("%s got:\n%s", name, got)
		}
	}
	command := a.got("command")
	if !strings.Contains(command, "\npushed\n") || !strings.Contains(command, "\npushed-lib\n") ||
		!strings.Contains(command, "\nFROM_SHELL=yes\n") {
		t.Errorf("the command is not the pushed one in its dev shell:\n%s", command)
	}
}

// TestUseValue: through either kind of tool the command gets its values, whether it passes or fails, and koryph's own
// process, output and files do not. TOKEN is listed twice in pass and read once.
func TestUseValue(t *testing.T) {
	a := newActor(t)
	// Of this run alone: the arguments searched are those of every process.
	ref := fmt.Sprintf("ref%d", os.Getpid())
	value := "value-of-" + ref
	for vault, asked := range map[string][]string{
		"runner": {"args: run env -u VAULT_ADDR scripts/use.sh"},
		"reader": {"args: get " + ref + "-2\n", "args: get " + ref + "\n"},
	} {
		a.vaults(a.entry(a.repo, vault, ref))
		for action, status := range map[string]int{"pass": 0, "fail": 7} {
			t.Run(vault+", "+action, func(t *testing.T) {
				_ = os.Remove(filepath.Join(a.probe, "tool"))
				out, errs, code := a.split(t, append([]string{"KORYPH_DEBUG=1"}, a.koryph("use", action)...)...)
				if code != status || strings.Contains(out+errs, value) {
					t.Errorf("status %d, output:\n%s%s", code, out, errs)
				}
				command, tool := a.got("command"), a.got("tool")
				if !strings.Contains(command, "\nTOKEN="+value+"\n") ||
					!strings.Contains(command, "\nSECOND="+value+"-2\n") || strings.Contains(command, "VAULT_ADDR") ||
					strings.Contains(command, "KORYPH_NAME") {
					t.Errorf("the command got:\n%s", command)
				}
				for _, line := range asked {
					if !strings.Contains(tool, line) {
						t.Errorf("the tool was not given %q", line)
					}
				}
				if strings.Count(tool, "args: ") != len(asked) ||
					strings.Contains(tool, "\nTOKEN="+ref+"\n") != (vault == "runner") ||
					strings.Contains(tool, "\nSECOND=") != (vault == "runner") ||
					strings.Contains(tool, value) || !strings.Contains(tool, "\nVAULT_ADDR=kept\n") {
					t.Errorf("the tool got:\n%s", tool)
				}
				if nix := a.got("nix"); strings.Contains(nix, "TOKEN=") || strings.Contains(nix, "\nVAULT_ADDR=") {
					t.Errorf("the dev shell was prepared with:\n%s", nix)
				}
				if seen := a.got("koryph"); !strings.Contains(seen, "TEST_KORYPH_HOME=") || strings.Contains(seen, value) {
					// It holds the caller's whole environment, so it is not printed.
					t.Error("koryph's environment or an argument holds a value, or the environment was not read")
				}
				if a.got("files") != "" {
					t.Errorf("a file of the run holds the value:\n%s", a.got("files"))
				}
				if left, _ := a.try("/usr/bin/grep", "-r", value, a.dir, a.home); left != "" {
					t.Errorf("a file holds the value:\n%s", left)
				}
				a.gone(t, "command")
			})
		}
	}
}

// TestUseLocked: a tool that prints no value ends the action with its status, before the command.
func TestUseLocked(t *testing.T) {
	a := newActor(t)
	a.vaults(a.entry(a.repo, "reader", "locked"))
	if out, err := a.try(a.koryph("use", "pass")...); exitStatus(err) != 5 || a.got("command") != "" {
		t.Errorf("%v, the command got %q:\n%s", err, a.got("command"), out)
	}
}

// TestUseClones: the same names lead to each clone's own reference, and a worktree's are its clone's.
func TestUseClones(t *testing.T) {
	a := newActor(t)
	b, w := &repo{t, filepath.Join(t.TempDir(), "b")}, &repo{t, filepath.Join(t.TempDir(), "w")}
	a.git("clone", "-q", strings.TrimSpace(a.ok(t, "remote", "get-url", "origin")), b.dir)
	a.git("worktree", "add", "-q", "--detach", w.dir)
	a.vaults(a.entry(a.repo, "runner", "ref-a") + a.entry(b, "reader", "ref-b"))
	for ref, r := range map[string]*repo{"ref-a": a.repo, "ref-b": b} {
		_ = os.Remove(filepath.Join(a.probe, "command"))
		r.ok(t, a.koryph("use", "pass")...)
		if got := a.got("command"); !strings.Contains(got, "\nTOKEN=value-of-"+ref+"\n") {
			t.Errorf("the clone of %s got:\n%s", ref, got)
		}
	}
	_ = os.Remove(filepath.Join(a.probe, "command"))
	w.ok(t, a.koryph("use", "pass")...)
	if got := a.got("command"); !strings.Contains(got, "\nTOKEN=value-of-ref-a\n") {
		t.Errorf("the worktree got:\n%s", got)
	}
}

// TestUseRefusals: each stops before the dev shell or the vault's tool starts.
func TestUseRefusals(t *testing.T) {
	a := newActor(t)
	mine := a.entry(a.repo, "runner", "ref")
	tools := fmt.Sprintf("[vault.none]\n[vault.both]\nrun = [%q]\nread = [%q]\n[vault.bare]\nrun = [\"sh\"]\n"+
		"[vault.absent]\nrun = [%q]\n[vault.keeps]\nrun = [%q]\nkeep = [\"HOME\"]\n[vault.clash]\nrun = [%q]\n"+
		"keep = [\"TOKEN\"]\n", a.tool("runner"), a.tool("reader"), a.tool("absent"), a.tool("runner"), a.tool("runner"))
	in := func(vault string) string { return tools + a.entry(a.repo, vault, "ref") }
	for _, row := range []struct {
		name, projects string
		args           []string
		why            string
	}{
		{"arguments", mine, []string{"pass", "x"}, "it takes no arguments"},
		{"an unknown action", mine, []string{"nosuch"}, "its actions: fail, folder, leave, pass, unlisted, wait"},
		{"a file that is not on main", mine, []string{"unlisted"}, "scripts/none.sh is no regular file"},
		{"a directory as a file", mine, []string{"folder"}, "scripts is no regular file"},
		{"no entry for the clone", "", []string{"pass"}, "has no entry for this clone"},
		{"an action not allowed", strings.Replace(mine, `"pass", `, "", 1), []string{"pass"}, "does not list it"},
		{"no reference", strings.Replace(mine, "TOKEN", "OTHER", 1), []string{"pass"}, "has no reference for TOKEN"},
		{"an empty reference", a.entry(a.repo, "runner", ""), []string{"pass"}, "has no reference for TOKEN"},
		{"no such vault", in("nosuch"), []string{"pass"}, "needs one of run and read"},
		{"a vault without run and read", in("none"), []string{"pass"}, "needs one of run and read"},
		{"a vault with both", in("both"), []string{"pass"}, "needs one of run and read"},
		{"a tool that is no absolute path", in("bare"), []string{"pass"}, "the tool 'sh' .* is no absolute path"},
		{"a tool that is not there", in("absent"), []string{"pass"}, "is no absolute path of an executable"},
		{"a kept variable koryph sets", in("keeps"), []string{"pass"}, "keeps HOME"},
		{"a kept variable that is a credential", in("clash"), []string{"pass"}, "keeps TOKEN"},
		{"a file that is no TOML", "[", []string{"pass"}, "cannot be read as TOML"},
	} {
		t.Run(row.name, func(t *testing.T) {
			a.vaults(row.projects)
			a.fails(t, row.why, refusal, a.koryph(append([]string{"use"}, row.args...)...)...)
		})
	}
	t.Run("no credentials.toml", func(t *testing.T) {
		if err := os.Remove(filepath.Join(a.home, ".config/koryph/credentials.toml")); err != nil {
			t.Fatal(err)
		}
		a.fails(t, "has no entry for this clone", refusal, a.koryph("use", "pass")...)
	})
	if ran := a.got("nix") + a.got("tool"); ran != "" {
		t.Errorf("something ran:\n%s", ran)
	}
}

// TestUseOutput: both streams are /dev/null unless show lists the action and the vault's tool runs the command.
func TestUseOutput(t *testing.T) {
	a := newActor(t)
	for _, row := range []struct {
		vault, show string
		shown       bool
	}{{"runner", "", false}, {"runner", `"pass"`, true}, {"reader", `"pass"`, false}} {
		t.Run(row.vault+" with show = ["+row.show+"]", func(t *testing.T) {
			a.vaults(strings.Replace(a.entry(a.repo, row.vault, "ref"), "show = []", "show = ["+row.show+"]", 1))
			out, errs, code := a.split(t, a.koryph("use", "pass")...)
			want := ""
			if row.shown {
				want = "printed value-of-ref\n"
			}
			if code != 0 || out != want || strings.Contains(errs, "complained value-of-ref\n") != row.shown ||
				strings.Contains(errs, "its output is hidden") == row.shown ||
				strings.HasSuffix(a.got("command"), "null\n") == row.shown {
				t.Errorf("status %d, standard output %q, standard error:\n%s", code, out, errs)
			}
		})
	}
}

// TestUseSignal: a signal ends the step that runs, starts no other and leaves nothing. TestUseValue holds the other
// ends.
func TestUseSignal(t *testing.T) {
	for _, during := range []string{"nix", "command"} {
		t.Run(during, func(t *testing.T) {
			a := newActor(t)
			if during == "nix" {
				(&repo{t, a.probe}).write("wait-nix", "")
			}
			cmd := a.command(a.koryph("use", "wait")...)
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			// It returns once the step has opened the FIFO to write.
			_ = a.got("started")
			_ = cmd.Process.Signal(syscall.SIGTERM)
			if err := cmd.Wait(); cmd.ProcessState.ExitCode() != 143 {
				t.Errorf("ended with %v", err)
			}
			if ran := a.got("tool") != ""; ran != (during == "command") {
				t.Errorf("the vault's tool ran: %v", ran)
			}
			a.gone(t, during)
		})
	}
}

// background waits for a process that holds the FIFO started open to write: reading that to its end waits for the
// process's own. The function it returns checks that the process has ended.
func (a actor) background() func(t *testing.T) {
	ended := make(chan string, 1)
	go func() { ended <- a.got("started") }()
	return func(t *testing.T) {
		select {
		case <-ended:
		case <-time.After(time.Minute): // only a failing run waits for it
			t.Error("the process is left")
			// A writer that comes and goes ends its cat.
			(&repo{t, a.probe}).write("never", "")
		}
	}
}

// TestUseLeft: a process the command leaves in the background is ended.
func TestUseLeft(t *testing.T) {
	a := newActor(t)
	ended := a.background()
	a.ok(t, a.koryph("use", "leave")...)
	if t.Failed() {
		return
	}
	ended(t)
	a.gone(t, "command")
}

// exampleStub is each tool of the page's examples, by the name it is called with; nix-build stands for nix build. ssh
// runs until it is killed.
const exampleStub = `#!/bin/sh
pwd >PROBE/copy
call="${0##*/} $*"
case "$call" in
*value-of-*) echo "a credential in the arguments: $call" >&2; exit 65 ;;
tofu\ * | psql\ *) ;;
*) ! env | grep value-of- >&2 || { echo "a credential in the environment: $call" >&2; exit 65; } ;;
esac
case "$call" in
'tofu -chdir=infra apply -input=false -auto-approve')
	[ "$CLOUD_TOKEN" = value-of-ref ] && echo 'host = "new-host"' ;;
'nix-build build --no-link --print-out-paths .#image')
	echo /image.tar ;;
"skopeo login --authfile $KORYPH_RUN_DIR/auth.json --username ci --password-stdin registry.example.com")
	[ "$(cat)" = value-of-ref ] && echo 'logged in' | tee "$KORYPH_RUN_DIR/auth.json" ;;
"skopeo --insecure-policy copy --authfile $KORYPH_RUN_DIR/auth.json "\
'docker-archive:/image.tar docker://registry.example.com/app:latest')
	[ -s "$KORYPH_RUN_DIR/auth.json" ] && echo pushed ;;
'curl --fail --silent --show-error --config - https://deploy.example.com/hooks/app')
	cat ;;
"ssh -N -o ExitOnForwardFailure=yes -L $KORYPH_RUN_DIR/.s.PGSQL.5432:127.0.0.1:5432 db-host")
	exec 3>PROBE/started
	echo >"$KORYPH_RUN_DIR/.s.PGSQL.5432"
	exec cat PROBE/never >/dev/null 2>&1 ;;
"psql -h $KORYPH_RUN_DIR -U app -v ON_ERROR_STOP=1 -f migrations/next.sql app")
	[ "$PGPASSWORD" = value-of-ref ] && [ -e "$KORYPH_RUN_DIR/.s.PGSQL.5432" ] && echo connected ;;
'sleep 1') ;;
*) echo "unexpected: $call" >&2; exit 64 ;;
esac
`

// TestUseExamples: each script of the installed page, run as an action, does its work, and its tools get the credential
// only as the page says.
func TestUseExamples(t *testing.T) {
	page, err := fs.ReadFile(assets.FS, "docs/credentials.md")
	if err != nil {
		t.Fatal(err)
	}
	scripts := regexp.MustCompile("(?ms)^```sh\n(.*?)^```$").FindAllStringSubmatch(string(page), -1)
	if len(scripts) != 4 {
		t.Fatalf("the page has %d sh blocks, want 4", len(scripts))
	}
	a := newActor(t)
	stubs := &repo{t, filepath.Dir(a.tool("nix"))}
	for _, tool := range []string{"tofu", "nix-build", "skopeo", "curl", "ssh", "psql", "sleep"} {
		stubs.script(tool, strings.ReplaceAll(exampleStub, "PROBE", a.probe))
	}
	ended := a.background()
	for i, example := range []struct{ name, credential, want string }{
		{"host", "CLOUD_TOKEN", "host = \"new-host\"\n"},
		{"image", "REGISTRY_TOKEN", "logged in\npushed\n"},
		{"deploy", "DEPLOY_TOKEN", "header = \"Authorization: Bearer value-of-ref\"\ndata = \"revision=COMMIT\"\n"},
		{"database", "DB_PASSWORD", "connected\n"},
	} {
		t.Run(example.name, func(t *testing.T) {
			script := "scripts/" + example.name + ".sh"
			a.script(script, scripts[i][1])
			a.git("add", script)
			a.onMain("koryph.toml", fmt.Sprintf("[action.%s]\ncommand = [%q]\nfiles = [%q]\ncredentials = [%q]\n",
				example.name, script, script, example.credential))
			a.git("push", "-q", "origin", "main")
			a.vaults(strings.NewReplacer(`"pass"`, `"`+example.name+`"`, "show = []", `show = ["`+example.name+`"]`,
				"TOKEN", example.credential).Replace(a.entry(a.repo, "runner", "ref")))
			out, errs, code := a.split(t, a.koryph("use", example.name)...)
			if want := strings.Replace(example.want, "COMMIT", a.id(t, "main"), 1); code != 0 || out != want {
				t.Errorf("status %d, standard output %q, want %q; standard error:\n%s", code, out, want, errs)
			}
			a.gone(t, "copy")
		})
	}
	if !t.Failed() {
		ended(t)
	}
}
