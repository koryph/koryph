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

Written for Rust 1.100 and the 2024 edition. A project declares its oldest supported Rust as
`rust-version` and its edition as `edition`, both in `Cargo.toml`: write only what those allow.
By default clippy takes `rust-version` as the oldest Rust for the lints that consult it and holds
back their suggestions that need a newer one, so this page repeats none of clippy's.

## Packages

| Pattern                                                                                                                                                             | Before                                             | After                                                                       |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------- | --------------------------------------------------------------------------- |
| A feature is named for what it adds, and only adds: optional standard-library support is a feature named `std`, often on by default, never a switch that removes it | `with-tls = []`                                    | `tls = []`                                                                  |
| A module lives where `mod` looks for it; avoid `#[path]` where you can                                                                                              | `#[path = "util/net.rs"] mod net;`                 | `mod net;`, in `src/net.rs`                                                 |
| A field is private unless the type is plain data                                                                                                                    | `pub struct Port { pub number: u16 }`              | `pub struct Port { number: u16 }` with `pub fn number(&self) -> u16`        |
| What callers cannot use stays out of the public API (Rust 1.18)                                                                                                     | `pub fn parse_header` called only inside the crate | `pub(crate) fn parse_header`                                                |
| A public type implements the common traits that fit it from the start                                                                                               | `pub struct Version { major: u32 }` with no derive | `#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, PartialOrd, Ord)]` on it |

## Errors

| Pattern                                                                                                                                                                                       | Before                                                                | After                                                                                                                             |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| A public function's error type implements `std::error::Error`, `Send` and `Sync`: an existing one that fits, or the crate's own                                                               | `pub fn parse(s: &str) -> Result<Port, String>`                       | `pub fn parse(s: &str) -> Result<Port, ParsePortError>`, with `impl Error for ParsePortError {}`                                  |
| An error's `Display` is lowercase, with no closing punctuation, and usually short                                                                                                             | `write!(f, "Invalid port number.")`                                   | `write!(f, "invalid port number")`                                                                                                |
| A destructor never fails and avoids blocking: a close that can fail or block is a method, and if it is skipped `drop` still tears down, ignoring or logging errors                            | `fn drop(&mut self) { self.file.sync_all().unwrap(); }`               | `fn close(self) -> io::Result<()>` that calls `sync_all`; `drop` still closes, unsynced, and never fails                          |
| A cleanup that one function owes when its scope ends, however it leaves it, is a `DropGuard`, dismissed on success if it is a rollback, not a type made only to implement `Drop` (Rust 1.100) | `struct RemoveTmp(PathBuf)` and its `impl Drop`, used in one function | `let tmp = DropGuard::new(path, \|p\| { let _ = fs::remove_file(p); });`, then `DropGuard::dismiss(tmp)` once the file is renamed |
| Where a trait or a generic asks for an error type and no error can happen, it is `!`, not `Infallible` (Rust 1.100)                                                                           | `type Err = Infallible;`                                              | `type Err = !;`                                                                                                                   |
| An argument is checked by its type where it can be                                                                                                                                            | `pub fn listen(port: u32)` that casts with `as u16`                   | `pub fn listen(port: u16)`                                                                                                        |

## Names

| Pattern                                                                                                                                     | Before                                              | After                        |
| ------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------- | ---------------------------- |
| An acronym in a mixed-case name is one word in UpperCamelCase                                                                               | `HTTPClient`                                        | `HttpClient`                 |
| A conversion that costs work and does not consume a non-`Copy` value is `to_`; `as_` is only a free view                                    | `fn as_hex(&self) -> String` that formats the bytes | `fn to_hex(&self) -> String` |
| A getter is usually the field's name, with no `get_`; `get` and `get_mut` are for a keyed or indexed lookup or a type's one obvious content | `fn get_number(&self) -> u16`                       | `fn number(&self) -> u16`    |
| A homogeneous collection's iterator methods are `iter` and `iter_mut`, returning `Iter` and `IterMut` (Rust 1.31)                           | `fn elements(&self) -> Elements<'_>`                | `fn iter(&self) -> Iter<'_>` |
| A constructor is an inherent associated function, usually `new` or `with_…`, or a name from the domain such as `open`                       | `pub fn make_buffer(cap: usize) -> Buffer`          | `Buffer::with_capacity(cap)` |
| A crate's error types share one word order, such as verb, object, `Error`                                                                   | `ConfigLoadError` beside `ParsePortError`           | `LoadConfigError`            |
| A name a keyword takes ends in `_` or is raw (Rust 1.30), which `crate`, `self`, `Self` and `super` cannot be; never misspelt               | `typ`                                               | `type_` or `r#type`          |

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
4. [The standard library's documentation](https://doc.rust-lang.org/std/), for `!` and `DropGuard`.

Linked, not loaded, being too long to load: Microsoft's
[Pragmatic Rust Guidelines](https://microsoft.github.io/rust-guidelines/).
