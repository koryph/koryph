// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package doctor

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/release"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
)

// onboardSince is the first release with koryph onboard: the least a project's dev shell may hold.
const onboardSince = "1.1.0"

// flakeText is the flake.nix a project gets, with koryph's input in place of %s.
const flakeText = `{
  inputs.koryph.url = "%s";
  inputs.nixpkgs.follows = "koryph/nixpkgs";

  outputs =
    { nixpkgs, koryph, ... }:
    {
      devShells = builtins.mapAttrs (system: packages: {
        default = nixpkgs.legacyPackages.${system}.mkShell {
          packages = [ packages.koryph ];
          shellHook = "koryph enter";
        };
      }) koryph.packages;
    };
}
`

// shellFacts is the Nix function that reads from a dev shell its shell hook and the versions of its koryph packages.
const shellFacts = `s: { hook = s.shellHook or ""; koryph = map (p: p.version or "") ` +
	`(builtins.filter (p: (p.pname or "") == "koryph") ((s.nativeBuildInputs or []) ++ (s.buildInputs or []))); }`

// ownedFile is one of the files a project owns and koryph onboard writes when absent.
type ownedFile struct {
	path string
	// text is what the command writes; empty for flake.lock, which nix writes.
	text string
	// check says why a committed file does not pass; nil for the flake and its lock, which flakeLacks judges together.
	check func() (string, error)
}

// onboarding is one run of koryph onboard: doctor's checks, and what the run found.
type onboarding struct {
	*doctor
	// email and key are the owner's user.email and the public half of their signing key, its type and its data.
	email, key string
	// remote is the commit of origin's main branch, empty when origin has none.
	remote string
	files  []ownedFile
	paths  []string
	// committed is the owned files the local main branch holds, and changes what git status says of each changed path:
	// two letters, the index against the commit, then the working tree against the index.
	committed []string
	changes   map[string]string
}

// bootstrap is how far the bootstrap commit has come.
type bootstrap int

const (
	bootstrapAbsent bootstrap = iota
	bootstrapPending
	bootstrapPublished
)

// Onboard brings the repository under koryph: it writes the files the project owns where they are absent, commits
// them, pushes that commit once confirmed, runs koryph setup and becomes koryph role onboarder. repository is koryph's
// address and running the version of this koryph, empty in a development build.
func Onboard(r *git.Repo, o report.IO, assets fs.FS, stamp, repository, running string) error {
	b := &onboarding{doctor: &doctor{r: r, o: o, assets: assets, stamp: stamp}}
	if err := b.requireStart(running); err != nil {
		return err
	}
	b.listFiles(repository, running)
	found, err := b.judge()
	if err != nil {
		return err
	}
	if found == bootstrapAbsent {
		if err := b.commit(); err != nil {
			return err
		}
		// A commit hook of the project's may have changed the commit, so it is judged as a rerun would judge it.
		if b.c, err = ksettings.Load(b.r); err != nil {
			return err
		}
		if found, err = b.judge(); err != nil {
			return afterHook(err)
		}
	}
	if found != bootstrapPublished {
		if err := b.publish(); err != nil {
			return err
		}
	}
	return b.startRole()
}

// judge is how far the bootstrap has come, with every file it needs passing, or why the command cannot go on.
func (b *onboarding) judge() (bootstrap, error) {
	found, err := b.find()
	if err != nil {
		return 0, err
	}
	return found, b.checkFiles(found)
}

// afterHook is err, a refusal of the commit just made, with the hook that may have changed it in its next step.
func afterHook(err error) error {
	if refusal, ok := errors.AsType[report.Refusal](err); ok {
		refusal.Next = "turn off the commit hook that changed the commit, then " + refusal.Next
		return refusal
	}
	return err
}

// refuse is the onboarding's refusal, whose next step is the owner's and ends in running the command again.
func (b *onboarding) refuse(why, next string) error {
	return report.Refuse("the onboarding", why, next+", then koryph onboard again", "owner")
}

// step runs a command on the terminal, refusing with why and next when it fails.
func (b *onboarding) step(why, next string, args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = b.r.Top, os.Stdin, b.o.Out, b.o.Err
	if err := b.o.Run(cmd); err != nil {
		return b.refuse(fmt.Sprintf("%s (%v, output above)", why, err), next)
	}
	return nil
}

// progress says that a long step starts.
func (b *onboarding) progress(text string) { report.Progress(b.o.Err, b.o.Log, "onboard", text) }

// nix is the command line of nix with args.
func nix(args ...string) []string {
	return append([]string{"nix", "--extra-experimental-features", "nix-command flakes"}, args...)
}

// inShell is the command line that runs args in the project's dev shell.
func inShell(args ...string) []string {
	return append(nix("develop", "--no-update-lock-file", "--command"), args...)
}

// requireStart refuses what stops the command whatever the bootstrap's state, and reads the settings, origin's main
// branch and the owner's identity.
func (b *onboarding) requireStart(running string) error {
	if running == "" {
		return b.refuse("this koryph is a development build, and the project's flake needs a release's tag",
			"take a release of koryph")
	}
	var err error
	b.c, err = ksettings.Load(b.r)
	// Without a main branch there is no koryph.toml to correct: the checkout is off it, as the next check says.
	if err != nil && b.r.MainID != "" {
		if failure, ok := errors.AsType[report.Failure](err); ok {
			return b.refuse(failure.Why, "correct koryph.toml on "+b.r.Main+" and push it")
		}
		return err
	}
	branch, err := b.r.Branch()
	if err != nil {
		return err
	}
	if branch != b.r.Main {
		return b.refuse("the checkout is on '"+branch+"', not "+b.r.Main,
			"git switch "+b.r.Main+", or git config koryph.main <branch> where the main branch has another name")
	}
	if err := b.fetch(); err != nil {
		return err
	}
	return b.identify()
}

// fetch fetches origin's main branch, if it has one.
func (b *onboarding) fetch() error {
	if _, code, err := b.r.Run("remote", "get-url", "origin"); err != nil {
		return err
	} else if code != 0 {
		return b.refuse("there is no remote origin", "git remote add origin <url>")
	}
	b.progress("fetching origin's " + b.r.Main)
	listed, unreached, err := b.r.LsRemote("origin", b.r.MainRef())
	if err != nil {
		return err
	}
	if unreached != "" {
		return b.refuse("origin cannot be reached ("+unreached+")", "fix what git reports")
	}
	if listed == "" {
		return nil
	}
	tracking := "refs/remotes/origin/" + b.r.Main
	if _, err := b.r.Must("fetch", "--quiet", "origin", "+"+b.r.MainRef()+":"+tracking); err != nil {
		return b.refuse("origin cannot be fetched ("+report.Why(err)+")", "fix what git reports")
	}
	id, err := b.r.Must("rev-parse", "--verify", tracking)
	b.remote = strings.TrimSpace(id)
	return err
}

// identify reads the owner's signing key and user.email.
func (b *onboarding) identify() error {
	file, err := b.r.SigningKey("the onboarding")
	if err != nil {
		return err
	}
	if b.key = publicHalf(file); b.key == "" {
		return b.refuse("neither "+file+".pub nor "+file+" is a readable SSH public key",
			"write the signing key's public half to "+file+".pub")
	}
	email, _, err := b.r.Run("config", "--get", "user.email")
	if err != nil {
		return err
	}
	if b.email = strings.TrimSpace(email); b.email == "" {
		return b.refuse("git has no user.email", "git config user.email <address>")
	}
	return nil
}

// publicHalf is the type and data of the public key beside the signing key file, or in it; empty without one.
func publicHalf(file string) string {
	for _, name := range []string{file + ".pub", file} {
		text, _ := os.ReadFile(name)
		if key := publicKey(string(text)); key != "" {
			return key
		}
	}
	return ""
}

// publicKey is the type and data of the first public key in text, where a comment after a key may hold another.
func publicKey(text string) string {
	key := regexp.MustCompile(`(?:^|\s)((?:ssh|ecdsa|sk)-\S+\s+[A-Za-z0-9+/]+=*)(?:\s|$)`).FindStringSubmatch(text)
	if key == nil {
		return ""
	}
	return strings.Join(strings.Fields(key[1]), " ")
}

// listFiles is the table of the owned files: each path, what the command writes and the check of a committed one.
func (b *onboarding) listFiles(repository, running string) {
	baseline, _ := fs.ReadFile(b.assets, "harness/claude/settings.json")
	address := strings.TrimSuffix(strings.TrimSuffix(repository, "/"), ".git")
	input := "github:" + path.Base(path.Dir(address)) + "/" + path.Base(address) + "/v" + running
	format := "# Read from the main branch. Format: ssh-keygen(1) ALLOWED SIGNERS.\n" + b.email + " " + b.key + "\n"
	b.files = []ownedFile{
		{"flake.nix", fmt.Sprintf(flakeText, input), nil},
		{"flake.lock", "", nil},
		{
			"AGENTS.md",
			"Agent rules shared by every project: [.koryph/AGENTS.md](.koryph/AGENTS.md). Read them first.\n",
			b.pointer,
		},
		{"CLAUDE.md", "@AGENTS.md\n", b.claudeImport},
		{".claude/settings.json", string(baseline), b.claude},
		{
			"trust/approvers",
			"# Keys whose SSH signature approves a plan; approvers may also author commits.\n" + format,
			func() (string, error) { return "", b.requireTrusted("trust/approvers", b.key) },
		},
		{
			"trust/authors",
			"# Identities that may author commits, besides trust/approvers.\n" + format,
			func() (string, error) { return "", b.requireTrusted("trust/authors", "") },
		},
	}
	for _, f := range b.files {
		b.paths = append(b.paths, f.path)
	}
}

// claudeImport checks that CLAUDE.md imports AGENTS.md.
func (b *onboarding) claudeImport() (string, error) {
	text, _ := os.ReadFile(filepath.Join(b.r.Top, "CLAUDE.md"))
	for line := range strings.Lines(string(text)) {
		if strings.TrimSpace(line) == "@AGENTS.md" {
			return "", nil
		}
	}
	return "", finding("no line is @AGENTS.md", "add that line", "owner")
}

// requireTrusted checks that an entry of the trust list file names the owner's user.email, with key unless it is empty.
func (b *onboarding) requireTrusted(file, key string) error {
	text, _ := os.ReadFile(filepath.Join(b.r.Top, file))
	for line := range strings.Lines(string(text)) {
		entry := strings.Fields(line)
		if len(entry) == 0 || !slices.Contains(strings.Split(entry[0], ","), b.email) {
			continue
		}
		if key == "" || publicKey(line) == key {
			return nil
		}
	}
	return finding("no entry names "+strings.TrimSpace(b.email+" "+key), "add the entry "+b.email+" "+b.key, "owner")
}

// held is the owned files commit holds, none for an empty commit.
func (b *onboarding) held(commit string) ([]string, error) {
	if commit == "" {
		return nil, nil
	}
	out, err := b.r.Must(append([]string{"ls-tree", "--name-only", commit, "--"}, b.paths...)...)
	return strings.Fields(out), err
}

// contains is whether commit has ancestor in its history; an empty commit has only the empty one.
func (b *onboarding) contains(commit, ancestor string) (bool, error) {
	if commit == "" || ancestor == "" {
		return ancestor == "", nil
	}
	_, code, err := b.r.Run("merge-base", "--is-ancestor", ancestor, commit)
	return code == 0, err
}

// find is how far the bootstrap has come, from the local main branch and origin's, or why it cannot go on. A published
// bootstrap is found first: the hooks and the clone's later work then do not count.
func (b *onboarding) find() (bootstrap, error) {
	local := b.r.MainID
	if err := b.readChanges(); err != nil {
		return 0, err
	}
	if current, err := b.contains(local, b.remote); err != nil {
		return 0, err
	} else if !current {
		return 0, b.refuseOutdated()
	}
	published, err := b.held(b.remote)
	if err != nil {
		return 0, err
	}
	if len(published) == len(b.files) {
		return bootstrapPublished, nil
	}
	if err := b.refuseHooks(published); err != nil {
		return 0, err
	}
	if err := b.refuseOtherChanges(); err != nil {
		return 0, err
	}
	if local == b.remote {
		return bootstrapAbsent, nil
	}
	if pending, err := b.isBootstrap(local); err != nil {
		return 0, err
	} else if !pending {
		return 0, b.refuse(b.r.Main+" has commits of its own that origin's lacks",
			"push them by origin's rules, or drop them")
	}
	return bootstrapPending, b.refuseCorrections()
}

// readChanges reads what the main branch, which is checked out, holds of the owned files and what has changed since.
func (b *onboarding) readChanges() (err error) {
	if b.committed, err = b.held(b.r.MainID); err != nil {
		return err
	}
	status, err := b.r.Must("--no-optional-locks", "status", "--porcelain=v1", "--untracked-files=all", "--no-renames")
	b.changes = map[string]string{}
	for line := range strings.Lines(status) {
		// A file deleted in the index alone has a second line, as untracked; the first one counts.
		if file := strings.TrimSpace(line[3:]); b.changes[file] == "" {
			b.changes[file] = line[:2]
		}
	}
	return err
}

// refuseOutdated is the refusal of a local main branch that lacks a commit of origin's.
func (b *onboarding) refuseOutdated() error {
	behind, err := b.contains(b.remote, b.r.MainID)
	if err != nil {
		return err
	}
	if behind {
		return b.refuse(b.r.Main+" is behind origin's", "git pull --ff-only origin "+b.r.Main)
	}
	return b.refuse(b.r.Main+" and origin's have diverged", "reconcile the two")
}

// refuseHooks refuses a clone with a hook that calls koryph: the bootstrap commit and its push would be stopped.
// published is the owned files on origin's main branch. With trust/approvers there a plan can be approved, so the
// project runs koryph already and keeps its hooks.
func (b *onboarding) refuseHooks(published []string) error {
	dir, err := b.r.CommonDir("hooks")
	if err != nil {
		return err
	}
	var calls []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if text, _ := os.ReadFile(filepath.Join(dir, e.Name())); strings.Contains(string(text), "koryph hook") {
			calls = append(calls, e.Name())
		}
	}
	if calls == nil {
		return nil
	}
	if slices.Contains(published, "trust/approvers") {
		absent := slices.DeleteFunc(slices.Clone(b.paths), func(p string) bool { return slices.Contains(published, p) })
		return report.Refuse("the onboarding", "the project runs koryph already, and origin's "+b.r.Main+" lacks "+
			strings.Join(absent, ", "), "add what is missing by a plan, then koryph role onboarder", "owner")
	}
	return b.refuse("hooks of koryph's are installed before the bootstrap is on origin: "+strings.Join(calls, ", "),
		"remove their koryph hook calls from "+dir)
}

// refuseOtherChanges refuses a working tree with a change, staged or not, or an untracked file outside the owned files.
func (b *onboarding) refuseOtherChanges() error {
	for _, file := range slices.Sorted(maps.Keys(b.changes)) {
		if slices.Contains(b.paths, file) {
			continue
		}
		next := "commit and push every such change"
		// git cannot stash before the first commit.
		if b.r.MainID != "" {
			next += ", or stash it (git stash -u)"
		}
		return b.refuse("the working tree has a change outside the files koryph writes: "+file, next)
	}
	return nil
}

// isBootstrap is whether commit is the bootstrap commit: the one commit past origin's, changing only owned files and
// holding them all.
func (b *onboarding) isBootstrap(commit string) (bool, error) {
	parents, err := b.r.Must("rev-parse", commit+"^@")
	if err != nil || strings.TrimSpace(parents) != b.remote {
		return false, err
	}
	changed, err := b.r.Must("diff-tree", "--root", "--no-commit-id", "--name-only", "-r", commit)
	if err != nil {
		return false, err
	}
	for line := range strings.Lines(changed) {
		if !slices.Contains(b.paths, strings.TrimSpace(line)) {
			return false, nil
		}
	}
	held, err := b.held(commit)
	return len(held) == len(b.files), err
}

// refuseCorrections refuses a pending bootstrap commit whose files were edited since: only the commit is pushed. A
// deleted file, or one staged otherwise than it is, is left to lack, whose next step is another.
func (b *onboarding) refuseCorrections() error {
	var edited []string
	for _, file := range b.paths {
		if code := b.changes[file]; strings.Contains(code, " ") && !strings.Contains(code, "D") {
			edited = append(edited, file)
		}
	}
	if edited == nil {
		return nil
	}
	files := strings.Join(edited, " ")
	return b.refuse("the bootstrap commit, not yet pushed, does not hold the edits of "+files,
		"git commit --amend -- "+files)
}

// settled is whether the working tree and the index hold file as the main branch does.
func (b *onboarding) settled(file string) bool {
	return slices.Contains(b.committed, file) && b.changes[file] == ""
}

// tracked is whether the index holds file, one added with git add -N included.
func (b *onboarding) tracked(file string) bool {
	code := b.changes[file]
	return b.settled(file) || code != "" && code != "??"
}

// checkFiles prints what every owned file in the working tree lacks and then refuses; it changes nothing. Absent files
// pass when the bootstrap commit is.
func (b *onboarding) checkFiles(found bootstrap) error {
	var lacks []string
	for _, f := range b.files {
		if lack := b.lack(f, found == bootstrapAbsent); lack != "" {
			lacks = append(lacks, f.path+": "+lack)
		}
	}
	// With a lack of its own, the flake or its lock is to change before the two are judged together.
	if !slices.ContainsFunc(lacks, func(l string) bool { return strings.HasPrefix(l, "flake.") }) {
		lacks = append(lacks, b.flakeLacks()...)
	}
	if lacks == nil {
		return nil
	}
	for _, l := range lacks {
		fmt.Fprintln(b.o.Out, l)
	}
	next := map[bootstrap]string{
		bootstrapAbsent:    "correct them, commit and push",
		bootstrapPending:   "correct them and git commit --amend",
		bootstrapPublished: "correct them, through a plan where koryph's hooks are installed, else commit and push",
	}[found]
	return b.refuse(fmt.Sprintf("the project's own files lack what is listed above: %d", len(lacks)), next)
}

// lack is why f does not pass, with its next step; empty when it does.
func (b *onboarding) lack(f ownedFile, mayBeAbsent bool) string {
	text, err := os.ReadFile(filepath.Join(b.r.Top, f.path))
	absent := errors.Is(err, fs.ErrNotExist)
	code := b.changes[f.path]
	switch {
	case strings.HasPrefix(code, "D"):
		return "its deletion is staged. Next: git restore --staged " + f.path
	case absent && slices.Contains(b.committed, f.path):
		return "it is deleted from the working tree. Next: git restore " + f.path
	case code != "" && !strings.ContainsAny(code, " ?"):
		// Both letters are set: koryph's git add would drop what is staged.
		return "what is staged differs from the working tree. Next: git restore " + f.path +
			" to keep what is staged, or git add " + f.path + " to keep the working tree's"
	case absent && mayBeAbsent:
		return ""
	case absent:
		return "it is missing. Next: git checkout origin/" + b.r.Main + " -- " + f.path
	case err != nil:
		return err.Error()
	case f.path == "flake.lock":
		return ""
	case !b.settled(f.path) && string(text) != f.text:
		return "it holds an edit that is not committed. Next: commit or drop it"
	case !b.settled(f.path) || f.check == nil:
		return ""
	}
	_, err = f.check()
	// A check doctor skips, as for a waived baseline rule, is no lack.
	if err == nil || errors.As(err, new(skipped)) {
		return ""
	}
	return err.Error()
}

// flakeLacks is what flake.nix and flake.lock lack together. Either may be absent only where checkFiles allowed it.
func (b *onboarding) flakeLacks() []string {
	flake, flakeErr := os.ReadFile(filepath.Join(b.r.Top, "flake.nix"))
	_, lockErr := os.Stat(filepath.Join(b.r.Top, "flake.lock"))
	written := string(flake) == b.files[0].text
	switch {
	case lockErr != nil && (flakeErr != nil || written):
		return nil
	case flakeErr != nil:
		return []string{"flake.lock: there is no flake.nix beside it. Next: remove it, or restore its flake.nix"}
	case lockErr != nil:
		return []string{"flake.nix: it has no flake.lock. Next: nix flake lock, then commit both"}
	case !written && !b.settled("flake.lock"):
		return []string{"flake.lock: it holds an edit that is not committed. Next: commit or drop it"}
	case !b.tracked("flake.nix") || !b.tracked("flake.lock"):
		return []string{"flake.nix: git does not track it and flake.lock both, and nix reads only what git tracks. " +
			"Next: git add flake.nix flake.lock"}
	}
	return b.shellLacks()
}

// shellLacks is what the project's default dev shell lacks, as nix evaluates it with the lock as it is.
func (b *onboarding) shellLacks() []string {
	arch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	shell := ".#devShells." + cmp.Or(arch, runtime.GOARCH) + "-" + runtime.GOOS + ".default"
	b.progress("evaluating the dev shell with nix")
	args := nix("eval", "--json", "--no-update-lock-file", shell, "--apply", shellFacts)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir, cmd.Stderr = b.r.Top, b.o.Err
	var facts struct {
		Hook   string
		Koryph []string
	}
	out, err := b.o.Output(cmd)
	if err == nil {
		err = json.Unmarshal(out, &facts)
	}
	if err != nil {
		return []string{fmt.Sprintf("flake.nix: nix cannot evaluate %s with flake.lock as it is (%v, output above). "+
			"Next: fix what nix reports; nix flake lock locks a changed flake", shell, err)}
	}
	var lacks []string
	if !slices.ContainsFunc(strings.Split(facts.Hook, "\n"), func(line string) bool {
		return strings.HasPrefix(line, "koryph enter")
	}) {
		lacks = append(lacks, "flake.nix: no line of the dev shell's shellHook starts with koryph enter. Next: add it")
	}
	if len(facts.Koryph) == 0 {
		return append(lacks, "flake.nix: the dev shell has no koryph among its packages. Next: add koryph's package")
	}
	if !slices.ContainsFunc(facts.Koryph, func(version string) bool {
		return release.CompareVersions(version, onboardSince) >= 0
	}) {
		lacks = append(lacks, "flake.nix: the dev shell's koryph "+strings.Join(facts.Koryph, ", ")+
			" has no koryph onboard. Next: take koryph "+onboardSince+" or later")
	}
	return lacks
}

// commit writes each absent owned file, locks the flake when it has no lock, and commits the owned files alone.
// Whatever stops it leaves the files, which the next run takes as they are. Known limit: an owned file edited or staged
// while the command runs is committed as it then is, without another check.
func (b *onboarding) commit() error {
	present := slices.Clone(b.paths)
	_, err := os.Stat(filepath.Join(b.r.Top, "flake.lock"))
	unlocked := err != nil
	if unlocked {
		present = slices.DeleteFunc(present, func(p string) bool { return p == "flake.lock" })
	}
	for _, f := range b.files {
		if err := b.writeAbsent(f); err != nil {
			return err
		}
	}
	const fix = "fix what it reports"
	add := []string{"git", "add", "--"}
	if err := b.step("git add failed", fix, append(add, present...)...); err != nil {
		return err
	}
	if unlocked {
		b.progress("locking the flake with nix")
		if err := b.step("nix flake lock failed", fix, nix("flake", "lock")...); err != nil {
			return err
		}
		if err := b.step("git add failed", fix, append(add, "flake.lock")...); err != nil {
			return err
		}
	}
	commit := []string{"git", "commit", "--quiet", "-m", "chore: bring the repository under koryph", "--"}
	return b.step("the commit was refused", fix, append(commit, b.paths...)...)
}

// writeAbsent writes f unless it is there already or nix writes it. Creating it exclusively never truncates a file that
// appears meanwhile, nor writes through a link.
func (b *onboarding) writeAbsent(f ownedFile) error {
	name := filepath.Join(b.r.Top, f.path)
	if _, err := os.Stat(name); err == nil || f.text == "" {
		return nil
	}
	if err := createFile(name, f.text); err != nil {
		return b.refuse(fmt.Sprintf("cannot write %s (%v)", f.path, err), "correct what the error names")
	}
	fmt.Fprintln(b.o.Out, "wrote "+f.path)
	return nil
}

// createFile writes text to the new file name, making its directories.
func createFile(name, text string) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = file.WriteString(text)
	return errors.Join(err, file.Close())
}

// publish checks the bootstrap commit, shows it, scans it and pushes it once confirmed. The commit is the id
// that judge read, so a main branch that moves meanwhile changes nothing here.
func (b *onboarding) publish() error {
	commit := b.r.MainID
	config := runCheck(b.o, check{"config", b.config})
	trust := runCheck(b.o, check{"trust", b.trust})
	if !config || !trust {
		return b.refuse("the bootstrap commit fails a check of koryph doctor (above)",
			"correct the file and git commit --amend")
	}
	shown, err := b.r.Must("show", "--stat", commit)
	if err != nil {
		return err
	}
	fmt.Fprintln(b.o.Out, "Commit to push:\n"+shown)
	// gitleaks exits 0 on a commit git cannot read, so git reads it first.
	if _, err := b.r.Must("rev-list", "--quiet", commit); err != nil {
		return err
	}
	// --root shows a first commit whole whatever log.showRoot says.
	if err := b.r.SecretScan(b.o, "--log-opts=--root -1 "+commit); err != nil {
		return err
	}
	if err := report.Confirm(b.o, "the push", commit, "Push this commit to origin/"+b.r.Main+"?"); err != nil {
		return err
	}
	return b.step("origin did not take the push", "bring "+commit[:12]+", which stays here, to origin's "+b.r.Main+
		" by origin's rules", "git", "push", "--no-follow-tags", "origin", commit+":"+b.r.MainRef())
}

// startRole runs koryph setup in the project's dev shell, checks that its entry completed .koryph/, and becomes the
// onboarder there.
func (b *onboarding) startRole() error {
	b.progress("running koryph setup in the dev shell")
	if err := b.step("koryph setup did not succeed in the dev shell", "fix what it reports",
		inShell("koryph", "setup")...); err != nil {
		return err
	}
	b.progress("checking .koryph/ with koryph doctor in the dev shell")
	args := inShell("koryph", "doctor")
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir, cmd.Stderr = b.r.Top, b.o.Err
	// Doctor's status covers checks that do not count here, so only its version line is read.
	out, err := b.o.Output(cmd)
	line := string(regexp.MustCompile(`(?m)^\w+ +version: .*$`).Find(out))
	switch {
	case strings.HasPrefix(line, "ok "):
		return b.become(inShell("koryph", "role", "onboarder"))
	case line == "":
		return b.refuse(fmt.Sprintf("koryph doctor gave no version line in the dev shell (%v, output above)", err),
			"fix what it reports")
	}
	fmt.Fprintln(b.o.Out, line)
	if strings.HasPrefix(line, "skip ") {
		return b.refuse("doctor's version check, which shows that .koryph/ is complete, is skipped",
			"remove its [[doctor.skip]] entry from koryph.toml through a plan")
	}
	return b.refuse("the dev shell's entry did not complete .koryph/, as doctor's version check says above",
		"do what that line says")
}

// become runs argv in koryph's place, in the repository's top.
func (b *onboarding) become(argv []string) error {
	bin, err := exec.LookPath(argv[0])
	if err == nil {
		err = os.Chdir(b.r.Top)
	}
	if err == nil {
		report.Launched(b.o.Log, report.Program(b.r.Top, argv[0], argv[1:]...))
		err = syscall.Exec(bin, argv, os.Environ())
	}
	return report.Fail("cannot start %s: %v", argv[0], err)
}
