import { jpegBlob, svgBlob } from './download.js';
import { createExport } from './export.js';
import { fetchFromServer, serverError } from './messages.js';
import { typesText } from './panel.js';

// cancelDelay is how long the page waits before it shows the Cancel button, in
// milliseconds. Most images appear sooner, and the button would only flicker.
const cancelDelay = 400;

// maxParts is the number of sharp parts that the page remembers. Each one is a JPEG file
// of about the size of the preview.
const maxParts = 40;

// createViews runs the switch between the flat preview and the screen preview, the
// setting that previews only the light, the export menu, and the Cancel button. It
// shows each element with a data-views attribute only in the views that the attribute
// lists.
//
//   - cancel stops the request for the image of the preview.
//   - retry asks for that image again. The user can do that after cancelling.
//   - changed is called after the user chooses a view.
//   - exporting describes the design for the export menu, as createExport says. It leaves
//     out run and report.
//   - setStatus shows a message, and an error if its second argument is true.
//
// The page calls start before it asks the server for an image, answered when the
// server has sent the image or an error, and finish after it shows the image. The user
// can cancel until the page calls answered. If its argument is true, the page could not
// reach the server, and the user can then ask for the image again. The buttons that save files are off until
// the page calls finish.
//
// run runs another task that the user can cancel. taskMessage returns the message of
// the running task, or null if there is none. The page shows it after an image appears
// while the task still runs.
//
// current returns the view, which is "design", "light", or "screen", or null if the
// page has no switch. set chooses a view. image returns the file that shows a
// response of the server, and sharpener returns the function that gets sharper parts of
// that file, as createPicture describes, or null if the file has none. partShown sets a
// function that is called with each part that a sharpener gets, { part, pixels }, and
// prepare gets the same part of another response, so that the page has it later.
export function createViews({ cancel, changed, exporting, retry, setStatus }) {
  const inputs = [...document.querySelectorAll('input[name="view"]')];
  const lightOnly = document.getElementById('lightOnly');
  const badge = document.getElementById('lightOnlyBadge');
  const cancelButton = document.getElementById('cancelButton');
  // waiting is true while the page waits for the image of the preview.
  let waiting = false;
  // canRetry is true after the user cancelled that image, or if the page could not reach
  // the server, until the next image starts.
  let canRetry = false;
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
    exports.setEnabled(upToDate && !task, hasImage);
    const busy = waiting || Boolean(task);
    if (busy && cancelButton.hidden) {
      cancelTimer ??= setTimeout(() => { cancelButton.hidden = false; }, cancelDelay);
    } else if (!busy) {
      clearTimeout(cancelTimer);
      cancelTimer = null;
      cancelButton.hidden = !canRetry;
    }
    // The button also contains the drawing of its outline.
    cancelButton.querySelector('span').textContent = busy ? 'Cancel' : 'Try again';
  }

  function start() {
    waiting = true;
    canRetry = false;
    upToDate = false;
    syncButtons();
  }

  function answered(unreachable = false) {
    waiting = false;
    canRetry = unreachable;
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
        canRetry = true;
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

  // parts holds the last sharp parts, the one that nobody used for the longest time first.
  const parts = new Map();
  let partShown = () => {};

  // getPart returns the promise of a sharp part of a picture. It fails with an error whose
  // lost field is true if the server has forgotten the picture.
  async function getPart(request, signal) {
    const key = JSON.stringify(request);
    let result = parts.get(key);
    if (!result) {
      const response = await fetchFromServer('/api/screen/part', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: key, signal });
      const body = await response.json();
      if (!response.ok) throw Object.assign(new Error(serverError(body, 'The server could not render the visible part.')), { lost: response.status === 404 });
      result = { file: jpegBlob(body.image), part: body.part };
    }
    parts.delete(key);
    parts.set(key, result);
    if (parts.size > maxParts) parts.delete(parts.keys().next().value);
    return result;
  }

  // lost is called if the server has forgotten the picture. It has none after a restart.
  function sharpener({ picture }, lost = retry) {
    if (!picture) return null;
    return async (part, pixels, signal) => {
      try {
        const result = await getPart({ picture, part, pixels }, signal);
        partShown({ part, pixels });
        return result;
      } catch (error) {
        if (!signal.aborted) {
          if (error.lost) lost();
          else setStatus(`The preview stays blurry. ${error.message}`, true);
        }
        return null;
      }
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

  const exports = createExport({
    ...exporting,
    run,
    // A newer image sets the status itself.
    report: (message, failed) => { if (!waiting) setStatus(message, failed); }
  });

  sync();
  return {
    current,
    set,
    start,
    answered,
    finish,
    run,
    taskMessage: () => task?.message ?? null,
    exports,
    sharpener,
    partShown: called => { partShown = called; },
    prepare: ({ picture }, part, signal) => picture && getPart({ picture, ...part }, signal),
    image: response => response.image ? jpegBlob(response.image) : svgBlob(response.light ?? response.svg)
  };
}
