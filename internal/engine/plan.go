// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// A slug becomes a ref and a path, so it may not climb out of either.
var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

func requireSlug(what, slug string) {
	if !slugPattern.MatchString(slug) || strings.Contains(slug, "..") {
		refuse(what, "'"+slug+"' is not a plan name",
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

func readPlan(slug string) plan { return planOnMain(slug, false) }

// planOnMain reads plans/<slug>.md on main. A text without front matter is a plan with no fields
// unless strict, which also fails one that opens its front matter and never closes it.
func planOnMain(slug string, strict bool) plan {
	text, ok := onMain("plans/" + slug + ".md")
	if !ok {
		refuse("work on plan/"+slug, "there is no plans/"+slug+".md on "+mainBranch(),
			"the owner commits the plan on "+mainBranch()+" and runs koryph approve "+slug, "owner")
	}
	p, err := parsePlan(slug, text, strict)
	if err != nil {
		fail("%v", err)
	}
	return p
}

// parsePlan reads text as plans/<slug>.md on main, as planOnMain does.
func parsePlan(slug, text string, strict bool) (plan, error) {
	var p plan
	front, ok := frontMatter(text)
	if strict && !ok && (text == "---" || strings.HasPrefix(text, "---\n")) {
		return p, fmt.Errorf("plans/%s.md on %s opens its front matter and never closes it", slug, mainBranch())
	}
	if ok && yaml.Unmarshal([]byte(front), &p) != nil {
		return p, fmt.Errorf("plans/%s.md on %s does not parse", slug, mainBranch())
	}
	return p, nil
}

// planSlugs are the slugs of the plans on main, README left out, in git's order.
func planSlugs() []string {
	var slugs []string
	for _, f := range strings.Split(must("ls-tree", "-z", "--name-only", mainID, "plans/"), "\x00") {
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

func refuseMerged(slug string) {
	refuse(
		"work on plan/"+slug,
		fmt.Sprintf("plans/%s.md on %s has status: done, so it is already merged", slug, mainBranch()),
		"koryph push, if origin lacks it; further work takes a new plan",
		"owner",
	)
}

// approvedPlan returns the plan for slug when it is approved and the approval is signed.
func approvedPlan(slug string, c config) plan {
	p := readPlan(slug)
	if p.Status == "done" {
		refuseMerged(slug)
	}
	if p.Status != "approved" {
		refuse(
			"work on plan/"+slug,
			fmt.Sprintf("plans/%s.md on %s has status '%s', not 'approved'", slug, mainBranch(), p.Status),
			"koryph approve "+slug,
			"owner",
		)
	}
	// The approval is the plan's last change on main, so any edit after it fails too, signed or not.
	file := "plans/" + slug + ".md"
	id, subject, _ := strings.Cut(
		strings.TrimSpace(must("log", "-1", "--first-parent", "--format=%H %s", mainID, "--", file)),
		" ",
	)
	// It changes the status line alone: an amended approval keeps the subject and may carry an edit.
	statusOnly := must("diff", "--numstat", "--no-renames", id+"^", id) == "1\t1\t"+file+"\n" &&
		strings.Contains(must("diff", "-U0", id+"^", id), "\n+status: approved\n")
	if subject != "docs(plans): approve "+slug || !statusOnly {
		refuse("work on plan/"+slug, fmt.Sprintf("plans/%s.md was last changed by %.7s, which is not its approval", slug, id),
			"set status: draft in plans/"+slug+".md and commit it, then koryph approve "+slug, "owner")
	}
	requireSigned("approve", slug, id, p.Files, c, false)
	return p
}

// requireSigned refuses unless commit, plan slug's last change, is signed by a key that counts for
// step: main's approvers always; main's delegates only when autonomy.<step> on main is delegate,
// no glob of the plan's files reaches a protected path, and the step is not an oversize merge.
func requireSigned(step, slug, commit string, files []string, c config, oversize bool) {
	file := "plans/" + slug + ".md"
	// Without a trust list nothing can be verified, so nothing is approved.
	approvers, ok := onMain("trust/approvers")
	if !ok {
		refuse(file, "there is no trust/approvers on "+mainBranch()+", so no approval can be verified",
			"the owner commits trust/approvers on "+mainBranch()+" in a clone where koryph setup has not yet run", "owner")
	}
	if delegates, ok := onMain("trust/delegates"); ok && c.Autonomy[step] == "delegate" && !oversize &&
		!slices.ContainsFunc(files, reachesProtected) {
		approvers += "\n" + delegates
	}
	if !signedBy(commit, approvers) {
		refuse(file, fmt.Sprintf("it was last changed by %.7s, which is not signed by a key in trust/approvers", commit),
			"koryph "+step+" "+slug, "owner")
	}
}

// signedBy reports whether commit carries an SSH signature by a key in allowed, an allowed-signers text.
func signedBy(commit, allowed string) bool {
	// G alone would also accept an OpenPGP signature the local keyring trusts; the verified key's
	// fingerprint shows the kind (SSH: SHA256:..., OpenPGP: a hex key id).
	out, code := withSigners(allowed, "log", "-1", "--format=%G? %GK", commit)
	if code != 0 {
		fail("git log of %s's signature failed with exit status %d", commit, code)
	}
	status, key, _ := strings.Cut(strings.TrimSpace(out), " ")
	return status == "G" && strings.HasPrefix(key, "SHA256:")
}

// withSigners runs git verifying SSH signatures against allowed, and returns its output and exit status.
func withSigners(allowed string, args ...string) (string, int) {
	signers, err := os.CreateTemp("", "koryph-signers")
	if err == nil {
		defer os.Remove(signers.Name())
		_, err = signers.WriteString(allowed)
		err = errors.Join(err, signers.Close())
	}
	if err != nil {
		fail("cannot write %s's approvers to a temporary file: %v", mainBranch(), err)
	}
	return git(append([]string{"-c", "gpg.ssh.allowedSignersFile=" + signers.Name()}, args...)...)
}

// protected are the paths only a plan an approver's key signs may change: the policy, the trust
// lists, the skills and the two attribute files that can change how git shows a skill's files. A
// path ending in / is a directory. The skills directory's own entry is listed too: a submodule
// entry or a file in its place is no path under it.
var protected = []string{
	"koryph.toml", "trust/", skillsDir, ".agents/skills", ".agents/skills.lock", skillsLink, ".gitattributes",
	".agents/.gitattributes",
}

// reachesProtected reports whether glob, by the rules of matches, can match a protected path: a
// file when the glob matches it, a directory when some path under it could match the glob.
func reachesProtected(glob string) bool {
	before, _, star := strings.Cut(glob, "*")
	// Runes, as ? takes one: a cut inside a character would not compile as a pattern.
	head := []rune(before)
	return slices.ContainsFunc(protected, func(p string) bool {
		if !strings.HasSuffix(p, "/") {
			return matches(p, []string{glob})
		}
		// Past its first * a glob can take any rest of the path, so only the text before it must agree with
		// the directory; without a * the glob must also go past the directory to name a path under it.
		dir := []rune(p)
		n := min(len(head), len(dir))
		return (star || len(head) > len(dir)) && matches(string(dir[:n]), []string{string(head[:n])})
	})
}

// requireAuthor refuses an author who is not a principal in main's trust lists (an approver is
// also an author). An author email is self-declared, so options on its line are not read.
func requireAuthor(email string) {
	var lists string
	found := false
	for _, f := range []string{"trust/approvers", "trust/authors"} {
		if text, ok := onMain(f); ok {
			lists += text + "\n"
			found = true
		}
	}
	if !found {
		refuse("the commit", "there is no trust/approvers or trust/authors on "+mainBranch()+", so no author can be checked",
			"the owner commits the trust lists on "+mainBranch()+" in a clone where koryph setup has not yet run", "owner")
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
	refuse("the commit", "author "+email+" is not in trust/approvers or trust/authors",
		"set this clone's user.email to an address trust/approvers or trust/authors lists, or add "+email+
			" to trust/authors through a plan", "owner")
}
