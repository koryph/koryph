// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/koryph/koryph/assets"
)

// ownedPaths is the files koryph onboard writes, sorted as git lists them.
var ownedPaths = []string{".claude/settings.json", "AGENTS.md", "CLAUDE.md", "flake.lock", "flake.nix",
	"trust/approvers", "trust/authors"}

const bootstrapSubject = "chore: bring the repository under koryph"

// goodShell is what nix eval answers for a dev shell that passes.
const goodShell = `{"hook":"export A=1\nkoryph enter\n","koryph":["1.1.0"]}`

// nixStub stands in for nix. Beside it are calls, which it appends to, shell, which eval answers with, and, when a
// test sets them, lock-fails, no-doctor and no-harness. Like nix it reads only tracked files, and a lock only of its
// own flake.
const nixStub = `#!/bin/sh
here=$(dirname "$0")
shift 2
locked() {
	case " $* " in *" --no-update-lock-file "*) ;; *) echo "the lock may be updated" >&2; return 1 ;; esac
	git ls-files --error-unmatch flake.nix flake.lock >/dev/null || return 1
	[ "$(cat flake.lock)" = "locked $(git hash-object flake.nix)" ] && return
	echo "requires lock file changes but they're not allowed" >&2
	return 1
}
case $1 in
flake)
	echo "nix $*" >>"$here/calls"
	if [ -e "$here/lock-fails" ]; then echo "cannot fetch" >&2; exit 1; fi
	git ls-files --error-unmatch flake.nix >/dev/null || exit 1
	echo "locked $(git hash-object flake.nix)" >flake.lock
	git add -N flake.lock
	;;
eval)
	echo "nix eval" >>"$here/calls"
	locked "$@" && cat "$here/shell"
	;;
develop)
	locked "$@" || exit 1
	shift 3
	echo "in the dev shell: $*" >>"$here/calls"
	koryph enter
	if [ "$*" = "koryph doctor" ] && [ -e "$here/no-doctor" ]; then echo "cannot run" >&2; exit 1; fi
	if [ "$*" != "koryph role onboarder" ]; then exec "$@"; fi
	if [ -e "$here/no-harness" ]; then echo "no harness is listed" >&2; exit 3; fi
	;;
esac
`

const onboarderCall = "in the dev shell: koryph role onboarder"

// onboardable is an empty repository on main with an empty bare origin beside it, our approver's identity and key,
// and the stand-in for nix. A commit here and a push to origin join the stand-in's calls.
func onboardable(t *testing.T) *repo {
	beside := t.TempDir()
	r := &repo{t, filepath.Join(beside, "clone")}
	if err := os.Mkdir(r.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	r.git("init", "-q", "-b", "main")
	r.git("init", "-q", "--bare", "-b", "main", filepath.Join(beside, "origin.git"))
	r.git("remote", "add", "origin", filepath.Join(beside, "origin.git"))
	r.git("config", "user.name", "test")
	r.git("config", "user.email", "test@example.com")
	r.git("config", "user.signingkey", filepath.Join(keys, "key"))
	r.script("../stub/nix", nixStub)
	r.write("../stub/shell", goodShell)
	calls := filepath.Join(beside, "stub/calls")
	r.script(".git/hooks/post-commit", "#!/bin/sh\necho commit >>'"+calls+"'\n")
	r.script("../origin.git/hooks/post-receive", "#!/bin/sh\necho push >>'"+calls+"'\n")
	return r
}

func (r *repo) script(path, text string) {
	r.write(path, text)
	if err := os.Chmod(filepath.Join(r.dir, path), 0o755); err != nil {
		r.t.Fatal(err)
	}
}

// onboarding is the arguments that run koryph onboard with the stand-ins first on PATH.
func (r *repo) onboarding(env ...string) []string {
	stub := filepath.Join(filepath.Dir(r.dir), "stub")
	return append(append([]string{"PATH=" + stub + string(os.PathListSeparator) + os.Getenv("PATH")}, env...),
		"koryph", "onboard")
}

var confirmToken = regexp.MustCompile(`CONFIRM=[0-9a-f]{12}`)

// confirmation is the CONFIRM a first run here will ask for, read from a run in a copy: the commit's id is the same
// there, since the suite fixes the dates.
func (r *repo) confirmation(t *testing.T) string {
	copied := filepath.Join(t.TempDir(), "copy")
	if err := os.CopyFS(copied, os.DirFS(filepath.Dir(r.dir))); err != nil {
		t.Fatal(err)
	}
	twin := &repo{t, filepath.Join(copied, "clone")}
	out, _ := twin.try(twin.onboarding()...)
	token := confirmToken.FindString(out)
	if token == "" {
		t.Fatalf("no confirmation was asked for:\n%s", out)
	}
	r.calls()
	return token
}

// calls is what the stand-ins recorded, which they forget.
func (r *repo) calls() []string {
	lines := strings.Split(strings.TrimSpace(r.read("../stub/calls")), "\n")
	_ = os.Remove(filepath.Join(r.dir, "../stub/calls"))
	return lines
}

// byHand stages owned files that pass, each with its text in texts if it is there, and without those it maps to "".
func (r *repo) byHand(t *testing.T, texts map[string]string) {
	baseline, err := fs.ReadFile(assets.FS, "harness/claude/settings.json")
	if err != nil {
		t.Fatal(err)
	}
	stage := func(file, text string) {
		if own, ok := texts[file]; ok {
			text = own
		}
		if text != "" {
			r.stage(file, text)
		}
	}
	stage("AGENTS.md", "# Ours\n\nRead .koryph/AGENTS.md first.\n")
	stage("CLAUDE.md", "# Ours\n\n@AGENTS.md\n")
	stage(".claude/settings.json", string(baseline))
	stage("trust/approvers", "# ours\n"+signer(t, "a@example.com,test@example.com", "key"))
	stage("trust/authors", "# ours\n"+signer(t, "test@example.com", "author"))
	stage("flake.nix", "{ }\n")
	if r.read("flake.nix") != "" {
		stage("flake.lock", "locked "+r.ok(t, "hash-object", "flake.nix"))
	} else {
		stage("flake.lock", "locked\n")
	}
}

// published commits what is staged and puts main on origin, as an owner did before koryph onboard.
func (r *repo) published() {
	r.git("commit", "-q", "--allow-empty", "-m", "test: ours")
	r.git("push", "-q", "origin", "main")
}

// everything is the files outside .git, the index, the local branches and origin's.
func (r *repo) everything(t *testing.T) string {
	entries, _ := os.ReadDir(r.dir)
	var files []string
	for _, e := range entries {
		if e.Name() != ".git" {
			files = append(files, e.Name())
		}
	}
	return r.state(files...) + r.ok(t, "ls-files", "--stage") + r.ok(t, "for-each-ref", "refs/heads") +
		r.ok(t, "--git-dir", "../origin.git", "for-each-ref")
}

// refusedUnchanged runs args, which must be refused with each of wants in its output and change nothing.
func (r *repo) refusedUnchanged(t *testing.T, args []string, wants ...string) {
	t.Helper()
	before := r.everything(t)
	out, err := r.try(args...)
	if err == nil || !refusal.MatchString(out) {
		t.Errorf("not refused (%v):\n%s", err, out)
	}
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("the output does not hold %q:\n%s", want, out)
		}
	}
	if after := r.everything(t); after != before {
		t.Errorf("before:\n%s\nafter:\n%s", before, after)
	}
}

// onboarded runs koryph onboard, confirming when asked, which must start the onboarder with one bootstrap commit in
// all, on origin.
func (r *repo) onboarded(t *testing.T) {
	t.Helper()
	r.calls()
	out, err := r.try(r.onboarding()...)
	if token := confirmToken.FindString(out); token != "" {
		out, err = r.try(r.onboarding(token)...)
	}
	calls := r.calls()
	if err != nil || calls[len(calls)-1] != onboarderCall {
		t.Errorf("the onboarder did not start (%v), calls %q:\n%s", err, calls, out)
	}
	log := r.ok(t, "--git-dir", "../origin.git", "log", "--format=%s", "main")
	if strings.Count(log, bootstrapSubject+"\n") != 1 {
		t.Errorf("origin's main does not hold one bootstrap commit:\n%s", log)
	}
}

func TestOnboard(t *testing.T) {
	r := onboardable(t)
	confirm := r.confirmation(t)
	shell := []string{"in the dev shell: koryph setup", "in the dev shell: koryph doctor", onboarderCall}
	t.Run("an empty repository goes from nothing to the onboarder, in order", func(t *testing.T) {
		out := r.ok(t, r.onboarding(confirm)...)
		if calls := r.calls(); !slices.Equal(
			calls,
			append([]string{"nix flake lock", "commit", "nix eval", "push"}, shell...),
		) {
			t.Errorf("calls %q:\n%s", calls, out)
		}
	})
	t.Run("its one commit holds the owned files and is on origin", func(t *testing.T) {
		want := bootstrapSubject + "\n\n" + strings.Join(ownedPaths, "\n") + "\n"
		if got := r.ok(t, "log", "--format=%s", "--name-only", "main"); got != want {
			t.Errorf("main holds:\n%s", got)
		}
		main := r.id(t, "main")
		if at := r.ok(t, "ls-remote", "origin"); at != main+"\tHEAD\n"+main+"\trefs/heads/main\n" {
			t.Errorf("origin holds:\n%s", at)
		}
	})
	t.Run("the files name this release, the shared rules and the owner's key", func(t *testing.T) {
		for file, want := range map[string]string{
			"flake.nix":       "/" + filepath.Base(releases) + `/v1.2.3";`,
			"AGENTS.md":       ".koryph/AGENTS.md",
			"CLAUDE.md":       "@AGENTS.md\n",
			"trust/approvers": "\n" + signer(t, "test@example.com", "key"),
			"trust/authors":   "\n" + signer(t, "test@example.com", "key"),
		} {
			if text := r.read(file); !strings.Contains(text, want) {
				t.Errorf("%s does not hold %q:\n%s", file, want, text)
			}
		}
	})
	t.Run("doctor's config and trust pass", func(t *testing.T) {
		out, _ := r.try("koryph", "doctor")
		if !strings.Contains(out, "\nok    config: ") || !strings.Contains(out, "\nok    trust\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})
	again := func(t *testing.T) {
		before := r.everything(t)
		out := r.ok(t, r.onboarding()...)
		if calls := r.calls(); !slices.Equal(calls, append([]string{"nix eval"}, shell...)) {
			t.Errorf("calls %q:\n%s", calls, out)
		}
		if after := r.everything(t); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	}
	t.Run("a second run only runs setup and starts the onboarder", again)
	r.onMain("later.md", "later\n")
	r.write("untracked.md", "mine\n")
	r.calls()
	t.Run("also with a later local commit and an untracked file", again)
}

func TestOnboardPushesTheConfirmedCommit(t *testing.T) {
	t.Run("main moves during the scan", func(t *testing.T) {
		r := onboardable(t)
		confirm := r.confirmation(t)
		gitleaks, err := exec.LookPath("gitleaks")
		if err != nil {
			t.Fatal(err)
		}
		r.script("../stub/gitleaks", "#!/bin/sh\n'"+gitleaks+"' \"$@\" || exit\n"+
			"echo moved >moved.md\ngit add moved.md\ngit commit -q -m 'docs: move main'\n")
		out := r.ok(t, r.onboarding(confirm)...)
		pushed := strings.TrimSpace(r.ok(t, "--git-dir", "../origin.git", "rev-parse", "main"))
		if pushed != r.id(t, "main~1") || !strings.HasPrefix("CONFIRM="+pushed, confirm) ||
			!strings.Contains(out, "commit "+pushed+"\n") {
			t.Errorf("origin has %s, confirmed with %s:\n%s", pushed, confirm, out)
		}
	})
	t.Run("a secret in a first commit is found with log.showRoot off", func(t *testing.T) {
		r := onboardable(t)
		r.git("config", "log.showRoot", "false")
		r.byHand(t, map[string]string{"AGENTS.md": ".koryph/AGENTS.md\n" + leak})
		r.git("commit", "-q", "-m", bootstrapSubject)
		r.refusedUnchanged(t, r.onboarding("CONFIRM="+r.id(t, "main")), "looks like a secret")
		r.stage("AGENTS.md", ".koryph/AGENTS.md\n")
		r.git("commit", "-q", "--amend", "--no-edit")
		r.onboarded(t)
	})
	t.Run("no tag goes with it, whatever push.followTags says", func(t *testing.T) {
		r := onboardable(t)
		r.published()
		r.git("tag", "-a", "-m", "test", "reachable")
		r.git("config", "push.followTags", "true")
		r.onboarded(t)
		if tags := r.ok(t, "ls-remote", "--tags", "origin"); tags != "" {
			t.Errorf("origin holds tags:\n%s", tags)
		}
	})
}

func TestOnboardRefusals(t *testing.T) {
	development := filepath.Join(t.TempDir(), "koryph")
	if out, err := exec.Command("go", "build", "-ldflags", "-X main.version=1.2.3", "-o", development, "../../cmd/koryph").
		CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	t.Run("a development build", func(t *testing.T) {
		onboardable(t).refusedUnchanged(t, []string{development, "onboard"}, "this koryph is a development build")
	})
	for _, row := range []struct {
		name string
		// arrange changes a repository whose main holds a.txt and is on origin.
		arrange func(t *testing.T, r *repo)
		want    string
	}{
		{"a koryph.toml that does not load", func(_ *testing.T, r *repo) {
			r.stage("koryph.toml", "[\n")
			r.published()
		}, "koryph.toml on main does not parse"},
		{"a checkout off the main branch", func(_ *testing.T, r *repo) { r.git("switch", "-q", "-c", "other") },
			"the checkout is on 'other', not main"},
		{"no remote", func(_ *testing.T, r *repo) { r.git("remote", "remove", "origin") }, "there is no remote origin"},
		{"a remote that cannot be fetched", func(_ *testing.T, r *repo) {
			r.git("remote", "set-url", "origin", filepath.Join(r.dir, "../nowhere.git"))
		}, "origin cannot be reached ("},
		{"a main branch that cannot be fetched from a remote that answers", func(_ *testing.T, r *repo) {
			// git fetch must then write the branch it cannot lock.
			r.git("update-ref", "-d", "refs/remotes/origin/main")
			r.write(".git/refs/remotes/origin/main.lock", "")
		}, "origin cannot be fetched ("},
		{"no signing key", func(_ *testing.T, r *repo) { r.git("config", "--unset", "user.signingkey") },
			"there is no readable signing key"},
		{"a signing key without its public half", func(_ *testing.T, r *repo) {
			r.write("../alone", "private\n")
			r.git("config", "user.signingkey", "../alone")
		}, "is a readable SSH public key"},
		{"no user.email", func(_ *testing.T, r *repo) { r.git("config", "--unset", "user.email") },
			"git has no user.email"},
		{"a main branch behind origin's, also with a hook of koryph's", func(_ *testing.T, r *repo) {
			r.published()
			r.git("reset", "-q", "--hard", "HEAD~")
			r.git("koryph", "setup")
		}, "Next: git pull --ff-only origin main"},
		{"a main branch that diverged from origin's", func(_ *testing.T, r *repo) {
			r.published()
			r.git("reset", "-q", "--hard", "HEAD~")
			r.git("commit", "-q", "--allow-empty", "-m", "test: diverge")
		}, "main and origin's have diverged"},
		{"a hook of koryph's", func(_ *testing.T, r *repo) { r.git("koryph", "setup") },
			"installed before the bootstrap is on origin: applypatch-msg, commit-msg"},
		{"a hook of koryph's in a project that runs koryph already", func(t *testing.T, r *repo) {
			r.byHand(t, map[string]string{"CLAUDE.md": "", ".claude/settings.json": ""})
			r.published()
			r.git("koryph", "setup")
		}, "the project runs koryph already, and origin's main lacks CLAUDE.md, .claude/settings.json. " +
			"Next: add what is missing by a plan, then koryph role onboarder (owner)\n"},
		{"an untracked file outside the owned ones", func(_ *testing.T, r *repo) { r.write("docs/mine.md", "mine\n") },
			"outside the files koryph writes: docs/mine.md"},
		{"a staged change outside the owned ones", func(_ *testing.T, r *repo) { r.stage("a.txt", "b\n") },
			"outside the files koryph writes: a.txt"},
		{"a local commit of another file", func(_ *testing.T, r *repo) {
			r.stage("a.txt", "b\n")
			r.git("commit", "-q", "-m", "test: local")
		}, "main has commits of its own"},
		{"local commits with no main branch on origin", func(_ *testing.T, r *repo) {
			r.git("--git-dir", "../origin.git", "update-ref", "-d", "refs/heads/main")
		}, "main has commits of its own"},
		{"a local commit of AGENTS.md alone, the other files in the working tree", func(t *testing.T, r *repo) {
			r.byHand(t, nil)
			r.git("commit", "-q", "-m", "test: rules", "--", "AGENTS.md")
		}, "main has commits of its own"},
	} {
		t.Run(row.name, func(t *testing.T) {
			r := onboardable(t)
			r.stage("a.txt", "a\n")
			r.published()
			row.arrange(t, r)
			r.refusedUnchanged(t, r.onboarding(), row.want)
		})
	}
}

func TestOnboardPresent(t *testing.T) {
	// Without one owned file the bootstrap is not published.
	noClaude := map[string]string{"CLAUDE.md": ""}
	with := func(file, text string) map[string]string { return map[string]string{"CLAUDE.md": "", file: text} }
	// stopped leaves the files the command writes uncommitted, as a run that failed at its commit does.
	stopped := func(r *repo) {
		r.script(".git/hooks/pre-commit", "#!/bin/sh\nexit 1\n")
		r.fails(r.t, "the commit was refused", refusal, r.onboarding()...)
		r.remove(".git/hooks/pre-commit")
	}
	none := map[string]string{"AGENTS.md": "", "CLAUDE.md": "", ".claude/settings.json": "", "trust/approvers": "",
		"trust/authors": "", "flake.nix": "", "flake.lock": ""}
	for _, row := range []struct {
		name string
		// texts are byHand's, committed and on origin.
		texts map[string]string
		// shell is what nix eval answers in place of goodShell.
		shell string
		// edit changes the working tree or the index after that.
		edit  func(r *repo)
		wants []string
	}{
		{name: "AGENTS.md without the pointer", texts: with("AGENTS.md", "# Ours\n"),
			wants: []string{"AGENTS.md: AGENTS.md does not point at .koryph/AGENTS.md"}},
		{name: "settings without the baseline", texts: with(".claude/settings.json", "{}\n"),
			wants: []string{"      deny Bash(git push)\n", ".claude/settings.json: .claude/settings.json lacks baseline rules"}},
		{name: "approvers with another key", texts: with("trust/approvers", signer(t, "test@example.com", "other1")),
			wants: []string{"trust/approvers: no entry names " + strings.TrimSpace(signer(t, "test@example.com", "key"))}},
		{name: "approvers with another key, and the owner's in its comment",
			texts: with("trust/approvers", strings.TrimSpace(signer(t, "test@example.com", "other1"))+signer(t, "", "key")),
			wants: []string{"trust/approvers: no entry names ", "Next: correct them, commit and push, then"}},
		{name: "two files that lack something",
			texts: map[string]string{"CLAUDE.md": "See AGENTS.md\n", "trust/approvers": signer(t, "a@example.com", "key")},
			wants: []string{"CLAUDE.md: no line is @AGENTS.md", "trust/approvers: no entry names test@example.com"}},
		{name: "an edit not committed", texts: noClaude,
			edit:  func(r *repo) { r.write("AGENTS.md", "More of .koryph/AGENTS.md\n") },
			wants: []string{"AGENTS.md: it holds an edit that is not committed"}},
		{name: "an edit staged", texts: noClaude,
			edit:  func(r *repo) { r.stage("AGENTS.md", "More of .koryph/AGENTS.md\n") },
			wants: []string{"AGENTS.md: it holds an edit that is not committed"}},
		{name: "an edit staged, with the command's own text in the working tree", texts: noClaude,
			edit: func(r *repo) {
				r.stage("CLAUDE.md", "ours\n")
				r.write("CLAUDE.md", "@AGENTS.md\n")
			},
			wants: []string{"CLAUDE.md: what is staged differs from the working tree"}},
		{name: "a staged deletion", texts: noClaude,
			edit:  func(r *repo) { r.git("rm", "-q", "--cached", "AGENTS.md") },
			wants: []string{"AGENTS.md: its deletion is staged"}},
		{name: "a committed file deleted from the working tree", texts: noClaude,
			edit:  func(r *repo) { r.remove("AGENTS.md") },
			wants: []string{"AGENTS.md: it is deleted from the working tree"}},
		{name: "a published file that does not pass in the working tree",
			edit: func(r *repo) { r.write("AGENTS.md", "# Ours\n") },
			wants: []string{"AGENTS.md: it holds an edit that is not committed",
				"Next: correct them, through a plan where koryph's hooks are installed"}},

		{name: "a lock without a flake", texts: with("flake.nix", ""),
			wants: []string{"flake.lock: there is no flake.nix beside it"}},
		{name: "a flake without a lock", texts: with("flake.lock", ""),
			wants: []string{"flake.nix: it has no flake.lock"}},
		{name: "a lock of another flake", texts: with("flake.lock", "locked 0\n"),
			wants: []string{"requires lock file changes", "flake.nix: nix cannot evaluate .#devShells."}},
		{name: "a lock of another flake beside the flake the command wrote", texts: none,
			edit: func(r *repo) {
				stopped(r)
				r.stage("flake.lock", "locked 0\n")
			},
			wants: []string{"requires lock file changes", "flake.nix: nix cannot evaluate .#devShells."}},
		{name: "the command's flake and its lock untracked", texts: none,
			edit: func(r *repo) {
				stopped(r)
				r.git("reset", "-q")
			},
			wants: []string{"Next: git add flake.nix flake.lock"}},
		{name: "the command's lock alone untracked", texts: none,
			edit: func(r *repo) {
				stopped(r)
				r.git("rm", "-q", "--cached", "flake.lock")
			},
			wants: []string{"Next: git add flake.nix flake.lock"}},
		{name: "a dev shell whose koryph is too old", texts: noClaude,
			shell: `{"hook":"koryph enter","koryph":["1.0.0"]}`,
			wants: []string{"flake.nix: the dev shell's koryph 1.0.0 has no koryph onboard"}},
		{name: "a dev shell without koryph", texts: noClaude, shell: `{"hook":"koryph enter","koryph":[]}`,
			wants: []string{"flake.nix: the dev shell has no koryph among its packages"}},
		{name: "a dev shell that does not enter", texts: noClaude,
			shell: `{"hook":"echo koryph enter","koryph":["1.1.0"]}`,
			wants: []string{"flake.nix: no line of the dev shell's shellHook starts with koryph enter"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			r := onboardable(t)
			r.byHand(t, row.texts)
			r.published()
			if row.shell != "" {
				r.write("../stub/shell", row.shell)
			}
			if row.edit != nil {
				row.edit(r)
			}
			r.refusedUnchanged(t, r.onboarding(), row.wants...)
		})
	}
	baseline, _ := fs.ReadFile(assets.FS, "harness/claude/settings.json")
	lifted := strings.NewReplacer(`"Bash(koryph push)",`, "", `"Bash(npx *)",`, "").Replace(string(baseline))
	for _, row := range []struct {
		name, toml string
		texts      map[string]string
	}{
		{"with every present file passing only the absent one is written", "", noClaude},
		{"also with trust/authors naming nobody", "", with("trust/authors", "# ours\n")},
		{"also with baseline rules that koryph.toml lifts and waives", "[autonomy]\npush = \"delegate\"\n" +
			"[[harness.waive]]\nharness = \"claude\"\nrule = \"Bash(npx *)\"\nreason = \"ours\"\n",
			with(".claude/settings.json", lifted)},
	} {
		t.Run(row.name, func(t *testing.T) {
			r := onboardable(t)
			r.byHand(t, row.texts)
			r.stage("koryph.toml", row.toml)
			r.published()
			present := slices.DeleteFunc(slices.Clone(ownedPaths), func(p string) bool { return p == "CLAUDE.md" })
			before := r.state(present...)
			r.onboarded(t)
			if after := r.state(present...); after != before {
				t.Errorf("before:\n%s\nafter:\n%s", before, after)
			}
			if files := r.ok(t, "show", "--format=", "--name-only", "main"); files != "CLAUDE.md\n" {
				t.Errorf("the bootstrap commit holds:\n%s", files)
			}
		})
	}
}

func TestOnboardStops(t *testing.T) {
	uncommitted := func(t *testing.T, r *repo) {
		if _, err := r.try("rev-parse", "--verify", "HEAD"); err == nil || r.read("flake.nix") == "" {
			t.Errorf("something was committed, or the files are gone:\n%s", r.state("."))
		}
	}
	unpushed := func(t *testing.T, r *repo) {
		if at := r.ok(t, "ls-remote", "origin"); strings.Contains(at, r.id(t, "main")) {
			t.Errorf("origin holds the commit:\n%s", at)
		}
		if r.read(".git/hooks/pre-push") != "" {
			t.Error("koryph's hooks are installed")
		}
	}
	// unstarted is the state after the push: origin has the bootstrap commit and the onboarder has not started.
	unstarted := func(t *testing.T, r *repo) {
		if at := r.ok(t, "ls-remote", "origin", "main"); at != r.id(t, "main")+"\trefs/heads/main\n" {
			t.Errorf("origin does not hold the bootstrap commit:\n%s", at)
		}
		if calls := r.calls(); slices.Contains(calls, onboarderCall) {
			t.Errorf("the onboarder was started, calls %q", calls)
		}
	}
	for _, row := range []struct {
		name string
		// arrange puts the cause of the stop in an empty repository.
		arrange func(t *testing.T, r *repo)
		// unconfirmed is true for the row whose run is not confirmed.
		unconfirmed bool
		why         string
		// then is what the stop leaves, if the row checks it.
		then func(t *testing.T, r *repo)
		// fix removes the cause.
		fix func(t *testing.T, r *repo)
	}{
		{name: "the lock fails", why: "nix flake lock failed (exit status 1, output above)", then: uncommitted,
			arrange: func(_ *testing.T, r *repo) { r.write("../stub/lock-fails", "") },
			fix:     func(_ *testing.T, r *repo) { r.remove("../stub/lock-fails") }},
		{name: "the lock fails, and the files are untracked again", why: "nix flake lock failed",
			arrange: func(_ *testing.T, r *repo) { r.write("../stub/lock-fails", "") },
			fix: func(_ *testing.T, r *repo) {
				r.remove("../stub/lock-fails")
				r.git("reset", "-q")
			}},
		{name: "the commit fails", why: "the commit was refused", then: uncommitted,
			arrange: func(_ *testing.T, r *repo) { r.script(".git/hooks/pre-commit", "#!/bin/sh\nexit 1\n") },
			fix:     func(_ *testing.T, r *repo) { r.remove(".git/hooks/pre-commit") }},
		{name: "the commit fails, and the lock is only added with git add -N", why: "the commit was refused",
			arrange: func(_ *testing.T, r *repo) { r.script(".git/hooks/pre-commit", "#!/bin/sh\nexit 1\n") },
			fix: func(_ *testing.T, r *repo) {
				r.remove(".git/hooks/pre-commit")
				r.git("rm", "-q", "--cached", "flake.lock")
				r.git("add", "-N", "flake.lock")
			}},
		{name: "a commit hook adds another file", then: unpushed,
			why: "Next: turn off the commit hook that changed the commit, then commit and push every such change",
			arrange: func(_ *testing.T, r *repo) {
				r.script(".git/hooks/pre-commit", "#!/bin/sh\necho extra >extra.md\ngit add extra.md\n")
			},
			fix: func(_ *testing.T, r *repo) {
				r.remove(".git/hooks/pre-commit")
				r.git("add", "extra.md")
				r.git("push", "-q", "origin", "main")
			}},
		{name: "a commit hook rewrites an owned file", then: unpushed,
			why: "Next: turn off the commit hook that changed the commit, then correct them and git commit --amend",
			arrange: func(_ *testing.T, r *repo) {
				r.script(".git/hooks/pre-commit", "#!/bin/sh\necho wrong >CLAUDE.md\ngit add CLAUDE.md\n")
			},
			fix: func(_ *testing.T, r *repo) {
				r.remove(".git/hooks/pre-commit")
				r.git("restore", "CLAUDE.md")
				r.git("commit", "-q", "--amend", "--no-edit")
			}},
		{name: "a link to nowhere stands for an absent file", why: "cannot write CLAUDE.md (",
			arrange: func(_ *testing.T, r *repo) { r.link("../nowhere", "CLAUDE.md") },
			then: func(t *testing.T, r *repo) {
				if text := r.read("../nowhere"); text != "" {
					t.Errorf("written through the link:\n%s", text)
				}
			},
			fix: func(_ *testing.T, r *repo) { r.remove("CLAUDE.md") }},
		{name: "another file in an empty repository", why: "Next: commit and push every such change, then",
			arrange: func(_ *testing.T, r *repo) { r.write("a.txt", "a\n") },
			fix: func(_ *testing.T, r *repo) {
				r.git("add", "a.txt")
				r.published()
			}},
		{name: "a staged edit that the working tree lacks in an empty repository",
			why: "Next: git restore CLAUDE.md to keep what is staged, or git add CLAUDE.md",
			arrange: func(_ *testing.T, r *repo) {
				r.stage("CLAUDE.md", "ours\n@AGENTS.md\n")
				r.write("CLAUDE.md", "@AGENTS.md\n")
			},
			fix: func(t *testing.T, r *repo) {
				r.git("restore", "CLAUDE.md")
				if text := r.read("CLAUDE.md"); text != "ours\n@AGENTS.md\n" {
					t.Errorf("the staged edit is lost:\n%s", text)
				}
				r.published()
			}},
		{name: "the preflight fails", why: "fails a check of koryph doctor (above)", then: unpushed,
			arrange: func(t *testing.T, r *repo) {
				r.byHand(t, map[string]string{"CLAUDE.md": "",
					"trust/authors": signer(t, "test@example.com", "key") + "not a key\n"})
				r.published()
			},
			fix: func(t *testing.T, r *repo) {
				r.stage("trust/authors", signer(t, "test@example.com", "key"))
				r.git("commit", "-q", "--amend", "--no-edit")
			}},
		{name: "the push is not confirmed", unconfirmed: true, why: "no terminal to confirm on", then: unpushed},
		{name: "a correction of the pending commit is not committed", why: "Next: git commit --amend -- AGENTS.md",
			arrange: func(t *testing.T, r *repo) {
				r.fails(t, "no terminal to confirm on", refusal, r.onboarding()...)
				r.write("AGENTS.md", "Ours: .koryph/AGENTS.md\n")
			},
			then: unpushed,
			fix: func(t *testing.T, r *repo) {
				r.git("commit", "-q", "--amend", "--no-edit", "--", "AGENTS.md")
			}},
		{name: "origin refuses the push", why: "origin did not take the push", then: unpushed,
			arrange: func(_ *testing.T, r *repo) { r.script("../origin.git/hooks/pre-receive", "#!/bin/sh\nexit 1\n") },
			fix:     func(_ *testing.T, r *repo) { r.remove("../origin.git/hooks/pre-receive") }},
		{name: "setup stops with some hooks installed", why: "koryph setup did not succeed in the dev shell",
			arrange: func(t *testing.T, r *repo) {
				r.link("nowhere/pre-push", ".git/hooks/pre-push")
			},
			then: func(t *testing.T, r *repo) {
				if r.read(".git/hooks/pre-commit") == "" || r.read(".git/hooks/applypatch-msg") != "" {
					t.Error("setup did not stop between two hooks")
				}
				unstarted(t, r)
			},
			fix: func(_ *testing.T, r *repo) { r.remove(".git/hooks/pre-push") }},
		{name: "setup stops after its hooks", why: "koryph setup did not succeed in the dev shell",
			arrange: func(t *testing.T, r *repo) {
				t.Setenv("XDG_CONFIG_HOME", filepath.Join(r.dir, "../config"))
				r.tiers("[\n")
			},
			then: func(t *testing.T, r *repo) {
				if r.read(".git/hooks/applypatch-msg") == "" {
					t.Error("setup stopped before its last hook")
				}
				unstarted(t, r)
			},
			fix: func(_ *testing.T, r *repo) { r.tiers("") }},
		{name: "the entry leaves a tracked .koryph/ with a file missing", why: "did not complete .koryph/", then: unstarted,
			arrange: func(t *testing.T, r *repo) {
				if err := os.CopyFS(filepath.Join(r.dir, ".koryph"), assets.FS); err != nil {
					t.Fatal(err)
				}
				r.write(".koryph/VERSION", "1.2.3 abc1234\n")
				r.remove(".koryph/roles/implementer.md")
				r.git("add", ".koryph")
				r.published()
			},
			fix: func(_ *testing.T, r *repo) {
				r.git("rm", "-q", "-r", "--cached", ".koryph")
				r.git("commit", "-q", "--no-verify", "-m", "test: no generated files")
			}},
		{name: "doctor's version check is skipped", why: "Next: remove its [[doctor.skip]] entry from koryph.toml",
			arrange: func(_ *testing.T, r *repo) {
				r.stage("koryph.toml", "[[doctor.skip]]\ncheck = \"version\"\nreason = \"ours\"\n")
				r.published()
			},
			fix: func(_ *testing.T, r *repo) { r.onMain("koryph.toml", "") }},
		{name: "doctor does not run", why: "gave no version line in the dev shell (exit status 1, output above)",
			arrange: func(_ *testing.T, r *repo) { r.write("../stub/no-doctor", "") },
			fix:     func(_ *testing.T, r *repo) { r.remove("../stub/no-doctor") }},
		{name: "a harness is missing", why: "no harness is listed",
			arrange: func(_ *testing.T, r *repo) { r.write("../stub/no-harness", "") },
			fix:     func(_ *testing.T, r *repo) { r.remove("../stub/no-harness") }},
	} {
		t.Run(row.name, func(t *testing.T) {
			r := onboardable(t)
			if row.arrange != nil {
				row.arrange(t, r)
			}
			out, err := r.try(r.onboarding()...)
			if token := confirmToken.FindString(out); token != "" && !row.unconfirmed {
				out, err = r.try(r.onboarding(token)...)
			}
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 3 || !strings.Contains(out, row.why) {
				t.Errorf("not stopped with %q and status 3 (%v):\n%s", row.why, err, out)
			}
			if row.then != nil {
				row.then(t, r)
			}
			if row.fix != nil {
				row.fix(t, r)
			}
			r.onboarded(t)
		})
	}
}
