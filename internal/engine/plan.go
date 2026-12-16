// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
	"go.yaml.in/yaml/v3"
)

// A slug becomes a ref and a path, so it may not climb out of either.
var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

func requireSlug(what, slug string) {
	if !slugPattern.MatchString(slug) || strings.Contains(slug, "..") {
		report.Refuse(what, "'"+slug+"' is not a plan name",
			"name a plan by its slug (lowercase letters, digits, dots, dashes, underscores)", "you")
	}
}

// plan is a plan's front matter as committed on main.
type plan struct {
	Status string
	Spec   string
	Size   string
	Issue  string
	Files  []string
	Skills []string
	// Each fetched skill's pin, copied from koryph skill fetch's output.
	Pins   []pin
	Verify any // checked to be a list of commands at approval and when they run
}

// listed reports whether verify: is a list of commands, each one string.
func (p plan) listed() bool {
	commands, isList := p.Verify.([]any)
	return isList && !slices.ContainsFunc(commands, func(c any) bool { _, isString := c.(string); return !isString })
}

// size is the plan's size: when it is a positive number of added lines, else 0.
func (p plan) size() int {
	n, err := strconv.Atoi(p.Size)
	if err != nil || !regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(p.Size) {
		return 0
	}
	return n
}

func readPlan(r *git.Repo, slug string) plan { return planOnMain(r, slug, false) }

// planOnMain reads plans/<slug>.md on main. A text without front matter is a plan with no fields
// unless strict, which also fails one that opens its front matter and never closes it.
func planOnMain(r *git.Repo, slug string, strict bool) plan {
	text, ok := r.OnMain("plans/" + slug + ".md")
	if !ok {
		report.Refuse("work on plan/"+slug, "there is no plans/"+slug+".md on "+r.Main,
			"the owner commits the plan on "+r.Main+" and runs koryph approve "+slug, "owner")
	}
	p, err := parsePlan(r, slug, text, strict)
	if err != nil {
		report.Fail("%v", err)
	}
	return p
}

// parsePlan reads text as plans/<slug>.md on main, as planOnMain does.
func parsePlan(r *git.Repo, slug, text string, strict bool) (plan, error) {
	var p plan
	front, ok := frontMatter(text)
	if strict && !ok && (text == "---" || strings.HasPrefix(text, "---\n")) {
		return p, fmt.Errorf("plans/%s.md on %s opens its front matter and never closes it", slug, r.Main)
	}
	if ok && yaml.Unmarshal([]byte(front), &p) != nil {
		return p, fmt.Errorf("plans/%s.md on %s does not parse", slug, r.Main)
	}
	return p, nil
}

// planSlugs are the slugs of the plans on main, README left out, in git's order.
func planSlugs(r *git.Repo) []string {
	var slugs []string
	for _, f := range strings.Split(r.Must("ls-tree", "-z", "--name-only", r.MainID, "plans/"), "\x00") {
		if slug, ok := strings.CutSuffix(strings.TrimPrefix(f, "plans/"), ".md"); ok && slug != "README" {
			slugs = append(slugs, slug)
		}
	}
	return slugs
}

// frontMatter is the text between a first line --- and the next line ---, which may be empty or end the
// text with no newline, and whether text opens with both.
func frontMatter(text string) (string, bool) {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	end := slices.Index(lines[1:], "---")
	if lines[0] != "---" || end < 0 {
		return "", false
	}
	return strings.Join(lines[1:end+1], "\n"), true
}

func refuseMerged(r *git.Repo, slug string) {
	report.Refuse(
		"work on plan/"+slug,
		fmt.Sprintf("plans/%s.md on %s has status: done, so it is already merged", slug, r.Main),
		"koryph push, if origin lacks it; further work takes a new plan",
		"owner",
	)
}

// approvedPlan returns the plan for slug when it is approved and the approval is signed.
func approvedPlan(r *git.Repo, slug string, c ksettings.Config) plan {
	p := readPlan(r, slug)
	if p.Status == "done" {
		refuseMerged(r, slug)
	}
	if p.Status != "approved" {
		report.Refuse(
			"work on plan/"+slug,
			fmt.Sprintf("plans/%s.md on %s has status '%s', not 'approved'", slug, r.Main, p.Status),
			"koryph approve "+slug,
			"owner",
		)
	}
	// The approval is the plan's last change on main, so any edit after it fails too, signed or not.
	file := "plans/" + slug + ".md"
	id, subject, _ := strings.Cut(
		strings.TrimSpace(r.Must("log", "-1", "--first-parent", "--format=%H %s", r.MainID, "--", file)),
		" ",
	)
	// It changes the status line alone: an amended approval keeps the subject and may carry an edit.
	statusOnly := r.Must("diff", "--numstat", "--no-renames", id+"^", id) == "1\t1\t"+file+"\n" &&
		strings.Contains(r.Must("diff", "-U0", id+"^", id), "\n+status: approved\n")
	if subject != "docs(plans): approve "+slug || !statusOnly {
		report.Refuse(
			"work on plan/"+slug,
			fmt.Sprintf("plans/%s.md was last changed by %.7s, which is not its approval", slug, id),
			"set status: draft in plans/"+slug+".md and commit it, then koryph approve "+slug,
			"owner",
		)
	}
	requireSigned(r, "approve", slug, id, p.Files, c, false)
	return p
}

// requireSigned refuses unless commit, plan slug's last change, is signed by a key that counts for
// step: main's approvers always; main's delegates only when autonomy.<step> on main is delegate,
// no glob of the plan's files reaches a protected path, and the step is not an oversize merge.
func requireSigned(r *git.Repo, step, slug, commit string, files []string, c ksettings.Config, oversize bool) {
	file := "plans/" + slug + ".md"
	// Without a trust list nothing can be verified, so nothing is approved.
	approvers, ok := r.OnMain("trust/approvers")
	if !ok {
		report.Refuse(file, "there is no trust/approvers on "+r.Main+", so no approval can be verified",
			"the owner commits trust/approvers on "+r.Main+" in a clone where koryph setup has not yet run", "owner")
	}
	if delegates, ok := r.OnMain("trust/delegates"); ok && c.Autonomy[step] == "delegate" && !oversize &&
		!slices.ContainsFunc(files, ksettings.ReachesProtected) {
		approvers += "\n" + delegates
	}
	if !r.SignedBy(commit, approvers) {
		report.Refuse(
			file,
			fmt.Sprintf("it was last changed by %.7s, which is not signed by a key in trust/approvers", commit),
			"koryph "+step+" "+slug,
			"owner",
		)
	}
}

// requireAuthor refuses an author who is not a principal in main's trust lists (an approver is
// also an author). An author email is self-declared, so options on its line are not read.
func requireAuthor(r *git.Repo, email string) {
	var lists string
	found := false
	for _, f := range []string{"trust/approvers", "trust/authors"} {
		if text, ok := r.OnMain(f); ok {
			lists += text + "\n"
			found = true
		}
	}
	if !found {
		report.Refuse(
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
					return
				}
			}
		}
	}
	report.Refuse("the commit", "author "+email+" is not in trust/approvers or trust/authors",
		"set this clone's user.email to an address trust/approvers or trust/authors lists, or add "+email+
			" to trust/authors through a plan", "owner")
}
