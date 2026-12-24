// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package job

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/BurntSushi/toml"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
)

// readScript becomes an action's command, each credential's variable holding its value in place of its reference. It
// gets the credentials' names, the kept variables' names, the number of the vault tool's words, those words and the
// command. The shell drops the newlines a value ends in, which is meant: a tool's print adds one.
// No value is a word of a command line, and its own variables cannot be the dev shell's.
const readScript = `set -eu
KORYPH_NAMES=$1 KORYPH_KEPT=$2 KORYPH_WORDS=$3
shift 3
# Runs the first words of those given, the tool's, with the reference: they go behind the command's, which then go.
read_value() {
	KORYPH_LEFT=$KORYPH_WORDS
	while [ "$KORYPH_LEFT" -gt 0 ]; do
		set -- "$@" "$1"
		shift
		KORYPH_LEFT=$((KORYPH_LEFT - 1))
	done
	shift $(($# - KORYPH_WORDS))
	"$@" "$KORYPH_REFERENCE"
}
# The tool gets no credential's variable, which it could take for its own sign-in: unset ends a variable's export.
for KORYPH_NAME in $KORYPH_NAMES; do
	eval "KORYPH_REFERENCE=\$$KORYPH_NAME"
	unset "$KORYPH_NAME"
	eval "$KORYPH_NAME=\$KORYPH_REFERENCE"
done
for KORYPH_NAME in $KORYPH_NAMES; do
	eval "KORYPH_REFERENCE=\$$KORYPH_NAME"
	eval "$KORYPH_NAME=\$(read_value \"\$@\")"
done
unset $KORYPH_KEPT
export $KORYPH_NAMES
shift "$KORYPH_WORDS"
exec "$@"
`

// Credentials is the user's half of every action, their credentials.toml.
type Credentials struct {
	file  string
	Vault map[string]vault
	// By the clone's common git directory, which its worktrees share.
	Project map[string]struct {
		Vault       string
		Allow, Show []string
		// The reference each credential's name leads to.
		Credentials map[string]string
	}
}

// vault is how a vault's own tool is run: run starts a command, and read prints the value of the reference that follows
// it. keep names the variables of the caller's that the tool needs.
type vault struct{ Run, Read, Keep []string }

// grant is what the user gives an action: a vault, the reference of each credential, and whether its output is shown.
type grant struct {
	vault
	references map[string]string
	shown      bool
}

// ReadCredentials reads the credentials.toml of the user whose home directory is home, wherever XDG_CONFIG_HOME leads;
// without the file no action is allowed.
func ReadCredentials(home string) (Credentials, error) {
	c := Credentials{file: filepath.Join(home, ".config/koryph/credentials.toml")}
	_, err := toml.DecodeFile(c.file, &c)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		// The parser's words can quote the file.
		return c, report.Refuse("to use credentials", c.file+" cannot be read as TOML of vaults and projects",
			"correct it", "owner")
	}
	return c, nil
}

// grant is what the file gives action a, called name, in the clone whose common git directory is common, or the refusal
// that says what is missing.
func (c Credentials) grant(common, name string, a settings.Action) (grant, error) {
	refuse := func(why string) (grant, error) {
		return grant{}, report.Refuse("the action '"+name+"'", why, "correct "+c.file, "owner")
	}
	p, ok := c.Project[common]
	if !ok {
		return refuse(fmt.Sprintf("%s has no entry for this clone, [project.%q]", c.file, common))
	}
	if !slices.Contains(p.Allow, name) {
		return refuse("allow in " + c.file + " does not list it for this clone")
	}
	for _, credential := range a.Credentials {
		if p.Credentials[credential] == "" {
			return refuse(c.file + " has no reference for " + credential + " in this clone")
		}
	}
	v := c.Vault[p.Vault]
	if (len(v.Run) == 0) == (len(v.Read) == 0) {
		return refuse("the vault '" + p.Vault + "' in " + c.file + " needs one of run and read")
	}
	tool := slices.Concat(v.Run, v.Read)[0]
	if _, err := exec.LookPath(tool); err != nil || !filepath.IsAbs(tool) {
		return refuse("the tool '" + tool + "' of the vault '" + p.Vault + "' is no absolute path of an executable")
	}
	for _, kept := range v.Keep {
		if settings.SetByKoryph(kept) || slices.Contains(a.Credentials, kept) {
			return refuse("the vault '" + p.Vault + "' keeps " + kept + ", which koryph sets for the action")
		}
	}
	// Only a tool that runs the command can mask what it prints.
	return grant{v, p.Credentials, len(v.Run) > 0 && slices.Contains(p.Show, name)}, nil
}

// Pushed is r reading main's policy at the commit the clone knows as origin's main branch, and the actions there; its
// MainID is empty, and there are none, where the clone knows no such commit.
func Pushed(r *git.Repo) (*git.Repo, map[string]settings.Action, error) {
	id, _, err := r.Run("rev-parse", "--quiet", "--verify", "refs/remotes/origin/"+r.Main+"^{commit}")
	if err != nil {
		return nil, nil, err
	}
	at := *r
	at.MainID = strings.TrimSpace(id)
	c, _, err := settings.Policy(&at)
	return &at, c.Action, err
}

// RequireFiles refuses action a, called name, unless each file it names is a regular file of the pushed main branch.
func RequireFiles(at *git.Repo, name string, a settings.Action) error {
	for _, file := range a.Files {
		entry, err := at.Must("ls-tree", at.MainID, "--", file)
		if err != nil {
			return err
		}
		// A directory's or a link's entry would not protect what it leads to.
		if !strings.HasPrefix(entry, "100") {
			return report.Refuse("the action '"+name+"'", file+" is no regular file of origin's "+at.Main,
				"correct the action's files in koryph.toml through a plan", "owner")
		}
	}
	return nil
}

// Configured reports whether c allows action a, called name, in the clone whose common git directory is common. Its
// error says what c lacks for it, by the checks Use makes; it starts no vault tool.
func (c Credentials) Configured(common, name string, a settings.Action) (allowed bool, err error) {
	if !slices.Contains(c.Project[common].Allow, name) {
		return false, nil
	}
	_, err = c.grant(common, name, a)
	return true, err
}

// Use runs the action words name from the commit the clone knows as origin's main branch and returns its exit status.
// home is the user's home directory and caller the environment koryph was started with; koryph's own is by then
// the one every child gets.
func Use(r *git.Repo, o report.IO, home string, caller, words []string) (int, error) {
	name := strings.Join(words, " ")
	if len(words) > 1 {
		return 0, report.Refuse("the action '"+words[0]+"'", "it takes no arguments", "koryph use "+words[0]+
			"; another variant is another action in koryph.toml", "you")
	}
	at, actions, err := Pushed(r)
	if err != nil {
		return 0, err
	}
	if at.MainID == "" {
		return 0, report.Refuse("the action '"+name+"'", "this clone knows no branch "+r.Main+" of origin",
			"git fetch origin", "you")
	}
	action, ok := actions[name]
	if !ok {
		return 0, report.Refuse(
			"the action '"+name+"'",
			fmt.Sprintf("koryph.toml on origin's %s has no action of that name; "+
				"its actions: %s", r.Main, cmp.Or(strings.Join(slices.Sorted(maps.Keys(actions)), ", "), "none")),
			"koryph use ACTION",
			"you",
		)
	}
	if err := RequireFiles(at, name, action); err != nil {
		return 0, err
	}
	c, err := ReadCredentials(home)
	if err != nil {
		return 0, err
	}
	g, err := c.grant(r.Common, name, action)
	if err != nil {
		return 0, err
	}
	return perform(at, o, name, action, g, caller)
}

// perform runs action a, called name, in a copy of at's commit with what g gives it, and removes the copy.
func perform(
	at *git.Repo,
	o report.IO,
	name string,
	a settings.Action,
	g grant,
	caller []string,
) (code int, err error) {
	signals := catch()
	signal.Notify(signals, syscall.SIGQUIT)
	top, err := os.MkdirTemp("", "koryph-use-")
	if err != nil {
		return 0, report.Fail("cannot make a directory for the action: %v", err)
	}
	defer func() {
		if left := os.RemoveAll(top); left != nil {
			code, err = 0, report.Undone(err, report.Fail("cannot remove the action's directory: %v", left), top)
		}
	}()
	// Nix takes no path through a link, as the system's temporary directory can be.
	dir, err := filepath.EvalSymlinks(top)
	clone, private := filepath.Join(dir, "clone"), filepath.Join(dir, "run")
	if err := errors.Join(err, os.Mkdir(clone, 0o700), os.Mkdir(private, 0o700)); err != nil {
		return 0, report.Fail("cannot make a directory for the action: %v", err)
	}
	hidden := "; its output is hidden"
	if g.shown {
		hidden = ""
	}
	report.Progress(o.Err, o.Log, "use", fmt.Sprintf("%s at %.12s, origin's %s%s", name, at.MainID, at.Main, hidden))

	// step runs cmd in the clone, unless a signal came before it, and ends what cmd leaves running, which may still
	// hold a credential. In a session of its own nothing can ask at the terminal.
	step := func(what report.Command, cmd *exec.Cmd) (int, bool, error) {
		select {
		case stop := <-signals:
			return 128 + int(stop.(syscall.Signal)), true, nil
		default:
		}
		cmd.Dir, cmd.SysProcAttr = clone, &syscall.SysProcAttr{Setsid: true}
		done := o.Child(what)
		if err := cmd.Start(); err != nil {
			done(err)
			return 0, false, err
		}
		code, stopped, waited := wait(cmd, signals)
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		done(waited)
		return code, stopped, nil
	}
	env := filepath.Join(dir, "env")
	for _, words := range [][]string{
		{"git", "init", "--quiet", "--initial-branch", at.Main},
		{"git", "fetch", "--quiet", "--no-tags", at.Common, at.MainID},
		{"git", "reset", "--quiet", "--hard", at.MainID},
		{"nix", "develop", "--no-update-lock-file", "--command", "sh", "-c", `env -0 >"$0"`, env},
	} {
		cmd := exec.Command(words[0], words[1:]...)
		// No credential is there yet, so what a step says is shown.
		cmd.Env, cmd.Stdout, cmd.Stderr = append(os.Environ(), "TMPDIR="+private), o.Err, o.Err
		if code, stopped, err := step(report.Exec(cmd), cmd); err != nil {
			return 0, report.Fail("cannot prepare the action %s: %v", name, err)
		} else if stopped {
			return code, nil
		} else if code != 0 {
			return 0, report.Fail("cannot prepare the action %s: %s %s exited %d", name, words[0], words[1], code)
		}
	}
	shell, err := os.ReadFile(env)
	if err != nil {
		return 0, report.Fail("cannot read the dev shell of the action %s: %v", name, err)
	}

	cmd := g.command(a)
	cmd.Env = append(strings.Split(strings.TrimSuffix(string(shell), "\x00"), "\x00"), "KORYPH_RUN_DIR="+private,
		"TMP="+private, "TEMP="+private, "TMPDIR="+private, "TEMPDIR="+private)
	for _, credential := range a.Credentials {
		cmd.Env = append(cmd.Env, credential+"="+g.references[credential])
	}
	for _, variable := range caller {
		if kept, _, _ := strings.Cut(variable, "="); slices.Contains(g.Keep, kept) {
			cmd.Env = append(cmd.Env, variable)
		}
	}
	// A stream left unset is /dev/null itself, so hidden output never passes through koryph.
	if g.shown {
		cmd.Stdout, cmd.Stderr = o.Out, o.Err
	}
	code, _, err = step(report.Job(clone, name), cmd)
	if err != nil {
		return 0, report.Fail("cannot start the action %s: %v", name, err)
	}
	return code, nil
}

// command is the vault's tool giving action a's command its credentials, without the variables kept for the tool.
func (v vault) command(a settings.Action) *exec.Cmd {
	if len(v.Run) > 0 {
		words := append(slices.Clone(v.Run[1:]), "env")
		for _, kept := range v.Keep {
			words = append(words, "-u", kept)
		}
		return exec.Command(v.Run[0], append(words, a.Command...)...)
	}
	// Each name once: a second reading would take the value for the reference.
	names := slices.Compact(slices.Sorted(slices.Values(a.Credentials)))
	words := []string{"-c", readScript, "koryph", strings.Join(names, " "), strings.Join(v.Keep, " "),
		strconv.Itoa(len(v.Read))}
	return exec.Command("sh", slices.Concat(words, v.Read, a.Command)...)
}
