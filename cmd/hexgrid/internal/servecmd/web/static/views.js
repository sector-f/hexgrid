import { download, jpegBlob, svgBlob } from './download.js';
import { createMenu } from './menu.js';
import { serverError } from './messages.js';
import { typesText } from './panel.js';

// maxPixels is the size of the largest picture that the server renders, and maxSide is
// its longest side in pixels. The rasterize package has the same numbers.
const maxPixels = 200_000_000;
const maxSide = 32767;

// memoryFor returns about how many bytes of memory the server uses at most while it
// renders a picture. The numbers come from measurements of pictures with 1 to 80
// megapixels. They leave some room, because the server uses more memory if it renders
// several pictures in a row, and because it remembers the last previews.
const memoryFor = pixels => 500e6 + 60 * pixels;

// cancelDelay is how long the page waits before it shows the Cancel button, in
// milliseconds. Most images appear sooner, and the button would only flicker.
const cancelDelay = 400;

// createViews runs the switch between the flat preview and the screen preview, the
// setting that previews only the light, the export menu, and the Cancel button. It
// shows each element with a data-views attribute only in the views that the attribute
// lists.
//
//   - cancel stops the request for the image of the preview.
//   - retry asks for that image again. The user can do that after cancelling.
//   - changed is called after the user chooses a view.
//   - filename is the name of the SVG of the design. The names of the other files
//     come from it.
//   - renderView asks the server for the current design in another view, "light" or
//     "screen", at the given resolution, and returns the promise of the response. Its
//     last argument is a signal that cancels the request.
//   - size returns the width and the height of the current design in inches.
//   - setStatus shows a message, and an error if its second argument is true.
//
// The page calls start before it asks the server for an image, answered when the
// server has sent the image or an error, and finish after it shows the image. The user
// can cancel until the page calls answered. The buttons that save files are off until
// the page calls finish.
//
// run runs another task that the user can cancel. taskMessage returns the message of
// the running task, or null if there is none. The page shows it after an image appears
// while the task still runs.
//
// current returns the view, which is "design", "light", or "screen", or null if the
// page has no switch. set chooses a view. image returns the file that shows a
// response of the server, and sharpener returns the function that gets sharper parts of
// that file, as createPicture describes, or null if the file has none.
export function createViews({ cancel, changed, filename, renderView, retry, size, setStatus }) {
  const inputs = [...document.querySelectorAll('input[name="view"]')];
  const lightOnly = document.getElementById('lightOnly');
  const badge = document.getElementById('lightOnlyBadge');
  const saveLight = document.getElementById('saveLightButton');
  const savePicture = document.getElementById('saveImageButton');
  const resolution = document.getElementById('exportDPI');
  const buttons = [saveLight, savePicture].filter(Boolean);
  const cancelButton = document.getElementById('cancelButton');
  // waiting is true while the page waits for the image of the preview.
  let waiting = false;
  // cancelled is true after the user cancelled that image, until the next one starts.
  let cancelled = false;
  // hasImage is true once the page has shown an image, and upToDate is true while no
  // newer one is on its way.
  let hasImage = false;
  let upToDate = false;
  // task is the running task, or null.
  let task = null;
  let cancelTimer = null;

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

  // ---- Requests ----

  function syncButtons() {
    for (const button of buttons) button.disabled = !upToDate || Boolean(task);
    const busy = waiting || Boolean(task);
    if (busy && cancelButton.hidden) {
      cancelTimer ??= setTimeout(() => { cancelButton.hidden = false; }, cancelDelay);
    } else if (!busy) {
      clearTimeout(cancelTimer);
      cancelTimer = null;
      cancelButton.hidden = !cancelled;
    }
    // The button also contains the drawing of its outline.
    cancelButton.querySelector('span').textContent = busy ? 'Cancel' : 'Try again';
  }

  function start() {
    waiting = true;
    cancelled = false;
    upToDate = false;
    syncButtons();
  }

  function answered() {
    waiting = false;
    syncButtons();
  }

  function finish() {
    waiting = false;
    hasImage = true;
    upToDate = true;
    syncButtons();
  }

  // run shows message and calls work with a signal. It returns the promise of the
  // result of work. If the user cancels, the promise fails with an AbortError whose
  // message is cancelMessage.
  async function run(message, cancelMessage, work) {
    const thisTask = { message, cancelMessage, controller: new AbortController() };
    const { signal } = thisTask.controller;
    // A new task replaces the running one.
    task?.controller.abort();
    task = thisTask;
    syncButtons();
    setStatus(message);
    try {
      const result = await work(signal);
      signal.throwIfAborted();
      return result;
    } catch (error) {
      throw signal.aborted ? new DOMException(cancelMessage, 'AbortError') : error;
    } finally {
      if (task === thisTask) task = null;
      syncButtons();
    }
  }

  cancelButton.addEventListener('click', event => {
    if (waiting || task) {
      const messages = [];
      if (waiting) {
        cancel();
        waiting = false;
        cancelled = true;
        // The user can still export the previous image.
        upToDate = hasImage;
        messages.push('You cancelled the new image.' + (hasImage ? ' The preview still shows the previous one.' : ''));
      }
      if (task) {
        messages.push(task.cancelMessage);
        task.controller.abort();
        task = null;
      }
      syncButtons();
      setStatus(messages.join(' '));
    } else if (event.detail < 2) {
      // The second click of a double click on Cancel must not start the image again.
      retry();
    }
  });

  // ---- Sharper parts ----

  function sharpener({ picture }) {
    if (!picture) return null;
    return async (part, pixels, signal) => {
      try {
        const response = await fetch('/api/screen/part', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ picture, part, pixels }),
          signal
        });
        const body = await response.json();
        if (response.ok) return { file: jpegBlob(body.image), part: body.part };
        // The server remembers only the last pictures. It has none after a restart.
        if (response.status === 404) retry();
        else throw new Error(serverError(body, 'The server could not render the visible part.'));
      } catch (error) {
        if (!signal.aborted) setStatus(`The preview stays blurry. ${error.message}`, true);
      }
      return null;
    };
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

  // showSizes shows the size of the picture and the memory that the server needs for
  // it. It turns off the resolutions at which the picture would be too large.
  function showSizes() {
    if (!resolution) return;
    const fits = dpi => {
      const [width, height] = pixels(dpi);
      return width * height <= maxPixels && Math.max(width, height) <= maxSide;
    };
    for (const option of resolution.options) option.disabled = !fits(option.value);
    if (resolution.selectedOptions[0].disabled) {
      const usable = [...resolution.options].filter(option => !option.disabled);
      if (usable.length) resolution.value = usable.at(-1).value;
    }
    const [width, height] = pixels(resolution.value);
    document.getElementById('exportSize').textContent = `${width} × ${height} px`;
    document.getElementById('exportMemory').textContent = `The server uses up to about ${(memoryFor(width * height) / 1e9).toFixed(1)} GB of memory while it renders this picture.`;
    const tooLarge = [...resolution.options].filter(option => option.disabled).map(option => option.value);
    const note = document.getElementById('exportTooLarge');
    note.hidden = !tooLarge.length;
    note.textContent = `This canvas is too large for ${new Intl.ListFormat('en').format(tooLarge)} DPI.`;
  }

  // saveView renders the design again and saves the file that file returns.
  async function saveView(view, dpi, message, file) {
    menu.close();
    let result = '';
    let failed = false;
    try {
      const { blob, name } = file(await run(message, 'You cancelled the export.', signal => renderView(view, dpi, signal)));
      download(blob, name);
      result = `Saved ${name}`;
    } catch (error) {
      // The Cancel button has already set the status.
      if (error.name === 'AbortError') return;
      result = error.message;
      failed = true;
    }
    // A newer image sets the status itself.
    if (!waiting) setStatus(result, failed);
  }

  const menu = createMenu(document.getElementById('exportButton'), document.getElementById('exportMenu'), showSizes);
  resolution?.addEventListener('change', showSizes);
  saveLight?.addEventListener('click', () => saveView('light', 0, 'Rendering the light…',
    response => ({ blob: svgBlob(response.light), name: filename.replace('.svg', '-light.svg') })));
  // The preview has a low resolution, so the button renders the picture again.
  savePicture?.addEventListener('click', () => saveView('screen', Number(resolution.value), `Rendering the picture at ${resolution.value} DPI…`,
    response => ({ blob: jpegBlob(response.image), name: filename.replace('.svg', '.jpg') })));

  sync();
  return {
    current,
    set,
    start,
    answered,
    finish,
    run,
    taskMessage: () => task?.message ?? null,
    closeMenu: menu.close,
    sharpener,
    image: response => response.image ? jpegBlob(response.image) : svgBlob(response.light ?? response.svg)
  };
}
