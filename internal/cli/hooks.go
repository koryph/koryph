// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"io"
	"os"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/hook"
	"github.com/koryph/koryph/internal/report"
)

// Hook runs git hook name with git's arguments, writing to stdout and stderr, and returns its exit status.
func Hook(name string, args []string, stdout, stderr io.Writer) int {
	dir, _ := os.Getwd()
	key, o := os.Getenv("PLAN_SIGNING_KEY"), report.IO{Out: stdout, Err: stderr}
	hooks := map[string]func(r *git.Repo) error{
		"pre-commit": func(r *git.Repo) error { return hook.PreCommit(r, o, r.IdentAuthor)() },
		"pre-applypatch": func(r *git.Repo) error {
			return hook.PreCommit(r, o, func() (string, error) { return hook.PatchAuthor(r) })()
		},
		"commit-msg":     func(r *git.Repo) error { return hook.CommitMsg(r, args[0]) },
		"applypatch-msg": func(r *git.Repo) error { return hook.CommitMsg(r, args[0]) },
		"pre-push":       func(r *git.Repo) error { return hook.PrePush(r, o) },
	}
	return report.Run(o, name, func() error {
		hook, ok := hooks[name]
		if !ok {
			return report.Fail("there is no hook %s", name)
		}
		return hook(git.Open(dir, key))
	})
}
