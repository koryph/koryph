// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package workflow

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
	"github.com/koryph/koryph/internal/setup"
)

// rebase is one run of koryph rebase on plan/<slug> in the worktree wt: who resolves a conflict, and old, the
// branch's tip before the rebase.
type rebase struct {
	r                  *git.Repo
	o                  report.IO
	slug, who, wt, old string
}

// Rebase rebases plan/<slug> onto main in the worktree that has it, keeping each commit, and stops at each conflict
// for its files to be resolved and staged; run again, it commits the resolution through the commit hooks and goes
// on. With abort it puts the branch back as it was.
func Rebase(r *git.Repo, o report.IO, slug string, abort bool) error {
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	if err := plan.RequireSlug("the rebase", slug); err != nil {
		return err
	}
	wt, rebasing, err := planWorktree(r, slug)
	if err != nil {
		return err
	}
	if abort {
		return abortRebase(r, o, slug, wt, rebasing)
	}
	hooks, err := r.CommonDir("hooks")
	if err != nil {
		return err
	}
	if installed, err := setup.HooksInstalled(r, hooks); err != nil {
		return err
	} else if !installed {
		return report.Refuse("the rebase", "the hooks are not enabled in this clone, so a resolution would not be checked",
			"koryph setup", "owner")
	}
	b := rebase{r: r, o: o, slug: slug, who: mergeWho(c), wt: wt}
	if rebasing {
		return b.carryOn()
	}
	return b.start(c)
}

// abortRebase puts plan/<slug> back at its tip, when a rebase of it is in progress in wt.
func abortRebase(r *git.Repo, o report.IO, slug, wt string, rebasing bool) error {
	if !rebasing {
		return report.Refuse("the rebase", "no rebase of plan/"+slug+" is in progress", "koryph rebase "+slug+
			" to start one", "you")
	}
	if _, err := r.Must("-C", wt, "rebase", "--abort"); err != nil {
		return err
	}
	tip, err := tipNow(r, slug)
	if err == nil {
		fmt.Fprintf(o.Out, "plan/%s is back at %.12s\n", slug, tip)
	}
	return err
}

// start checks the branch as the merge does, asks the owner in owner mode, adds a worktree when none has the
// branch, and starts the rebase.
func (b rebase) start(c settings.Config) error {
	r, slug := b.r, b.slug
	orig, err := branchTip(r, slug)
	if err != nil {
		return err
	}
	p, err := plan.Approved(r, slug, c)
	if err != nil {
		return err
	}
	fork, err := forkOf(r, "the rebase", slug, orig)
	if err != nil {
		return err
	}
	// A range the merge would refuse is never rewritten into one it would take.
	if err := checkCommits(r, b.o, slug, p, fork+".."+orig); err != nil {
		return err
	}
	if fork == r.MainID {
		fmt.Fprintf(b.o.Out, "plan/%s is on top of %s already\n", slug, r.Main)
		return nil
	}
	if b.wt != "" {
		if err := refuseChanged(r, slug, b.wt); err != nil {
			return err
		}
	}
	if c.Autonomy["merge"] == "owner" {
		if err := report.Confirm(b.o, "the rebase", orig, "Rebase plan/"+slug+" onto "+r.Main+"?"); err != nil {
			return err
		}
	}
	if b.wt == "" {
		if b.wt, err = addWorktree(r, b.o, slug); err != nil {
			return err
		}
	}
	if now, err := tipNow(r, slug); err != nil {
		return err
	} else if now != orig {
		return report.Refuse("the rebase", "plan/"+slug+" moved after it was confirmed, so nothing was rebased",
			"koryph rebase "+slug+" again", "you")
	}
	// The worktree may have switched branch while the owner was asked.
	if checked, err := r.Must("-C", b.wt, "symbolic-ref", "--quiet", "HEAD"); err != nil ||
		strings.TrimSpace(checked) != "refs/heads/plan/"+slug {
		return report.Refuse("the rebase", b.wt+" no longer has plan/"+slug+" checked out, so nothing was rebased",
			"koryph rebase "+slug+" again", "you")
	}
	b.old = orig
	return b.advance("rebase", "--quiet", "--no-update-refs", "--reapply-cherry-picks", r.MainID)
}

// refuseChanged refuses the worktree wt, which has plan/<slug>, while it has changes a rebase would carry.
func refuseChanged(r *git.Repo, slug, wt string) error {
	status, err := r.Must("-C", wt, "status", "--porcelain=v1", "-z", "--untracked-files=no", "--no-renames")
	if err != nil || status == "" {
		return err
	}
	var files []string
	for _, entry := range strings.Split(strings.TrimSuffix(status, "\x00"), "\x00") {
		files = append(files, entry[3:])
	}
	return report.Refuse("the rebase", wt+" has changes in "+strings.Join(files, ", "),
		"commit them on plan/"+slug+" or restore them", "you")
}

// addWorktree checks plan/<slug> out in a worktree beside the clone, <parent of the clone>/worktrees/<slug>, and says
// where; a path already there is refused.
func addWorktree(r *git.Repo, o report.IO, slug string) (string, error) {
	common, err := r.CommonDir("")
	if err != nil {
		return "", err
	}
	place := filepath.Join(filepath.Dir(filepath.Dir(common)), "worktrees", slug)
	if _, err := os.Lstat(place); err == nil {
		return "", report.Refuse("the rebase", place+" exists, where koryph would check plan/"+slug+" out",
			"remove it, or check plan/"+slug+" out in a worktree of your own", "you")
	}
	if _, err := r.Must("worktree", "add", "--quiet", place, "plan/"+slug); err != nil {
		return "", err
	}
	report.Progress(o.Err, o.Log, "rebase", "plan/"+slug+" is checked out in no worktree: added one at "+place)
	return place, nil
}

// carryOn goes on with the rebase in progress from the stop koryph recorded: it commits a staged resolution with the
// stopped commit's message and author, or drops a commit the resolution emptied.
func (b rebase) carryOn() error {
	r, wt := b.r, b.wt
	record, err := b.path("rebase-merge/koryph-stop")
	if err != nil {
		return err
	}
	stopped := map[string]string{}
	if text, err := os.ReadFile(record); err == nil {
		for _, line := range strings.Split(string(text), "\n") {
			if key, id, ok := strings.Cut(line, " "); ok {
				stopped[key] = id
			}
		}
	}
	pick, _, err := r.Run("-C", wt, "rev-parse", "--verify", "--quiet", "REBASE_HEAD")
	if err != nil {
		return err
	}
	if stopped["pick"] == "" || strings.TrimSpace(pick) != stopped["pick"] {
		return report.Refuse("the rebase", "plan/"+b.slug+"'s rebase is in a state koryph did not record",
			"koryph rebase --abort "+b.slug, "you")
	}
	orig, err := b.path("rebase-merge/orig-head")
	if err != nil {
		return err
	}
	old, err := os.ReadFile(orig)
	if err != nil {
		return report.Fail("cannot read the rebase's original tip: %v", err)
	}
	b.old = strings.TrimSpace(string(old))
	head, err := r.Must("-C", wt, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	// Once a resolution is recorded, HEAD must be it: a reset back to the stop would drop or redo it.
	at := stopped["stop"]
	if stopped["resolved"] != "" {
		at = stopped["resolved"]
	}
	if head = strings.TrimSpace(head); head != at {
		if mine, err := b.committed(head, stopped); err != nil {
			return err
		} else if !mine {
			return report.Refuse("the rebase", fmt.Sprintf("HEAD is at %.12s, a commit made during the rebase outside "+
				"koryph", head), "koryph rebase --abort "+b.slug, "you")
		}
		// A run ended between koryph's commit of the resolution and its record of it.
		if err := appendRecord(record, "resolved "+head); err != nil {
			return err
		}
		stopped["resolved"] = head
	}
	unmerged, err := b.files("diff", "--name-only", "--diff-filter=U", "-z")
	if err != nil {
		return err
	} else if unmerged != "" {
		return report.Refuse("the rebase", "still conflicted: "+unmerged, "resolve each file, git add it, then "+
			"koryph rebase "+b.slug+" again", "you")
	}
	unstaged, err := b.files("diff", "--name-only", "-z")
	if err != nil {
		return err
	} else if unstaged != "" {
		return report.Refuse("the rebase", "changed but not staged, so a commit would leave the change out: "+unstaged,
			"git add each file, then koryph rebase "+b.slug+" again", "you")
	}
	// git rebase --continue commits what is staged without the hooks, so after a committed resolution the index, as
	// the tree it would commit, must be HEAD's. A tree id also covers a staged gitlink and both paths of a rename.
	tree, err := r.Must("-C", wt, "write-tree")
	if err != nil {
		return err
	}
	committed, err := r.Must("-C", wt, "rev-parse", "HEAD^{tree}")
	if err != nil {
		return err
	}
	same := tree == committed
	if head == stopped["resolved"] {
		if !same {
			staged, err := b.files("diff", "--cached", "--name-only", "-z", "--no-renames", "--ignore-submodules=none",
				"HEAD")
			if err != nil {
				return err
			}
			return report.Refuse("the rebase", "staged after the resolution was committed, so git would commit it "+
				"without the hooks: "+staged, "move the change out of the worktree, git restore --staged --worktree "+
				"each file, then koryph rebase "+b.slug+" again", "you")
		}
		return b.advance("-c", "core.editor=true", "rebase", "--continue")
	}
	if same {
		report.Progress(b.o.Err, b.o.Log, "rebase", fmt.Sprintf("commit %.12s is empty once resolved: dropped",
			stopped["pick"]))
		return b.advance("rebase", "--skip")
	}
	// The attempt's id, in HEAD's reflog entry, lets a later run know the commit as koryph's.
	attempt := rand.Text()
	if err := appendRecord(record, "committing "+attempt+" "+strings.TrimSpace(tree)); err != nil {
		return err
	}
	// The hooks run: the commit is checked as on plan/<slug>, and keeps the message, trailers, author and date.
	commit := exec.Command("git", "-C", wt, "commit", "--quiet", "-C", "REBASE_HEAD")
	commit.Dir, commit.Stdout, commit.Stderr = r.Top, b.o.Out, b.o.Err
	commit.Env = append(os.Environ(), "GIT_REFLOG_ACTION=koryph rebase "+attempt)
	if err := b.o.Run(commit); err != nil {
		if now, err := r.Must("-C", wt, "rev-parse", "HEAD"); err != nil {
			return err
		} else if strings.TrimSpace(now) == head {
			if err := appendRecord(record, "committing none"); err != nil {
				return err
			}
		}
		return report.Refuse("the rebase", "the commit of the resolution did not succeed (output above)",
			"fix what it reports, git add it, then koryph rebase "+b.slug+" again", "you")
	}
	resolved, err := r.Must("-C", wt, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if err := appendRecord(record, "resolved "+strings.TrimSpace(resolved)); err != nil {
		return err
	}
	return b.advance("-c", "core.editor=true", "rebase", "--continue")
}

// committed reports whether head is the commit of the attempt koryph recorded at its stop and did not record as
// resolved: the worktree's last HEAD reflog entry moves HEAD from the stop to head under the attempt's id, head's one
// parent is the stop and its tree the recorded one. Without that reflog nothing is.
func (b rebase) committed(head string, stopped map[string]string) (bool, error) {
	id, tree, ok := strings.Cut(stopped["committing"], " ")
	if !ok || stopped["resolved"] != "" {
		return false, nil
	}
	logs, err := b.path("logs/HEAD")
	if err != nil {
		return false, err
	}
	text, err := os.ReadFile(logs)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, report.Fail("cannot read the worktree's HEAD reflog: %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
	entry, action, _ := strings.Cut(lines[len(lines)-1], "\t")
	if moved := strings.Fields(entry); len(moved) < 2 || moved[0] != stopped["stop"] || moved[1] != head ||
		!strings.HasPrefix(action, "koryph rebase "+id+": ") {
		return false, nil
	}
	shown, err := b.r.Must("-C", b.wt, "show", "--no-patch", "--format=%P %T", head)
	return strings.TrimSpace(shown) == stopped["stop"]+" "+tree, err
}

// advance runs git with args in the worktree, a step that moves the rebase, and says where it ended: at a conflict,
// which it records and refuses, naming the commit and the files; at another failure, in git's words; or at the end.
func (b rebase) advance(args ...string) error {
	r, slug := b.r, b.slug
	record, err := b.path("rebase-merge/koryph-stop")
	if err != nil {
		return err
	}
	_, failed := r.Must(append([]string{"-C", b.wt}, args...)...)
	if err := os.Remove(record); err != nil && !errors.Is(err, os.ErrNotExist) {
		return report.Fail("cannot remove koryph's record of the rebase: %v", err)
	}
	if failed == nil {
		tip, err := tipNow(r, slug)
		if err != nil {
			return err
		}
		fmt.Fprintf(b.o.Out, "rebased plan/%s onto %s at %.12s. Before the merge, run verify: again and have the "+
			"reviewer read: git range-diff %s %.12s plan/%s\n", slug, r.Main, tip, r.Main, b.old, slug)
		return nil
	}
	pick, files, err := conflict(r, b.wt)
	if err != nil {
		return err
	}
	if pick == "" {
		return report.Refuse("the rebase", strings.TrimSuffix(report.Why(failed), "."), "koryph rebase --abort "+slug, "you")
	}
	head, err := r.Must("-C", b.wt, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if err := appendRecord(record, "pick "+pick, "stop "+strings.TrimSpace(head)); err != nil {
		return err
	}
	subject, err := r.Must("log", "-1", "--format=%s", pick)
	if err != nil {
		return err
	}
	return report.Refuse(
		"the rebase",
		fmt.Sprintf("commit %.12s %s of plan/%s conflicts with %s in %s", pick,
			strings.TrimSpace(subject), slug, r.Main, strings.Join(files, ", ")),
		"resolve each file in "+b.wt+" as .koryph/docs/rebase.md says, keeping both sides' intent, git add it, "+
			"then koryph rebase "+slug+" again; or koryph rebase --abort "+slug,
		b.who,
	)
}

// path is the absolute path of name in the worktree's git directory.
func (b rebase) path(name string) (string, error) {
	out, err := b.r.Must("-C", b.wt, "rev-parse", "--path-format=absolute", "--git-path", name)
	return strings.TrimSpace(out), err
}

// files is the paths git with args names in the worktree, NUL-separated, joined with commas; empty for none.
func (b rebase) files(args ...string) (string, error) {
	out, err := b.r.Must(append([]string{"-C", b.wt}, args...)...)
	return strings.Join(strings.FieldsFunc(out, func(r rune) bool { return r == 0 }), ", "), err
}

// appendRecord adds lines to koryph's record of the rebase.
func appendRecord(record string, lines ...string) error {
	f, err := os.OpenFile(record, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		_, err = f.WriteString(strings.Join(lines, "\n") + "\n")
		err = errors.Join(err, f.Close())
	}
	if err != nil {
		return report.Fail("cannot write koryph's record of the rebase: %v", err)
	}
	return nil
}

// conflict is the commit a rebase stopped at in the worktree wt, REBASE_HEAD, and the paths left unmerged, when it
// stopped at a conflict; empty otherwise.
func conflict(r *git.Repo, wt string) (string, []string, error) {
	pick, code, err := r.Run("-C", wt, "rev-parse", "--verify", "--quiet", "REBASE_HEAD")
	if err != nil || code != 0 {
		return "", nil, err
	}
	unmerged, err := r.Must("-C", wt, "diff", "--name-only", "--diff-filter=U", "-z")
	files := strings.FieldsFunc(unmerged, func(r rune) bool { return r == 0 })
	if err != nil || len(files) == 0 {
		return "", nil, err
	}
	return strings.TrimSpace(pick), files, nil
}

// planWorktree is the worktree that has plan/<slug>: checked out, or being rebased, which rebasing tells; empty
// when none has it. A worktree whose directory is gone is passed over.
func planWorktree(r *git.Repo, slug string) (wt string, rebasing bool, err error) {
	branch := "plan/" + slug
	out, err := r.Must("for-each-ref", "--format=%(worktreepath)", "refs/heads/"+branch)
	if err != nil {
		return "", false, err
	}
	if wt = strings.TrimSpace(out); wt != "" {
		rebased, err := r.Rebasing(wt)
		return wt, rebased == branch, err
	}
	list, err := r.Must("worktree", "list", "--porcelain", "-z")
	if err != nil {
		return "", false, err
	}
	for _, field := range strings.Split(list, "\x00") {
		dir, ok := strings.CutPrefix(field, "worktree ")
		if _, missing := os.Stat(dir); !ok || missing != nil {
			continue
		}
		if rebased, err := r.Rebasing(dir); err != nil || rebased == branch {
			return dir, err == nil, err
		}
	}
	return "", false, nil
}
