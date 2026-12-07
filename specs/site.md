<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Site: a landing page and the documentation

Inherits: the Contributor and Maintainer actors and P1 of [project](project.md).

UC4, UC5, F8 to F16 and AC8 to AC17 are **Status:** planned. Each statement in them is the
owner's request or answer of 2026-12-07, or an existing contract it cites.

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

| Window         | Menu            | Gutter | Content column           | Gutter | On this page                   | Diagrams that fit |
| -------------- | --------------- | ------ | ------------------------ | ------ | ------------------------------ | ----------------- |
| under 800 px   | behind a button | 16 px  | the rest, 720 px at most | 16 px  | dropdown bar under the header  |                   |
| 800 to 1151 px | 300 px column   | 16 px  | the rest, 720 px at most | 16 px  | dropdown bar under the header  | 2 at 1100 px      |
| 1152 px        | 300 px column   | 24 px  | 504 px                   | 24 px  | 300 px column, its list 193 px | 0                 |
| 1280 px        | 300 px column   | 24 px  | 632 px                   | 24 px  | 300 px column, its list 225 px | 1                 |
| 1440 px        | 300 px column   | 36 px  | 720 px                   | 24 px  | 360 px column, its list 265 px | 2                 |
| 1920 px        | 300 px column   | 276 px | 720 px                   | 24 px  | 600 px column, its list 268 px | 2                 |

What exists already:

- Starlight's stylesheet properties, which the site's own stylesheet can set: the content
  column's greatest width (`--sl-content-width`, 45rem), the one width the menu and the On
  this page column share (`--sl-sidebar-width`, 18.75rem) and the gutter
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

### UC4 Read a diagram in the page

- **Actor:** visitor or contributor.
- **Goal:** a diagram that fits the widened content column is whole in the page, with no
  sideways scrolling.
- **Preconditions:** UC1.
- **Criteria:** AC8 to AC10, AC17.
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
- **Criteria:** AC11 to AC17.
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

### Build and publication

- **F5 Starlight** (UC2, UC3). The site is built with Starlight. Its tools are pinned and
  stay out of the `koryph` package and out of a project's dev shell.
- **F6 Published from the main branch** (UC2; AC5). The site shows the main branch, which
  may be ahead of the last release; the landing page names the last release, the newest release
  tag in the build's clone.
- **F7 Address** (UC2). The site is served at `koryph.build`, the project's canonical address.
  The owner points the domain at the remote's Pages.

### Layout

- **F8 Content width** (UC4; AC8, AC9, AC17). The content column is as wide as the window
  less the menu and the gutters, up to 1080 px (67.5rem); it no longer stops at 720 px.
  Diagrams, tables and code blocks use the full column.
- **F9 Text measure** (UC4; AC8, AC9). Body text keeps today's measure: no line of it is
  longer than 720 px (45rem).
- **F10 Gutters** (UC4; AC9). Where the menu is a column, the gutter on each side of the
  content column is 16 px; past the column's stop it is 16 px or more.
- **F11 On this page** (UC4; AC8, AC9). On this page is the dropdown at every window width:
  a 48 px bar under the header that names the heading being read and opens the list over
  the content. No window width gives it a column. The menu keeps its 300 px.
- **F12 Natural size** (UC4; AC10). A diagram is drawn at its natural size at every column
  width and is never scaled to the column; one wider than the column scrolls sideways in its
  block.

### Enlarged diagram

- **F13 Open** (UC5; AC11, AC12). Every diagram of a documentation page opens enlarged on a
  click, and on Enter when it has the focus. Tab reaches each diagram and the focused one is
  marked (N2). The overlay covers the window, over the page, and opens with the whole
  diagram in view. A page added later needs no change for it (N1).
- **F14 Zoom and pan** (UC5; AC13, AC14, AC17). The wheel, a pinch, or `+` and `-` zoom the
  diagram; a drag or the arrow keys pan it (N2).
- **F15 Close** (UC5; AC15). Esc, a click outside the diagram or a close button that stays
  in view closes the overlay. The focus returns to the diagram that was opened and the page
  has not scrolled.
- **F16 The site's own script** (UC5; AC16). The overlay is a small script of the site's
  own; the site takes no new package for it.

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

AC8 to AC15 are read in a built documentation page with a 16 px root font, in a window 1440 px
wide unless one names another width. No browser runs in koryph's tests
([test tiers](test-tiers.md) is planned): the implementer checks AC11 to AC15 by hand in the
preview (UC3) and reports what was seen, the owner checks AC17, and AC11 to AC15 become
browser tests when that tier exists.

- [ ] AC8: the menu is 300 px wide and the content column 1080 px. On this page is a 48 px
  bar under the header that names the heading being read and opens the list over the
  content; no column stands right of the content. A diagram's block, a table and a code
  block are as wide as the column, and no paragraph is wider than 720 px.
- [ ] AC9: the content column is 768 px in a window 1100 px wide, 948 px in one 1280 px wide
  and 1080 px in one 1920 px wide. At 1100 px and 1280 px the gutter on each side of it is
  16 px. At each width On this page is the bar and no paragraph is wider than 720 px.
- [ ] AC10: no page scrolls sideways. A diagram no wider than the content column less 32 px
  is whole and its block does not scroll sideways; a wider one is drawn at its natural width
  and its block scrolls. At 1440 px, 9 of today's 15 diagrams are whole, among them both of
  `user/skills` and the second of `workflow/workflow`, whose first scrolls. At 1100 px, 2
  are whole, among them the first of `user/skills`, whose second scrolls as both of
  `workflow/workflow` do.
- [ ] AC11: a click on a diagram opens the overlay, which covers the window with the whole
  diagram in view.
- [ ] AC12: Tab reaches each diagram and marks the focused one; Enter on it opens the
  overlay. Both hold after the theme is switched.
- [ ] AC13: in the overlay the wheel one way enlarges the diagram and the other way shrinks
  it; a pinch does the same, and so do `+` and `-`. The page behind does not scroll.
- [ ] AC14: in the overlay a drag moves the diagram with the pointer, and the arrow keys
  move it.
- [ ] AC15: Esc closes the overlay, and so do a click outside the diagram and the close
  button; after each, the focus is on the diagram that was opened and the page is scrolled
  where it was.
- [ ] AC16: `site/package.json` names the packages it named before, and no other.
- [ ] AC17: the owner, in their own browser on the previewed site (UC3), reads
  `workflow/workflow` and `workflow/specs`, opens the widest diagram of each, zooms, pans
  and closes it, and finds each as this spec says.

## Order of building

Two plans, the second drafted after the first merges. Neither needs the other.

```mermaid
flowchart LR
  A[1 layout:<br/>content width, gutters,<br/>On this page] --> B[2 enlarged diagram:<br/>open, zoom, pan, close]
  B --> C[the owner's browser check]
```

Sizes are targets in added product lines, each range from the sum of its parts to 1.4 times
it. The site's stylesheets, scripts and components count as product, a test of them included:
of the site's files `[refinement]` of `koryph.toml` leaves out only `site/package-lock.json`,
and its test glob is `*_test.go`.

| #   | Plan                                        | Parts                                                                                                                                           | `size:`    |
| --- | ------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- | ---------- |
| 1   | Layout (F8 to F12; AC8 to AC10)             | The width, its stop and the gutters: 10. The text measure: 5. On this page as the dropdown at every width: 20                                   | 35 to 50   |
| 2   | Enlarged diagram (F13 to F16; AC11 to AC17) | Each diagram focusable, also after it is drawn again: 15. Open and close: 25. Zoom by wheel, pinch and keys: 40. Pan: 20. Styles: 25. Wiring: 5 | 130 to 180 |

The two site plans that added code landed at 1.3 to 1.4 times their `size:`: `0083-site`,
200, added 287; `0102-site-last-release`, 28, added 36.

## Out of scope

- A blog, a changelog page and translated pages.
- Rendering decisions, specs and plans.
- A set of pages for each past release: the site shows the main branch.
- Scaling a diagram to the column: the owner ruled it out.
- The menu's width, and the landing page's layout.
- Enlarging anything but a diagram, and changing the diagrams themselves.
