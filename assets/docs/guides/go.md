---
covers: ['*.go', go.mod, go.work]
description: How to write Go's packages, errors, names, comments, output and tests where gofmt, go vet, staticcheck and go fix say nothing.
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Go

## Authority

This page states its [sources](#sources) in koryph's own words and copies none of their text.
Where they differ, the one listed first wins; the project's own page wins over all of them.

## Version

Written for Go 1.27. A project declares its Go version in the `go` line of `go.mod`: write only
what that version allows. `go fix` moves code to the newer forms that version allows, so this
page lists none of them.

## Packages

| Pattern                                                                                                                                                                              | Before                                                      | After                                                                                                   |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| A package is named for what it gives callers, and its names do not repeat it                                                                                                         | `package utils`, `utils.LoadConfig`                         | `package config`, `config.Load`                                                                         |
| A lone command may sit at the module root; `cmd/<name>/` is the usual home for several, or beside importable packages; code no other module imports lives in `internal/`             | `pkg/common/`                                               | `internal/plan/`                                                                                        |
| The caller declares the interface, with only the methods it calls                                                                                                                    | `NewRepo` returns `type Repo interface{...}`                | `NewRepo` returns `*Repo`; the caller declares `type finder interface{ Find(id string) (User, error) }` |
| No mutable package state: dependencies are passed in; `init()` only for deterministic setup that cannot fail, such as fixed values or registration, with no I/O or environment reads | `var client *http.Client; func init() { client = build() }` | `func NewFetcher(c *http.Client) *Fetcher`                                                              |

## Errors

| Pattern                                                                                                          | Before                                                          | After                                                                      |
| ---------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `%w` (Go 1.13) only where callers are meant to test the cause with `errors.Is` or `errors.As`                    | `fmt.Errorf("open store: %w", err)`, exposing an internal error | `fmt.Errorf("open store: %v", err)`                                        |
| An error is handled once: returned or logged                                                                     | `log.Println(err); return err`                                  | `return fmt.Errorf("load %s: %v", name, err)`                              |
| The error is handled first and returns; the main path stays at the left margin                                   | `if err == nil { ... } else { return err }`                     | `if err != nil { return err }`, then the main path                         |
| Only `main` exits, through a `run` that returns an error; nothing else calls `os.Exit` or `log.Fatal`            | `log.Fatal(err)` in a library                                   | `if err := run(); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }` |
| `panic` marks a programming bug; a `MustX` function runs only at start-up; a test helper calls `t.Fatal` instead | `panic(err)` on bad input                                       | `return fmt.Errorf("parse %q: %v", s, err)`                                |

## Names

| Pattern                                                                               | Before                                                   | After                        |
| ------------------------------------------------------------------------------------- | -------------------------------------------------------- | ---------------------------- |
| An initialism keeps one case inside MixedCaps                                         | `httpUrl`, `userId`                                      | `httpURL`, `userID`          |
| A getter has no `Get` prefix                                                          | `func (c *Cart) GetTotal() int`                          | `func (c *Cart) Total() int` |
| Every method of a type calls its receiver by the same short name, taken from the type | `func (ledger *Ledger) Add()`, `func (lg *Ledger) Sum()` | `l` in both                  |

## Comments

| Pattern                                                                                                                                                                                    | Before               | After                                        |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------- | -------------------------------------------- |
| Each package and exported name has a doc comment: an exported name's begins with the name, a library package's with `Package <name>`, a command's with the program's name and what it does | `// handles loading` | `// Load reads the settings from r.`         |
| A comment says why; the code shows what                                                                                                                                                    | `// add one to n`    | `// n counts from one: zero means no limit.` |

## Output

| Pattern                                                                                                     | Before                                        | After                                                 |
| ----------------------------------------------------------------------------------------------------------- | --------------------------------------------- | ----------------------------------------------------- |
| Results go to standard output; diagnostics go to standard error unless the user chooses another destination | `fmt.Println("warning: cache missing")`       | `fmt.Fprintln(os.Stderr, "warning: cache missing")`   |
| Diagnostics go through `log/slog` (Go 1.21) with key-value attributes                                       | `log.Printf("fetch %s failed: %v", url, err)` | `logger.Warn("fetch failed", "url", url, "err", err)` |
| A library logs only to a logger its caller hands it                                                         | `slog.Info(...)` in a library                 | `func NewClient(logger *slog.Logger) *Client`         |

## Tests

Tests use Go's `testing` package alone and no assertion library. A project that chose one says
so in its own page.

| Pattern                                                                                  | Before                              | After                                                                     |
| ---------------------------------------------------------------------------------------- | ----------------------------------- | ------------------------------------------------------------------------- |
| Values are compared with plain Go                                                        | `assertEqual(t, got, want)`         | `if got != want { t.Errorf(...) }`                                        |
| A failure names the call, its result and the expected value                              | `t.Error("bad output")`             | `t.Errorf("Split(%q) = %q, want %q", in, got, want)`                      |
| Cases that share one body are a table run with `t.Run`; cases that differ share a helper | the same body pasted for each input | `for _, tc := range tests { t.Run(tc.name, func(t *testing.T) { ... }) }` |
| `t.Error` reports and goes on; `t.Fatal` only when later checks cannot run               | `t.Fatalf` on the first wrong field | `t.Errorf`, so the other fields are still checked                         |
| Test inputs live in `testdata/`                                                          | `fixtures/input.json`               | `testdata/input.json`                                                     |

## Checks

`koryph fmt` has no built-in Go formatter, so each tool is a `[[tool]]` entry to copy into
`koryph.toml`; each check exits 1 on a finding. go vet, staticcheck and go fix run on `work`:
every package of the module, or of each module `go.work` uses. gofmt runs on the `*.go` paths it
is given, as Git lists them, `testdata/` included, which the package checks skip. `go fix` works
on packages, not files: its write fixes the packages that hold the given files and keeps only
those files' changes.
Run the writes on the paths the plan covers, `koryph fmt <paths>`, never on the whole project.

```toml
[[tool]]
name = "gofmt"
glob = "*.go"
check = ["gofmt", "-d"]
write = ["gofmt", "-w"]

[[tool]]
name = "go vet"
check = ["go", "vet", "work"]

[[tool]]
name = "staticcheck"
check = ["staticcheck", "work"]

[[tool]]
name = "go fix"
glob = "*.go"
check = ["bash", "-c", "go fix -diff work", "go fix"]
write = [
  "bash",
  "-c",
  '''
dirs=$(go list -e -f '{{.Dir}}' work) || exit
diff=$(printf '%s\n' "$dirs" | awk -v top="$PWD" '
  BEGIN { for (i = 1; i < ARGC; i++) { d = ARGV[i]; if (!sub(/\/[^\/]*$/, "", d)) d = "."; want[d] } ARGC = 1 }
  { d = $0 == top ? "." : substr($0, length(top) + 2) } d in want { print d }' "$@" | while read -r d; do
  err=$(go fix -diff "./$d" 2>&1 >&3 | grep -v '^go: downloading ')
  [ -z "$err" ] || { printf '%s\n' "$err" >&2; exit 1; }
done 3>&1) || exit
printf '%s\n' "$diff" |
  awk -v top="$PWD/" 'BEGIN { for (i = 1; i < ARGC; i++) want[ARGV[i]]; ARGC = 1 }
    /^(---|\+\+\+) \/.* \((old|new)\)$/ {
      $0 = $1 " " substr($2, length(top) + 1); if ($1 == "---") keep = $2 in want }
    keep' "$@" | patch -s -p0
''',
  "go fix",
]
```

## For reviewers

No tool above sees the patterns on this page, or a habit brought over from another language: a
reviewer records a departure as a finding that does not gate ([verdict](../review.md#verdict)).

## Sources

1. [gofmt](https://pkg.go.dev/cmd/gofmt): its output.
2. [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and
   [Google's Go Style Guide](https://google.github.io/styleguide/go/).
3. [Effective Go](https://go.dev/doc/effective_go), from 2009 and silent on generics and
   modules; beside it, go.dev's pages on [module layout](https://go.dev/doc/modules/layout),
   [errors](https://go.dev/blog/go1.13-errors), [`log/slog`](https://go.dev/blog/slog) and
   [table-driven tests](https://go.dev/wiki/TableDrivenTests).
4. [Uber's Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md), only where
   the others say nothing.

Read and cited, neither shipped nor run by koryph: JetBrains'
[go-modern-guidelines](https://github.com/JetBrains/go-modern-guidelines).
