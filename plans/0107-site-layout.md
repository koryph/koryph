---
issue: none
spec: specs/site.md
status: draft
size: 48
files:
  - site/astro.config.mjs
  - site/src/site.css
  - site/src/components/PageSidebar.astro
  - site/src/components/TwoColumnContent.astro
verify:
  - d=$(mktemp -d) && git clone -q . "$d" && cd "$d" && koryph enter && make site-build && p=site/dist/workflow/workflow/index.html && grep -qF '<mobile-starlight-toc' $p && ! grep -qF right-sidebar $p && cd / && rm -rf "$d"
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0107: the documentation's layout

The first row of the site's build order ([site](../specs/site.md) UC4, F8 to F12, AC8 to AC18).
On this page becomes Starlight's dropdown bar at every width, so no column stands right of the
content; the content column takes the width up to 1080 px with 16 px on each side, body text
keeps 720 px, and diagrams, tables and code blocks take the whole column. F12 is met already by
`site/src/site.css`, which this plan keeps. The overlay (F13 to F16) is the next plan.

Starlight 0.43.2 renders a documentation page through two components this plan overrides with
the site's own, by Starlight's component overrides:

```mermaid
flowchart TB
  P[Starlight's Page] --> T[TwoColumnContent, the site's:<br/>one column, no aside]
  T --> S[PageSidebar, the site's:<br/>MobileTableOfContents only,<br/>the bar under the header]
  T --> M[main pane]
  M --> C[content column, site.css:<br/>up to 1080 px, 16 px each side]
  C --> X[body text: at most 720 px]
  C --> D[diagrams, tables, code blocks:<br/>the whole column]
```

## Steps

1. **The bar** (`site/src/components/PageSidebar.astro`, new). Starlight's own renders the
   dropdown under 72rem and the column from there. The site's renders the dropdown alone, which
   itself renders nothing on a page without On this page, such as the landing page:

   ```astro
   ---
   // SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
   // SPDX-License-Identifier: Apache-2.0

   // On this page is Starlight's dropdown bar at every width, never a column beside the content.
   import MobileTableOfContents from '@astrojs/starlight/components/MobileTableOfContents.astro';
   ---

   <MobileTableOfContents />
   ```

2. **One column** (`site/src/components/TwoColumnContent.astro`, new). Starlight's own puts the
   right sidebar in an aside that takes 300 px or more from 72rem. The site's keeps the slot,
   whose bar is fixed under the header, in a plain block with the aside's `print:hidden`, so a
   printed page has no bar; and the main pane, with the stacking Starlight's main
   pane has, so content with a `z-index` of its own, such as Expressive Code's copy tooltip
   (`99`), stays under the bar.

   ```astro
   ---
   // SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
   // SPDX-License-Identifier: Apache-2.0

   // One column: On this page is the bar (PageSidebar.astro), so the content takes the width.
   ---

   {Astro.locals.starlightRoute.toc && <div class="print:hidden"><slot name="right-sidebar" /></div>}
   <div class="main-pane"><slot /></div>

   <style>
     /* Keeps the content's own stacking under the bar, as Starlight's main pane does. */
     .main-pane {
       isolation: isolate;
     }
   </style>
   ```

3. **The overrides** (`site/astro.config.mjs`). In `starlight({…})`, after `customCss`:

   ```js
   components: {
     PageSidebar: './src/components/PageSidebar.astro',
     TwoColumnContent: './src/components/TwoColumnContent.astro',
   },
   ```

4. **Width, gutters, bar and measure** (`site/src/site.css`), appended after the diagram rules,
   which stay. Starlight's own properties, set on pages with the menu only, so the landing page
   keeps its layout. The site's stylesheet is outside Starlight's cascade layers, so it wins over
   them; `:root[data-has-toc]` also outranks Starlight's `html` rule for the scroll padding from
   72em.

   ```css
   /* The documentation's layout, on pages with the menu. On this page is a bar at every width
      (components/PageSidebar.astro), so the content column takes the window less the menu and 16 px
      on each side, up to 1080 px; past that Starlight centres it. */
   :root[data-has-sidebar] {
     --sl-content-width: 67.5rem;
     --sl-content-pad-x: 1rem;
   }
   /* Starlight drops the bar's height, and its room in the scroll padding, from 72rem, where it drew
      a column instead. */
   :root[data-has-toc] {
     --sl-mobile-toc-height: 3rem;
     scroll-padding-top: calc(1.5rem + var(--sl-nav-height) + var(--sl-mobile-toc-height));
   }
   /* Body text keeps its 720 px measure; diagrams, tables and code blocks take the whole column. */
   [data-has-sidebar] .sl-container > :not(.sl-markdown-content),
   [data-has-sidebar] .sl-markdown-content > :not(pre.mermaid, table, .expressive-code) {
     max-width: 45rem;
   }
   ```

   The first selector of the last rule holds the page title and the footer (its edit link and
   previous and next links) to the measure; the second, each block of the page's Markdown.

5. **Lint**, a regression check: `make lint` passes.

6. **The measurements** (AC8 to AC18), by hand in the preview: `make site` in the plan's
   worktree, a browser at its default 16 px root font, its responsive view at window widths 390,
   1100, 1280, 1440 and 1920 px. Read each width in the inspector's box model or as
   `getBoundingClientRect().width` in its console. The implementer reports, against the spec's
   two tables:

   - **On `user/config`**, which holds a diagram, a table and a code block, at each width: the
     menu (a column and its width, or behind its button); the content column
     (`.sl-markdown-content`); the space from the menu or the window's left edge to the column
     and from the column to the right edge; On this page: the bar's height (its `summary`, 48 px;
     the bar's `nav` measures 49 with its 1 px top border, as under 72rem today) and whether
     anything stands right of the content; the widest block of body text, the page title among
     them; the width of the diagram's block, the table and the code block (AC8 to AC11, AC14,
     AC15).
   - **On the ten pages that hold the 15 diagrams** (`user/install`, `user/skills`,
     `user/config`, `user/jobs`, `workflow/workflow`, `workflow/specs`, `workflow/review`,
     `workflow/compute`, `dev/context`, `dev/architecture`), at each width, for each diagram: that
     its `pre.mermaid` holds a rendered `svg`; the `svg`'s rendered width
     (`getBoundingClientRect().width`) beside its natural width (`viewBox.baseVal.width`, the
     spec's list of 15); and whether its block scrolls, `scrollWidth` greater than `clientWidth`.
     A diagram is whole when it is drawn at its natural width and its block does not scroll, and
     scrolls when it is drawn at its natural width and its block scrolls; drawn narrower, it is
     scaled, which fails F12. The implementer reports how many are whole, and for each of the
     four diagrams of the second table, whole or scrolls (AC16, AC17).
   - **On every documentation page**, each `index.html` under `site/dist/user`,
     `site/dist/workflow` and `site/dist/dev`, at each width: whether the page scrolls sideways,
     `document.documentElement.scrollWidth` greater than `clientWidth` (AC18).
   - **On `workflow/workflow` at 1440 px**: with a heading scrolled to the top of the window, the
     text the bar shows; a click on the bar opens the list of headings over the content, and the
     content's first visible line has not moved (AC12, AC13).

   A number off its table is a failed criterion: the implementer stops and says so.

## Where the spare width goes

Past 1080 px the spare width is split evenly on both sides of the column: that is Starlight's
own `margin-inline: auto` on the column from 72rem, so it costs no line and keeps the column
centred under the bar.

## How it is verified

- **The page**, by the `verify:` command: a clone of the commit, built with `make site-build` as
  the workflow builds it, in which `workflow/workflow` has the dropdown and no right sidebar.
  The layout it produces is step 6's.
- **The measurements**, by step 6: no browser runs in koryph's tests
  ([site](../specs/site.md), before AC8).
- **The command, run before this commit**, from the dev shell with `mktemp -d` in a throwaway
  folder:
  - at `f074c1d` on the main branch it exits 1 after `[build] Complete!`: the built
    `workflow/workflow` has the dropdown and `right-sidebar` three times;
  - in a throwaway clone of `f074c1d` with the four files exactly as the steps write them,
    committed there, it exits 0 and removes its clone.
- **That build, measured** in a headless browser at the five widths, by step 6's reads, on all
  25 documentation pages: every number of the spec's two tables; the bar's `summary` 48 px and
  no right sidebar on any page; each of the 15 diagrams a rendered `svg` drawn at its
  `viewBox` width, which are the spec's 15 widths, whole 0, 2, 5, 9 and 9 times; no page
  scrolling sideways. The landing page's boxes measured the same as on `9e75e6c`.

## Expected size

About 48 added lines of product code, the count of the four files as tried:

| File                     | Added | What                                                        |
| ------------------------ | ----- | ----------------------------------------------------------- |
| `site.css`               | 19    | the three rules and their comments                          |
| `TwoColumnContent.astro` | 16    | the licence lines, the comment, the column and its stacking |
| `PageSidebar.astro`      | 9     | the licence lines, the comment and the dropdown             |
| `astro.config.mjs`       | 4     | the two overrides                                           |

The spec estimated 45. Measured beside it: the whole site landed in 256 lines (0083), the
newest tag in 34 (0102).

## Risks

- **The overrides follow Starlight 0.43.2**, pinned in `site/package-lock.json`: its
  `right-sidebar` slot, the export of `MobileTableOfContents.astro` and its layout properties.
  An upgrade of Starlight checks them again.
- **The header moves a little.** Starlight places the search box from `--sl-content-width` and
  an On this page column it assumes, and from 72rem the header's gaps follow
  `--sl-content-pad-x`, 24 px becoming 16. No criterion covers the header, and the plan leaves
  it.
- **The project has no guide page or linter for CSS, Astro or JavaScript**: a gap the
  implementer reports under `Proposed, not built`.
- **No open plan lists these files**, and the plan removes no test.
