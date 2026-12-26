import { download, fetchFile, svgBlob } from './download.js';
import { createMenu } from './menu.js';

// maxPixels is the size of the largest picture that the server renders, and maxSide is
// its longest side in pixels. The rasterize package has the same numbers.
const maxPixels = 200_000_000;
const maxSide = 32767;

// The screen effect supports the multiples of screenStep up to maxScreenDPI. For other
// sizes, the server renders the picture at the next higher resolution and shrinks it.
const screenStep = 75;
const maxScreenDPI = 600;

// memoryFor returns about how many bytes of memory the server uses at most while it
// renders the lit screen. The numbers come from measurements of pictures with 1 to 80
// megapixels. They leave some room, because the server uses more memory if it renders
// several pictures in a row, and because it remembers the last previews.
const memoryFor = pixels => 600e6 + 60 * pixels;

const resolutions = [75, 150, 300, 600];

// screens lists the sizes of common screens in pixels. The menu offers the ones that have
// the proportions of the canvas.
const screens = [
  [1366, 768, 'laptop'], [1920, 1080, 'Full HD'], [2560, 1440, 'WQHD'], [3840, 2160, '4K'], [7680, 4320, '8K'],
  [1920, 1200, 'WUXGA'], [2560, 1600, 'WQXGA'], [3840, 2400, '4K, 16:10'],
  [2560, 1080, 'ultrawide'], [3440, 1440, 'ultrawide'], [5120, 2160, 'ultrawide'],
  [3840, 1080, 'two monitors'], [5120, 1440, 'two monitors'], [7680, 2160, 'two monitors'],
  [1080, 1920, 'vertical'], [1440, 2560, 'vertical'], [2160, 3840, 'vertical'],
  [1080, 2400, 'phone'], [1440, 3200, 'phone']
];

const storageKey = 'hexgrid-export';

const heightFor = (width, [canvasWidth, canvasHeight]) => Math.max(Math.round(width * canvasHeight / canvasWidth), 1);
const canRender = (width, height) => width >= 1 && width * height <= maxPixels && Math.max(width, height) <= maxSide;

// createExport runs the export menu.
//
//   - name returns the start of the names of the files.
//   - svg returns the SVG of the current design.
//   - light asks the server for the SVG of its light, and screen asks for a file with the
//     lit screen. Each returns a promise. The first argument of screen is the part of the
//     address that describes the file. The last argument of both is a signal that cancels
//     the request.
//   - size returns the width and the height of the current design in inches.
//   - transparent reports whether its background is transparent.
//   - run runs a task that the user can cancel, as createViews describes, and report shows
//     its result.
//
// setEnabled enables or disables the buttons. choose selects a size: a number of pixels in
// the width, or a resolution such as "300 DPI".
export function createExport({ name, svg, light, screen, size, transparent, run, report }) {
  const el = id => document.getElementById(id);
  const format = el('exportFormat');
  const sizes = el('exportSize');
  const ownWidth = el('exportWidth');
  const saveSVG = el('saveButton');
  const saveFlat = el('saveFlatButton');
  const saveScreen = el('saveScreenButton');
  const saveLight = el('saveLightButton');
  let enabled = false;
  // wanted is the size that the user chose. Not every canvas has it.
  let wanted = '300 DPI';

  try {
    const saved = JSON.parse(localStorage.getItem(storageKey));
    if (saved?.format === 'jpg') format.value = 'jpg';
    if (typeof saved?.size === 'string') wanted = saved.size;
    if (saved?.width >= 1) ownWidth.value = saved.width;
  } catch (error) {
    // The page works without storage.
  }
  function remember() {
    try {
      localStorage.setItem(storageKey, JSON.stringify({ format: format.value, size: wanted, width: Number(ownWidth.value) }));
    } catch (error) {
      // The page works without storage.
    }
  }

  // listSizes fills the menu with the sizes that fit the canvas.
  function listSizes(canvas) {
    const option = (value, width, text) => {
      const height = heightFor(width, canvas);
      const o = new Option(text(`${width} × ${height}`), value);
      o.dataset.width = width;
      o.disabled = !canRender(width, height);
      return o;
    };
    const matching = screens.filter(([width, height]) => heightFor(width, canvas) === height)
      .map(([width, , title]) => option(String(width), width, size => `${size} (${title})`));
    const dpis = resolutions.map(dpi => option(`${dpi} DPI`, Math.round(canvas[0] * dpi), size => `${size} (${dpi} DPI)`));
    sizes.replaceChildren(...matching, ...dpis, new Option('Other width', 'own'));
    sizes.value = wanted;
    if (!sizes.selectedOptions.length || sizes.selectedOptions[0].disabled) {
      sizes.value = [...dpis].reverse().find(o => !o.disabled && parseInt(o.value) <= 300)?.value ?? 'own';
    }
  }

  // sync shows the size of the picture, the memory that the server needs, and why a button
  // is off.
  function sync() {
    const canvas = size();
    listSizes(canvas);
    const own = sizes.value === 'own';
    el('exportWidthField').hidden = !own;
    const width = own ? Math.round(Number(ownWidth.value)) : Number(sizes.selectedOptions[0].dataset.width);
    const height = heightFor(width, canvas);
    el('exportPixels').textContent = own ? `× ${height} px` : '';

    const possible = canRender(width, height);
    const notes = [];
    if (!possible) notes.push(width >= 1 ? `This picture is too large. A picture can have up to ${maxPixels / 1e6} megapixels and ${maxSide} pixels on each side.` : 'Enter a width of at least 1 pixel.');
    let screenPossible = possible;
    if (saveScreen && possible) {
      const dpi = Math.max(Math.ceil((width - 0.5) / canvas[0] / screenStep), 1) * screenStep;
      const pixels = canvas[0] * dpi * canvas[1] * dpi;
      if (dpi > maxScreenDPI) {
        screenPossible = false;
        notes.push(`The screen effect works at up to ${maxScreenDPI} DPI, so a picture of the screen can be at most ${Math.round(canvas[0] * maxScreenDPI)} pixels wide on this canvas.`);
      } else if (!canRender(canvas[0] * dpi, canvas[1] * dpi)) {
        screenPossible = false;
        notes.push(`The server would have to render the screen at ${dpi} DPI, and that picture is too large.`);
      } else {
        notes.push(`The server uses up to about ${(memoryFor(pixels) / 1e9).toFixed(1)} GB of memory while it renders the screen.`);
      }
    }
    if (format.value === 'jpg' && transparent()) notes.push('A JPG file cannot be transparent, so the server gives the flat design a dark background.');
    el('exportNotes').replaceChildren(...notes.map(note => Object.assign(document.createElement('p'), { textContent: note })));

    saveFlat.disabled = !enabled || !possible;
    if (saveScreen) saveScreen.disabled = !enabled || !screenPossible;
    return { width, height };
  }

  // save runs work and saves the file that it returns.
  async function save(filename, message, work) {
    menu.close();
    try {
      download(await run(message, 'You cancelled the export.', work), filename);
      report(`Saved ${filename}`);
    } catch (error) {
      // The Cancel button has already set the status.
      if (error.name !== 'AbortError') report(error.message, true);
    }
  }

  const menu = createMenu(el('exportButton'), el('exportMenu'), sync);
  format.addEventListener('change', () => { remember(); sync(); });
  sizes.addEventListener('change', () => {
    wanted = sizes.value;
    remember();
    sync();
  });
  ownWidth.addEventListener('input', () => { remember(); sync(); });

  saveSVG.addEventListener('click', () => {
    menu.close();
    download(svgBlob(svg()), `${name()}.svg`);
  });
  saveFlat.addEventListener('click', () => {
    const { width, height } = sync();
    save(`${name()}-${width}x${height}.${format.value}`, 'Rendering the flat design…',
      signal => fetchFile(`/api/picture?format=${format.value}&width=${width}`, svg(), 'image/svg+xml', signal));
  });
  saveScreen?.addEventListener('click', () => {
    const { width, height } = sync();
    save(`${name()}-screen-${width}x${height}.${format.value}`, 'Rendering the lit screen…', signal => screen(`?format=${format.value}&width=${width}`, signal));
  });
  saveLight?.addEventListener('click', () => save(`${name()}-light.svg`, 'Rendering the light…', async signal => svgBlob((await light(signal)).light)));

  return {
    choose(value) {
      wanted = String(value);
      remember();
    },
    chosen: () => wanted,
    setEnabled(canSave, hasImage) {
      enabled = canSave;
      saveSVG.disabled = !hasImage;
      if (saveLight) saveLight.disabled = !canSave;
      sync();
    }
  };
}
