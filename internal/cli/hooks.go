// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/hook"
	"github.com/koryph/koryph/internal/report"
)

// runHook runs the git hook the first operand names, with git's arguments after it. Its lines name the hook, not
// koryph hook.
func runHook(in invocation) int {
	if len(in.args) == 0 {
		return usageError(in.o, commandList())
	}
	name, args := in.args[0], in.args[1:]
	hooks := map[string]func(r *git.Repo) error{
		"pre-commit": func(r *git.Repo) error { return hook.PreCommit(r, in.o, r.IdentAuthor)() },
		"pre-applypatch": func(r *git.Repo) error {
			return hook.PreCommit(r, in.o, func() (string, error) { return hook.PatchAuthor(r) })()
		},
		"commit-msg":     func(r *git.Repo) error { return hook.CommitMsg(r, args[0]) },
		"applypatch-msg": func(r *git.Repo) error { return hook.CommitMsg(r, args[0]) },
		"pre-push":       func(r *git.Repo) error { return hook.PrePush(r, in.o) },
	}
	return report.Run(in.o, name, func() error {
		hook, ok := hooks[name]
		if !ok {
			return report.Fail("there is no hook %s", name)
		}
		return hook(git.Open(in.dir, in.key, in.o.Diagnostics))
	})
}
