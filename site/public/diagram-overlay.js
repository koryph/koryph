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
