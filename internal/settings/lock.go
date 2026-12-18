// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package settings

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/report"
)

// LockFile records the pin of each fetched skill (specs/skills.md F14).
const LockFile = ".agents/skills.lock"

// ObjectID is a full object id, SHA-1's or SHA-256's.
var ObjectID = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

// Pin is a fetched skill, in a plan's pins: and in the lock: its name, its source, the folder's path there, the
// ref asked for, and the commit and the folder's tree that ref resolved to.
type Pin struct {
	Name   string `toml:"name"`
	Source string `toml:"source"`
	Path   string `toml:"path"`
	Ref    string `toml:"ref"`
	Commit string `toml:"commit"`
	Tree   string `toml:"tree"`
	// Any other key of a plan's pin, which the pin's rule refuses.
	Other map[string]any `yaml:",inline" toml:"-"`
}

// pinFault is why p breaks the pin's rule, or "" when it keeps it; the error is git's that cannot run.
func pinFault(r *git.Repo, p Pin) (string, error) {
	switch {
	case len(p.Other) > 0:
		return "has the unknown key " + strings.Join(slices.Sorted(maps.Keys(p.Other)), ", "), nil
	case slices.Contains([]string{p.Name, p.Source, p.Path, p.Ref, p.Commit, p.Tree}, ""):
		return "lacks one of name, source, path, ref, commit and tree", nil
	case !ObjectID.MatchString(p.Commit) || !ObjectID.MatchString(p.Tree):
		return "has a commit or a tree that is not a full object id", nil
	}
	return AskFault(r, p.Name, p.Path, p.Ref)
}

// AskFault is why the name, the folder's path and the ref of a skill asked for break the pin's rule, or ""; the
// error is git's that cannot run.
func AskFault(r *git.Repo, name, folder, ref string) (string, error) {
	switch {
	case !SkillName.MatchString(name):
		return fmt.Sprintf("names the skill %q, not 1 to 64 characters of a-z, 0-9 and -", name), nil
	case strings.HasPrefix(folder, "-") || strings.HasPrefix(folder, "/") ||
		slices.Contains(strings.Split(folder, "/"), ".."):
		return fmt.Sprintf("has the path %q, which starts with - or / or holds a .. element", folder), nil
	}
	notRef := fmt.Sprintf("has the ref %q, which is not a ref git accepts", ref)
	// git would read a leading - as an option.
	if strings.HasPrefix(ref, "-") {
		return notRef, nil
	}
	if _, code, err := r.Run("check-ref-format", "--allow-onelevel", ref); err != nil {
		return "", err
	} else if code != 0 {
		return notRef, nil
	}
	return "", nil
}

// PinsFault is the first of pins, counted from 1, that breaks the pin's rule or names the skill an earlier one
// names, and why; 0 and "" when they all keep it. A plan's pins: and the lock both hold distinct names. The error
// is git's that cannot run.
func PinsFault(r *git.Repo, pins []Pin) (int, string, error) {
	for i, p := range pins {
		if why, err := pinFault(r, p); why != "" || err != nil {
			return i + 1, why, err
		}
		if slices.ContainsFunc(pins[:i], func(q Pin) bool { return q.Name == p.Name }) {
			return i + 1, fmt.Sprintf("names the skill %q again", p.Name), nil
		}
	}
	return 0, "", nil
}

// ParseLock reads text as the lock: [[skill]] tables of distinct names, each keeping the pin's rule. Its error is
// why the lock breaks it, or a report.Failure where git cannot run.
func ParseLock(r *git.Repo, text string) ([]Pin, error) {
	var lock struct {
		Skill []Pin `toml:"skill"`
	}
	meta, err := toml.Decode(text, &lock)
	if err != nil {
		// The decoder names the type it fills; the diagnostic keeps the name it gave before the move.
		return nil, fmt.Errorf(
			"it is not TOML of [[skill]] tables (%s)",
			strings.ReplaceAll(err.Error(), "settings.Pin", "engine.pin"),
		)
	}
	if unknown := meta.Undecoded(); len(unknown) > 0 {
		return nil, fmt.Errorf("it has the unknown key %s", unknown[0])
	}
	if i, why, err := PinsFault(r, lock.Skill); err != nil {
		return nil, err
	} else if why != "" {
		return nil, fmt.Errorf("its entry %d %s", i, why)
	}
	return lock.Skill, nil
}

// ReadLock is the lock at rev, or in the index when rev is empty; a missing file holds no entry.
func ReadLock(r *git.Repo, rev string) ([]Pin, error) {
	object := rev + ":" + LockFile
	if _, code, err := r.Run("cat-file", "-e", object); err != nil || code != 0 {
		return nil, err
	}
	text, err := r.Must("show", object)
	if err != nil {
		return nil, err
	}
	pins, err := ParseLock(r, text)
	if errors.As(err, new(report.Failure)) {
		return nil, err
	} else if err != nil {
		return nil, report.Refuse("to read "+LockFile,
			fmt.Sprintf("%s at %s does not read: %v", LockFile, cmp.Or(rev, "the index"), err),
			"correct it through a plan", "owner")
	}
	return pins, nil
}

// FetchedGlobs match the files of each skill the lock at rev records, as readLock reads rev: no formatter, linter
// or count reads them (specs/skills.md F25).
func FetchedGlobs(r *git.Repo, rev string) ([]string, error) {
	pins, err := ReadLock(r, rev)
	var globs []string
	for _, p := range pins {
		globs = append(globs, SkillsDir+p.Name+"/*")
	}
	return globs, err
}

var SkillName = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)
