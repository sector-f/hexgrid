import { createPicture } from './picture.js';

// createZoom adds zooming and panning to a view of a design. The viewport
// element shows the design, and its content box, inside its padding, is
// the visible area. The design measures contentWidth by contentHeight in
// its own units, which setContent sets, together with the position of its top
// left corner.
//
// At a zoom of 1, the whole design fits the visible area. The mouse wheel
// and a trackpad pinch zoom around the pointer, the + and - keys zoom
// around the middle of the view, and the 0 key fits the design again. The
// zoom controls in the corner of controlsParent do the same. Dragging
// with the right mouse button pans the view, and so does dragging with
// another button while panWith(event) returns true for the pointerdown
// event. If spacePan is true, holding the space bar also pans.
//
// After each change, createZoom calls apply with the visible area in the
// design's units: x and y are the coordinates of its top-left corner,
// width and height are its size, scale is the number of CSS pixels per
// unit, and zoom is the zoom. paddingLeft and paddingTop are the
// viewport's padding in CSS pixels. While the user turns the wheel or
// drags, createZoom calls apply at most once per frame.
export function createZoom({ viewport, controlsParent, apply, panWith, spacePan = false, maxZoom = 32 }) {
  let contentWidth = 0;
  let contentHeight = 0;
  let contentX = 0;
  let contentY = 0;
  let zoom = 1;
  let center = { x: 0, y: 0 };
  let pan = null;
  let spaceHeld = false;
  let frame = 0;

  const controls = document.createElement('div');
  controls.className = 'zoom-controls';
  controls.hidden = true;
  const button = (text, label, title) => {
    const b = document.createElement('button');
    b.type = 'button';
    b.textContent = text;
    b.setAttribute('aria-label', label);
    b.title = title;
    return b;
  };
  const zoomOut = button('−', 'Zoom out', 'Zoom out (-)');
  const level = document.createElement('span');
  level.className = 'zoom-level';
  const zoomIn = button('+', 'Zoom in', 'Zoom in (+)');
  const fit = button('Fit', 'Fit the design to the view', 'Fit the design to the view (0)');
  controls.append(zoomOut, level, zoomIn, fit);
  controlsParent.append(controls);

  // area returns the visible area in CSS pixels: the viewport's content
  // box, and where it starts on the screen.
  function area() {
    const rect = viewport.getBoundingClientRect();
    const style = getComputedStyle(viewport);
    const padding = {
      left: parseFloat(style.paddingLeft) || 0,
      right: parseFloat(style.paddingRight) || 0,
      top: parseFloat(style.paddingTop) || 0,
      bottom: parseFloat(style.paddingBottom) || 0
    };
    return {
      left: rect.left + padding.left,
      top: rect.top + padding.top,
      width: rect.width - padding.left - padding.right,
      height: rect.height - padding.top - padding.bottom,
      padding
    };
  }

  function fitScale(a) {
    return Math.min(a.width / contentWidth, a.height / contentHeight);
  }

  // clamp keeps the middle of the view on the design. At a zoom of 1, it
  // centers the design.
  function clamp() {
    zoom = Math.min(Math.max(zoom, 1), maxZoom);
    if (zoom === 1) {
      center = { x: contentX + contentWidth / 2, y: contentY + contentHeight / 2 };
      return;
    }
    center.x = Math.min(Math.max(center.x, contentX), contentX + contentWidth);
    center.y = Math.min(Math.max(center.y, contentY), contentY + contentHeight);
  }

  function update() {
    cancelAnimationFrame(frame);
    frame = 0;
    if (!(contentWidth > 0 && contentHeight > 0)) return;
    const a = area();
    if (a.width <= 0 || a.height <= 0) return;
    clamp();
    const scale = fitScale(a) * zoom;
    apply({
      x: center.x - a.width / (2 * scale),
      y: center.y - a.height / (2 * scale),
      width: a.width / scale,
      height: a.height / scale,
      scale,
      zoom,
      paddingLeft: a.padding.left,
      paddingTop: a.padding.top
    });
    level.textContent = Math.round(zoom * 100) + '%';
    zoomOut.disabled = zoom <= 1;
    fit.disabled = zoom <= 1;
    zoomIn.disabled = zoom >= maxZoom;
    viewport.dataset.zoomed = String(zoom > 1);
  }

  function updateSoon() {
    frame ||= requestAnimationFrame(update);
  }

  // zoomAt multiplies the zoom by factor and keeps the point of the
  // design under the screen position (clientX, clientY) in place. Without
  // a position, it keeps the middle of the view in place.
  function zoomAt(factor, clientX, clientY) {
    if (!(contentWidth > 0 && contentHeight > 0)) return;
    const a = area();
    const px = clientX === undefined ? a.width / 2 : clientX - a.left;
    const py = clientY === undefined ? a.height / 2 : clientY - a.top;
    const before = fitScale(a) * zoom;
    const point = { x: center.x + (px - a.width / 2) / before, y: center.y + (py - a.height / 2) / before };
    zoom = Math.min(Math.max(zoom * factor, 1), maxZoom);
    const after = fitScale(a) * zoom;
    center = { x: point.x - (px - a.width / 2) / after, y: point.y - (py - a.height / 2) / after };
    updateSoon();
  }

  function reset() {
    zoom = 1;
    update();
  }

  zoomOut.addEventListener('click', () => zoomAt(1 / 1.5));
  zoomIn.addEventListener('click', () => zoomAt(1.5));
  fit.addEventListener('click', reset);

  viewport.addEventListener('wheel', event => {
    event.preventDefault();
    // A mouse wheel reports lines on some systems, and pixels on others.
    const pixels = event.deltaMode === 1 ? event.deltaY * 33 : event.deltaY;
    zoomAt(Math.exp(-pixels * 0.0015), event.clientX, event.clientY);
  }, { passive: false });

  // The right mouse button pans, so the viewport has no context menu.
  // Some systems open the menu when the button goes down, before a drag
  // can begin, so the viewport cancels the menu every time.
  viewport.addEventListener('contextmenu', event => event.preventDefault());

  // The pan listeners run in the capture phase, before the page's own
  // pointer listeners on the viewport, so that a pan does not also reach
  // a drawing tool.
  viewport.addEventListener('pointerdown', event => {
    const pans = spaceHeld || event.button === 2 || panWith(event);
    if (controls.contains(event.target) || event.target.closest('.wipe-handle') || !pans) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    pan = { id: event.pointerId, x: event.clientX, y: event.clientY };
    viewport.setPointerCapture(event.pointerId);
    viewport.dataset.panning = 'true';
  }, true);
  // Some browsers start scrolling on a middle-button press unless the
  // mousedown event is canceled.
  viewport.addEventListener('mousedown', event => { if (event.button === 1) event.preventDefault(); });
  viewport.addEventListener('pointermove', event => {
    if (!pan || event.pointerId !== pan.id) return;
    event.stopImmediatePropagation();
    const scale = fitScale(area()) * zoom;
    center.x -= (event.clientX - pan.x) / scale;
    center.y -= (event.clientY - pan.y) / scale;
    pan.x = event.clientX;
    pan.y = event.clientY;
    updateSoon();
  }, true);
  const endPan = event => {
    if (!pan || event.pointerId !== pan.id) return;
    event.stopImmediatePropagation();
    pan = null;
    delete viewport.dataset.panning;
  };
  viewport.addEventListener('pointerup', endPan, true);
  viewport.addEventListener('pointercancel', endPan, true);

  const typing = target => target.matches && target.matches('input, select, textarea');
  document.addEventListener('keydown', event => {
    if (typing(event.target) || event.ctrlKey || event.metaKey || event.altKey) return;
    if (event.key === '+' || event.key === '=') zoomAt(1.5);
    else if (event.key === '-' || event.key === '_') zoomAt(1 / 1.5);
    else if (event.key === '0') reset();
    else if (spacePan && event.key === ' ') {
      // The space bar would otherwise press the focused button.
      event.preventDefault();
      spaceHeld = true;
      viewport.dataset.spacePan = 'true';
    }
  });
  if (spacePan) {
    const release = () => {
      spaceHeld = false;
      delete viewport.dataset.spacePan;
    };
    document.addEventListener('keyup', event => { if (event.key === ' ') release(); });
    window.addEventListener('blur', release);
  }

  new ResizeObserver(update).observe(viewport);

  return {
    // setContent sets the size of the design and its top left corner. A
    // design of a new size keeps the zoom, and the view moves only as far
    // as it must to stay on the design.
    setContent(width, height, x = 0, y = 0) {
      if (!(width > 0 && height > 0)) return;
      if (contentWidth === 0) center = { x: x + width / 2, y: y + height / 2 };
      contentX = x;
      contentY = y;
      contentWidth = width;
      contentHeight = height;
      controls.hidden = false;
      update();
    },
    reset
  };
}

// zoomImage adds zooming and panning to the preview of a generator page. Dragging the
// preview pans it, and double-clicking it fits it again. frame shows the picture, which
// consists of the elements layer and image, as createPicture describes. zoomImage returns
// two functions that show a file. Their second argument is the sharpen function of the
// file, if there is one. show shows the design, and showLeft shows another one in the
// element leftLayer. That one follows the zoom of the design and fills the same area.
// layout returns a text that changes with the shape of the design.
export function zoomImage(frame, layer, image, leftLayer) {
  const picture = createPicture(layer, image);
  const left = createPicture(leftLayer, leftLayer.querySelector('img'));
  let size = { width: 0, height: 0 };
  image.draggable = false;
  const zoom = createZoom({
    viewport: frame,
    controlsParent: frame,
    panWith: event => event.button === 0 || event.button === 1,
    apply: view => {
      picture.place(view);
      left.place(view);
    }
  });
  frame.addEventListener('dblclick', () => zoom.reset());
  return {
    show: (file, sharpen) => picture.show(file, ({ naturalWidth, naturalHeight }) => {
      // The longer side of the design measures 1000 units, whatever the resolution of the
      // image is. The view therefore stays in place if an image with another resolution
      // replaces this one.
      const unit = 1000 / Math.max(naturalWidth, naturalHeight);
      size = { width: naturalWidth * unit, height: naturalHeight * unit };
      zoom.setContent(size.width, size.height);
      return { x: 0, y: 0, ...size };
    }, sharpen),
    showLeft: (file, sharpen) => left.show(file, ({ naturalWidth, naturalHeight }) => {
      const unit = Math.min(size.width / naturalWidth, size.height / naturalHeight);
      const [width, height] = [naturalWidth * unit, naturalHeight * unit];
      return { x: (size.width - width) / 2, y: (size.height - height) / 2, width, height };
    }, sharpen),
    layout: () => [size.width, size.height].map(Math.round).join('x')
  };
}
