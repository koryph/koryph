// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
)

func review(r *git.Repo, o report.IO, assets fs.FS, user, slug, note string) {
	c := ksettings.Load(r)
	_, level, _ := userSettings(user, assets).independence()
	card(r, o, c, slug, planTip(r, "the review", slug), r.MainID, note, level)
}

func planTip(r *git.Repo, what, slug string) string {
	requireSlug(what, slug)
	tip, code := r.Run("rev-parse", "--verify", "--quiet", "refs/heads/plan/"+slug+"^{commit}")
	if code != 0 {
		report.Refuse(what, "there is no branch plan/"+slug, "name an existing plan branch", "you")
	}
	return strings.TrimSpace(tip)
}

func diff(r *git.Repo, o report.IO, slug string) int {
	view := exec.Command("delta", "--side-by-side")
	if view.Err != nil {
		report.Refuse("the diff", "delta is not on PATH", "enter the dev shell", "you")
	}
	ksettings.Load(r)
	if slug == "" {
		b := r.Branch()
		if slug = strings.TrimPrefix(b, "plan/"); slug == b {
			report.Refuse(
				"the diff",
				"the checkout is on '"+b+"', not a plan branch",
				"name the plan: koryph diff <slug>",
				"you",
			)
		}
	}
	d := exec.Command(
		"git",
		"--no-pager",
		"diff",
		"--no-color",
		"--no-ext-diff",
		r.MainID+"..."+planTip(r, "the diff", slug),
	)
	d.Dir, view.Dir = r.Top, r.Top
	pipe, _ := d.StdoutPipe()
	view.Stdin, view.Stdout, view.Stderr, d.Stderr = pipe, o.Out, o.Err, o.Err
	_ = d.Start()
	err := view.Run()
	// Closing our read end lets git end when delta stopped reading early, as a quit pager does.
	pipe.Close()
	_ = d.Wait()
	if view.ProcessState == nil {
		panic(err)
	}
	return view.ProcessState.ExitCode()
}

// card prints what merging tip into main brings for plan slug. note is the path of the reviewer's
// note, or empty; level states the review's independence. It returns the lines counted, tip's product total,
// the claims as printed, and the count on the note's one Fix cycles: line, or -1 without exactly one valid count.
func card(r *git.Repo, o report.IO, c ksettings.Config, slug, tip, main, note, level string) (count, int, string, int) {
	printf := func(format string, a ...any) { fmt.Fprintf(o.Out, format, a...) }
	var claims []byte
	if note != "" {
		var err error
		if claims, err = os.ReadFile(note); err != nil {
			report.Refuse("the note", "'"+note+"' is not a readable file", "pass the reviewer's note as a Markdown file", "you")
		}
	}
	p := readPlan(r, slug)
	out, code := r.Run("merge-base", main, tip)
	if code != 0 {
		report.Fail("plan/%s shares no history with %s", slug, r.Main)
	}
	base := strings.TrimSpace(out)
	n := lines(r, c, base, tip)
	all := total(r, c, tip).product
	ratio := "plans/" + slug + ".md states no size"
	if size := p.size(); size > 0 {
		ratio = fmt.Sprintf("%.2fx of the expected %d", float64(n.product)/float64(size), size)
	}
	printf("plan/%s against %s\n", slug, r.Main)
	printf("size     %d product lines added, %s; tests +%d, docs +%d, removed -%d; the tip holds %d product lines\n",
		n.product, ratio, n.tests, n.docs, n.removed, all)
	printf("cycles   %d allowed by refinement.fix_cycles; more need a 'Past the cycles:' line in the note\n",
		c.Refinement.FixCycles)
	printf("files    in: inside the files: of plans/%s.md on %s; OUT: outside\n", slug, r.Main)
	for _, path := range strings.FieldsFunc(r.Must("diff", "--name-only", "-z", "--no-renames", base, tip),
		func(r rune) bool { return r == 0 }) {
		mark := "OUT"
		if ksettings.Matches(path, p.Files) {
			mark = "in"
		}
		printf("  %-4s %s\n", mark, report.Printable(path, ""))
	}
	printf("commits\n%s", report.Printable(r.Must("log", "--abbrev=12", "--format=  %h %s", base+".."+tip), "\n"))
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
	return n, all, text, used
}

// count is the lines a range adds to product code, tests and docs, and removes from all three.
type count struct{ product, tests, docs, removed int }

// lines counts base..tip, plans/ and the files of the skills the lock at either end records left out
// (specs/skills.md F25). A path is uncounted, test, doc or product by the first of refinement's
// uncounted, tests and docs globs it matches.
func lines(repo *git.Repo, c ksettings.Config, base, tip string) (n count) {
	r := c.Refinement
	fetched := slices.Concat(fetchedGlobs(repo, base), fetchedGlobs(repo, tip))
	// -z leaves each path unquoted for the globs.
	numstat := repo.Must("diff", "--numstat", "-z", "--no-renames", base, tip, "--", ".", ":(exclude)plans")
	for _, line := range strings.Split(numstat, "\x00") {
		f := strings.SplitN(line, "\t", 3)
		if len(f) < 3 || ksettings.Matches(f[2], r.Uncounted) || ksettings.Matches(f[2], fetched) {
			continue
		}
		added, _ := strconv.Atoi(f[0]) // a binary file's - counts 0
		removed, _ := strconv.Atoi(f[1])
		switch {
		case ksettings.Matches(f[2], r.Tests):
			n.tests += added
		case ksettings.Matches(f[2], r.Docs):
			n.docs += added
		default:
			n.product += added
		}
		n.removed += removed
	}
	return n
}

// total is every line tip holds, counted as lines counts them.
func total(r *git.Repo, c ksettings.Config, tip string) count {
	// Asked of git, not written out: the empty tree's id depends on the repository's hash format.
	empty := strings.TrimSpace(r.Must("hash-object", "-t", "tree", "/dev/null"))
	return lines(r, c, empty, tip)
}
