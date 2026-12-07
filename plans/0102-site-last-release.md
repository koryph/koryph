---
issue: none
spec: specs/site.md
status: approved
size: 28
files:
  - site/src/pages/index.astro
  - site/release.mjs
  - .github/workflows/site.yml
  - specs/site.md
verify:
  - make lint
  - nix shell --inputs-from . nixpkgs#nodejs --command node --input-type=module -e "import assert from 'node:assert/strict'; import { lastRelease } from './site/release.mjs'; assert.equal(lastRelease(['v0.3.0', 'v0.10.0', 'v0.11.0-rc.1', 'v01.0.0', 'vtest', '']), 'v0.10.0'); assert.throws(() => lastRelease(['v0.11.0-rc.1', 'v01.0.0']), /no release tag/)"
  - d=$(mktemp -d) && git clone -q . "$d" && cd "$d" && koryph enter && echo 7.77.777 >VERSION && make site-build && tag=$(git for-each-ref --sort=-version:refname --format='%(refname:short)' 'refs/tags/v*' | grep -Ex 'v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)' | head -n 1) && test -n "$tag" && grep -qF "href=\"https://github.com/koryph/koryph/releases/tag/$tag\"" site/dist/index.html && grep -qF "github:koryph/koryph/$tag</code>" site/dist/index.html && ! grep -qF 7.77.777 site/dist/index.html && ! grep -qF devShells site/dist/index.html && grep -qF 'href="/user/install/#the-flake"' site/dist/index.html && grep -qF 'id="the-flake"' site/dist/user/install/index.html && cd / && rm -rf "$d"
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0102: the site names the newest release tag

The landing page reads `VERSION` for the last release and for its flake address. The plan that
sets `VERSION` is pushed before the owner tags, so from that push until the tag the page links a
release that does not exist and gives a flake address that does not resolve: the release audit's
fourth gating finding, a false statement ([site](../specs/site.md) F6, AC5;
[engine](../specs/engine.md) UC16).

By the owner's ruling the build names the newest release tag instead, and the site is also
built when a release's tag is pushed. The audit's first trim rides here because it rewrites the
same lines: the landing page links the install guide's flake example and no longer repeats it.
The release's other trims are 0103.

```mermaid
flowchart LR
  M[push to the main branch] --> W[site workflow:<br/>checks out the main branch<br/>and fetches the tags]
  T[push of a tag<br/>v MAJOR.MINOR.PATCH] --> W
  W --> B[build: the newest such tag<br/>is the last release]
  B --> P[GitHub Pages]
```

## Steps

1. **The newest release** (`site/release.mjs`, new). One exported function, `lastRelease`,
   takes tag names and returns the newest that is a release's:

   - a release's tag is `v<MAJOR.MINOR.PATCH>` and nothing more, each number `0` or a number
     without a leading zero, which is `versionNumber` of `internal/engine/outdated.go`: a
     pre-release, `v01.2.3` and any other name are passed over;

   - the newest is the greatest by its three numbers, compared as numbers;

   - with no such tag it throws, so the build fails and nothing is published
     ([site](../specs/site.md) UC2 2a):

     > no release tag v\<MAJOR.MINOR.PATCH> in this clone: fetch the tags

   The function is a module of its own so that a `verify:` command calls it with names no clone
   holds.

2. **The last release** (`site/src/pages/index.astro`, its front matter). The read of `VERSION`
   and its comment go. The build lists the clone's tags with `execFileSync` of
   `node:child_process` and gives the lines to `lastRelease`:

   ```sh
   git for-each-ref --format='%(refname:short)' 'refs/tags/v*'
   ```

   One comment says why the tag and not `VERSION`: the main branch sets `VERSION` before the
   tag exists.

3. **The page** (the same file, its body). The sentence on the last release links
   `https://github.com/koryph/koryph/releases/tag/<tag>` and shows the tag. The quick start
   becomes one paragraph in place of the code block and the paragraph after it:

   > A project takes koryph as the flake input `github:koryph/koryph/<tag>` and puts it in its
   > dev shell. [The flake](/user/install/#the-flake), entering the shell and the owner's setup
   > are in the install guide.

   The `flake` constant, the `Code` component and its import go. `docs/user/install.md` does
   not change: its heading `The flake` is the link's target, and its example keeps `<tag>`.

4. **The workflow** (`.github/workflows/site.yml`). `on.push` gains a tag filter beside
   `branches: [main]`. In it `+` is one or more of the character class before it, `.` is itself,
   and a pattern that opens with `!` takes back what the patterns above it matched. So `vtest`,
   a pre-release and a number with a leading zero, in any of the three places, start no run:

   ```yaml
   tags:
     - 'v[0-9]+.[0-9]+.[0-9]+'
     - '!v0[0-9]+.[0-9]+.[0-9]+'
     - '!v[0-9]+.0[0-9]+.[0-9]+'
     - '!v[0-9]+.[0-9]+.0[0-9]+'
   ```

   The checkout step gains two inputs, both in the pinned action's `action.yml`:

   - `ref: main`, so a run a tag started still builds the main branch (F6);
   - `fetch-tags: true`, which fetches every tag. The fetch stays shallow, at the default depth
     of 1, and also brings the commit each tag points to, so the checkout can hold more than
     one commit.

   A comment on each says so. The file's first comment stays true.

5. **The spec** (`specs/site.md`).

   - UC2 step 1: "A push to the main branch, or of a release's tag, starts the build on the
     remote."
   - F6 ends: "the landing page names the last release, the newest release tag in the build's
     clone."
   - The diagram's edge: "each push to the main branch or of a release's tag".
   - AC5, which stays unticked: "a push to the main branch, and the push of a release's tag,
     publishes the site; a failing build leaves the published site unchanged. Missing: a
     failing build seen to leave the site unchanged; a tag's push seen to publish the site."

## The owner, on the remote

Settings, Environments, `github-pages`, deployment branches and tags: add the tag rule
`v[0-9]*.[0-9]*.[0-9]*`. The environment allows one ref to deploy, the branch `main` (read from
the remote's API, 2026-12-06), and a run a tag started carries the tag as its ref, whatever
commit it checks out. Without the rule that run's deploy job is rejected and the site stays as
it was until the next push to the main branch. The rule's patterns are Ruby's `File.fnmatch`,
which has no "one or more": this is the tightest it gives, and the workflow's own filter is the
one that keeps a pre-release from starting a run.

## How it is verified

- **The choice of tag**, by the second `verify:` command: of two releases, a newer pre-release,
  a tag with a leading zero and a name that is no version, `lastRelease` returns `v0.10.0`, the
  greater by number; with no release among the names it throws.
- **The page**, by the third: a clone of the commit, its `VERSION` set to `7.77.777`, is built
  with `make site-build`, as the workflow builds. The landing page links the clone's newest
  release tag, gives the flake address at that tag, holds neither `7.77.777` nor a flake
  example, and links `/user/install/#the-flake`, an id the built install page has. The same
  build checks every link between the documentation's pages.
- **No command makes a tag.** A tag's fixture in a clone is refused to an agent by the harness
  rule that keeps release tags the owner's, so the choice of tag is proven on names and the
  page on the clone's real tags.
- **On the remote, at the release**, which the coordinator records under AC5 in
  `specs/site.md`: the address of the run the tag's push started and of its deployment, and the
  live landing page naming the new tag at `https://koryph.build/`. The failed build stays
  listed as missing until one is seen.

## Expected size

About 28 added lines of product code:

| File          | Added | What                                                                         |
| ------------- | ----- | ---------------------------------------------------------------------------- |
| `release.mjs` | 10    | the licence lines, the comment and `lastRelease`                             |
| `index.astro` | 9     | the import, the listing, its comment and the paragraph, for about 20 removed |
| `site.yml`    | 9     | the filter's four patterns, the two inputs and their comments                |

The audit gave 5 to 10 for the finding and 11 saved by the trim; the module is what the choice
of tag costs once it is proven without a tag. Measured beside it: the whole site landed in 256
lines (0083), its address in 2 (0086).

## Risks

- **The environment's rule is the owner's**, as above. Until it is set, a tag's run fails at
  its deploy job, and the push of the main branch that follows publishes the same page.
- **A tag a workflow pushes with the repository's own token starts no workflow.** The owner's
  `koryph release` pushes the tag with the owner's credentials, so this run starts. When the
  release workflow of [releases](../specs/releases.md) UC1 makes the tag, its plan starts the
  site's run.
- **`fetch-tags` beside `ref: main` in a run a tag started is not seen until the release**: if
  the checkout then holds no tag, the build fails with step 1's message and the site stays as
  it was.
- **The page names the clone's newest tag**, pushed or not: a local preview after a local tag
  names it. On the remote the clone's tags are the published ones.
- **A clone without tags does not build**: a shallow clone fetches them first.
- **Between the push that sets `VERSION` and the tag, the page names the release before**:
  that is the ruling.
- **This plan is merged and pushed before 0100 is pushed.**
- **0100, 0101 and 0103 list none of this plan's files**, nor do the old drafts 0016 and 0018.
