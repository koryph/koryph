// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package doctor holds every check of koryph doctor, the skills' among them with the koryph skill commands, the
// user's Orca: its checks, its range file and the settings koryph setup writes, and koryph onboard, which runs
// doctor's checks.
package doctor

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/job"
	"github.com/koryph/koryph/internal/plan"
	"github.com/koryph/koryph/internal/report"
	"github.com/koryph/koryph/internal/roles"
	ksettings "github.com/koryph/koryph/internal/settings"
	"github.com/koryph/koryph/internal/setup"
)

// finding is a failure of one of doctor's own checks: why, then what to do next and who does it.
func finding(why, next, who string) error { return report.Failure{Why: why, Next: next, Who: who} }

// skipped ends a check as skip with its text, which is not a finding.
type skipped string

func (s skipped) Error() string { return string(s) }

// warned ends a check as warn with its text, which is not a finding.
type warned string

func (w warned) Error() string { return string(w) }

// check is one of doctor's checks: its name, and its run, which returns its line or why it did not pass.
type check struct {
	name string
	run  func() (string, error)
}

func tool(name string) check {
	return check{"tool:" + name, func() (string, error) {
		if _, err := exec.LookPath(name); err != nil {
			return "", finding(name+" is not on PATH", "enter the dev shell", "you")
		}
		return "", nil
	}}
}

// doctor is what every check reads.
type doctor struct {
	r      *git.Repo
	o      report.IO
	assets fs.FS
	stamp  string
	// When koryph.toml does not load, that is the config check's finding and the zero config stands in: nothing
	// skipped, no step delegated.
	c       ksettings.Config
	loadErr error
	// Settings of the user's that do not load fail the harnesses and review checks, and the zero settings stand in.
	u       roles.Settings
	userErr error
}

// Run prints one status line per check of the installation, then the verdict, and returns the exit status. user is the
// user's settings directory and record looks their system record up.
func Run(r *git.Repo, o report.IO, assets fs.FS, stamp, user string, record func() (*user.User, error)) int {
	d := &doctor{r: r, o: o, assets: assets, stamp: stamp}
	// Loaded before the checks so [[doctor.skip]] covers each.
	d.c, d.loadErr = ksettings.Load(r)
	d.u, d.userErr = roles.UserSettings(user, assets)
	checks := []check{
		{"version", d.version},
		{"hooks", d.hooks},
		{"main", d.mainBranch},
		tool("git"), tool("gitleaks"), tool("ssh-keygen"),
		{"config", d.config},
		{"size", d.size},
		{"trust", d.trust},
		{"plan", d.planBranch},
		{"primary", d.primary},
		{"skills", func() (string, error) { return checkSkills(r, d.c) }},
		{"plan-skills", d.planSkills},
		{"guides", d.guides},
		{"pointer", d.pointer},
		{"steering", d.steering},
		{"harnesses", d.harnesses},
	}
	checks = append(checks, d.instructions()...)
	checks = append(checks, actions(r, record)...)
	if slices.Contains(d.u.Harnesses, "claude") {
		checks = append(checks, check{"harness:claude", d.claude})
	}
	if d.u.Orca.Enabled {
		checks = append(checks, orcaChecks(r, d.u)...)
	}
	checks = append(checks, check{"review", d.review}, check{"signing-key", d.signingKey})
	findings := 0
	for _, ch := range checks {
		if i := slices.IndexFunc(
			d.c.Doctor.Skip,
			func(s ksettings.Skip) bool { return s.Check == ch.name && s.Reason != "" },
		); i >= 0 {
			say(o, "skip  ", ch.name, d.c.Doctor.Skip[i].Reason)
		} else if !runCheck(
			o,
			ch,
		) {
			findings++
		}
	}
	if findings > 0 {
		fmt.Fprintf(o.Out, "installation BROKEN: %d findings\n", findings)
		return 1
	}
	fmt.Fprintln(o.Out, "installation OK: a refusal is policy, not breakage")
	return 0
}

// version is .koryph/'s stamp, which must be this koryph's, with its files unchanged.
func (d *doctor) version() (string, error) {
	version, _ := os.ReadFile(filepath.Join(d.r.Top, ".koryph/VERSION"))
	if p := setup.Drift(d.assets, d.stamp, filepath.Join(d.r.Top, ".koryph")); p != "" {
		next, who := "enter the dev shell (koryph enter)", "you"
		tracked, _, err := d.r.Run("ls-files", "--", ".koryph")
		if err != nil {
			return "", err
		}
		if tracked != "" {
			next, who = "remove the tracked files under .koryph/ from the repository through a plan first", "owner"
		}
		why := ".koryph/" + p + " differs from this koryph's embedded files"
		if string(version) != d.stamp+"\n" {
			why = fmt.Sprintf(".koryph/VERSION says .koryph/ was written by %s, not by this koryph (%s)",
				cmp.Or(strings.TrimSpace(string(version)), "nothing"), d.stamp)
		}
		return "", finding(why, next, who)
	}
	return d.stamp, nil
}

// hooks checks that the hooks are enabled in this clone.
func (d *doctor) hooks() (string, error) {
	dir, err := d.r.CommonDir("hooks")
	if err != nil {
		return "", err
	}
	installed, err := setup.HooksInstalled(d.r, dir)
	if err != nil {
		return "", err
	}
	if !installed {
		return "", finding("the hooks are not enabled in this clone", "koryph setup", "owner")
	}
	return "", nil
}

// mainBranch is the main branch and where its name came from.
func (d *doctor) mainBranch() (string, error) {
	name := d.r.Main
	return name + " (" + d.r.MainFrom + ")", nil
}

// config is koryph.toml's autonomy, with a warning for each [[skill.allow]] entry without a reason.
func (d *doctor) config() (string, error) {
	// A failure to load is the owner's to correct; a refusal is shown as it is.
	var failure report.Failure
	if errors.As(d.loadErr, &failure) {
		return "", finding(
			strings.TrimSuffix(failure.Error(), ". Next: koryph doctor"),
			"ask the owner to correct koryph.toml on "+d.r.Main,
			"owner",
		)
	} else if d.loadErr != nil {
		return "", d.loadErr
	}
	line := fmt.Sprintf(
		"autonomy approve=%s merge=%s push=%s",
		d.c.Autonomy["approve"],
		d.c.Autonomy["merge"],
		d.c.Autonomy["push"],
	)
	var unreasoned []string
	for _, a := range d.c.Skill.Allow {
		if a.Reason == "" {
			unreasoned = append(unreasoned, a.Name)
		}
	}
	if unreasoned != nil {
		return "", warned(line + "; [[skill.allow]] entries without a reason: " + strings.Join(unreasoned, ", "))
	}
	return line, nil
}

// size is the product lines HEAD holds, warned over refinement.ceiling.
func (d *doctor) size() (string, error) {
	if d.loadErr != nil {
		return "", skipped("koryph.toml did not load, so no total is counted")
	}
	total, err := plan.Total(d.r, d.c, "HEAD")
	if err != nil {
		return "", err
	}
	n := total.Product
	if d.c.Refinement.Ceiling > 0 && n > d.c.Refinement.Ceiling {
		return "", warned(fmt.Sprintf("HEAD holds %d product lines, over refinement.ceiling: %d", n, d.c.Refinement.Ceiling))
	}
	return fmt.Sprintf("HEAD holds %d product lines", n), nil
}

// trust checks that the trust lists on main read and that the author is trusted.
func (d *doctor) trust() (string, error) {
	var bad []string
	for _, f := range []string{"trust/approvers", "trust/authors", "trust/delegates"} {
		text, ok, err := d.r.OnMain(f)
		if err != nil {
			return "", err
		}
		if !ok && f != "trust/delegates" {
			return "", finding(
				"there is no "+f+" on "+d.r.Main,
				"the owner commits "+f+" on "+d.r.Main+" in a clone where koryph setup has not yet run",
				"owner",
			)
		}
		for n, line := range strings.Split(text, "\n") {
			fields := strings.Fields(line)
			if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
				continue
			}
			// ssh-keygen reads only the entries naming the principal it is asked about, so each line is asked about its own.
			principal, _, _ := strings.Cut(fields[0], ",")
			cmd := exec.Command("ssh-keygen", "-Y", "match-principals", "-I", principal, "-f", "/dev/stdin")
			if cmd.Stdin = strings.NewReader(line + "\n"); d.o.Run(cmd) != nil {
				bad = append(bad, fmt.Sprintf("%s line %d", f, n+1))
			}
		}
	}
	if bad != nil {
		return "", finding(
			"unreadable entries on "+d.r.Main+": "+strings.Join(bad, ", "),
			"ask the owner to correct them",
			"owner",
		)
	}
	author, err := d.r.IdentAuthor()
	if err != nil {
		return "", err
	}
	return "", plan.RequireAuthor(d.r, author)
}

// planBranch checks that the plan of the plan/<slug> branch checked out is approved.
func (d *doctor) planBranch() (string, error) {
	b, err := d.r.Branch()
	if err != nil {
		return "", err
	}
	slug, ok := strings.CutPrefix(b, "plan/")
	if !ok {
		return "not on a plan/<slug> branch", nil
	}
	_, err = plan.Approved(d.r, slug, d.c)
	return "", err
}

// primary checks that the primary checkout is on the main branch with nothing uncommitted.
func (d *doctor) primary() (string, error) {
	path, first, err := primaryCheckout(d.r)
	if err != nil {
		return "", err
	}
	b := "(detached)"
	if m := regexp.MustCompile(`(?m)^branch refs/heads/(.*)$`).FindStringSubmatch(first); m != nil {
		b = m[1]
	}
	if b != d.r.Main {
		return "", finding(
			"the primary checkout "+path+" is on '"+b+"', not "+d.r.Main,
			"switch it back (git -C "+path+" switch "+d.r.Main+")",
			"you",
		)
	}
	// --no-optional-locks: status must not refresh the index, since doctor only reads.
	status, err := d.r.Must("-C", path, "--no-optional-locks", "status", "--porcelain")
	if err != nil {
		return "", err
	}
	if changed := strings.TrimRight(status, "\n"); changed != "" {
		return "", finding("the primary checkout "+path+" has uncommitted changes in "+
			strings.ReplaceAll(regexp.MustCompile(`(?m)^.. `).ReplaceAllString(changed, ""), "\n", ", "),
			"commit, stash or remove them there", "you")
	}
	return "", nil
}

// planSkills names the skills each plan on main that is not done names wrongly.
func (d *doctor) planSkills() (string, error) {
	if d.loadErr != nil {
		return "", skipped("koryph.toml did not load, so no plan's skills are read")
	}
	if d.r.MainID == "" {
		return "", nil
	}
	slugs, err := plan.Slugs(d.r)
	if err != nil {
		return "", err
	}
	var wrong []string
	for _, slug := range slugs {
		text, _, err := d.r.OnMain("plans/" + slug + ".md")
		if err != nil {
			return "", err
		}
		// A plan that does not parse is named, since its skills cannot be read.
		if p, err := plan.Parse(d.r, slug, text, true); err != nil {
			wrong = append(wrong, err.Error())
		} else if p.Status != "done" {
			wrong = append(wrong, roles.SkillsWrong(d.r.Top, slug, p)...)
		}
	}
	if wrong != nil {
		return "", finding(
			strings.Join(wrong, "; "),
			"correct skills: in the plan on "+d.r.Main+", or install the skill through a plan",
			"owner",
		)
	}
	return "", nil
}

// guides is the guides [guides] turns off, each of which must be installed, with a warning for each declared version
// that koryph cannot read or no version page lists.
func (d *doctor) guides() (string, error) {
	if d.loadErr != nil {
		return "", skipped("koryph.toml did not load, so [guides] is not read")
	}
	guides, err := roles.InstalledGuides(d.assets)
	if err != nil {
		return "", err
	}
	var names, unknown []string
	for _, g := range guides {
		names = append(names, g.Name)
	}
	for _, off := range d.c.Guides.Off {
		if !slices.Contains(names, off) {
			unknown = append(unknown, "[guides] off in koryph.toml on "+d.r.Main+" names "+off+
				", which is no installed guide")
		}
	}
	if unknown != nil {
		return "", finding(
			strings.Join(unknown, "; ")+"; the guides are "+strings.Join(names, ", "),
			"ask the owner to correct koryph.toml on "+d.r.Main,
			"owner",
		)
	}
	line := "none off"
	if len(d.c.Guides.Off) > 0 {
		line = "off: " + strings.Join(d.c.Guides.Off, ", ")
	}
	// A major no version page lists, or a declaration koryph cannot read, is worth knowing and breaks nothing.
	gaps, err := roles.VersionGaps(d.r, d.assets, d.c.Guides.Off)
	if err != nil {
		return "", err
	}
	if gaps != nil {
		return "", warned(line + "\n" + strings.Join(gaps, "\n"))
	}
	return line, nil
}

// pointer checks that AGENTS.md points at .koryph/AGENTS.md.
func (d *doctor) pointer() (string, error) {
	if b, _ := os.ReadFile(filepath.Join(d.r.Top, "AGENTS.md")); !strings.Contains(string(b), ".koryph/AGENTS.md") {
		return "", finding("AGENTS.md does not point at .koryph/AGENTS.md", "add the pointer line", "you")
	}
	return "", nil
}

// steering warns of each steering section that specs/project.md on main lacks or leaves empty, and of each line not
// yet confirmed. It only warns, since nothing but the steward waits on the steering.
func (d *doctor) steering() (string, error) {
	text, _, err := d.r.OnMain("specs/project.md")
	if err != nil {
		return "", warned(report.Why(err))
	}
	lines := strings.Split(text, "\n")
	var open []string
	for _, heading := range []string{"## Objectives", "## Users and markets", "## Team", "## Constraints"} {
		at := slices.IndexFunc(lines, func(l string) bool { return strings.TrimSpace(l) == heading })
		if at < 0 {
			open = append(open, heading+" is missing")
		} else if !sectionHasText(lines[at+1:]) {
			open = append(open, heading+" is empty")
		}
	}
	for n, line := range lines {
		if strings.Contains(line, "(unconfirmed)") {
			open = append(open, fmt.Sprintf("line %d is (unconfirmed)", n+1))
		}
	}
	if open != nil {
		return "", warned("the steering in specs/project.md on " + d.r.Main + " is not approved: " +
			strings.Join(open, ", ") + ". Next: koryph role onboarder (owner)")
	}
	return "", nil
}

// sectionHasText is whether lines hold text before the next # or ## heading.
func sectionHasText(lines []string) bool {
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## ") {
			return false
		}
		if line != "" {
			return true
		}
	}
	return false
}

// harnesses is the user's known harnesses, with the warnings of their settings.
func (d *doctor) harnesses() (string, error) {
	if d.userErr != nil {
		return "", d.userErr
	}
	line := strings.Join(append([]string{strings.Join(d.u.Harnesses, ", ")}, d.u.Warnings...), "\n")
	if len(d.u.Harnesses) == 0 {
		return "", skipped("the user lists no known harness in " + d.u.File + ", so no harness check runs" + line)
	}
	return line, nil
}

// instructions are the instructions checks: a line for each project page added or replaced, and the failure of
// [instructions] or of the pages that cannot be read.
func (d *doctor) instructions() []check {
	var checks []check
	src, err := roles.ProjectPages(d.r, d.c, d.assets)
	if err != nil {
		checks = append(checks, check{"instructions", func() (string, error) { return "", err }})
	}
	for _, line := range src.Listed {
		checks = append(checks, check{"instructions", func() (string, error) { return line, nil }})
	}
	if src.Wrong != nil {
		checks = append(checks, check{"instructions", func() (string, error) { return "", src.Require(d.r) }})
	}
	return checks
}

// actions are the checks of the pushed main branch's actions: each one's files, and for one the user allows in this
// clone, whose home record gives, all it needs to run.
func actions(r *git.Repo, record func() (*user.User, error)) []check {
	at, defined, err := job.Pushed(r)
	if err != nil {
		return []check{{"actions", func() (string, error) { return "", err }}}
	}
	credentials := sync.OnceValues(func() (job.Credentials, error) {
		u, err := record()
		if err != nil {
			return job.Credentials{}, err
		}
		return job.ReadCredentials(u.HomeDir)
	})
	var checks []check
	for _, name := range slices.Sorted(maps.Keys(defined)) {
		checks = append(checks, check{"action:" + name, func() (string, error) {
			if err := job.RequireFiles(at, name, defined[name]); err != nil {
				return "", err
			}
			c, err := credentials()
			if err != nil {
				return "", err
			}
			allowed, err := c.Configured(r.Common, name, defined[name])
			if err == nil && !allowed {
				return "", skipped("the user does not allow it in this clone")
			}
			return "configured", err
		}})
	}
	return checks
}

// claude checks .claude/settings.json against the baseline rules, each unless delegated or waived with a reason.
func (d *doctor) claude() (string, error) {
	var base, have struct {
		Permissions                struct{ Ask, Deny []string }
		DisableSkillShellExecution bool
	}
	settings, _ := fs.ReadFile(d.assets, "harness/claude/settings.json")
	_ = json.Unmarshal(settings, &base)
	local, err := os.ReadFile(filepath.Join(d.r.Top, ".claude/settings.json"))
	if err == nil && json.Unmarshal(local, &have) != nil {
		return "", finding(".claude/settings.json is not JSON", "correct .claude/settings.json", "you")
	}
	var unwaived, waived []string
	for _, w := range d.c.Harness.Waive {
		if w.Harness == "claude" && w.Reason == "" {
			unwaived = append(unwaived, "waiver of "+w.Rule+" has no reason")
		}
	}
	// waive reports whether a waiver with a reason names rule, and records it.
	waive := func(rule string) bool {
		i := slices.IndexFunc(
			d.c.Harness.Waive,
			func(w ksettings.Waiver) bool { return w.Harness == "claude" && w.Rule == rule && w.Reason != "" },
		)
		if i >= 0 {
			waived = append(waived, rule+": "+d.c.Harness.Waive[i].Reason)
		}
		return i >= 0
	}
	missing := map[string]int{}
	for _, kind := range []string{"ask", "deny"} {
		rules, present := base.Permissions.Deny, have.Permissions.Deny
		if kind == "ask" {
			rules, present = base.Permissions.Ask, slices.Concat(have.Permissions.Ask, present)
		}
		for _, rule := range rules {
			// A step delegated in [autonomy] may run its koryph command and make target, so their rules are not required.
			cmd, step, _ := strings.Cut(strings.TrimSuffix(strings.TrimSuffix(rule, ")"), " *"), " ")
			if step == "rebase" { // koryph rebase follows the merge
				step = "merge"
			}
			mine := cmd == "Bash(koryph" || cmd == "Bash(make"
			if slices.Contains(present, rule) ||
				mine && d.c.Autonomy[step] == "delegate" {
				continue
			}
			if !waive(rule) {
				// Above the check's line, one per line: a missing baseline can be dozens of rules.
				fmt.Fprintln(d.o.Out, "      "+kind+" "+rule)
				missing[kind]++
			}
		}
	}
	if len(missing) > 0 {
		unwaived = append(unwaived, fmt.Sprintf(
			".claude/settings.json lacks baseline rules listed above: ask %d, deny %d", missing["ask"], missing["deny"]))
	}
	// Without it Claude Code runs a skill's inline shell.
	if !have.DisableSkillShellExecution && !waive("disableSkillShellExecution") {
		unwaived = append(unwaived, ".claude/settings.json does not set disableSkillShellExecution to true")
	}
	if unwaived != nil {
		return "", finding(
			strings.Join(unwaived, ";"),
			"add the rules to .claude/settings.json, or ask the owner to waive them in koryph.toml with a reason",
			"you",
		)
	}
	if waived != nil {
		return "", skipped(strings.Join(waived, ";"))
	}
	return "", nil
}

// review checks that the user's harnesses reach the review's independence.
func (d *doctor) review() (string, error) {
	if d.userErr != nil {
		return "", d.userErr
	}
	return roles.RequireIndependence(d.r, "the review", d.c, d.u)
}

// signingKey checks that git has a key to sign with.
func (d *doctor) signingKey() (string, error) {
	_, err := d.r.SigningKey("to sign")
	return "", err
}

// primaryCheckout is the primary checkout's path and its entry in git worktree list --porcelain.
func primaryCheckout(r *git.Repo) (path, entry string, err error) {
	list, err := r.Must("worktree", "list", "--porcelain")
	if err != nil {
		return "", "", err
	}
	entry, _, _ = strings.Cut(list, "\n\n")
	path, _, _ = strings.Cut(strings.TrimPrefix(entry, "worktree "), "\n")
	return path, entry, nil
}

// say prints a check's line; a text holding line breaks stays on that one line.
func say(o report.IO, label, name, text string) {
	fmt.Fprintln(o.Out, strings.TrimSuffix(label+name+": "+strings.ReplaceAll(strings.TrimSpace(text), "\n", "; "), ": "))
}

// runCheck prints ch's line and reports whether it passed; only a refusal of the signing key is the owner's.
func runCheck(o report.IO, ch check) (passed bool) {
	// A check that crashes is that check's failure, and the checks after it still run.
	defer func() {
		if r := recover(); r != nil {
			say(o, "FAIL  ", ch.name, fmt.Sprintf("stopped unexpectedly (%v)", r))
			passed = false
		}
	}()
	line, err := ch.run()
	var skip skipped
	var warn warned
	var refusal report.Refusal
	why := ""
	if err != nil {
		why = strings.TrimSuffix(err.Error(), ". Next: koryph doctor")
	}
	switch {
	case err == nil:
		say(o, "ok    ", ch.name, line)
	case errors.As(err, &skip):
		say(o, "skip  ", ch.name, string(skip))
	case errors.As(err, &warn):
		say(o, "warn  ", ch.name, string(warn))
	case errors.As(err, &refusal) && ch.name == "signing-key":
		say(o, "owner ", ch.name, why+"; whoever approves, merges or releases needs one")
	default:
		say(o, "FAIL  ", ch.name, why)
		return false
	}
	return true
}
