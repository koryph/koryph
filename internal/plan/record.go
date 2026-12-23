// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
)

// Of is the plan every Plan trailer of commit names, or empty when they name none or several.
func Of(r *git.Repo, commit string) (string, error) {
	values, err := r.Must("log", "-1", "--format=%(trailers:key=Plan,valueonly,separator=%x20)", commit)
	values = strings.TrimSpace(values)
	slug, _ := strings.CutSuffix(strings.TrimPrefix(strings.SplitN(values, " ", 2)[0], "plans/"), ".md")
	if err != nil || !slugPattern.MatchString(slug) ||
		slices.ContainsFunc(strings.Fields(values), func(v string) bool { return v != "plans/"+slug+".md" }) {
		return "", err
	}
	return slug, nil
}

// RequireRecord refuses a commit of from..to that reached main without the record a merge
// leaves: outside direct_on_main, a plan's commits carry its Plan trailer and are followed
// directly by its done commit, signed by a key that counts for the merge step.
func RequireRecord(r *git.Repo, from, to string) error {
	if _, err := settings.Load(r); err != nil {
		return err
	}
	commits, err := r.Must("rev-list", "--reverse", from+".."+to)
	if err != nil {
		return err
	}
	open, first, id := "", "", ""
walk:
	for _, id = range strings.Fields(commits) {
		changed, err := r.Must("diff-tree", "--no-commit-id", "--name-only", "-r", "-z", "--no-renames", id)
		if err != nil {
			return err
		}
		paths := strings.FieldsFunc(changed, func(r rune) bool { return r == 0 })
		trailer := func(key string) (string, error) {
			value, err := r.Must("log", "-1", "--format=%(trailers:key="+key+",valueonly)", id)
			return strings.TrimSpace(value), err
		}
		slug, err := Of(r, id)
		if err != nil {
			return err
		}
		line, err := r.Must("log", "-1", "--format=%H %s", id)
		if err != nil {
			return err
		}
		done := append(DoneRecord.FindStringSubmatch(line), "", "", "")[2]
		switch {
		case done != "" && (open == "" || done == open) && slices.Equal(paths, []string{"plans/" + done + ".md"}):
			if err := requireDone(r, id, cmp.Or(first, id), done, trailer); err != nil {
				return err
			}
			open, first = "", ""
		case done != "":
			return report.Refuse("the push", fmt.Sprintf("commit %.12s has the subject of a done record "+
				"but is not the done commit of plans/%s.md here", id, done), "drop it from "+r.Main, "owner")
		case slug != "" && (open == "" || slug == open):
			open, first = slug, cmp.Or(first, id)
		case open != "":
			break walk
		default:
			// By the policy the commit was made under, so a later plan neither lifts nor adds protection for it. A
			// commit without a parent has none, and fails here.
			parent, err := r.Must("rev-parse", id+"^")
			if err != nil {
				return err
			}
			atParent := *r
			atParent.MainID = strings.TrimSpace(parent)
			c, _, err := settings.Policy(&atParent)
			if err != nil {
				return err
			}
			if slices.ContainsFunc(paths, func(p string) bool { return !c.DirectOnMain(p) }) {
				return report.Refuse("the push", fmt.Sprintf("commit %.12s changes files outside workflow.direct_on_main "+
					"without a Plan trailer, and a change to those files reaches %s only through a merged plan", id, r.Main),
					"drop it from "+r.Main+" and bring the change through a plan", "owner")
			}
		}
	}
	if open != "" {
		return report.Refuse(
			"the push",
			fmt.Sprintf("the commits of plans/%s.md are not followed by its signed done commit (at %.12s)", open, id),
			"drop them from "+r.Main+" and merge the plan with koryph merge",
			"owner",
		)
	}
	return nil
}

// requireDone refuses done commit id of plan slug, whose commits begin at first, unless its trailers record where
// they begin and it is signed by a key that counted for the merge step.
func requireDone(r *git.Repo, id, first, slug string, trailer func(key string) (string, error)) error {
	// Base: is where the plan's commits begin; with none, where the done commit does.
	base, err := r.Must("rev-parse", first+"^")
	if err != nil {
		return err
	}
	base = strings.TrimSpace(base)
	if recorded, err := trailer("Base"); err != nil {
		return err
	} else if recorded != base {
		return report.Refuse("the push", fmt.Sprintf("done commit %.12s of plans/%s.md does not record Base: %s, "+
			"where its commits begin", id, slug, base),
			"drop the plan's commits from "+r.Main+" and merge the plan with koryph merge", "owner")
	}
	// As merge did, against the policy, trust lists and plan main had at Base:, so a plan that
	// changes them neither strands its own record nor vouches for it.
	atBase := *r
	atBase.MainID = base
	at, _, err := settings.Policy(&atBase)
	if err != nil {
		return err
	}
	p, err := Read(&atBase, slug)
	if err != nil {
		return err
	}
	oversize, err := trailer("Oversize")
	if err != nil {
		return err
	}
	return RequireSigned(&atBase, "merge", slug, id, p.Files, at, oversize != "")
}

// MergedTip is the Branch: of the newest commit on main's first-parent history that marked plans/<slug>.md done, when
// it counts: it changes the status line alone, the merge's rules at its Base: accept its signature, as koryph push
// checks it, a key in main's trust/approvers or trust/delegates signed it, and it records one full object id. Empty
// when it does not count.
func MergedTip(r *git.Repo, slug string) (string, error) {
	file := "plans/" + slug + ".md"
	log, err := r.Must("log", "--first-parent", "--format=%H %s", r.MainID, "--", file)
	if err != nil {
		return "", err
	}
	id := ""
	for _, m := range DoneRecord.FindAllStringSubmatch(log, -1) {
		if m[2] == slug {
			id = m[1]
			break
		}
	}
	if id == "" {
		return "", nil
	}
	if done, err := setsStatus(r, id, slug, "approved", "done"); err != nil || !done {
		return "", err
	}
	// The plan's commits run back from the done commit along main, as RequireRecord walks them.
	first := id
	before, err := r.Must("rev-list", "--first-parent", id+"^")
	if err != nil {
		return "", err
	}
	for _, commit := range strings.Fields(before) {
		if of, err := Of(r, commit); err != nil {
			return "", err
		} else if of != slug {
			break
		}
		first = commit
	}
	trailer := func(key string) (string, error) {
		value, err := r.Must("log", "-1", "--format=%(trailers:key="+key+",valueonly)", id)
		return strings.TrimSpace(value), err
	}
	var refusal report.Refusal
	if err := requireDone(r, id, first, slug, trailer); errors.As(err, &refusal) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	var trusted string
	for _, list := range []string{"trust/approvers", "trust/delegates"} {
		text, _, err := r.OnMain(list)
		if err != nil {
			return "", err
		}
		trusted += text + "\n"
	}
	if signed, err := r.SignedBy(id, trusted); err != nil || !signed {
		return "", err
	}
	// Each value apart, an empty one too.
	out, err := r.Must("log", "-1", "--format=%(trailers:key=Branch,valueonly,separator=%x00)", id)
	values := strings.Split(strings.TrimSuffix(out, "\n"), "\x00")
	if err != nil || len(values) != 1 || !regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`).MatchString(values[0]) {
		return "", err
	}
	return values[0], nil
}

var DoneRecord = regexp.MustCompile(`(?m)^(\S+) docs\(plans\): mark (.+) done$`)
