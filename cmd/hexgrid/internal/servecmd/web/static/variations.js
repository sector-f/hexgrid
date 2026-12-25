import { svgBlob } from './download.js';

const count = 9;
// The server draws only a few designs at a time, and the page leaves room for others.
const concurrency = 2;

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
  let urls = [];

  function clear() {
    controller?.abort();
    controller = null;
    grid.replaceChildren();
    for (const url of urls) URL.revokeObjectURL(url);
    urls = [];
  }

  function close() {
    if (view.hidden) return;
    clear();
    view.hidden = true;
    button.setAttribute('aria-expanded', 'false');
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
    const waiting = [...cells];
    const work = async () => {
      for (let next = waiting.shift(); next && !signal.aborted; next = waiting.shift()) {
        try {
          const { svg } = await render(next.seed, signal);
          if (signal.aborted) return;
          const image = document.createElement('img');
          image.alt = '';
          image.src = URL.createObjectURL(svgBlob(svg));
          urls.push(image.src);
          next.cell.prepend(image);
        } catch (error) {
          if (signal.aborted) return;
          next.label.textContent = error.message;
          next.cell.disabled = true;
        }
        next.cell.classList.remove('loading');
      }
    };
    for (let i = 0; i < concurrency; i++) work();
  }

  button.addEventListener('click', () => view.hidden ? open() : close());
  document.getElementById('moreVariations').addEventListener('click', open);
  document.getElementById('closeVariations').addEventListener('click', close);
  document.addEventListener('keydown', event => {
    if (event.key === 'Escape') close();
  });

  return { close };
}
