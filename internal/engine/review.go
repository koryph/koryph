// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
)

func review(slug, note string) {
	c := ksettings.Load()
	_, level, _ := userSettings().independence()
	card(c, slug, planTip("the review", slug), git.MainID, note, level)
}

func planTip(what, slug string) string {
	requireSlug(what, slug)
	tip, code := git.Run("rev-parse", "--verify", "--quiet", "refs/heads/plan/"+slug+"^{commit}")
	if code != 0 {
		report.Refuse(what, "there is no branch plan/"+slug, "name an existing plan branch", "you")
	}
	return strings.TrimSpace(tip)
}

func diff(slug string) int {
	view := exec.Command("delta", "--side-by-side")
	if view.Err != nil {
		report.Refuse("the diff", "delta is not on PATH", "enter the dev shell", "you")
	}
	ksettings.Load()
	if slug == "" {
		b := git.Branch()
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
		git.MainID+"..."+planTip("the diff", slug),
	)
	pipe, _ := d.StdoutPipe()
	view.Stdin, view.Stdout, view.Stderr, d.Stderr = pipe, os.Stdout, os.Stderr, os.Stderr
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
func card(c ksettings.Config, slug, tip, main, note, level string) (count, int, string, int) {
	var claims []byte
	if note != "" {
		var err error
		if claims, err = os.ReadFile(note); err != nil {
			report.Refuse("the note", "'"+note+"' is not a readable file", "pass the reviewer's note as a Markdown file", "you")
		}
	}
	p := readPlan(slug)
	out, code := git.Run("merge-base", main, tip)
	if code != 0 {
		report.Fail("plan/%s shares no history with %s", slug, git.MainBranch())
	}
	base := strings.TrimSpace(out)
	n := lines(c, base, tip)
	all := total(c, tip).product
	ratio := "plans/" + slug + ".md states no size"
	if size := p.size(); size > 0 {
		ratio = fmt.Sprintf("%.2fx of the expected %d", float64(n.product)/float64(size), size)
	}
	fmt.Printf("plan/%s against %s\n", slug, git.MainBranch())
	fmt.Printf("size     %d product lines added, %s; tests +%d, docs +%d, removed -%d; the tip holds %d product lines\n",
		n.product, ratio, n.tests, n.docs, n.removed, all)
	fmt.Printf("cycles   %d allowed by refinement.fix_cycles; more need a 'Past the cycles:' line in the note\n",
		c.Refinement.FixCycles)
	fmt.Printf("files    in: inside the files: of plans/%s.md on %s; OUT: outside\n", slug, git.MainBranch())
	for _, path := range strings.FieldsFunc(git.Must("diff", "--name-only", "-z", "--no-renames", base, tip),
		func(r rune) bool { return r == 0 }) {
		mark := "OUT"
		if ksettings.Matches(path, p.Files) {
			mark = "in"
		}
		fmt.Printf("  %-4s %s\n", mark, report.Printable(path, ""))
	}
	fmt.Print("commits\n" + report.Printable(git.Must("log", "--abbrev=12", "--format=  %h %s", base+".."+tip), "\n"))
	if base == main {
		fmt.Printf("rebase   none needed: plan/%s is on top of %s\n", slug, git.MainBranch())
	} else {
		fmt.Printf(
			"rebase   %s has moved: koryph merge rebases plan/%s and runs the plan's verify commands first\n",
			git.MainBranch(),
			slug,
		)
	}
	fmt.Println("independence " + level)
	text := strings.TrimRight(report.Printable(string(claims), "\t\n"), "\n")
	if note == "" {
		fmt.Println("claims   none: no note was given")
	} else {
		fmt.Println("claims   the reviewer's note; koryph does not check that its claims are true:")
		fmt.Println("  " + strings.ReplaceAll(text, "\n", "\n  "))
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
		fmt.Printf("warning  the note states %d fix cycles, over refinement.fix_cycles: %d\n", used, c.Refinement.FixCycles)
	} else if stated(text, "Past the cycles:") {
		fmt.Println("warning  the note holds a 'Past the cycles:' reason")
	}
	if c.Refinement.Ceiling > 0 && all > c.Refinement.Ceiling {
		fmt.Printf("warning  the tip holds %d product lines, over refinement.ceiling: %d\n", all, c.Refinement.Ceiling)
	}
	if base == main {
		fmt.Printf(
			"approve  plans/%s.md at %.12s: koryph merge %s <NOTE>, or in owner mode with CONFIRM=%.12s\n",
			slug,
			tip,
			slug,
			tip,
		)
	} else {
		fmt.Printf(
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

// lines counts base..tip, plans/ left out. A path is uncounted, test, doc or product by the first
// of refinement's uncounted, tests and docs globs it matches.
func lines(c ksettings.Config, base, tip string) (n count) {
	r := c.Refinement
	// -z leaves each path unquoted for the globs.
	numstat := git.Must("diff", "--numstat", "-z", "--no-renames", base, tip, "--", ".", ":(exclude)plans")
	for _, line := range strings.Split(numstat, "\x00") {
		f := strings.SplitN(line, "\t", 3)
		if len(f) < 3 || ksettings.Matches(f[2], r.Uncounted) {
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
func total(c ksettings.Config, tip string) count {
	// Asked of git, not written out: the empty tree's id depends on the repository's hash format.
	empty := strings.TrimSpace(git.Must("hash-object", "-t", "tree", "/dev/null"))
	return lines(c, empty, tip)
}
