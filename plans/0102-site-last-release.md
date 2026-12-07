---
issue: none
spec: specs/site.md
status: draft
size: 15
files:
  - site/src/pages/index.astro
  - .github/workflows/site.yml
  - specs/site.md
verify:
  - make lint
  - make site-build
  - tag=$(git for-each-ref --sort=-version:refname --format='%(refname:short)' 'refs/tags/v*' | grep -Ex 'v[0-9]+\.[0-9]+\.[0-9]+' | head -n 1) && test -n "$tag" && grep -qF "releases/tag/$tag\"" site/dist/index.html && grep -qF "github:koryph/koryph/$tag" site/dist/index.html && ! grep -qF devShells site/dist/index.html && ! grep -q VERSION site/src/pages/index.astro && grep -qF 'id="the-flake"' site/dist/user/install/index.html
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
  M[push to the main branch] --> W[site workflow:<br/>checks out the main branch<br/>and every tag]
  T[push of a tag v*] --> W
  W --> B[build: the newest tag<br/>v MAJOR.MINOR.PATCH<br/>is the last release]
  B --> P[GitHub Pages]
```

## Steps

1. **The last release** (`site/src/pages/index.astro`, its front matter). The read of `VERSION`
   and its comment go. The build asks git for the clone's tags, newest version first, with
   `execFileSync` of `node:child_process`:

   ```sh
   git for-each-ref --sort=-version:refname --format='%(refname:short)' 'refs/tags/v*'
   ```

   The last release is the first line that is `v<MAJOR.MINOR.PATCH>` and nothing more, so a
   pre-release and any other tag are passed over, as `koryph outdated` passes them over. With no
   such tag the build throws, and nothing is published ([site](../specs/site.md) UC2 2a):

   > no release tag v\<MAJOR.MINOR.PATCH> in this clone: fetch the tags

   One comment says why the tag and not `VERSION`: the main branch sets `VERSION` before the
   tag exists.

2. **The page** (the same file, its body). The sentence on the last release links
   `https://github.com/koryph/koryph/releases/tag/<tag>` and shows the tag. The quick start
   becomes one paragraph in place of the code block and the paragraph after it:

   > A project takes koryph as the flake input `github:koryph/koryph/<tag>` and puts it in its
   > dev shell. [The flake](/user/install/#the-flake), entering the shell and the owner's setup
   > are in the install guide.

   The `flake` constant, the `Code` component and its import go. `docs/user/install.md` does
   not change: its heading `The flake` is the link's target, and its example keeps `<tag>`.

3. **The workflow** (`.github/workflows/site.yml`). `on.push` gains `tags: ['v*']` beside
   `branches: [main]`. The checkout step gains two inputs, read first in the pinned action's
   own `action.yml`:

   - `ref: main`, so a run a tag started still builds the main branch (F6);
   - `fetch-depth: 0`, which fetches every tag.

   A comment on each says so. The file's first comment stays true.

4. **The spec** (`specs/site.md`). UC2 step 1 reads "A push to the main branch, or of a
   release's tag, starts the build on the remote." F6 ends "the landing page names the last
   release, the newest release tag in the build's clone." The diagram's edge says "each push to
   the main branch or of a release's tag". AC5 stays unticked: its two missing observations are
   the remote's.

## The owner, on the remote

Settings, Environments, `github-pages`, deployment branches and tags: add the tag rule `v*`.
The environment allows one ref to deploy, the branch `main` (read from the remote's API,
2026-12-06), and a run a tag started carries the tag as its ref, whatever commit it checks out.
Without the rule that run's deploy job is rejected and the site stays as it was until the next
push to the main branch.

## How it is verified

- `make site-build` builds the site from the checkout, whose tags the build reads.
- The last `verify:` command reads the built landing page: it links the newest release tag of
  the clone, gives the flake address at that tag, holds no flake example, no longer reads
  `VERSION`, and the install page has the heading the link names.
- The tag's push is observed on the remote at the release: the run it starts publishes a page
  naming the new tag. The coordinator records it there.

## Expected size

About 15 added lines of product code: 9 in `index.astro` (the tag's read, its check and comment,
the paragraph) for about 20 removed, and 6 in `site.yml`. The audit gave 5 to 10 for the finding
and 11 saved by the trim. Measured beside it: the whole site landed in 256 lines (0083), its
address in 2 (0086).

## Risks

- **The environment's rule is the owner's**, as above. Until it is set, a tag's run fails at
  its deploy job, and the push of the main branch that follows publishes the same page.
- **A tag a workflow pushes with the repository's own token starts no workflow.** The owner's
  `koryph release` pushes the tag with the owner's credentials, so this run starts. When the
  release workflow of [releases](../specs/releases.md) UC1 makes the tag, its plan starts the
  site's run.
- **The page names the clone's newest tag**, pushed or not: a local preview after a local tag
  names it. On the remote the clone's tags are the published ones.
- **A clone without tags does not build**: a shallow clone fetches them first.
- **Between the push that sets `VERSION` and the tag, the page names the release before**:
  that is the ruling.
- **The landing page is the site's own page, which the link check may not read**: the last
  `verify:` command checks the link's target instead.
- **0100 says the landing page reads `VERSION` and that the site names a tag that does not
  exist yet.** Both sentences are false once this plan is merged: this plan is built and pushed
  before 0100 is pushed, and 0100's text is corrected before its approval.
- **No other open plan lists these files.** 0101 and 0103 share none with this plan.
