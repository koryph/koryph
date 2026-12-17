// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package doctor holds every check of koryph doctor, the skills' among them with the koryph skill commands, and
// the user's Orca: its checks, its range file and the settings koryph setup writes.
package doctor

import (
	"cmp"
	"encoding/json"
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

// finding stops one of doctor's own checks: why, then what to do next and who does it.
func finding(why, next, who string) {
	panic(report.Stop{Msg: why + ". Next: " + next + " (" + who + ")", Status: report.Failed})
}

// skipped ends a check as skip with its text, which is not a finding.
type skipped string

// warned ends a check as warn with its text, which is not a finding.
type warned string

type check struct {
	name string
	run  func() string
}

func tool(name string) check {
	return check{"tool:" + name, func() string {
		if _, err := exec.LookPath(name); err != nil {
			finding(name+" is not on PATH", "enter the dev shell", "you")
		}
		return ""
	}}
}

// Run prints one status line per check of the installation, then the verdict, and returns the exit status.
func Run(r *git.Repo, o report.IO, assets fs.FS, stamp, user string) int {
	// Loaded before the checks so [[doctor.skip]] covers each; when koryph.toml does not load, that
	// is the config check's finding and the zero config stands in: nothing skipped, no step delegated.
	var c ksettings.Config
	var loadErr any
	func() {
		defer func() { loadErr = recover() }()
		c = ksettings.Load(r)
	}()
	var u roles.Settings
	var userErr any
	func() {
		defer func() { userErr = recover() }()
		u = roles.UserSettings(user, assets)
	}()
	checks := []check{
		{"version", func() string {
			version, _ := os.ReadFile(filepath.Join(r.Top, ".koryph/VERSION"))
			if p := setup.Drift(assets, stamp, filepath.Join(r.Top, ".koryph")); p != "" {
				next, who := "enter the dev shell (koryph enter)", "you"
				if tracked, _ := r.Run("ls-files", "--", ".koryph"); tracked != "" {
					next, who = "remove the tracked files under .koryph/ from the repository through a plan first", "owner"
				}
				why := ".koryph/" + p + " differs from this koryph's embedded files"
				if string(version) != stamp+"\n" {
					why = fmt.Sprintf(".koryph/VERSION says .koryph/ was written by %s, not by this koryph (%s)",
						cmp.Or(strings.TrimSpace(string(version)), "nothing"), stamp)
				}
				finding(why, next, who)
			}
			return stamp
		}},
		{"hooks", func() string {
			if !setup.HooksInstalled(r, r.CommonDir("hooks")) {
				finding("the hooks are not enabled in this clone", "koryph setup", "owner")
			}
			return ""
		}},
		{"main", func() string {
			name := r.Main
			return name + " (" + r.MainFrom + ")"
		}},
		tool("git"), tool("gitleaks"), tool("ssh-keygen"),
		{"config", func() string {
			if s, ok := loadErr.(report.Stop); ok && s.Status == report.Failed {
				finding(
					strings.TrimSuffix(s.Msg, ". Next: koryph doctor"),
					"ask the owner to correct koryph.toml on "+r.Main,
					"owner",
				)
			} else if loadErr != nil {
				panic(loadErr)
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
				panic(warned(line + "; [[skill.allow]] entries without a reason: " + strings.Join(unreasoned, ", ")))
			}
			return line
		}},
		{"size", func() string {
			if loadErr != nil {
				panic(skipped("koryph.toml did not load, so no total is counted"))
			}
			n := plan.Total(r, c, "HEAD").Product
			if c.Refinement.Ceiling > 0 && n > c.Refinement.Ceiling {
				panic(warned(fmt.Sprintf("HEAD holds %d product lines, over refinement.ceiling: %d", n, c.Refinement.Ceiling)))
			}
			return fmt.Sprintf("HEAD holds %d product lines", n)
		}},
		{"trust", func() string {
			var bad []string
			for _, f := range []string{"trust/approvers", "trust/authors", "trust/delegates"} {
				text, ok := r.OnMain(f)
				if !ok && f != "trust/delegates" {
					finding(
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
				finding(
					"unreadable entries on "+r.Main+": "+strings.Join(bad, ", "),
					"ask the owner to correct them",
					"owner",
				)
			}
			plan.RequireAuthor(r, r.IdentAuthor())
			return ""
		}},
		{"plan", func() string {
			slug, ok := strings.CutPrefix(r.Branch(), "plan/")
			if !ok {
				return "not on a plan/<slug> branch"
			}
			plan.Approved(r, slug, c)
			return ""
		}},
		{"primary", func() string {
			path, first := primaryCheckout(r)
			b := "(detached)"
			if m := regexp.MustCompile(`(?m)^branch refs/heads/(.*)$`).FindStringSubmatch(first); m != nil {
				b = m[1]
			}
			if b != r.Main {
				finding(
					"the primary checkout "+path+" is on '"+b+"', not "+r.Main,
					"switch it back (git -C "+path+" switch "+r.Main+")",
					"you",
				)
			}
			// --no-optional-locks: status must not refresh the index, since doctor only reads.
			if changed := strings.TrimRight(
				r.Must("-C", path, "--no-optional-locks", "status", "--porcelain"),
				"\n",
			); changed != "" {
				finding("the primary checkout "+path+" has uncommitted changes in "+
					strings.ReplaceAll(regexp.MustCompile(`(?m)^.. `).ReplaceAllString(changed, ""), "\n", ", "),
					"commit, stash or remove them there", "you")
			}
			return ""
		}},
		{"skills", func() string { return checkSkills(r, c) }},
		{"plan-skills", func() string {
			if loadErr != nil {
				panic(skipped("koryph.toml did not load, so no plan's skills are read"))
			}
			if r.MainID == "" {
				return ""
			}
			var wrong []string
			for _, slug := range plan.Slugs(r) {
				text, _ := r.OnMain("plans/" + slug + ".md")
				// A plan that does not parse is named, since its skills cannot be read.
				if p, err := plan.Parse(r, slug, text, true); err != nil {
					wrong = append(wrong, err.Error())
				} else if p.Status != "done" {
					wrong = append(wrong, roles.SkillsWrong(r.Top, slug, p)...)
				}
			}
			if wrong != nil {
				finding(
					strings.Join(wrong, "; "),
					"correct skills: in the plan on "+r.Main+", or install the skill through a plan",
					"owner",
				)
			}
			return ""
		}},
		{"guides", func() string {
			if loadErr != nil {
				panic(skipped("koryph.toml did not load, so [guides] is not read"))
			}
			var names, unknown []string
			for _, g := range roles.InstalledGuides(assets) {
				names = append(names, g.Name)
			}
			for _, off := range c.Guides.Off {
				if !slices.Contains(names, off) {
					unknown = append(unknown, "[guides] off in koryph.toml on "+r.Main+" names "+off+
						", which is no installed guide")
				}
			}
			if unknown != nil {
				finding(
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
			if gaps := roles.VersionGaps(r, assets, c.Guides.Off); gaps != nil {
				panic(warned(line + "\n" + strings.Join(gaps, "\n")))
			}
			return line
		}},
		{"pointer", func() string {
			if b, _ := os.ReadFile(filepath.Join(r.Top, "AGENTS.md")); !strings.Contains(string(b), ".koryph/AGENTS.md") {
				finding("AGENTS.md does not point at .koryph/AGENTS.md", "add the pointer line", "you")
			}
			return ""
		}},
		{"harnesses", func() string {
			if userErr != nil {
				panic(userErr)
			}
			line := strings.Join(append([]string{strings.Join(u.Harnesses, ", ")}, u.Warnings...), "\n")
			if len(u.Harnesses) == 0 {
				panic(skipped("the user lists no known harness in " + u.File + ", so no harness check runs" + line))
			}
			return line
		}},
	}
	src := roles.ProjectPages(r, c, assets)
	for _, line := range src.Listed {
		checks = append(checks, check{"instructions", func() string { return line }})
	}
	if src.Wrong != nil {
		checks = append(checks, check{"instructions", func() string { src.Require(r); return "" }})
	}
	if slices.Contains(u.Harnesses, "claude") {
		checks = append(checks, check{"harness:claude", func() string {
			var base, have struct {
				Permissions                struct{ Ask, Deny []string }
				DisableSkillShellExecution bool
			}
			settings, _ := fs.ReadFile(assets, "harness/claude/settings.json")
			_ = json.Unmarshal(settings, &base)
			local, err := os.ReadFile(filepath.Join(r.Top, ".claude/settings.json"))
			if err == nil && json.Unmarshal(local, &have) != nil {
				finding(".claude/settings.json is not JSON", "correct .claude/settings.json", "you")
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
				finding(
					strings.Join(unwaived, ";"),
					"add the rules to .claude/settings.json, or ask the owner to waive them in koryph.toml with a reason",
					"you",
				)
			}
			if waived != nil {
				panic(skipped(strings.Join(waived, ";")))
			}
			return ""
		}})
	}
	if u.Orca.Enabled {
		checks = append(checks, orcaChecks(r, u)...)
	}
	checks = append(checks, check{"review", func() string {
		if userErr != nil {
			panic(userErr)
		}
		return roles.RequireIndependence(r, "the review", c, u)
	}}, check{"signing-key", func() string { r.SigningKey("to sign"); return "" }})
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
func primaryCheckout(r *git.Repo) (path, entry string) {
	entry, _, _ = strings.Cut(r.Must("worktree", "list", "--porcelain"), "\n\n")
	path, _, _ = strings.Cut(strings.TrimPrefix(entry, "worktree "), "\n")
	return path, entry
}

// say prints a check's line; a text holding line breaks stays on that one line.
func say(o report.IO, label, name, text string) {
	fmt.Fprintln(o.Out, strings.TrimSuffix(label+name+": "+strings.ReplaceAll(strings.TrimSpace(text), "\n", "; "), ": "))
}

// runCheck prints ch's line and reports whether it passed; only a refusal of the signing key is the owner's.
func runCheck(o report.IO, ch check) (passed bool) {
	defer func() {
		r := recover()
		s, isStop := r.(report.Stop)
		why := strings.TrimSuffix(s.Msg, ". Next: koryph doctor")
		skip, isSkip := r.(skipped)
		warn, isWarn := r.(warned)
		switch {
		case r == nil:
		case isSkip:
			say(o, "skip  ", ch.name, string(skip))
			passed = true
		case isWarn:
			say(o, "warn  ", ch.name, string(warn))
			passed = true
		case s.Status == report.Refused && ch.name == "signing-key":
			say(o, "owner ", ch.name, why+"; whoever approves, merges or releases needs one")
			passed = true
		case isStop:
			say(o, "FAIL  ", ch.name, why)
		default:
			say(o, "FAIL  ", ch.name, fmt.Sprintf("stopped unexpectedly (%v)", r))
		}
	}()
	say(o, "ok    ", ch.name, ch.run())
	return true
}
