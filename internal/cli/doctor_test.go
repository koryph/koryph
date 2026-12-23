// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// doctored is a clone set up and entered, whose AGENTS.md points at the installed rules.
func doctored(t *testing.T) *repo {
	c := clone(t, "main")
	c.git("koryph", "setup")
	c.git("koryph", "enter")
	c.onMain("AGENTS.md", "Read .koryph/AGENTS.md first.\n")
	return c
}

// healthy runs koryph doctor, which must give the OK verdict and exit 0, and returns its output.
func (r *repo) healthy(t *testing.T, env ...string) string {
	out := r.ok(t, append(env, "koryph", "doctor")...)
	if !strings.HasSuffix(out, "\ninstallation OK: a refusal is policy, not breakage\n") {
		t.Errorf("doctor:\n%s", out)
	}
	return out
}

// broken runs koryph doctor, which must print a FAIL line matching line, then the BROKEN verdict, and exit 1.
func (r *repo) broken(t *testing.T, line string, env ...string) string {
	out, err := r.try(append(env, "koryph", "doctor")...)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || !regexp.MustCompile(`(?m)^FAIL  `+line).MatchString(out) ||
		!regexp.MustCompile(`\ninstallation BROKEN: [0-9]+ findings\n$`).MatchString(out) {
		t.Errorf("doctor (%v), not /FAIL  %s/ and BROKEN:\n%s", err, line, out)
	}
	return out
}

func TestDoctor(t *testing.T) {
	c := doctored(t)
	snapshot := func() string {
		return c.state(".git/config", ".git/index", ".git/hooks", ".koryph") +
			c.ok(t, "--no-optional-locks", "status", "--porcelain") + c.ok(t, "for-each-ref")
	}
	// A stale index entry, which a git status that may take locks would refresh.
	_ = os.Chtimes(filepath.Join(c.dir, "Makefile"), time.Unix(1e9, 0), time.Unix(1e9, 0))
	before := snapshot()
	var out string
	t.Run("a healthy clone gives the OK verdict and exit 0", func(t *testing.T) {
		if out = c.healthy(
			t,
		); !strings.HasPrefix(out, "ok    version: 1.2.3 abc1234\n") ||
			!strings.Contains(out, "\nok    main: main (origin/HEAD)\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})
	t.Run("a missing signing key is the owner's line, not a failure", func(t *testing.T) {
		if !strings.Contains(out, "\nowner signing-key: refused to sign: there is no readable signing key") {
			t.Errorf("doctor:\n%s", out)
		}
	})
	t.Run("doctor changed no file, index, ref or git config", func(t *testing.T) {
		if after := snapshot(); after != before {
			t.Errorf("before:\n%s\nafter:\n%s", before, after)
		}
	})
	// Each row's clone is its own when the row changes it; the rows that only set the environment share c.
	// bin holds git and ssh-keygen but no gitleaks.
	bin := t.TempDir()
	for _, p := range []string{"git", "ssh-keygen"} {
		target, _ := exec.LookPath(p)
		_ = os.Symlink(target, filepath.Join(bin, p))
	}
	rules := c.read(".koryph/AGENTS.md")
	// restored is the version rows' after-check: the next entry restores .koryph/.
	restored := func(t *testing.T, c *repo, _ string) {
		c.ok(t, "koryph", "enter")
		c.healthy(t)
		if c.read(".koryph/AGENTS.md") != rules || c.read(".koryph/roles/implementer.md") == "" ||
			c.read(".koryph/roles/stray.md") != "" {
			t.Errorf(".koryph/:\n%s", c.state(".koryph"))
		}
	}
	for _, row := range []struct {
		name string
		// arrange gives the clone doctor runs in and the environment it runs with.
		arrange func(t *testing.T) (*repo, []string)
		line    string
		// then holds what the row checks after the FAIL line, if anything.
		then func(t *testing.T, c *repo, out string)
	}{
		{
			name: "a hook that is not executable",
			arrange: func(t *testing.T) (*repo, []string) {
				c := doctored(t)
				_ = os.Chmod(filepath.Join(c.dir, ".git/hooks/pre-push"), 0o644)
				return c, nil
			},
			line: "hooks: the hooks are not enabled in this clone",
		},
		{
			name:    "a tool missing from PATH",
			arrange: func(t *testing.T) (*repo, []string) { return c, []string{"PATH=" + bin} },
			line:    "tool:gitleaks: gitleaks is not on PATH",
		},
		{
			name: "uncommitted changes in the primary checkout",
			arrange: func(t *testing.T) (*repo, []string) {
				c := doctored(t)
				c.write("Makefile", "all:\n#\n")
				return c, nil
			},
			line: "primary: the primary checkout .* has uncommitted changes in Makefile",
		},
		{
			name: "an author in neither trust list is told to set user.email or be added through a plan",
			arrange: func(t *testing.T) (*repo, []string) {
				return c, []string{"GIT_AUTHOR_EMAIL=nobody@example.com"}
			},
			line: `trust: refused the commit: author nobody@example\.com is not in trust/approvers or trust/authors\. ` +
				`Next: set this clone's user\.email to an address trust/approvers or trust/authors lists, or add ` +
				`nobody@example\.com to trust/authors through a plan \(owner\)$`,
		},
		{
			name: "a check that crashes is a FAIL",
			arrange: func(t *testing.T) (*repo, []string) {
				crash := t.TempDir()
				git, _ := exec.LookPath("git")
				_ = os.WriteFile(
					filepath.Join(crash, "git"),
					[]byte("#!/bin/sh\ncase \" $* \" in *\" worktree \"*) exit 139;; esac\nexec "+git+" \"$@\"\n"),
					0o755,
				)
				return c, []string{"PATH=" + crash + string(os.PathListSeparator) + os.Getenv("PATH")}
			},
			line: "primary: git worktree failed with exit status 139$",
			then: func(t *testing.T, _ *repo, out string) {
				t.Run("and the checks after it still run", func(t *testing.T) {
					if !regexp.MustCompile(`\nok    pointer\nwarn  steering: .*\n` +
						`skip  harnesses: the user lists no known harness in `).
						MatchString(out) {
						t.Errorf("doctor:\n%s", out)
					}
				})
			},
		},
		{
			name: "a file under .koryph/ edited by hand fails the version check, and the next entry restores it",
			arrange: func(t *testing.T) (*repo, []string) {
				c := doctored(t)
				c.write(".koryph/AGENTS.md", "changed\n")
				return c, nil
			},
			line: `version: \.koryph/AGENTS\.md differs from this koryph's embedded files\. ` +
				`Next: enter the dev shell \(koryph enter\) \(you\)$`,
			then: restored,
		},
		{
			name: "a file under .koryph/ deleted by hand fails the version check, and the next entry restores it",
			arrange: func(t *testing.T) (*repo, []string) {
				c := doctored(t)
				_ = os.Remove(filepath.Join(c.dir, ".koryph/roles/implementer.md"))
				return c, nil
			},
			line: `version: \.koryph/roles/implementer\.md differs from this koryph's embedded files\. ` +
				`Next: enter the dev shell \(koryph enter\) \(you\)$`,
			then: restored,
		},
		{
			name: "a file under .koryph/ added by hand fails the version check, and the next entry restores it",
			arrange: func(t *testing.T) (*repo, []string) {
				c := doctored(t)
				c.write(".koryph/roles/stray.md", "changed\n")
				return c, nil
			},
			line: `version: \.koryph/roles/stray\.md differs from this koryph's embedded files\. ` +
				`Next: enter the dev shell \(koryph enter\) \(you\)$`,
			then: restored,
		},
		{
			name: "a .koryph/ another version wrote fails the version check",
			arrange: func(t *testing.T) (*repo, []string) {
				c := doctored(t)
				c.write(".koryph/VERSION", "0.3.0 0123abc\n")
				return c, nil
			},
			line: `version: \.koryph/VERSION says \.koryph/ was written by 0\.3\.0 0123abc, not by this koryph ` +
				`\(1\.2\.3 abc1234\)\. Next: enter the dev shell \(koryph enter\) \(you\)$`,
		},
		{
			name: "doctor fails when AGENTS.md no longer pulls in the installed files",
			arrange: func(t *testing.T) (*repo, []string) {
				c := doctored(t)
				c.onMain("AGENTS.md", "")
				return c, nil
			},
			line: `pointer: AGENTS\.md does not point at \.koryph/AGENTS\.md\. Next: add the pointer line \(you\)$`,
		},
		{
			name: "an unreadable trust list on main",
			arrange: func(t *testing.T) (*repo, []string) {
				c := doctored(t)
				c.onMain("trust/authors", c.read("trust/authors")+"not a key\n")
				return c, nil
			},
			line: `trust: unreadable entries on main: trust/authors line 3\. Next: ask the owner to correct them \(owner\)$`,
		},
		{
			name: "a plan that is not approved",
			arrange: func(t *testing.T) (*repo, []string) {
				c := doctored(t)
				c.plan("q", "draft", false)
				c.git("switch", "-q", "-c", "plan/q")
				return c, nil
			},
			line: `plan: refused work on plan/q: plans/q\.md on main has status 'draft', not 'approved'\. ` +
				`Next: koryph approve q \(owner\)$`,
		},
		{
			name: "outside a repository the checks fail rather than crash",
			arrange: func(t *testing.T) (*repo, []string) {
				out := &repo{t, t.TempDir()}
				return out, []string{"GIT_CEILING_DIRECTORIES=" + filepath.Dir(out.dir)}
			},
			line: "hooks: ",
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			c, env := row.arrange(t)
			out := c.broken(t, row.line, env...)
			if row.then != nil {
				row.then(t, c, out)
			}
		})
	}

	c = doctored(t)
	for _, row := range []struct{ name, toml, line string }{
		{
			"a koryph.toml that does not parse says what to do",
			"[commit\n",
			`config: koryph\.toml on main does not parse\. Next: ask the owner to correct koryph\.toml on main \(owner\)$`,
		},
		{
			"an unknown key in koryph.toml on main",
			"[commit]\ntypo = 1\n[autonomy]\nrebase = \"owner\"\n",
			`config: refused to use koryph\.toml: unknown key autonomy\.rebase, unknown key commit\.typo\. Next: ask the owner`,
		},
		{
			"a fix_cycles of 0 is refused, naming the key",
			"[refinement]\nfix_cycles = 0\n",
			`config: refused to use koryph\.toml: refinement\.fix_cycles on main must be above 0\.`,
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			c.onMain("koryph.toml", row.toml)
			c.broken(t, row.line)
		})
	}
	c.onMain(
		"koryph.toml",
		"[[doctor.skip]]\ncheck = \"tool:gitleaks\"\nreason = \"no scans\\nhere\"\n[[doctor.skip]]\ncheck = \"pointer\"\n",
	)
	t.Run("a skip with a reason turns the check into skip", func(t *testing.T) {
		if out := c.healthy(
			t,
			"PATH="+bin,
		); !strings.Contains(out, "\nskip  tool:gitleaks: no scans; here\n") ||
			!strings.Contains(out, "\nok    pointer\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})
}

func TestHarness(t *testing.T) {
	c, env := roled(t, "harnesses = [\"claude\"]\n")
	c.ok(t, append(env, "koryph", "enter")...)
	t.Run("a project with every baseline rule passes", func(t *testing.T) {
		if out := c.healthy(t, env...); !strings.Contains(out, "\nok    harnesses: claude\nok    harness:claude\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})
	var base struct{ Permissions struct{ Ask, Deny []string } }
	_ = json.Unmarshal([]byte(c.read(".claude/settings.json")), &base)
	without := func(rules []string, drop ...string) []string {
		return slices.DeleteFunc(slices.Clone(rules), func(r string) bool { return slices.Contains(drop, r) })
	}
	settings := func(ask, deny []string) {
		b, _ := json.MarshalIndent(map[string]any{
			"disableSkillShellExecution": true,
			"permissions":                map[string][]string{"ask": ask, "deny": deny},
		}, "", "  ")
		c.onMain(".claude/settings.json", string(b))
	}
	full := c.read(".claude/settings.json")
	// lacks runs doctor, which must list each rule above harness:claude's FAIL line, which gives the counts.
	lacks := func(t *testing.T, counts string, rules ...string) {
		out := c.broken(
			t,
			`harness:claude: \.claude/settings\.json lacks baseline rules listed above: `+counts+`\. Next: add the rules`,
			env...,
		)
		if want := "\n      " + strings.Join(rules, "\n      ") + "\nFAIL  harness:claude: "; !strings.Contains(out, want) {
			t.Errorf("doctor does not list %q above the FAIL line:\n%s", rules, out)
		}
	}
	for _, rule := range []string{"Bash(koryph onboard)", "Bash(koryph onboard *)", "Bash(nix run * onboard*)",
		"Bash(nix develop * koryph onboard*)"} {
		t.Run("the baseline denies "+rule+", and a project without it fails", func(t *testing.T) {
			settings(base.Permissions.Ask, without(base.Permissions.Deny, rule))
			lacks(t, "ask 0, deny 1", "deny "+rule)
		})
	}
	for _, v := range []string{"", `"disableSkillShellExecution": false,`} {
		c.onMain(".claude/settings.json", strings.Replace(full, `"disableSkillShellExecution": true,`, v, 1))
		t.Run("without disableSkillShellExecution true ("+cmp.Or(v, "absent")+")", func(t *testing.T) {
			c.broken(t, `harness:claude: \.claude/settings\.json does not set disableSkillShellExecution to true\. Next`, env...)
		})
	}
	c.onMain(
		"koryph.toml",
		"[[harness.waive]]\nharness = \"claude\"\nrule = \"disableSkillShellExecution\"\nreason = \"a skill runs shell\"\n",
	)
	t.Run("a waiver with a reason turns the missing setting into skip", func(t *testing.T) {
		if out := c.healthy(
			t,
			env...,
		); !strings.Contains(out, "\nskip  harness:claude: disableSkillShellExecution: a skill runs shell\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})
	c.onMain("koryph.toml", "")
	c.onMain(".claude/settings.json", full)
	// An ask rule moved to deny is still in place.
	settings(
		append(without(base.Permissions.Ask, "Bash(curl *)"), "Bash(git push)"),
		append(without(base.Permissions.Deny, "Bash(git push)"), "Bash(curl *)"),
	)
	t.Run("a baseline deny rule moved to ask is listed above the counts", func(t *testing.T) {
		lacks(t, "ask 0, deny 1", "deny Bash(git push)")
	})
	c.onMain(
		"koryph.toml",
		"[[harness.waive]]\nharness = \"claude\"\nrule = \"Bash(git push)\"\nreason = \"pushes by hand\"\n",
	)
	t.Run("a waiver with a reason turns it into skip", func(t *testing.T) {
		if out := c.healthy(t, env...); !strings.Contains(out, "\nskip  harness:claude: Bash(git push): pushes by hand\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})
	c.onMain("koryph.toml", "[[harness.waive]]\nharness = \"claude\"\nrule = \"Bash(git push)\"\nreason = \"\"\n")
	t.Run("a waiver without a reason", func(t *testing.T) { c.broken(t, `harness:claude: .*has no reason`, env...) })
	c.onMain("koryph.toml", "")
	settings(
		base.Permissions.Ask,
		without(
			base.Permissions.Deny,
			"Bash(koryph push)",
			"Bash(koryph push *)",
			"Bash(make push)",
			"Bash(make push *)",
			"Bash(make release)",
			"Bash(make setup *)",
		),
	)
	t.Run(
		"with push set to owner a project without the deny rules for koryph push and make push fails and names them",
		func(t *testing.T) {
			lacks(
				t,
				"ask 0, deny 6",
				"deny Bash(make setup *)",
				"deny Bash(koryph push)",
				"deny Bash(koryph push *)",
				"deny Bash(make push)",
				"deny Bash(make push *)",
				"deny Bash(make release)",
			)
		},
	)
	c.onMain("koryph.toml", "[autonomy]\npush = \"delegate\"\n")
	t.Run(
		"set to delegate it no longer requires the push rules, but still the make release and make setup rules",
		func(t *testing.T) {
			lacks(t, "ask 0, deny 2", "deny Bash(make setup *)", "deny Bash(make release)")
		},
	)
	c.onMain(
		"koryph.toml",
		"[autonomy]\napprove = \"delegate\"\nmerge = \"delegate\"\npush = \"delegate\"\n",
	)
	settings(
		base.Permissions.Ask,
		without(
			base.Permissions.Deny,
			"Bash(koryph release)",
			"Bash(koryph release *)",
			"Bash(make release)",
			"Bash(make release *)",
			"Bash(koryph host)",
			"Bash(koryph host *)",
			"Bash(make host)",
			"Bash(make host *)",
			"Bash(make setup)",
			"Bash(make setup *)",
		),
	)
	t.Run(
		"doctor fails a project whose settings lack the release, setup and host deny rules even with every step delegated",
		func(t *testing.T) {
			lacks(
				t,
				"ask 0, deny 10",
				"deny Bash(make setup)",
				"deny Bash(make setup *)",
				"deny Bash(koryph release)",
				"deny Bash(koryph release *)",
				"deny Bash(make release)",
				"deny Bash(make release *)",
				"deny Bash(koryph host)",
				"deny Bash(koryph host *)",
				"deny Bash(make host)",
				"deny Bash(make host *)",
			)
		},
	)
	rebase := []string{"Bash(koryph rebase)", "Bash(koryph rebase *)", "Bash(make rebase)", "Bash(make rebase *)"}
	c.onMain("koryph.toml", "")
	settings(base.Permissions.Ask, without(base.Permissions.Deny, rebase...))
	t.Run("with merge owner doctor requires the four rebase rules", func(t *testing.T) {
		var listed []string
		for _, rule := range rebase {
			listed = append(listed, "deny "+rule)
		}
		lacks(t, "ask 0, deny 4", listed...)
	})
	c.onMain("koryph.toml", "[autonomy]\nmerge = \"delegate\"\n")
	t.Run("with merge delegated the rebase rules are not required", func(t *testing.T) {
		for _, rule := range rebase {
			if !slices.Contains(base.Permissions.Deny, rule) {
				t.Fatalf("the baseline lacks %s", rule)
			}
		}
		c.healthy(t, env...)
	})
}

// The steering is read from main, and its line is the only one that changes with it.
func TestDoctorSteering(t *testing.T) {
	const next = ". Next: koryph role onboarder (owner)\n"
	const unapproved = "\nwarn  steering: the steering in specs/project.md on main is not approved: "
	section := func(heading, text string) string { return "## " + heading + "\n\n" + text + "\n\n" }
	head := "# Project\n\n" + section("Objectives", "Ship.") + section("Users and markets", "Owners.")
	full := head + section("Team", "One.") + section("Constraints", "None.") + section("Targets", "Fast.")
	c := doctored(t)
	for _, row := range []struct{ name, page, line string }{
		{"no page", "", unapproved + "## Objectives is missing, ## Users and markets is missing, ## Team is missing, " +
			"## Constraints is missing" + next},
		{"a section missing", head + section("Constraints", "None."), unapproved + "## Team is missing" + next},
		{"a section empty", head + section("Team", "") + section("Constraints", "None."),
			unapproved + "## Team is empty" + next},
		{"a section empty before an indented heading", head + "## Team\n\n  " + section("Constraints", "None."),
			unapproved + "## Team is empty" + next},
		{"a mark in a section and one in a target",
			strings.NewReplacer("One.", "One. (unconfirmed)", "Fast.", "Fast. (unconfirmed)").Replace(full),
			unapproved + "line 13 is (unconfirmed), line 21 is (unconfirmed)" + next},
		{"approved", full, "\nok    steering\n"},
	} {
		t.Run(row.name, func(t *testing.T) {
			if row.page != "" {
				c.onMain("specs/project.md", row.page)
			}
			if out := c.healthy(t); !strings.Contains(out, row.line) {
				t.Errorf("doctor does not print %q:\n%s", row.line, out)
			}
		})
	}
	t.Run("an uncommitted change changes no line", func(t *testing.T) {
		c.write("specs/project.md", "(unconfirmed)\n")
		defer c.git("checkout", "--", "specs/project.md")
		if out, _ := c.try("koryph", "doctor"); !strings.Contains(out, "\nok    steering\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})
	t.Run("a plan is approved, merged and pushed without steering", func(t *testing.T) {
		c := doctored(t)
		c.ok(t, "push", "-q", "--no-verify", "origin", "main")
		c.cleanNote()
		c.approved(t, "p", plain)
		c.startBranch("p")
		c.commit(t)
		c.git("switch", "-q", "main")
		c.ok(t, merging("p", "CONFIRM="+c.id(t, "plan/p")[:12])...)
		c.ok(t, c.pushing(t)...)
	})
}

func TestSkillAllow(t *testing.T) {
	c := doctored(t)
	c.plan("p", "draft", false)
	for _, bad := range []struct{ entry, why string }{
		{
			"[[skill.allow]]\nname = \"x\"\nmay = [\"network\"]\nreason = \"r\"\n",
			`the \[\[skill\.allow\]\] entry x in koryph\.toml on main needs may: one or more of scripts, allowed-tools, ` +
				`hooks, shell\.`,
		},
		{
			"[[skill.allow]]\nmay = [\"shell\"]\nreason = \"r\"\n",
			`the \[\[skill\.allow\]\] entry 1 in koryph\.toml on main needs a name\.`,
		},
	} {
		c.onMain("koryph.toml", bad.entry)
		t.Run("doctor refuses "+bad.entry, func(t *testing.T) {
			c.broken(t, `config: refused to use koryph\.toml: `+bad.why)
		})
		t.Run("approve refuses "+bad.entry, func(t *testing.T) {
			c.fails(t, `refused to use koryph\.toml: `+bad.why, refusal, approveAs("key", "p")...)
		})
	}
	entry := "[[skill.allow]]\nname = \"x\"\nmay = [\"shell\", \"hooks\"]\n"
	c.onMain("koryph.toml", entry)
	t.Run("an entry without a reason is reported and fails nothing", func(t *testing.T) {
		if out := c.healthy(t); !strings.Contains(out, "\nwarn  config: autonomy approve=owner merge=owner push=owner; "+
			"[[skill.allow]] entries without a reason: x\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})
	c.onMain("koryph.toml", "")
	w := &repo{t, filepath.Join(t.TempDir(), "wt")}
	c.git("worktree", "add", "-q", "--detach", w.dir)
	w.git("koryph", "enter")
	w.write("koryph.toml", entry)
	t.Run("an entry outside main is not read", func(t *testing.T) {
		if out := w.healthy(t); !strings.Contains(out, "\nok    config: autonomy approve=owner merge=owner push=owner\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})
}

// TestDoctorActions: the pushed main branch's actions, each configured, not allowed or with what it lacks; no vault's
// tool starts.
func TestDoctorActions(t *testing.T) {
	a := newActor(t)
	// Main here has none of the pushed actions.
	a.onMain("koryph.toml", strings.ReplaceAll(useActions, "[action.", "[action.unpushed-"))
	mine := a.entry(a.repo, "runner", "ref")
	for _, row := range []struct{ name, projects, line string }{
		{"configured", mine, "ok    action:pass: configured"},
		{"a file missing", mine, "FAIL  action:unlisted: .*scripts/none.sh is no regular file"},
		{"not allowed", "", "skip  action:pass: the user does not allow it in this clone"},
		{"not allowed, a file missing", "", "FAIL  action:unlisted: .*scripts/none.sh is no regular file"},
		{"a reference missing", a.entry(a.repo, "runner", ""), "FAIL  action:pass: .* has no reference for TOKEN"},
		{"a tool missing", fmt.Sprintf("[vault.absent]\nrun = [%q]\n", a.tool("absent")) + a.entry(a.repo, "absent", "ref"),
			"FAIL  action:pass: .* is no absolute path of an executable"},
	} {
		t.Run(row.name, func(t *testing.T) {
			a.vaults(row.projects)
			out, _ := a.try(a.koryph("doctor")...)
			shows(t, out, "^"+row.line)
		})
	}
	if a.got("tool") != "" {
		t.Errorf("a vault's tool started:\n%s", a.got("tool"))
	}
}

func TestDoctorSize(t *testing.T) {
	c := doctored(t)
	globs := "[refinement]\nuncounted = [\"trust/*\", \"koryph.toml\"]\ntests = [\"*_test.go\"]\ndocs = [\"*.md\"]\n"
	c.onMain("koryph.toml", globs)
	c.onMain("src/a.go", strings.Repeat("code\n", 10))
	c.onMain("src/a_test.go", strings.Repeat("test\n", 4))
	c.onMain("src/a.md", strings.Repeat("doc\n", 5))
	c.onMain("trust/notes", strings.Repeat("note\n", 6))
	c.onMain("plans/b.go", strings.Repeat("plan\n", 7))
	// Makefile's one line and src/a.go's ten: the test, doc, uncounted and plans/ files are left out.
	line := "size: HEAD holds 11 product lines"
	t.Run("doctor prints the checked-out commit's product total with no ceiling", func(t *testing.T) {
		if out := c.healthy(t); !strings.Contains(out, "\nok    "+line+"\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})
	c.onMain("koryph.toml", globs+"ceiling = 11\n")
	t.Run("and at the ceiling", func(t *testing.T) {
		if out := c.healthy(t); !strings.Contains(out, "\nok    "+line+"\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})
	c.onMain("koryph.toml", globs+"ceiling = 10\n")
	t.Run(
		"over the ceiling the line is a warn line with both numbers, the verdict OK and the exit status 0",
		func(t *testing.T) {
			if out := c.healthy(t); !strings.Contains(out, "\nwarn  "+line+", over refinement.ceiling: 10\n") {
				t.Errorf("doctor:\n%s", out)
			}
		},
	)
	c.onMain("koryph.toml", "[refinement]\nceiling = -1\n")
	t.Run("a ceiling below 0 is refused, naming the key, and the size check is skipped", func(t *testing.T) {
		out := c.broken(t, `config: refused to use koryph\.toml: refinement\.ceiling on main must be at least 0\.`)
		if !strings.Contains(out, "\nskip  size: koryph.toml did not load, so no total is counted\n") {
			t.Errorf("doctor:\n%s", out)
		}
	})
}
