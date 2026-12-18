// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package doctor

import (
	"cmp"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/release"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/roles"
)

//go:embed orca-versions.toml
var orcaVersions string

// orcaRange is the text that puts version beside the minimum the file text states, and whether version is below it.
func orcaRange(text, version string) (line string, low bool) {
	var r struct{ Minimum string }
	_, _ = toml.Decode(text, &r)
	return version + ", minimum " + r.Minimum, release.CompareVersions(version, r.Minimum) < 0
}

// onOrca ends the reason of err, when it is a failure or a refusal, with Orca's version, when that is known.
func onOrca(err error, version string) error {
	if version == "" {
		return err
	}
	switch e := err.(type) {
	case report.Failure:
		e.Why += " on Orca " + version
		return e
	case report.Refusal:
		e.Why += " on Orca " + version
		return e
	}
	return err
}

// orcaRepo is one repository orca repo list --json lists.
type orcaRepo struct{ ID, Path, ExternalWorktreeVisibility string }

// orcaChecks are doctor's checks of the user's Orca, against the user's settings u, whose file turns them off. Orca's
// status is read here, once, so that a [[doctor.skip]] of orca skips its line and orca:clone still has the state.
func orcaChecks(r *git.Repo, u roles.Settings) []check {
	var status struct {
		Result struct{ Runtime orcaStatus }
	}
	_, missing := exec.LookPath("orca")
	statusErr := missing
	if missing == nil {
		var out []byte
		if out, statusErr = r.Diagnostics.Output(exec.Command("orca", "status", "--json")); statusErr == nil {
			statusErr = json.Unmarshal(out, &status)
		}
	}
	runtime := status.Result.Runtime
	ready := statusErr == nil && runtime.State == "ready"
	return []check{
		{"orca", func() (string, error) { return checkOrca(u.File, missing, statusErr, runtime) }},
		{"orca:settings", func() (string, error) {
			line, err := orcaSettings(r.Diagnostics, u.File, u.Orca.SupervisorApproves)
			return line, onOrca(err, runtime.AppVersion)
		}},
		{"orca:processes", func() (string, error) { return harnessProcesses(r.Diagnostics) }},
		{"orca:clone", func() (string, error) { return checkOrcaClone(r, ready) }},
	}
}

// orcaStatus is the runtime orca status --json describes.
type orcaStatus struct{ AppVersion, State string }

// checkOrca is the line of orca: Orca's version against the minimum, and its runtime ready; missing is why Orca is not
// on PATH, and statusErr why its status gave none. file is the user's settings, which turn the checks off.
func checkOrca(file string, missing, statusErr error, runtime orcaStatus) (string, error) {
	if missing != nil {
		return "", finding("orca is not on PATH", "install Orca and launch it once, or turn orca.enabled off in "+file,
			"you")
	}
	if statusErr != nil {
		return "", finding("orca status --json gave no status ("+statusErr.Error()+")", "start Orca", "you")
	}
	line, low := orcaRange(orcaVersions, runtime.AppVersion)
	line += "; runtime " + runtime.State
	switch {
	case runtime.State != "ready":
		return "", finding(line+": Orca's runtime is not ready", "start Orca", "you")
	case !regexp.MustCompile(`^` + release.VersionNumber + release.PreRelease + `$`).MatchString(runtime.AppVersion):
		return "", finding(line+": Orca's version is not a version", "install an Orca within the range", "you")
	case low:
		return "", finding(line+": Orca is below the minimum", "install an Orca within the range", "you")
	}
	return line, nil
}

// checkOrcaClone is the line of orca:clone: Orca lists the primary checkout and shows the worktrees git made there.
func checkOrcaClone(r *git.Repo, ready bool) (string, error) {
	if !ready {
		return "", skipped("Orca's runtime is not ready")
	}
	clone, _, err := primaryCheckout(r)
	if err != nil {
		return "", err
	}
	add := "; to list it: orca repo add --path " + clone + " --json"
	var list struct{ Result struct{ Repos []orcaRepo } }
	if out, err := r.Diagnostics.Output(exec.Command("orca", "repo", "list", "--json")); err != nil ||
		json.Unmarshal(out, &list) != nil {
		return "", warned("Orca's repository list cannot be read" + add)
	}
	i := slices.IndexFunc(list.Result.Repos, func(r orcaRepo) bool { return r.Path == clone })
	if i < 0 {
		return "", warned("Orca does not list " + clone + add)
	}
	if r := list.Result.Repos[i]; r.ExternalWorktreeVisibility != "show" {
		return "", warned("Orca hides the worktrees git made in " + clone + "; to show them: orca repo set --repo id:" +
			r.ID + " --external-worktree-visibility show")
	}
	return clone + " is listed, with the worktrees git made shown", nil
}

// orcaDocument is Orca's settings document, read from a copy of its database, with telemetry.optedIn at the top.
func orcaDocument(d report.Diagnostics, file string) (map[string]any, error) {
	db := filepath.Join(os.Getenv("HOME"), "Library/Application Support/Orca/profiles/local-default/profile-state.db")
	dir, err := os.MkdirTemp("", "koryph-orca-")
	if err != nil {
		return nil, report.Fail("cannot make a temporary directory: %v", err)
	}
	defer os.RemoveAll(dir)
	same, err := steady(func() error { return copyFiles(dir, db, db+"-wal") }, db, db+"-wal")
	if err != nil {
		return nil, finding("Orca's settings cannot be read ("+err.Error()+")",
			"launch Orca once, or turn orca.enabled off in "+file, "you")
	}
	if !same {
		return nil, finding("Orca's settings changed during the read", "run koryph doctor again", "you")
	}
	// Without -init sqlite3 first runs the user's startup file, which could write or open the original.
	out, err := d.Output(exec.Command("sqlite3", "-init", os.DevNull, filepath.Join(dir, filepath.Base(db)),
		"select payload from profile_state_documents where domain = 'settings'"))
	if err != nil {
		return nil, finding("sqlite3 cannot read a copy of "+db+" ("+err.Error()+")",
			"enter the dev shell, which has sqlite3", "you")
	}
	var doc map[string]any
	if json.Unmarshal(out, &doc) != nil || doc == nil {
		return nil, finding(db+" holds no settings document", "launch Orca once and open its settings", "you")
	}
	// Orca keeps the consent to telemetry in an object of its own; under its dotted name each key is one lookup.
	telemetry, _ := doc["telemetry"].(map[string]any)
	delete(doc, "telemetry.optedIn")
	if v, ok := telemetry["optedIn"]; ok {
		doc["telemetry.optedIn"] = v
	}
	return doc, nil
}

// orcaChoices are the agent permissions Orca offers, as far as koryph knows.
var orcaChoices = []string{"own", "ask", "accept-edits", "auto", "full-access"}

// orcaAgents name the four permissions koryph controls: the default, as "", and the overrides of three agents.
var orcaAgents = [4]string{"", "claude", "codex", "grok"}

// orcaPermissions are the permissions of orcaAgents, in its order, by the default def and the overrides, from Orca's
// runtime or its store; an agent with no override has an empty one. Its error completes "answered with".
func orcaPermissions(def any, overrides map[string]any) (permissions [4]string, err error) {
	if def == nil {
		return permissions, errors.New("no agent permissions")
	}
	if overrides == nil {
		return permissions, errors.New("no agentPermissionOverrides")
	}
	for i, agent := range orcaAgents {
		value, ok := overrides[agent]
		if agent == "" {
			value, ok = def, true
		}
		if !ok {
			continue
		}
		choice, _ := value.(string)
		if !slices.Contains(orcaChoices, choice) {
			return permissions, errors.New(cmp.Or(agent, "the default") + " at no choice koryph knows")
		}
		permissions[i] = choice
	}
	return permissions, nil
}

// orcaStored is Orca's settings document and its orcaPermissions, for setup, which refuses on any failure.
func orcaStored(d report.Diagnostics, file string) (map[string]any, [4]string, error) {
	doc, err := orcaDocument(d, file)
	if err != nil {
		return nil, [4]string{}, orcaRefused(report.Why(err))
	}
	overrides, _ := doc["agentPermissionOverrides"].(map[string]any)
	permissions, err := orcaPermissions(doc["agentPermissionDefault"], overrides)
	if err != nil {
		return nil, permissions, orcaRefused("Orca's store has " + err.Error())
	}
	return doc, permissions, nil
}

// orcaSettings is the line of orca:settings: the six keys of Orca's settings koryph reads, from a copy of its database,
// checked against approves, the user's orca.supervisor_approves.
func orcaSettings(d report.Diagnostics, file string, approves bool) (string, error) {
	doc, err := orcaDocument(d, file)
	if err != nil {
		return "", err
	}
	var shown, bad, warnings []string
	for _, key := range []string{"agentPermissionDefault", "agentPermissionOverrides", "telemetry.optedIn",
		"automaticUpdates", "artifactSharingEnabled", "orchestrationCoordinatorApprovalsEnabled"} {
		value := "missing"
		if v, ok := doc[key]; ok {
			// Marshalled again, an object's keys are sorted.
			b, _ := json.Marshal(v)
			value = string(b)
		}
		shown = append(shown, key+"="+value)
	}
	def := doc["agentPermissionDefault"]
	if _, ok := def.(string); !ok {
		bad = append(bad, "agentPermissionDefault is no string")
	} else if def == "full-access" {
		bad = append(bad, "agentPermissionDefault is full-access")
	} else if !slices.Contains(orcaChoices, def.(string)) {
		bad = append(bad, "agentPermissionDefault is no choice koryph knows")
	}
	overrides, ok := doc["agentPermissionOverrides"].(map[string]any)
	if !ok {
		bad = append(bad, "agentPermissionOverrides is no object")
	}
	for _, agent := range slices.Sorted(maps.Keys(overrides)) {
		if _, ok := overrides[agent].(string); !ok {
			bad = append(bad, "the override of "+agent+" is no string")
		} else if overrides[agent] == "full-access" && slices.Contains(orcaAgents[1:], agent) {
			bad = append(bad, agent+" is at full-access")
		} else if overrides[agent] == "full-access" {
			warnings = append(warnings, agent+" is at full-access")
		} else if slices.Contains(orcaAgents[1:], agent) && !slices.Contains(orcaChoices, overrides[agent].(string)) {
			bad = append(bad, agent+" is at no choice koryph knows")
		}
	}
	for _, key := range []string{"telemetry.optedIn", "artifactSharingEnabled"} {
		if doc[key] == true {
			warnings = append(warnings, key+" is on")
		}
	}
	var next []string
	if bad != nil {
		next = append(next, "in Orca's settings set agent permissions to own and take claude, codex and grok off full access")
	}
	// koryph never sets Orca's switch: the supervisor's page follows orca.supervisor_approves, so Orca must agree.
	if v, ok := doc["orchestrationCoordinatorApprovalsEnabled"].(bool); !ok || v != approves {
		bad = append(
			bad,
			fmt.Sprintf("orchestrationCoordinatorApprovalsEnabled differs from orca.supervisor_approves (%t)", approves),
		)
		fix := "turn " + map[bool]string{true: "on", false: "off"}[approves] +
			" Let coordinators approve worker permission prompts in Orca's settings"
		// Flipping koryph's key settles only a boolean of Orca's; a missing or other value needs Orca's switch set.
		if ok {
			fix += fmt.Sprintf(", or set orca.supervisor_approves = %t in %s", !approves, file)
		}
		next = append(next, fix)
	}
	line := strings.Join(append([]string{strings.Join(shown, " ")}, warnings...), "; ")
	if bad != nil {
		return "", finding(line+"; "+strings.Join(bad, "; "), strings.Join(next, "; "), "you")
	}
	if warnings != nil {
		return "", warned(line)
	}
	return line, nil
}

// ConfigureOrca is setup's step for a user with orca.enabled and orca.configure on: through the running Orca, as its
// settings window does, it moves each agent permission orca:settings fails on from full-access to own, one line each,
// and names Orca's approvals switch, which no runtime call sets, when it differs from orca.supervisor_approves.
func ConfigureOrca(o report.IO, u roles.Settings) error {
	if !u.Orca.Enabled || !u.Orca.Configure {
		return nil
	}
	var status struct {
		Result struct {
			Runtime struct{ AppVersion, State string }
		}
	}
	out, err := o.Output(exec.Command("orca", "status", "--json"))
	if err == nil {
		err = json.Unmarshal(out, &status)
	}
	runtime := status.Result.Runtime
	if err == nil && runtime.State != "ready" {
		err = errors.New("runtime " + runtime.State)
	}
	if err != nil {
		return unreachable(err)
	}
	if _, err := checkOrca(u.File, nil, nil, runtime); err != nil {
		return orcaRefused(report.Why(err))
	}
	return onOrca(setOrcaPermissions(o, u), runtime.AppVersion)
}

// setOrcaPermissions is ConfigureOrca on a ready Orca at the minimum or above. The settings calls are Orca's internal
// ones, so its runtime and its store must agree on the permissions before the first change and after the last.
func setOrcaPermissions(o report.IO, u roles.Settings) error {
	var rt orcaRuntime
	b, err := os.ReadFile(filepath.Join(os.Getenv("HOME"), "Library/Application Support/Orca/orca-runtime.json"))
	if err == nil {
		err = engineType(json.Unmarshal(b, &rt))
	}
	if err != nil {
		return unreachable(err)
	}
	const differ = "Orca's store and its runtime differ on the agent permissions"
	have, err := orcaLaunch(rt, "settings.getAgentLaunch", nil)
	if err != nil {
		return err
	}
	_, stored, err := orcaStored(o.Diagnostics, u.File)
	if err != nil {
		return err
	}
	if stored != have {
		return orcaRefused(differ)
	}
	for i, agent := range orcaAgents {
		key, params := "agentPermissionDefault", map[string]string{"type": "permission", "choice": "own"}
		if agent != "" {
			key, params["agent"] = "agentPermissionOverrides."+agent, agent
		}
		if have[i] != "full-access" {
			continue
		}
		got, err := orcaLaunch(rt, "settings.mutateAgentLaunch", params)
		if err != nil {
			return err
		}
		have[i] = "own"
		if got != have {
			return orcaRefused("Orca's runtime answered settings.mutateAgentLaunch with " + key +
				" not own or another permission changed")
		}
		fmt.Fprintln(o.Out, "Orca's "+key+": full-access -> own")
	}
	on := u.Orca.SupervisorApproves
	doc, stored, err := orcaStored(o.Diagnostics, u.File)
	if err != nil {
		return err
	}
	if stored != have {
		return orcaRefused(differ)
	}
	if v, ok := doc["orchestrationCoordinatorApprovalsEnabled"].(bool); !ok || v != on {
		fmt.Fprintf(
			o.Out,
			"Orca's orchestrationCoordinatorApprovalsEnabled: turn %s Let coordinators approve worker permission "+
				"prompts in Orca's settings, as orca.supervisor_approves is %t; no call of Orca's runtime sets it\n",
			map[bool]string{true: "on", false: "off"}[on],
			on,
		)
	}
	return nil
}

// unreachable refuses setup's step for Orca when its runtime cannot be reached, err saying why.
func unreachable(err error) error {
	return report.Refuse("to set Orca's settings", "Orca's runtime cannot be reached ("+err.Error()+")",
		"start Orca, then run koryph setup again", "owner")
}

// orcaRefused refuses setup's step for Orca for why, once Orca may have been reached.
func orcaRefused(why string) error {
	return report.Refuse("to set Orca's settings", why, "run koryph doctor, and set in Orca's settings what it names",
		"owner")
}

// orcaRuntime is Orca's runtime file: where it listens and its token.
type orcaRuntime struct {
	Transports []struct{ Kind, Endpoint string }
	AuthToken  string
}

// orcaLaunch calls method with params, and returns the orcaPermissions of the answer or refuses.
func orcaLaunch(rt orcaRuntime, method string, params any) ([4]string, error) {
	type launch struct {
		Settings struct {
			AgentPermission struct {
				Default   any
				Overrides map[string]any
			}
		}
	}
	var answer launch
	if err := orcaCall(rt, method, params, &answer); err != nil {
		return [4]string{}, err
	}
	p := answer.Settings.AgentPermission
	permissions, err := orcaPermissions(p.Default, p.Overrides)
	if err != nil {
		return permissions, orcaRefused("Orca's runtime answered " + method + " with " + err.Error())
	}
	return permissions, nil
}

// orcaCall sends method with params to the runtime rt, on a connection of its own, and decodes the answer's result
// into result. It refuses when the runtime cannot be reached, and when no result comes back, which leaves unknown
// whether a change was made.
func orcaCall(rt orcaRuntime, method string, params, result any) error {
	endpoint := ""
	if i := slices.IndexFunc(
		rt.Transports,
		func(t struct{ Kind, Endpoint string }) bool { return t.Kind == "unix" },
	); i >= 0 {
		endpoint = rt.Transports[i].Endpoint
	}
	conn, err := net.Dial("unix", endpoint)
	if err != nil {
		return unreachable(err)
	}
	defer conn.Close()
	id := rand.Text()
	request, _ := json.Marshal(struct {
		ID        string `json:"id"`
		AuthToken string `json:"authToken"`
		Method    string `json:"method"`
		Params    any    `json:"params,omitempty"`
	}{id, rt.AuthToken, method, params})
	answer := struct {
		ID     string
		OK     bool
		Result any
	}{Result: result}
	_, err = conn.Write(append(request, '\n'))
	if err == nil {
		err = engineType(json.NewDecoder(conn).Decode(&answer))
	}
	switch {
	case err != nil:
		return orcaRefused("Orca's runtime gave no answer to " + method + " (" + err.Error() + ")")
	case answer.ID != id:
		return orcaRefused("Orca's runtime answered " + method + " for another request")
	case !answer.OK:
		// Orca's error message is not printed, since nothing promises it leaves out what the request carried.
		return orcaRefused("Orca's runtime refused " + method)
	}
	return nil
}

// steady runs step between two readings of the size and modification time of each file, a missing one included, and
// reports whether the two readings are the same, and step's error.
func steady(step func() error, files ...string) (bool, error) {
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
	err := step()
	return slices.Equal(read(), before), err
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
func harnessProcesses(d report.Diagnostics) (string, error) {
	out, err := d.Output(exec.Command("ps", "-A", "-ww", "-o", "pid=", "-o", "args="))
	if err != nil {
		return "", finding("ps failed ("+err.Error()+")", "check that ps runs on this machine", "you")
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
		return "", finding(strings.Join(found, "; "), "stop each one and start its harness without the flag", "you")
	}
	return "", nil
}

// engineType names a type of this package in JSON's decoding error as engine's, as before the move, so the two
// refusals above keep their text (F7). Any other error, and any other type, is returned as it is.
func engineType(err error) error {
	e, ok := err.(*json.UnmarshalTypeError)
	if !ok || e.Type.PkgPath() != "github.com/koryph/koryph/internal/doctor" {
		return err
	}
	return errors.New(strings.TrimSuffix(e.Error(), e.Type.String()) + "engine." + e.Type.Name())
}
