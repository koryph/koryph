---
issue: none
spec: specs/engine.md
status: approved
size: 204
files:
  - internal/job/files.go
  - internal/job/job.go
  - internal/job/remote.go
  - internal/job/remote_test.go
  - internal/cli/command.go
  - internal/cli/commands.go
  - internal/cli/remote_test.go
  - internal/cli/help_test.go
  - assets/koryph.mk
  - assets/docs/compute.md
  - docs/user/install.md
  - docs/dev/architecture.md
  - specs/engine.md
skills: []
verify:
  - make lint
  - go test -count=1 -timeout 30m -v ./...
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0214: koryph remote brings a directory back

A job's clone is removed when it ends, and its traces, videos and logs with it. `koryph remote TARGET HOST PLATFORM DIR`
brings `DIR` back, pass or fail. Spec: engine UC13, AC33. Its files are disjoint from 0213's.

## Decided before this plan

- **By the owner, 2026-12-21,** relayed by the coordinating session: the files go into the worktree's own git directory.
  koryph replaces them on each run, so it must own the place: in the worktree it would delete the user's files, and
  would need an ignore rule. The path is `koryph/remote/TARGET/HOST/`, since one target runs on several hosts at once.
- **By the coordinating session, open to the owner's change:** at most 1 GiB comes back (`filesLimit`).
- The archive uses the connection the job already has, so the host's one trap still removes everything. A second
  connection would need the job's directory to outlive the job.

## Evidence

The prototype passed the tests below. On 2026-12-21, on an x86_64 Ubuntu host of the pool, it brought a directory back
from a passing and from a failing target, each with its status, and refused the clone's `.git`, keeping the last files.

## Steps

One commit for the code and its tests, one for the docs, one that ticks AC33.

1. **The job script** (`jobScript`): a third argument, `files`. Empty: as today. Else the target's standard output goes
   to standard error. Then the script makes the directory when it is absent, so that one it cannot enter is told from
   none; finds its physical path (`cd` and `pwd -P`) and refuses one that is the clone itself, in its `.git` or outside
   it; sends `tar` of the directory, in blocks of one, so nothing follows the archive but the line
   `koryph: end of files`; and exits with the target's status.

2. **`Remote`:** a last parameter `dir`, cleaned (`filepath.Clean`) and refused before anything is sent unless it is
   empty, or `filepath.IsLocal`, not the project itself, and of letters, digits, `_`, `.`, `/` and `-`. `named`, a
   helper in `job.go` that also refuses `.` and `..`, now checks the names of jobs, of targets and, given a `DIR`, of
   the host.

3. **`internal/job/files.go`:** `newFiles` makes a fresh directory beside the kept one, owner-only, before the bundle
   starts. `keep` takes the existing `lock` on `koryph/remote.lock` and
   replaces the kept directory by a rename.

4. **`unpack(top, from, limit)`:** `archive/tar` into an `os.Root`, directories and regular files only. An error over
   the limit, and `errCut` unless exactly the end line follows the archive, so a transfer cut short is never kept.

5. **`job`,** given `dir`:

   | How it ended                          | The kept files | Exit status  |
   | ------------------------------------- | -------------- | ------------ |
   | the target passed or failed, all came | replaced       | the target's |
   | `ssh` failed (255), cutting them off  | as they were   | 3            |
   | the files did not all come            | as they were   | 4            |

6. **`koryph remote`'s operand and help;** `DIR` in `koryph.mk`'s `remote` and in the include's table in `install.md`.

7. **Docs:** `compute.md`, as below; `architecture.md`: E19 gains "given DIR, a tar of it back on standard output".

   ```markdown
   `DIR`, a directory below the project's that the target writes, comes back whether the target passed or failed: its files
   are then in `koryph/remote/TARGET/HOST/` of the worktree's own git directory, where git tracks none and removing the
   worktree removes them. koryph prints the place. They replace the last such job's only once all have arrived; until then,
   and when more than 1 GiB or a cut connection stops them, the last ones stay and the command fails. All the target prints
   goes to standard error. Links are left out.
   ```

   Its host rules gain: "`DIR` needs `tar`, on `local` too."

8. **Tests,** in the existing rigs; the `ssh` stub gains `$SSH_RUN`, which runs the command it is given, so the quoting
   is tested too. The reviewer finds these passed in `verify:`'s output, the first four in `TestRemote`, from a linked
   worktree:

   - a directory comes back over ssh, pass or fail, and all else is on standard error: twice, each with its own file;
   - files that do not come back leave the last ones: ssh fails, the job is cut short, and a directory that a link leads
     out, that cannot be entered or that is a file;
   - a job that leaves no such directory replaces them with none;
   - a directory outside the project, or the project, is refused;
   - `TestUnpackStaysUnderItsDirectory`: an archive that is `limit` bytes long, one a byte over, one naming `../out`,
     one with a link, one cut short, one with more after its end, and none at all.
   - `TestOperands` holds that an operand past the last is ignored: its `remote` row gains one empty operand, as the
     fourth is now `DIR`.

9. **Spec:** tick AC33.

## Why koryph, not Orca

Orca does not run compute jobs; `koryph remote` does (decision 0002).

## Expected size

`size: 204`, measured on the prototype: `assets/koryph.mk` 2, `internal/cli/command.go` 1, `internal/cli/commands.go` 4,
`internal/job/files.go` 110, `internal/job/job.go` 4, `internal/job/remote.go` 83. Tests about 107 lines.

## Known limits

- Two jobs of one target on one host from one worktree at once: the files of the one that ends later stay.
- An archive over the limit whose cut then makes `ssh` itself fail exits 4 too; no test shows it.
- A shell start-up file on the host that prints to standard output spoils the archive: the command fails, saying so.
- koryph's own dev shell runs its last release, so its plans use `go run ./cmd/koryph remote` for `DIR` until it pins
  the first release that has it.
