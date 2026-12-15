---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - assets/docs/guides/rust.md
verify:
  - test -f assets/docs/guides/rust.md && make lint
  - out=$(go test -count=1 -v ./...) && printf '%s\n' "$out" | grep -q '^--- PASS[:] TestGuides ' && printf '%s\n' "$out" | grep -q '^    --- PASS[:] TestGuides/docs/guides/rust\.md '
  - test "$(grep '^## ' assets/docs/guides/rust.md | tr '\n' /)" = '## Authority/## Version/## Packages/## Errors/## Names/## Comments/## Output/## Tests/## Checks/## For reviewers/## Sources/'
  - awk -F'|' 'function t(x){gsub(/^ +| +$/,"",x); return x} w{if ($0 !~ /^\| *-+ *\| *-+ *\| *-+ *\|$/) bad=1; w=0; next} /^## /{s=$0; next} s ~ /^## (Packages|Errors|Names|Comments|Output|Tests)$/ && /^\|/{if (NF != 5) bad=1; if (!h[s]++) {if (t($2) != "Pattern" || t($3) != "Before" || t($4) != "After") bad=1; w=1; next} n[s]++; for (i=2; i<=4; i++) if (t($i) == "") bad=1} END{exit bad || length(n) != 6}' assets/docs/guides/rust.md && grep -qE '^\| Prose links .*\(Rust 1\.48\)' assets/docs/guides/rust.md && grep -qE '^\| What callers .*\(Rust 1\.18\)' assets/docs/guides/rust.md && grep -qE '^\| An example handles errors .*\(Rust 1\.26\)' assets/docs/guides/rust.md && grep -qE '^\| A name a keyword .*\(Rust 1\.30\)' assets/docs/guides/rust.md && grep -qE '^\| A homogeneous collection.*\(Rust 1\.31\)' assets/docs/guides/rust.md
  - grep -qF 'Written for Rust 1.99 and the 2024 edition.' assets/docs/guides/rust.md && tr -s '\n' ' ' <assets/docs/guides/rust.md | grep -qF '`rust-version` and its edition as `edition`, both in `Cargo.toml`' && ! grep -qiE 'modern (idiom|rust|form|style)' assets/docs/guides/rust.md && ! grep -qE '`krate`|r#crate' assets/docs/guides/rust.md && test "$(sed -n '/^## Tests$/,/^## Checks$/p' assets/docs/guides/rust.md | grep -v '^| *-' | tr -s ' \n' ' ')" = "$(printf '\043\043 Tests These sources write tests as doc examples and set no convention for naming or placing other tests. The project\047s own page names the runner and any such convention. | Pattern | Before | After | | Each public item has an example in its doc, within reason, or links to one on another item | `pub fn parse` with no example | `/// \043 Examples` and a code block that calls `parse` | | An example handles errors with `?`; one way is a hidden `main` returning the item\047s error (Rust 1.26) | `/// let p = parse("80").unwrap();` | `/// \043 fn main() -> Result<(), ParsePortError> {`, `/// let p = parse("80")?;`, `/// \043 Ok(()) }` | | An example shows why to call the item, not only how | `/// let b = a.clone();` | `/// let before = config.clone();`, then `config` changed and `before` kept | \043\043 Checks ')" && ! grep -qiE 'cargo test|nextest|rustdoc' assets/docs/guides/rust.md && tr -s '\n' ' ' <assets/docs/guides/rust.md | grep -qF 'A project whose packages differ in edition or in `rustfmt.toml` writes its own entry.'
  - grep -qF 'check = ["bash", "-c", "cargo fmt --check", "rustfmt"]' assets/docs/guides/rust.md && grep -qF 'check = ["cargo", "clippy", "--", "-D", "warnings"]' assets/docs/guides/rust.md && d=$(mktemp -d) && go build -o "$d/bin/koryph" ./cmd/koryph && mkdir -p "$d/fx/src" && sed -n '/^```toml$/,/^```$/p' assets/docs/guides/rust.md | sed '1d;$d' >"$d/fx/koryph.toml" && rp=$(nix build --no-link --print-out-paths --inputs-from . nixpkgs#cargo nixpkgs#rustc nixpkgs#clippy nixpkgs#rustfmt) && PATH="$d/bin:$(printf '%s\n' "$rp" | sed 's|$|/bin|' | tr '\n' :)$PATH" && export CARGO_HOME="$d/ch" CARGO_TARGET_DIR="$d/t" GIT_CONFIG_GLOBAL=/dev/null GIT_AUTHOR_NAME=fx GIT_AUTHOR_EMAIL=fx@example.invalid GIT_COMMITTER_NAME=fx GIT_COMMITTER_EMAIL=fx@example.invalid && cd "$d/fx" && git init -q -b main && printf '[package]\nname = "fx"\nversion = "0.1.0"\nedition = "2024"\n' >Cargo.toml && printf 'pub mod a;\npub mod b;\n' >src/lib.rs && printf 'pub async fn f() -> u32 {\n    1\n}\n' >src/a.rs && printf 'pub fn g() -> u32 {\n    1\n}\n' >src/b.rs && git add -A && git commit -q -m fx && koryph lint && printf 'pub async fn f() -> u32 { 1 }\n' >src/a.rs && printf 'pub fn g() -> u32 { 1 }\n' >src/b.rs && printf 'pub mod a; pub mod b;\n' >src/lib.rs && cp src/b.rs "$d/b" && ! o=$(koryph lint 2>&1) && printf '%s\n' "$o" | grep -qF 'files are not formatted by rustfmt' && koryph fmt src/a.rs src/lib.rs && git diff --quiet -- src/a.rs src/lib.rs && cmp -s src/b.rs "$d/b" && git checkout -q src/b.rs && koryph lint && printf 'pub fn even(x\072 u32) -> bool {\n    x %% 2 == 0\n}\n' >>src/b.rs && ! o=$(koryph lint 2>&1) && printf '%s\n' "$o" | grep -qF 'files fail clippy' && ! printf '%s\n' "$o" | grep -qF 'rustfmt' && printf 'rust-version = "1.86"\n' >>Cargo.toml && koryph lint && printf 'disable_all_formatting = true\n' >rustfmt.toml && printf 'pub fn g() -> u32 { 1 }\n\n\n' >src/b.rs && cp src/b.rs "$d/b" && koryph fmt src/b.rs && cmp -s src/b.rs "$d/b"
  - s=$(sed -n '/^## Sources/,$p' assets/docs/guides/rust.md) && test "$(printf '%s\n' "$s" | grep -oE '\(https[:]//[^)]*\)' | tr -d '()' | tr '\n' ' ')" = 'https://github.com/rust-lang/rustfmt https://doc.rust-lang.org/style-guide/ https://rust-lang.github.io/api-guidelines/ https://microsoft.github.io/rust-guidelines/ ' && test "$(printf '%s\n' "$s" | awk '/^[0-9]+\. /{i=1} /^$/{i=0} i' | grep -oE '\(https[:]//[^)]*\)' | tr -d '()' | tr '\n' ' ')" = 'https://github.com/rust-lang/rustfmt https://doc.rust-lang.org/style-guide/ https://rust-lang.github.io/api-guidelines/ ' && tr -s '\n' ' ' <assets/docs/guides/rust.md | grep -qF "Where they differ, the one listed first wins; the project's own page wins over all of them." && ! grep -vx '<!-- SPDX-License-Identifier[:] Apache-2.0 -->' assets/docs/guides/rust.md | grep -qiE 'adapt|CC BY|\bMIT\b|licen[cs]e' && grep -qx '<!-- SPDX-License-Identifier[:] Apache-2.0 -->' assets/docs/guides/rust.md && grep -qx '<!-- SPDX-FileCopyrightText[:] 2026 Marshall Cody McCain (mccodeman@proton[.]me) -->' assets/docs/guides/rust.md
  - make site-build && test -f site/dist/workflow/guides/rust/index.html
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0137: the Rust guide

No Rust guide ships: `assets/docs/guides/` holds only `go.md` once plan 0134 merges. This plan
is one of row 6 of the language guides'
[order of building](../specs/language-guides.md#order-of-building): it writes
`assets/docs/guides/rust.md` (UC7, F4 to F11, F21), the `rust` row of F11, with the Go guide of
0134 as its model. It builds the Rust part of AC5, AC25, AC26 and AC31, and passes AC4's one
test of all guides. It ticks no box: those four hold for each of the five active guides and
stay open while one is missing. It touches no spec, no test and not `koryph.toml`, and shares
no file with the other row 6 plans or with 4b.

**Preconditions for approval**: 0134 (row 4a, the Go guide and `TestGuides`) merged. The
order builds row 6 once 4a has merged, and verify line 2 needs `TestGuides`. 0133, 0154, 0167
and 0168 are merged at `0aef62a`, and this plan follows the spec as they leave it: F6 as 0168
amended it (no test tool, runner or assertion library named), F10's six parts with room for
one more, and F11's order for every guide but Go's. 0134 is approved, being built; merges
first. The trial below ran on a scratch clone of `a2931df` with 0134's trial page
(SHA-256 `68aeba13…6a1e`) and trial test (`ebb884d5…ef28`), as its plan gives them, added. If
0134 merges with a different test, or its `TestGuides` names its subtests otherwise, verify
line 2 is revised before approval. Before approval every verify line is rerun in a scratch
checkout of the `main` that holds 0134, with the final [Trial page](#trial-page) as
`assets/docs/guides/rust.md`.

Nothing loads the page until loading (row 4b) is built: it is installed with the other docs as
`.koryph/docs/guides/rust.md` and shown on the site.

```mermaid
flowchart LR
  S["the Rust Style Guide, the Rust API Guidelines:<br/>read, cited, none of their text copied"] --> G["assets/docs/guides/rust.md<br/>covers:, description:"]
  T["every before and after built at Rust 1.99.1:<br/>rustfmt and clippy silent on each"] --> G
  G --> X["TestGuides (0134):<br/>front matter, links"]
  G --> E["embedded, installed as<br/>.koryph/docs/guides/rust.md"]
  M["entries measured through koryph lint and fmt:<br/>each check fails on a finding"] --> G
```

## Steps

1. **Read the sources.** Before writing, the implementer reads each source the page cites
   (UC7 precondition): rustfmt's documentation (<https://github.com/rust-lang/rustfmt>), the
   Rust Style Guide, its non-formatting advice included
   (<https://doc.rust-lang.org/style-guide/>), and the Rust API Guidelines, every chapter of
   the checklist (<https://rust-lang.github.io/api-guidelines/checklist.html>). Microsoft's
   Pragmatic Rust Guidelines are linked only (F11, "too long to load"); the implementer opens
   the page to link it. A pattern below that neither source states is dropped.

2. **`assets/docs/guides/rust.md`** (F4 to F11). Front matter, the Apache-2.0 SPDX header as on
   every page, then a `##` heading for each part of F10, in the Go guide's order: Authority,
   Version, Packages, Errors, Names, Comments, Output, Tests, Checks, For reviewers, Sources.
   It adds no part: F10 allows one, and every pattern fits the six headings of the patterns.
   Every sentence and every before and after is koryph's own; the page cites and links each
   source and copies, adapts and names the licence of none (F8, AC5, AC31).

   ```yaml
   covers: ["*.rs", "Cargo.toml"]
   description: How to write Rust's crates, errors, names, doc comments, Debug output and doc tests where rustfmt and clippy say nothing.
   ```

   `koryph fmt` rewrites the list as `['*.rs', Cargo.toml]`; it parses the same.

   - **Authority** (F8): the Go guide's two sentences, word for word.

   - **Version** (F7): "Written for Rust 1.99 and the 2024 edition."; a project declares its
     oldest supported Rust as `rust-version` and its edition as `edition` in `Cargo.toml`, and
     the agent writes only what both allow. By default clippy takes `rust-version` as the
     oldest Rust for the lints that consult it and holds back their suggestions that need a
     newer one (measured: `manual_is_multiple_of` fires with no `rust-version` and not with
     `1.86`; `io_other_error` not with `1.73`), so the page repeats none of clippy's
     suggestions.

   - **The patterns** (F6): one table a part, `| Pattern | Before | After |`, each row one
     pattern from the two sources, with the Rust version where one is needed:

     - Packages: features named for what they add and only adding, `std` a default feature
       (C-FEATURE); modules where `mod` finds them, `#[path]` avoided where possible (Style
       Guide); private fields unless plain data, a `pub fn` getter (C-STRUCT-PRIVATE); what
       callers cannot use is `pub(crate)`, Rust 1.18 (C-HIDDEN); common traits, `Debug` among
       them, derived up front (C-COMMON-TRAITS).
     - Errors: a public function's error type implements `Error`, `Send`, `Sync`, an existing
       one that fits or the crate's own (C-GOOD-ERR); its `Display` short, lowercase,
       unpunctuated (C-GOOD-ERR); a destructor never fails, a close that can fail or block is
       a method (C-DTOR-FAIL, C-DTOR-BLOCK); an argument checked by its type (C-VALIDATE).
     - Names: an acronym in a mixed-case name one word in UpperCamelCase (C-CASE); `to_` for
       a conversion that costs work and consumes no non-`Copy` value, `as_` only for a free
       view (C-CONV); no `get_`, `get` and `get_mut` kept for a keyed or indexed lookup or a
       type's one obvious content (C-GETTER); a homogeneous collection's `iter` and `iter_mut`
       and their types, `'_` needing Rust 1.31 (C-ITER, C-ITER-TY); an inherent constructor,
       usually `new` or `with_…`, or a domain name such as `open` (C-CTOR); one word order for
       a crate's error types, such as verb, object, `Error` (C-WORD-ORDER); a keyword's name
       with `_` or raw, Rust 1.30, never misspelt (Style Guide), `crate`, `self`, `Self` and
       `super` never raw (the Rust Reference's rule, measured).
     - Comments: a crate doc with an example (C-CRATE-DOC); `# Errors`, and `# Panics`, which
       need not list panics in caller-provided code (C-FAILURE); intra-doc links to the items
       a reader may open (C-LINK, Rust 1.48); `//` preferred to `/* */`, a comment usually a
       full sentence (Style Guide).
     - Output: `Debug` on every public type, but for rare exceptions (C-DEBUG); never empty
       (C-DEBUG-NONEMPTY); hex, octal and binary for bit types (C-NUM-FMT).
     - Tests (F6, owner decision 2): no test tool, runner or assertion library named, and no
       naming convention depends on one; how the sources name and write tests: a doc example
       on each public item, within reason, or a link to one on another item (C-EXAMPLE); `?`,
       one way being a hidden `main` returning the item's own error, Rust 1.26
       (C-QUESTION-MARK); an example shows why (C-EXAMPLE). One sentence says the sources set
       no convention for naming or placing other tests and leaves those and the runner to the
       project's own page; verify line 5 requires the Tests section, prose and table, word for
       word, and refuses `cargo test`, `nextest` and `rustdoc` anywhere on the page. Verify line 4 requires each of the six
       tables to open on `| Pattern | Before | After |` followed by its delimiter row, and every
       row to fill all three cells.

     Every example is koryph's own: no before and after repeats a source's pair.

     None is one a listed tool reports (see [Trial](#trial)). Left out because rustc or clippy
     reports them at the pinned toolchain with `-D warnings`: casing of types, functions and
     constants (rustc's `nonstandard_style` lints); an inherent `into_iter` in place of
     `IntoIterator` (`should_implement_trait`); `Result<_, ()>` (`result_unit_err`); `&Vec<T>`
     arguments (`ptr_arg`, C-GENERIC's example); `new` without `Default`
     (`new_without_default`); the Style Guide's expression over late initialisation
     (`needless_late_init`); a `# Safety` section (`missing_safety_doc`); `impl Into`
     (`from_over_into`, C-CONV-TRAITS); the receivers of `as_`, `to_` and `into_`, `into_`
     taking `self` (`wrong_self_convention`), so the conversion row states only the cost, which
     no lint sees. The acronym row stays, narrowed to mixed case: under default settings
     clippy's `upper_case_acronyms` reports only a private name that is all capitals, such as
     `UUID`, never `HTTPClient` or a public name.

   - **Checks** (F9, AC25, AC26): `koryph fmt` has no built-in Rust formatter (`format.go`
     `kinds`: shfmt, nixfmt, mdformat), so both tools are `[[tool]]` entries, ready to copy,
     with the checks F11 names and a write limited to the given paths:

     ```toml
     [[tool]]
     name = "rustfmt"
     glob = "*.rs"
     check = ["bash", "-c", "cargo fmt --check", "rustfmt"]
     write = [
       "bash",
       "-c",
       'for f; do out=$(rustfmt --edition 2024 <"$f" && echo .) || exit; printf %s "${out%.}" >"$f"; done',
       "rustfmt",
     ]

     [[tool]]
     name = "clippy"
     check = ["cargo", "clippy", "--", "-D", "warnings"]
     ```

     The page says before the block that each check exits other than 0 on a finding
     (`cargo fmt --check` 1, `cargo clippy` 101); what each check covers, run from the
     project's top: `cargo fmt --check` every package of the workspace there, `cargo clippy`
     Cargo's default package selection there (`workspace.default-members` when set, else the
     package there, else every member); that the write is run on the paths the plan covers,
     `koryph fmt <paths>`, never on the whole project, and formats only those, all at one
     edition and with the top's `rustfmt.toml`, its `2024` changed to the project's `edition`,
     and a project whose packages differ in edition or in `rustfmt.toml` writes its own entry
     (F9).

     Why this shape, each measured (see [Trial](#trial)):

     - The checks: `cargo fmt` reads each package's `edition`, and plain `rustfmt` does not
       (it parses as 2015 and refuses an `async fn`); `cargo fmt` refuses a file argument
       (`unexpected argument 'src/a.rs'`). The `bash -c` wrapper, as the Go guide's `go fix`
       check, drops the paths `koryph lint` appends.
     - The write: `cargo fmt` and `cargo fmt -- <file>` format the whole crate, and
       `rustfmt <file>` formats every module the file declares with `mod` as well (given
       `src/lib.rs`, it rewrote an unformatted `src/b.rs`). rustfmt reading standard input
       follows no `mod`, so the loop writes each given file and nothing else; `|| exit` stops
       on rustfmt's error and leaves that file as it was. `$(...)` drops trailing newlines, so
       the `echo .` after rustfmt and `${out%.}` keep its output byte for byte: with
       `disable_all_formatting = true`, which rustfmt honours on standard input, three trailing
       newlines stay three (verify line 6). `--edition` is needed because rustfmt alone parses
       as 2015. rustfmt's `skip_children` is unstable and left out.
     - The glob keeps the entry in `koryph fmt <paths>`, which leaves out a tool without one
       (`fmtFiles`). No `commit = true`: the commit hooks run in a scratch copy of the staged
       files, which need not hold `Cargo.toml`. clippy has no `write`; the spec names no Rust
       fixer.

   - **For reviewers** (F21): the Go guide's sentence, linking `../review.md#verdict`.

   - **Sources** (F8, F11): a numbered list in the order of authority, each linked:

     1. [rustfmt](https://github.com/rust-lang/rustfmt): its output;
     2. [The Rust Style Guide](https://doc.rust-lang.org/style-guide/), rustfmt's reference for
        the default style;
     3. [The Rust API Guidelines](https://rust-lang.github.io/api-guidelines/).

     Then one line linking Microsoft's
     [Pragmatic Rust Guidelines](https://microsoft.github.io/rust-guidelines/) as linked, not
     loaded, being too long to load. No licence is named. Verify line 7 holds these URLs in
     this order, the first three and only those as the numbered list, and the Authority
     sentence that the project's own page wins; it refuses `adapt`, `CC BY`, the word `MIT` and
     `licence` or `license`, in any case, on every line but the SPDX licence comment, and
     requires both SPDX comments of the Apache-2.0 header whole, holder included (AC31).

## Expected size

0 added product lines; `size: 1` because approve takes a positive number, as row 6 says.
The [Trial page](#trial-page) is 125 lines (docs, `*.md`).

The page is 125 lines, over F10's "about 100" (N1, not gating), and kept: 38 are the six
parts' tables, 26 pattern rows and their heads; 16 the `toml` block, whose `write` takes six
lines to stay within `koryph lint`'s width of 120 in the `koryph.toml` it is copied into.
Every row is one the spec's parts call for and no listed tool reports.

## Trial

**This cycle**: the [Trial page](#trial-page) (SHA-256 `5426073d…182b`), which differs from
page `52cbf517…dd8c` only in the feature row's prose, now naming the default feature `std`, as
`assets/docs/guides/rust.md` in a scratch clone of `a2931df`, not committed. `koryph fmt`
leaves the page unchanged; verify lines 3, 4, 5 and 7, run with `sh` from the clone's top in
`nix develop`, exit 0; the eight verify lines parse and pass `sh -n` as below.

**The cycle before**, whose evidence the rest of this section gives but where it names another
page: a scratch clone of `a2931df` with 0134's trial page and trial test added (see the
preconditions) and page `52cbf517…dd8c` as `assets/docs/guides/rust.md`, staged, not
committed. Tools from the pinned nixpkgs,
`nix build --inputs-from . nixpkgs#cargo nixpkgs#rustc nixpkgs#clippy nixpkgs#rustfmt`:
`rustc 1.99.1`, `cargo 1.99.0`, `clippy 0.1.99`, `rustfmt 1.10.0`.

**Verify lines**, parsed from the front matter with `go.yaml.in/yaml/v3`: eight plain strings,
each passing `sh -n`. Run with `sh` from the clone's top in `nix develop`, with `koryph` built
from the clone first on `PATH`: lines 1 and 3 to 8 exit 0; line 8 builds 34 pages, among them
`guides/go/` and `guides/rust/`. Line 2 runs the whole suite, which that cycle did not run on
a loaded host; `go test -count=1 -run 'TestGuides$|TestBudget' -v ./internal/engine` passes, with
`--- PASS: TestGuides` and `    --- PASS: TestGuides/docs/guides/rust.md`, the two lines line 2
reads, and `TestBudget` passes beside it.

**Every before and after built**, on the earlier page `8bbeb9ad…fbdf`, whose tables are this
page's but for the feature row (its before then also held `no-std = []`, its after
`std = []` with `default = ["std"]`, cut as the source's own example; what is left is a subset),
and whose `toml` block's `write` differed: one crate holding each before of
the page's 26 rows and one holding each after, at edition 2024. On both, `cargo fmt --check`
exits 0 and `cargo clippy -- -D warnings` exits 0; the befores' two doc tests and the afters'
three (the crate doc, `parse` with its hidden `main` returning `ParsePortError`, `Config`'s
`clone`) pass under `cargo test --doc`. The conversion row's `as_hex` and `to_hex`, both
`&self -> String`, and the getter row's `get_number` pass clippy: no lint sees them. `r#crate`,
`r#self`, `r#Self` and `r#super` each fail to compile (`` `crate` cannot be a raw identifier ``),
so the keyword row names them and its example uses `type`.

**The write keeps rustfmt's output byte for byte**: with `disable_all_formatting = true` in
`rustfmt.toml`, `printf 'fn x() {}\n\n\n' | rustfmt --edition 2024` prints the three
newlines; with the default configuration it prints one, and for an empty input one newline.

**Guide checks**, each mutation of the page exiting non-zero on the line named. The cycle
before, on page `52cbf517…dd8c`, line 7 (the page as written exits 0): `License: Apache-2.0.`
added to the Style Guide's citation, `(mit or Apache-2.0)` added to item 3, `LICENCE: none.`
added (each exit 1; the previous `! grep -qE '[Aa]dapt|CC BY|MIT|licen[cs]e'` exits 0 on all
three); `Adapted: ` put before the Authority prose (exit 1). The cycle before that, on page
`f762dc03…c63a`, which differs from `52cbf517…dd8c` only in the feature row and the Checks
prose's sentence on the write:

- Line 3: Tests renamed Testing (exit 1).
- Line 4: the Packages delimiter row cut, then `koryph fmt` (exit 1); `(Rust 1.31)` removed
  (exit 1).
- Line 5: "Run cargo test." added to the Tests prose (exit 1).
- Line 6, each a change to the page's `toml` block (the fixture's `koryph.toml`): the write's
  loop body put back to the previous `out=$(rustfmt --edition 2024 <"$f") && echo "$out" >"$f"`
  (exit 1 at the last `cmp`: three trailing newlines made one); `"${out%.}"` made `"$out"`
  (exit 1: a `.` left at the end of each file); `--edition 2024` cut (exit 4,
  `rustfmt failed`); the `write` on one line, 130 wide (exit 3: `koryph lint` refuses its
  `koryph.toml:5` as wider than `lint.width` 120).
- Line 7: Microsoft's line made item 4, with and without `koryph fmt`, which puts its link on
  the item's second line (exit 1; before that cycle's change to line 7, which reads a numbered
  item's every line, both exit 0); the blank line between item 3 and Microsoft's line cut
  (exit 1); the override reversed (exit 1); the copyright holder blanked (exit 1).

Earlier cycles, on page `8bbeb9ad…fbdf` and the verify lines then (lines 3, 4, 5 and 7 read
the tables, prose and sources this page keeps): line 3, For reviewers or Output renamed; line
4, a table's `Pattern` or `Before` label changed, the Tests table's head row cut, a before cell
emptied, `(Rust 1.30)` removed; line 5, the version sentence changed, `` `/// # Examples` ``
moved from the Tests table to the Names table, "run every test with Bazel" added to a Tests
row or the Tests prose, `r#type` made `r#crate`, " or in `rustfmt.toml`" cut; line 7, the
licence comment cut, `(MIT or Apache-2.0)` added. On page `dccf2e33…1d5c`, whose checks are
this page's: line 6 with the rustfmt or clippy check made `["true"]` (exit 1); the write made
`["true"]` or the glob removed (exit 1 at `git diff`); the write made
`["bash", "-c", "cargo fmt", "rustfmt"]` or `["rustfmt", "--edition", "2024"]` (exit 1 at
`cmp`: the unformatted `src/b.rs` rewritten); the check made `["cargo", "fmt", "--check"]` or
`["rustfmt", "--check"]` (exit 3); clippy's check made
`["cargo", "clippy", "--", "-D", "clippy::manual_is_multiple_of"]` (exit 1); a missing nixpkgs
attribute in line 6's `nix build` (exit 1 at `rp=`).

Line 6's fixture: a crate `fx`, edition 2024, with `src/a.rs` (an `async fn`, which rustfmt's
default 2015 edition refuses; Rust 1.39, under the fixture's `rust-version`) and `src/b.rs`,
committed unsigned with `GIT_CONFIG_GLOBAL=/dev/null`; `CARGO_HOME` and `CARGO_TARGET_DIR`
under the temporary folder, so nothing is fetched and `koryph lint` reads no build output. It
first requires both checks' arguments as F11 names them in the page's `toml` block, then runs,
in order: `koryph lint` passes; `src/a.rs` on one line and `src/b.rs` on one line, a copy of it
kept, and `src/lib.rs`'s two `mod` lines on one line fail it with
`files are not formatted by rustfmt`; `koryph fmt src/a.rs src/lib.rs` restores both given
files exactly (`git diff --quiet -- src/a.rs src/lib.rs`) and leaves `src/b.rs`, which
`src/lib.rs` declares, byte for byte as it was (`cmp`); `src/b.rs` restored, `koryph lint`
passes; a `x % 2 == 0` appended to `src/b.rs` fails `koryph lint` with `files fail clippy` and
nothing of rustfmt; `rust-version = "1.86"` then passes it, the Version part's claim; last, with
`disable_all_formatting = true` in `rustfmt.toml`, `koryph fmt src/b.rs` leaves a `src/b.rs`
ending in three newlines byte for byte as it was (`cmp`).

## Risks

- **Line 6 needs the Rust toolchain from the nix store**, as 0134's line 7 needs `go-tools`;
  koryph's dev shell holds no Rust, and the first run fetches it from the binary cache.
- **A rustfmt release that formats differently** makes `cargo fmt --check` fail on files the
  work did not touch; `koryph lint` on the base then fails too, which shows it.
- **The page is 125 lines**, over F10's "about 100" (N1, not gating); see
  [Expected size](#expected-size).
- Known limit: the rustfmt entry runs at the top of the project, so a Cargo workspace below it
  needs a `Cargo.toml` there or a project's own entry; the write reads that top's
  `rustfmt.toml` (measured: `max_width = 40` there applied), not one nearer the file, which the
  page's Checks part states.
- [`docs/user/config.md`](../docs/user/config.md) shows a rustfmt example with
  `--edition 2021` and a clippy one with `--deny warnings`, different from this page; it is not
  in `files:` (see [Decisions](#decisions)).

## Decisions

The owner's rules, 2026-12-15, as 0168 wrote them into the spec:

1. **Order of authority** (F11): for every guide but Go's, the formatter's output, then its
   language maintainers' own guides, then the other guide F11 cites for it, in the order the
   table lists them; a rank with no guide is skipped. Go keeps its own order. Both of Rust's
   cited sources are its maintainers' own and Rust has no other, so: rustfmt's output, then
   the Rust Style Guide, then the Rust API Guidelines; Microsoft's is linked only.
2. **Tests** (F6): every guide but Go's names no test tool, runner or assertion library,
   except a runner where a naming convention depends on it, and then says so. It says how
   tests are named and written where its sources give that guidance, and says so where they
   give none.
3. **Parts** (F10): every guide keeps the six parts and may add one its language needs.
4. **Words and scope** (F8, F11): each guide in koryph's own words, adapting no source; five
   active guides, Rust among them, and Python and JavaScript parked.
5. **Every other open question**: the draft's own proposal stands, as below.

The draft's proposals, accepted under rule 5:

1. **Output and Tests**: Output holds the API Guidelines' `Debug` and formatting traits, Tests
   their doc-example rules. No source beyond F11's is added, so the page states that its
   sources set no convention for other tests.
2. **Parts**: Rust adds none; every pattern fits one of the six.
3. **No fixer**: neither `cargo clippy --fix` nor `cargo fix` is listed.
4. **The rustfmt write**: the `bash` loop of `rustfmt --edition 2024` over standard input,
   writing rustfmt's output byte for byte, the reader setting the project's one `edition`.
5. **clippy's scope**: F11's commands as they are, their scope stated.
6. **`covers:`**: `*.rs` and `Cargo.toml`.
7. **`docs/user/config.md`'s example**: aligned by another plan.
8. **Toolchain**: the pinned nixpkgs' Rust, 1.99.1.

## Trial page

`assets/docs/guides/rust.md` as approval will run it (SHA-256 `5426073d…182b`, 125 lines), for
the review of AC5 and of its originality.

````markdown
---
covers: ['*.rs', Cargo.toml]
description: How to write Rust's crates, errors, names, doc comments, Debug output and doc tests where rustfmt and clippy say nothing.
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Rust

## Authority

This page states its [sources](#sources) in koryph's own words and copies none of their text.
Where they differ, the one listed first wins; the project's own page wins over all of them.

## Version

Written for Rust 1.99 and the 2024 edition. A project declares its oldest supported Rust as
`rust-version` and its edition as `edition`, both in `Cargo.toml`: write only what those allow.
By default clippy takes `rust-version` as the oldest Rust for the lints that consult it and holds
back their suggestions that need a newer one, so this page repeats none of clippy's.

## Packages

| Pattern                                                                                                                                       | Before                                             | After                                                                       |
| --------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------- | --------------------------------------------------------------------------- |
| A feature is named for what it adds, and only adds: standard-library support is a default feature named `std`, never a switch that removes it | `with-tls = []`                                    | `tls = []`                                                                  |
| A module lives where `mod` looks for it; avoid `#[path]` where you can                                                                        | `#[path = "util/net.rs"] mod net;`                 | `mod net;`, in `src/net.rs`                                                 |
| A field is private unless the type is plain data                                                                                              | `pub struct Port { pub number: u16 }`              | `pub struct Port { number: u16 }` with `pub fn number(&self) -> u16`        |
| What callers cannot use stays out of the public API (Rust 1.18)                                                                               | `pub fn parse_header` called only inside the crate | `pub(crate) fn parse_header`                                                |
| A public type implements the common traits that fit it from the start                                                                         | `pub struct Version { major: u32 }` with no derive | `#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, PartialOrd, Ord)]` on it |

## Errors

| Pattern                                                                                                                         | Before                                                  | After                                                                                            |
| ------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| A public function's error type implements `std::error::Error`, `Send` and `Sync`: an existing one that fits, or the crate's own | `pub fn parse(s: &str) -> Result<Port, String>`         | `pub fn parse(s: &str) -> Result<Port, ParsePortError>`, with `impl Error for ParsePortError {}` |
| An error's `Display` is short and lowercase, with no closing punctuation                                                        | `write!(f, "Invalid port number.")`                     | `write!(f, "invalid port number")`                                                               |
| A destructor never fails; a close that can fail or block is a method                                                            | `fn drop(&mut self) { self.file.sync_all().unwrap(); }` | `fn close(self) -> io::Result<()>` that calls `sync_all`; `drop` neither syncs nor fails         |
| An argument is checked by its type where it can be                                                                              | `pub fn listen(port: u32)` that casts with `as u16`     | `pub fn listen(port: u16)`                                                                       |

## Names

| Pattern                                                                                                                        | Before                                              | After                        |
| ------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------- | ---------------------------- |
| An acronym in a mixed-case name is one word in UpperCamelCase                                                                  | `HTTPClient`                                        | `HttpClient`                 |
| A conversion that costs work and does not consume a non-`Copy` value is `to_`; `as_` is only a free view                       | `fn as_hex(&self) -> String` that formats the bytes | `fn to_hex(&self) -> String` |
| A getter is the field's name, no `get_`; `get` and `get_mut` are for a keyed or indexed lookup or a type's one obvious content | `fn get_number(&self) -> u16`                       | `fn number(&self) -> u16`    |
| A homogeneous collection's iterator methods are `iter` and `iter_mut`, returning `Iter` and `IterMut` (Rust 1.31)              | `fn elements(&self) -> Elements<'_>`                | `fn iter(&self) -> Iter<'_>` |
| A constructor is an inherent associated function, usually `new` or `with_…`, or a name from the domain such as `open`          | `pub fn make_buffer(cap: usize) -> Buffer`          | `Buffer::with_capacity(cap)` |
| A crate's error types share one word order, such as verb, object, `Error`                                                      | `ConfigLoadError` beside `ParsePortError`           | `LoadConfigError`            |
| A name a keyword takes ends in `_` or is raw (Rust 1.30), which `crate`, `self`, `Self` and `super` cannot be; never misspelt  | `typ`                                               | `type_` or `r#type`          |

## Comments

| Pattern                                                                                                                              | Before                              | After                                                         |
| ------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------- | ------------------------------------------------------------- |
| The crate root's `//!` says what the crate is for and shows an example                                                               | `lib.rs` opening on its `use` lines | `//! Parses and prints ports.`, then an example               |
| A fallible function's doc has `# Errors`; one that can panic has `# Panics`, which need not list panics in code the caller passes in | `/// Opens the store.` alone        | `/// Opens the store.`, then `/// # Errors` and when it fails |
| Prose links the items a reader may want to open, by intra-doc link (Rust 1.48)                                                       | `` /// Returns a `Port`. ``         | `` /// Returns a [`Port`]. ``                                 |
| Prefer `//` line comments to `/* */`; a comment is usually a full sentence                                                           | `/* retry once */` above a call     | `// Retry once: the first read can see a stale cache.`        |

## Output

| Pattern                                                        | Before                                      | After                                                           |
| -------------------------------------------------------------- | ------------------------------------------- | --------------------------------------------------------------- |
| Every public type implements `Debug`, but for rare exceptions  | `pub struct Config { name: String }`        | `#[derive(Debug)]` on it                                        |
| `Debug` never prints nothing                                   | `Ok(())` in `fmt` for an empty value        | `f.write_str("[]")`                                             |
| A number type that wraps bits formats as hex, octal and binary | `pub struct Mode(u32)` with `Display` alone | `LowerHex`, `UpperHex`, `Octal` and `Binary` implemented for it |

## Tests

These sources write tests as doc examples and set no convention for naming or placing other
tests. The project's own page names the runner and any such convention.

| Pattern                                                                                               | Before                              | After                                                                                            |
| ----------------------------------------------------------------------------------------------------- | ----------------------------------- | ------------------------------------------------------------------------------------------------ |
| Each public item has an example in its doc, within reason, or links to one on another item            | `pub fn parse` with no example      | `/// # Examples` and a code block that calls `parse`                                             |
| An example handles errors with `?`; one way is a hidden `main` returning the item's error (Rust 1.26) | `/// let p = parse("80").unwrap();` | `/// # fn main() -> Result<(), ParsePortError> {`, `/// let p = parse("80")?;`, `/// # Ok(()) }` |
| An example shows why to call the item, not only how                                                   | `/// let b = a.clone();`            | `/// let before = config.clone();`, then `config` changed and `before` kept                      |

## Checks

`koryph fmt` has no built-in Rust formatter, so each tool is a `[[tool]]` entry to copy into
`koryph.toml`; each check exits other than 0 on a finding. Run from the project's top,
`cargo fmt --check` covers every package of the Cargo workspace there, and `cargo clippy`
Cargo's default package selection: `workspace.default-members` when set, else the package there,
else every member. Run the write on the paths the plan covers, `koryph fmt <paths>`, never on
the whole project. It formats only those, each read on standard input so rustfmt follows no
`mod`, all at one edition and with the `rustfmt.toml` at the project's top: change its `2024` to
the project's `edition`. A project whose packages differ in edition or in `rustfmt.toml` writes
its own entry.

```toml
[[tool]]
name = "rustfmt"
glob = "*.rs"
check = ["bash", "-c", "cargo fmt --check", "rustfmt"]
write = [
  "bash",
  "-c",
  'for f; do out=$(rustfmt --edition 2024 <"$f" && echo .) || exit; printf %s "${out%.}" >"$f"; done',
  "rustfmt",
]

[[tool]]
name = "clippy"
check = ["cargo", "clippy", "--", "-D", "warnings"]
```

## For reviewers

No tool above sees the patterns on this page, or a habit brought over from another language: a
reviewer records a departure as a finding that does not gate ([verdict](../review.md#verdict)).

## Sources

1. [rustfmt](https://github.com/rust-lang/rustfmt): its output.
2. [The Rust Style Guide](https://doc.rust-lang.org/style-guide/), rustfmt's reference for the
   default style.
3. [The Rust API Guidelines](https://rust-lang.github.io/api-guidelines/).

Linked, not loaded, being too long to load: Microsoft's
[Pragmatic Rust Guidelines](https://microsoft.github.io/rust-guidelines/).
````
