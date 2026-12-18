// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package hook holds the git hooks: the commit guards, the commit message and the pushed range.
package hook

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/settings"
)

// secretScan runs gitleaks with its findings on the terminal.
func secretScan(r *git.Repo, o report.IO, args ...string) error {
	cmd := exec.Command(
		"gitleaks",
		append([]string{"git", "--no-banner", "--redact", "--log-level", "warn", "--exit-code", "99"}, args...)...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = r.Top, o.Out, o.Err
	err := o.Run(cmd)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 99 {
		return report.Refuse("the change", "gitleaks found what looks like a secret (redacted above)",
			"remove it from the commits; the owner decides whether it is a false positive", "owner")
	} else if err != nil {
		return report.Fail("gitleaks failed: %v", err)
	}
	return nil
}

// CommitMsg checks the subject and adds the trailers the branch's plan decides.
func CommitMsg(r *git.Repo, file string) error {
	text, err := os.ReadFile(file)
	if err != nil {
		return report.Fail("cannot read the commit message: %v", err)
	}
	// The first non-comment line above the `git commit -v` cut line: the diff below it is not part
	// of the message, so none of its lines may stand in for a missing subject.
	above := git.Scissors.Split(string(text), 2)[0]
	subject := regexp.MustCompile(`(?m)^([^#\n].*)?$`).FindString(above)
	c, err := settings.Load(r)
	if err != nil {
		return err
	}
	m := regexp.MustCompile(`^(` + strings.Join(c.Commit.Types, "|") + `)(\((` + settings.Scope + `)\))?!?: [^ ]`).
		FindStringSubmatch(subject)
	if m == nil {
		return report.Refuse(
			"the commit",
			fmt.Sprintf("the subject is not Conventional Commits <type>(<scope>)!: <subject> (types: %s; got: '%s')",
				strings.Join(c.Commit.Types, ", "), subject),
			"reword the subject",
			"you",
		)
	}
	if m[3] != "" && len(c.Commit.Scopes) > 0 && !slices.Contains(c.Commit.Scopes, m[3]) {
		return report.Refuse(
			"the commit",
			fmt.Sprintf("scope '%s' is not in commit.scopes: %s", m[3], strings.Join(c.Commit.Scopes, ", ")),
			"use one of those scopes",
			"you",
		)
	}
	if n := utf8.RuneCountInString(subject); n > c.Commit.SubjectMax {
		return report.Refuse(
			"the commit",
			fmt.Sprintf("the subject is %d characters; keep it to %d", n, c.Commit.SubjectMax),
			"shorten the subject",
			"you",
		)
	}
	b, err := r.Branch()
	if err != nil {
		return err
	}
	if slug, onPlan := strings.CutPrefix(b, "plan/"); onPlan {
		return planTrailers(r, file, slug)
	}
	return nil
}

// planTrailers adds to the message in file the Plan and Issue trailers plan slug decides.
func planTrailers(r *git.Repo, file, slug string) error {
	p, err := plan.Read(r, slug)
	if err != nil {
		return err
	}
	plan, issue := "plans/"+slug+".md", p.Issue
	if issue == "" {
		issue = "none"
	}
	// The plan decides these trailers; any already present, in any spelling, must agree.
	want, present := map[string]string{"plan": plan, "issue": issue}, map[string]bool{}
	trailers, err := r.Must("interpret-trailers", "--no-divider", "--parse", file)
	if err != nil {
		return err
	}
	for _, line := range strings.Split(trailers, "\n") {
		key, _, _ := strings.Cut(line, ":")
		_, value, _ := strings.Cut(line, ": ")
		if w, ok := want[strings.ToLower(key)]; ok && value != w {
			return report.Refuse(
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
	if len(add) == 0 {
		return nil
	}
	_, err = r.Must(append(append([]string{"interpret-trailers", "--no-divider", "--in-place", "--if-missing", "add",
		"--if-exists", "add", "--where", "end"}, add...), file)...)
	return err
}

// PrePush keeps main a linear fast-forward that is never deleted and holds only recorded changes,
// and scans every pushed range.
func PrePush(r *git.Repo, o report.IO) error {
	lines := bufio.NewScanner(os.Stdin)
	for lines.Scan() {
		if err := pushed(r, o, lines.Text()); err != nil {
			return err
		}
	}
	if lines.Err() != nil {
		return report.Fail("cannot read the refs to push: %v", lines.Err())
	}
	return nil
}

// pushed checks one line git gives the pre-push hook: <local ref> <local id> <remote ref> <remote id>.
func pushed(r *git.Repo, o report.IO, line string) error {
	f := strings.Split(line, " ")
	if len(f) != 4 || slices.Contains(f, "") {
		return report.Fail("cannot read the push line '%s'", line)
	}
	local, remoteRef, remote := f[1], f[2], f[3]
	if strings.Trim(local, "0") == "" {
		if remoteRef == r.MainRef() {
			return report.Refuse(
				"the push",
				"deleting "+r.Main+" on the remote is not allowed",
				"push to another branch",
				"you",
			)
		}
		return nil
	}
	if strings.Trim(remote, "0") == "" {
		remote = ""
	}
	// Scan what the ref's old tip lacks; a new ref, or an old tip this clone lacks, in full.
	scan := local
	if remote != "" {
		_, code, err := r.Run("cat-file", "-e", remote+"^{commit}")
		if err != nil {
			return err
		}
		if code == 0 {
			scan = remote + ".." + local
		}
	}
	if remoteRef == r.MainRef() {
		if err := mainPushed(r, remote, local, scan); err != nil {
			return err
		}
	}
	// gitleaks exits 0 on a range git cannot walk, so check the range first.
	if _, err := r.Must("rev-list", "--quiet", scan); err != nil {
		return err
	}
	return secretScan(r, o, "--log-opts="+scan)
}

// mainPushed checks a push of main from remote, "" for a first push, to local, scan being the range scanned.
func mainPushed(r *git.Repo, remote, local, scan string) error {
	// On main the old tip is in this clone once it is an ancestor, so the scanned range is the pushed one.
	if remote != "" {
		_, code, err := r.Run("merge-base", "--is-ancestor", remote, local)
		if err != nil {
			return err
		}
		if code != 0 {
			return report.Refuse(
				"the push",
				"it is not a fast-forward of origin/"+r.Main,
				"the owner decides how to reconcile the two",
				"owner",
			)
		}
	}
	merges, err := r.Must("rev-list", "--merges", scan)
	if err != nil {
		return err
	}
	if merges != "" {
		return report.Refuse(
			"the push",
			"the range contains merge commits, and "+r.Main+" stays linear",
			"make the branch linear (git rebase "+r.Main+") before merging it",
			"you",
		)
	}
	// A first push of main is not walked: history from before koryph has no record.
	if remote == "" {
		return nil
	}
	return plan.RequireRecord(r, remote, local)
}

// PatchAuthor is the author git am leaves in author-script, not in the environment, where the
// author check would see the committer instead. git writes the value shell-quoted.
func PatchAuthor(r *git.Repo) (string, error) {
	script, err := r.Must("rev-parse", "--path-format=absolute", "--git-path", "rebase-apply/author-script")
	if err != nil {
		return "", err
	}
	text, err := os.ReadFile(strings.TrimSpace(script))
	if err != nil {
		return "", report.Fail("cannot read git am's author script: %v", err)
	}
	m := regexp.MustCompile(`(?m)^GIT_AUTHOR_EMAIL=('[^'\n]*'$)?`).FindAllStringSubmatch(string(text), -1)
	if len(m) != 1 || m[0][1] == "" {
		return "", report.Refuse(
			"the patch",
			"its author address is not in the form GIT_AUTHOR_EMAIL='...' that koryph reads",
			"apply it with a plain author address",
			"you",
		)
	}
	return strings.Trim(m[0][1], "'"), nil
}
