// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package plan reads a plan: its front matter, its approval and signature, its scope checks, the done
// record and the counted lines.
package plan

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
	"go.yaml.in/yaml/v3"
)

// A slug becomes a ref and a path, so it may not climb out of either.
var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

func RequireSlug(what, slug string) error {
	if !slugPattern.MatchString(slug) || strings.Contains(slug, "..") {
		return report.Refuse(what, "'"+slug+"' is not a plan name",
			"name a plan by its slug (lowercase letters, digits, dots, dashes, underscores)", "you")
	}
	return nil
}

// Plan is a plan's front matter as committed on main.
type Plan struct {
	Status string
	Spec   string
	Size   string
	Issue  string
	Files  []string
	Skills []string
	// Each fetched skill's pin, copied from koryph skill fetch's output.
	Pins   []settings.Pin
	Verify Verify // checked to be a list of commands at approval and when they run
}

// Verify is a plan's verify:, which a plan approved before koryph approve checked it may hold in any shape.
type Verify struct {
	Commands []string
	// Whether verify: is a list of commands, each one string.
	Listed bool
}

// UnmarshalYAML never fails, so a plan with verify: in another shape still reads: its commands are listed only when
// the node is a sequence of strings.
func (v *Verify) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.SequenceNode {
		return nil
	}
	commands := []string{}
	for _, c := range n.Content {
		if c.Kind == yaml.AliasNode {
			c = c.Alias
		}
		if c.Kind != yaml.ScalarNode || c.ShortTag() != "!!str" {
			return nil
		}
		commands = append(commands, c.Value)
	}
	*v = Verify{commands, true}
	return nil
}

// Listed reports whether verify: is a list of commands, each one string.
func (p Plan) Listed() bool { return p.Verify.Listed }

// Target is the plan's size: when it is a positive number of added lines, else 0.
func (p Plan) Target() int {
	n, err := strconv.Atoi(p.Size)
	if err != nil || !regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(p.Size) {
		return 0
	}
	return n
}

func Read(r *git.Repo, slug string) (Plan, error) { return OnMain(r, slug, false) }

// OnMain reads plans/<slug>.md on main. A text without front matter is a plan with no fields
// unless strict, which also fails one that opens its front matter and never closes it.
func OnMain(r *git.Repo, slug string, strict bool) (Plan, error) {
	text, ok, err := r.OnMain("plans/" + slug + ".md")
	if err != nil {
		return Plan{}, err
	}
	if !ok {
		return Plan{}, report.Refuse("work on plan/"+slug, "there is no plans/"+slug+".md on "+r.Main,
			"the owner commits the plan on "+r.Main+" and runs koryph approve "+slug, "owner")
	}
	p, err := Parse(r, slug, text, strict)
	if err != nil {
		return p, report.Fail("%v", err)
	}
	return p, nil
}

// Parse reads text as plans/<slug>.md on main, as planOnMain does.
func Parse(r *git.Repo, slug, text string, strict bool) (Plan, error) {
	var p Plan
	front, ok := FrontMatter(text)
	if strict && !ok && (text == "---" || strings.HasPrefix(text, "---\n")) {
		return p, fmt.Errorf("plans/%s.md on %s opens its front matter and never closes it", slug, r.Main)
	}
	if ok && yaml.Unmarshal([]byte(front), &p) != nil {
		return p, fmt.Errorf("plans/%s.md on %s does not parse", slug, r.Main)
	}
	return p, nil
}

// Slugs are the slugs of the plans on main, README left out, in git's order.
func Slugs(r *git.Repo) ([]string, error) {
	listing, err := r.Must("ls-tree", "-z", "--name-only", r.MainID, "plans/")
	var slugs []string
	for _, f := range strings.Split(listing, "\x00") {
		if slug, ok := strings.CutSuffix(strings.TrimPrefix(f, "plans/"), ".md"); ok && slug != "README" {
			slugs = append(slugs, slug)
		}
	}
	return slugs, err
}

// FrontMatter is the text between a first line --- and the next line ---, which may be empty or end the
// text with no newline, and whether text opens with both.
func FrontMatter(text string) (string, bool) {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	end := slices.Index(lines[1:], "---")
	if lines[0] != "---" || end < 0 {
		return "", false
	}
	return strings.Join(lines[1:end+1], "\n"), true
}

// MergedWhy is why a plan with status: done is no longer worked on.
func MergedWhy(r *git.Repo, slug string) string {
	return fmt.Sprintf("plans/%s.md on %s has status: done, so it is already merged", slug, r.Main)
}

func RefuseMerged(r *git.Repo, slug string) error {
	return report.Refuse(
		"work on plan/"+slug,
		MergedWhy(r, slug),
		"koryph push, if origin lacks it; further work takes a new plan",
		"owner",
	)
}

// RefuseMergedKept refuses plan slug, done, whose branch is left and whose done commit records no Branch: that counts.
func RefuseMergedKept(r *git.Repo, slug string) error {
	return report.Refuse("work on plan/"+slug, MergedWhy(r, slug), "its done commit records no Branch: koryph can trust, "+
		"so the owner deletes plan/"+slug+" once: git branch -D plan/"+slug+"; koryph push, if origin lacks it; "+
		"further work takes a new plan", "owner")
}

// Approved returns the plan for slug when it is approved and the approval is signed.
func Approved(r *git.Repo, slug string, c settings.Config) (Plan, error) {
	p, err := Read(r, slug)
	if err != nil {
		return p, err
	}
	return p, RequireApproved(r, slug, p, c)
}

// RequireApproved refuses p, plan slug as read from main, unless it is approved and the approval is signed.
func RequireApproved(r *git.Repo, slug string, p Plan, c settings.Config) error {
	if p.Status == "done" {
		return RefuseMerged(r, slug)
	}
	if p.Status != "approved" {
		return report.Refuse(
			"work on plan/"+slug,
			fmt.Sprintf("plans/%s.md on %s has status '%s', not 'approved'", slug, r.Main, p.Status),
			"koryph approve "+slug,
			"owner",
		)
	}
	// The approval is the plan's last change on main, so any edit after it fails too, signed or not.
	file := "plans/" + slug + ".md"
	last, err := r.Must("log", "-1", "--first-parent", "--format=%H %s", r.MainID, "--", file)
	if err != nil {
		return err
	}
	id, subject, _ := strings.Cut(strings.TrimSpace(last), " ")
	// It changes the status line alone: an amended approval keeps the subject and may carry an edit.
	statusOnly, err := setsStatus(r, id, slug, "", "approved")
	if err != nil {
		return err
	}
	if subject != "docs(plans): approve "+slug || !statusOnly {
		return report.Refuse(
			"work on plan/"+slug,
			fmt.Sprintf("plans/%s.md was last changed by %.7s, which is not its approval", slug, id),
			"set status: draft in plans/"+slug+".md and commit it, then koryph approve "+slug,
			"owner",
		)
	}
	return RequireSigned(r, "approve", slug, id, p.Files, c, false)
}

// setsStatus tells whether commit id changes plans/<slug>.md alone, and that by one line, which sets its front
// matter's status from from, or from any other status when from is empty, to to.
func setsStatus(r *git.Repo, id, slug, from, to string) (bool, error) {
	file := "plans/" + slug + ".md"
	numstat, err := r.Must("diff", "--numstat", "--no-renames", id+"^", id)
	if err != nil || numstat != "1\t1\t"+file+"\n" {
		return false, err
	}
	var status [2]string
	for i, rev := range []string{id + "^", id} {
		text, err := r.Must("show", rev+":"+file)
		if err != nil {
			return false, err
		}
		// A front matter that does not parse sets no status.
		if p, err := Parse(r, slug, text, false); err == nil {
			status[i] = p.Status
		}
	}
	return status[1] == to && status[0] != to && (from == "" || status[0] == from), nil
}

// RequireSigned refuses unless commit, plan slug's last change, is signed by a key that counts for
// step: main's approvers always; main's delegates only when autonomy.<step> on main is delegate,
// no glob of the plan's files reaches a protected path, and the step is not an oversize merge.
func RequireSigned(r *git.Repo, step, slug, commit string, files []string, c settings.Config, oversize bool) error {
	file := "plans/" + slug + ".md"
	// Without a trust list nothing can be verified, so nothing is approved.
	approvers, ok, err := r.OnMain("trust/approvers")
	if err != nil {
		return err
	}
	if !ok {
		return report.Refuse(file, "there is no trust/approvers on "+r.Main+", so no approval can be verified",
			"the owner commits trust/approvers on "+r.Main+" in a clone where koryph setup has not yet run", "owner")
	}
	delegates, ok, err := r.OnMain("trust/delegates")
	if err != nil {
		return err
	}
	if ok && c.Autonomy[step] == "delegate" && !oversize && !slices.ContainsFunc(files, settings.ReachesProtected) {
		approvers += "\n" + delegates
	}
	if signed, err := r.SignedBy(commit, approvers); err != nil {
		return err
	} else if !signed {
		return report.Refuse(
			file,
			fmt.Sprintf("it was last changed by %.7s, which is not signed by a key in trust/approvers", commit),
			"koryph "+step+" "+slug,
			"owner",
		)
	}
	return nil
}

// RequireAuthor refuses an author who is not a principal in main's trust lists (an approver is
// also an author). An author email is self-declared, so options on its line are not read.
func RequireAuthor(r *git.Repo, email string) error {
	var lists string
	found := false
	for _, f := range []string{"trust/approvers", "trust/authors"} {
		text, ok, err := r.OnMain(f)
		if err != nil {
			return err
		}
		if ok {
			lists += text + "\n"
			found = true
		}
	}
	if !found {
		return report.Refuse(
			"the commit",
			"there is no trust/approvers or trust/authors on "+r.Main+", so no author can be checked",
			"the owner commits the trust lists on "+r.Main+" in a clone where koryph setup has not yet run",
			"owner",
		)
	}
	for _, line := range strings.Split(lists, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && !strings.HasPrefix(line, "#") {
			for _, p := range strings.Split(fields[0], ",") {
				if p == email && p != "" {
					return nil
				}
			}
		}
	}
	return report.Refuse("the commit", "author "+email+" is not in trust/approvers or trust/authors",
		"set this clone's user.email to an address trust/approvers or trust/authors lists, or add "+email+
			" to trust/authors through a plan", "owner")
}

// Check refuses paths outside the files: of plan p, the approved plan of slug.
func Check(r *git.Repo, o report.IO, slug string, p Plan, paths []string) error {
	if len(p.Files) == 0 {
		return report.Refuse(
			"work on plan/"+slug,
			"plans/"+slug+".md lists no files",
			"ask the owner to list the plan's files",
			"owner",
		)
	}
	bad := false
	for _, path := range paths {
		if !settings.Matches(path, p.Files) {
			fmt.Fprintf(o.Err, "%s is outside plans/%s.md files:\n", path, slug)
			bad = true
		}
	}
	if bad {
		return report.Refuse("the change", "files outside plans/"+slug+".md are listed above",
			"leave them out, or ask the owner to amend the plan on "+r.Main, "owner")
	}
	return nil
}

// CheckPins refuses what unless the pins of plan p, plans/<slug>.md at file, keep pinsFault's rule and are in a plan
// whose files: match each skill's SKILL.md and the lock, as the commit guard reads files:.
func CheckPins(r *git.Repo, what, file string, p Plan) error {
	i, why, err := settings.PinsFault(r, p.Pins)
	if err != nil {
		return err
	}
	for j, q := range p.Pins {
		if md := settings.SkillsDir + q.Name + "/SKILL.md"; why == "" &&
			!(settings.Matches(md, p.Files) && settings.Matches(settings.LockFile, p.Files)) {
			i, why = j+1, "is in a plan whose files: do not match "+md+" and "+settings.LockFile
		}
	}
	if why != "" {
		return report.Refuse(what, fmt.Sprintf("%s's pin %d %s", file, i, why),
			"copy the pins: block koryph skill fetch printed, and list the skill's folder and "+settings.LockFile+" in files:",
			"owner")
	}
	return nil
}
