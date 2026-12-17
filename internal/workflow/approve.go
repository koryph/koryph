// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package workflow holds the steps of a plan's workflow: approve, the review card and diff, merge, push and
// status.
package workflow

import (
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

func Approve(r *git.Repo, o report.IO, slug string) {
	c := settings.Load(r)
	plan.RequireSlug("the approval", slug)
	file := "plans/" + slug + ".md"
	r.RequireCleanMain("the approval")
	// On main, not only on disk: the reset below would delete an untracked draft.
	text, ok := r.OnMain(file)
	if !ok {
		report.Refuse(
			"the approval",
			"there is no "+file+" on "+r.Main,
			"commit the plan on "+r.Main+" first",
			"owner",
		)
	}
	p := plan.Read(r, slug)
	if p.Status == "approved" {
		report.Refuse("the approval", file+" on "+r.Main+" already has status: approved",
			"to change the plan, edit it with status: draft, commit it, then koryph approve "+slug, "owner")
	}
	if p.Target() == 0 {
		report.Refuse(
			"the approval",
			file+" states no size: a positive number of added lines",
			"add size: to its front matter",
			"owner",
		)
	}
	// merge runs verify: only as such a list, so a plan approved with another shape is refused after the work.
	if !p.Listed() {
		report.Refuse(
			"the approval",
			file+"'s verify: is not a list of commands, each one string",
			"write it as a list of strings (verify: [] for none), quoting an entry that holds ': ', "+
				"and commit it on "+r.Main,
			"owner",
		)
	}
	plan.CheckPins(r, "the approval", file, p)
	key := r.SigningKey("the approval")
	front, _, _ := strings.Cut(text, "\n---\n")
	if len(statusLine.FindAllString(front, -1)) != 1 {
		report.Refuse(
			"the approval",
			file+" has no single status: line in its front matter",
			"correct the plan on "+r.Main,
			"owner",
		)
	}
	commitStatus(r, o, "approve", slug, "approved", "docs(plans): approve "+slug, key, r.MainID, p.Files, c, false)
	fmt.Fprintln(o.Out, "approved: "+file+" (signed)")
}

var statusLine = regexp.MustCompile(`(?m)^status:.*$`)

// commitStatus sets the status: line of plans/<slug>.md to status in a commit on main signed with
// key, and refuses unless the signature counts for step. Whatever stops it resets main to reset.
func commitStatus(
	r *git.Repo,
	o report.IO,
	step, slug, status, message, key, reset string,
	files []string,
	c settings.Config,
	oversize bool,
) {
	file := "plans/" + slug + ".md"
	defer func() {
		if stopped := recover(); stopped != nil {
			r.Must("reset", "-q", "--hard", reset)
			if s, isStop := stopped.(report.Stop); isStop && s.Status == report.Refused {
				fmt.Fprintln(o.Err, "koryph "+step+": "+s.Msg)
				report.Refuse(
					file,
					"the signature does not verify against trust/approvers on "+r.Main+", so "+
						r.Main+" is unchanged",
					"sign with a key listed there",
					"owner",
				)
			}
			panic(stopped)
		}
	}()
	text := r.Must("show", "HEAD:"+file)
	front, _, _ := strings.Cut(text, "\n---\n")
	if err := os.WriteFile(
		filepath.Join(r.Top, file),
		[]byte(statusLine.ReplaceAllString(front, "status: "+status)+text[len(front):]),
		0o644,
	); err != nil {
		report.Fail("cannot write %s: %v", file, err)
	}
	signed := func(args ...string) {
		cmd := exec.Command(
			"git",
			append([]string{"-c", "gpg.format=ssh", "-c", "user.signingkey=" + key, "commit", "-S", "-q"}, args...)...)
		cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = r.Top, os.Stdin, o.Out, o.Err
		if err := cmd.Run(); err != nil {
			report.Fail(
				"the signed commit setting %s to %s failed (%v), so %s is unchanged",
				file,
				status,
				err,
				r.Main,
			)
		}
	}
	signed("-m", message, "--", file)
	// A signature git does not verify against the approvers alone is a delegate's; requireSigned
	// decides whether it counts.
	if approvers, _ := r.OnMain("trust/approvers"); !r.SignedBy("HEAD", approvers) {
		signed("--amend", "--no-edit", "--trailer", "Delegated: "+step)
	}
	// Against the trust lists main had before: a merged plan must not vouch for its own done commit.
	plan.RequireSigned(r, step, slug, strings.TrimSpace(r.Must("rev-parse", "HEAD")), files, c, oversize)
}

func Status(r *git.Repo, o report.IO) {
	settings.Load(r)
	for _, slug := range plan.Slugs(r) {
		fmt.Fprintf(o.Out, "%-10s plans/%s.md\n", plan.Read(r, slug).Status, slug)
	}
}
