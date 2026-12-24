import { generationMetadata, openInEditor } from './editorlink.js';
import { createFrameSettings } from './frame.js';
import { applyColorPreset } from './presets.js';
import { syncTileInputs } from './tiles.js';
import { createViews } from './views.js';
import { zoomImage } from './zoom.js';

// createGeneratorPage runs the settings form and the preview of a
// generator page. When the user changes a setting, it waits briefly,
// posts the options to the generator's API, and shows the SVG that the
// server returns. It also handles the controls that every generator page
// has: the seed, the background, the color preset menu, Save SVG, Open in
// Editor, and zooming and panning the preview.
//
// The page argument describes the generator page:
//
//   - api is the path of the generator's API.
//   - filename is the name of the file that Save SVG downloads.
//   - presetInputs maps "base", "accent", and "grid" to the ids of the
//     color inputs that a color preset fills in. A page without one of
//     those colors leaves it out.
//   - syncControls is optional. If the page passes it, it enables or
//     disables the page's own inputs after each change. It receives an
//     object with the functions value, number, and checked, each of which
//     reads the input that has the given id.
//   - editor is optional. A page whose designs the editor cannot open
//     passes false, and the page then hides the Open in Editor button.
//
// If the page has a view switch, createGeneratorPage also asks the server for the
// chosen view, shows it, and runs the buttons that save it. The name of an option
// input can have a dot, as in "Light.Edges", for a field inside a field.
//
// If the page has the frame settings, createGeneratorPage also runs them and
// adds the FrameLabels field.
//
// The name of each option input is the name of a field of the
// generator's request, which is the field's name in the generator's
// Options type. createGeneratorPage sends the value of every named input
// in the form, and it adds the Background, Seed, and SeedSet fields from
// the background and seed controls. When the page starts, it fills the
// named inputs from the generatorDefaults block, which holds the default
// request that the server sends with the page. It then applies the
// default color preset, which also chooses the background.
export function createGeneratorPage(page) {
  const form = document.getElementById('optionsForm');
  const preview = document.getElementById('preview');
  const emptyState = document.getElementById('emptyState');
  const status = document.getElementById('status');
  const saveButton = document.getElementById('saveButton');
  const openInEditorButton = document.getElementById('openInEditorButton');
  const newImageButton = document.getElementById('newImageButton');
  const seedSet = document.getElementById('seedSet');
  const seedInput = document.getElementById('seed');
  const backgroundMode = document.getElementById('backgroundMode');
  const backgroundColorField = document.getElementById('backgroundColorField');
  let debounceTimer = null;
  let activeController = null;
  let requestNumber = 0;
  let currentSVG = '';
  // shown holds the options of the current image, with the seed that the server
  // chose, and currentLight is the SVG of its light in the light view.
  let shown = null;
  let currentLight = '';
  let previewURL = '';

  const fields = {
    value: id => document.getElementById(id).value,
    number: id => Number(document.getElementById(id).value),
    checked: id => document.getElementById(id).checked
  };

  openInEditorButton.hidden = page.editor === false;

  // The buttons that save a view exist only on the pages that have views.
  const saveLightButton = document.getElementById('saveLightButton');
  const saveImageButton = document.getElementById('saveImageButton');
  const viewButtons = [saveLightButton, saveImageButton].filter(Boolean);
  // Another view of a random design must show the same design.
  const views = createViews({
    changed: () => {
      clearTimeout(debounceTimer);
      generate({ keepDesign: true });
    }
  });

  // Only the pages of generators with frames have the frame settings.
  const frameMenu = document.getElementById('frame');
  const frameSettings = frameMenu ? createFrameSettings({ changed: () => scheduleGenerate() }) : null;

  // A frame needs a design with straight sides.
  function syncFrame() {
    if (!frameSettings) return;
    const narrow = id => fields.number(id) > 0 && fields.number(id) < fields.number('width');
    frameMenu.disabled = narrow('topWidth') || narrow('bottomWidth');
    document.getElementById('frameOutlineHint').hidden = !frameMenu.disabled;
    frameSettings.sync();
  }

  function syncControls() {
    syncFrame();
    seedInput.disabled = !seedSet.checked;
    backgroundColorField.hidden = backgroundMode.value !== 'custom';
    syncTileInputs();
    if (page.syncControls) page.syncControls(fields);
  }

  const optionInputs = [...form.elements].filter(element => element.name);

  function applyDefaults() {
    const defaults = JSON.parse(document.getElementById('generatorDefaults').textContent);
    for (const input of optionInputs) {
      const value = input.name.split('.').reduce((fields, name) => fields[name], defaults);
      if (input.type === 'checkbox') input.checked = value;
      else input.value = value;
    }
    applyColorPreset('default', page.presetInputs);
  }

  function collectOptions() {
    const options = {};
    for (const input of optionInputs) {
      const path = input.name.split('.');
      const name = path.pop();
      const fields = path.reduce((parent, key) => parent[key] ??= {}, options);
      if (input.type === 'checkbox') fields[name] = input.checked;
      // A select whose values are numbers has data-type="number".
      else if (input.type === 'number' || input.dataset.type === 'number') fields[name] = Number(input.value);
      else fields[name] = input.value;
    }
    let background = backgroundMode.value;
    if (background === 'custom') background = fields.value('backgroundColor');
    options.Background = background;
    if (frameSettings) {
      if (frameMenu.disabled) options.Frame = 'none';
      options.FrameLabels = options.Frame === 'none' ? [] : frameSettings.labels();
    }
    options.Seed = seedInput.value.trim();
    options.SeedSet = seedSet.checked;
    if (views.current()) options.View = views.current();
    return options;
  }

  function setStatus(message, isError = false) {
    status.textContent = message;
    status.classList.toggle('error', isError);
  }

  // scheduleGenerate syncs the controls at once, so that a change to any
  // input enables or disables the inputs that depend on it before the
  // page waits to generate.
  function scheduleGenerate() {
    syncControls();
    clearTimeout(debounceTimer);
    debounceTimer = setTimeout(generate, 300);
  }

  // request posts options to the generator's API and returns the response.
  async function request(options, signal) {
    const response = await fetch(page.api, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(options),
      signal
    });
    const body = await response.json();
    if (!response.ok) throw new Error(body.error || 'Generation failed.');
    if (typeof body.svg !== 'string') throw new Error('The server did not return SVG text.');
    return body;
  }

  const svgBlob = svg => new Blob([svg], { type: 'image/svg+xml;charset=utf-8' });
  // The server sends the JPEG file of the screen view in base64.
  const imageBlob = image => new Blob([Uint8Array.from(atob(image), c => c.charCodeAt(0))], { type: 'image/jpeg' });

  // generate shows the image that the settings describe. If keepDesign is true, it
  // keeps the seed of the current image even if the seed is not fixed.
  async function generate({ keepDesign = false } = {}) {
    const thisRequest = ++requestNumber;
    if (activeController) activeController.abort();
    activeController = new AbortController();
    setStatus('Generating…');
    newImageButton.disabled = true;
    for (const button of viewButtons) button.disabled = true;
    const options = collectOptions();
    if (keepDesign && shown && !options.SeedSet) Object.assign(options, { Seed: shown.Seed, SeedSet: true });

    try {
      const body = await request(options, activeController.signal);
      if (thisRequest !== requestNumber) return;

      const nextURL = URL.createObjectURL(body.image ? imageBlob(body.image) : svgBlob(body.light ?? body.svg));
      const previousURL = previewURL;
      previewURL = nextURL;
      preview.onload = () => {
        if (previousURL) URL.revokeObjectURL(previousURL);
        if (thisRequest !== requestNumber) return;
        currentSVG = body.svg;
        currentLight = body.light ?? '';
        // The seed can be too large for a JavaScript number, so read its digits.
        const seed = options.SeedSet ? options.Seed : generationMetadata(body.svg)?.match(/"seed":(-?\d+)/)?.[1];
        shown = seed === undefined ? null : { ...options, Seed: seed, SeedSet: true };
        if (frameSettings) frameSettings.showFields(body.frame);
        preview.hidden = false;
        emptyState.hidden = true;
        saveButton.disabled = false;
        openInEditorButton.disabled = false;
        for (const button of viewButtons) button.disabled = false;
        setStatus(body.notices ? `Up to date. ${body.notices.join(' ')}` : 'Up to date');
      };
      preview.onerror = () => {
        if (thisRequest !== requestNumber) return;
        URL.revokeObjectURL(nextURL);
        if (previewURL === nextURL) previewURL = '';
        setStatus('Could not display the generated SVG.', true);
        newImageButton.disabled = false;
      };
      preview.src = nextURL;
    } catch (error) {
      if (error.name === 'AbortError' || thisRequest !== requestNumber) return;
      setStatus(error.message || 'Generation failed.', true);
    } finally {
      if (thisRequest === requestNumber) newImageButton.disabled = false;
    }
  }

  function randomSeed() {
    if (window.crypto && window.crypto.getRandomValues && typeof BigInt === 'function') {
      const words = new Uint32Array(2);
      window.crypto.getRandomValues(words);
      return BigInt.asIntN(64, (BigInt(words[0]) << 32n) | BigInt(words[1])).toString();
    }
    return String(Math.floor(Math.random() * Number.MAX_SAFE_INTEGER));
  }

  form.addEventListener('submit', event => event.preventDefault());
  form.addEventListener('input', scheduleGenerate);
  form.addEventListener('change', scheduleGenerate);
  // The change event reaches the select before it bubbles to the form, so
  // this listener applies the preset before scheduleGenerate shows or hides
  // the background color field.
  document.getElementById('colorPreset').addEventListener('change', event => applyColorPreset(event.target.value, page.presetInputs));

  newImageButton.addEventListener('click', () => {
    if (seedSet.checked) seedInput.value = randomSeed();
    clearTimeout(debounceTimer);
    generate();
  });

  openInEditorButton.addEventListener('click', () => {
    if (!currentSVG) return;
    try {
      openInEditor(currentSVG);
    } catch (error) {
      setStatus(error.message, true);
    }
  });

  function download(blob, filename) {
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }

  saveButton.addEventListener('click', () => {
    if (currentSVG) download(svgBlob(currentSVG), page.filename);
  });
  saveLightButton?.addEventListener('click', () => {
    if (currentLight) download(svgBlob(currentLight), page.filename.replace('.svg', '-light.svg'));
  });
  // The preview has a low resolution, so the button renders the picture again.
  saveImageButton?.addEventListener('click', async () => {
    if (!shown) return;
    const thisRequest = requestNumber;
    saveImageButton.disabled = true;
    setStatus('Rendering the picture at 300 pixels per inch…');
    let message = 'Saved the picture';
    let failed = false;
    try {
      const body = await request({ ...shown, Screen: { ...shown.Screen, DPI: 300 } });
      download(imageBlob(body.image), page.filename.replace('.svg', '.jpg'));
    } catch (error) {
      message = error.message;
      failed = true;
    }
    // A newer image manages the button and the status itself.
    if (thisRequest !== requestNumber) return;
    saveImageButton.disabled = false;
    setStatus(message, failed);
  });

  zoomImage(document.getElementById('canvas'), preview);
  applyDefaults();
  syncControls();
  generate();
}
