import { download, svgBlob } from './download.js';
import { generationMetadata, openInEditor } from './editorlink.js';
import { createFrameSettings } from './frame.js';
import { fillInput, readInput } from './inputs.js';
import { createOpenButton } from './open.js';
import { applyColorPreset, showBackground } from './presets.js';
import { syncTileInputs } from './tiles.js';
import { createViews } from './views.js';
import { zoomImage } from './zoom.js';

// createGeneratorPage runs the settings form and the preview of a
// generator page. When the user changes a setting, it waits briefly,
// posts the options to the generator's API, and shows the SVG that the
// server returns. It also handles the controls that every generator page
// has: the seed, the background, the color preset menu, Save SVG, Open SVG, Open in
// Editor, and zooming and panning the preview.
//
// The page argument describes the generator page:
//
//   - api is the path of the generator's API, which ends in "/generate". The
//     page opens an SVG with the path that ends in "/open".
//   - filename is the name of the file that Save SVG downloads.
//   - presetInputs maps the names of the colors of a preset, such as "base",
//     "accent", and "grid", to the ids of the color inputs that a color preset
//     fills in. A page without one of those colors leaves it out.
//   - syncControls is optional. If the page passes it, it enables or
//     disables the page's own inputs after each change. It receives an
//     object with the functions value, number, and checked, each of which
//     reads the input that has the given id.
//   - editor is optional. A page whose designs the editor cannot open
//     passes false, and the page then hides the Open in Editor button.
//
// If the page has a view switch, createGeneratorPage also asks the server for the
// chosen view, shows it, and runs the buttons that save it.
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
  // chose.
  let shown = null;
  // carried holds the settings of an opened SVG that have no input. The command line
  // can set some options that the pages do not show.
  let carried = {};
  let previewURL = '';

  const fields = {
    value: id => document.getElementById(id).value,
    number: id => Number(document.getElementById(id).value),
    checked: id => document.getElementById(id).checked
  };

  openInEditorButton.hidden = page.editor === false;

  const views = createViews({
    filename: page.filename,
    // Another view of a random design must show the same design.
    changed: () => {
      clearTimeout(debounceTimer);
      generate({ keepDesign: true });
    },
    renderPicture: dpi => request({ ...shown, Screen: { ...shown.Screen, DPI: dpi } }),
    setStatus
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
    for (const input of optionInputs) fillInput(input, defaults);
    applyColorPreset('default', page.presetInputs);
  }

  // showSettings fills the page with the settings of an opened SVG. If hasScreen is
  // false, the SVG does not record the settings of the screen view, so they stay.
  function showSettings({ View, Background, Seed, SeedSet, FrameLabels, ...options }, hasScreen) {
    const inputs = optionInputs.filter(input => hasScreen || !input.name.startsWith('Screen.'));
    for (const input of inputs) fillInput(input, options);
    // An optional color that is empty follows the base color.
    const base = document.getElementById([page.presetInputs.base].flat()[0]);
    for (const input of inputs) if (input.type === 'color' && options[input.name] === '') input.value = base.value;
    const shownNames = new Set(optionInputs.map(input => input.name.split('.')[0]));
    carried = Object.fromEntries(Object.entries(options).filter(([name]) => !shownNames.has(name)));
    showBackground(Background);
    seedInput.value = Seed;
    seedSet.checked = SeedSet;
    if (frameSettings) frameSettings.setLabels(FrameLabels.map(label => ({ name: label.Name, text: label.Text })));
    // The colors do not come from a preset.
    document.getElementById('colorPreset').value = '';
  }

  // openDesign shows the design that the metadata of an SVG describes. The server
  // refuses the metadata of another generator.
  async function openDesign(metadata) {
    setStatus('Opening…');
    const { settings, hasScreen, warnings = [] } = await post(page.api.replace(/generate$/, 'open'), metadata);
    showSettings(settings, hasScreen);
    if (views.current() && !hasScreen) warnings.push('The SVG does not record the settings of the Screen view, so those stay as they were.');
    syncControls();
    clearTimeout(debounceTimer);
    generate({ warnings });
  }

  function collectOptions() {
    const options = structuredClone(carried);
    for (const input of optionInputs) readInput(input, options);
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

  // post sends JSON to the server and returns the response.
  async function post(path, json, signal) {
    const response = await fetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: json,
      signal
    });
    const body = await response.json();
    if (!response.ok) throw new Error(body.error || 'The request failed.');
    return body;
  }

  // request posts options to the generator's API and returns the response.
  async function request(options, signal) {
    const body = await post(page.api, JSON.stringify(options), signal);
    if (typeof body.svg !== 'string') throw new Error('The server did not return SVG text.');
    return body;
  }

  // generate shows the image that the settings describe. If keepDesign is true, it
  // keeps the seed of the current image even if the seed is not fixed. The status
  // shows the warnings after the image appears.
  async function generate({ keepDesign = false, warnings = [] } = {}) {
    const thisRequest = ++requestNumber;
    if (activeController) activeController.abort();
    activeController = new AbortController();
    setStatus('Generating…');
    newImageButton.disabled = true;
    views.start();
    const options = collectOptions();
    if (keepDesign && shown && !options.SeedSet) Object.assign(options, { Seed: shown.Seed, SeedSet: true });

    try {
      const body = await request(options, activeController.signal);
      if (thisRequest !== requestNumber) return;

      const nextURL = URL.createObjectURL(views.image(body));
      const previousURL = previewURL;
      previewURL = nextURL;
      preview.onload = () => {
        if (previousURL) URL.revokeObjectURL(previousURL);
        if (thisRequest !== requestNumber) return;
        currentSVG = body.svg;
        // The seed can be too large for a JavaScript number, so read its digits.
        const seed = options.SeedSet ? options.Seed : generationMetadata(body.svg)?.match(/"seed":(-?\d+)/)?.[1];
        shown = seed === undefined ? null : { ...options, Seed: seed, SeedSet: true };
        if (frameSettings) frameSettings.showFields(body.frame);
        preview.hidden = false;
        emptyState.hidden = true;
        saveButton.disabled = false;
        openInEditorButton.disabled = false;
        views.finish(body);
        const notices = [...warnings, ...(body.notices || [])];
        setStatus(notices.length ? `Up to date. ${notices.join(' ')}` : 'Up to date');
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

  createOpenButton({ open: openDesign, setStatus });

  saveButton.addEventListener('click', () => {
    if (currentSVG) download(svgBlob(currentSVG), page.filename);
  });

  zoomImage(document.getElementById('canvas'), preview);
  applyDefaults();
  syncControls();
  generate();
}
