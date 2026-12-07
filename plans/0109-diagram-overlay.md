---
issue: none
spec: specs/site.md
status: draft
size: 172
files:
  - site/public/diagram-overlay.js
  - site/src/site.css
  - site/astro.config.mjs
verify:
  - make lint
  - d=$(mktemp -d) && git clone -q . "$d" && cd "$d" && koryph enter && git diff --quiet a11d9e4 -- site/package.json && make site-build && p=site/dist/workflow/workflow/index.html && grep -qF '<script src="/diagram-overlay.js" type="module"></script>' $p && cmp -s site/public/diagram-overlay.js site/dist/diagram-overlay.js && cd / && rm -rf "$d"
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0109: the enlarged diagram

The second row of the site's build order ([site](../specs/site.md) UC5, F13 to F16, AC19 to
AC45). A diagram opens in a full-window overlay on a click, or on Enter when it has the focus;
the wheel, a pinch and `+` and `-` zoom it, a drag and the arrow keys pan it; Esc, a click
outside it or the close button close it. The overlay is one script of the site's own and a few
rules in its stylesheet; `site/package.json` is not touched. The owner's browser check (AC46 to
AC56) comes after this plan.

astro-mermaid 2.2.1 renders client-side: the built page holds each diagram's source in a
`pre.mermaid`, and its module script draws the `svg` into that `pre` (`innerHTML`) and marks it
`data-processed`. On a theme switch it removes `data-processed` and draws every diagram again
into the same `pre`. The `pre` itself is never replaced, so its `tabindex` survives a redraw,
and the overlay copies whichever `svg` is in the `pre` when it opens (AC25 to AC27).

```mermaid
flowchart LR
  H[built page:<br/>pre.mermaid, the source] -->|astro-mermaid: on load,<br/>on each theme switch| S[the same pre,<br/>its svg inside]
  S -->|diagram-overlay.js, on load| F[pre focusable]
  F -->|click, or Enter when focused| O[dialog over the page,<br/>a copy of the svg, fitted]
  O -->|wheel, pinch, + and -| O
  O -->|drag, arrow keys| O
  O -->|Esc, a click outside the svg,<br/>the close button| F
```

The overlay is a modal `<dialog>` (`showModal()`): it sits in the top layer over the page, the
page behind it is inert so a click there reaches nothing (AC40), Esc closes it, and on close it
returns the focus to the element that had it without scrolling the viewport (AC38, AC42, AC43).

## Steps

1. **The script** (`site/public/diagram-overlay.js`, new). Astro serves `public/` as is, at the
   site's root:

   ```js
   // SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
   // SPDX-License-Identifier: Apache-2.0

   // A diagram opens enlarged over the page on a click, or on Enter when it has the focus. astro-mermaid
   // draws each diagram into its pre.mermaid, and again on a theme switch by replacing only the pre's
   // content, so the pre keeps its tabindex and the overlay copies whichever svg is drawn when it opens.

   const dialog = document.createElement('dialog');
   dialog.className = 'diagram-overlay';
   dialog.setAttribute('aria-label', 'Diagram');
   const closeButton = document.createElement('button');
   closeButton.className = 'diagram-overlay-close';
   closeButton.setAttribute('aria-label', 'Close');
   closeButton.textContent = '×';
   document.body.append(dialog);

   const steps = { ArrowLeft: [-40, 0], ArrowRight: [40, 0], ArrowUp: [0, -40], ArrowDown: [0, 40] };
   const pointers = new Map();
   let svg, scale, x, y, down;

   function place() {
     svg.style.transform = `translate(${x}px, ${y}px) scale(${scale})`;
   }

   // Scales by factor about the window point (px, py), which stays where it is.
   function zoom(factor, px, py) {
     scale *= factor;
     x = px - (px - x) * factor;
     y = py - (py - y) * factor;
     place();
   }

   function open(pre) {
     const drawn = pre.querySelector('svg');
     if (!drawn) return; // not drawn yet, or drawn as an error message
     svg = drawn.cloneNode(true);
     const { width, height } = svg.viewBox.baseVal;
     // The whole diagram in view, scaled down only when it is larger than the window less a margin.
     scale = Math.min(1, (innerWidth - 96) / width, (innerHeight - 96) / height);
     x = (innerWidth - width * scale) / 2;
     y = (innerHeight - height * scale) / 2;
     place();
     dialog.replaceChildren(svg, closeButton);
     // A clicked diagram may not have the focus; the dialog returns it there, without scrolling, on close.
     pre.focus({ preventScroll: true });
     dialog.showModal();
   }

   for (const pre of document.querySelectorAll('pre.mermaid')) pre.tabIndex = 0;

   document.addEventListener('click', (event) => {
     const pre = event.target.closest('pre.mermaid');
     if (pre) open(pre);
   });

   document.addEventListener('keydown', (event) => {
     if (event.key !== 'Enter' || !event.target.matches('pre.mermaid')) return;
     // Otherwise the same Enter presses the close button, which has the focus once the overlay is open.
     event.preventDefault();
     open(event.target);
   });

   dialog.addEventListener('keydown', (event) => {
     const step = steps[event.key];
     if (step) {
       x += step[0];
       y += step[1];
       place();
     } else if (event.key === '+' || event.key === '-') {
       zoom(event.key === '+' ? 1.25 : 0.8, innerWidth / 2, innerHeight / 2);
     } else {
       return;
     }
     event.preventDefault();
   });

   dialog.addEventListener(
     'wheel',
     (event) => {
       event.preventDefault();
       // A trackpad pinch arrives as a wheel event with ctrlKey set and smaller steps.
       zoom(Math.exp(-event.deltaY * (event.ctrlKey ? 0.01 : 0.002)), event.clientX, event.clientY);
     },
     { passive: false },
   );

   dialog.addEventListener('pointerdown', (event) => {
     down = { x: event.clientX, y: event.clientY };
     pointers.set(event.pointerId, down);
   });

   dialog.addEventListener('pointermove', (event) => {
     const last = pointers.get(event.pointerId);
     if (!last) return;
     const now = { x: event.clientX, y: event.clientY };
     const other = [...pointers].find(([id]) => id !== event.pointerId)?.[1];
     if (other) {
       // A touch pinch: two pointers zoom by the change in their distance, about their midpoint.
       const factor = Math.hypot(now.x - other.x, now.y - other.y) / Math.hypot(last.x - other.x, last.y - other.y);
       zoom(factor, (now.x + other.x) / 2, (now.y + other.y) / 2);
     } else {
       x += now.x - last.x;
       y += now.y - last.y;
       place();
     }
     pointers.set(event.pointerId, now);
   });

   for (const type of ['pointerup', 'pointercancel']) {
     dialog.addEventListener(type, (event) => pointers.delete(event.pointerId));
   }

   dialog.addEventListener('click', (event) => {
     // A click outside the diagram closes the overlay; the end of a drag does not. The close button's
     // click comes first, since Enter or Space on it clicks with no pointer down.
     if (
       event.target === closeButton ||
       (!svg.contains(event.target) && Math.hypot(event.clientX - down.x, event.clientY - down.y) < 5)
     ) {
       dialog.close();
     }
   });
   ```

   No pointer capture: it would make the dialog the target of every click and hide whether the
   click was on the diagram. The dialog covers the window, so a drag stays over it.

2. **The styles** (`site/src/site.css`), appended after the layout rules, which stay. The copy
   of the `svg` sits outside `.sl-markdown-content`, so neither Starlight's `max-width: 100%` on
   content images nor astro-mermaid's `pre.mermaid svg` rule reaches it. `overflow: hidden` on
   the root while the dialog is open keeps the page still under keys and touch as well as the
   wheel (UC5 3a); the root keeps its scroll position.

   ```css
   /* The enlarged diagram (public/diagram-overlay.js): a diagram in the page is marked when it has the
      focus, and opens in an overlay that covers the window while the page behind stays still. */
   .sl-markdown-content pre.mermaid[data-processed] {
     cursor: zoom-in;
   }
   .sl-markdown-content pre.mermaid:focus-visible {
     outline: 2px solid var(--sl-color-text-accent);
     outline-offset: 2px;
   }
   :root:has(.diagram-overlay[open]) {
     overflow: hidden;
   }
   .diagram-overlay {
     width: 100%;
     height: 100%;
     max-width: none;
     max-height: none;
     margin: 0;
     padding: 0;
     border: 0;
     overflow: hidden;
     background: var(--sl-color-bg);
     cursor: grab;
     touch-action: none;
     user-select: none;
   }
   .diagram-overlay svg {
     position: absolute;
     top: 0;
     left: 0;
     max-width: none;
     transform-origin: 0 0;
   }
   .diagram-overlay-close {
     position: absolute;
     top: 1rem;
     right: 1rem;
     width: 3rem;
     height: 3rem;
     font-size: 2rem;
     line-height: 1;
     color: var(--sl-color-white);
     background: var(--sl-color-gray-6);
     border: 1px solid var(--sl-color-gray-5);
     border-radius: 50%;
     cursor: pointer;
   }
   ```

   `touch-action: none` hands a touch drag and pinch to the script instead of the browser; the
   close button is placed in the dialog, not in the transformed `svg`, so no zoom moves it out of
   view (AC37).

3. **The script on every page** (`site/astro.config.mjs`). In `starlight({…})`, after
   `customCss`:

   ```js
   // The diagram overlay, the site's own script, served from public/.
   head: [{ tag: 'script', attrs: { src: '/diagram-overlay.js', type: 'module' } }],
   ```

   Starlight adds it to the head of every page it renders, so a page added later needs no change
   (F13, N1). A module script runs once the page is parsed, when every `pre.mermaid` is in the
   document, drawn or not. The landing page loads it too, finds no diagram and adds a closed
   dialog.

4. **The checks** (AC19 to AC43), by hand at 1440 px: `make site` in the plan's worktree, a
   headless Chrome at its default 16 px root font, 1440 by 900, driven over the DevTools
   protocol from a throwaway driver outside the repository, with no package installed. Input
   goes through `Input.dispatchMouseEvent` (clicks, drags, `mouseWheel`, with `modifiers: 2` for
   the trackpad pinch), `Input.dispatchTouchEvent` (two touch points apart and together) and
   `Input.dispatchKeyEvent`. Each check reads `.diagram-overlay`'s `open`, its rectangle, the
   copy's rectangle and `transform`, the close button's rectangle, `document.activeElement`,
   `scrollY` and `location`. The implementer reports what was seen for each:

   - **On `workflow/workflow`**, its first diagram scrolled into view: a click on it opens the
     overlay (AC19), whose rectangle is the window's (AC20), the copy whole in the window and
     its scale below 1 (AC21). In it: a wheel turn each way, a trackpad pinch, a touch pinch each
     way, `+` and `-` change the scale the way the criterion says, with `scrollY` unchanged
     (AC28 to AC34); a drag moves the copy by the drag (AC35); each arrow key moves it (AC36);
     zoomed past the window, the close button's rectangle is inside it (AC37).
   - **Closing**: Esc (AC38); a click outside the copy over a link of the page, `location`
     unchanged (AC39, AC40); the close button (AC41). After each, the active element is the
     `pre` that was opened (AC42) and `scrollY` is what it was before the overlay opened (AC43).
   - **The keyboard**: Tab from the top of the page reaches each diagram of the page in turn
     (AC22), and the focused one matches `:focus-visible` with the 2 px outline (AC23); Enter on
     it opens the overlay, which stays open (AC24).
   - **After a theme switch** (Starlight's theme select, or `data-theme` set on `<html>` as the
     select does), once every `pre.mermaid` is `data-processed` again: AC19, AC22 to AC24 again
     (AC25 to AC27).

   A criterion not met is a failed criterion: the implementer stops and says so. AC44 and AC45
   are the second `verify:` command.

## How it is verified

- **AC44 and AC45**, by the second `verify:` command: a clone of the commit in which
  `site/package.json` is as on `a11d9e4`, built with `make site-build` as the workflow builds it,
  whose `workflow/workflow` loads `/diagram-overlay.js` from the site, the tracked file byte for
  byte.
- **AC19 to AC43**, by step 4: no browser runs in koryph's tests
  ([site](../specs/site.md), before AC8).
- **The second command, run in drafting this plan**, from the dev shell with `mktemp -d` in a
  throwaway folder:
  - at `a11d9e4` on the main branch it exits 1 after `[build] Complete!`: the built
    `workflow/workflow` loads two `/_astro/` modules and inline scripts, no `diagram-overlay.js`;
  - in a throwaway clone of `a11d9e4` with the three files exactly as the steps write them,
    committed there, it exits 0 and removes its clone.
- **That build, tried** in a headless Chrome at 1440 by 900 by step 4's reads on
  `workflow/workflow`: the first diagram (2007 px) opened at scale 0.67, whole in the window;
  each zoom and pan input changed the transform as its criterion says with `scrollY` unchanged;
  zoomed to 4.9 the close button stayed at the top right; Esc, a click outside over the link to
  `/workflow/specs/` and the close button each closed it with `location`, `scrollY` unchanged
  and the focus on the opened `pre`; Tab reached the second diagram with its outline and Enter
  opened it and it stayed open; after a switch to the light theme, both `pre`s kept `tabindex`
  0, and a click and Tab then Enter opened the overlay. The copy drew its arrowheads.

## Expected size

172 added lines of product code, the count of the three files as tried:

| File                 | Added | What                                                                                     |
| -------------------- | ----- | ---------------------------------------------------------------------------------------- |
| `diagram-overlay.js` | 122   | the dialog, its state, placing and zoom, opening, the keys, the wheel, pointers, closing |
| `site.css`           | 48    | the six rules and their comment                                                          |
| `astro.config.mjs`   | 2     | the head entry and its comment                                                           |

The spec estimated 166: its parts times 1.28. The script, 122, is under its parts' 128 (100
times 1.28), since the `<dialog>` brings Esc, the inert page and the focus's return; the styles,
48, are over their 32, since a dialog's defaults (its size, margin, padding and border) each
take a line. Beside it: the whole site landed in 256 lines (0083), the layout in 48 (0107).

## Risks

- **The script follows astro-mermaid 2.2.1 and mermaid 12.4.1**, pinned in
  `site/package-lock.json`: the drawing into the same `pre.mermaid`, `data-processed`, and an
  `svg` with a `viewBox` at its natural size (`useMaxWidth: false`). An upgrade of either checks
  them again.
- **The copy repeats the `svg`'s ids.** Its style rules, keyed by the id, apply to both, and its
  arrowheads resolve to the page's markers, which stay in the document while the overlay is
  open: seen drawn in the trial.
- **The wheel step assumes pixel deltas**, as Chrome and Safari send; Firefox sends lines and
  zooms by smaller steps. The criteria are checked in Chrome.
- **The project has no guide page or linter for CSS or JavaScript**: a gap the implementer
  reports under `Proposed, not built`.
- **No open plan lists these files** (`0110-stats-release` lists `internal/engine/` only), and
  the plan removes no test.
