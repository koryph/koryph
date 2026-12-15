---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - specs/language-guides.md
verify:
  - make lint
  - for g in go bash rust typescript svelte; do awk -F'|' 'function t(x){gsub(/^ +| +$/,"",x); return x} {gsub(/\\\|/, "")} d && (!/^\| *-+ *(\| *-+ *)*\|$/ || NF != h) {bad=1} d {d=0; r=1; next} /^\|/ && !r {if (p && (NF != 5 || t($2) != "Pattern" || t($3) != "Before" || t($4) != "After")) bad=1; h=NF; d=1; next} !/^\|/ {r=0} /^## /{s=substr($0,4); if (s ~ /^(Authority|Version|Packages|Errors|Names|Comments|Output|Tests|Checks|For reviewers|Sources)$/) o=o s "/"; else x++; if (s == "Packages") p=1; if (s == "Checks") p=0; next} !p || /^$/ {next} {c[s]++} /^\|/ {n++; if (NF != 5) bad=1; for (i=2; i<=4; i++) if (t($i) == "") bad=1} END{for (k in c) m++; exit bad || d || x > 1 || m != 6 + x || n == 0 || o != "Authority/Version/Packages/Errors/Names/Comments/Output/Tests/Checks/For reviewers/Sources/"}' "assets/docs/guides/$g.md" || exit 1; done
  - for g in go bash rust typescript svelte; do v=$(sed -n '/^## Version$/,/^## Packages$/p' "assets/docs/guides/$g.md" | tr -s '\n' ' '); case $g in go) w='Written for Go 1[.]27[.] A project declares its Go version in the `go` line of `go[.]mod`[:] write only what that version allows[.]';; bash) w='Written for Bash 5[.]3[.] Check the Bash the project pins, if any, and the one the script.s intended invocation runs[:] .* Write only what that Bash allows[.]';; rust) w='Written for Rust 1[.]99 and the 2024 edition[.] A project declares its oldest supported Rust as `rust-version` and its edition as `edition`, both in `Cargo[.]toml`[:] write only what those allow[.]';; typescript) w='Written for TypeScript 7[.]0[.] A project declares its TypeScript version in `package[.]json`.s `devDependencies`[.]';; svelte) w='Written for Svelte 5[.]61, SvelteKit 3[.]5 and Svelte.s Vite plugin 7[.]3[.] A project declares its versions in `package[.]json`, in the `svelte`, `@sveltejs/kit` and `@sveltejs/vite-plugin-svelte` entries of `devDependencies`[:] write only what those versions allow[.]';; esac; printf '%s\n' "$v" | grep -q "$w" && ! grep -qiE '\bmodern (idioms?|forms?|style|code|syntax|go|bash|shell|rust|typescript|svelte)\b' "assets/docs/guides/$g.md" || exit 1; done && test "$(for g in go bash rust typescript svelte; do grep -oE '\((Go|Bash|Rust|TypeScript|Svelte|SvelteKit) [0-9][0-9.]*\)' "assets/docs/guides/$g.md"; done | tr '\n' ' ')" = '(Go 1.13) (Go 1.21) (Bash 4) (Rust 1.18) (Rust 1.31) (Rust 1.30) (Rust 1.48) (Rust 1.26) (Svelte 5.40) (SvelteKit 2) (SvelteKit 2.12) (SvelteKit 2.27) ' && ! grep '^|' assets/docs/guides/go.md | grep -qE '\b(min|max)\(|`(min|max)`|\bCut\(|strings\.Cut\b|\bfor +range\b|\bfor +[A-Za-z_][A-Za-z0-9_]* *[:]= *range\b|\brange +[0-9]' && ! grep '^|' assets/docs/guides/typescript.md | grep -qwE 'any|namespace|require|ts-ignore|String|Number|Object' && ! grep '^|' assets/docs/guides/typescript.md | grep -qF '!!'
  - d=$(mktemp -d) && sc=$(nix build --no-link --print-out-paths --inputs-from . nixpkgs#shellcheck.bin) && awk -F'|' -v d="$d" '/^## /{s=$0; next} /^\|/ && !/^\| *-/ && !/^\| Pattern /{gsub(/\\\|/, "\001"); for (i=3; i<=4; i++) {c=$i; f=d "/c" ++k ".sh"; print "#!/usr/bin/env bash\nsrc=$1 dest=$2 log=$3 name=$4 count=$5 cache_dir=$6 CACHE_DIR=$7 flags=$8 codes=() hosts=()" >f; if (c ~ /``/ || gsub(/`/, "`", c) % 2) bad=1; while (match(c, /`[^`]+`/)) {x=substr(c, RSTART+1, RLENGTH-2); gsub(/\001/, "|", x); print x >f; n++; c=substr(c, RSTART+RLENGTH)} print "\072 \"${src}\" \"${dest}\" \"${log}\" \"${name}\" \"${count}\" \"${cache_dir}\" \"${CACHE_DIR}\" \"${codes[@]}\" \"${flags[@]}\" \"${hosts[@]}\"" >f; close(f)}} END{exit bad || n <= 30}' assets/docs/guides/bash.md && "$sc/bin/shellcheck" -e SC2329 "$d"/c*.sh
  - for g in go bash rust typescript svelte; do p="assets/docs/guides/$g.md"; sed -n 6p "$p" | grep -qx '<!-- SPDX-FileCopyrightText[:] 2026 Marshall Cody McCain (mccodeman@proton[.]me) -->' && sed -n 8p "$p" | grep -qx '<!-- SPDX-License-Identifier[:] Apache-2[.]0 -->' && ! grep -v '^<!-- SPDX-' "$p" | grep -qiE 'adapt|CC BY|licen[cs]|\b(MIT|GPL|BSD|Apache)\b|creative commons|public domain|(available|released|distributed|published|offered) under|copyright' && tr -s '\n' ' ' <"$p" | grep -qF "This page states its [sources](#sources) in koryph's own words and copies none of their text." && tr -s '\n' ' ' <"$p" | grep -qF "the project's own page wins over all of them." || exit 1; done && test "$(for g in go bash rust typescript svelte; do sed -n '/^## Sources/,$p' "assets/docs/guides/$g.md" | grep -oE '\(https[:]//[^)]*\)' | tr -d '()'; done | tr '\n' ' ')" = 'https://pkg.go.dev/cmd/gofmt https://go.dev/wiki/CodeReviewComments https://google.github.io/styleguide/go/ https://go.dev/doc/effective_go https://go.dev/doc/modules/layout https://go.dev/blog/go1.13-errors https://go.dev/blog/slog https://go.dev/wiki/TableDrivenTests https://github.com/uber-go/guide/blob/master/style.md https://github.com/JetBrains/go-modern-guidelines https://github.com/mvdan/sh https://google.github.io/styleguide/shellguide.html https://www.shellcheck.net/ https://github.com/rust-lang/rustfmt https://doc.rust-lang.org/style-guide/ https://rust-lang.github.io/api-guidelines/ https://microsoft.github.io/rust-guidelines/ https://www.typescriptlang.org/docs/handbook/ https://www.typescriptlang.org/docs/handbook/declaration-files/do-s-and-don-ts.html https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/ https://google.github.io/styleguide/tsguide.html https://typescript-eslint.io/users/configs/#recommended https://svelte.dev/docs/svelte/llms.txt https://svelte.dev/docs/svelte/best-practices https://svelte.dev/docs/svelte/context https://svelte.dev/docs/svelte/stores https://svelte.dev/docs/svelte/svelte-js-files https://svelte.dev/docs/svelte/testing https://svelte.dev/docs/svelte/v5-migration-guide https://svelte.dev/docs/kit/llms.txt https://svelte.dev/docs/kit/load https://svelte.dev/docs/kit/form-actions https://svelte.dev/docs/kit/state-management https://svelte.dev/docs/kit/$app-navigation https://svelte.dev/docs/kit/migrating-to-sveltekit-3 https://github.com/sveltejs/ai-tools/tree/main/tools/skills/svelte-core-bestpractices '
  - for g in go bash rust typescript svelte; do test "$(grep -c '^```' "assets/docs/guides/$g.md")" = 2 && test "$(grep -c '^```toml$' "assets/docs/guides/$g.md")" = 1 || exit 1; done && test "$(for g in go bash rust typescript svelte; do printf '%s=' "$g"; sed -n '/^```toml$/,/^```$/p' "assets/docs/guides/$g.md" | sed -n 's/^name = "\(.*\)"$/\1/p' | tr '\n' ,; done)" = 'go=gofmt,go vet,staticcheck,go fix,bash=shellcheck,rust=rustfmt,clippy,typescript=tsc,eslint,prettier,svelte=svelte-check,eslint-plugin-svelte,prettier-plugin-svelte,' && tr -s '\n' ' ' <assets/docs/guides/bash.md | grep -qF '`koryph fmt` formats Bash itself with shfmt, as `shfmt -i 2 -ci`, on `*.sh` and on a file with no extension whose `#!` line names `bash` or `sh`; it needs no entry.' && for l in go:Go rust:Rust typescript:TypeScript svelte:Svelte; do tr -s '\n' ' ' <"assets/docs/guides/${l%%:*}.md" | grep -qF "\`koryph fmt\` has no built-in ${l#*:} formatter, so each tool is a \`[[tool]]\` entry to copy into \`koryph.toml\`" || exit 1; done && ! grep -qiE 'preview|dry.run' assets/docs/guides/go.md assets/docs/guides/bash.md assets/docs/guides/rust.md assets/docs/guides/typescript.md assets/docs/guides/svelte.md
  - d=$(mktemp -d) && go build -o "$d/koryph" ./cmd/koryph && export GIT_CONFIG_GLOBAL=/dev/null GIT_AUTHOR_NAME=fx GIT_AUTHOR_EMAIL=fx@example.invalid GIT_COMMITTER_NAME=fx GIT_COMMITTER_EMAIL=fx@example.invalid && for x in go:8f4e350 bash:09defd8 rust:2919e45 typescript:24aeced svelte:be3d775; do g=${x%%:*}; p="assets/docs/guides/$g.md"; b=$(sed -n '/^```toml$/,/^```$/p' "$p" | sed '1d;$d') && test -n "$b" && test "$b" = "$(git show "${x#*:}:$p" | sed -n '/^```toml$/,/^```$/p' | sed '1d;$d')" && mkdir "$d/$g" && (cd "$d/$g" && git init -q -b main && printf '%s\n' "$b" >koryph.toml && git add koryph.toml && git commit -q -m fx && o=$("$d/koryph" doctor 2>&1; :) && printf '%s\n' "$o" | grep -qE '^ok +config[:] autonomy ') || exit 1; done
  - for x in go:424e3d93c68bd25735c0c69e97f6c2cbbc09cee1 bash:d512e4680e9409adccccb2f3352a7e9792f2a2e3 rust:0d09272b3d4364eabaa362a93aa52c137e24fe0a typescript:92877560dc57454c0b535c7efb724c7db2fb62dc svelte:b1fb067bb643beeba4a9c56fa74caf1570115e27; do test "$(git hash-object "assets/docs/guides/${x%%:*}.md")" = "${x#*:}" || exit 1; done
  - test "$(grep -E '^[[:space:]]*- \[.\] AC(1|5|2[2-9]|3[01])[:]' specs/language-guides.md | sed 's/^[[:space:]]*//' | cut -d ':' -f1 | tr '\n' ' ')" = '- [x] AC1 - [x] AC5 - [x] AC22 - [x] AC23 - [x] AC24 - [x] AC25 - [x] AC26 - [x] AC27 - [x] AC28 - [ ] AC29 - [ ] AC30 - [x] AC31 ' && grep -qx '[*][*]Status[:][*][*] planned' specs/language-guides.md
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0171: the language guides complete, the criteria that span every guide

All five active guides of F11 are merged: `go` (0134), `bash` (0136), `rust` (0137), `typescript`
(0140) and `svelte` (0141), under `assets/docs/guides/`. Each guide plan built its own part of
AC5, AC25, AC26 and AC31 and left them open until every active guide held them; 0170 (row 4b)
leaves them to the guide plans too. No plan ticks them. This plan proves each over the five
shipped pages and ticks it. It changes no page, no code and not `koryph.toml`.

**Precondition for approval:** 0170 (guide loading) merged. It ticks AC1, AC6 to AC17, AC19,
AC22, AC23 and AC33 to AC41 in the same spec file. The last verify line checks the spec as this
plan leaves it: it passes only with 0170's AC1, AC22 and AC23 and this plan's four ticked, so it
fails on `main` before this plan merges by design. Before approval, every verify line is trialled
on a scratch clone of the `main` that holds 0170, with this plan's four ticks applied there by
`sed`; `main` itself is never expected to pass the last line.

Out of scope, and left open: AC29 waits on [skills](../specs/skills.md) AC14, which no plan has
built; AC30 is row 5, plan 0135 (koryph's own staticcheck). With them open, the spec's
**Status:** stays planned.

```mermaid
flowchart LR
  P["five merged guides,<br/>pinned to the reviewed pages"] --> V["verify lines 2 to 8<br/>over every page"]
  R["the guide plans' measurements<br/>and review rounds"] --> W["reviewer's accounting:<br/>patterns, tools, own words"]
  L["0170 merged:<br/>AC1, AC22, AC23 ticked"] --> T
  V --> T["specs/language-guides.md:<br/>AC5, AC25, AC26, AC31 ticked"]
  W --> T
```

## Steps

1. **Run verify lines 2 to 8.** Each covers all five pages; a failure is a finding against the
   page, fixed by its own plan, never by loosening the line here.

   | Line | AC                    | What it proves over the five pages                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
   | ---- | --------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
   | 2    | AC5                   | F10's parts in order, with at most one added part (Bash's Expressions, TypeScript's Types); every table anywhere on the page opens with a header row and a delimiter row of as many cells, and in the pattern parts the header is Pattern, Before, After; each row there has all three cells filled (escaped `\|` allowed); every pattern part holds rows or a sentence (TypeScript's Output and Bash's Tests say the sources set none)                                                                                                                                                                                                       |
   | 3    | AC5                   | each Version part, exactly: the version written for, and where the project declares it (F7): Go, the `go` line of `go.mod`; Rust, `rust-version` and `edition` in `Cargo.toml`; TypeScript, `package.json`'s `devDependencies`; Svelte, the three `devDependencies` entries; Bash, which has no declaration file, the Bash the project pins and the one the invocation runs. No "modern idioms" sentence; the version tags the patterns carry, pinned in order; Go rows name no `min`, `max`, `strings.Cut` or integer `range`, single-variable or bare (0134's check, widened); TypeScript rows name none of 0140's banned words and no `!!` |
   | 4    | AC5                   | ShellCheck reports nothing in any code cell of any Bash table, under every heading (0136's check, widened from six headings to all)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
   | 5    | AC5, AC31             | the Apache-2.0 header at lines 6 and 8; the own-words sentence; the project's own page wins over all; each source cited and linked, the URLs pinned in each page's order of authority; outside the header, no word of adaptation, no licence name or word, and no "available, released, distributed, published or offered under" sentence                                                                                                                                                                                                                                                                                                     |
   | 6    | AC25                  | one `toml` block a page and no other code; its entry names exactly F11's tools; shfmt named as built in with no entry; each other page says it has no built-in formatter; no preview or dry-run wording                                                                                                                                                                                                                                                                                                                                                                                                                                       |
   | 7    | AC26                  | each page's block, committed as a fresh repository's `koryph.toml` on `main`, passes `koryph doctor`'s config check (unknown keys and bad entries fail it); each block is byte for byte the one its guide plan measured, at the commit that marked it done                                                                                                                                                                                                                                                                                                                                                                                    |
   | 8    | AC5, AC25, AC26, AC31 | each page's blob is the one its last review round passed: go `14b5ebe` (0134 r4), bash `1ed5b1a` (0136 r3), rust `f410ee2` (0137 r2), typescript `70d2327` (0140 r3), svelte `ef93fac` (0141 r3). The reviewer's accounting in step 2 rests on those records, so the pages it covers are the pages that ship                                                                                                                                                                                                                                                                                                                                  |

2. **The reviewer accounts for what no line proves**, reusing the guide plans' records rather
   than redoing them. Records: each plan's Trial and Trial page; the review rounds
   `../research_notes/reviews/0134-code-r1.md` to `r4`, `0136-code-r1` to `r3`, `0137-code-r1` to
   `r2`, `0140-code-r1` to `r3` and `0141-code-r1` to `r3`. Line 8 ties the shipped pages to the
   last round. The reviewer writes the result as a table in the review, one row a page.

   - **AC5, every shipped pattern against tool ownership.** For each page, every row of every
     pattern table, 114 in all (Go 22, Bash 21, Rust 26, TypeScript 24, Svelte 21, as line 2
     counts them), is accounted for as one of: (a) in the plan's Trial page and covered by its
     measurement of which befores the listed tools report (0134 step 2, "none is one a listed tool reports",
     0136 verify line 6 and line 4 here, 0137 step 2 and Trial, 0140 step 2's "left to the tools" and
     Trial, 0141 step 2 and Trial); (b) changed or added in a review round, with that round's
     record named; (c) neither, and then the reviewer runs the page's listed tool on the row's
     before and records the result. The rows in (b) or (c) are listed by `grep '^|' <page>`
     against the same in the plan's Trial page: at `490195e`, 5 for Go, 11 for Bash, 4 for Rust,
     5 for TypeScript and 4 for Svelte differ after spacing is collapsed. A row whose before a
     listed tool reports fails AC5.
   - **AC5, order of authority and versions:** each page's Sources order and Authority sentence
     against F11's table and the Go order under it; that each pattern a version gates carries it
     (TypeScript's carry none).
   - **AC25, the tool inventory.** Every tool each page presents as a check, in prose, tables and
     the block alike, is listed with its F9 form, and each has exactly one. The planner's
     inventory at `490195e`, for the reviewer to confirm or correct: Go, gofmt, go vet,
     staticcheck and go fix, entries (go fix named again in Version as the reason the page lists
     no newer forms; no second, no-write form); Bash, shfmt built in, ShellCheck an entry;
     Rust, rustfmt (`cargo fmt --check`) and clippy, entries (clippy named in Version);
     TypeScript, tsc, ESLint and Prettier, entries, with `tsc -b` only as what a solution-style
     project puts in the tsc entry's `check`, and "another tool" only in Prettier's entry's place;
     Svelte, svelte-check, eslint-plugin-svelte and prettier-plugin-svelte, entries (svelte-check
     named in Version). No page names a test runner as a check, and no page holds a preview
     command. `lint.width` and `koryph lint` are koryph's own, not a guide's tools.
   - **AC26, the measure:** that each block fails on a finding. Go, Bash, Rust and TypeScript:
     the fixture lines of 0134, 0136, 0137 and 0140, which ran each check against a finding and
     passed at merge; Svelte: 0141's Trial, which records each check's exit on a finding. Line 7
     ties the shipped blocks to those runs.
   - **AC31, own words, the whole page.** Each round 1 reviewed its whole page against the cited
     sources (0134 r1 and 0137 r1 and 0140 r1: "no copied prose or examples"; 0136 r1: "the prose
     and examples are independently worded"; 0141 r1: "independently worded overall"), and each
     later round reviewed its own diff (0134 r2: "the wording is original"; 0134 r3 and r4, 0136
     r2 and r3, 0137 r2, 0140 r2 and r3, 0141 r2 and r3 each say the revised text is in koryph's
     own words). The reviewer confirms that every line changed after round 1 falls in a round
     that says so; any line that does not is compared with its sources directly. One item for a
     ruling: 0141 r1 notes the stock `error(404, 'Not found')` call also appears in SvelteKit's
     docs; the reviewer rules whether a one-call idiom counts as copied text.

3. **Tick the spec.** In `specs/language-guides.md`, AC5, AC25, AC26 and AC31 become `- [x]`.
   Nothing else changes; **Status:** stays planned (AC29, AC30 open). Line 9 checks the exact
   states at any indentation, 0170's ticks included.

## Expected size

No product lines: four checkboxes in a spec. `size: 1`, as the order of building says for such a
plan.

## Risks

- Lines 3, 5, 7 and 8 pin the pages; any edit to a guide fails them by design, since it would
  leave the review records behind. Whoever edits a guide reruns its fixture line and has its
  change reviewed, then updates the pins in the same edit, never only the pins.
- The accounting in step 2 is the reviewer's work over records, not a measurement this plan
  reruns; rows in (c) are the exception.

## Trial

Run with `sh` (as `koryph` runs a verify line) on a scratch clone of `490195e`, from its top, with
the dev shell's installed `.koryph/` copied in for `make lint`. Each line passes `sh -n` and reads
back unchanged through `yq`. To be rerun the same way on a scratch clone of the `main` that holds
0170, with this plan's four ticks applied, before approval.

- Line 1, `make lint`: exit 0, before and after the ticks below.
- Lines 2 to 8: exit 0 each on the five pages as merged.
- Line 9: exit 1 on `490195e` as it stands; exit 1 with only 0170's ticks applied by `sed` (AC1,
  AC6 to AC17, AC19, AC22, AC23, AC33 to AC41); exit 0 with this plan's four added; exit 1 with
  AC26 open under two spaces, exit 0 with it ticked there.
- Mutations, each exit 1 (review r1's own among them):
  - Line 2: a Go table's header and delimiter deleted; only its delimiter deleted; one cell dropped from the Packages delimiter; a cell added to the Errors delimiter; its header's
    `Before` renamed; a Before cell emptied; `## Comments` renamed in `rust.md`. A Go page cut to
    19 pattern rows with all six parts passes (no floor).
  - Line 3: `go.mod` replaced by `README.md` in Go's Version; a Go row recommending
    `for i := range limit {`; a TypeScript row recommending `if (s)` over `if (!!s)`; "Use
    modern idioms." in Bash's Version; Bash's pin sentence cut; Rust's `Cargo.toml` renamed;
    Svelte's declaration sentence altered; `(Rust 1.48)` removed.
  - Line 4: a row with `let i=1` under Bash's Tests heading (0136's original line passes it);
    `let i=1;` in a Bash after.
  - Line 5: "The Go Style Guide is available under Apache-2.0." added to Go's Sources; "Released
    under the GNU licence."; "Adapted from Google."; "distributed under its terms"; one Svelte
    URL changed; `rust.md`'s licence header set to MIT.
  - Line 6: a `shfmt` entry added to `bash.md`; the `clippy` entry renamed.
  - Line 7: a key `chek` added to the Rust block; the `tsc` entry renamed `eslint`. With the
    comparison to the measured commit removed, doctor alone still fails those two and a Svelte
    glob with brackets, and passes the five blocks as shipped.
  - Line 8: any byte of any page changed, including review r1's `npm test` check added to
    TypeScript's Checks and a second, no-write `go fix` form added to Go's, which lines 2 to 7
    pass and the inventory in step 2 is there to catch.
