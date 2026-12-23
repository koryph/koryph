// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

// The values no test varies. Everything a test does vary, the trust lists, the plan under test, its
// paths, its branch and the refusal it expects, stays in the test.

// onMain commits path on main past the guards, as test setup: the settings commit when path is
// koryph.toml.
func (r *repo) onMain(path, content string) {
	r.stage(path, content)
	r.git("commit", "-q", "--no-verify", "-m", "test: "+path)
}

// tiers writes the user's settings file beside the clone, where a test that sets XDG_CONFIG_HOME to
// the clone's ../config finds it.
func (r *repo) tiers(text string) {
	r.write("../config/koryph/tiers.toml", text)
}

// deploying is koryph.toml's action deploy, which names two scripts.
const deploying = "[action.deploy]\ncommand = [\"scripts/deploy.sh\"]\n" +
	"files = [\"scripts/deploy.sh\", \"scripts/lib.sh\"]\ncredentials = [\"TOKEN\"]\n"

// cleanNote writes the ordinary review note: no finding, no fix cycle.
func (r *repo) cleanNote() {
	r.write("note.md", "fine\nFix cycles: 0\n")
}
