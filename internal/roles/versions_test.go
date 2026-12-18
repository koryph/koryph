// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package roles

import (
	"slices"
	"testing"
)

// TestDeclaredMajors is the majors a field's value declares, one for each version of one major between ||, or
// unreadable (specs/language-guides.md F26).
func TestDeclaredMajors(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  []int // nil: unreadable
	}{
		{"^5.2.0", []int{5}},
		{"~2.1", []int{2}},
		{"5.x", []int{5}},
		{"5", []int{5}},
		{"=5.1.0", []int{5}},
		{"v5.1.0", []int{5}},
		{"5.1.0+build.1", []int{5}},
		{"^0.2.3", []int{0}},
		{"^5.0.0-rc.1", []int{5}},
		{"5.0.0-rc.1", []int{5}},
		{"4 || 5", []int{4, 5}},
		{"^4 || ^6", []int{4, 6}},
		{"^4 || >=5", nil},
		{">=4", nil},
		{">=4 <6", nil},
		{"4 - 5", nil},
		{">=6", nil},
		{"^5.1.0 <5.3.0", nil},
		{"<5", nil},
		{"<=5", nil},
		{">5", nil},
		{">=5 <4", nil},
		{"5.", nil},
		{"5./foo", nil},
		{"5.2.0>=6", nil},
		{"99999999999999999999", nil},
		{"*", nil},
		{"x", nil},
		{"latest", nil},
		{"next", nil},
		{"workspace:*", nil},
		{"npm:zz@^5", nil},
		{"file:../zz", nil},
		{"https://example.com/zz.tgz", nil},
		{"", nil},
	} {
		got, ok := declaredMajors(tc.value)
		if ok != (tc.want != nil) || !slices.Equal(got, tc.want) {
			t.Errorf("declaredMajors(%q) = %v, %v; want %v (nil: unreadable)", tc.value, got, ok, tc.want)
		}
	}
}
