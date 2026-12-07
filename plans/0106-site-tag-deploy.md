---
issue: none
spec: specs/site.md
status: draft
size: 1
files:
  - .github/workflows/site.yml
  - specs/site.md
verify:
  - nix develop --command python3 -c "import ruamel.yaml as y; w = y.YAML(typ='safe').load(open('.github/workflows/site.yml')); c = w['jobs']['build']['steps'][0]['with']; assert w['on'] == dict(push=dict(branches=['main'])) and 'ref' not in c and c['fetch-tags'] is True"
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0106: only a push to the main branch publishes the site

The run that the tag `v0.2.0` started built the main branch with the tag in its clone, and
`actions/deploy-pages` reported success. The published page kept naming `v0.1.0`: the remote
had already deployed that commit, from the push to the main branch made before the tag
existed, and kept that deployment. That run published nothing
([site](../specs/site.md) UC2, F6, AC5).

By the owner's ruling the tag's run goes, and the landing page names a new release once a run
that a push to the main branch started after the tag has published.

```mermaid
flowchart LR
  M[push to main: commit C published,<br/>the page names the release before] --> T[tag pushed, naming C:<br/>no run starts]
  T --> N[next push to main whose run completes:<br/>the build's clone holds the tag]
  N --> P[the published page<br/>names the new release]
```

## Why that run published nothing

Read from each `action.yml` at the commit `site.yml` pins, and from the logs of the two runs of
2026-12-07:

- `actions/deploy-pages` (v5.0.1, its newest release) takes `token`, `timeout`, `error_count`,
  `reporting_interval`, `artifact_name` and `preview`. None sets the deployment's key: its
  `src/internal/context.js` reads `buildVersion` from `GITHUB_SHA` and sends it as
  `pages_build_version`, and a workflow cannot set a `GITHUB_*` variable (GitHub's
  documentation of default variables).
- `actions/upload-pages-artifact` (v5.0.0) takes `name`, `path`, `retention-days` and
  `include-hidden-files`. `name` names the artifact inside the run, where the deploy step
  looks it up.
- Both runs sent `pages_build_version` `1334f56584735bdf04fe9ae81125006be8698c2e` with
  different artifacts, and both logged `Created deployment for 1334f565…, ID: 1334f565…` and
  `Reported success!`. The page's `last-modified` stayed that of the first.

## Steps

1. **The workflow** (`.github/workflows/site.yml`) loses what
   [0102](0102-site-last-release.md) step 4 added for a tag's run, seven lines:

   - under `on.push`, `tags:` and its four patterns;
   - in the checkout step, `ref: main` and its comment. A run then builds the commit its push
     named, as before 0102.

   `fetch-tags: true` and its comment stay: the landing page reads the clone's tags in every
   build (`site/src/pages/index.astro`), and a checkout without them fails the build
   (`site/release.mjs`). The file's first comment stays true. No file under `site/` changes.

2. **The spec** (`specs/site.md`).

   - The diagram's edge: "each push to the main branch".
   - UC2 step 1: "A push to the main branch starts the build on the remote."
   - F6 ends: "the landing page names the last release, the newest release tag in the build's
     clone, so it names a new release once a run that a push to the main branch started after
     its tag has published."
   - AC5, which stays unticked: "a run that a push to the main branch starts publishes the
     commit that push named when it completes successfully, and after a release's tag the
     first such run to complete publishes a landing page naming that release; a failing build
     leaves the published site unchanged. Missing: a failing build seen to leave the site
     unchanged; a run seen to publish the commit its push named, the landing page naming the
     newest release tag."

   Run 47865261502, which the push of `2caa354` started, the first after the tag `v0.2.0`,
   published a page naming `v0.2.0`. It checked out `ref: main`, so it shows the build's
   choice of tag and not the workflow as this plan leaves it: AC5's second missing clause
   stays until the check after the merge, below.

3. **Lint**: `make lint` passes.

## The owner, on the remote

Settings, Environments, `github-pages`, deployment branches and tags: remove the tag rule
`v[0-9]*.[0-9]*.[0-9]*` that 0102 asked for. No run a tag starts is left to use it.

## How it is verified

- **The workflow**, by the `verify:` command, run in the dev shell, whose Markdown formatter
  brings `ruamel.yaml`: the file's `on` is exactly a push to the branch `main`, the checkout
  has no `ref`, and `fetch-tags` is still true. It fails on the file as it is today. On a
  scratch copy it passes with the seven lines removed, and fails again with the branch `dev`
  or with a `workflow_dispatch` trigger added.

- **No command builds the site**: no file the build reads changes.

- **On the remote, at the first push to the main branch after the merge**, within the day the
  run's artifact is kept. The coordinator records the run's address and checks that:

  - the commit its checkout step logs is the one the push named;
  - `index.html` in its `github-pages` artifact links
    `https://github.com/koryph/koryph/releases/tag/v0.2.0`, the newest release tag;
  - the published page does too.

  The coordinator then removes AC5's second missing clause.

- **On the remote, at the next release**, recorded with that release's provenance: that the
  tag's push started no site run, and the address of the first run to complete that a push to
  the main branch started after it, with the page naming the new tag.

## Expected size

No added line: seven are removed from `site.yml`. `size:` is 1, the smallest target a plan
takes. [0102](0102-site-last-release.md) added nine lines there, of which the two for
`fetch-tags` stay.

## Risks

- **From a release's tag until a later push's run publishes, the page names the release
  before**: that is the ruling. A push follows every release, the plan that moves the dev
  shell's input ([engine](../specs/engine.md) UC15 step 2).
- **The first push after a tag may publish nothing itself.** Its build can fail, which leaves
  the site as it was; and in the workflow's concurrency group a run waiting behind one in
  progress is cancelled when a newer push's run arrives (GitHub's documentation of
  concurrency). The newest run publishes, and its clone holds the tag.
- **No open plan lists either file**, and the plan removes no test.
