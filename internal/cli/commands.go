// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"github.com/koryph/koryph/internal/report"
)

// command is one entry of koryph's command table (F12). The list koryph prints, each command's help, the
// completion's command names and the dispatch all read it.
type command struct {
	// name is the command's word, the first argument.
	name string
	// operands are the words after the name and the flags, one string for each usage line; "" when it takes none.
	operands []string
	// summary is the command's line in the list.
	summary string
	// help is the help's lines after the usage and flag lines: the operands, the environment variables read and
	// the exit statuses.
	help string
	// raw is true when what follows the name is passed on unparsed: a hook's git arguments, a job's line.
	raw bool
	// flags are the command's flags, each spelt as the command accepts it.
	flags []option
	// run does the command's work and returns its exit status.
	run func(in invocation) int
}

// option is one flag of a command: its spelling, which is the only one accepted, and what it does.
type option struct {
	spelling, meaning string
}

// invocation is one run of command c as Command hands it over: the operands after the flags, the flags given by
// their name without dashes, and what is read once for every command.
type invocation struct {
	c                        command
	args                     []string
	flags                    map[string]bool
	o                        report.IO
	b                        Build
	dir, user, key, oversize string
}

// The sentences several helps share.
const (
	helpDebug        = "KORYPH_DEBUG, when set, records each child command on standard error: JSON for json, else text.\n"
	helpUserSettings = "XDG_CONFIG_HOME, else HOME, places the user's settings: $XDG_CONFIG_HOME/koryph, else " +
		"$HOME/.config/koryph.\n"
	helpSigningKey = "PLAN_SIGNING_KEY, when set, is the key that signs, in place of git's user.signingkey; " +
		"HOME replaces a leading ~ in either.\n"
	helpSlots = "XDG_CACHE_HOME, else HOME, places the slots' and the pool's locks: $XDG_CACHE_HOME/koryph/slots, else " +
		"$HOME/.cache/koryph/slots.\n"
	helpConfirm = "CONFIRM, the first 12 or more characters of the commit id the question names, answers it " +
		"without a terminal.\n"
	helpStatuses = "Exit status: 0; 2 for a usage error; 3 refused; 4 failed.\n"
)

// commandTable is every command koryph runs, in the order the list prints them; a function, not a variable, so
// that the help and completion entries' run may read it.
func commandTable() []command {
	return []command{
		{
			name:    "version",
			summary: "print this build's version and where it came from",
			help: "Operands are ignored.\n" + helpDebug +
				"Exit status: 0; 2 for a usage error.\n",
			run: runVersion,
		},
		{
			name:     "hook",
			operands: []string{"NAME [ARG...]"},
			summary:  "run a git hook; the calls koryph setup writes run it",
			help: "NAME is the hook git calls: pre-commit, pre-applypatch, commit-msg, applypatch-msg or " +
				"pre-push. Each ARG is git's own, passed to the hook unparsed, and the hook reads standard " +
				"input as git gave it.\n" + helpDebug +
				"Exit status: 0; 2 with no NAME; 3 refused; 4 failed, also for a NAME that is no hook.\n",
			raw: true,
			run: runHook,
		},
		{
			name:     "approve",
			operands: []string{"PLAN"},
			summary:  "approve a plan with a signed commit on the main branch",
			help: "PLAN is the plan's slug, the name of plans/PLAN.md on the main branch.\n" +
				helpSigningKey + helpDebug + helpStatuses,
			run: runApprove,
		},
		{
			name:     "review",
			operands: []string{"PLAN [NOTE]"},
			summary:  "print a plan's review card; it changes nothing",
			help: "PLAN is the plan's slug: its branch plan/PLAN is read against the main branch. NOTE is " +
				"the reviewer's note, a Markdown file the card quotes. Operands past the second are ignored.\n" +
				helpUserSettings + helpDebug + helpStatuses,
			run: runReview,
		},
		{
			name:     "merge",
			operands: []string{"PLAN [NOTE]"},
			summary:  "merge a reviewed plan's branch into the main branch",
			help: "PLAN is the plan's slug: its branch plan/PLAN is merged. NOTE is the reviewer's note, a " +
				"Markdown file the done commit takes in. Operands past the second are ignored.\n" +
				"On a plan already done, NOTE may be left out: it deletes the branch the merge had to leave, when " +
				"the done commit's Branch: names its tip.\n" +
				helpConfirm +
				"OVERSIZE, a reason, lets an approver's key sign a merge over the plan's size; the done commit " +
				"records it.\n" +
				helpSigningKey + helpUserSettings + helpDebug + helpStatuses,
			run: runMerge,
		},
		{
			name:     "rebase",
			operands: []string{"PLAN"},
			summary:  "rebase a plan's branch onto the main branch in its worktree, stopping at each conflict",
			help: "PLAN is the plan's slug: its branch plan/PLAN is rebased in the worktree that has it checked " +
				"out, or in one koryph adds. Run it again once each conflicted file is resolved and staged.\n" +
				helpConfirm + helpDebug +
				"Exit status: 0; 2 for a usage error; 3 refused, also when the rebase stops at a conflict; 4 failed.\n",
			flags: []option{{"--abort", "stop the rebase in progress, the branch back as it was"}},
			run:   runRebase,
		},
		{
			name:     "diff",
			operands: []string{"[PLAN]"},
			summary:  "show a plan's change against the main branch, side by side",
			help: "PLAN is the plan's slug; without it, the plan of the branch checked out, plan/PLAN.\n" +
				helpDebug +
				"Exit status: delta's own, also when git diff fails; 2 for a usage error; 3 refused; 4 failed.\n",
			run: runDiff,
		},
		{
			name:    "status",
			summary: "list the plans on the main branch with their status",
			help: "Operands are ignored. An approved plan whose approval does not count says why on its line.\n" +
				helpDebug + helpStatuses,
			run: runStatus,
		},
		{
			name:    "push",
			summary: "check the main branch's new commits and push them to origin",
			help:    "Operands are ignored.\n" + helpConfirm + helpDebug + helpStatuses,
			run:     runPush,
		},
		{
			name:     "fmt",
			operands: []string{"[FILE...]"},
			summary:  "rewrite files with the format tools' write commands",
			help: "With FILE operands, only the tools whose globs match one of them run, on those files; a FILE " +
				"that is no regular file is skipped. Without, every tool runs on the files its glob matches.\n" +
				helpDebug + helpStatuses,
			run: runFmt,
		},
		{
			name:    "lint",
			summary: "run the built-in checks and the tools' checks, writing nothing",
			help:    "Operands are ignored.\n" + helpDebug + helpStatuses,
			run:     runLint,
		},
		{
			name:    "doctor",
			summary: "check the clone, the project's settings and the user's; it changes nothing",
			help: "Operands are ignored.\n" +
				"PLAN_SIGNING_KEY, when set, is the key the signing-key check reads.\n" +
				helpUserSettings +
				helpDebug +
				"Exit status: 0 when no check fails; 1 when one does; 2 for a usage error.\n",
			run: runDoctor,
		},
		{
			name:     "setup",
			operands: []string{"[BRANCH]"},
			summary:  "enable the hooks in this clone and set Orca's agent permissions",
			help: "BRANCH, an existing local branch, is stored as the clone's main branch (koryph.main in its " +
				"git config). More than one operand is refused.\n" +
				helpUserSettings + helpDebug + helpStatuses,
			run: runSetup,
		},
		{
			name:    "onboard",
			summary: "bring a repository under koryph and start the onboarder; safe to run again",
			help: "Writes the files the project owns where they are absent, commits them, pushes that commit to " +
				"origin once confirmed, runs koryph setup and starts koryph role onboarder.\n" +
				helpConfirm +
				"PLAN_SIGNING_KEY, when set, is the signing key whose public half the trust lists take, in place of " +
				"git's user.signingkey; HOME replaces a leading ~ in either.\n" +
				helpDebug +
				"Exit status: koryph role's own once it starts, koryph becoming it; 2 for a usage error; " +
				"3 refused; 4 failed.\n",
			run: runOnboard,
		},
		{
			name:    "enter",
			summary: "write .koryph/, as the dev shell does on entry",
			help: "Operands are ignored.\n" + helpDebug +
				"Exit status: 0, also when a step fails, which it prints as a warning; 2 for a usage error.\n",
			run: runEnter,
		},
		{
			name:     "role",
			operands: []string{"ROLE [PLAN]"},
			summary:  "start a role in its harness, with its instructions",
			help: "ROLE is the role's name; PLAN, a plan's slug, hands the role that plan. More than two " +
				"operands are refused.\n" +
				helpUserSettings +
				helpDebug +
				"Exit status: the harness's own once it starts, koryph becoming it; 2 for a usage error; " +
				"3 refused; 4 failed.\n",
			run: runRole,
		},
		{
			name:     "brief",
			operands: []string{"ROLE [PLAN]"},
			summary:  "print what koryph role would start a role with, and start nothing",
			help: "ROLE is the role's name; PLAN, a plan's slug, hands the role that plan. More than two " +
				"operands are refused.\n" +
				helpUserSettings + helpDebug + helpStatuses,
			run: runRole,
		},
		{
			name:     "remote",
			operands: []string{"TARGET [HOST] [PLATFORM] [DIR]"},
			summary:  "run a make target on a host of the pool",
			help: "TARGET is the make target. HOST is a host of the pool, or auto, the default, for any; " +
				"PLATFORM is a platform, such as x86_64-linux, or any, the default. DIR is a directory to " +
				"bring back. Operands past the fourth are ignored.\n" +
				helpUserSettings +
				helpSlots + helpDebug +
				"Exit status: the target's on the host; 2 for a usage error; 3 refused, also for a host " +
				"that cannot be reached; 4 failed, also when DIR did not come back.\n",
			run: runRemote,
		},
		{
			name:     "job",
			operands: []string{"[NAME LINE...]"},
			summary:  "run a command line and record its output and status, or list the records",
			help: "NAME names the job's record. The words of LINE are joined with spaces into one shell " +
				"command line, never parsed, which runs with no standard input. With no operand, every " +
				"record is listed.\n" + helpDebug +
				"Exit status: the line's own; 128 plus the signal's number when a signal stops it; " +
				"2 for a usage error; 3 refused; 4 failed.\n",
			raw: true,
			run: runJob,
		},
		{
			name:     "use",
			operands: []string{"ACTION"},
			summary:  "run an action of the project with its credentials",
			help: "ACTION is an action koryph.toml defines on origin's main branch as last fetched; it runs from that " +
				"commit and takes no arguments. The user's own credentials.toml, in .config/koryph in the home directory " +
				"the system records, allows it and leads to its credentials. Nothing of the caller's environment or " +
				"standard input reaches it, and its output is hidden unless that file shows it.\n" + helpDebug +
				"Exit status: the action's own; 128 plus the signal's number when a signal stops it; " +
				"2 for a usage error; 3 refused; 4 failed.\n",
			run: runUse,
		},
		{
			name:    "hosts",
			summary: "print the host pool",
			help:    "Operands are ignored.\n" + helpUserSettings + helpDebug + helpStatuses,
			run:     runHosts,
		},
		{
			name:     "host",
			operands: []string{"NAME on|off"},
			summary:  "put a host of the pool in use, or take it out",
			help: "NAME is a host the pool lists; on puts it in use, off takes it out. Operands past the " +
				"second are ignored.\n" +
				helpUserSettings + helpSlots + helpDebug + helpStatuses,
			run: runHost,
		},
		{
			name:     "release",
			operands: []string{"VERSION", "next [VERSION]"},
			summary:  "sign and push a release tag, or print the next version",
			help: "VERSION is the release's version: the tag vVERSION is signed on the main branch and " +
				"pushed once confirmed. next prints the next version, VERSION when given, and the notes of " +
				"the commits since the last release.\n" +
				helpConfirm + helpSigningKey + helpDebug + helpStatuses,
			run: runRelease,
		},
		{
			name:    "outdated",
			summary: "say whether koryph's repository has a newer release",
			help:    "Operands are ignored.\n" + helpDebug + helpStatuses,
			run:     runOutdated,
		},
		{
			name:     "upgrade",
			operands: []string{"[VERSION]"},
			summary:  "move the flake's koryph input to a release and commit it",
			help: "VERSION is the release to move to; without it, the newest. More than one is refused as a " +
				"bad version.\n" +
				helpDebug + helpStatuses,
			run: runUpgrade,
		},
		{
			name:     "skill",
			operands: []string{"fetch SOURCE PATH [REF]", "fetch NAME", "apply"},
			summary:  "fetch a skill from a listed source, or place the skills an approved plan pins",
			help: "fetch SOURCE PATH [REF] fetches a new skill: SOURCE is a source koryph.toml lists, PATH the " +
				"skill's folder there and REF a branch, a tag or a full commit ID, the source's default branch " +
				"without it. fetch NAME fetches the installed skill NAME again from its lock entry. apply " +
				"places the skills the approved plan pins, on its branch.\n" +
				helpDebug + helpStatuses,
			run: runSkill,
		},
		{
			name:    "stats",
			summary: "print the project's figures",
			help: "Operands are ignored.\n" + helpDebug +
				"Exit status: 0, also when a figure cannot be read; 2 for a usage error; 3 refused; 4 failed.\n",
			flags: []option{{"--json", "print the figures as one JSON object"}},
			run:   runStats,
		},
		{
			name:     "help",
			operands: []string{"[COMMAND]"},
			summary:  "print the commands, or one command's help",
			help: "COMMAND is a command's name; without it, every command with its summary. koryph " +
				"COMMAND -h prints the same help.\n" +
				helpDebug +
				"Exit status: 0; 2 for a name that is no command, or a usage error.\n",
			run: runHelp,
		},
		{
			name:     "completion",
			operands: []string{"SHELL"},
			summary:  "print the shell completion script for bash or zsh",
			help: "SHELL is bash or zsh; another shell, or none, is refused.\n" +
				"source <(koryph completion SHELL) loads the script, in zsh after compinit.\n" +
				helpDebug +
				"Exit status: 0; 2 for a usage error; 3 refused.\n",
			run: runCompletion,
		},
	}
}

// findCommand is the table's entry for name.
func findCommand(name string) (command, bool) {
	for _, c := range commandTable() {
		if c.name == name {
			return c, true
		}
	}
	return command{}, false
}
