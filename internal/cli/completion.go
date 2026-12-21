// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"strconv"
	"strings"
)

// completionShells names the shells koryph completion writes a script for, as its refusal of another names them.
const completionShells = "bash or zsh"

// The scripts: {{names}} becomes the table's command names, and {{plans}} the case patterns, <word>:<command>,
// of the words that name a plan, after a flag too, <word> counting koryph as 0. A plan's slug is in the second
// column of koryph status, plans/<slug>.md, before any note; outside a project it prints nothing on standard output:
// only names are offered.
const (
	bashCompletion = `# koryph's completion for bash: source <(koryph completion bash)
_koryph_plans() {
	koryph status 2>/dev/null | while read -r line; do
		line=${line#*plans/}
		line=${line%% *}
		printf '%s\n' "${line%.md}"
	done
}

_koryph() {
	local offered=
	case $COMP_CWORD:${COMP_WORDS[1]} in
	1:*) offered="{{names}}" ;;
	{{plans}}) offered=$(_koryph_plans) ;;
	esac
	COMPREPLY=($(compgen -W "$offered" -- "${COMP_WORDS[COMP_CWORD]}"))
}

complete -F _koryph koryph
`
	zshCompletion = `#compdef koryph
# koryph's completion for zsh: a file _koryph in a directory of fpath, or, after compinit,
# source <(koryph completion zsh)
_koryph_plans() {
	local line
	koryph status 2>/dev/null | while read -r line; do
		line=${line#*plans/}
		line=${line%% *}
		print -r -- "${line%.md}"
	done
}

_koryph() {
	local -a offered
	case $((CURRENT - 1)):$words[2] in
	1:*) offered=({{names}}) ;;
	{{plans}}) offered=(${(f)"$(_koryph_plans)"}) ;;
	esac
	compadd -- $offered
}

if [[ $funcstack[1] == _koryph ]]; then
	_koryph "$@"
else
	compdef _koryph koryph
fi
`
)

// completionScript is the script koryph completion prints for shell, bash or zsh, built from the table's names
// (F15); false for any other shell.
func completionScript(shell string) (string, bool) {
	scripts := map[string]string{"bash": bashCompletion, "zsh": zshCompletion}
	script, ok := scripts[shell]
	if !ok {
		return "", false
	}
	var names, plans []string
	for _, c := range commandTable() {
		names = append(names, c.name)
		if at := c.planOperand(); at > 0 {
			plans = append(plans, strconv.Itoa(at+1)+":"+c.name)
			// A flag before the plan moves it one word on.
			if len(c.flags) > 0 {
				plans = append(plans, strconv.Itoa(at+2)+":"+c.name)
			}
		}
	}
	return strings.NewReplacer("{{names}}", strings.Join(names, " "), "{{plans}}", strings.Join(plans, "|")).
		Replace(script), true
}

// planOperand is the place, from 1, of the operand that names a plan in the command's only usage line, PLAN or
// [PLAN]; 0 when it has none.
func (c command) planOperand() int {
	if len(c.operands) != 1 {
		return 0
	}
	for i, word := range strings.Fields(c.operands[0]) {
		if strings.Trim(word, "[]") == "PLAN" {
			return i + 1
		}
	}
	return 0
}
