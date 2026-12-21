---
issue: none
spec: specs/site.md
status: approved
size: 170
files:
  - site/docs.mjs
  - site/astro.config.mjs
  - site/src/content.config.ts
  - site/src/pages/guides/index.astro
  - specs/site.md
skills: []
verify:
  - make lint
  - make site-build
  - test "$(tr '\n' ' ' < site/dist/user/install/index.html | grep -o '<nav[^>]*aria-label="Main".*' | sed 's/<\/nav>.*//' | grep -o -e '<details[^>]*>' -e '</details>' -e '<span class="large[^>]*>[^<]*' -e '<a href="/[^"]*"' | sed -e 's/<details open[^>]*>/+/' -e 's/<details[^>]*>/-/' -e 's/<\/details>/)/' -e 's/<span[^>]*>//' -e 's/<a href=//' -e 's/"//g' | tr '\n' ' ')" = '+ Using koryph /user/ /user/install/ /user/review/ /user/skills/ /user/orca/ /user/verify/ ) + Reference /user/config/ /user/jobs/ /workflow/compute/ /user/troubleshooting/ ) + Workflow /workflow/agents/ /workflow/workflow/ /workflow/specs/ /workflow/plans/ /workflow/review/ /workflow/testing/ ) - Roles /workflow/roles/steward/ /workflow/roles/onboarder/ /workflow/roles/designer/ /workflow/roles/planner/ /workflow/roles/supervisor/ /workflow/roles/implementer/ /workflow/roles/reviewer/ /workflow/roles/auditor/ ) - Cockpit hosts /workflow/terminal/ /workflow/rex/ /workflow/orca/ /workflow/orca-steward/ ) - Language and SDK guides /guides/ /guides/bash/ /guides/go/ /guides/rust/ /guides/typescript/ + Svelte /guides/svelte/ /guides/svelte/svelte-4/ /guides/svelte/svelte-5/ /guides/svelte/kit-2/ /guides/svelte/kit-3/ ) ) - Maintaining koryph /dev/ /dev/architecture/ /dev/context/ /dev/testing/ /dev/security/ ) '
  - for f in bash go rust typescript svelte svelte/svelte-4 svelte/svelte-5 svelte/kit-2 svelte/kit-3; do test -f site/dist/guides/$f/index.html || exit 1; done; test ! -e site/dist/workflow/guides || exit 1; if grep -rq 'workflow/guides' site/dist; then exit 1; fi; if git grep -q 'workflow/guides' -- . ':!plans/0206-docs-sections.md' ':!plans/0134-go-guide.md' ':!plans/0136-bash-guide.md' ':!plans/0137-rust-guide.md' ':!plans/0140-typescript-guide.md' ':!plans/0141-svelte-guide.md' ':!plans/0178-svelte-version-pages.md'; then exit 1; fi; grep -q 'href="/guides/rust/#checks"' site/dist/user/config/index.html
  - r=$PWD; d=$(mktemp -d) && mkdir $d/site && cp -R docs assets $d/ && cp -R site/astro.config.mjs site/docs.mjs site/package.json site/src site/public $d/site/ && ln -s $r/site/node_modules $d/site/node_modules && printf '# Left out\n' > $d/docs/user/left-out.md && out=$(cd $d/site && nix shell --inputs-from $r nixpkgs#nodejs --command npm run build 2>&1); rm -rf $d; echo "$out" | tail -4; echo "$out" | grep -q 'in no group of the sidebar. user/left-out$'
  - m=$(tr '\n' ' ' < site/dist/guides/index.html | sed 's/.*<main//'); for f in assets/docs/guides/*.md assets/docs/guides/*/*.md; do n=${f#assets/docs/guides/}; echo "$m" | grep -qF "<a href=\"/guides/${n%.md}/\">" || exit 1; done; for c in '*.sh' 'go.mod' 'Cargo.toml' 'tsconfig.json' '*.svelte'; do echo "$m" | grep -qF "<code>$c</code>" || exit 1; done; test "$(git ls-files assets | grep -c -i -e index -e readme)" -eq 0
  - has() { tr '\n' ' ' < "$1" | tr -s ' ' | grep -q -F -e "$2"; }; s=specs/site.md; if has $s 'The documentation has three sections'; then exit 1; fi; has $s 'The documentation has seven sections, in the order of F17.' && has $s '- **Criteria:** AC1 to AC4, AC57 to AC61.' && has $s '- **F17 Arrangement** (UC1; AC57, AC58).' && has $s '- **F18 Guide addresses** (UC1; AC59).' && has $s '- **F19 No page left out** (UC1; AC60).' && has $s '- **F20 Guides index** (UC1; AC61).' && for n in 57 58 59 60 61; do test "$(grep -c "^- \[x\] AC$n. " $s)" -eq 1 || exit 1; done
  - nix develop --command koryph doctor
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0206: the site's sections by reader, and the guides out of the workflow

The site makes one section per folder, so the language guides, kept under `assets/docs/guides/`, render inside
"Workflow": 9 of its 20 entries, sorted by address between "Compute hosts" and "Supervising under Orca". This plan
arranges the site's menu by who reads a page and when, in seven sections, serves the guides at `/guides/`, and opens
their section with an index the build makes. Only site files and the site's spec change. No documentation page moves, so no installed `.koryph/`
path changes. Checked against `main` at `52d2b23`; the analysis is `research_notes/drafts/docs-arrangement.md`.

```mermaid
flowchart LR
  U[docs/user/] --> S1[Using koryph] & S2[Reference]
  A[assets/AGENTS.md<br/>assets/docs/] --> S2 & S3[Workflow] & S5[Cockpit hosts]
  R[assets/roles/] --> S4[Roles]
  G[assets/docs/guides/] --> S6[Language and SDK guides<br/>at /guides/]
  D[docs/dev/] --> S7[Maintaining koryph]
```

## Decided before this plan

- **By the owner.** The request, typed in the coordinating Claude Code session on 2026-12-21: "All the language/sdk
  guides should not be grouped with workflows on the site documentation. Analyze with fable how to arrange the docs."
  Then four answers, typed there the same day. No time was recorded for any of them.
  - How far to go: asked "How far should we go?" over the seven proposed sections (Using koryph, Reference, Workflow,
    Roles, Cockpit hosts, Language and SDK guides, Maintaining koryph), the owner chose "Full arrangement
    (Recommended)".
  - The guides section's name: "Language and SDK guides".
  - The guides' addresses: asked whether they should change from `/workflow/guides/...` to `/guides/...`, the owner
    answered: "New addresses, no redirects, just correct all references."
  - Decisions on the site: "No, repository only".
  - A guides index, after the first draft left it out: "You can build an index for the guides if needed."
- **By the coordinating session, open to the owner's change:**
  - Guide pages stay readable by owners on the site; showing `covers:` and a guides index page are added "only if
    cheap".
  - A line in the site's configuration for each new page is acceptable.
  - The change lands before the next release.
- **By the planner, open to the owner's change:**
  - The guides index is a page of the site's own, `site/src/pages/guides/index.astro`, as the landing page is. A page
    under `assets/docs/guides/` would be embedded, installed and found as a guide by `docs/guides/*.md`
    (`internal/roles/guides.go`); a page under `docs/` would be a hand-kept list. The build makes this one from each
    guide's `covers:` and title, so a new guide appears on it with no edit.
  - The index shows `covers:`; a guide's own page still does not. That stays out of scope.
  - The index's entry in the menu is labelled "About the guides", since its title repeats the section's name.
  - Only the guides' addresses change. `/workflow/compute/`, `/workflow/rex/`, `/workflow/orca/` and `/dev/...` keep
    theirs and are regrouped in the menu only; the spec's AC17, AC21, AC46, AC47, AC49 and AC55 name pages by those
    addresses.
  - "Correct all references" finds none to correct by hand outside `plans/`. Pages link by relative file path, which
    the build rewrites, and the fourth `verify:` command proves no built page and no tracked file but those records and this plan names an old address.
    Six finished plans (0134, 0136, 0137, 0140, 0141, 0178) name `site/dist/workflow/guides/...` in their `verify:`
    lines. They are records of what was run and stay as they are.
  - `docs/user/README.md` and `docs/dev/README.md` keep their rows and order. Each is its section's first page.
  - The roles are listed in the order a project meets them, not by name.
  - A page in no section fails the build (F19), so the line each new page needs cannot be forgotten.
  - The `README.md` of the repository, which says "developer and user documentation", is not touched: it describes
    `docs/`, not the site.

## Open plans

`files:` here are four files under `site/` and `specs/site.md`. Approved plan 0200 lists
`plans/0200-live-runs.md`, `assets/docs/orca-steward.md`, `assets/docs/rex.md`, two decision records,
`docs/user/config.md`, `docs/user/orca.md`, `specs/engine.md`, `specs/onboarding.md` and `specs/orca.md`. Approved plan
0205 lists `assets/roles/steward.md` and `internal/cli/roles_test.go`. None overlaps. Neither adds, removes or renames
a page; if one did, step 4's list would need the page (see Risks).

## Steps

One commit per step. The text below is exact and was built in a clone of `main` at `52d2b23`: 45 pages, "All internal
links are valid", `koryph fmt` and `koryph lint` clean, `go test ./internal/roles/ ./internal/plan/` passing, and every
`verify:` command but `koryph doctor` run there (the spec's own with the five criteria ticked).

1. **The spec.** `specs/site.md`, each "before" quoted from `main` at `52d2b23`:

   - after the page's opening, "owner's request or answer of 2026-12-07, or an existing contract it cites." gains:
     "UC1's second step, F17 to F20 and AC57 to AC61 are the owner's request and answers of 2026-12-21, or a choice of
     the planner's that plan `0206-docs-sections` records."

   - UC1's criteria: "AC1 to AC4." becomes "AC1 to AC4, AC57 to AC61."

   - UC1's main flow, step 2: "The documentation has three sections: for users, the workflow koryph enforces, and for
     developers of koryph." becomes "The documentation has seven sections, in the order of F17."

   - under "Content", after F4, add F17 to F20; under "Acceptance criteria", after AC56, add "Arrangement: the
     sections plan" with AC57 to AC61, unticked; under "Out of scope", after "Rendering decisions, specs and plans.",
     add two bullets. All as this diff gives them:

```diff
diff --git a/specs/site.md b/specs/site.md
index 19bb88f..0cac7a6 100644
--- a/specs/site.md
+++ b/specs/site.md
@@ -7,7 +7,9 @@
 Inherits: the Contributor and Maintainer actors and P1 of [project](project.md).
 
 Each statement in UC4, UC5, F8 to F16 and AC8 to AC56 is the
-owner's request or answer of 2026-12-07, or an existing contract it cites.
+owner's request or answer of 2026-12-07, or an existing contract it cites. UC1's second step, F17
+to F20 and AC57 to AC61 are the owner's request and answers of 2026-12-21, or a choice of the
+planner's that plan `0206-docs-sections` records.
 
 ## Problem
 
@@ -78,12 +80,11 @@ flowchart LR
 - **Actor:** visitor or contributor.
 - **Goal:** the reader finds what koryph is, how to install it, and each documentation page.
 - **Preconditions:** UC2.
-- **Criteria:** AC1 to AC4.
+- **Criteria:** AC1 to AC4, AC57 to AC61.
 - **Main flow:**
   1. The landing page says what koryph is and links to installing it, to the documentation
      and to the repository.
-  2. The documentation has three sections: for users, the workflow koryph enforces, and for
-     developers of koryph.
+  2. The documentation has seven sections, in the order of F17.
   3. Diagrams are drawn, links between pages lead to the page on the site, and the reader
      can search.
 - **Extensions:**
@@ -166,13 +167,42 @@ flowchart LR
 - **F1 Sections** (UC1; AC1, AC2). The site holds the user pages (`docs/user`), the workflow
   pages and role pages koryph ships into every project (`assets/`), and the developer pages
   (`docs/dev`). Decisions, specs and plans stay in the repository only.
+
 - **F2 One copy** (UC1, UC2; AC3). A documentation page is written once, where it is today,
   and the site renders it from there. No copy of a page is tracked.
+
 - **F3 Landing page** (UC1; AC1). The landing page is the site's own: what koryph is, the
   install quick start, and how its releases are verified.
+
 - **F4 Trust pages** (UC1; AC2). The verification page and the page on how koryph is built
   ([releases](releases.md) F9, F10) are user pages.
 
+- **F17 Arrangement** (UC1; AC57, AC58). The menu groups the pages by who reads a page and when,
+  not by the folder it is kept in, and lists each group in reading order. The first three groups
+  start open, the last four closed. The version pages of a guide stand under that guide.
+
+  | Section                 | Pages, in order                                                                                                    | Reader                                   |
+  | ----------------------- | ------------------------------------------------------------------------------------------------------------------ | ---------------------------------------- |
+  | Using koryph            | the user index, install, review and merge, skills, running under Orca, verify a release                            | a project's owner                        |
+  | Reference               | configuration, recorded jobs, compute hosts, troubleshooting                                                       | a project's owner                        |
+  | Workflow                | the agent rules, the development workflow, specs, plans, review, testing rules                                     | an agent, and an owner reading the rules |
+  | Roles                   | steward, onboarder, designer, planner, supervisor, implementer, reviewer, auditor                                  | an agent in that role                    |
+  | Cockpit hosts           | a plain terminal, Rex, supervising under Orca, the steward in Orca                                                 | an agent on that host                    |
+  | Language and SDK guides | the guides' index (F20), Bash, Go, Rust, TypeScript, then Svelte with Svelte 4, Svelte 5, SvelteKit 2, SvelteKit 3 | an agent whose plan loads the guide      |
+  | Maintaining koryph      | the developer index, architecture, context, testing, secrets and permissions                                       | a maintainer of koryph                   |
+
+- **F18 Guide addresses** (UC1; AC59). A guide is served at `/guides/<name>/` and a version page
+  at `/guides/<name>/<file>/`. The addresses the guides had under the workflow's are not kept and
+  nothing forwards from them. No other page's address changes.
+
+- **F19 No page left out** (UC1; AC60). The build fails, naming the page, when a page the site
+  holds is in no section of the menu.
+
+- **F20 Guides index** (UC1; AC61). The guides' section opens with a page at `/guides/` that says
+  what a guide is and lists each guide with the file patterns that load it and its version pages.
+  The build makes the page from each guide's front matter; it is the site's own, so no project
+  receives it and nothing loads it as a guide.
+
 ### Build and publication
 
 - **F5 Starlight** (UC2, UC3). The site is built with Starlight. Its tools are pinned and
@@ -342,6 +372,20 @@ The owner, in their own browser on the preview, in a window 1152 px wide or wide
 - [x] AC55: on `workflow/specs`, Tab reaches the second diagram and Enter opens it.
 - [x] AC56: `+`, `-` and the arrow keys zoom and pan that diagram.
 
+### Arrangement: the sections plan
+
+AC57 to AC61 are read in the built site and checked by the plan's `verify:` commands.
+
+- [ ] AC57: the menu of a built page holds F17's seven sections and their pages in F17's order,
+  and no other page.
+- [ ] AC58: in the menu of the install page the first three sections are open and the last four
+  closed.
+- [ ] AC59: each guide and version page is built under `/guides/`, no page is built at a guide's
+  earlier address, and no built page, site file, spec or documentation page names one.
+- [ ] AC60: with a page added that the menu leaves out, the site's build fails and names it.
+- [ ] AC61: the built guides index links each guide and each version page and shows a pattern of
+  each guide's `covers:`, and `assets/` holds no index page.
+
 ## Order of building
 
 Two plans that land independently: each merges on its own criteria, neither needs the
@@ -370,6 +414,8 @@ test of them included: of the site's files `[refinement]` of `koryph.toml` leave
 
 - A blog, a changelog page and translated pages.
 - Rendering decisions, specs and plans.
+- Forwarding from an address a page no longer has.
+- Showing a guide's `covers:` on the guide's own page, and a command reference.
 - A set of pages for each past release: the site shows the main branch.
 - Scaling a diagram to the column: the owner ruled it out.
 - The menu's width, and the landing page's layout.
```

F1, F2 and AC2 stand as they are: the site holds the same pages from the same folders, and the index is the site's
own page, as the landing page is (F3).

2. **The guides' addresses and the menu's check.** `site/docs.mjs`: the guides' folder gets its own entry in
   `sections`, before `assets/docs/`, since `route` takes the first key that matches. `group`, which listed a folder
   sorted by address, gives way to `sidebar`, which returns the menu it is given and fails the build when a page is
   in no group (F18, F19). The opening comment, which said each folder is a section, and the comment on front matter
   are corrected.

```diff
diff --git a/site/docs.mjs b/site/docs.mjs
index abae74b..b8837aa 100644
--- a/site/docs.mjs
+++ b/site/docs.mjs
@@ -1,7 +1,8 @@
 // SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
 // SPDX-License-Identifier: Apache-2.0
 
-// The documentation is read where it lives in the repository; each folder is a section of the site.
+// The documentation is read where it lives in the repository: a folder gives a page its address, and the menu in
+// astro.config.mjs gives it its section.
 import { existsSync, readdirSync, readFileSync } from 'node:fs';
 import { posix, relative } from 'node:path';
 import { fileURLToPath } from 'node:url';
@@ -13,6 +14,8 @@ const repository = 'https://github.com/koryph/koryph/blob/main/';
 const sections = {
   'docs/user/': 'user',
   'docs/dev/': 'dev',
+  // Before assets/docs/: route takes the first key that matches.
+  'assets/docs/guides/': 'guides',
   'assets/docs/': 'workflow',
   'assets/roles/': 'workflow/roles',
   'assets/AGENTS.md': 'workflow/agents',
@@ -27,16 +30,19 @@ export function route(file) {
   return [sections[key], name].filter(Boolean).join('/');
 }
 
-// group is a sidebar group of the pages under the given folders and files, so a new page needs no
-// change to the site; a folder's index sorts first.
-export function group(label, ...keys) {
-  const files = keys.flatMap((key) =>
+// sidebar is the site's menu as groups gives it: each group's label, its pages' routes in reading order, a nested
+// group where one stands, and whether it starts closed. The build fails when a page the site holds is in no group.
+export function sidebar(groups) {
+  const listed = JSON.stringify(groups);
+  const files = Object.keys(sections).flatMap((key) =>
     key.endsWith('/') ? readdirSync(root + key, { recursive: true }).map((name) => key + name) : key,
   );
-  return { label, items: files.map(route).filter(Boolean).sort() };
+  const missing = [...new Set(files.map(route).filter(Boolean))].filter((page) => !listed.includes(`"${page}"`));
+  if (missing.length > 0) throw new Error(`in no group of the sidebar: ${missing.join(', ')}`);
+  return groups;
 }
 
-// The pages carry no front matter: the title is the first heading, and the slug is set so the link
+// The site reads no title from front matter: the title is the first heading, and the slug is set so the link
 // validator files each page's headings under its route.
 export const pages = glob({
   base: root,
```

3. **The guides' index.** `site/src/content.config.ts` lets a page's `covers:` through the site's schema, which
   otherwise drops it. `site/src/pages/guides/index.astro` is new: the page at `/guides/`, made at build time from the
   guides' front matter (F20). Nothing is added under `assets/`, so `InstalledGuides` and `guidePages`
   (`internal/roles/guides.go`), which read `docs/guides/*.md` and `docs/guides/<name>/*.md` of the embedded files, and
   their tests see nothing new.

```diff
diff --git a/site/src/content.config.ts b/site/src/content.config.ts
index 7af622a..f822284 100644
--- a/site/src/content.config.ts
+++ b/site/src/content.config.ts
@@ -2,7 +2,11 @@
 // SPDX-License-Identifier: Apache-2.0
 
 import { defineCollection } from 'astro:content';
+import { z } from 'astro/zod';
 import { docsSchema } from '@astrojs/starlight/schema';
 import { pages } from '../docs.mjs';
 
-export const collections = { docs: defineCollection({ loader: pages, schema: docsSchema() }) };
+// A guide's front matter says which files load it; the guides' index shows that.
+const guide = z.object({ covers: z.array(z.string()).optional() });
+
+export const collections = { docs: defineCollection({ loader: pages, schema: docsSchema({ extend: guide }) }) };
diff --git a/site/src/pages/guides/index.astro b/site/src/pages/guides/index.astro
new file mode 100644
index 0000000..7ea2024
--- /dev/null
+++ b/site/src/pages/guides/index.astro
@@ -0,0 +1,53 @@
+---
+// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
+// SPDX-License-Identifier: Apache-2.0
+import { getCollection } from 'astro:content';
+import StarlightPage from '@astrojs/starlight/components/StarlightPage.astro';
+
+// The index is the site's own, made from each guide's front matter: a page under assets/docs/guides/ would be
+// installed and loaded as a guide.
+const pages = await getCollection('docs', ({ id }) => id.startsWith('guides/'));
+pages.sort((a, b) => a.id.localeCompare(b.id));
+const guides = pages.filter(({ id }) => id.split('/').length === 2);
+---
+
+<StarlightPage frontmatter={{ title: 'Language and SDK guides' }}>
+  <p>
+    A guide says how to write one language or SDK where its formatter and linters say nothing. koryph installs every
+    guide into a project under <code>.koryph/docs/guides/</code>. A plan's implementer and reviewer start with each
+    guide that <a href="/workflow/plans/">the plan's files</a> load: a guide whose patterns below match one of them.
+    A project turns a guide off, or replaces its page, in <a href="/user/config/">its configuration</a>.
+  </p>
+  <table>
+    <thead>
+      <tr><th>Guide</th><th>Loaded for</th><th>Version pages</th></tr>
+    </thead>
+    <tbody>
+      {
+        guides.map((guide) => (
+          <tr>
+            <td>
+              <a href={`/${guide.id}/`}>{guide.data.title}</a>
+            </td>
+            <td>
+              {guide.data.covers.map((pattern) => (
+                <>
+                  <code>{pattern}</code>{' '}
+                </>
+              ))}
+            </td>
+            <td>
+              {pages
+                .filter(({ id }) => id.startsWith(guide.id + '/'))
+                .map((page) => (
+                  <>
+                    <a href={`/${page.id}/`}>{page.data.title}</a>{' '}
+                  </>
+                ))}
+            </td>
+          </tr>
+        ))
+      }
+    </tbody>
+  </table>
+</StarlightPage>
```

4. **The menu.** `site/astro.config.mjs` (F17):

```diff
diff --git a/site/astro.config.mjs b/site/astro.config.mjs
index a1f1fcb..7a01681 100644
--- a/site/astro.config.mjs
+++ b/site/astro.config.mjs
@@ -6,7 +6,7 @@ import starlight from '@astrojs/starlight';
 import { defineConfig } from 'astro/config';
 import mermaid from 'astro-mermaid';
 import starlightLinksValidator from 'starlight-links-validator';
-import { group, pagesPlugin } from './docs.mjs';
+import { pagesPlugin, sidebar } from './docs.mjs';
 
 export default defineConfig({
   site: 'https://koryph.build',
@@ -25,12 +25,64 @@ export default defineConfig({
       },
       social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/koryph/koryph' }],
       markdown: { processedDirs: ['../docs', '../assets'] },
-      sidebar: [
-        group('User guides', 'docs/user/'),
-        group('Workflow', 'assets/AGENTS.md', 'assets/docs/'),
-        group('Roles', 'assets/roles/'),
-        group('Developer docs', 'docs/dev/'),
-      ],
+      // Reading order, by who reads a page and when (specs/site.md F1). A new page takes a line here.
+      sidebar: sidebar([
+        {
+          label: 'Using koryph',
+          items: ['user', 'user/install', 'user/review', 'user/skills', 'user/orca', 'user/verify'],
+        },
+        { label: 'Reference', items: ['user/config', 'user/jobs', 'workflow/compute', 'user/troubleshooting'] },
+        {
+          label: 'Workflow',
+          items: [
+            'workflow/agents',
+            'workflow/workflow',
+            'workflow/specs',
+            'workflow/plans',
+            'workflow/review',
+            'workflow/testing',
+          ],
+        },
+        {
+          label: 'Roles',
+          collapsed: true,
+          items: [
+            'steward',
+            'onboarder',
+            'designer',
+            'planner',
+            'supervisor',
+            'implementer',
+            'reviewer',
+            'auditor',
+          ].map((role) => 'workflow/roles/' + role),
+        },
+        {
+          label: 'Cockpit hosts',
+          collapsed: true,
+          items: ['workflow/terminal', 'workflow/rex', 'workflow/orca', 'workflow/orca-steward'],
+        },
+        {
+          label: 'Language and SDK guides',
+          collapsed: true,
+          items: [
+            { label: 'About the guides', link: '/guides/' },
+            'guides/bash',
+            'guides/go',
+            'guides/rust',
+            'guides/typescript',
+            {
+              label: 'Svelte',
+              items: ['', '/svelte-4', '/svelte-5', '/kit-2', '/kit-3'].map((page) => 'guides/svelte' + page),
+            },
+          ],
+        },
+        {
+          label: 'Maintaining koryph',
+          collapsed: true,
+          items: ['dev', 'dev/architecture', 'dev/context', 'dev/testing', 'dev/security'],
+        },
+      ]),
       plugins: [starlightLinksValidator()],
     }),
   ],
```

5. **Tick the criteria.** With every `verify:` command but the spec's own passing, tick AC57 to AC61 in
   `specs/site.md`.

## Why koryph, not Orca

Not a feature of the engine: the site is koryph's own, and neither Orca nor a harness arranges it.

## Expected size

`size: 170`. The site's files count as product: `[refinement]` of `koryph.toml` leaves out of the site only
`site/package-lock.json`. As tried, 130 added lines: 59 in `site/astro.config.mjs`, 13 in `site/docs.mjs`, 5 in
`site/src/content.config.ts` and 53 in the new `site/src/pages/guides/index.astro` (15 removed in all). Times 1.28, the
ratio the spec records for site plans, 166, rounded to 170. Docs: 50 added lines and 4 removed in `specs/site.md`. No
test file; the checks are the `verify:` commands.

| `verify:` command, in order                                                             | Criterion  | Fails on `main` at `52d2b23` | Passes in the trial |
| --------------------------------------------------------------------------------------- | ---------- | ---------------------------- | ------------------- |
| the menu of `site/dist/user/install/index.html`, each group's opening and closing kept  | AC57, AC58 | yes                          | yes                 |
| the guides under `/guides/`; no old address in the built site or in any tracked file    | AC59       | yes                          | yes                 |
| the real `site/astro.config.mjs` built in a temporary copy with one page added          | AC60       | yes                          | yes                 |
| the index links each guide and version page and shows patterns; no index under `assets` | AC61       | yes                          | yes                 |
| the spec's sentences and ticks                                                          | steps 1, 5 | yes                          | yes                 |

The first fails when a Svelte version page stands outside the Svelte group: each `</details>` is kept as `)`. The
third copies `docs/`, `assets/` and the site's own files to a temporary folder, adds `docs/user/left-out.md` and runs
the build there; it also fails with the call of `sidebar` taken out of the configuration, as tried. The second leaves
out of its search this plan and the six finished plans named above.

## Risks

- **A page added while this plan is open.** Another plan that adds a page under `docs/user/`, `docs/dev/` or
  `assets/` before this merges leaves it in no group, and `make site-build` fails naming it. The remedy is a line in
  step 4's list; from then on it is every such plan's own line.
- **Old addresses stop answering.** By the owner's answer nothing forwards from `/workflow/guides/...`. The first guide
  landed on 2026-12-15, so few outside links can exist; search engines drop the nine addresses in time.
- **The menu check reads Starlight's markup.** The first check finds the menu by `aria-label="Main"`, a group's label
  by `class="large`, and a closed group by `<details` without `open`. A Starlight upgrade that changes those fails the
  check, not the site; the pin in `site/package.json` (0.43.2) is not in this plan's files.
- **The index reads Starlight's schema.** `docsSchema({ extend })` is how Starlight lets a site add a front matter
  field. A guide without `covers:` would fail the index's build; [language guides](../specs/language-guides.md) AC4
  already holds every embedded guide's front matter to a test.
- **The third check builds in a temporary folder** with a link to `site/node_modules`. The build stops at the
  configuration, before anything is bundled, so the link is enough; were the configuration to pass, the build would
  fail later without the wanted message and the check would still fail.
- **A group named like its first page.** "Svelte" is a group whose first entry is the page "Svelte". It reads
  acceptably in the trial; the owner's browser look is the judge.
- **Closed groups.** A group starts closed only while the reader is on a page outside it; Starlight opens the group of
  the page being read. The check therefore reads the install page.
- **One supervisor at a time.** Disjoint `files:` do not lift the cockpit's limit of one supervisor in a project: this
  plan starts when 0200's and 0205's supervisors have ended, or on the owner's word.
