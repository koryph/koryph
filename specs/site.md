<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Site: a landing page and the documentation

Inherits: the Contributor and Maintainer actors and P1 of [project](project.md).

## Problem

koryph is public, and all it shows a visitor is a repository. Its documentation is Markdown
read file by file on the remote, with no entry point that says what koryph is, how to take
it and why it can be trusted.

## Actors

| Actor       | What they want from this feature                                       |
| ----------- | ---------------------------------------------------------------------- |
| Visitor     | To learn what koryph is, take it into a project and check its releases |
| Contributor | To read the workflow koryph enforces and the pages for changing koryph |
| Maintainer  | To keep one copy of every page, published without a manual step        |

```mermaid
flowchart LR
  M[Markdown in the repository:<br/>docs/user, assets/, docs/dev] --> B[site build: Starlight]
  L[landing page] --> B
  B -->|each push to the main branch or of a release's tag| P[GitHub Pages]
  P --> V[visitor]
```

## Use cases

### UC1 Read the site

- **Actor:** visitor or contributor.
- **Goal:** the reader finds what koryph is, how to install it, and each documentation page.
- **Preconditions:** UC2.
- **Criteria:** AC1 to AC4.
- **Main flow:**
  1. The landing page says what koryph is and links to installing it, to the documentation
     and to the repository.
  2. The documentation has three sections: for users, the workflow koryph enforces, and for
     developers of koryph.
  3. Diagrams are drawn, links between pages lead to the page on the site, and the reader
     can search.
- **Extensions:**
  - A page links to a file the site does not hold, such as a plan or a spec: the link leads
    to that file in the repository.

### UC2 Publish the site

- **Actor:** maintainer.
- **Goal:** the site shows the main branch's pages.
- **Preconditions:** the remote serves the site from its Pages.
- **Criteria:** AC5, AC6.
- **Main flow:**
  1. A push to the main branch, or of a release's tag, starts the build on the remote.
  2. The build publishes the site.
- **Extensions:**
  - 2a. The build fails: the site stays as it was.
  - 2b. A link between pages is broken: the build fails.

### UC3 Preview the site

- **Actor:** maintainer or contributor.
- **Goal:** the site as their checkout would publish it, on their machine.
- **Preconditions:** the dev shell.
- **Criteria:** AC7.
- **Main flow:**
  1. One make target builds the site and serves it locally.
- **Extensions:** none known.

## Functional requirements

### Content

- **F1 Sections** (UC1; AC1, AC2). The site holds the user pages (`docs/user`), the workflow
  pages and role pages koryph ships into every project (`assets/`), and the developer pages
  (`docs/dev`). Decisions, specs and plans stay in the repository only.
- **F2 One copy** (UC1, UC2; AC3). A documentation page is written once, where it is today,
  and the site renders it from there. No copy of a page is tracked.
- **F3 Landing page** (UC1; AC1). The landing page is the site's own: what koryph is, the
  install quick start, and how its releases are verified.
- **F4 Trust pages** (UC1; AC2). The verification page and the page on how koryph is built
  ([releases](releases.md) F9, F10) are user pages.

### Build and publication

- **F5 Starlight** (UC2, UC3). The site is built with Starlight. Its tools are pinned and
  stay out of the `koryph` package and out of a project's dev shell.
- **F6 Published from the main branch** (UC2; AC5). The site shows the main branch, which
  may be ahead of the last release; the landing page names the last release, the newest release
  tag in the build's clone.
- **F7 Address** (UC2). The site is served at `koryph.build`, the project's canonical address.
  The owner points the domain at the remote's Pages.

## Non-functional requirements

| Id  | Category        | Requirement                                                    | Observed by            | Gate |
| --- | --------------- | -------------------------------------------------------------- | ---------------------- | ---- |
| N1  | Maintainability | Adding a documentation page needs no change to the site's code | the review of the plan | no   |
| N2  | Accessibility   | Readable on a phone and with a keyboard alone                  | to be measured         | no   |

## Acceptance criteria

- [x] AC1: the built site has a landing page linking to the install page, the documentation
  and the repository.
- [ ] AC2: each page of `docs/user`, `docs/dev` and the shipped workflow and role pages is in
  the built site under its section, with the verification page among the user pages.
  Missing: the verification page, which comes with the release workflow.
- [x] AC3: the repository tracks no second copy of a documentation page.
- [x] AC4: in the built site a Mermaid diagram is drawn, and a link from one page to another
  leads to that page on the site.
- [ ] AC5: a push to the main branch, and the push of a release's tag, publishes the site; a
  failing build leaves the published site unchanged.
  Missing: a failing build seen to leave the site unchanged; a tag's push seen to publish the site.
- [x] AC6: a broken link between pages fails the build.
- [x] AC7: the preview target serves the site from a checkout.

## Out of scope

- A blog, a changelog page and translated pages.
- Rendering decisions, specs and plans.
- A set of pages for each past release: the site shows the main branch.
