// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package workflow holds the steps of a plan's workflow: approve, the review card and diff, merge, push and
// status.
package workflow

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
)

// Approve sets plans/<slug>.md on main to status: approved in a commit signed with the signing key, refusing a plan
// that is not ready or a signature that does not count.
func Approve(r *git.Repo, o report.IO, slug string) error {
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	if err := plan.RequireSlug("the approval", slug); err != nil {
		return err
	}
	file := "plans/" + slug + ".md"
	if err := r.RequireCleanMain("the approval"); err != nil {
		return err
	}
	// On main, not only on disk: the reset below would delete an untracked draft.
	text, ok, err := r.OnMain(file)
	if err != nil {
		return err
	}
	if !ok {
		return report.Refuse("the approval", "there is no "+file+" on "+r.Main, "commit the plan on "+r.Main+" first",
			"owner")
	}
	p, err := plan.Read(r, slug)
	if err != nil {
		return err
	}
	if p.Status == "done" {
		return plan.RefuseMerged(r, slug)
	}
	if p.Status != "draft" {
		return report.Refuse("the approval", file+" on "+r.Main+" has status: "+p.Status+", not draft",
			"to change the plan, edit it with status: draft, commit it, then koryph approve "+slug, "owner")
	}
	if p.Target() == 0 {
		return report.Refuse("the approval", file+" states no size: a positive number of added lines",
			"add size: to its front matter", "owner")
	}
	// merge runs verify: only as such a list, so a plan approved with another shape is refused after the work.
	if !p.Listed() {
		return report.Refuse(
			"the approval",
			file+"'s verify: is not a list of commands, each one string",
			"write it as a list of strings (verify: [] for none), quoting an entry that holds ': ', "+
				"and commit it on "+r.Main,
			"owner",
		)
	}
	if err := plan.CheckPins(r, "the approval", file, p); err != nil {
		return err
	}
	key, err := r.SigningKey("the approval")
	if err != nil {
		return err
	}
	front, _, _ := strings.Cut(text, "\n---\n")
	if len(statusLine.FindAllString(front, -1)) != 1 {
		return report.Refuse("the approval", file+" has no single status: line in its front matter",
			"correct the plan on "+r.Main, "owner")
	}
	err = commitStatus(r, o, "approve", slug, "approved", "docs(plans): approve "+slug, key, r.MainID, p.Files, c, false)
	if err != nil {
		return err
	}
	fmt.Fprintln(o.Out, "approved: "+file+" (signed)")
	return nil
}

var statusLine = regexp.MustCompile(`(?m)^status:.*$`)

// commitStatus sets the status: line of plans/<slug>.md to status in a commit on main signed with key, and refuses
// unless the signature counts for step. Whatever stops it resets main to reset; a refusal is printed, then
// refused as the signature's.
func commitStatus(
	r *git.Repo,
	o report.IO,
	step, slug, status, message, key, reset string,
	files []string,
	c settings.Config,
	oversize bool,
) error {
	err := signStatus(r, o, step, slug, status, message, key, files, c, oversize)
	if err == nil {
		return nil
	}
	_, undo := r.Must("reset", "-q", "--hard", reset)
	// The line says main is unchanged only once the reset has put it back.
	unchanged := ""
	if undo == nil {
		unchanged = ", so " + r.Main + " is unchanged"
	}
	file := "plans/" + slug + ".md"
	var refusal report.Refusal
	var unsigned unsignedCommit
	switch {
	case errors.As(err, &refusal):
		fmt.Fprintln(o.Err, "koryph "+step+": "+refusal.Error())
		err = report.Refuse(file, "the signature does not verify against trust/approvers on "+r.Main+unchanged,
			"sign with a key listed there", "owner")
	case errors.As(err, &unsigned):
		err = report.Fail("the signed commit setting %s to %s failed (%v)%s", file, status, unsigned.err, unchanged)
	}
	return report.Undone(err, undo, r.Main)
}

// unsignedCommit is git's failure to make the signed status commit.
type unsignedCommit struct{ err error }

func (u unsignedCommit) Error() string { return u.err.Error() }

// signStatus is commitStatus without the reset: the status commit and the check of its signature.
func signStatus(
	r *git.Repo,
	o report.IO,
	step, slug, status, message, key string,
	files []string,
	c settings.Config,
	oversize bool,
) error {
	file := "plans/" + slug + ".md"
	text, err := r.Must("show", "HEAD:"+file)
	if err != nil {
		return err
	}
	front, _, _ := strings.Cut(text, "\n---\n")
	if err := os.WriteFile(
		filepath.Join(r.Top, file),
		[]byte(statusLine.ReplaceAllString(front, "status: "+status)+text[len(front):]),
		0o644,
	); err != nil {
		return report.Fail("cannot write %s: %v", file, err)
	}
	signed := func(args ...string) error {
		cmd := exec.Command(
			"git",
			append([]string{"-c", "gpg.format=ssh", "-c", "user.signingkey=" + key, "commit", "-S", "-q"}, args...)...)
		cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = r.Top, os.Stdin, o.Out, o.Err
		if err := o.Run(cmd); err != nil {
			return unsignedCommit{err}
		}
		return nil
	}
	if err := signed("-m", message, "--", file); err != nil {
		return err
	}
	// A signature git does not verify against the approvers alone is a delegate's; requireSigned
	// decides whether it counts.
	approvers, _, err := r.OnMain("trust/approvers")
	if err != nil {
		return err
	}
	if approved, err := r.SignedBy("HEAD", approvers); err != nil {
		return err
	} else if !approved {
		if err := signed("--amend", "--no-edit", "--trailer", "Delegated: "+step); err != nil {
			return err
		}
	}
	head, err := r.Must("rev-parse", "HEAD")
	if err != nil {
		return err
	}
	// Against the trust lists main had before: a merged plan must not vouch for its own done commit.
	return plan.RequireSigned(r, step, slug, strings.TrimSpace(head), files, c, oversize)
}

// Status prints each plan's status and file, and after an approved plan whose approval does not count, why.
func Status(r *git.Repo, o report.IO) error {
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	slugs, err := plan.Slugs(r)
	if err != nil {
		return err
	}
	for _, slug := range slugs {
		p, err := plan.Read(r, slug)
		if err != nil {
			return err
		}
		note := ""
		if p.Status == "approved" {
			if _, err := plan.Approved(r, slug, c); err != nil {
				note = "  its approval does not count: " + strings.Join(strings.Fields(err.Error()), " ")
			}
		}
		fmt.Fprintf(o.Out, "%-10s plans/%s.md%s\n", p.Status, slug, note)
	}
	return nil
}
