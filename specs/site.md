<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Site: a landing page and the documentation

Inherits: the Contributor and Maintainer actors and P1 of [project](project.md).

Each statement in UC4, UC5, F8 to F16 and AC8 to AC56 is the
owner's request or answer of 2026-12-07, or an existing contract it cites. UC1's second step, F17
to F20 and AC57 to AC61 are the owner's request and answers of 2026-12-21, or a choice of the
planner's that plan `0206-docs-sections` records.

## Problem

koryph is public, and all it shows a visitor is a repository. Its documentation is Markdown
read file by file on the remote, with no entry point that says what koryph is, how to take
it and why it can be trusted.

A reader cannot take in a wide diagram (the owner, 2026-12-07): the page makes the reader
scroll a diagram sideways, and a diagram cannot be clicked to enlarge and explore it. The
content column stops at 720 px however wide the window is, and 13 of the site's 15 diagrams
are wider than it leaves them.

### The layout today

Measured in the built site at a 16 px root font. The site sets none of Starlight 0.43.2's
layout properties, so these are its defaults. A diagram fits when it is no wider than the
column less the 32 px padding of its block; the 15 diagrams are 584, 620, 744, 769, 899, 949,
953, 986, 997, 1107, 1151, 1265, 1563, 1590 and 2007 px wide at their natural size.

| Window  | Menu            | Panel padding | Left of the column | Content column | Right of the column | On this page                   | Diagrams that fit |
| ------- | --------------- | ------------- | ------------------ | -------------- | ------------------- | ------------------------------ | ----------------- |
| 390 px  | behind a button | 16 px         | 16 px              | 358 px         | 16 px               | dropdown bar under the header  | 0                 |
| 1100 px | 300 px column   | 16 px         | 16 px              | 720 px         | 64 px               | dropdown bar under the header  | 2                 |
| 1152 px | 300 px column   | 24 px         | 24 px              | 504 px         | 24 px               | 300 px column, its list 193 px | 0                 |
| 1280 px | 300 px column   | 24 px         | 24 px              | 632 px         | 24 px               | 300 px column, its list 225 px | 1                 |
| 1440 px | 300 px column   | 24 px         | 36 px              | 720 px         | 24 px               | 360 px column, its list 265 px | 2                 |
| 1920 px | 300 px column   | 24 px         | 276 px             | 720 px         | 24 px               | 600 px column, its list 268 px | 2                 |

Panel padding is what Starlight puts on each side of the content: 16 px under 1152 px and
24 px from there. Left and right of the column is the space measured, from the menu or the
window's edge to the column and from the column to On this page or the window's edge: the
padding, and whatever the column leaves once it stops at 720 px. The menu is a column from
800 px (50rem) and On this page from 1152 px (72rem).

What exists already:

- Starlight's stylesheet properties, which the site's own stylesheet can set: the content
  column's greatest width (`--sl-content-width`, 45rem), the one width the menu and the On
  this page column share (`--sl-sidebar-width`, 18.75rem) and the panel padding
  (`--sl-content-pad-x`, 1rem, and 1.5rem from 72rem).
- Starlight's On this page dropdown, shown under 72rem (1152 px): a 48 px bar under the
  header that names the heading being read and opens the list over the content; a link, a
  click outside it or Esc closes it.
- Starlight's component overrides, which replace the part of a page that places On this page.
- A diagram keeps its natural size and scrolls sideways in its block: the site's stylesheet.
- Nothing in Starlight or in the diagram integration enlarges a diagram.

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
  B -->|each push to the main branch| P[GitHub Pages]
  P --> V[visitor]
```

## Use cases

### UC1 Read the site

- **Actor:** visitor or contributor.
- **Goal:** the reader finds what koryph is, how to install it, and each documentation page.
- **Preconditions:** UC2.
- **Criteria:** AC1 to AC4, AC57 to AC61.
- **Main flow:**
  1. The landing page says what koryph is and links to installing it, to the documentation
     and to the repository.
  2. The documentation has seven sections, in the order of F17.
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
  1. A push to the main branch starts the build on the remote.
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

### UC4 Read a diagram in the page

- **Actor:** visitor or contributor.
- **Goal:** a diagram that fits the widened content column is whole in the page, with no
  sideways scrolling.
- **Preconditions:** UC1.
- **Criteria:** AC8 to AC18, AC46 to AC48.
- **Main flow:**
  1. The reader opens a documentation page that has a diagram.
  2. The content column takes the width the menu and the gutters leave, up to its stop; On
     this page is a bar under the header (F8, F10, F11).
  3. Text keeps today's line length (F9). The diagram is drawn whole, at its natural size, in
     a block as wide as the column.
- **Extensions:**
  - 2a. The window is narrower than 800 px: the menu stays behind its button, as today.
  - 3a. The diagram is wider than the column: it keeps its natural size and scrolls sideways
    in its block, as today (F12), and the reader enlarges it (UC5).

### UC5 Explore a diagram enlarged

- **Actor:** visitor or contributor.
- **Goal:** the diagram is over the page at the size of the window, and the reader zooms and
  pans it.
- **Preconditions:** UC1; the diagram is drawn.
- **Criteria:** AC19 to AC45, AC49 to AC56.
- **Main flow:**
  1. The reader clicks a diagram, or moves the focus to it with the keyboard and presses
     Enter.
  2. The diagram opens in an overlay over the page that covers the window, with the whole
     diagram in view, scaled down when it is larger than the window.
  3. The wheel, a pinch, or `+` and `-` zoom the diagram; a drag or the arrow keys pan it.
  4. Esc, a click outside the diagram or the close button closes the overlay. The focus
     returns to the diagram in the page, and the page is where the reader left it.
- **Extensions:**
  - 1a. The reader has switched the theme, which draws every diagram again: the diagram
    still opens.
  - 3a. While the overlay is open, the page behind it neither scrolls nor takes a click.
  - 4a. A touch screen has no Esc, and a zoomed diagram leaves no place outside it to tap:
    the close button stays in view.

```mermaid
flowchart LR
  D[diagram in the page] -->|click, or Enter when focused| O[overlay over the page:<br/>wheel, pinch, + and - zoom;<br/>drag and arrow keys pan]
  O -->|Esc, a click outside the diagram<br/>or the close button: the focus returns| D
```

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

- **F17 Arrangement** (UC1; AC57, AC58). The menu groups the pages by who reads a page and when,
  not by the folder it is kept in, and lists each group in reading order. The first three groups
  start open, the last four closed. The version pages of a guide stand under that guide.

  | Section                 | Pages, in order                                                                                                    | Reader                                   |
  | ----------------------- | ------------------------------------------------------------------------------------------------------------------ | ---------------------------------------- |
  | Using koryph            | the user index, install, review and merge, skills, running under Orca, verify a release                            | a project's owner                        |
  | Reference               | configuration, recorded jobs, compute hosts, troubleshooting                                                       | a project's owner                        |
  | Workflow                | the agent rules, the development workflow, specs, plans, review, testing rules                                     | an agent, and an owner reading the rules |
  | Roles                   | steward, onboarder, designer, planner, supervisor, implementer, reviewer, auditor                                  | an agent in that role                    |
  | Cockpit hosts           | a plain terminal, Rex, supervising under Orca, the steward in Orca                                                 | an agent on that host                    |
  | Language and SDK guides | the guides' index (F20), Bash, Go, Rust, TypeScript, then Svelte with Svelte 4, Svelte 5, SvelteKit 2, SvelteKit 3 | an agent whose plan loads the guide      |
  | Maintaining koryph      | the developer index, architecture, context, testing, secrets and permissions                                       | a maintainer of koryph                   |

- **F18 Guide addresses** (UC1; AC59). A guide is served at `/guides/<name>/` and a version page
  at `/guides/<name>/<file>/`. The addresses the guides had under the workflow's are not kept and
  nothing forwards from them. No other page's address changes.

- **F19 No page left out** (UC1; AC60). The build fails, naming the page, when a page the site
  holds is in no section of the menu.

- **F20 Guides index** (UC1; AC61). The guides' section opens with a page at `/guides/` that says
  what a guide is and lists each guide with the file patterns that load it and its version pages.
  The build makes the page from each guide's front matter; it is the site's own, so no project
  receives it and nothing loads it as a guide.

### Build and publication

- **F5 Starlight** (UC2, UC3). The site is built with Starlight. Its tools are pinned and
  stay out of the `koryph` package and out of a project's dev shell.
- **F6 Published from the main branch** (UC2; AC5). The site shows the main branch, which
  may be ahead of the last release; the landing page names the last release, the newest release
  tag in the build's clone, so it names a new release once a run that a push to the main branch
  started after its tag has succeeded.
- **F7 Address** (UC2). The site is served at `koryph.build`, the project's canonical address.
  The owner points the domain at the remote's Pages.

### Layout

- **F8 Content width** (UC4; AC9, AC15). The content column is as wide as
  the window less the menu and the space of F10, up to 1080 px (67.5rem); it no longer stops
  at 720 px. Diagrams, tables and code blocks use the full column.
- **F9 Text measure** (UC4; AC14, AC47). Body text keeps today's measure: no block
  of it is wider than 720 px (45rem). Body text is every block of a page's content that is
  not a diagram, a table or a code block: headings, paragraphs and lists among them.
- **F10 Gutters** (UC4; AC10). The space on each side of the content column, to the
  menu or the window's edge, is 16 px until the column reaches its stop, and 16 px or more
  past it.
- **F11 On this page** (UC4; AC8, AC11 to AC13, AC46). On this page is the dropdown at
  every window width: a 48 px bar under the header that names the heading being read and
  opens the list over the content. No window width gives it a column. The menu keeps its
  300 px, and stays behind its button under 800 px.
- **F12 Natural size** (UC4; AC16 to AC18, AC48). A diagram is drawn at its natural size at
  every column width and is never scaled to the column; one wider than the column scrolls
  sideways in its block, and the page never scrolls sideways.

### Enlarged diagram

- **F13 Open** (UC5; AC19 to AC27, AC49, AC55). Every diagram of a documentation page opens
  enlarged on a click, and on Enter when it has the focus. Tab reaches each diagram and the
  focused one is marked (N2). The overlay covers the window, over the page, and opens with the
  whole diagram in view. A page added later needs no change for it (N1).
- **F14 Zoom and pan** (UC5; AC28 to AC36, AC50, AC51, AC56). The wheel, a pinch, or `+` and
  `-` zoom the diagram; a drag or the arrow keys pan it (N2).
- **F15 Close** (UC5; AC37 to AC43, AC52 to AC54). Esc, a click outside the diagram or a close
  button that stays in view closes the overlay. The focus returns to the diagram that was
  opened and the page has not scrolled.
- **F16 The site's own script** (UC5; AC44, AC45). The overlay is a small script of the site's
  own, in the site's own files; the site takes no new package for it.

## Non-functional requirements

| Id  | Category        | Requirement                                                    | Observed by            | Gate |
| --- | --------------- | -------------------------------------------------------------- | ---------------------- | ---- |
| N1  | Maintainability | Adding a documentation page needs no change to the site's code | the review of the plan | no   |
| N2  | Accessibility   | Readable on a phone and with a keyboard alone                  | to be measured         | no   |

## Acceptance criteria

- [x] AC1: the built site has a landing page linking to the install page, the documentation
  and the repository.
- [x] AC2: each page of `docs/user`, `docs/dev` and the shipped workflow and role pages is in
  the built site under its section, with the verification page among the user pages.
- [x] AC3: the repository tracks no second copy of a documentation page.
- [x] AC4: in the built site a Mermaid diagram is drawn, and a link from one page to another
  leads to that page on the site.
- [ ] AC5: a run that a push to the main branch starts publishes the commit that push named if it
  succeeds, and after a release's tag the first such run to succeed publishes a landing page
  naming that release; a failing build leaves the published site unchanged.
  Missing: a failing build seen to leave the site unchanged.
- [x] AC6: a broken link between pages fails the build.
- [x] AC7: the preview target serves the site from a checkout.

AC8 to AC56 are read in a built documentation page with a 16 px root font. No browser runs
in koryph's tests ([test tiers](test-tiers.md) is planned), so each is checked by hand in the
preview (UC3) and becomes a browser test when that tier exists.

### Layout: the layout plan

The implementer measures each and reports the number or what was seen. AC8 to AC11, AC14 to
AC16 and AC18 are checked in windows 390, 1100, 1280, 1440 and 1920 px wide, against the first
table. AC17 is checked at the same five widths, against the second table. AC12 and AC13 are
checked at 1440 px only.

- [x] AC8: the menu is as its column says.
- [x] AC9: the content column is as wide as its column says.
- [x] AC10: the space on each side of the content column is what its column says.
- [x] AC11: On this page is a bar 48 px high under the header, and no column stands right of
  the content.
- [x] AC12: at 1440 px, with a heading scrolled to the top of the window, the bar names that
  heading.
- [x] AC13: at 1440 px a click on the bar opens the list of headings over the content, which
  does not move.
- [x] AC14: no block of body text is wider than its column says.
- [x] AC15: a diagram's block, a table's block and a code block are each as wide as their
  column says.
- [x] AC16: of the 15 diagrams the site holds today, as many are whole as their column says:
  those no wider than the content column less the 32 px padding of their block.
- [x] AC17: each diagram of the second table is whole, and its block does not scroll
  sideways, or is drawn at its natural width, and its block scrolls sideways, as the table
  says.
- [x] AC18: no page scrolls sideways.

| Window  | AC8 menu          | AC9 content column | AC10 space on each side      | AC11 On this page  | AC14 widest body text | AC15 widest blocks | AC16 diagrams whole | AC18 page scrolls sideways |
| ------- | ----------------- | ------------------ | ---------------------------- | ------------------ | --------------------- | ------------------ | ------------------- | -------------------------- |
| 390 px  | behind its button | 358 px             | 16 px                        | the bar, no column | 358 px                | 358 px             | 0                   | no                         |
| 1100 px | 300 px column     | 768 px             | 16 px                        | the bar, no column | 720 px                | 768 px             | 2                   | no                         |
| 1280 px | 300 px column     | 948 px             | 16 px                        | the bar, no column | 720 px                | 948 px             | 5                   | no                         |
| 1440 px | 300 px column     | 1080 px            | 16 px or more, 60 px in all  | the bar, no column | 720 px                | 1080 px            | 9                   | no                         |
| 1920 px | 300 px column     | 1080 px            | 16 px or more, 540 px in all | the bar, no column | 720 px                | 1080 px            | 9                   | no                         |

| AC17 diagram                  | 390 px  | 1100 px | 1280 px | 1440 px | 1920 px |
| ----------------------------- | ------- | ------- | ------- | ------- | ------- |
| First of `user/skills`        | scrolls | whole   | whole   | whole   | whole   |
| Second of `user/skills`       | scrolls | scrolls | whole   | whole   | whole   |
| First of `workflow/workflow`  | scrolls | scrolls | scrolls | scrolls | scrolls |
| Second of `workflow/workflow` | scrolls | scrolls | scrolls | whole   | whole   |

### Enlarged diagram: the overlay plan

The implementer checks AC19 to AC43 by hand and reports what was seen; AC44 and AC45 are read
in the repository and in a built page. Each is at 1440 px.

- [x] AC19: a click on a diagram opens the overlay.
- [x] AC20: the open overlay covers the whole window, over the page.
- [x] AC21: the first diagram of `workflow/workflow`, which is wider than the window, opens
  with the whole diagram in view, scaled down.
- [x] AC22: Tab reaches each diagram of a page.
- [x] AC23: the diagram that has the focus is marked.
- [x] AC24: Enter on the focused diagram opens the overlay.
- [x] AC25: after the theme is switched, a click on a diagram opens the overlay.
- [x] AC26: after the theme is switched, Tab reaches a diagram and the focused diagram is
  marked.
- [x] AC27: after the theme is switched, Enter on the focused diagram opens the overlay.
- [x] AC28: in the overlay the wheel turned one way enlarges the diagram.
- [x] AC29: in the overlay the wheel turned the other way shrinks the diagram.
- [x] AC30: in the overlay a pinch apart enlarges the diagram.
- [x] AC31: in the overlay a pinch together shrinks the diagram.
- [x] AC32: in the overlay `+` enlarges the diagram.
- [x] AC33: in the overlay `-` shrinks the diagram.
- [x] AC34: a turn of the wheel in the overlay does not scroll the page behind.
- [x] AC35: in the overlay a drag moves the diagram with the pointer.
- [x] AC36: in the overlay each of the four arrow keys moves the diagram.
- [x] AC37: with the diagram enlarged past the size of the window, the close button is in
  view.
- [x] AC38: Esc closes the overlay.
- [x] AC39: a click outside the diagram closes the overlay.
- [x] AC40: that click does nothing on the page behind: over a link of the page, the page
  does not follow the link.
- [x] AC41: the close button closes the overlay.
- [x] AC42: after each of AC38, AC39 and AC41 the focus is on the diagram that was opened.
- [x] AC43: after each of AC38, AC39 and AC41 the page is scrolled where it was.
- [x] AC44: `site/package.json` names the same packages as before: none added, none removed.
- [x] AC45: the overlay's code is in the site's own files: its source is tracked under
  `site/`, and a built page loads it from the site and from no other host.

### The owner's browser check: after both plans

The owner, in their own browser on the preview, in a window 1152 px wide or wider.

- [x] AC46: on `workflow/workflow` On this page is a bar under the header, and a click on it
  opens its list.
- [x] AC47: on `workflow/workflow` text reads at today's line length and the diagrams'
  blocks are wider than the text.
- [x] AC48: both diagrams of `user/skills` are whole, with no sideways scrolling.
- [x] AC49: a click on the first diagram of `workflow/workflow` opens it over the page with
  the whole diagram in view.
- [x] AC50: the wheel, or a pinch on the trackpad, zooms that diagram.
- [x] AC51: a drag pans that diagram.
- [x] AC52: Esc closes it, and the page is where it was.
- [x] AC53: opened again, a click outside the diagram closes it.
- [x] AC54: opened again, the close button closes it.
- [x] AC55: on `workflow/specs`, Tab reaches the second diagram and Enter opens it.
- [x] AC56: `+`, `-` and the arrow keys zoom and pan that diagram.

### Arrangement: the sections plan

AC57 to AC61 are read in the built site and checked by the plan's `verify:` commands.

- [x] AC57: the menu of a built page holds F17's seven sections and their pages in F17's order,
  and no other page.
- [x] AC58: in the menu of the install page the first three sections are open and the last four
  closed.
- [x] AC59: each guide and version page is built under `/guides/`, no page is built at a guide's
  earlier address, and no built page, site file, spec or documentation page names one.
- [x] AC60: with a page added that the menu leaves out, the site's build fails and names it.
- [x] AC61: the built guides index links each guide and each version page and shows a pattern of
  each guide's `covers:`, and `assets/` holds no index page.

## Order of building

Two plans that land independently: each merges on its own criteria, neither needs the
other's code, and either can go first. The owner's browser check comes after both.

```mermaid
flowchart LR
  A[layout plan:<br/>content width, text measure,<br/>gutters, On this page] --> C[the owner's browser check]
  B[overlay plan:<br/>open, zoom, pan, close] --> C
```

Each `size:` is an estimate in added product lines: the sum of its parts times 1.28. The two
site plans that added code landed over their `size:` by that much or less, by their merge
records: `0083-site` added 256 against 200, 1.28 times; `0102-site-last-release` added 34
against 28, 1.21 times. The site's stylesheets, scripts and components count as product, a
test of them included: of the site's files `[refinement]` of `koryph.toml` leaves out only
`site/package-lock.json`, and its test glob is `*_test.go`.

| Plan                               | Criteria     | Parts                                                                                                                                           | `size:`, an estimate |
| ---------------------------------- | ------------ | ----------------------------------------------------------------------------------------------------------------------------------------------- | -------------------- |
| Layout (F8 to F12)                 | AC8 to AC18  | The width, its stop and the gutters: 10. The text measure: 5. On this page as the dropdown at every width: 20                                   | 45                   |
| Overlay (F13 to F16)               | AC19 to AC45 | Each diagram focusable, also after it is drawn again: 15. Open and close: 25. Zoom by wheel, pinch and keys: 40. Pan: 20. Styles: 25. Wiring: 5 | 166                  |
| Neither: the owner's browser check | AC46 to AC56 |                                                                                                                                                 |                      |

## Out of scope

- A blog, a changelog page and translated pages.
- Rendering decisions, specs and plans.
- Forwarding from an address a page no longer has.
- Showing a guide's `covers:` on the guide's own page, and a command reference.
- A set of pages for each past release: the site shows the main branch.
- Scaling a diagram to the column: the owner ruled it out.
- The menu's width, and the landing page's layout.
- Enlarging anything but a diagram, and changing the diagrams themselves.
