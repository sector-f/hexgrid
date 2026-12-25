import { download, jpegBlob, svgBlob } from './download.js';
import { createMenu } from './menu.js';
import { typesText } from './panel.js';

// maxPixels is the size of the largest picture that the server renders. It is the
// same number as maxScreenPixels in views.go.
const maxPixels = 40_000_000;

// createViews runs the switch between the flat preview and the screen preview, the
// setting that previews only the light, and the export menu. It shows each element
// with a data-views attribute only in the views that the attribute lists.
//
//   - changed is called after the user chooses a view.
//   - filename is the name of the SVG of the design. The names of the other files
//     come from it.
//   - renderView asks the server for the current design in another view, "light" or
//     "screen", at the given resolution, and returns the promise of the response.
//   - size returns the width and the height of the current design in inches.
//   - setStatus shows a message, and an error if its second argument is true.
//
// The page calls start before it asks the server for an image, and finish after it
// shows the image. Between the two, the buttons that save files are off.
//
// current returns the view, which is "design", "light", or "screen", or null if the
// page has no switch. set chooses a view. image returns the file that shows a
// response of the server.
export function createViews({ changed, filename, renderView, size, setStatus }) {
  const inputs = [...document.querySelectorAll('input[name="view"]')];
  const lightOnly = document.getElementById('lightOnly');
  const badge = document.getElementById('lightOnlyBadge');
  const saveLight = document.getElementById('saveLightButton');
  const savePicture = document.getElementById('saveImageButton');
  const resolution = document.getElementById('exportDPI');
  const buttons = [saveLight, savePicture].filter(Boolean);
  // starts counts the calls of start.
  let starts = 0;

  const chosen = () => inputs.find(input => input.checked).value;
  function current() {
    if (!inputs.length) return null;
    return chosen() === 'screen' && lightOnly.checked ? 'light' : chosen();
  }

  function sync() {
    if (!inputs.length) return;
    // Only the screen has light.
    if (chosen() === 'design') lightOnly.checked = false;
    badge.hidden = !lightOnly.checked;
    for (const element of document.querySelectorAll('[data-views]')) {
      element.hidden = !element.dataset.views.split(' ').includes(current());
    }
  }

  function set(view) {
    if (!inputs.length || view === current()) return;
    lightOnly.checked = view === 'light';
    for (const input of inputs) input.checked = input.value === (view === 'design' ? 'design' : 'screen');
    sync();
    changed();
  }

  function start() {
    starts++;
    for (const button of buttons) button.disabled = true;
  }

  function finish() {
    for (const button of buttons) button.disabled = false;
  }

  for (const input of inputs) input.addEventListener('change', () => { sync(); changed(); });
  if (inputs.length) {
    lightOnly.addEventListener('change', event => {
      // This is not a setting of the design.
      event.stopPropagation();
      const light = lightOnly.checked;
      lightOnly.checked = false;
      set(light ? 'light' : 'screen');
      if (!light) { sync(); changed(); }
    });
    lightOnly.addEventListener('input', event => event.stopPropagation());
    badge.addEventListener('click', () => set('screen'));
    document.getElementById('showScreenButton').addEventListener('click', () => set('screen'));
    document.addEventListener('keydown', event => {
      if (event.key.toLowerCase() !== 'v' || event.ctrlKey || event.metaKey || event.altKey || typesText(event.target)) return;
      set(current() === 'design' ? 'screen' : 'design');
    });
  }

  // ---- Export ----

  const pixels = dpi => size().map(length => Math.round(length * dpi));

  // showSizes turns off the resolutions at which the picture would be too large.
  function showSizes() {
    if (!resolution) return;
    const fits = dpi => pixels(dpi).reduce((a, b) => a * b) <= maxPixels;
    for (const option of resolution.options) option.disabled = !fits(option.value);
    if (resolution.selectedOptions[0].disabled) {
      const usable = [...resolution.options].filter(option => !option.disabled);
      if (usable.length) resolution.value = usable.at(-1).value;
    }
    const [width, height] = pixels(resolution.value);
    document.getElementById('exportSize').textContent = `${width} × ${height} px`;
  }

  // saveView renders the design again and saves the file that file returns.
  async function saveView(button, view, dpi, message, file) {
    const before = starts;
    button.disabled = true;
    menu.close();
    setStatus(message);
    let result = 'Saved';
    let failed = false;
    try {
      const { blob, name } = file(await renderView(view, dpi));
      download(blob, name);
      result = `Saved ${name}`;
    } catch (error) {
      result = error.message;
      failed = true;
    }
    // A newer image manages the button and the status itself.
    if (before !== starts) return;
    button.disabled = false;
    setStatus(result, failed);
  }

  const menu = createMenu(document.getElementById('exportButton'), document.getElementById('exportMenu'), showSizes);
  resolution?.addEventListener('change', showSizes);
  saveLight?.addEventListener('click', () => saveView(saveLight, 'light', 0, 'Rendering the light…',
    response => ({ blob: svgBlob(response.light), name: filename.replace('.svg', '-light.svg') })));
  // The preview has a low resolution, so the button renders the picture again.
  savePicture?.addEventListener('click', () => saveView(savePicture, 'screen', Number(resolution.value), `Rendering the picture at ${resolution.value} DPI…`,
    response => ({ blob: jpegBlob(response.image), name: filename.replace('.svg', '.jpg') })));

  sync();
  return {
    current,
    set,
    start,
    finish,
    closeMenu: menu.close,
    image: response => response.image ? jpegBlob(response.image) : svgBlob(response.light ?? response.svg)
  };
}
