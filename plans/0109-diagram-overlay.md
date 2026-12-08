---
issue: none
spec: specs/site.md
status: approved
size: 184
files:
  - site/public/diagram-overlay.js
  - site/src/site.css
  - site/astro.config.mjs
verify:
  - make lint
  - d=$(mktemp -d) && git clone -q . "$d" && cd "$d" && koryph enter && git diff --quiet a11d9e4 -- site/package.json && make site-build && p=site/dist/workflow/workflow/index.html && test "$(grep -o '<script[^>]*diagram-overlay[^>]*>' $p)" = '<script src="/diagram-overlay.js" type="module">' && cmp -s site/public/diagram-overlay.js site/dist/diagram-overlay.js && cd / && rm -rf "$d"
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
`data-processed`. On a theme switch, Starlight's theme select or its Auto theme following the
system, it removes `data-processed` and draws every diagram again into the same `pre`. The `pre`
itself is never replaced, so its `tabindex` survives a redraw, and the overlay takes whichever
`svg` is in the `pre` when it opens (AC25 to AC27).

The `svg` moves into the overlay, so each id stays once in the document, and a block of its size
holds its place in the `pre`, so the page does not move. When the dialog has closed, the `svg`
goes back in that block's place. If a theme switch drew the diagram again while the overlay was
open, the new drawing has replaced the block: the old `svg` is removed, so the closed dialog holds
none. A reopening that comes before the queued `close` event does that first, and the late event
then finds the dialog open and leaves it alone.

```mermaid
flowchart LR
  H[built page:<br/>pre.mermaid, the source] -->|astro-mermaid: on load,<br/>on each theme switch| S[the same pre,<br/>its svg inside]
  S -->|diagram-overlay.js, on load| F[pre focusable]
  F -->|click, or Enter when focused:<br/>the svg moves, a block holds its place| O[dialog over the page,<br/>the svg fitted]
  O -->|wheel, pinch, + and -| O
  O -->|drag, arrow keys| O
  O -->|Esc, a click outside the svg,<br/>the close button| C{the block still<br/>in the pre?}
  C -->|yes: the svg goes back in its place| F
  C -->|no, drawn again: the old svg is removed| F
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
   const placeholder = document.createElement('div');
   let svg, scale, x, y, moved;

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

   // Puts the svg back in the page, or drops it when a theme switch drew the page's diagram again meanwhile.
   function restore() {
     pointers.clear();
     svg.style.transform = '';
     if (placeholder.isConnected) placeholder.replaceWith(svg);
     else svg.remove();
     svg = null;
   }

   function open(pre) {
     // A reopening can come before the close event of the last opening has run.
     if (svg) restore();
     svg = pre.querySelector('svg');
     if (!svg) return; // not drawn yet, or drawn as an error message
     const { width, height } = svg.viewBox.baseVal;
     // The svg moves into the overlay; a block of its size holds its place, so the page does not move.
     placeholder.style.cssText = `width: ${width}px; height: ${height}px; flex-shrink: 0`;
     svg.replaceWith(placeholder);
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
     if (pointers.size === 0) moved = false;
     pointers.set(event.pointerId, { x: event.clientX, y: event.clientY });
   });

   dialog.addEventListener('pointermove', (event) => {
     const last = pointers.get(event.pointerId);
     if (!last) return;
     const now = { x: event.clientX, y: event.clientY };
     const other = [...pointers].find(([id]) => id !== event.pointerId)?.[1];
     // A hand's jitter during a click stays within 5 px of where it pressed, about where browsers start a
     // drag; until one pointer goes farther it moves nothing, and a click ending it still closes the overlay.
     if (!other && !moved && Math.hypot(now.x - last.x, now.y - last.y) < 5) return;
     moved = true;
     if (other) {
       const before = Math.max(1, Math.hypot(last.x - other.x, last.y - other.y));
       const after = Math.max(1, Math.hypot(now.x - other.x, now.y - other.y));
       zoom(after / before, (now.x + other.x) / 2, (now.y + other.y) / 2);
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

   // A click outside the diagram closes the overlay; one that ends a drag or a pinch does not.
   dialog.addEventListener('click', (event) => {
     if (event.target === closeButton || (!svg.contains(event.target) && !moved)) dialog.close();
   });

   // The event is queued: by the time it runs, a reopening may have restored the svg and opened the dialog again.
   dialog.addEventListener('close', () => {
     if (!dialog.open && svg) restore();
   });
   ```

   No pointer capture: it would make the dialog the target of every click and hide whether the
   click was on the diagram. The dialog covers the window, so a drag stays over it. A
   one-pointer gesture moves the diagram only once the pointer goes 5 px from where it pressed,
   and `moved` then records it: a click whose hand jitters within those 5 px still closes the
   overlay (AC39), and a drag that comes back to where it started does not. Two pointers pinch
   from their first movement, so a small pinch zooms. `restore()` forgets the pointers, so one
   pressed when Esc closed the overlay does not pan the next diagram opened. A pinch's distances
   are at least 1 px, so two touches at one point never make the scale 0 or `NaN`.

2. **The styles** (`site/src/site.css`), appended after the layout rules, which stay. In the
   overlay the `svg` is outside `.sl-markdown-content` and `pre.mermaid`, so neither Starlight's
   `max-width: 100%` on content images nor astro-mermaid's `pre.mermaid svg` rule reaches it.
   `overflow: hidden` on the root while the dialog is open keeps the page still under keys and
   touch as well as the wheel (UC5 3a); the root keeps its scroll position.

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
   head: [{ tag: 'script', attrs: { src: '/diagram-overlay.js', type: 'module' } }],
   ```

   Starlight adds it to the head of every page it renders, so a page added later needs no change
   (F13, N1). A module script runs once the page is parsed, when every `pre.mermaid` is in the
   document, drawn or not. The landing page loads it too, finds no diagram and adds a closed
   dialog.

4. **The checks** (AC19 to AC43), by hand at 1440 px, on the main branch and then on the plan's
   branch: `make site` in a throwaway clone of each, a headless Chrome at its default 16 px root
   font, 1440 by 900, driven over the DevTools protocol from a throwaway driver outside the
   repository, with no package installed. Input goes through `Input.dispatchMouseEvent` (clicks,
   drags, `mouseWheel`, with `modifiers: 2` for the trackpad pinch), `Input.dispatchTouchEvent`
   (two touch points apart, together, and from one point) and `Input.dispatchKeyEvent`. Each check
   reads `.diagram-overlay`'s `open`, its rectangle, the `svg`'s rectangle and scale, the close
   button's rectangle, `document.activeElement`, `scrollY`, `location`, each `pre.mermaid`'s
   `svg` and its id, and the count of repeated ids in the document. The implementer reports what
   was seen for each, on both branches, beside the record under How it is verified:

   - **On `workflow/workflow`**, its first diagram scrolled into view: a click on it opens the
     overlay (AC19), whose rectangle is the window's (AC20), the `svg` whole in the window and
     its scale below 1, the `pre`'s height unchanged (AC21). In it: a wheel turn each way, a
     trackpad pinch, a touch pinch each way, `+` and `-` change the scale the way the criterion
     says, with `scrollY` unchanged (AC28 to AC34); a touch pinch of 4 px per finger zooms; a touch
     pinch from one point leaves a finite scale; a drag moves the `svg` by the drag (AC35); a drag outside the `svg` that returns to
     its start leaves the overlay open, and a click outside it whose pointer jitters within 4 px of
     its press closes it; each arrow key moves the `svg` (AC36); zoomed with `+`
     eight times, the close button's rectangle is inside the window (AC37) and a click on it
     closes the overlay (AC41).
   - **Closing**: Esc (AC38); a click outside the `svg` over a link of the page, `location`
     unchanged (AC39, AC40); the close button (AC41). After each, the active element is the
     `pre` that was opened (AC42), `scrollY` is what it was before the overlay opened (AC43), the
     `pre` holds its `svg` with the same id, and no id is repeated. Esc in the middle of a drag,
     then reopening and moving the pointer with no button: the `svg` does not move. In one task,
     from the console, `close()` on the dialog then a click on the same diagram, and on the other
     diagram: the overlay is open with the diagram last clicked, and the other `pre` holds its
     `svg`.
   - **The keyboard**: Tab reaches each diagram of the page in turn (AC22), and the focused one
     matches `:focus-visible` with the 2 px outline (AC23); Enter on it opens the overlay, which
     stays open (AC24).
   - **After a theme switch** (`data-theme` set on `<html>`, as Starlight's theme select does),
     once every `pre.mermaid` is `data-processed` again: the `pre`'s `svg` has a new id, and a
     click opens the overlay with that `svg` (AC25); Tab and Enter again (AC26, AC27). A theme
     switch while the overlay is open, then Esc: each `pre` holds one newly drawn `svg`, the
     dialog holds no `svg`, and no id is repeated.

   A criterion not met on the plan's branch is a failed criterion: the implementer stops and
   says so. AC44 and AC45 are the second `verify:` command.

## How it is verified

- **AC44 and AC45**, by the second `verify:` command: a clone of the commit in which
  `site/package.json` is as on `a11d9e4`, built with `make site-build` as the workflow builds it,
  whose `workflow/workflow` has exactly one script element naming the overlay, a module loaded
  from the site's own root, and that file is the tracked one byte for byte.

- **AC19 to AC43**, by step 4: no browser runs in koryph's tests
  ([site](../specs/site.md), before AC8).

- **The second command, run in drafting this plan**, from the dev shell with `mktemp -d` in a
  throwaway folder:

  - at `66500d4` on the main branch it exits 1 after `[build] Complete!`: the built
    `workflow/workflow` has no script element naming the overlay;
  - in a throwaway clone of `73149f5` with the three files exactly as the steps write them,
    committed there, it exits 0 and removes its clone.

- **Step 4, run in drafting this plan** on `workflow/workflow`, each build served from a
  throwaway clone:

  | Check                                                         | Main branch (`c2bb3c3`)                                                                              | With the three files                                                                        |
  | ------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
  | AC19 to AC21: click the first diagram (2007 px)               | nothing opens; the page has no overlay                                                               | opens; dialog 1440 by 900; `svg` 1344 by 205 at (48, 348), scale 0.67; `pre` 338 px still   |
  | AC28, AC29, AC34: wheel up, down                              | the page scrolls (`scrollY` 139 to 0 to 200)                                                         | scale 0.67 to 1.00 to 0.67; `scrollY` 139                                                   |
  | Trackpad pinch apart                                          | the page scrolls                                                                                     | scale 0.67 to 0.82                                                                          |
  | AC30, AC31: touch pinch apart, together                       | the page scrolls                                                                                     | scale 0.82 to 4.09 to 0.82                                                                  |
  | Touch pinch, each finger 4 px apart (40 to 48 px)             | not run: no overlay                                                                                  | scale 0.82 to 0.98                                                                          |
  | Touch pinch from one point and back                           | nothing to zoom                                                                                      | scale 0.98, finite                                                                          |
  | AC32, AC33: `+`, `-`                                          | nothing                                                                                              | scale 0.82 to 1.02 to 0.82                                                                  |
  | AC36: each arrow key                                          | the page scrolls on up and down                                                                      | the `svg` moves 40 px left, right, up, down                                                 |
  | AC35: drag by (+100, +50)                                     | nothing                                                                                              | the `svg` moves by (+100, +50)                                                              |
  | Drag outside the `svg` and back to its start                  | nothing                                                                                              | stays open                                                                                  |
  | AC39: click outside, the pointer jittering within 4 px        | no overlay to close                                                                                  | closes (the path about 25 px)                                                               |
  | AC37, AC41: `+` eight times, then a click on the close button | nothing                                                                                              | scale 4.88; button at (1376, 16) to (1424, 64); the click closes                            |
  | AC38: Esc                                                     | nothing                                                                                              | closes                                                                                      |
  | AC39, AC40: click outside over the link to `/workflow/specs/` | no overlay to close                                                                                  | closes; `location` unchanged                                                                |
  | AC42, AC43: after each close                                  | none                                                                                                 | focus on the opened `pre`; `scrollY` 139 as before; its `svg` back, same id; no repeated id |
  | Esc mid-drag, reopen, move with no button                     | none                                                                                                 | the `svg` does not move                                                                     |
  | `close()` and a click on the same diagram in one task         | none                                                                                                 | open with that diagram; its `pre` holds the block; no repeated id                           |
  | `close()` and a click on the other diagram in one task        | none                                                                                                 | open with the second; the first `pre` holds its `svg` again; after Esc both do              |
  | AC22, AC23: Tab                                               | reaches only the first diagram, which scrolls sideways, with Chrome's 1 px outline; never the second | reaches the second, then the first; `:focus-visible`, 2 px solid outline                    |
  | AC24: Enter on the focused diagram                            | nothing                                                                                              | opens and stays open; after Esc `scrollY` unchanged, focus on the `pre`                     |
  | AC25: theme switch, then click                                | the `svg` drawn again with a new id; nothing opens                                                   | the `svg` drawn again with a new id; the overlay shows that `svg`                           |
  | AC26, AC27: Tab and Enter after the switch                    | as AC22 and AC24                                                                                     | reaches a diagram, `:focus-visible`; Enter opens                                            |
  | Theme switch while open, then Esc                             | none                                                                                                 | each `pre` holds one newly drawn `svg`; the dialog holds none; no repeated id               |

## Expected size

184 added lines of product code, the count of the three files as tried:

| File                 | Added | What                                                                                                |
| -------------------- | ----- | --------------------------------------------------------------------------------------------------- |
| `diagram-overlay.js` | 135   | the dialog, its state, placing and zoom, restoring, opening, the keys, the wheel, pointers, closing |
| `site.css`           | 48    | the six rules and their comment                                                                     |
| `astro.config.mjs`   | 1     | the head entry                                                                                      |

The spec estimated 166: its parts times 1.28. The script, 135, is near its parts' 128 (100
times 1.28): the `<dialog>` brings Esc, the inert page and the focus's return, and moving the
`svg` back after a close, or a reopening, costs about what they save; the styles,
48, are over their 32, since a dialog's defaults (its size, margin, padding and border) each
take a line. Beside it: the whole site landed in 256 lines (0083), the layout in 48 (0107).

## Risks

- **The script follows astro-mermaid 2.2.1 and mermaid 12.4.1**, pinned in
  `site/package-lock.json`: the drawing into the same `pre.mermaid`, `data-processed`, and an
  `svg` with a `viewBox` at its natural size (`useMaxWidth: false`). An upgrade of either checks
  them again.
- **The wheel step assumes pixel deltas**, as Chrome and Safari send; Firefox sends lines and
  zooms by smaller steps. The criteria are checked in Chrome.
- **The project has no guide page or linter for CSS or JavaScript**: a gap the implementer
  reports under `Proposed, not built`.
- **No open plan lists these files** (`0110-stats-release` lists `internal/engine/` only), and
  the plan removes no test.
