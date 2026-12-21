// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package workflow

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/hook"
	"github.com/koryph/koryph/internal/job"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/roles"
	"github.com/koryph/koryph/internal/settings"
	"github.com/koryph/koryph/internal/setup"
)

// Merge fast-forwards main to plan/<slug>, rebased and verified when main has moved, once the plan, its commits and
// the reviewer's note pass, and records the merge in a done commit signed with the signing key.
func Merge(r *git.Repo, o report.IO, assets fs.FS, stamp, user, oversize, slug, note string) error {
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	if err := plan.RequireSlug("the merge", slug); err != nil {
		return err
	}
	if err := r.RequireCleanMain("the merge"); err != nil {
		return err
	}
	if note == "" {
		return report.Refuse("the merge", "no note was given", "koryph merge "+slug+" <NOTE>, NOTE being the reviewer's note",
			"you")
	}
	u, err := roles.UserSettings(user, assets)
	if err != nil {
		return err
	}
	level, err := roles.RequireIndependence(r, "the merge", c, u)
	if err != nil {
		return err
	}
	key, err := r.SigningKey("the merge")
	if err != nil {
		return err
	}
	orig, err := branchTip(r, slug)
	if err != nil {
		return err
	}
	if err := refuseRebasing(r, c, slug); err != nil {
		return err
	}
	base := r.MainID
	fork, err := forkOf(r, "the merge", slug, orig)
	if err != nil {
		return err
	}
	p, err := plan.Approved(r, slug, c)
	if err != nil {
		return err
	}
	oversize = strings.TrimSpace(report.Printable(oversize, ""))
	// The placeholder pasted as it is states no reason, as for the note's lines (stated).
	if oversize == "<reason>" {
		oversize = ""
	}
	if p.Target() == 0 {
		return report.Refuse("the merge", "plans/"+slug+".md states no size", "have the owner amend the plan on "+r.Main,
			"owner")
	}
	// Checked before anything of the branch runs, and before a rebase could drop a merge commit.
	if err := checkCommits(r, o, slug, p, fork+".."+orig); err != nil {
		return err
	}
	tip := orig
	// Verification ran against the branch's base; when main has moved it proves nothing about the
	// combined code.
	if fork != base {
		if tip, err = rebaseAndVerify(r, o, assets, stamp, slug, c, p, fork, base, orig); err != nil {
			return err
		}
		if err := checkCommits(r, o, slug, p, base+".."+tip); err != nil {
			return err
		}
	}
	read, err := card(r, o, c, slug, tip, base, note, level)
	if err != nil {
		return err
	}
	if float64(read.n.Product) > c.Refinement.SizeCap*float64(p.Target())+settings.Eps && oversize == "" {
		return report.Refuse("the merge", fmt.Sprintf("plan/%s adds %d lines of product code, over %g times its size: %d",
			slug, read.n.Product, c.Refinement.SizeCap, p.Target()),
			"have the reviewer state whether each line over the cap is needed; "+
				"merge with OVERSIZE=<reason> and an approver's key", "owner")
	}
	if err := checkNote(c, p, read, slug, note); err != nil {
		return err
	}
	if c.Autonomy["merge"] == "owner" {
		if err := report.Confirm(o, "the merge", tip, "Fast-forward "+r.Main+" to plan/"+slug+"?"); err != nil {
			return err
		}
	}
	if now, err := r.Must("rev-parse", "--verify", r.MainRef()+"^{commit}"); err != nil {
		return err
	} else if strings.TrimSpace(now) != base {
		return report.Refuse("the merge", r.Main+" moved after the card was printed, so nothing was done",
			"koryph merge "+slug+" <NOTE> again", "owner")
	}
	if err := refuseRebasing(r, c, slug); err != nil {
		return err
	}
	if now, err := tipNow(r, slug); err != nil {
		return err
	} else if now != orig {
		return report.Refuse("the merge", "plan/"+slug+" moved after the merge read it, so nothing was done",
			"koryph merge "+slug+" <NOTE> again", "owner")
	}
	// The confirmed commit, not whatever the branch points at by now.
	if _, err := r.Must("merge", "--quiet", "--ff-only", tip); err != nil {
		return err
	}
	message := fmt.Sprintf("docs(plans): mark %s done\n\n%s\n\nProduct: %d\nTests: %d\nDocs: %d\n"+
		"Size: %d\nTotal: %d\nBase: %s\nIndependence: %s\n", slug, read.claims, read.n.Product, read.n.Tests,
		read.n.Docs, p.Target(), read.all, base, level)
	if oversize != "" {
		message += "Oversize: " + oversize + "\n"
	}
	if err := commitStatus(r, o, "merge", slug, "done", message, key, base, p.Files, c, oversize != ""); err != nil {
		return err
	}
	if err := dropBranch(r, o, slug, orig); err != nil {
		return err
	}
	fmt.Fprintln(o.Out, "merged. Push when ready: koryph push")
	return nil
}

// branchTip is the commit plan/<slug> points at. Without the branch a merged plan says so; any other plan, or none,
// has no branch.
func branchTip(r *git.Repo, slug string) (string, error) {
	if tip, err := tipNow(r, slug); err != nil || tip != "" {
		return tip, err
	}
	// A merge deletes the branch.
	text, planned, err := r.OnMain("plans/" + slug + ".md")
	if err != nil {
		return "", err
	}
	if planned {
		if p, err := plan.Parse(r, slug, text, false); err == nil && p.Status == "done" {
			if err := plan.RefuseMerged(r, slug); err != nil {
				return "", err
			}
		}
	}
	return "", report.Refuse("the merge", "there is no branch plan/"+slug, "name an existing plan branch", "owner")
}

// tipNow is the commit plan/<slug> points at now; empty without the branch.
func tipNow(r *git.Repo, slug string) (string, error) {
	out, _, err := r.Run("rev-parse", "--verify", "--quiet", "refs/heads/plan/"+slug+"^{commit}")
	return strings.TrimSpace(out), err
}

// forkOf is the commit plan/<slug>, at tip, forked from main at; what is refused when they share no history.
func forkOf(r *git.Repo, what, slug, tip string) (string, error) {
	out, code, err := r.Run("merge-base", r.MainID, tip)
	if err != nil {
		return "", err
	}
	if code != 0 {
		return "", report.Refuse(what, "plan/"+slug+" shares no history with "+r.Main, "branch it from "+r.Main, "owner")
	}
	return strings.TrimSpace(out), nil
}

// checkNote refuses a note the merge cannot record: empty, holding a scissors line, or missing a line the counts the
// card read call for.
func checkNote(c settings.Config, p plan.Plan, read reading, slug, note string) error {
	switch body := read.claims; {
	case strings.TrimSpace(body) == "":
		return report.Refuse("the note", "'"+note+"' is empty", "pass the reviewer's note as a Markdown file", "you")
	case git.Scissors.MatchString(body):
		return report.Refuse(
			"the note",
			"'"+note+"' holds a scissors line, which would hide the done commit's trailers",
			"remove that line from the note",
			"you",
		)
	case read.n.Product > p.Target() && !stated(body, "Over target:"):
		return report.Refuse("the merge", fmt.Sprintf("plan/%s adds %d lines of product code, over its size: %d, "+
			"and no line of the note starts 'Over target: ' with a reason", slug, read.n.Product, p.Target()),
			"have the reviewer add to the note a line 'Over target: ' and what the extra product lines are for", "you")
	case read.used < 0:
		return report.Refuse("the merge",
			"the note does not hold exactly one line 'Fix cycles: <n>' whose <n> koryph reads as a whole number",
			"have the reviewer write in the note one line 'Fix cycles: ' and the fix cycles the plan used", "you")
	case read.used > c.Refinement.FixCycles && !stated(body, "Past the cycles:"):
		return report.Refuse("the merge", fmt.Sprintf("the note states %d fix cycles, over refinement.fix_cycles: %d, "+
			"and no line of the note starts 'Past the cycles: ' with a reason", read.used, c.Refinement.FixCycles),
			"have the reviewer add to the note a line 'Past the cycles: ' and why the plan needed them", "you")
	}
	return nil
}

// dropBranch deletes plan/<slug>, which main now holds as rebased copies, so git calls it unmerged. A branch checked
// out, or moved from orig since it was read (commits nobody confirmed), stays.
func dropBranch(r *git.Repo, o report.IO, slug, orig string) error {
	ref := "refs/heads/plan/" + slug
	worktree, err := r.Must("for-each-ref", "--format=%(worktreepath)", ref)
	if err != nil {
		return err
	}
	code := 1
	if strings.TrimSpace(worktree) == "" {
		if _, code, err = r.Run("update-ref", "-d", ref, orig); err != nil {
			return err
		}
	}
	if code != 0 {
		fmt.Fprintf(o.Out, "plan/%s is checked out or has moved; remove it when done: git branch -D plan/%s\n", slug, slug)
	}
	return nil
}

// stated tells whether a line of note starts with key and a reason; the placeholder <reason>,
// pasted as it is, is not one.
func stated(note, key string) bool {
	reasons := regexp.MustCompile(`(?m)^`+key+`[ \t]*(.*\S)`).FindAllStringSubmatch(note, -1)
	return slices.ContainsFunc(reasons, func(m []string) bool { return m[1] != "<reason>" })
}

// checkCommits refuses commits of rng that main must not take: every commit lands on main, not only the net diff;
// git am runs no pre-commit, so authors too.
func checkCommits(r *git.Repo, o report.IO, slug string, p plan.Plan, rng string) error {
	names, err := r.Must("log", "--format=", "--name-only", "-z", "--no-renames", rng)
	if err != nil {
		return err
	}
	if err := plan.Check(r, o, slug, p, strings.FieldsFunc(names, func(r rune) bool { return r == 0 })); err != nil {
		return err
	}
	authors, err := r.Must("log", "--format=%ae", rng)
	if err != nil {
		return err
	}
	emails := strings.Split(authors, "\n")
	for _, email := range emails[:len(emails)-1] { // an empty address is a record too
		if err := plan.RequireAuthor(r, email); err != nil {
			return err
		}
	}
	if merges, err := r.Must("rev-list", "--merges", rng); err != nil {
		return err
	} else if merges != "" {
		return report.Refuse("the merge", "plan/"+slug+" contains merge commits", "rebase it onto "+r.Main, "owner")
	}
	subjects, err := r.Must("log", "--abbrev=12", "--format=%h %s", rng)
	if err != nil {
		return err
	}
	if m := plan.DoneRecord.FindStringSubmatch(subjects); m != nil {
		return report.Refuse(
			"the merge",
			"commit "+m[1]+" has the subject of a done record, which only koryph merge writes",
			"reword it on the branch",
			"you",
		)
	}
	ids, err := r.Must("rev-list", rng)
	if err != nil {
		return err
	}
	for _, id := range strings.Fields(ids) {
		if of, err := plan.Of(r, id); err != nil {
			return err
		} else if of != slug {
			return report.Refuse("the merge", fmt.Sprintf("commit %.12s does not carry the trailer Plan: plans/%s.md", id, slug),
				"amend it on plan/"+slug+" (git commit --amend), where the commit-msg hook adds the trailer", "you")
		}
	}
	return nil
}

// refuseRebasing refuses while a rebase of plan/<slug> is in progress, whose end would move the branch.
func refuseRebasing(r *git.Repo, c settings.Config, slug string) error {
	wt, rebasing, err := planWorktree(r, slug)
	if err != nil || !rebasing {
		return err
	}
	return report.Refuse("the merge", "plan/"+slug+" is being rebased in "+wt,
		"koryph rebase "+slug+" to finish it, or koryph rebase --abort "+slug, mergeWho(c))
}

// mergeWho is who merges, and so rebases: you where [autonomy] delegates the merge, else the owner.
func mergeWho(c settings.Config) string {
	if c.Autonomy["merge"] == "delegate" {
		return "you"
	}
	return "owner"
}

// rebaseAndVerify makes tip, forked from main at fork, rebased onto base in a temporary worktree, runs the plan's
// verify: commands there, and returns the rebased tip. The worktree is removed on every way out; a removal that
// fails joins the first failure.
func rebaseAndVerify(
	r *git.Repo,
	o report.IO,
	assets fs.FS,
	stamp, slug string,
	c settings.Config,
	p plan.Plan,
	fork, base, tip string,
) (rebased string, err error) {
	if !p.Listed() {
		return "", report.Refuse(
			"the merge",
			"verify: in plans/"+slug+".md on "+r.Main+" is not a list of commands",
			"list each command as one string",
			"owner",
		)
	}
	report.Progress(o.Err, o.Log, "merge", "rebasing plan/"+slug+" onto "+r.Main)
	wt, err := os.MkdirTemp("", "koryph-merge")
	if err != nil {
		return "", report.Fail("cannot make a temporary directory: %v", err)
	}
	defer os.RemoveAll(wt)
	if _, err := r.Must("worktree", "add", "--quiet", "--detach", wt, tip); err != nil {
		return "", err
	}
	defer func() {
		_, removal := r.Must("worktree", "remove", "--force", wt)
		err = report.Undone(err, removal, "the temporary worktree "+wt)
	}()
	head, err := replay(r, o, slug, mergeWho(c), wt, fork, base, tip)
	if err != nil {
		return "", err
	}
	if err := setup.Generate(r, assets, stamp, wt, "the merge", "plan/"+slug+" rebased onto "+r.Main+
		" tracks files under .koryph/, which the merge writes before verify: runs"); err != nil {
		return "", err
	}
	for i, command := range p.Verify.Commands {
		step := report.VerifyStep(wt, "plans/"+slug+".md", i+1)
		report.ProgressOf(o.Err, o.Log, "merge", "verify: "+command, step)
		cmd := exec.Command("sh", "-c", command)
		cmd.Dir, cmd.Stdout, cmd.Stderr, cmd.Env = wt, o.Out, o.Err, job.VerifyEnv()
		done := o.Child(step)
		err := cmd.Run()
		done(err)
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return "", report.Refusal{
				What: "the merge",
				Why: fmt.Sprintf("verify command '%s' failed with exit status %d (output above), so %s is unchanged",
					command, exit.ExitCode(), r.Main),
				Next:   "have plan/" + slug + " fixed, then koryph merge " + slug + " <NOTE> again",
				Who:    "owner",
				Quoted: &step,
			}
		} else if err != nil {
			return "", report.Fail("cannot run verify command '%s': %v", command, err)
		}
	}
	return head, nil
}

// replay makes in the temporary worktree wt, at tip, plan/<slug> rebased onto base commit by commit or, when a commit
// conflicts but the whole change from fork merges cleanly, as one commit the commit guards pass; it returns the
// commit made, read before any verify: command runs, since a commit one makes is not what was verified.
func replay(r *git.Repo, o report.IO, slug, who, wt, fork, base, tip string) (string, error) {
	// Author dates make the rebased ids reproducible.
	_, failed := r.Must("-C", wt, "rebase", "--quiet", "--committer-date-is-author-date",
		"--reapply-cherry-picks", base)
	if failed == nil {
		head, err := r.Must("-C", wt, "rev-parse", "HEAD")
		return strings.TrimSpace(head), err
	}
	stop, _, err := conflict(r, wt)
	if err != nil {
		return "", err
	}
	if stop == "" {
		return "", report.Refuse(
			"the merge",
			strings.TrimSuffix(report.Why(failed), "."),
			"fix what git reports, then koryph merge "+slug+
				" <NOTE> again",
			who,
		)
	}
	if _, err := r.Must("-C", wt, "rebase", "--abort"); err != nil {
		return "", report.Undone(failed, err, "the temporary worktree "+wt)
	}
	// Exit status 0 is a clean merge and 1 a conflict, the tree's id first and the conflicted files after it.
	out, code, err := r.Run("merge-tree", "--write-tree", "--name-only", "--no-messages", "--merge-base="+fork, base, tip)
	if err != nil {
		return "", err
	}
	lines := slices.DeleteFunc(strings.Split(out, "\n"), func(line string) bool { return line == "" })
	switch {
	case code == 1 && len(lines) > 1:
		return "", report.Refuse("the merge", "plan/"+slug+" conflicts with "+r.Main+" in "+
			strings.Join(
				lines[1:],
				", ",
			), "koryph rebase "+slug+", as .koryph/docs/rebase.md says, then koryph merge "+slug+" <NOTE> again", who)
	case code != 0 || len(lines) == 0:
		return "", report.Fail("git merge-tree failed with exit status %d", code)
	}
	report.Progress(o.Err, o.Log, "merge", fmt.Sprintf("commit %.12s of plan/%s conflicts with %s, but the whole "+
		"change merges cleanly: replaying it as one commit", stop, slug, r.Main))
	message, err := replayMessage(r, slug, stop, fork+".."+tip)
	if err != nil {
		return "", err
	}
	author, err := r.Must("log", "-1", "--date=raw", "--format=%an%x00%ae%x00%ad", tip)
	if err != nil {
		return "", err
	}
	ident := strings.Split(strings.TrimSuffix(author, "\n"), "\x00")
	if _, err := r.Must("-C", wt, "checkout", "--quiet", "--detach", base); err != nil {
		return "", err
	}
	if _, err := r.Must("-C", wt, "read-tree", "--reset", "-u", lines[0]); err != nil {
		return "", err
	}
	if message, err = hook.CheckCommit(git.Open(wt, "", r.Diagnostics), o, slug, ident[1], message); err != nil {
		return "", err
	}
	// The committer is the user, dated as the tip's author, so the same branch and main give the same id.
	id, err := r.RunEnv([]string{"GIT_AUTHOR_NAME=" + ident[0], "GIT_AUTHOR_EMAIL=" + ident[1],
		"GIT_AUTHOR_DATE=" + ident[2], "GIT_COMMITTER_DATE=" + ident[2]}, "commit-tree", lines[0], "-p", base, "-m", message)
	if err != nil {
		return "", err
	}
	id = strings.TrimSpace(id)
	_, err = r.Must("-C", wt, "checkout", "--quiet", "--detach", id)
	return id, err
}

// replayMessage is the message of the one commit replaying rng, plan/<slug>'s commits, whose commit stop conflicts:
// the first commit's subject, why, every subject, and each distinct trailer line once, in the order it first appears.
func replayMessage(r *git.Repo, slug, stop, rng string) (string, error) {
	subjects, err := r.Must("log", "--reverse", "--format=%s", rng)
	if err != nil {
		return "", err
	}
	stopped, err := r.Must("log", "-1", "--format=%s", stop)
	if err != nil {
		return "", err
	}
	trailers, err := r.Must("log", "--reverse", "--format=%(trailers:only,unfold)", rng)
	if err != nil {
		return "", err
	}
	list := strings.Split(strings.TrimSuffix(subjects, "\n"), "\n")
	var kept []string
	for _, line := range strings.Split(trailers, "\n") {
		if line != "" && !slices.Contains(kept, line) {
			kept = append(kept, line)
		}
	}
	return fmt.Sprintf("%s\n\nkoryph merge replayed plan/%s onto %s as one commit: its commit \"%s\" conflicts with %s, "+
		"and the whole change does not.\n\nThe branch's commits, oldest first:\n- %s\n\n%s\n", list[0], slug, r.Main,
		strings.TrimSpace(stopped), r.Main, strings.Join(list, "\n- "), strings.Join(kept, "\n")), nil
}
