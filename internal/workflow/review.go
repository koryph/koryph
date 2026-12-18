// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package workflow

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/roles"
	"github.com/koryph/koryph/internal/settings"
)

// Review prints the card of what merging plan/<slug> brings, with the reviewer's note when one is given.
func Review(r *git.Repo, o report.IO, assets fs.FS, user, slug, note string) error {
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	u, err := roles.UserSettings(user, assets)
	if err != nil {
		return err
	}
	_, level, _ := u.Independence()
	tip, err := planTip(r, "the review", slug)
	if err != nil {
		return err
	}
	_, err = card(r, o, c, slug, tip, r.MainID, note, level)
	return err
}

// planTip is the commit plan/<slug> points at, refusing what without that branch.
func planTip(r *git.Repo, what, slug string) (string, error) {
	if err := plan.RequireSlug(what, slug); err != nil {
		return "", err
	}
	tip, code, err := r.Run("rev-parse", "--verify", "--quiet", "refs/heads/plan/"+slug+"^{commit}")
	if err != nil {
		return "", err
	}
	if code != 0 {
		return "", report.Refuse(what, "there is no branch plan/"+slug, "name an existing plan branch", "you")
	}
	return strings.TrimSpace(tip), nil
}

// Diff shows plan/<slug>'s changes against main side by side in delta, slug being the checkout's plan when empty,
// and returns delta's exit status.
func Diff(r *git.Repo, o report.IO, slug string) (int, error) {
	view := exec.Command("delta", "--side-by-side")
	if view.Err != nil {
		return 0, report.Refuse("the diff", "delta is not on PATH", "enter the dev shell", "you")
	}
	if _, err := settings.Load(r); err != nil {
		return 0, err
	}
	if slug == "" {
		b, err := r.Branch()
		if err != nil {
			return 0, err
		}
		if slug = strings.TrimPrefix(b, "plan/"); slug == b {
			return 0, report.Refuse(
				"the diff",
				"the checkout is on '"+b+"', not a plan branch",
				"name the plan: koryph diff <slug>",
				"you",
			)
		}
	}
	tip, err := planTip(r, "the diff", slug)
	if err != nil {
		return 0, err
	}
	d := exec.Command("git", "--no-pager", "diff", "--no-color", "--no-ext-diff", r.MainID+"..."+tip)
	d.Dir, view.Dir = r.Top, r.Top
	pipe, _ := d.StdoutPipe()
	view.Stdin, view.Stdout, view.Stderr, d.Stderr = pipe, o.Out, o.Err, o.Err
	diffed := o.Child(report.Exec(d))
	started := d.Start()
	err = o.Run(view)
	// Closing our read end lets git end when delta stopped reading early, as a quit pager does.
	pipe.Close()
	if started == nil {
		started = d.Wait()
	}
	diffed(started)
	if view.ProcessState == nil {
		return 0, report.Fail("stopped unexpectedly (%v)", err)
	}
	return view.ProcessState.ExitCode(), nil
}

// reading is what a card read: the lines counted, tip's product total, the claims as printed, and the count on the
// note's one Fix cycles: line, or -1 without exactly one valid count.
type reading struct {
	n      plan.Count
	all    int
	claims string
	used   int
}

// card prints what merging tip into main brings for plan slug, and returns what it read. note is the path of the
// reviewer's note, or empty; level states the review's independence.
func card(r *git.Repo, o report.IO, c settings.Config, slug, tip, main, note, level string) (reading, error) {
	printf := func(format string, a ...any) { fmt.Fprintf(o.Out, format, a...) }
	var claims []byte
	if note != "" {
		var err error
		if claims, err = os.ReadFile(note); err != nil {
			return reading{}, report.Refuse(
				"the note",
				"'"+note+"' is not a readable file",
				"pass the reviewer's note as a Markdown file",
				"you",
			)
		}
	}
	p, err := plan.Read(r, slug)
	if err != nil {
		return reading{}, err
	}
	out, code, err := r.Run("merge-base", main, tip)
	if err != nil {
		return reading{}, err
	}
	if code != 0 {
		return reading{}, report.Fail("plan/%s shares no history with %s", slug, r.Main)
	}
	base := strings.TrimSpace(out)
	n, err := plan.Lines(r, c, base, tip)
	if err != nil {
		return reading{}, err
	}
	total, err := plan.Total(r, c, tip)
	if err != nil {
		return reading{}, err
	}
	all := total.Product
	ratio := "plans/" + slug + ".md states no size"
	if size := p.Target(); size > 0 {
		ratio = fmt.Sprintf("%.2fx of the expected %d", float64(n.Product)/float64(size), size)
	}
	printf("plan/%s against %s\n", slug, r.Main)
	printf("size     %d product lines added, %s; tests +%d, docs +%d, removed -%d; the tip holds %d product lines\n",
		n.Product, ratio, n.Tests, n.Docs, n.Removed, all)
	printf("cycles   %d allowed by refinement.fix_cycles; more need a 'Past the cycles:' line in the note\n",
		c.Refinement.FixCycles)
	printf("files    in: inside the files: of plans/%s.md on %s; OUT: outside\n", slug, r.Main)
	changed, err := r.Must("diff", "--name-only", "-z", "--no-renames", base, tip)
	if err != nil {
		return reading{}, err
	}
	for _, path := range strings.FieldsFunc(changed, func(r rune) bool { return r == 0 }) {
		mark := "OUT"
		if settings.Matches(path, p.Files) {
			mark = "in"
		}
		printf("  %-4s %s\n", mark, report.Printable(path, ""))
	}
	commits, err := r.Must("log", "--abbrev=12", "--format=  %h %s", base+".."+tip)
	if err != nil {
		return reading{}, err
	}
	printf("commits\n%s", report.Printable(commits, "\n"))
	if base == main {
		printf("rebase   none needed: plan/%s is on top of %s\n", slug, r.Main)
	} else {
		printf(
			"rebase   %s has moved: koryph merge rebases plan/%s and runs the plan's verify commands first\n",
			r.Main,
			slug,
		)
	}
	printf("independence %s\n", level)
	text := strings.TrimRight(report.Printable(string(claims), "\t\n"), "\n")
	if note == "" {
		printf("claims   none: no note was given\n")
	} else {
		printf("claims   the reviewer's note; koryph does not check that its claims are true:\n")
		printf("  %s\n", strings.ReplaceAll(text, "\n", "\n  "))
	}
	used := -1
	// Exactly one line: an earlier round's count must not hide the final one.
	counts := regexp.MustCompile(`(?m)^Fix cycles:(.*)$`).FindAllStringSubmatch(text, -1)
	if len(counts) == 1 && regexp.MustCompile(`^[ \t]*\d+[ \t]*$`).MatchString(counts[0][1]) {
		if n, err := strconv.Atoi(strings.Trim(counts[0][1], " \t")); err == nil {
			used = n
		}
	}
	if used > c.Refinement.FixCycles {
		printf("warning  the note states %d fix cycles, over refinement.fix_cycles: %d\n", used, c.Refinement.FixCycles)
	} else if stated(text, "Past the cycles:") {
		printf("warning  the note holds a 'Past the cycles:' reason\n")
	}
	if c.Refinement.Ceiling > 0 && all > c.Refinement.Ceiling {
		printf("warning  the tip holds %d product lines, over refinement.ceiling: %d\n", all, c.Refinement.Ceiling)
	}
	if base == main {
		printf(
			"approve  plans/%s.md at %.12s: koryph merge %s <NOTE>, or in owner mode with CONFIRM=%.12s\n",
			slug,
			tip,
			slug,
			tip,
		)
	} else {
		printf(
			"approve  plans/%s.md at %.12s: koryph merge %s <NOTE>; in owner mode the rebase gives a new id to confirm\n",
			slug,
			tip,
			slug,
		)
	}
	return reading{n, all, text, used}, nil
}
