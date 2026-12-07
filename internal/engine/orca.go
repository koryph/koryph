// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

//go:embed orca-versions.toml
var orcaVersions string

// orcaRange is the text that puts version beside the range the file text states, and whether version is below its
// minimum or above its maximum; with no maximum no version is above it.
func orcaRange(text, version string) (line string, low, high bool) {
	var r struct{ Minimum, Maximum string }
	_, _ = toml.Decode(text, &r)
	line = version + ", minimum " + r.Minimum
	if r.Maximum != "" {
		line += ", maximum " + r.Maximum
		high = compareVersions(version, r.Maximum) > 0
	}
	return line, compareVersions(version, r.Minimum) < 0, high
}

// orcaRepo is one repository orca repo list --json lists.
type orcaRepo struct{ ID, Path, ExternalWorktreeVisibility string }

// orcaChecks are doctor's checks of the user's Orca; file is the user's settings file, which turns them off. Orca's
// status is read here, once, so that a [[doctor.skip]] of orca skips its line and orca:clone still has the state.
func orcaChecks(file string) []check {
	var status struct {
		Result struct {
			Runtime struct{ AppVersion, State string }
		}
	}
	_, missing := exec.LookPath("orca")
	var statusErr error
	if missing == nil {
		out, err := exec.Command("orca", "status", "--json").Output()
		statusErr = cmp.Or(err, json.Unmarshal(out, &status))
	}
	runtime := status.Result.Runtime
	return []check{
		{"orca", func() string {
			if missing != nil {
				finding("orca is not on PATH", "install Orca and launch it once, or turn orca.enabled off in "+file, "you")
			}
			if statusErr != nil {
				finding("orca status --json gave no status ("+statusErr.Error()+")", "start Orca", "you")
			}
			line, low, high := orcaRange(orcaVersions, runtime.AppVersion)
			switch {
			case runtime.State != "ready":
				finding(line+": Orca's runtime is '"+runtime.State+"', not ready", "start Orca", "you")
			case !regexp.MustCompile(`^` + versionNumber + preRelease + `$`).MatchString(runtime.AppVersion):
				finding(line+": Orca's version is not a version", "install an Orca within the range", "you")
			case low:
				finding(line+": Orca is below the minimum", "install an Orca within the range", "you")
			case high:
				panic(warned(line + ": Orca is above the maximum; runtime ready"))
			}
			return line + "; runtime ready"
		}},
		{"orca:settings", func() string { return orcaSettings(file) }},
		{"orca:processes", harnessProcesses},
		{"orca:clone", func() string {
			if runtime.State != "ready" {
				panic(skipped("Orca's runtime is not ready"))
			}
			clone, _ := primaryCheckout()
			var list struct{ Result struct{ Repos []orcaRepo } }
			if out, err := exec.Command("orca", "repo", "list", "--json").Output(); err != nil ||
				json.Unmarshal(out, &list) != nil {
				panic(warned("Orca's repository list cannot be read; to list the clone: orca repo add --path " + clone +
					" --json"))
			}
			i := slices.IndexFunc(list.Result.Repos, func(r orcaRepo) bool { return r.Path == clone })
			if i < 0 {
				panic(warned("Orca does not list " + clone + "; to list it: orca repo add --path " + clone + " --json"))
			}
			if r := list.Result.Repos[i]; r.ExternalWorktreeVisibility != "show" {
				panic(warned("Orca hides the worktrees git made in " + clone + "; to show them: orca repo set --repo id:" +
					r.ID + " --external-worktree-visibility show"))
			}
			return clone + " is listed, with the worktrees git made shown"
		}},
	}
}

// orcaSettings is the line of orca:settings: the six keys of Orca's settings koryph reads, from a copy of its database.
func orcaSettings(file string) string {
	db := filepath.Join(os.Getenv("HOME"), "Library/Application Support/Orca/profiles/local-default/profile-state.db")
	dir, err := os.MkdirTemp("", "koryph-orca-")
	if err != nil {
		fail("cannot make a temporary directory: %v", err)
	}
	defer os.RemoveAll(dir)
	var copyErr error
	same := steady(func() { copyErr = copyFiles(dir, db, db+"-wal") }, db, db+"-wal")
	if copyErr != nil {
		finding("Orca's settings cannot be read ("+copyErr.Error()+")",
			"launch Orca once, or turn orca.enabled off in "+file, "you")
	}
	if !same {
		finding("Orca's settings changed during the read", "run koryph doctor again", "you")
	}
	out, err := exec.Command("sqlite3", filepath.Join(dir, filepath.Base(db)),
		"select payload from profile_state_documents where domain = 'settings'").Output()
	if err != nil {
		finding("sqlite3 cannot read a copy of "+db+" ("+err.Error()+")", "enter the dev shell, which has sqlite3", "you")
	}
	var doc map[string]any
	if json.Unmarshal(out, &doc) != nil || doc == nil {
		finding(db+" holds no settings document", "launch Orca once and open its settings", "you")
	}
	// get is the value at key, whose dots lead into objects, and whether there is one.
	get := func(key string) (v any, ok bool) {
		v = doc
		for _, k := range strings.Split(key, ".") {
			object, _ := v.(map[string]any)
			if v, ok = object[k]; !ok {
				return nil, false
			}
		}
		return v, true
	}
	var shown, bad, warnings []string
	for _, key := range []string{"agentPermissionDefault", "agentPermissionOverrides", "telemetry.optedIn",
		"automaticUpdates", "artifactSharingEnabled", "orchestrationCoordinatorApprovalsEnabled"} {
		value := "missing"
		if v, ok := get(key); ok {
			// Marshalled again, an object's keys are sorted.
			b, _ := json.Marshal(v)
			value = string(b)
		}
		shown = append(shown, key+"="+value)
	}
	line := strings.Join(shown, " ")
	def, _ := get("agentPermissionDefault")
	if _, ok := def.(string); !ok {
		bad = append(bad, "agentPermissionDefault is no string")
	} else if def == "full-access" {
		bad = append(bad, "agentPermissionDefault is full-access")
	}
	v, _ := get("agentPermissionOverrides")
	overrides, ok := v.(map[string]any)
	if !ok {
		bad = append(bad, "agentPermissionOverrides is no object")
	}
	for _, agent := range slices.Sorted(maps.Keys(overrides)) {
		if _, ok := overrides[agent].(string); !ok {
			bad = append(bad, "the override of "+agent+" is no string")
		} else if overrides[agent] == "full-access" && slices.Contains([]string{"claude", "codex", "grok"}, agent) {
			bad = append(bad, agent+" is at full-access")
		} else if overrides[agent] == "full-access" {
			warnings = append(warnings, agent+" is at full-access")
		}
	}
	for _, key := range []string{"telemetry.optedIn", "automaticUpdates", "artifactSharingEnabled"} {
		if v, _ := get(key); v == true {
			warnings = append(warnings, key+" is on")
		}
	}
	if bad != nil {
		finding(line+"; "+strings.Join(bad, "; "),
			"in Orca's settings set agent permissions to own and take claude, codex and grok off full access", "you")
	}
	if warnings != nil {
		panic(warned(line + "; " + strings.Join(warnings, "; ")))
	}
	return line
}

// steady runs step between two readings of the size and modification time of each file, a missing one included, and
// reports whether the two readings are the same.
func steady(step func(), files ...string) bool {
	read := func() (r []string) {
		for _, f := range files {
			info, err := os.Stat(f)
			if err != nil {
				r = append(r, "missing")
			} else {
				r = append(r, fmt.Sprint(info.Size(), info.ModTime().UnixNano()))
			}
		}
		return r
	}
	before := read()
	step()
	return slices.Equal(read(), before)
}

// copyFiles copies each file into dir under its own name; any file after the first may be missing.
func copyFiles(dir string, files ...string) error {
	for i, f := range files {
		b, err := os.ReadFile(f)
		if i > 0 && errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(f)), b, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// bypass is each harness's spellings of a flag that lifts its permission prompts or its sandbox; a space in one
// stands between two arguments in a row.
var bypass = map[string][]string{
	"claude": {"--dangerously-skip-permissions", "--permission-mode bypassPermissions",
		"--permission-mode=bypassPermissions"},
	"codex": {"--dangerously-bypass-approvals-and-sandbox", "--yolo", "--sandbox danger-full-access",
		"--sandbox=danger-full-access", "-s danger-full-access", "-s=danger-full-access", "-sdanger-full-access"},
	"grok": {"--always-approve", "--yolo", "--dangerously-skip-permissions", "--permission-mode bypassPermissions",
		"--permission-mode=bypassPermissions", "--sandbox off", "--sandbox=off", "--sandbox none", "--sandbox=none"},
}

// harnessProcesses is the line of orca:processes: no running harness carries one of its bypass spellings.
func harnessProcesses() string {
	out, err := exec.Command("ps", "-A", "-ww", "-o", "pid=", "-o", "args=").Output()
	if err != nil {
		finding("ps failed ("+err.Error()+")", "check that ps runs on this machine", "you")
	}
	var found []string
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		// ps gives the arguments as one line, so a spelling matches whole words in a row.
		args := " " + strings.Join(f[2:], " ") + " "
		h := filepath.Base(f[1])
		for _, s := range bypass[h] {
			if strings.Contains(args, " "+s+" ") {
				found = append(found, "process "+f[0]+" ("+h+") carries "+s)
			}
		}
	}
	if found != nil {
		finding(strings.Join(found, "; "), "stop each one and start its harness without the flag", "you")
	}
	return ""
}
