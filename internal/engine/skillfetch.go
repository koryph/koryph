// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
	"go.yaml.in/yaml/v3"
)

// lockFile records the pin of each fetched skill (specs/skills.md F14).
const lockFile = ".agents/skills.lock"

// objectID is a full object id, SHA-1's or SHA-256's.
var objectID = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

// pin is a fetched skill, in a plan's pins: and in the lock: its name, its source, the folder's path there, the
// ref asked for, and the commit and the folder's tree that ref resolved to.
type pin struct {
	Name   string `toml:"name"`
	Source string `toml:"source"`
	Path   string `toml:"path"`
	Ref    string `toml:"ref"`
	Commit string `toml:"commit"`
	Tree   string `toml:"tree"`
	// Any other key of a plan's pin, which the pin's rule refuses.
	Other map[string]any `yaml:",inline" toml:"-"`
}

// pinFault is why p breaks the pin's rule, or "" when it keeps it.
func pinFault(r *git.Repo, p pin) string {
	switch {
	case len(p.Other) > 0:
		return "has the unknown key " + strings.Join(slices.Sorted(maps.Keys(p.Other)), ", ")
	case slices.Contains([]string{p.Name, p.Source, p.Path, p.Ref, p.Commit, p.Tree}, ""):
		return "lacks one of name, source, path, ref, commit and tree"
	case !objectID.MatchString(p.Commit) || !objectID.MatchString(p.Tree):
		return "has a commit or a tree that is not a full object id"
	}
	return askFault(r, p.Name, p.Path, p.Ref)
}

// askFault is why the name, the folder's path and the ref of a skill asked for break the pin's rule, or "".
func askFault(r *git.Repo, name, folder, ref string) string {
	switch {
	case !skillName.MatchString(name):
		return fmt.Sprintf("names the skill %q, not 1 to 64 characters of a-z, 0-9 and -", name)
	case strings.HasPrefix(folder, "-") || strings.HasPrefix(folder, "/") ||
		slices.Contains(strings.Split(folder, "/"), ".."):
		return fmt.Sprintf("has the path %q, which starts with - or / or holds a .. element", folder)
	}
	notRef := fmt.Sprintf("has the ref %q, which is not a ref git accepts", ref)
	// git would read a leading - as an option.
	if strings.HasPrefix(ref, "-") {
		return notRef
	}
	if _, code := r.Run("check-ref-format", "--allow-onelevel", ref); code != 0 {
		return notRef
	}
	return ""
}

// pinsFault is the first of pins, counted from 1, that breaks the pin's rule or names the skill an earlier one
// names, and why; 0 and "" when they all keep it. A plan's pins: and the lock both hold distinct names.
func pinsFault(r *git.Repo, pins []pin) (int, string) {
	for i, p := range pins {
		if why := pinFault(r, p); why != "" {
			return i + 1, why
		}
		if slices.ContainsFunc(pins[:i], func(q pin) bool { return q.Name == p.Name }) {
			return i + 1, fmt.Sprintf("names the skill %q again", p.Name)
		}
	}
	return 0, ""
}

// checkPins refuses what unless the pins of plan p, plans/<slug>.md at file, keep pinsFault's rule and are in a plan
// whose files: match each skill's SKILL.md and the lock, as the commit guard reads files:.
func checkPins(r *git.Repo, what, file string, p plan) {
	i, why := pinsFault(r, p.Pins)
	for j, q := range p.Pins {
		if md := ksettings.SkillsDir + q.Name + "/SKILL.md"; why == "" &&
			!(ksettings.Matches(md, p.Files) && ksettings.Matches(lockFile, p.Files)) {
			i, why = j+1, "is in a plan whose files: do not match "+md+" and "+lockFile
		}
	}
	if why != "" {
		report.Refuse(what, fmt.Sprintf("%s's pin %d %s", file, i, why),
			"copy the pins: block koryph skill fetch printed, and list the skill's folder and "+lockFile+" in files:",
			"owner")
	}
}

// parseLock reads text as the lock: [[skill]] tables of distinct names, each keeping the pin's rule.
func parseLock(r *git.Repo, text string) ([]pin, error) {
	var lock struct {
		Skill []pin `toml:"skill"`
	}
	meta, err := toml.Decode(text, &lock)
	if err != nil {
		return nil, fmt.Errorf("it is not TOML of [[skill]] tables (%v)", err)
	}
	if unknown := meta.Undecoded(); len(unknown) > 0 {
		return nil, fmt.Errorf("it has the unknown key %s", unknown[0])
	}
	if i, why := pinsFault(r, lock.Skill); why != "" {
		return nil, fmt.Errorf("its entry %d %s", i, why)
	}
	return lock.Skill, nil
}

// readLock is the lock at rev, or in the index when rev is empty; a missing file holds no entry.
func readLock(r *git.Repo, rev string) []pin {
	object := rev + ":" + lockFile
	if _, code := r.Run("cat-file", "-e", object); code != 0 {
		return nil
	}
	pins, err := parseLock(r, r.Must("show", object))
	if err != nil {
		report.Refuse("to read "+lockFile, fmt.Sprintf("%s at %s does not read: %v", lockFile, cmp.Or(rev, "the index"), err),
			"correct it through a plan", "owner")
	}
	return pins
}

// writeLock writes pins to the lock in r's working tree, one [[skill]] table each, sorted by name.
func writeLock(r *git.Repo, pins []pin) {
	slices.SortFunc(pins, func(a, b pin) int { return strings.Compare(a.Name, b.Name) })
	var b bytes.Buffer
	enc := toml.NewEncoder(&b)
	enc.Indent = ""
	if err := enc.Encode(struct {
		Skill []pin `toml:"skill"`
	}{pins}); err != nil {
		report.Fail("cannot encode %s: %v", lockFile, err)
	}
	if err := os.WriteFile(filepath.Join(r.Top, lockFile), b.Bytes(), 0o644); err != nil {
		report.Fail("cannot write %s: %v", lockFile, err)
	}
}

// fetchedGlobs match the files of each skill the lock at rev records, as readLock reads rev: no formatter, linter
// or count reads them (specs/skills.md F25).
func fetchedGlobs(r *git.Repo, rev string) []string {
	var globs []string
	for _, p := range readLock(r, rev) {
		globs = append(globs, ksettings.SkillsDir+p.Name+"/*")
	}
	return globs
}

// sourceGit runs git with args against source, letting git use only the source's own scheme, so that a user's
// url.<base>.insteadOf to another scheme is refused, and follow no redirect. It returns git's output, or its
// message when git fails.
func sourceGit(r *git.Repo, source string, args ...string) (string, error) {
	scheme, _, _ := strings.Cut(source, ":")
	options := []string{"-c", "protocol.allow=never", "-c", "protocol." + scheme + ".allow=always",
		"-c", "http.followRedirects=false"}
	cmd := exec.Command("git", slices.Concat(options, args)...)
	var stderr strings.Builder
	cmd.Dir, cmd.Stderr = r.Top, &stderr
	out, err := cmd.Output()
	if err != nil {
		message := strings.ReplaceAll(strings.TrimSpace(stderr.String()), "\n", "; ")
		return "", errors.New(report.Printable(cmp.Or(message, err.Error()), ""))
	}
	return string(out), nil
}

// resolve is the commit ref names at source and the name to fetch it by: a full object id is the commit itself;
// HEAD is the source's HEAD, its default branch; any other ref is exactly one of its branch and its tag, a tag
// peeled to its commit by the ^{} line the source lists for an annotated tag.
func resolve(r *git.Repo, source, ref string) (commit, name string) {
	if objectID.MatchString(ref) {
		return ref, ref
	}
	branch, tag := "refs/heads/"+ref, "refs/tags/"+ref
	names := []string{branch, tag, tag + "^{}"}
	if ref == "HEAD" {
		names = []string{"HEAD"}
	}
	out, err := sourceGit(r, source, slices.Concat([]string{"ls-remote", "--end-of-options", source}, names)...)
	if err != nil {
		report.Refuse("the fetch", source+" cannot be reached ("+err.Error()+")",
			"check the address and the network, then fetch again", "you")
	}
	ids := map[string]string{}
	for line := range strings.Lines(out) {
		if id, name, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "\t"); ok {
			ids[name] = id
		}
	}
	switch {
	case ref == "HEAD" && ids["HEAD"] != "":
		return ids["HEAD"], "HEAD"
	case ref != "HEAD" && ids[branch] != "" && ids[tag] == "":
		return ids[branch], branch
	case ref != "HEAD" && ids[tag] != "" && ids[branch] == "":
		return cmp.Or(ids[tag+"^{}"], ids[tag]), tag
	}
	why := "has no branch or tag "
	if ids[branch] != "" && ids[tag] != "" {
		why = "has both a branch and a tag "
	}
	report.Refuse("the fetch", source+" "+why+ref, "name one branch or tag the source holds, or a commit", "you")
	return "", ""
}

// fetchObjects fetches commit, by name, from source into the object store alone: no ref, branch, tag or setting is
// written and the clone stays whole.
func fetchObjects(r *git.Repo, source, name, commit string) {
	_, err := sourceGit(r, source, "fetch", "--no-tags", "--no-write-fetch-head", "--no-recurse-submodules",
		"--end-of-options", source, name)
	switch {
	case err != nil && name == commit:
		report.Refuse(
			"the fetch",
			fmt.Sprintf("%s no longer holds commit %s, or cannot be reached (%v)", source, commit, err),
			"fetch a ref the source holds",
			"you",
		)
	case err != nil:
		report.Refuse("the fetch", source+" cannot be reached ("+err.Error()+")",
			"check the address and the network, then fetch again", "you")
	}
	// The pin records this id as its commit, so it must name a commit itself, not a tag that peels to one.
	if kind, _ := r.Run("cat-file", "-t", commit); strings.TrimSpace(kind) != "commit" {
		report.Refuse("the fetch", "the ref moved at "+source+" between resolving it and fetching it, or "+commit+
			" names no commit", "fetch again, by a branch, a tag or a commit", "you")
	}
}

// blobLabel names f in a finding by its blob: its path is the content's text, which no output carries (F21).
func blobLabel(f skillFile) string { return "the file with blob " + f.blob }

// treeFiles reads skill name's tree as doctor reads a checkout: each blob as a skillFile at the path it would be
// installed at, and a finding for each symbolic link and submodule entry.
func treeFiles(r *git.Repo, name, tree string) (files []skillFile, found []string) {
	// <mode> <type> <id>\t<path>, each ended by a NUL.
	for _, entry := range strings.Split(r.Must("ls-tree", "-r", "-z", "--full-tree", "--end-of-options", tree), "\x00") {
		meta, rel, _ := strings.Cut(entry, "\t")
		fields := strings.Fields(meta)
		if len(fields) != 3 {
			continue
		}
		switch mode, id := fields[0], fields[2]; mode {
		case "120000":
			found = append(found, blobLabel(skillFile{blob: id})+" is a symbolic link")
		case "160000":
			found = append(found, "the entry of commit "+id+" is a submodule entry")
		default:
			f := skillFile{path: ksettings.SkillsDir + name + "/" + rel, rel: rel, blob: id, exec: mode == "100755"}
			files = append(files, f)
		}
	}
	var ids strings.Builder
	for _, f := range files {
		ids.WriteString(f.blob + "\n")
	}
	cmd := exec.Command("git", "cat-file", "--batch")
	cmd.Dir, cmd.Stdin = r.Top, strings.NewReader(ids.String())
	out, err := cmd.Output()
	if err != nil {
		report.Fail("git cat-file failed: %v", err)
	}
	// Each object is <id> <type> <size>\n<content>\n, in the order asked.
	for i := range files {
		header, rest, _ := bytes.Cut(out, []byte("\n"))
		fields := strings.Fields(string(header))
		size := -1
		if len(fields) == 3 {
			size, _ = strconv.Atoi(fields[2])
		}
		if size < 0 || size >= len(rest) {
			report.Fail("the object store lacks blob %s", files[i].blob)
		}
		files[i].data, out = rest[:size], rest[size+1:]
	}
	return files, found
}

// treeReport is what the checks find in a skill's tree.
type treeReport struct {
	files []skillFile
	// found refuse the skill; notes, of HTML comments and remote links, refuse nothing (F12).
	found, notes         []string
	description, warning string
}

// checkTree runs doctor's checks of a skill on skill name's tree with c's exceptions and the main branch's
// attributes, naming each file by its blob.
func checkTree(r *git.Repo, c ksettings.Config, name, tree string) treeReport {
	files, found := treeFiles(r, name, tree)
	var paths []string
	for _, f := range files {
		paths = append(paths, f.path, f.rel)
	}
	both := diffAttrs(r.Top, r.MainRef(), paths)
	// The approver's diff shows paths relative to the skill's folder, which a root pattern written for
	// .agents/skills/ does not reach: a file is text when either path says so.
	attrs := map[string]string{}
	var notes []string
	for _, f := range files {
		switch {
		case both[f.path] == "set" || both[f.rel] == "set":
			attrs[f.path] = "set"
		case both[f.path] == "unset" && both[f.rel] == "unset":
			attrs[f.path] = "unset"
		default:
			attrs[f.path] = "unspecified"
		}
		if text := string(f.data); shownAsText(f, attrs[f.path]) {
			if strings.Contains(text, "<!--") {
				notes = append(notes, blobLabel(f)+" holds an HTML comment")
			}
			if strings.Contains(text, "http://") || strings.Contains(text, "https://") {
				notes = append(notes, blobLabel(f)+" holds a remote link")
			}
		}
	}
	more, description, warning := checkSkill(name, files, attrs, allowedFor(c, name), blobLabel)
	return treeReport{files, append(found, more...), notes, description, warning}
}

// readingCommands are the two git commands that read a pin's tree (F8), built from its name and tree and the main
// branch alone: a list of every file with its mode, id and size, and a diff against the installed copy, or against
// the empty tree for a new skill, read with the main branch's attributes.
func readingCommands(r *git.Repo, name, tree string) []string {
	main, folder := r.MainRef(), ksettings.SkillsDir+name
	base := main + ":" + folder
	if r.Must("ls-tree", main, "--", folder) == "" {
		// Asked of git: the empty tree's id depends on the repository's hash format.
		base = strings.TrimSpace(r.Must("hash-object", "-t", "tree", "/dev/null"))
	}
	return []string{
		"git ls-tree -r -l --full-tree " + tree,
		"git --attr-source=" + main + " diff --no-ext-diff --no-textconv " + base + " " + tree,
	}
}

// installedDescriptions counts the characters of the descriptions of the skills on the main branch, but except's.
func installedDescriptions(r *git.Repo, except string) int {
	total := 0
	for _, folder := range strings.Split(r.Must("ls-tree", "-z", "-d", "--name-only", r.MainID, "--", ksettings.SkillsDir),
		"\x00") {
		if folder == "" || path.Base(folder) == except {
			continue
		}
		md, _ := r.Run("show", r.MainID+":"+folder+"/SKILL.md")
		var keys struct{ Description string }
		if front, ok := frontMatter(md); ok && yaml.Unmarshal([]byte(front), &keys) == nil {
			total += utf8.RuneCountInString(keys.Description)
		}
	}
	return total
}

// skillFetch is koryph skill fetch: args are a listed source, the skill's folder there and an optional ref for a new
// skill, or an installed skill's name for an update. It brings the tree into the object store, checks it, and
// prints its pin and the two commands that read it. It writes no file and prints no text of the content.
func skillFetch(r *git.Repo, o report.IO, args []string) {
	c := ksettings.Load(r)
	if len(c.Skill.Sources) == 0 {
		report.Refuse("the fetch", "skill.sources on "+r.Main+" lists no source",
			"an approver lists the source in koryph.toml through a plan (UC1)", "owner")
	}
	locked := readLock(r, r.MainID)
	var p pin
	installed, update := "", len(args) == 1
	if update {
		i := slices.IndexFunc(locked, func(q pin) bool { return q.Name == args[0] })
		if i < 0 {
			report.Refuse("the fetch", fmt.Sprintf("skill %q has no lock entry on %s, so it has no source", args[0], r.Main),
				"fetch a new skill by its source and path", "you")
		}
		p = locked[i]
		out, _ := r.Run("rev-parse", "-q", "--verify", "--end-of-options", r.MainID+":"+ksettings.SkillsDir+p.Name)
		if installed = strings.TrimSpace(out); installed != p.Tree {
			report.Refuse("the fetch", fmt.Sprintf("skill %q's tree on %s is not its lock entry's", p.Name, r.Main),
				"restore the skill, or drop its lock entry, through a plan", "you")
		}
	} else {
		p = pin{Name: path.Base(args[1]), Source: args[0], Path: args[1], Ref: "HEAD"}
		if len(args) == 3 {
			p.Ref = args[2]
		}
	}
	if !slices.Contains(c.Skill.Sources, p.Source) {
		report.Refuse("the fetch", "skill.sources on "+r.Main+" does not list "+p.Source,
			"an approver lists the source in koryph.toml through a plan (UC1)", "owner")
	}
	if why := askFault(r, p.Name, p.Path, p.Ref); why != "" {
		report.Refuse("the fetch", "the skill asked for "+why, "name the skill's folder and a ref the source holds", "you")
	}
	commit, name := resolve(r, p.Source, p.Ref)
	fetchObjects(r, p.Source, name, commit)
	tree, code := r.Run("rev-parse", "-q", "--verify", "--end-of-options", commit+":"+p.Path)
	p.Commit, p.Tree = commit, strings.TrimSpace(tree)
	if code != 0 || strings.TrimSpace(r.Must("cat-file", "-t", p.Tree)) != "tree" {
		report.Refuse("the fetch", fmt.Sprintf("%s holds no folder %s at commit %s", p.Source, p.Path, commit),
			"name the skill's folder in the source", "you")
	}
	if update && p.Tree == installed {
		fmt.Fprintf(o.Out, "unchanged: skill %s at tree %s\n", p.Name, p.Tree)
		return
	}
	// The checks run after the fetch, so a refused tree's objects stay in the store (F7's limit).
	checked := checkTree(r, c, p.Name, p.Tree)
	onMain := r.Must("ls-tree", r.MainID, "--", ksettings.SkillsDir+p.Name) != ""
	if !update && (onMain || slices.ContainsFunc(locked, func(q pin) bool { return q.Name == p.Name })) {
		checked.found = append(checked.found, fmt.Sprintf("skill %q is already installed: koryph skill fetch %s updates it",
			p.Name, p.Name))
	}
	if checked.found != nil {
		report.Refuse("the fetch", strings.Join(checked.found, "; "),
			"fetch another skill or ref; an exception is the owner's, in [[skill.allow]]", "you")
	}
	warnings := checked.notes
	if checked.warning != "" {
		warnings = append(warnings, checked.warning)
	}
	if total := installedDescriptions(r, p.Name) + utf8.RuneCountInString(checked.description); total > 8000 {
		warnings = append(warnings, fmt.Sprintf("the skills' descriptions hold %d characters together, over 8,000", total))
	}
	for _, w := range warnings {
		fmt.Fprintln(o.Err, "warning: "+w)
	}
	fmt.Fprintf(o.Out, "Copy into the plan's front matter, and list %s/* and %s in its files:\n",
		ksettings.SkillsDir+p.Name, lockFile)
	enc := yaml.NewEncoder(o.Out)
	enc.SetIndent(2)
	if err := errors.Join(enc.Encode(map[string][]pin{"pins": {p}}), enc.Close()); err != nil {
		report.Fail("cannot print the pin: %v", err)
	}
	fmt.Fprintln(o.Out, "Read the tree with these two commands, built from the pin's name and tree:")
	for _, command := range readingCommands(r, p.Name, p.Tree) {
		fmt.Fprintln(o.Out, "  "+command)
	}
}

// skillApply is koryph skill apply: on plan/<slug>, it places the tree of each pin the approved plan carries, with
// its lock entry and the link when that is missing, and commits those paths alone through the hooks.
func skillApply(r *git.Repo, o report.IO) {
	c := ksettings.Load(r)
	b := r.Branch()
	slug, onPlan := strings.CutPrefix(b, "plan/")
	if !onPlan {
		report.Refuse("the apply", "the checkout is on '"+b+"', not a plan's branch",
			"run koryph skill apply on the plan/<slug> branch of an approved plan that carries pins", "you")
	}
	requireSlug("the apply", slug)
	p := approvedPlan(r, slug, c)
	file := "plans/" + slug + ".md"
	if len(p.Pins) == 0 {
		report.Refuse("the apply", file+" carries no pin", "copy the pins: block koryph skill fetch printed into it",
			"owner")
	}
	link := filepath.Join(r.Top, ksettings.SkillsLink)
	info, err := os.Lstat(link)
	if err == nil && info.IsDir() {
		report.Refuse("the apply", ksettings.SkillsLink+" is a real directory: move its skills into "+
			ksettings.SkillsDir+" in a plan", "move them in a plan of their own, then koryph skill apply again", "you")
	}
	checkPins(r, "the apply", file, p)
	makeLink := err != nil
	paths := []string{lockFile, ksettings.SkillsLink}
	for _, q := range p.Pins {
		paths = append(paths, ksettings.SkillsDir+q.Name)
	}
	// Ignored files count too: the apply replaces each folder whole.
	status := append([]string{"status", "--porcelain=v1", "--untracked-files=all", "--ignored", "--"}, paths...)
	if r.Must(status...) != "" {
		report.Refuse("the apply", "the skills' folders, the lock or the link have uncommitted changes",
			"commit or discard them, then koryph skill apply again", "you")
	}
	locked := readLock(r, "HEAD")
	// changed are the paths the apply writes or removes, each checked against files: before anything changes, so the
	// commit guard refuses none.
	changed := []string{lockFile}
	if makeLink {
		changed = append(changed, ksettings.SkillsLink)
	}
	var outside []string
	for _, f := range changed {
		if !ksettings.Matches(f, p.Files) {
			outside = append(outside, f)
		}
	}
	for _, q := range p.Pins {
		folder := ksettings.SkillsDir + q.Name
		at, _ := r.Run("rev-parse", "-q", "--verify", "--end-of-options", q.Commit+":"+q.Path)
		if _, code := r.Run("cat-file", "-e", q.Tree+"^{tree}"); code != 0 || strings.TrimSpace(at) != q.Tree {
			report.Refuse("the apply", fmt.Sprintf("the object store lacks skill %q's commit or tree, or the tree is "+
				"not the commit's folder", q.Name), fmt.Sprintf("koryph skill fetch %s %s %s, then koryph skill apply again",
				q.Source, q.Path, q.Commit), "you")
		}
		if r.Must("ls-tree", "HEAD", "--", folder) != "" &&
			!slices.ContainsFunc(locked, func(l pin) bool { return l.Name == q.Name }) {
			report.Refuse("the apply", fmt.Sprintf("skill %q is a folder with no lock entry, written by hand", q.Name),
				"remove it through a plan of its own first", "you")
		}
		checked := checkTree(r, c, q.Name, q.Tree)
		if checked.found != nil {
			report.Refuse("the apply", strings.Join(checked.found, "; "), "ask the owner to replace the pin", "you")
		}
		// The installed copy's files, which the apply removes, came from a source too: each is named by its blob.
		files := checked.files
		installed := r.Must("ls-tree", "-r", "-z", "--format=%(objectname) %(path)", "HEAD", "--", folder+"/")
		for _, entry := range strings.Split(installed, "\x00") {
			if id, f, ok := strings.Cut(entry, " "); ok {
				files = append(files, skillFile{path: f, blob: id})
			}
		}
		for _, f := range files {
			changed = append(changed, f.path)
			if !ksettings.Matches(f.path, p.Files) {
				outside = append(outside, blobLabel(f))
			}
		}
	}
	if outside != nil {
		report.Refuse("the apply", file+" files: do not match "+strings.Join(outside, ", "),
			"ask the owner to list them in the plan's files:", "owner")
	}

	// Every changed path was as committed, so whatever stops the apply from here removes them, and the folders they
	// leave empty, and puts back those HEAD holds.
	defer func() {
		if stopped := recover(); stopped != nil {
			r.Must(append([]string{"rm", "-q", "--cached", "--ignore-unmatch", "--"}, changed...)...)
			for _, f := range changed {
				_ = os.Remove(filepath.Join(r.Top, f))
				// Else doctor would find an empty skill folder with no SKILL.md.
				for d := path.Dir(f); d != "."; d = path.Dir(d) {
					if os.Remove(filepath.Join(r.Top, d)) != nil {
						break
					}
				}
			}
			ls := append([]string{"ls-tree", "-r", "-z", "--name-only", "HEAD", "--"}, changed...)
			if committed := strings.FieldsFunc(r.Must(ls...), func(c rune) bool { return c == 0 }); committed != nil {
				r.Must(append([]string{"checkout", "HEAD", "--"}, committed...)...)
			}
			panic(stopped)
		}
	}()
	for _, q := range p.Pins {
		folder := ksettings.SkillsDir + q.Name
		r.Must("rm", "-rq", "--ignore-unmatch", "--", folder)
		r.Must("read-tree", "--prefix="+folder+"/", "-u", q.Tree)
		locked = slices.DeleteFunc(locked, func(l pin) bool { return l.Name == q.Name })
		locked = append(locked, q)
	}
	writeLock(r, locked)
	if makeLink {
		if err := errors.Join(os.MkdirAll(filepath.Dir(link), 0o755),
			os.Symlink("../"+strings.TrimSuffix(ksettings.SkillsDir, "/"), link)); err != nil {
			report.Fail("cannot make %s: %v", ksettings.SkillsLink, err)
		}
	}
	r.Must("add", "--", lockFile, ksettings.SkillsLink)
	commitStaged(r, o, changed)
	for _, q := range p.Pins {
		fmt.Fprintf(o.Out, "placed: %s at tree %s\n", q.Name, q.Tree)
	}
}

// commitStaged commits HEAD with the index's entries for paths alone, through the hooks. It builds that commit in a
// temporary index, so git takes no file from the working tree, which a clean filter or an eol attribute would change,
// and other staged changes stay staged.
func commitStaged(r *git.Repo, o report.IO, paths []string) {
	dir, err := os.MkdirTemp("", "koryph-apply")
	if err != nil {
		report.Fail("cannot make a temporary directory: %v", err)
	}
	defer os.RemoveAll(dir)
	entries := r.Must(append([]string{"ls-files", "-s", "-z", "--"}, paths...)...)
	run := func(stdin string, args ...string) error {
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = r.Top, strings.NewReader(stdin), o.Out, o.Err
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+filepath.Join(dir, "index"))
		return cmd.Run()
	}
	if err := errors.Join(run("", "read-tree", "HEAD"),
		run("", append([]string{"rm", "-q", "--cached", "--ignore-unmatch", "--"}, paths...)...),
		run(entries, "update-index", "-z", "--index-info")); err != nil {
		report.Fail("cannot stage the placed skills in a temporary index: %v", err)
	}
	if err := run("", "commit", "-q", "-m", "chore(skills): place fetched skills"); err != nil {
		report.Refuse("the apply", "the commit was refused ("+err.Error()+", output above), so nothing is placed",
			"fix what it reports, then koryph skill apply again", "you")
	}
}
