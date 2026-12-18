// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package release

import (
	"testing"
)

func TestVersionOrder(t *testing.T) {
	ascending := []string{"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2",
		"1.0.0-beta.11", "1.0.0-rc.1", "1.0.0", "1.9.0", "1.10.0", "1.10.1", "2.0.0", "10000000000.0.0"}
	// Each version is a row, compared with every version: below those after it, above those before it.
	for i, a := range ascending {
		t.Run(a, func(t *testing.T) {
			for j, b := range ascending {
				if got, want := CompareVersions(a, b), map[bool]int{true: -1, false: 1}[i < j]; i != j && got != want ||
					i == j && got != 0 {
					t.Errorf("compareVersions(%s, %s) = %d", a, b, got)
				}
			}
		})
	}
}
