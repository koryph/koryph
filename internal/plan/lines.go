// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"slices"
	"strconv"
	"strings"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/settings"
)

// Count is the lines a range adds to product code, tests and docs, and removes from all three.
type Count struct{ Product, Tests, Docs, Removed int }

// Lines counts base..tip, plans/ and the files of the skills the lock at either end records left out
// (specs/skills.md F25). A path is uncounted, test, doc or product by the first of refinement's
// uncounted, tests and docs globs it matches.
func Lines(repo *git.Repo, c settings.Config, base, tip string) (n Count, err error) {
	r := c.Refinement
	atBase, err := settings.FetchedGlobs(repo, base)
	if err != nil {
		return n, err
	}
	atTip, err := settings.FetchedGlobs(repo, tip)
	if err != nil {
		return n, err
	}
	fetched := slices.Concat(atBase, atTip)
	// -z leaves each path unquoted for the globs.
	numstat, err := repo.Must("diff", "--numstat", "-z", "--no-renames", base, tip, "--", ".", ":(exclude)plans")
	if err != nil {
		return n, err
	}
	for _, line := range strings.Split(numstat, "\x00") {
		f := strings.SplitN(line, "\t", 3)
		if len(f) < 3 || settings.Matches(f[2], r.Uncounted) || settings.Matches(f[2], fetched) {
			continue
		}
		added, _ := strconv.Atoi(f[0]) // a binary file's - counts 0
		removed, _ := strconv.Atoi(f[1])
		switch {
		case settings.Matches(f[2], r.Tests):
			n.Tests += added
		case settings.Matches(f[2], r.Docs):
			n.Docs += added
		default:
			n.Product += added
		}
		n.Removed += removed
	}
	return n, nil
}

// Total is every line tip holds, counted as lines counts them.
func Total(r *git.Repo, c settings.Config, tip string) (Count, error) {
	// Asked of git, not written out: the empty tree's id depends on the repository's hash format.
	empty, err := r.Must("hash-object", "-t", "tree", "/dev/null")
	if err != nil {
		return Count{}, err
	}
	return Lines(r, c, strings.TrimSpace(empty), tip)
}
