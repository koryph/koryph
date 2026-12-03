// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func review(slug, note string) {
	loadConfig()
	requireSlug("the review", slug)
	tip, code := git("rev-parse", "--verify", "--quiet", "refs/heads/plan/"+slug+"^{commit}")
	if code != 0 {
		refuse("the review", "there is no branch plan/"+slug, "name an existing plan branch", "you")
	}
	card(slug, strings.TrimSpace(tip), mainID, note)
}

// card prints what merging tip into main brings for plan slug; every line but the claims comes
// from git. note is the path of the reviewer's note, or empty.
func card(slug, tip, main, note string) {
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
		fail("plan/%s shares no history with main", slug)
	}
	base := strings.TrimSpace(out)

	added, removed := 0, 0
	for _, line := range strings.Split(must("diff", "--numstat", "--no-renames", base, tip, "--", ".", ":(exclude)plans"), "\n") {
		var a, r int
		_, _ = fmt.Sscan(line, &a, &r) // a binary file's - counts 0
		added, removed = added+a, removed+r
	}
	ratio := "plans/" + slug + ".md states no size"
	if regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(p.Size) {
		size, _ := strconv.Atoi(p.Size)
		ratio = fmt.Sprintf("%.2fx of the expected %d", float64(added)/float64(size), size)
	}
	fmt.Printf("plan/%s against main; every line but the claims comes from git\n", slug)
	fmt.Printf("size     %d lines (+%d -%d), %s\n", added+removed, added, removed, ratio)

	fmt.Printf("files    in: inside the files: of plans/%s.md on main; OUT: outside\n", slug)
	for _, path := range strings.FieldsFunc(must("diff", "--name-only", "-z", "--no-renames", base, tip), func(r rune) bool { return r == 0 }) {
		mark := "OUT"
		if matches(path, p.Files) {
			mark = "in"
		}
		fmt.Printf("  %-4s %s\n", mark, path)
	}

	fmt.Print("commits\n" + must("log", "--abbrev=12", "--format=  %h %s", base+".."+tip))

	if base == main {
		fmt.Printf("rebase   none needed: plan/%s is on top of main\n", slug)
	} else {
		fmt.Printf("rebase   main has moved: koryph merge rebases plan/%s and runs the plan's verify commands first\n", slug)
	}

	if note == "" {
		fmt.Println("claims   none: no note was given")
	} else {
		// Control characters could move the cursor or rewrite the card's other lines on a terminal.
		text := regexp.MustCompile(`[\x00-\x08\x0b-\x1f\x7f]`).ReplaceAll(claims, nil)
		fmt.Println("claims   the reviewer's note, not checked by koryph:")
		fmt.Println("  " + strings.ReplaceAll(strings.TrimRight(string(text), "\n"), "\n", "\n  "))
	}

	if base == main {
		fmt.Printf("approve  plans/%s.md at %.12s: koryph merge %s, or with CONFIRM=%.12s\n", slug, tip, slug, tip)
	} else {
		fmt.Printf("approve  plans/%s.md at %.12s: koryph merge %s; the rebase gives a new id to confirm\n", slug, tip, slug)
	}
}
