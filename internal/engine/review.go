// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"unicode"
)

func review(slug, note string) {
	c := loadConfig()
	_, level, _ := userSettings().independence()
	card(c, slug, planTip("the review", slug), mainID, note, level)
}

func planTip(what, slug string) string {
	requireSlug(what, slug)
	tip, code := git("rev-parse", "--verify", "--quiet", "refs/heads/plan/"+slug+"^{commit}")
	if code != 0 {
		refuse(what, "there is no branch plan/"+slug, "name an existing plan branch", "you")
	}
	return strings.TrimSpace(tip)
}

func diff(slug string) int {
	view := exec.Command("delta", "--side-by-side")
	if view.Err != nil {
		refuse("the diff", "delta is not on PATH", "enter the dev shell", "you")
	}
	loadConfig()
	if slug == "" {
		b := branch()
		if slug = strings.TrimPrefix(b, "plan/"); slug == b {
			refuse("the diff", "the checkout is on '"+b+"', not a plan branch", "name the plan: koryph diff <slug>", "you")
		}
	}
	d := exec.Command("git", "--no-pager", "diff", "--no-color", "--no-ext-diff", mainID+"..."+planTip("the diff", slug))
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
// note, or empty; level states the review's independence. It returns the lines counted and the claims as printed.
func card(c config, slug, tip, main, note, level string) (count, string) {
	var claims []byte
	if note != "" {
		var err error
		if claims, err = os.ReadFile(note); err != nil {
			refuse("the note", "'"+note+"' is not a readable file", "pass the reviewer's note as a Markdown file", "you")
		}
	}
	p := readPlan(slug)
	out, code := git("merge-base", main, tip)
	if code != 0 {
		fail("plan/%s shares no history with %s", slug, mainBranch())
	}
	base := strings.TrimSpace(out)
	n := lines(c, base, tip)
	ratio := "plans/" + slug + ".md states no size"
	if size := p.size(); size > 0 {
		ratio = fmt.Sprintf("%.2fx of the expected %d", float64(n.product)/float64(size), size)
	}
	fmt.Printf("plan/%s against %s\n", slug, mainBranch())
	fmt.Printf("size     %d product lines added, %s; tests +%d, docs +%d, removed -%d\n",
		n.product, ratio, n.tests, n.docs, n.removed)
	if size := p.size(); size > 0 {
		fmt.Printf("budget   fix cycles of at most %s lines\n", strings.Trim(strings.ReplaceAll(fmt.Sprint(budgets(c, size)), " ", ", "), "[]"))
	}
	fmt.Printf("files    in: inside the files: of plans/%s.md on %s; OUT: outside\n", slug, mainBranch())
	for _, path := range strings.FieldsFunc(must("diff", "--name-only", "-z", "--no-renames", base, tip), func(r rune) bool { return r == 0 }) {
		mark := "OUT"
		if matches(path, p.Files) {
			mark = "in"
		}
		fmt.Printf("  %-4s %s\n", mark, printable(path, ""))
	}
	fmt.Print("commits\n" + printable(must("log", "--abbrev=12", "--format=  %h %s", base+".."+tip), "\n"))
	if base == main {
		fmt.Printf("rebase   none needed: plan/%s is on top of %s\n", slug, mainBranch())
	} else {
		fmt.Printf("rebase   %s has moved: koryph merge rebases plan/%s and runs the plan's verify commands first\n", mainBranch(), slug)
	}
	fmt.Println("independence " + level)
	text := strings.TrimRight(printable(string(claims), "\t\n"), "\n")
	if note == "" {
		fmt.Println("claims   none: no note was given")
	} else {
		fmt.Println("claims   the reviewer's note, not checked by koryph:")
		fmt.Println("  " + strings.ReplaceAll(text, "\n", "\n  "))
	}
	if base == main {
		fmt.Printf("approve  plans/%s.md at %.12s: koryph merge %s <NOTE>, or in owner mode with CONFIRM=%.12s\n", slug, tip, slug, tip)
	} else {
		fmt.Printf("approve  plans/%s.md at %.12s: koryph merge %s <NOTE>; in owner mode the rebase gives a new id to confirm\n", slug, tip, slug)
	}
	return n, text
}

// budgets are the added lines each fix cycle may add for a plan of size, as assets/docs/review.md
// states them, rounded down.
func budgets(c config, size int) []int {
	r := c.Refinement
	first := r.FixShare * float64(size)
	if first+eps < float64(r.FixFloor) {
		return []int{r.FixFloor}
	}
	var b []int
	// Ends: a fix_decay below 1 shrinks each budget toward 0, so below a fix_floor above 0.
	for x := first; x+eps >= float64(r.FixFloor); x *= r.FixDecay {
		b = append(b, int(x+eps))
	}
	return b
}

// count is the lines a range adds to product code, tests and docs, and removes from all three.
type count struct{ product, tests, docs, removed int }

// lines counts base..tip, plans/ left out. A path is uncounted, test, doc or product by the first
// of refinement's uncounted, tests and docs globs it matches.
func lines(c config, base, tip string) (n count) {
	r := c.Refinement
	// -z leaves each path unquoted for the globs.
	numstat := must("diff", "--numstat", "-z", "--no-renames", base, tip, "--", ".", ":(exclude)plans")
	for _, line := range strings.Split(numstat, "\x00") {
		f := strings.SplitN(line, "\t", 3)
		if len(f) < 3 || matches(f[2], r.Uncounted) {
			continue
		}
		added, _ := strconv.Atoi(f[0]) // a binary file's - counts 0
		removed, _ := strconv.Atoi(f[1])
		switch {
		case matches(f[2], r.Tests):
			n.tests += added
		case matches(f[2], r.Docs):
			n.docs += added
		default:
			n.product += added
		}
		n.removed += removed
	}
	return n
}

// printable drops control characters but keep's: one could redraw or forge a row of the card.
func printable(s, keep string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && !strings.ContainsRune(keep, r) {
			return -1
		}
		return r
	}, s)
}
