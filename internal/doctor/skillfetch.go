// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package doctor

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
	"go.yaml.in/yaml/v3"
)

// writeLock writes the lock, its entries pins sorted by name.
func writeLock(r *git.Repo, pins []settings.Pin) error {
	slices.SortFunc(pins, func(a, b settings.Pin) int { return strings.Compare(a.Name, b.Name) })
	var b bytes.Buffer
	enc := toml.NewEncoder(&b)
	enc.Indent = ""
	if err := enc.Encode(struct {
		Skill []settings.Pin `toml:"skill"`
	}{pins}); err != nil {
		return report.Fail("cannot encode %s: %v", settings.LockFile, err)
	}
	if err := os.WriteFile(filepath.Join(r.Top, settings.LockFile), b.Bytes(), 0o644); err != nil {
		return report.Fail("cannot write %s: %v", settings.LockFile, err)
	}
	return nil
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
	out, err := r.Diagnostics.Output(cmd)
	if err != nil {
		message := strings.ReplaceAll(strings.TrimSpace(stderr.String()), "\n", "; ")
		return "", errors.New(report.Printable(cmp.Or(message, err.Error()), ""))
	}
	return string(out), nil
}

// unreached refuses the fetch when source cannot be reached, err saying why.
func unreached(source string, err error) error {
	return report.Refuse("the fetch", source+" cannot be reached ("+err.Error()+")",
		"check the address and the network, then fetch again", "you")
}

// resolve is the commit ref names at source and the name to fetch it by: a full object id is the commit itself;
// HEAD is the source's HEAD, its default branch; any other ref is exactly one of its branch and its tag, a tag
// peeled to its commit by the ^{} line the source lists for an annotated tag.
func resolve(r *git.Repo, source, ref string) (commit, name string, err error) {
	if settings.ObjectID.MatchString(ref) {
		return ref, ref, nil
	}
	branch, tag := "refs/heads/"+ref, "refs/tags/"+ref
	names := []string{branch, tag, tag + "^{}"}
	if ref == "HEAD" {
		names = []string{"HEAD"}
	}
	out, err := sourceGit(r, source, slices.Concat([]string{"ls-remote", "--end-of-options", source}, names)...)
	if err != nil {
		return "", "", unreached(source, err)
	}
	ids := map[string]string{}
	for line := range strings.Lines(out) {
		if id, name, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "\t"); ok {
			ids[name] = id
		}
	}
	switch {
	case ref == "HEAD" && ids["HEAD"] != "":
		return ids["HEAD"], "HEAD", nil
	case ref != "HEAD" && ids[branch] != "" && ids[tag] == "":
		return ids[branch], branch, nil
	case ref != "HEAD" && ids[tag] != "" && ids[branch] == "":
		return cmp.Or(ids[tag+"^{}"], ids[tag]), tag, nil
	}
	why := "has no branch or tag "
	if ids[branch] != "" && ids[tag] != "" {
		why = "has both a branch and a tag "
	}
	return "", "", report.Refuse("the fetch", source+" "+why+ref,
		"name one branch or tag the source holds, or a commit", "you")
}

// fetchObjects fetches commit, by name, from source into the object store alone: no ref, branch, tag or setting is
// written and the clone stays whole.
func fetchObjects(r *git.Repo, source, name, commit string) error {
	_, err := sourceGit(r, source, "fetch", "--no-tags", "--no-write-fetch-head", "--no-recurse-submodules",
		"--end-of-options", source, name)
	switch {
	case err != nil && name == commit:
		return report.Refuse(
			"the fetch",
			fmt.Sprintf("%s no longer holds commit %s, or cannot be reached (%v)", source, commit, err),
			"fetch a ref the source holds",
			"you",
		)
	case err != nil:
		return unreached(source, err)
	}
	// The pin records this id as its commit, so it must name a commit itself, not a tag that peels to one.
	kind, _, err := r.Run("cat-file", "-t", commit)
	if err != nil {
		return err
	}
	if strings.TrimSpace(kind) != "commit" {
		return report.Refuse("the fetch", "the ref moved at "+source+" between resolving it and fetching it, or "+commit+
			" names no commit", "fetch again, by a branch, a tag or a commit", "you")
	}
	return nil
}

// blobLabel names f in a finding by its blob: its path is the content's text, which no output carries (F21).
func blobLabel(f skillFile) string { return "the file with blob " + f.blob }

// treeFiles reads skill name's tree as doctor reads a checkout: each blob as a skillFile at the path it would be
// installed at, and a finding for each symbolic link and submodule entry.
func treeFiles(r *git.Repo, name, tree string) (files []skillFile, found []string, err error) {
	// <mode> <type> <id>\t<path>, each ended by a NUL.
	listing, err := r.Must("ls-tree", "-r", "-z", "--full-tree", "--end-of-options", tree)
	if err != nil {
		return nil, nil, err
	}
	for _, entry := range strings.Split(listing, "\x00") {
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
			f := skillFile{path: settings.SkillsDir + name + "/" + rel, rel: rel, blob: id, exec: mode == "100755"}
			files = append(files, f)
		}
	}
	var ids strings.Builder
	for _, f := range files {
		ids.WriteString(f.blob + "\n")
	}
	cmd := exec.Command("git", "cat-file", "--batch")
	cmd.Dir, cmd.Stdin = r.Top, strings.NewReader(ids.String())
	out, err := r.Diagnostics.Output(cmd)
	if err != nil {
		return nil, nil, git.Failure(cmd, err)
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
			return nil, nil, report.Fail("the object store lacks blob %s", files[i].blob)
		}
		files[i].data, out = rest[:size], rest[size+1:]
	}
	return files, found, nil
}

type treeReport struct {
	files []skillFile
	// attrs is each file's diff attribute by its installed path; found refuse the skill.
	attrs                map[string]string
	found                []string
	description, warning string
}

// checkTree runs doctor's checks of a skill on skill name's tree with c's exceptions and the main branch's
// attributes, naming each file by its blob.
func checkTree(r *git.Repo, c settings.Config, name, tree string) (treeReport, error) {
	files, found, err := treeFiles(r, name, tree)
	if err != nil {
		return treeReport{}, err
	}
	var paths []string
	for _, f := range files {
		paths = append(paths, f.path, f.rel)
	}
	both, err := diffAttrs(r, r.MainRef(), paths)
	if err != nil {
		return treeReport{}, err
	}
	// The approver's diff shows paths relative to the skill's folder, which a root pattern written for
	// .agents/skills/ does not reach: a file is text when either path says so.
	attrs := map[string]string{}
	for _, f := range files {
		switch {
		case both[f.path] == "set" || both[f.rel] == "set":
			attrs[f.path] = "set"
		case both[f.path] == "unset" && both[f.rel] == "unset":
			attrs[f.path] = "unset"
		default:
			attrs[f.path] = "unspecified"
		}
	}
	more, description, warning := checkSkill(name, files, attrs, allowedFor(c, name), blobLabel)
	return treeReport{files, attrs, append(found, more...), description, warning}, nil
}

// readingCommands are the two git commands that read a pin's tree (F8), built from its name and tree and the main
// branch alone: a list of every file with its mode, id and size, and a diff against the installed copy when the main
// branch holds the skill's folder, or else against the empty tree, read with the main branch's attributes.
func readingCommands(r *git.Repo, name, tree string, onMain bool) ([]string, error) {
	main := r.MainRef()
	base := main + ":" + settings.SkillsDir + name
	if !onMain {
		// Asked of git: the empty tree's id depends on the repository's hash format.
		empty, err := r.Must("hash-object", "-t", "tree", "/dev/null")
		if err != nil {
			return nil, err
		}
		base = strings.TrimSpace(empty)
	}
	return []string{
		"git ls-tree -r -l --full-tree " + tree,
		"git --attr-source=" + main + " diff --no-ext-diff --no-textconv " + base + " " + tree,
	}, nil
}

// installedDescriptions counts the characters of the descriptions of the skills on the main branch, but except's.
func installedDescriptions(r *git.Repo, except string) (int, error) {
	total := 0
	folders, err := r.Must("ls-tree", "-z", "-d", "--name-only", r.MainID, "--", settings.SkillsDir)
	if err != nil {
		return 0, err
	}
	for _, folder := range strings.Split(folders, "\x00") {
		if folder == "" || path.Base(folder) == except {
			continue
		}
		md, _, err := r.Run("show", r.MainID+":"+folder+"/SKILL.md")
		if err != nil {
			return 0, err
		}
		var keys struct{ Description string }
		if front, ok := plan.FrontMatter(md); ok && yaml.Unmarshal([]byte(front), &keys) == nil {
			total += utf8.RuneCountInString(keys.Description)
		}
	}
	return total, nil
}

// fetchedPin is the pin args ask for, against locked, the main branch's lock. For an update, args[0] is a skill
// with a lock entry, and installed is its tree on the main branch, which must be the entry's.
func fetchedPin(r *git.Repo, args []string, locked []settings.Pin) (p settings.Pin, installed string, err error) {
	if len(args) != 1 {
		p = settings.Pin{Name: path.Base(args[1]), Source: args[0], Path: args[1], Ref: "HEAD"}
		if len(args) == 3 {
			p.Ref = args[2]
		}
		return p, "", nil
	}
	i := slices.IndexFunc(locked, func(q settings.Pin) bool { return q.Name == args[0] })
	if i < 0 {
		return p, "", report.Refuse("the fetch",
			fmt.Sprintf("skill %q has no lock entry on %s, so it has no source", args[0], r.Main),
			"fetch a new skill by its source and path", "you")
	}
	p = locked[i]
	out, _, err := r.Run("rev-parse", "-q", "--verify", "--end-of-options", r.MainID+":"+settings.SkillsDir+p.Name)
	if err != nil {
		return p, "", err
	}
	if installed = strings.TrimSpace(out); installed != p.Tree {
		return p, "", report.Refuse("the fetch", fmt.Sprintf("skill %q's tree on %s is not its lock entry's", p.Name, r.Main),
			"restore the skill, or drop its lock entry, through a plan", "you")
	}
	return p, installed, nil
}

// SkillFetch is koryph skill fetch: args are a listed source, the skill's folder there and an optional ref for a new
// skill, or an installed skill's name for an update. It brings the tree into the object store, checks it, and
// prints its pin and the two commands that read it. It writes no file and prints no text of the content.
func SkillFetch(r *git.Repo, o report.IO, args []string) error {
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	if len(c.Skill.Sources) == 0 {
		return report.Refuse("the fetch", "skill.sources on "+r.Main+" lists no source",
			"an approver lists the source in koryph.toml through a plan (UC1)", "owner")
	}
	locked, err := settings.ReadLock(r, r.MainID)
	if err != nil {
		return err
	}
	p, installed, err := fetchedPin(r, args, locked)
	if err != nil {
		return err
	}
	update := len(args) == 1
	if !slices.Contains(c.Skill.Sources, p.Source) {
		return report.Refuse(
			"the fetch",
			"skill.sources on "+r.Main+" does not list the source of skill "+strconv.Quote(p.Name),
			"an approver lists the source in koryph.toml through a plan (UC1)",
			"owner",
		)
	}
	why, err := settings.AskFault(r, p.Name, p.Path, p.Ref)
	if err != nil {
		return err
	}
	if why != "" {
		return report.Refuse("the fetch", "the skill asked for "+why, "name the skill's folder and a ref the source holds",
			"you")
	}
	commit, name, err := resolve(r, p.Source, p.Ref)
	if err != nil {
		return err
	}
	if err := fetchObjects(r, p.Source, name, commit); err != nil {
		return err
	}
	tree, code, err := r.Run("rev-parse", "-q", "--verify", "--end-of-options", commit+":"+p.Path)
	if err != nil {
		return err
	}
	p.Commit, p.Tree = commit, strings.TrimSpace(tree)
	noFolder := report.Refuse("the fetch", fmt.Sprintf("%s holds no folder %s at commit %s", p.Source, p.Path, commit),
		"name the skill's folder in the source", "you")
	if code != 0 {
		return noFolder
	}
	kind, err := r.Must("cat-file", "-t", p.Tree)
	if err != nil {
		return err
	}
	if strings.TrimSpace(kind) != "tree" {
		return noFolder
	}
	if update && p.Tree == installed {
		fmt.Fprintf(o.Out, "unchanged: skill %s at tree %s\n", p.Name, p.Tree)
		return nil
	}
	// The checks run after the fetch, so a refused tree's objects stay in the store (F7's limit).
	checked, err := checkTree(r, c, p.Name, p.Tree)
	if err != nil {
		return err
	}
	listed, err := r.Must("ls-tree", r.MainID, "--", settings.SkillsDir+p.Name)
	if err != nil {
		return err
	}
	onMain := listed != ""
	if !update && (onMain || slices.ContainsFunc(locked, func(q settings.Pin) bool { return q.Name == p.Name })) {
		checked.found = append(checked.found, fmt.Sprintf("skill %q is already installed: koryph skill fetch %s updates it",
			p.Name, p.Name))
	}
	if checked.found != nil {
		return report.Refuse("the fetch", strings.Join(checked.found, "; "),
			"fetch another skill or ref; an exception is the owner's, in [[skill.allow]]", "you")
	}
	// HTML comments and remote links are reported and refuse nothing (F12).
	var warnings []string
	for _, f := range checked.files {
		if text := string(f.data); shownAsText(f, checked.attrs[f.path]) {
			if strings.Contains(text, "<!--") {
				warnings = append(warnings, blobLabel(f)+" holds an HTML comment")
			}
			if strings.Contains(text, "http://") || strings.Contains(text, "https://") {
				warnings = append(warnings, blobLabel(f)+" holds a remote link")
			}
		}
	}
	if checked.warning != "" {
		warnings = append(warnings, checked.warning)
	}
	others, err := installedDescriptions(r, p.Name)
	if err != nil {
		return err
	}
	if total := others + utf8.RuneCountInString(checked.description); total > 8000 {
		warnings = append(warnings, fmt.Sprintf("the skills' descriptions hold %d characters together, over 8,000", total))
	}
	for _, w := range warnings {
		fmt.Fprintln(o.Err, "warning: "+w)
	}
	fmt.Fprintf(o.Out, "Copy into the plan's front matter, and list %s/* and %s in its files:\n",
		settings.SkillsDir+p.Name, settings.LockFile)
	enc := yaml.NewEncoder(o.Out)
	enc.SetIndent(2)
	if err := errors.Join(enc.Encode(map[string][]settings.Pin{"pins": {p}}), enc.Close()); err != nil {
		return report.Fail("cannot print the pin: %v", err)
	}
	fmt.Fprintln(o.Out, "Read the tree with these two commands, built from the pin's name and tree:")
	commands, err := readingCommands(r, p.Name, p.Tree, onMain)
	if err != nil {
		return err
	}
	for _, command := range commands {
		fmt.Fprintln(o.Out, "  "+command)
	}
	return nil
}

// SkillApply is koryph skill apply: on plan/<slug>, it places the tree of each pin the approved plan carries, with
// its lock entry and the link when that is missing, and commits those paths alone through the hooks.
func SkillApply(r *git.Repo, o report.IO) error {
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	b, err := r.Branch()
	if err != nil {
		return err
	}
	slug, onPlan := strings.CutPrefix(b, "plan/")
	if !onPlan {
		return report.Refuse("the apply", "the checkout is on '"+b+"', not a plan's branch",
			"run koryph skill apply on the plan/<slug> branch of an approved plan that carries pins", "you")
	}
	if err := plan.RequireSlug("the apply", slug); err != nil {
		return err
	}
	p, err := plan.Approved(r, slug, c)
	if err != nil {
		return err
	}
	file := "plans/" + slug + ".md"
	if len(p.Pins) == 0 {
		return report.Refuse("the apply", file+" carries no pin",
			"copy the pins: block koryph skill fetch printed into it", "owner")
	}
	link := filepath.Join(r.Top, settings.SkillsLink)
	info, err := os.Lstat(link)
	makeLink := err != nil
	if err == nil && info.IsDir() {
		return report.Refuse("the apply", settings.SkillsLink+" is a real directory: move its skills into "+
			settings.SkillsDir+" in a plan", "move them in a plan of their own, then koryph skill apply again", "you")
	}
	if err := plan.CheckPins(r, "the apply", file, p); err != nil {
		return err
	}
	paths := []string{settings.LockFile, settings.SkillsLink}
	for _, q := range p.Pins {
		paths = append(paths, settings.SkillsDir+q.Name)
	}
	// Ignored files count too: the apply replaces each folder whole.
	status, err := r.Must(append([]string{"status", "--porcelain=v1", "--untracked-files=all", "--ignored", "--"},
		paths...)...)
	if err != nil {
		return err
	}
	if status != "" {
		return report.Refuse("the apply", "the skills' folders, the lock or the link have uncommitted changes",
			"commit or discard them, then koryph skill apply again", "you")
	}
	locked, err := settings.ReadLock(r, "HEAD")
	if err != nil {
		return err
	}
	// changed are the paths the apply writes or removes, each checked against files: before anything changes, so the
	// commit guard refuses none.
	changed := []string{settings.LockFile}
	if makeLink {
		changed = append(changed, settings.SkillsLink)
	}
	var outside []string
	for _, f := range changed {
		if !settings.Matches(f, p.Files) {
			outside = append(outside, f)
		}
	}
	for _, q := range p.Pins {
		files, err := pinFiles(r, c, q, locked)
		if err != nil {
			return err
		}
		for _, f := range files {
			changed = append(changed, f.path)
			if !settings.Matches(f.path, p.Files) {
				outside = append(outside, blobLabel(f))
			}
		}
	}
	if outside != nil {
		return report.Refuse("the apply", file+" files: do not match "+strings.Join(outside, ", "),
			"ask the owner to list them in the plan's files:", "owner")
	}
	if err := place(r, o, p.Pins, locked, link, makeLink, changed); err != nil {
		undo := unplace(r, changed)
		// Only the commit refuses once placing began; with the placing undone, its refusal says so.
		var refusal report.Refusal
		if undo == nil && errors.As(err, &refusal) {
			refusal.Why += ", so nothing is placed"
			return refusal
		}
		return report.Undone(err, undo, "the skills' folders, the lock and the link")
	}
	for _, q := range p.Pins {
		fmt.Fprintf(o.Out, "placed: %s at tree %s\n", q.Name, q.Tree)
	}
	return nil
}

// pinFiles checks pin q before its apply: the object store holds its commit and tree, the tree is the commit's
// folder, an installed folder has a lock entry in locked, and the tree passes doctor's checks with c's exceptions. It
// returns the files the apply writes or removes: the tree's, and the installed copy's, which came from a source too.
func pinFiles(r *git.Repo, c settings.Config, q settings.Pin, locked []settings.Pin) ([]skillFile, error) {
	folder := settings.SkillsDir + q.Name
	at, _, err := r.Run("rev-parse", "-q", "--verify", "--end-of-options", q.Commit+":"+q.Path)
	if err != nil {
		return nil, err
	}
	_, code, err := r.Run("cat-file", "-e", q.Tree+"^{tree}")
	if err != nil {
		return nil, err
	}
	if code != 0 || strings.TrimSpace(at) != q.Tree {
		return nil, report.Refuse("the apply", fmt.Sprintf("the object store lacks skill %q's commit or tree, or the "+
			"tree is not the commit's folder", q.Name), fmt.Sprintf("koryph skill fetch %s %s %s, then koryph skill apply "+
			"again", q.Source, q.Path, q.Commit), "you")
	}
	committed, err := r.Must("ls-tree", "HEAD", "--", folder)
	if err != nil {
		return nil, err
	}
	if committed != "" && !slices.ContainsFunc(locked, func(l settings.Pin) bool { return l.Name == q.Name }) {
		return nil, report.Refuse("the apply", fmt.Sprintf("skill %q is a folder with no lock entry, written by hand",
			q.Name), "remove it through a plan of its own first", "you")
	}
	checked, err := checkTree(r, c, q.Name, q.Tree)
	if err != nil {
		return nil, err
	}
	if checked.found != nil {
		return nil, report.Refuse("the apply", strings.Join(checked.found, "; "), "ask the owner to replace the pin",
			"you")
	}
	// Each installed file is named by its blob.
	files := checked.files
	installed, err := r.Must("ls-tree", "-r", "-z", "--format=%(objectname) %(path)", "HEAD", "--", folder+"/")
	if err != nil {
		return nil, err
	}
	for _, entry := range strings.Split(installed, "\x00") {
		if id, f, ok := strings.Cut(entry, " "); ok {
			files = append(files, skillFile{path: f, blob: id})
		}
	}
	return files, nil
}

// place places each of pins' trees, adds it to locked, writes the lock and, when makeLink, the link, and commits the
// paths changed alone.
func place(r *git.Repo, o report.IO, pins, locked []settings.Pin, link string, makeLink bool, changed []string) error {
	for _, q := range pins {
		folder := settings.SkillsDir + q.Name
		if _, err := r.Must("rm", "-rq", "--ignore-unmatch", "--", folder); err != nil {
			return err
		}
		if _, err := r.Must("read-tree", "--prefix="+folder+"/", "-u", q.Tree); err != nil {
			return err
		}
		locked = slices.DeleteFunc(locked, func(l settings.Pin) bool { return l.Name == q.Name })
		locked = append(locked, q)
	}
	if err := writeLock(r, locked); err != nil {
		return err
	}
	if makeLink {
		if err := errors.Join(os.MkdirAll(filepath.Dir(link), 0o755),
			os.Symlink("../"+strings.TrimSuffix(settings.SkillsDir, "/"), link)); err != nil {
			return report.Fail("cannot make %s: %v", settings.SkillsLink, err)
		}
	}
	if _, err := r.Must("add", "--", settings.LockFile, settings.SkillsLink); err != nil {
		return err
	}
	return commitStaged(r, o, changed)
}

// unplace undoes a placing that stopped: every changed path was as committed before it, so it removes them, and the
// folders they leave empty, and puts back those HEAD holds, also when a file cannot be removed. Its error is the
// undoing's.
func unplace(r *git.Repo, changed []string) error {
	if _, err := r.Must(append([]string{"rm", "-rq", "--cached", "--ignore-unmatch", "--"}, changed...)...); err != nil {
		return err
	}
	slices.Sort(changed)
	var failed []string
	// Backward, so that where the apply made a file a folder, the folder's files go before its own path is removed.
	for _, f := range slices.Backward(changed) {
		err := os.Remove(filepath.Join(r.Top, f))
		// A path under a file, as one whose folder the apply made a file, does not exist either.
		if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
			failed = append(failed, err.Error())
		}
		// Else doctor would find an empty skill folder with no SKILL.md.
		for d := path.Dir(f); d != "."; d = path.Dir(d) {
			if os.Remove(filepath.Join(r.Top, d)) != nil {
				break
			}
		}
	}
	if err := putBack(r, changed); err != nil {
		failed = append(failed, report.Why(err))
	}
	if failed != nil {
		return report.Fail("%s", strings.Join(failed, "; "))
	}
	return nil
}

// putBack checks out those of paths that HEAD holds.
func putBack(r *git.Repo, paths []string) error {
	listed, err := r.Must(append([]string{"ls-tree", "-r", "-z", "--name-only", "HEAD", "--"}, paths...)...)
	if err != nil {
		return err
	}
	if committed := strings.FieldsFunc(listed, func(c rune) bool { return c == 0 }); committed != nil {
		_, err = r.Must(append([]string{"checkout", "HEAD", "--"}, committed...)...)
	}
	return err
}

// commitStaged commits HEAD with the index's entries for paths alone, through the hooks. It builds that commit in a
// temporary index, so git takes no file from the working tree, which a clean filter or an eol attribute would change,
// and other staged changes stay staged. A refused commit is a refusal whose why its caller ends, once it knows
// whether the placing was undone.
func commitStaged(r *git.Repo, o report.IO, paths []string) error {
	dir, err := os.MkdirTemp("", "koryph-apply")
	if err != nil {
		return report.Fail("cannot make a temporary directory: %v", err)
	}
	defer os.RemoveAll(dir)
	entries, err := r.Must(append([]string{"ls-files", "-s", "-z", "--"}, paths...)...)
	if err != nil {
		return err
	}
	run := func(stdin string, args ...string) error {
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = r.Top, strings.NewReader(stdin), o.Out, o.Err
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+filepath.Join(dir, "index"))
		return o.Run(cmd)
	}
	if err := errors.Join(run("", "read-tree", "HEAD"),
		run("", append([]string{"rm", "-rq", "--cached", "--ignore-unmatch", "--"}, paths...)...),
		run(entries, "update-index", "-z", "--index-info")); err != nil {
		return report.Fail("cannot stage the placed skills in a temporary index: %v", err)
	}
	if err := run("", "commit", "-q", "-m", "chore(skills): place fetched skills"); err != nil {
		return report.Refuse("the apply", "the commit was refused ("+err.Error()+", output above)",
			"fix what it reports, then koryph skill apply again", "you")
	}
	return nil
}
