// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
	ksettings "github.com/koryph/koryph/internal/settings"
)

// Hook runs git hook name with git's arguments, writing to stdout and stderr, and returns its exit status.
func Hook(name string, args []string, stdout, stderr io.Writer) int {
	dir, _ := os.Getwd()
	key, o := os.Getenv("PLAN_SIGNING_KEY"), report.IO{Out: stdout, Err: stderr}
	hooks := map[string]func(r *git.Repo){
		"pre-commit":     func(r *git.Repo) { preCommit(r, o, r.IdentAuthor)() },
		"pre-applypatch": func(r *git.Repo) { preCommit(r, o, func() string { return patchAuthor(r) })() },
		"commit-msg":     func(r *git.Repo) { commitMsg(r, args[0]) },
		"applypatch-msg": func(r *git.Repo) { commitMsg(r, args[0]) },
		"pre-push":       func(r *git.Repo) { prePush(r, o) },
	}
	return report.Run(o, name, func() {
		hook, ok := hooks[name]
		if !ok {
			report.Fail("there is no hook %s", name)
		}
		hook(git.Open(dir, key))
	})
}

// secretScan runs gitleaks with its findings on the terminal.
func secretScan(r *git.Repo, o report.IO, args ...string) {
	cmd := exec.Command(
		"gitleaks",
		append([]string{"git", "--no-banner", "--redact", "--log-level", "warn", "--exit-code", "99"}, args...)...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = r.Top, o.Out, o.Err
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 99 {
		report.Refuse("the change", "gitleaks found what looks like a secret (redacted above)",
			"remove it from the commits; the owner decides whether it is a false positive", "owner")
	} else if err != nil {
		report.Fail("gitleaks failed: %v", err)
	}
}

// commitMsg checks the subject and adds the trailers the branch's plan decides.
func commitMsg(r *git.Repo, file string) {
	text, err := os.ReadFile(file)
	if err != nil {
		report.Fail("cannot read the commit message: %v", err)
	}
	// The first non-comment line above the `git commit -v` cut line: the diff below it is not part
	// of the message, so none of its lines may stand in for a missing subject.
	above := git.Scissors.Split(string(text), 2)[0]
	subject := regexp.MustCompile(`(?m)^([^#\n].*)?$`).FindString(above)
	c := ksettings.Load(r)
	m := regexp.MustCompile(`^(` + strings.Join(c.Commit.Types, "|") + `)(\((` + ksettings.Scope + `)\))?!?: [^ ]`).
		FindStringSubmatch(subject)
	if m == nil {
		report.Refuse(
			"the commit",
			fmt.Sprintf("the subject is not Conventional Commits <type>(<scope>)!: <subject> (types: %s; got: '%s')",
				strings.Join(c.Commit.Types, ", "), subject),
			"reword the subject",
			"you",
		)
	}
	if m[3] != "" && len(c.Commit.Scopes) > 0 && !slices.Contains(c.Commit.Scopes, m[3]) {
		report.Refuse(
			"the commit",
			fmt.Sprintf("scope '%s' is not in commit.scopes: %s", m[3], strings.Join(c.Commit.Scopes, ", ")),
			"use one of those scopes",
			"you",
		)
	}
	if n := utf8.RuneCountInString(subject); n > c.Commit.SubjectMax {
		report.Refuse(
			"the commit",
			fmt.Sprintf("the subject is %d characters; keep it to %d", n, c.Commit.SubjectMax),
			"shorten the subject",
			"you",
		)
	}
	slug, onPlan := strings.CutPrefix(r.Branch(), "plan/")
	if !onPlan {
		return
	}
	plan, issue := "plans/"+slug+".md", readPlan(r, slug).Issue
	if issue == "" {
		issue = "none"
	}
	// The plan decides these trailers; any already present, in any spelling, must agree.
	want, present := map[string]string{"plan": plan, "issue": issue}, map[string]bool{}
	for _, line := range strings.Split(r.Must("interpret-trailers", "--no-divider", "--parse", file), "\n") {
		key, _, _ := strings.Cut(line, ":")
		_, value, _ := strings.Cut(line, ": ")
		if w, ok := want[strings.ToLower(key)]; ok && value != w {
			report.Refuse(
				"the commit message",
				fmt.Sprintf("'%s' disagrees, and Plan and Issue trailers come from the branch's plan (%s)", line, w),
				"remove that trailer; the hook adds the right one",
				"you",
			)
		}
		present[strings.ToLower(key)] = true
	}
	var add []string
	if !present["plan"] {
		add = append(add, "--trailer", "Plan: "+plan)
	}
	if !present["issue"] && issue != "none" {
		add = append(add, "--trailer", "Issue: "+issue)
	}
	if len(add) > 0 {
		r.Must(append(append([]string{"interpret-trailers", "--no-divider", "--in-place", "--if-missing", "add",
			"--if-exists", "add", "--where", "end"}, add...), file)...)
	}
}

// prePush keeps main a linear fast-forward that is never deleted and holds only recorded changes,
// and scans every pushed range.
func prePush(r *git.Repo, o report.IO) {
	lines := bufio.NewScanner(os.Stdin)
	for lines.Scan() {
		f := strings.Split(lines.Text(), " ")
		if len(f) != 4 || slices.Contains(f, "") {
			report.Fail("cannot read the push line '%s'", lines.Text())
		}
		local, remoteRef, remote := f[1], f[2], f[3]
		if strings.Trim(local, "0") == "" {
			if remoteRef == r.MainRef() {
				report.Refuse(
					"the push",
					"deleting "+r.Main+" on the remote is not allowed",
					"push to another branch",
					"you",
				)
			}
			continue
		}
		if strings.Trim(remote, "0") == "" {
			remote = ""
		}
		// Scan what the ref's old tip lacks; a new ref, or an old tip this clone lacks, in full.
		scan := local
		if remote != "" {
			if _, code := r.Run("cat-file", "-e", remote+"^{commit}"); code == 0 {
				scan = remote + ".." + local
			}
		}
		// On main the old tip is in this clone once it is an ancestor, so the scanned range is the pushed one.
		if remoteRef == r.MainRef() && remote != "" {
			if _, code := r.Run("merge-base", "--is-ancestor", remote, local); code != 0 {
				report.Refuse(
					"the push",
					"it is not a fast-forward of origin/"+r.Main,
					"the owner decides how to reconcile the two",
					"owner",
				)
			}
		}
		if remoteRef == r.MainRef() && r.Must("rev-list", "--merges", scan) != "" {
			report.Refuse(
				"the push",
				"the range contains merge commits, and "+r.Main+" stays linear",
				"make the branch linear (git rebase "+r.Main+") before merging it",
				"you",
			)
		}
		// A first push of main is not walked: history from before koryph has no record.
		if remoteRef == r.MainRef() && remote != "" {
			requireRecord(r, remote, local)
		}
		// gitleaks exits 0 on a range git cannot walk, so check the range first.
		r.Must("rev-list", "--quiet", scan)
		secretScan(r, o, "--log-opts="+scan)
	}
	if lines.Err() != nil {
		report.Fail("cannot read the refs to push: %v", lines.Err())
	}
}

// patchAuthor is the author git am leaves in author-script, not in the environment, where the
// author check would see the committer instead. git writes the value shell-quoted.
func patchAuthor(r *git.Repo) string {
	text, err := os.ReadFile(
		strings.TrimSpace(r.Must("rev-parse", "--path-format=absolute", "--git-path", "rebase-apply/author-script")),
	)
	if err != nil {
		report.Fail("cannot read git am's author script: %v", err)
	}
	m := regexp.MustCompile(`(?m)^GIT_AUTHOR_EMAIL=('[^'\n]*'$)?`).FindAllStringSubmatch(string(text), -1)
	if len(m) != 1 || m[0][1] == "" {
		report.Refuse("the patch", "its author address is not in the form GIT_AUTHOR_EMAIL='...' that koryph reads",
			"apply it with a plain author address", "you")
	}
	return strings.Trim(m[0][1], "'")
}
