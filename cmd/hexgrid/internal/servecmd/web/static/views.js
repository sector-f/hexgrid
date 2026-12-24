import { download, jpegBlob, svgBlob } from './download.js';

// createViews runs the switch between the views of a design: the design itself,
// its light, and a lit screen. It shows each element with a data-views attribute
// only in the views that the attribute lists. It also runs the buttons that save
// the light and the screen.
//
//   - changed is called after the user chooses a view.
//   - filename is the name of the SVG of the design. The names of the other files
//     come from it.
//   - renderPicture asks the server for the current design in the screen view at the
//     given resolution, and returns the promise of the response.
//   - setStatus shows a message, and an error if its second argument is true.
//
// The page calls start before it asks the server for an image, and finish with the
// response after it shows the image. Between the two, the buttons are off.
//
// current returns the name of the view, or null if the page has no switch, and
// image returns the file that shows a response of the server.
export function createViews({ changed, filename, renderPicture, setStatus }) {
  const inputs = [...document.querySelectorAll('input[name="view"]')];
  const saveLight = document.getElementById('saveLightButton');
  const savePicture = document.getElementById('saveImageButton');
  const buttons = [saveLight, savePicture].filter(Boolean);
  // starts counts the calls of start.
  let starts = 0;
  let light = '';

  const current = () => inputs.length ? inputs.find(input => input.checked).value : null;

  function sync() {
    if (!inputs.length) return;
    for (const element of document.querySelectorAll('[data-views]')) {
      element.hidden = !element.dataset.views.split(' ').includes(current());
    }
  }

  function start() {
    starts++;
    for (const button of buttons) button.disabled = true;
  }

  function finish(response) {
    light = response.light ?? '';
    for (const button of buttons) button.disabled = false;
  }

  for (const input of inputs) {
    input.addEventListener('change', () => {
      sync();
      changed();
    });
  }
  saveLight?.addEventListener('click', () => {
    if (light) download(svgBlob(light), filename.replace('.svg', '-light.svg'));
  });
  // The preview has a low resolution, so the button renders the picture again.
  savePicture?.addEventListener('click', async () => {
    const before = starts;
    savePicture.disabled = true;
    setStatus('Rendering the picture at 300 pixels per inch…');
    let message = 'Saved the picture';
    let failed = false;
    try {
      const response = await renderPicture(300);
      download(jpegBlob(response.image), filename.replace('.svg', '.jpg'));
    } catch (error) {
      message = error.message;
      failed = true;
    }
    // A newer image manages the button and the status itself.
    if (before !== starts) return;
    savePicture.disabled = false;
    setStatus(message, failed);
  });

  sync();
  return {
    current,
    start,
    finish,
    image: response => response.image ? jpegBlob(response.image) : svgBlob(response.light ?? response.svg)
  };
}
