// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package roles

import (
	"cmp"
	"slices"
	"testing"
)

// TestVersionRange is the majors a declared value admits, read in npm's range grammar and capped at the newest major
// a page lists, or unreadable (specs/language-guides.md F26).
func TestVersionRange(t *testing.T) {
	upTo := func(n int) []int {
		var majors []int
		for m := range n + 1 {
			majors = append(majors, m)
		}
		return majors
	}
	for _, tc := range []struct {
		value  string
		newest int
		want   []int // nil: unreadable
	}{
		{"^5.1.0", 5, []int{5}},
		{"^4 || ^5", 5, []int{4, 5}},
		{"^4 || ^6", 6, []int{4, 6}},
		{"^4 || ^6", 5, []int{4}},
		{">=4", 5, []int{4, 5}},
		{">=6", 5, []int{6}},
		{"4 - 7", 5, []int{4, 5}},
		{"<5", 5, upTo(4)},
		{"<=5", 5, upTo(5)},
		{">5", 7, []int{6, 7}},
		{">5.1", 5, []int{5}},
		{"~5.1", 5, []int{5}},
		{"~5", 5, []int{5}},
		{"5.x", 5, []int{5}},
		{"5", 5, []int{5}},
		{"4 - 5", 5, []int{4, 5}},
		{"4 - 5.1", 5, []int{4, 5}},
		{"^0.2.3", 5, []int{0}},
		{"v5.1.0", 5, []int{5}},
		{"^5.0.0-rc.1", 5, []int{5}},
		{"^5.0.0-rc.1 <5.0.0", 5, []int{5}},
		{">5.0.0-rc.1 <5.0.0", 5, []int{5}},
		// Numeric identifiers compare as numbers, so rc.2 is below rc.10.
		{">=5.0.0-rc.2 <5.0.0-rc.10", 5, []int{5}},
		// Alphanumeric identifiers compare in ASCII order, so beta is above alpha.
		{">5.0.0-beta <5.0.0-alpha", 5, nil},
		{"<5.0.0-0", 5, upTo(4)},
		// 5.0.0-beta.1 lies below the exclusive bound, so major 5 is admitted.
		{">=4.0.0 <5.0.0-beta.2", 5, []int{4, 5}},
		{"5.1.0+build.1", 5, []int{5}},
		{"latest", 5, nil},
		{"next", 5, nil},
		{"*", 5, nil},
		{"x", 5, nil},
		{"", 5, nil},
		{"workspace:*", 5, nil},
		{"npm:zz@^5", 5, nil},
		{"file:../zz", 5, nil},
		{"https://example.com/zz.tgz", 5, nil},
		{">=5 <4", 5, nil},
	} {
		got, ok := admitted(tc.value, tc.newest)
		if ok != (tc.want != nil) || !slices.Equal(got, tc.want) {
			t.Errorf("admitted(%q, %d) = %v, %v; want %v (nil: unreadable)", tc.value, tc.newest, got, ok, tc.want)
		}
	}
	t.Run("pre-releases in npm's order", func(t *testing.T) {
		// Numeric identifiers below alphanumeric ones, a shorter list below a longer one it begins, and every
		// pre-release below its release.
		ordered := []string{"5.0.0-1", "5.0.0-alpha", "5.0.0-rc", "5.0.0-rc.1", "5.0.0-rc.2", "5.0.0-rc.10",
			"5.0.0-rc.a", "5.0.0"}
		for i, a := range ordered {
			for j, b := range ordered {
				va, _, _ := parseVersion(a)
				vb, _, _ := parseVersion(b)
				if got, want := compare(va, vb), cmp.Compare(i, j); got != want {
					t.Errorf("compare(%s, %s) = %d, want %d", a, b, got, want)
				}
			}
		}
	})
}
