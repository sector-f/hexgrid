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
// rests, the picture draws the visible part again. A picture that is not an SVG has a
// fixed resolution, so the img element shows it.
//
// layer is the element that holds the picture, and image is an img element in it.
//
// show loads a file and shows it. As soon as the file is loaded, it calls placed with an
// img element that holds it. placed returns the bounds of the design,
// { x, y, width, height }, in the units of the view.
// The promise of show ends when the page shows the file, or when a newer call of show
// replaces it.
//
// place moves the picture to a view, which has the form that createZoom describes.
export function createPicture(layer, image) {
  let view = null;
  let bounds = null;
  // file is the SVG that the page shows, or null if it shows something else. source is
  // an img element with the SVG, and crop makes SVGs of its parts.
  let file = null;
  let source = null;
  let crop = null;
  // whole and detail are the two drawings: { file, canvas, area, scale }. area is what the
  // drawing shows, in the units of the view, and scale is the number of its pixels per
  // unit. A drawing of an older file stays until there is a new one.
  let whole = null;
  let detail = null;
  let shows = 0;
  let settles = 0;
  let timer = null;
  let replaced = () => {};

  // put places an element that shows an area.
  function put(element, area) {
    Object.assign(element.style, {
      left: view.paddingLeft + (area.x - view.x) * view.scale + 'px',
      top: view.paddingTop + (area.y - view.y) * view.scale + 'px',
      width: area.width * view.scale + 'px',
      height: area.height * view.scale + 'px'
    });
  }

  // arrange shows the drawings, or the image if there is no SVG.
  function arrange() {
    if (!view || !bounds) return;
    image.classList.toggle('drawn', Boolean(file));
    if (!file) put(image, bounds);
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

  // drawPart returns a drawing of a target that shows only a part of the design.
  async function drawPart(target) {
    const { area, width, height } = target;
    crop ??= file.text().then(createCropper);
    const svg = (await crop)({ x: (area.x - bounds.x) / bounds.width, y: (area.y - bounds.y) / bounds.height, width: area.width / bounds.width, height: area.height / bounds.height });
    svg.setAttribute('width', width);
    svg.setAttribute('height', height);
    const part = new Image();
    const partURL = URL.createObjectURL(new Blob([new XMLSerializer().serializeToString(svg)], { type: 'image/svg+xml' }));
    try {
      await loadImage(part, partURL);
      return () => draw(part, area, target);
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

  // settle makes the visible part sharp.
  async function settle() {
    clearTimeout(timer);
    const thisSettle = ++settles;
    const target = file && visible();
    if (!target) return;
    const { area } = target;
    const pixel = 1 / target.scale;
    if (area.x <= bounds.x + pixel && area.y <= bounds.y + pixel && area.x + area.width >= bounds.x + bounds.width - pixel && area.y + area.height >= bounds.y + bounds.height - pixel) {
      if (!isCurrent(whole, target)) whole = draw(source, bounds, target);
      detail = null;
    } else if (!isCurrent(detail, target)) {
      const drawTarget = await drawPart(target);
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
    clearTimeout(timer);
    timer = setTimeout(settle, settleDelay);
  }

  async function show(nextFile, placed) {
    const thisShow = ++shows;
    replaced();
    const isSVG = nextFile.type.startsWith('image/svg');
    const loaded = isSVG ? new Image() : image;
    const nextURL = URL.createObjectURL(nextFile);
    try {
      await Promise.race([loadImage(loaded, nextURL), new Promise(resolve => { replaced = resolve; })]);
    } finally {
      // The browser keeps an image after the page revokes its URL.
      URL.revokeObjectURL(nextURL);
    }
    if (thisShow !== shows) return;
    file = isSVG ? nextFile : null;
    source = loaded;
    crop = null;
    bounds = placed(loaded);
    // There is nothing to draw while the page hides the view. The next call of place
    // draws the design.
    if (!file || !visible()) whole = detail = null;
    arrange();
    await settle();
  }

  return { place, show };
}
