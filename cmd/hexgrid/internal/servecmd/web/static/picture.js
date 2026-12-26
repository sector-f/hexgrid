import { createCropper } from './crop.js';

// settleDelay is how long the view must rest before the picture becomes sharp again, in
// milliseconds.
const settleDelay = 150;
// wholeDelay is how long the page waits after a sharp picture before it draws the whole
// design for the next movement, in milliseconds.
const wholeDelay = 400;

// loadImage loads url into image.
function loadImage(image, url) {
  return new Promise((resolve, reject) => {
    image.onload = resolve;
    image.onerror = () => reject(new Error('The browser could not display the image.'));
    image.src = url;
  });
}

// createPicture shows the image of a design in a view that the user can zoom and pan.
//
// A browser can need seconds to draw a large SVG, and it would draw it again at every
// step of a zoom. The picture therefore draws an SVG into two canvases: one with the
// whole design at the size that fits the view, and one with the visible part at full
// sharpness. While the view moves, the browser only scales the canvases. When the view
// rests, the picture draws the visible part again.
//
// A picture that is not an SVG has a fixed resolution. The img element shows it, and one
// canvas covers the visible part if the server can render that part more sharply.
//
// layer is the element that holds the picture, and image is an img element in it.
//
// show loads a file and shows it. As soon as the file is loaded, it calls placed with an
// img element that holds it. placed returns the bounds of the design,
// { x, y, width, height }, in the units of the view.
// The promise of show ends when the page shows the file, or when a newer call of show
// replaces it.
//
// sharpen is optional, and only a file that is not an SVG uses it. The picture calls it
// with a part of the design, { x, y, width, height } in shares of the design from 0 to 1,
// with the number of pixels that the screen needs for the whole width of the design, and
// with a signal that cancels the request. Its promise returns { file, part }, where part
// is what the file shows, or null if there is no sharper file.
// While show waits for the sharper part of a new file, the page keeps the old picture. If
// the view moves in that time, the page shows the new file without the part.
//
// place moves the picture to a view, which has the form that createZoom describes.
export function createPicture(layer, image) {
  let view = null;
  let bounds = null;
  // file is what the page shows, isSVG is whether it is an SVG, and source is an img
  // element with it. crop makes SVGs of the parts of an SVG, and sharpen gets the parts of
  // another file from the server. request is the controller of the last call of sharpen.
  let file = null;
  let isSVG = false;
  let source = null;
  let crop = null;
  let sharpen = null;
  let request = null;
  // whole and detail are the two drawings: { file, canvas, area, scale }. area is what the
  // drawing shows, in the units of the view, and scale is the number of its pixels per
  // unit. A drawing of an older SVG stays until there is a new one. Only an SVG has a whole
  // drawing.
  let whole = null;
  let detail = null;
  let shows = 0;
  let settles = 0;
  let timer = null;
  // replaced tells the running call of show that a newer one replaces it, and moved tells it
  // that the view moves.
  let replaced = () => {};
  let moved = () => {};
  // held is true while the page still shows the picture before the current file, and
  // showsPicture is true once it shows any picture.
  let held = false;
  let showsPicture = false;

  // put places an element that shows an area.
  function put(element, area) {
    Object.assign(element.style, {
      left: view.paddingLeft + (area.x - view.x) * view.scale + 'px',
      top: view.paddingTop + (area.y - view.y) * view.scale + 'px',
      width: area.width * view.scale + 'px',
      height: area.height * view.scale + 'px'
    });
  }

  // arrange shows the drawings, and also the image if it is not an SVG.
  function arrange() {
    if (!view || !bounds || held) return;
    showsPicture = true;
    image.classList.toggle('drawn', isSVG);
    if (!isSVG) put(image, bounds);
    const drawings = [whole, detail].filter(Boolean);
    for (const canvas of layer.querySelectorAll('canvas')) if (!drawings.some(d => d.canvas === canvas)) canvas.remove();
    for (const { canvas, area } of drawings) {
      put(canvas, area);
      if (!canvas.isConnected) layer.append(canvas);
    }
    if (!whole) return;
    // Both drawings can be translucent, so the whole one has a hole where the other one is.
    let hole = '';
    if (detail) {
      const share = (value, from, size) => `${100 * (value - from) / size}%`;
      const [left, right] = [detail.area.x, detail.area.x + detail.area.width].map(x => share(x, whole.area.x, whole.area.width));
      const [top, bottom] = [detail.area.y, detail.area.y + detail.area.height].map(y => share(y, whole.area.y, whole.area.height));
      hole = `polygon(evenodd, 0 0, 100% 0, 100% 100%, 0 100%, 0 0, ${left} ${top}, ${right} ${top}, ${right} ${bottom}, ${left} ${bottom}, ${left} ${top})`;
    }
    whole.canvas.style.clipPath = hole;
  }

  // visible returns the part of the design that is in view, or null if there is none. Its
  // edges are on pixels of the screen, because a canvas between them would look blurred.
  function visible() {
    const box = layer.getBoundingClientRect();
    if (!view || !bounds || !box.width || !box.height) return null;
    const ratio = window.devicePixelRatio;
    const scale = view.scale * ratio;
    // range returns the first and the last pixel of one direction, and the positions of
    // both in the view.
    const range = (start, size, boxStart, boxSize, padding, origin) => {
      const zero = (boxStart + padding) * ratio - origin * scale;
      const first = Math.floor(Math.max(boxStart * ratio, zero + start * scale) + 0.001);
      const last = Math.ceil(Math.min((boxStart + boxSize) * ratio, zero + (start + size) * scale) - 0.001);
      return { pixels: last - first, from: (first - zero) / scale, size: (last - first) / scale };
    };
    const x = range(bounds.x, bounds.width, box.left, box.width, view.paddingLeft, view.x);
    const y = range(bounds.y, bounds.height, box.top, box.height, view.paddingTop, view.y);
    if (x.pixels <= 0 || y.pixels <= 0) return null;
    return { area: { x: x.from, y: y.from, width: x.size, height: y.size }, scale, width: x.pixels, height: y.pixels };
  }

  // draw returns a drawing of a target. from is an img element that shows fromArea.
  function draw(from, fromArea, { area, scale, width, height }) {
    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    canvas.getContext('2d').drawImage(from, (fromArea.x - area.x) * scale, (fromArea.y - area.y) * scale, fromArea.width * scale, fromArea.height * scale);
    return { file, canvas, area, scale };
  }

  function isCurrent(drawing, { area, scale }) {
    return drawing?.file === file && Math.abs(drawing.scale / scale - 1) < 1e-6 &&
      ['x', 'y', 'width', 'height'].every(name => Math.abs(drawing.area[name] - area[name]) * scale < 0.01);
  }

  // shareOf converts an area to shares of the design.
  function shareOf(area) {
    return { x: (area.x - bounds.x) / bounds.width, y: (area.y - bounds.y) / bounds.height, width: area.width / bounds.width, height: area.height / bounds.height };
  }

  // cropPart returns a file with the part of the SVG in a target.
  async function cropPart({ area, width, height }) {
    crop ??= file.text().then(createCropper);
    const part = shareOf(area);
    const svg = (await crop)(part);
    svg.setAttribute('width', width);
    svg.setAttribute('height', height);
    return { file: new Blob([new XMLSerializer().serializeToString(svg)], { type: 'image/svg+xml' }), part };
  }

  // requestPart asks the server for a file with the part of the picture in a target. It
  // returns null if there is none, or if the view moves before the server answers.
  async function requestPart({ area, scale }) {
    request = new AbortController();
    const { signal } = request;
    const { x, y, width, height } = shareOf(area);
    // The area can reach past the edges of the design by less than a pixel.
    const [left, top] = [Math.max(x, 0), Math.max(y, 0)];
    const part = { x: left, y: top, width: Math.min(x + width, 1) - left, height: Math.min(y + height, 1) - top };
    try {
      return await sharpen(part, scale * bounds.width, signal);
    } catch (error) {
      if (signal.aborted) return null;
      throw error;
    }
  }

  // drawPart returns a function that draws a target from a file with a part of the design.
  async function drawPart(target, { file: partFile, part }) {
    const area = { x: bounds.x + part.x * bounds.width, y: bounds.y + part.y * bounds.height, width: part.width * bounds.width, height: part.height * bounds.height };
    const loaded = new Image();
    const partURL = URL.createObjectURL(partFile);
    try {
      await loadImage(loaded, partURL);
      return () => draw(loaded, area, target);
    } finally {
      URL.revokeObjectURL(partURL);
    }
  }

  // drawWhole draws the whole design at the size that fits the view.
  function drawWhole() {
    const scale = view.scale / view.zoom * window.devicePixelRatio;
    const width = Math.ceil(bounds.width * scale);
    const height = Math.ceil(bounds.height * scale);
    whole = draw(source, bounds, { area: { ...bounds, width: width / scale, height: height / scale }, scale, width, height });
    arrange();
  }

  // stop stops the work on a sharp picture of an older view.
  function stop() {
    clearTimeout(timer);
    request?.abort();
    return ++settles;
  }

  // needsPart reports whether the image has too few pixels for a target.
  function needsPart(target) {
    return Boolean(target && sharpen && target.scale * bounds.width > source.naturalWidth);
  }

  // settle makes the visible part sharp.
  async function settle() {
    const thisSettle = stop();
    const target = file && visible();
    if (!target) return;
    if (!isSVG) {
      if (!needsPart(target)) {
        detail = null;
      } else if (!isCurrent(detail, target)) {
        const part = await requestPart(target);
        const drawTarget = part && await drawPart(target, part);
        if (!drawTarget || thisSettle !== settles) return;
        detail = drawTarget();
      }
      arrange();
      return;
    }
    const { area } = target;
    const pixel = 1 / target.scale;
    if (area.x <= bounds.x + pixel && area.y <= bounds.y + pixel && area.x + area.width >= bounds.x + bounds.width - pixel && area.y + area.height >= bounds.y + bounds.height - pixel) {
      if (!isCurrent(whole, target)) whole = draw(source, bounds, target);
      detail = null;
    } else if (!isCurrent(detail, target)) {
      const drawTarget = await drawPart(target, await cropPart(target));
      if (thisSettle !== settles) return;
      detail = drawTarget();
    }
    arrange();
    if (whole?.file !== file) timer = setTimeout(drawWhole, wholeDelay);
  }

  function place(nextView) {
    view = nextView;
    arrange();
    if (!file) return;
    moved();
    stop();
    timer = setTimeout(settle, settleDelay);
  }

  async function show(nextFile, placed, nextSharpen = null) {
    const thisShow = ++shows;
    const nextURL = URL.createObjectURL(nextFile);
    try {
      const loaded = new Image();
      await loadImage(loaded, nextURL);
      if (thisShow !== shows) return;
      replaced();
      let isReplaced = false;
      const replacement = new Promise(resolve => { replaced = () => { isReplaced = true; resolve(); }; });

      // The page keeps the old picture until the new one is ready.
      held = true;
      file = nextFile;
      isSVG = nextFile.type.startsWith('image/svg');
      source = loaded;
      crop = null;
      sharpen = nextSharpen;
      bounds = placed(loaded);
      stop();
      if (isSVG) {
        // There is nothing to draw while the page hides the view. The next call of place
        // draws the design.
        if (!visible()) whole = detail = null;
        held = false;
        arrange();
        await settle();
        return;
      }

      // If the image is too blurry for the view, the page shows it together with its sharp
      // part. If the view moves before that, the page shows the image at once.
      let isMoved = false;
      let drawTarget = null;
      const target = visible();
      if (showsPicture && needsPart(target)) {
        const move = new Promise(resolve => { moved = () => { isMoved = true; resolve(); }; });
        const part = requestPart(target).then(answer => answer && drawPart(target, answer)).catch(() => null);
        drawTarget = await Promise.race([part, move, replacement]);
        if (isReplaced) return;
        moved = () => {};
      }
      await Promise.race([loadImage(image, nextURL), replacement]);
      if (isReplaced) return;
      whole = null;
      detail = drawTarget ? drawTarget() : null;
      held = false;
      arrange();
      // Without a sharp part, this call asks for it again, or it reports why there is none.
      if (!isMoved) settle();
    } finally {
      // The browser keeps an image after the page revokes its URL.
      URL.revokeObjectURL(nextURL);
    }
  }

  return { place, show };
}
