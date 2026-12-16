// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package roles

import (
	"io/fs"
	"slices"
	"testing"

	"github.com/koryph/koryph/assets"
)

// TestSupervisorReadFirst checks that the embedded supervisor page links the Orca page outside its Read first: list.
func TestSupervisorReadFirst(t *testing.T) {
	page, err := fs.ReadFile(assets.FS, "roles/supervisor.md")
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(readFirst(string(page), ".koryph/roles/supervisor.md"), ".koryph/docs/orca.md") {
		t.Errorf("roles/supervisor.md lists .koryph/docs/orca.md under Read first:\n%s", page)
	}
}
