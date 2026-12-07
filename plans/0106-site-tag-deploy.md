---
issue: none
spec: specs/site.md
status: draft
size: 1
files:
  - .github/workflows/site.yml
  - specs/site.md
verify:
  - make lint
  - python3 -c "import ruamel.yaml as y; w = y.YAML().load(open('.github/workflows/site.yml')); c = w['jobs']['build']['steps'][0]['with']; assert list(w['on']['push']) == ['branches'] and 'ref' not in c and c['fetch-tags'] is True"
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0106: only a push to the main branch publishes the site

The run that the tag `v0.2.0` started built the main branch with the tag in its clone, and
`actions/deploy-pages` reported success. The published page kept naming `v0.1.0`: the remote
had already deployed that commit, from the push to the main branch made before the tag
existed, and kept that deployment. A tag's run therefore publishes nothing
([site](../specs/site.md) UC2, F6, AC5).

By the owner's ruling the tag's run goes, and the landing page names a new release from the
next push to the main branch.

```mermaid
flowchart LR
  M[push to main: commit C published,<br/>the page names the release before] --> T[tag pushed, naming C:<br/>no run starts]
  T --> N[next push to main:<br/>the build's clone holds the tag]
  N --> P[the published page<br/>names the new release]
```

## Why a tag's run cannot publish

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

A tag always names a commit that a push to the main branch has deployed.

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
     clone, so it names a new release from the first push to the main branch after its tag."
   - AC5, which stays unticked: "a push to the main branch publishes the site, and the first
     after a release's tag publishes a landing page naming that release; a failing build
     leaves the published site unchanged. Missing: a failing build seen to leave the site
     unchanged."

   The clause on the tag is seen: the push of `2caa354` to the main branch, the first after
   the tag `v0.2.0`, started run 47865261502, and the page it published names `v0.2.0`. No
   failing build has been seen, so AC5 is not ticked.

## The owner, on the remote

Settings, Environments, `github-pages`, deployment branches and tags: remove the tag rule
`v[0-9]*.[0-9]*.[0-9]*` that 0102 asked for. No run a tag starts is left to use it.

## How it is verified

- **The workflow**, by the second `verify:` command: it parses the file, finds `branches` as
  the only filter under `on.push`, no `ref` in the checkout's inputs and `fetch-tags` still
  true. It fails on the file as it is today.
- **No command builds the site**: no file the build reads changes.
- **On the remote, at the first push to the main branch after the merge**: the coordinator
  records the run's address, that it published, and that the page still names `v0.2.0`, which
  shows the checkout without `ref` holds the tags.
- **On the remote, at the next release**, recorded with that release's provenance: that the
  tag's push started no site run, and the address of the first run a push to the main branch
  started after it, with the page naming the new tag.

## Expected size

No added line: seven are removed from `site.yml`. `size:` is 1, the smallest target a plan
takes. [0102](0102-site-last-release.md) added nine lines there, of which the two for
`fetch-tags` stay.

## Risks

- **From a release's tag until the next push to the main branch the page names the release
  before**: that is the ruling. A push follows every release, the plan that moves the dev
  shell's input ([engine](../specs/engine.md) UC15 step 2).
- **The second `verify:` command needs `ruamel.yaml`**, which the dev shell's Markdown
  formatter brings.
- **No open plan lists either file**, and the plan removes no test.
