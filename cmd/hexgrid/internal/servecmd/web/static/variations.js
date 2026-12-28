import { svgBlob } from './download.js';
import { drawSmall } from './shrink.js';

const count = 9;
// background is the color of the cells, which page.html sets.
const background = '#0b0b12';

// loadDesign returns the promise of an img element that holds an SVG.
async function loadDesign(svg) {
  const url = URL.createObjectURL(svgBlob(svg));
  try {
    const image = new Image();
    image.src = url;
    await image.decode();
    return image;
  } finally {
    URL.revokeObjectURL(url);
  }
}

// showDesign adds a picture of a design to a cell. The picture is as large as the cell
// allows.
function showDesign(cell, design) {
  const canvas = document.createElement('canvas');
  cell.prepend(canvas);
  const scale = window.devicePixelRatio * Math.min(canvas.clientWidth / design.naturalWidth, canvas.clientHeight / design.naturalHeight);
  const [width, height] = [design.naturalWidth, design.naturalHeight].map(size => Math.max(Math.round(size * scale), 1));
  drawSmall(canvas, design, width, height, background);
}

// createVariations runs the view that compares the same settings with several seeds. It
// covers the preview until the user chooses a design or closes it.
//
//   - render asks the server for the design with a seed, and returns the promise of the
//     response. Its second argument is a signal that cancels the request.
//   - randomSeed returns a new seed.
//   - choose is called with the seed that the user chose.
//
// close closes the view. The page calls it when the settings change.
export function createVariations({ render, randomSeed, choose }) {
  const button = document.getElementById('variationsButton');
  const view = document.getElementById('variations');
  const grid = document.getElementById('variationGrid');
  let controller = null;

  function clear() {
    controller?.abort();
    controller = null;
    grid.replaceChildren();
  }

  function close() {
    if (view.hidden) return;
    clear();
    view.hidden = true;
    button.setAttribute('aria-expanded', 'false');
  }

  // fill shows the design with a seed in its cell, or the error if there is no design.
  async function fill(cell, label, seed, signal) {
    try {
      const { svg } = await render(seed, signal);
      const design = await loadDesign(svg);
      if (signal.aborted) return;
      showDesign(cell, design);
    } catch (error) {
      if (signal.aborted) return;
      label.textContent = error.message;
      cell.disabled = true;
    }
    cell.classList.remove('loading');
  }

  function open() {
    clear();
    view.hidden = false;
    button.setAttribute('aria-expanded', 'true');
    controller = new AbortController();
    const { signal } = controller;
    const cells = Array.from({ length: count }, () => {
      const seed = randomSeed();
      const cell = document.createElement('button');
      cell.type = 'button';
      cell.className = 'variation loading';
      cell.title = `Use the seed ${seed}`;
      const label = document.createElement('span');
      label.textContent = seed;
      cell.append(label);
      cell.addEventListener('click', () => {
        close();
        choose(seed);
      });
      return { cell, label, seed };
    });
    grid.replaceChildren(...cells.map(({ cell }) => cell));
    // The page asks for all designs at once. Browsers send about six of these requests at a
    // time, and the server runs at most one generation per CPU core. The others wait.
    for (const { cell, label, seed } of cells) fill(cell, label, seed, signal);
  }

  button.addEventListener('click', () => view.hidden ? open() : close());
  document.getElementById('moreVariations').addEventListener('click', open);
  document.getElementById('closeVariations').addEventListener('click', close);
  document.addEventListener('keydown', event => {
    if (event.key === 'Escape') close();
  });

  return { close };
}
