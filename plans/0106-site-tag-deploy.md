---
issue: none
spec: specs/site.md
status: draft
size: 9
files:
  - .github/workflows/site.yml
  - specs/site.md
verify:
  - make lint
  - t=$(mktemp) && python3 -c "import ruamel.yaml as y; s = y.YAML().load(open('.github/workflows/site.yml'))['jobs']['deploy']['steps'][1]; assert \"ref_type == 'tag'\" in s['if']; print(s['run'])" >"$t" && tag=$(git for-each-ref --sort=-version:refname --format='%(refname:short)' 'refs/tags/v*' | grep -Ex 'v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)' | head -n 1) && PAGE=https://koryph.build/ GITHUB_RUN_ID=0106 GITHUB_REF_NAME=$tag bash -e "$t" && ! PAGE=https://koryph.build/ GITHUB_RUN_ID=0106 GITHUB_REF_NAME=v0.0.0 bash -e "$t" && rm "$t"
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0106: a tag's site run fails when the page keeps the release before

The run that the tag `v0.2.0` started built the main branch with the tag in its clone, and
`actions/deploy-pages` reported success. The published page kept naming `v0.1.0` until the next
push to the main branch: the remote had already deployed that commit, from the push to the main
branch made before the tag existed, and kept that deployment ([site](../specs/site.md) UC2, F6,
AC5).

No input of the pinned actions gives a tag's run a deployment of its own, so this plan does not
make the tag's run publish. It makes that run fail when the published page does not name its
tag.

```mermaid
flowchart LR
  M[push to main: commit C deployed,<br/>the page names the release before] --> T[tag pushed, naming C]
  T --> R[the tag's run builds main with the tag;<br/>deploy-pages reports success]
  R --> Q{the published page<br/>names the tag?}
  Q -- yes --> S[the run succeeds]
  Q -- no: Pages kept C's first deployment --> F[the run fails]
  F --> N[the next push to main publishes<br/>the page naming the tag]
```

## What the pinned actions take

Read from each `action.yml` at the commit `site.yml` pins, and from the logs of the two runs of
2026-12-07:

| Action                                   | Inputs                                                                              | The deployment's key                                                                                                                                                                                    |
| ---------------------------------------- | ----------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `actions/upload-pages-artifact` (v5.0.0) | `name`, `path`, `retention-days`, `include-hidden-files`                            | none: `name` names the artifact inside the run, where the deploy step looks it up                                                                                                                       |
| `actions/deploy-pages` (v5.0.1)          | `token`, `timeout`, `error_count`, `reporting_interval`, `artifact_name`, `preview` | none: `src/internal/context.js` reads `buildVersion` from `GITHUB_SHA` and sends it as `pages_build_version`; a workflow cannot set a `GITHUB_*` variable (GitHub's documentation of default variables) |

- Both runs sent `pages_build_version` `1334f56584735bdf04fe9ae81125006be8698c2e` with
  different artifacts, and both logged `Created deployment for 1334f565…, ID: 1334f565…` and
  `Reported success!`. The page's `last-modified` stayed that of the first.
- v5.0.1 is the newest release of `actions/deploy-pages`, and its default branch has the same
  inputs.
- The remote's API for a Pages deployment takes `pages_build_version` as any string. Only the
  action stands between a workflow and it.

## Steps

1. **The check** (`.github/workflows/site.yml`, the `deploy` job, after the step `deploy`):

   ```yaml
   # Pages keeps the first deployment of a commit, and a tag names a commit the push to main deployed:
   # the step above then reports success and the page still names the release before the tag's.
   - if: github.ref_type == 'tag'
     env:
       PAGE: ${{ steps.deploy.outputs.page_url }}
     # The query makes an address the cache has not served.
     run: |
       curl -fsS "$PAGE?run=$GITHUB_RUN_ID" | grep -qF "/releases/tag/$GITHUB_REF_NAME\"" ||
         { echo "::error::$PAGE does not name $GITHUB_REF_NAME. Next: push to main"; exit 1; }
   ```

   The landing page links `https://github.com/koryph/koryph/releases/tag/<tag>`
   ([0102](0102-site-last-release.md) step 3), and the closing quote keeps `v0.2.0` from
   matching `v0.2.01`. A run a push to the main branch started skips the step. Nothing else in
   the file changes.

2. **The spec** (`specs/site.md`).

   - UC2 gains the extension: "2c. A release's tag names a commit that a push to the main
     branch already published: the remote keeps that publication, the tag's run fails, and the
     next push to the main branch publishes the page naming the new release."
   - AC5 becomes, still unticked: "a push to the main branch publishes the site; the push of a
     release's tag publishes it or its run fails; a failing build leaves the published site
     unchanged. Missing: a failing build seen to leave the site unchanged; a tag's run seen to
     publish the site or to fail."

## How it is verified

- **The step's script**, by the second `verify:` command: it reads the `run:` of the `deploy`
  job's second step from the workflow, which must apply to tags only, and runs it as the runner
  does (`bash -e`) against the published page. With the clone's newest release tag it passes;
  with `v0.0.0`, which the page does not name, it prints the error and fails.

- **On the remote, at the first push to the main branch after the merge**: the coordinator
  records the run's address, that it published, and that it skipped the step.

- **On the remote, at the next release**, which the coordinator records in the plan that moves
  the dev shell to that release, as [0105](0105-upgrade-0.2.0.md) holds this one's provenance:

  - the address of the run the tag's push started, the outcome of its last step and the
    error line it printed;
  - the page's release link and `last-modified` before the tag and after that run;
  - the address of the next run a push to the main branch started, and the page naming the new
    tag after it.

  A failed step followed by that publication lets that plan remove "a tag's run seen to
  publish the site or to fail" from AC5's `Missing:` line. A passed step does too, and shows
  that the remote replaced the deployment.

## Left for a later plan

Publication at the tag itself needs a deployment whose key is not the commit: the workflow
would create it through the remote's API in place of `actions/deploy-pages`, or the action
would gain the input. Neither is built here.

## Expected size

Nine added lines of product code in `site.yml`: three comment lines and the step's six.
[0102](0102-site-last-release.md) added nine there for the tag filter and the checkout's
inputs.

## Risks

- **The tag's run is expected to fail at every release**, for as long as the remote keeps a
  commit's first deployment: the failure is the notice. A push to the main branch follows
  every release, the plan that moves the dev shell's input
  ([engine](../specs/engine.md) UC15 step 2).
- **The step reads the page seconds after the deployment is reported.** If the remote does
  replace the deployment and serves it later, the step fails on a page that soon names the
  tag; `last-modified` in the coordinator's record tells the two cases apart.
- **A tag that is not the newest release fails the step**, since the page names the newest. No
  such release is made today.
- **The second `verify:` command needs the published page to name the clone's newest release
  tag**, as it does today, and `ruamel.yaml`, which the dev shell's Markdown formatter brings.
- **No open plan lists either file.**
