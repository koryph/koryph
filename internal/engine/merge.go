// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
)

func merge(r *git.Repo, o report.IO, b Build, user, oversize, slug, note string) {
	c := ksettings.Load(r)
	requireSlug("the merge", slug)
	r.RequireCleanMain("the merge")
	if note == "" {
		report.Refuse("the merge", "no note was given", "koryph merge "+slug+" <NOTE>, NOTE being the reviewer's note", "you")
	}
	level := requireIndependence(r, "the merge", c, userSettings(user, b.Assets))
	key := r.SigningKey("the merge")
	out, code := r.Run("rev-parse", "--verify", "--quiet", "refs/heads/plan/"+slug+"^{commit}")
	if code != 0 {
		// A merge deletes the branch, so a merged plan says so; any other plan, or none, has no branch.
		if text, planned := r.OnMain("plans/" + slug + ".md"); planned {
			if p, err := parsePlan(r, slug, text, false); err == nil && p.Status == "done" {
				refuseMerged(r, slug)
			}
		}
		report.Refuse("the merge", "there is no branch plan/"+slug, "name an existing plan branch", "owner")
	}
	orig, base := strings.TrimSpace(out), r.MainID
	out, code = r.Run("merge-base", base, orig)
	if code != 0 {
		report.Refuse(
			"the merge",
			"plan/"+slug+" shares no history with "+r.Main,
			"branch it from "+r.Main,
			"owner",
		)
	}
	fork := strings.TrimSpace(out)
	p := approvedPlan(r, slug, c)
	oversize = strings.TrimSpace(report.Printable(oversize, ""))
	// The placeholder pasted as it is states no reason, as for the note's lines (stated).
	if oversize == "<reason>" {
		oversize = ""
	}
	if p.size() == 0 {
		report.Refuse(
			"the merge",
			"plans/"+slug+".md states no size",
			"have the owner amend the plan on "+r.Main,
			"owner",
		)
	}
	if n := lines(
		r,
		c,
		fork,
		orig,
	); float64(n.product) > c.Refinement.SizeCap*float64(p.size())+ksettings.Eps &&
		oversize == "" {
		report.Refuse("the merge", fmt.Sprintf("plan/%s adds %d lines of product code, over %g times its size: %d",
			slug, n.product, c.Refinement.SizeCap, p.size()),
			"have the reviewer state whether each line over the cap is needed; "+
				"merge with OVERSIZE=<reason> and an approver's key", "owner")
	}
	// Checked before anything of the branch runs, and before a rebase could drop a merge commit.
	checkCommits(r, o, slug, p, fork+".."+orig)
	tip := orig
	// Verification ran against the branch's base; when main has moved it proves nothing about the
	// combined code.
	if fork != base {
		tip = rebaseAndVerify(r, o, b, slug, p, base, orig)
		checkCommits(r, o, slug, p, base+".."+tip)
	}
	n, all, body, used := card(r, o, c, slug, tip, base, note, level)
	if strings.TrimSpace(body) == "" {
		report.Refuse("the note", "'"+note+"' is empty", "pass the reviewer's note as a Markdown file", "you")
	} else if git.Scissors.MatchString(body) {
		report.Refuse(
			"the note",
			"'"+note+"' holds a scissors line, which would hide the done commit's trailers",
			"remove that line from the note",
			"you",
		)
	} else if n.product > p.size() && !stated(body, "Over target:") {
		report.Refuse("the merge", fmt.Sprintf("plan/%s adds %d lines of product code, over its size: %d, "+
			"and no line of the note starts 'Over target: ' with a reason", slug, n.product, p.size()),
			"have the reviewer add to the note a line 'Over target: ' and what the extra product lines are for", "you")
	} else if used < 0 {
		report.Refuse("the merge",
			"the note does not hold exactly one line 'Fix cycles: <n>' whose <n> koryph reads as a whole number",
			"have the reviewer write in the note one line 'Fix cycles: ' and the fix cycles the plan used", "you")
	} else if used > c.Refinement.FixCycles && !stated(body, "Past the cycles:") {
		report.Refuse("the merge", fmt.Sprintf("the note states %d fix cycles, over refinement.fix_cycles: %d, "+
			"and no line of the note starts 'Past the cycles: ' with a reason", used, c.Refinement.FixCycles),
			"have the reviewer add to the note a line 'Past the cycles: ' and why the plan needed them", "you")
	}
	if c.Autonomy["merge"] == "owner" {
		report.Confirm(o, "the merge", tip, "Fast-forward "+r.Main+" to plan/"+slug+"?")
	}
	if strings.TrimSpace(r.Must("rev-parse", "--verify", r.MainRef()+"^{commit}")) != base {
		report.Refuse(
			"the merge",
			r.Main+" moved after the card was printed, so nothing was done",
			"koryph merge "+slug+" <NOTE> again",
			"owner",
		)
	}
	// The confirmed commit, not whatever the branch points at by now.
	r.Must("merge", "--quiet", "--ff-only", tip)
	message := fmt.Sprintf("docs(plans): mark %s done\n\n%s\n\nProduct: %d\nTests: %d\nDocs: %d\n"+
		"Size: %d\nTotal: %d\nBase: %s\nIndependence: %s\n", slug, body, n.product, n.tests, n.docs, p.size(),
		all, base, level)
	if oversize != "" {
		message += "Oversize: " + oversize + "\n"
	}
	commitStatus(r, o, "merge", slug, "done", message, key, base, p.Files, c, oversize != "")
	// main holds rebased copies, so git calls the branch unmerged. A branch checked out, or moved
	// since it was read (commits nobody confirmed), stays.
	ref := "refs/heads/plan/" + slug
	code = 1
	if strings.TrimSpace(r.Must("for-each-ref", "--format=%(worktreepath)", ref)) == "" {
		_, code = r.Run("update-ref", "-d", ref, orig)
	}
	if code != 0 {
		fmt.Fprintf(o.Out, "plan/%s is checked out or has moved; remove it when done: git branch -D plan/%s\n", slug, slug)
	}
	fmt.Fprintln(o.Out, "merged. Push when ready: koryph push")
}

// stated tells whether a line of note starts with key and a reason; the placeholder <reason>,
// pasted as it is, is not one.
func stated(note, key string) bool {
	reasons := regexp.MustCompile(`(?m)^`+key+`[ \t]*(.*\S)`).FindAllStringSubmatch(note, -1)
	return slices.ContainsFunc(reasons, func(m []string) bool { return m[1] != "<reason>" })
}

// Every commit lands on main, not only the net diff; git am runs no pre-commit, so authors too.
func checkCommits(r *git.Repo, o report.IO, slug string, p plan, rng string) {
	checkPlan(
		r,
		o,
		slug,
		p,
		strings.FieldsFunc(
			r.Must("log", "--format=", "--name-only", "-z", "--no-renames", rng),
			func(r rune) bool { return r == 0 },
		),
	)
	emails := strings.Split(r.Must("log", "--format=%ae", rng), "\n")
	for _, email := range emails[:len(emails)-1] { // an empty address is a record too
		requireAuthor(r, email)
	}
	if r.Must("rev-list", "--merges", rng) != "" {
		report.Refuse("the merge", "plan/"+slug+" contains merge commits", "rebase it onto "+r.Main, "owner")
	}
	if m := doneRecord.FindStringSubmatch(r.Must("log", "--abbrev=12", "--format=%h %s", rng)); m != nil {
		report.Refuse(
			"the merge",
			"commit "+m[1]+" has the subject of a done record, which only koryph merge writes",
			"reword it on the branch",
			"you",
		)
	}
	for _, id := range strings.Fields(r.Must("rev-list", rng)) {
		if planOf(r, id) != slug {
			report.Refuse("the merge", fmt.Sprintf("commit %.12s does not carry the trailer Plan: plans/%s.md", id, slug),
				"amend it on plan/"+slug+" (git commit --amend), where the commit-msg hook adds the trailer", "you")
		}
	}
}

func rebaseAndVerify(r *git.Repo, o report.IO, b Build, slug string, p plan, base, tip string) string {
	if !p.listed() {
		report.Refuse(
			"the merge",
			"verify: in plans/"+slug+".md on "+r.Main+" is not a list of commands",
			"list each command as one string",
			"owner",
		)
	}
	commands := p.Verify.([]any)
	wt, err := os.MkdirTemp("", "koryph-merge")
	if err != nil {
		report.Fail("cannot make a temporary directory: %v", err)
	}
	defer os.RemoveAll(wt)
	r.Must("worktree", "add", "--quiet", "--detach", wt, tip)
	defer r.Must("worktree", "remove", "--force", wt)
	// Author dates make the rebased ids reproducible.
	if _, code := r.Run("-C", wt, "rebase", "--quiet", "--committer-date-is-author-date", base); code != 0 {
		report.Refuse(
			"the merge",
			"plan/"+slug+" conflicts with "+r.Main,
			"resolve it on the branch, then koryph merge "+slug+" <NOTE> again",
			"owner",
		)
	}
	// Read before any command runs: a commit a verify command makes is not what was verified.
	rebased := strings.TrimSpace(r.Must("-C", wt, "rev-parse", "HEAD"))
	generate(r, b.Assets, b.Stamp, wt, "the merge", "plan/"+slug+" rebased onto "+r.Main+
		" tracks files under .koryph/, which the merge writes before verify: runs")
	for _, command := range commands {
		fmt.Fprintln(o.Out, "verify: "+command.(string))
		cmd := exec.Command("sh", "-c", command.(string))
		cmd.Dir, cmd.Stdout, cmd.Stderr, cmd.Env = wt, o.Out, o.Err, verifyEnv()
		var exit *exec.ExitError
		if err := cmd.Run(); errors.As(err, &exit) {
			report.Refuse(
				"the merge",
				fmt.Sprintf(
					"verify command '%s' failed with exit status %d (output above), so %s is unchanged",
					command,
					exit.ExitCode(),
					r.Main,
				),
				"have plan/"+slug+" fixed, then koryph merge "+slug+" <NOTE> again",
				"owner",
			)
		} else if err != nil {
			report.Fail("cannot run verify command '%s': %v", command, err)
		}
	}
	return rebased
}

// verifyEnv is the environment of a verify: line, as the owner would type it: the merge's own
// settings and make's, CONFIRM above all, stay out.
func verifyEnv() []string {
	return slices.DeleteFunc(os.Environ(), func(v string) bool {
		return slices.Contains(
			[]string{"CONFIRM", "OVERSIZE", "P", "FILE", "MAKEFLAGS", "MFLAGS", "MAKEOVERRIDES", "MAKELEVEL"},
			strings.SplitN(v, "=", 2)[0],
		)
	})
}
