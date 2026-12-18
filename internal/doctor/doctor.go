// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package doctor holds every check of koryph doctor, the skills' among them with the koryph skill commands, and
// the user's Orca: its checks, its range file and the settings koryph setup writes.
package doctor

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/koryph/koryph/internal/git"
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

// Run prints one status line per check of the installation, then the verdict, and returns the exit status.
func Run(r *git.Repo, o report.IO, assets fs.FS, stamp, user string) int {
	// Loaded before the checks so [[doctor.skip]] covers each; when koryph.toml does not load, that
	// is the config check's finding and the zero config stands in: nothing skipped, no step delegated.
	c, loadErr := ksettings.Load(r)
	// Settings of the user's that do not load fail the harnesses and review checks, and the zero settings stand in.
	u, userErr := roles.UserSettings(user, assets)
	checks := []check{
		{"version", func() (string, error) {
			version, _ := os.ReadFile(filepath.Join(r.Top, ".koryph/VERSION"))
			if p := setup.Drift(assets, stamp, filepath.Join(r.Top, ".koryph")); p != "" {
				next, who := "enter the dev shell (koryph enter)", "you"
				tracked, _, err := r.Run("ls-files", "--", ".koryph")
				if err != nil {
					return "", err
				}
				if tracked != "" {
					next, who = "remove the tracked files under .koryph/ from the repository through a plan first", "owner"
				}
				why := ".koryph/" + p + " differs from this koryph's embedded files"
				if string(version) != stamp+"\n" {
					why = fmt.Sprintf(".koryph/VERSION says .koryph/ was written by %s, not by this koryph (%s)",
						cmp.Or(strings.TrimSpace(string(version)), "nothing"), stamp)
				}
				return "", finding(why, next, who)
			}
			return stamp, nil
		}},
		{"hooks", func() (string, error) {
			dir, err := r.CommonDir("hooks")
			if err != nil {
				return "", err
			}
			installed, err := setup.HooksInstalled(r, dir)
			if err != nil {
				return "", err
			}
			if !installed {
				return "", finding("the hooks are not enabled in this clone", "koryph setup", "owner")
			}
			return "", nil
		}},
		{"main", func() (string, error) {
			name := r.Main
			return name + " (" + r.MainFrom + ")", nil
		}},
		tool("git"), tool("gitleaks"), tool("ssh-keygen"),
		{"config", func() (string, error) {
			// A failure to load is the owner's to correct; a refusal is shown as it is.
			var failure report.Failure
			if errors.As(loadErr, &failure) {
				return "", finding(
					strings.TrimSuffix(failure.Error(), ". Next: koryph doctor"),
					"ask the owner to correct koryph.toml on "+r.Main,
					"owner",
				)
			} else if loadErr != nil {
				return "", loadErr
			}
			line := fmt.Sprintf(
				"autonomy approve=%s merge=%s push=%s",
				c.Autonomy["approve"],
				c.Autonomy["merge"],
				c.Autonomy["push"],
			)
			var unreasoned []string
			for _, a := range c.Skill.Allow {
				if a.Reason == "" {
					unreasoned = append(unreasoned, a.Name)
				}
			}
			if unreasoned != nil {
				return "", warned(line + "; [[skill.allow]] entries without a reason: " + strings.Join(unreasoned, ", "))
			}
			return line, nil
		}},
		{"size", func() (string, error) {
			if loadErr != nil {
				return "", skipped("koryph.toml did not load, so no total is counted")
			}
			total, err := plan.Total(r, c, "HEAD")
			if err != nil {
				return "", err
			}
			n := total.Product
			if c.Refinement.Ceiling > 0 && n > c.Refinement.Ceiling {
				return "", warned(fmt.Sprintf("HEAD holds %d product lines, over refinement.ceiling: %d", n, c.Refinement.Ceiling))
			}
			return fmt.Sprintf("HEAD holds %d product lines", n), nil
		}},
		{"trust", func() (string, error) {
			var bad []string
			for _, f := range []string{"trust/approvers", "trust/authors", "trust/delegates"} {
				text, ok, err := r.OnMain(f)
				if err != nil {
					return "", err
				}
				if !ok && f != "trust/delegates" {
					return "", finding(
						"there is no "+f+" on "+r.Main,
						"the owner commits "+f+" on "+r.Main+" in a clone where koryph setup has not yet run",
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
					if cmd.Stdin = strings.NewReader(line + "\n"); cmd.Run() != nil {
						bad = append(bad, fmt.Sprintf("%s line %d", f, n+1))
					}
				}
			}
			if bad != nil {
				return "", finding(
					"unreadable entries on "+r.Main+": "+strings.Join(bad, ", "),
					"ask the owner to correct them",
					"owner",
				)
			}
			author, err := r.IdentAuthor()
			if err != nil {
				return "", err
			}
			return "", plan.RequireAuthor(r, author)
		}},
		{"plan", func() (string, error) {
			b, err := r.Branch()
			if err != nil {
				return "", err
			}
			slug, ok := strings.CutPrefix(b, "plan/")
			if !ok {
				return "not on a plan/<slug> branch", nil
			}
			_, err = plan.Approved(r, slug, c)
			return "", err
		}},
		{"primary", func() (string, error) {
			path, first, err := primaryCheckout(r)
			if err != nil {
				return "", err
			}
			b := "(detached)"
			if m := regexp.MustCompile(`(?m)^branch refs/heads/(.*)$`).FindStringSubmatch(first); m != nil {
				b = m[1]
			}
			if b != r.Main {
				return "", finding(
					"the primary checkout "+path+" is on '"+b+"', not "+r.Main,
					"switch it back (git -C "+path+" switch "+r.Main+")",
					"you",
				)
			}
			// --no-optional-locks: status must not refresh the index, since doctor only reads.
			status, err := r.Must("-C", path, "--no-optional-locks", "status", "--porcelain")
			if err != nil {
				return "", err
			}
			if changed := strings.TrimRight(status, "\n"); changed != "" {
				return "", finding("the primary checkout "+path+" has uncommitted changes in "+
					strings.ReplaceAll(regexp.MustCompile(`(?m)^.. `).ReplaceAllString(changed, ""), "\n", ", "),
					"commit, stash or remove them there", "you")
			}
			return "", nil
		}},
		{"skills", func() (string, error) { return checkSkills(r, c) }},
		{"plan-skills", func() (string, error) {
			if loadErr != nil {
				return "", skipped("koryph.toml did not load, so no plan's skills are read")
			}
			if r.MainID == "" {
				return "", nil
			}
			slugs, err := plan.Slugs(r)
			if err != nil {
				return "", err
			}
			var wrong []string
			for _, slug := range slugs {
				text, _, err := r.OnMain("plans/" + slug + ".md")
				if err != nil {
					return "", err
				}
				// A plan that does not parse is named, since its skills cannot be read.
				if p, err := plan.Parse(r, slug, text, true); err != nil {
					wrong = append(wrong, err.Error())
				} else if p.Status != "done" {
					wrong = append(wrong, roles.SkillsWrong(r.Top, slug, p)...)
				}
			}
			if wrong != nil {
				return "", finding(
					strings.Join(wrong, "; "),
					"correct skills: in the plan on "+r.Main+", or install the skill through a plan",
					"owner",
				)
			}
			return "", nil
		}},
		{"guides", func() (string, error) {
			if loadErr != nil {
				return "", skipped("koryph.toml did not load, so [guides] is not read")
			}
			guides, err := roles.InstalledGuides(assets)
			if err != nil {
				return "", err
			}
			var names, unknown []string
			for _, g := range guides {
				names = append(names, g.Name)
			}
			for _, off := range c.Guides.Off {
				if !slices.Contains(names, off) {
					unknown = append(unknown, "[guides] off in koryph.toml on "+r.Main+" names "+off+
						", which is no installed guide")
				}
			}
			if unknown != nil {
				return "", finding(
					strings.Join(unknown, "; ")+"; the guides are "+strings.Join(names, ", "),
					"ask the owner to correct koryph.toml on "+r.Main,
					"owner",
				)
			}
			line := "none off"
			if len(c.Guides.Off) > 0 {
				line = "off: " + strings.Join(c.Guides.Off, ", ")
			}
			// A major no version page lists, or a declaration koryph cannot read, is worth knowing and breaks nothing.
			gaps, err := roles.VersionGaps(r, assets, c.Guides.Off)
			if err != nil {
				return "", err
			}
			if gaps != nil {
				return "", warned(line + "\n" + strings.Join(gaps, "\n"))
			}
			return line, nil
		}},
		{"pointer", func() (string, error) {
			if b, _ := os.ReadFile(filepath.Join(r.Top, "AGENTS.md")); !strings.Contains(string(b), ".koryph/AGENTS.md") {
				return "", finding("AGENTS.md does not point at .koryph/AGENTS.md", "add the pointer line", "you")
			}
			return "", nil
		}},
		{"harnesses", func() (string, error) {
			if userErr != nil {
				return "", userErr
			}
			line := strings.Join(append([]string{strings.Join(u.Harnesses, ", ")}, u.Warnings...), "\n")
			if len(u.Harnesses) == 0 {
				return "", skipped("the user lists no known harness in " + u.File + ", so no harness check runs" + line)
			}
			return line, nil
		}},
	}
	// The project's pages that cannot be read are the instructions check's failure.
	src, err := roles.ProjectPages(r, c, assets)
	if err != nil {
		checks = append(checks, check{"instructions", func() (string, error) { return "", err }})
	}
	for _, line := range src.Listed {
		checks = append(checks, check{"instructions", func() (string, error) { return line, nil }})
	}
	if src.Wrong != nil {
		checks = append(checks, check{"instructions", func() (string, error) { return "", src.Require(r) }})
	}
	if slices.Contains(u.Harnesses, "claude") {
		checks = append(checks, check{"harness:claude", func() (string, error) {
			var base, have struct {
				Permissions                struct{ Ask, Deny []string }
				DisableSkillShellExecution bool
			}
			settings, _ := fs.ReadFile(assets, "harness/claude/settings.json")
			_ = json.Unmarshal(settings, &base)
			local, err := os.ReadFile(filepath.Join(r.Top, ".claude/settings.json"))
			if err == nil && json.Unmarshal(local, &have) != nil {
				return "", finding(".claude/settings.json is not JSON", "correct .claude/settings.json", "you")
			}
			var unwaived, waived []string
			for _, w := range c.Harness.Waive {
				if w.Harness == "claude" && w.Reason == "" {
					unwaived = append(unwaived, "waiver of "+w.Rule+" has no reason")
				}
			}
			// waive reports whether a waiver with a reason names rule, and records it.
			waive := func(rule string) bool {
				i := slices.IndexFunc(
					c.Harness.Waive,
					func(w ksettings.Waiver) bool { return w.Harness == "claude" && w.Rule == rule && w.Reason != "" },
				)
				if i >= 0 {
					waived = append(waived, rule+": "+c.Harness.Waive[i].Reason)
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
					mine := cmd == "Bash(koryph" || cmd == "Bash(make"
					if slices.Contains(present, rule) ||
						mine && c.Autonomy[step] == "delegate" {
						continue
					}
					if !waive(rule) {
						// Above the check's line, one per line: a missing baseline can be dozens of rules.
						fmt.Fprintln(o.Out, "      "+kind+" "+rule)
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
		}})
	}
	if u.Orca.Enabled {
		checks = append(checks, orcaChecks(r, u)...)
	}
	checks = append(checks, check{"review", func() (string, error) {
		if userErr != nil {
			return "", userErr
		}
		return roles.RequireIndependence(r, "the review", c, u)
	}}, check{"signing-key", func() (string, error) {
		_, err := r.SigningKey("to sign")
		return "", err
	}})
	findings := 0
	for _, ch := range checks {
		if i := slices.IndexFunc(
			c.Doctor.Skip,
			func(s ksettings.Skip) bool { return s.Check == ch.name && s.Reason != "" },
		); i >= 0 {
			say(o, "skip  ", ch.name, c.Doctor.Skip[i].Reason)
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
