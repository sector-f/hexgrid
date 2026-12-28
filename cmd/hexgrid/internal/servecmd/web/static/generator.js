import { addressSettings, settingsAddress } from './address.js';
import { createCanvasSizes } from './canvas.js';
import { fetchFile } from './download.js';
import { openInEditor } from './editorlink.js';
import { createFrameSettings } from './frame.js';
import { createGallery } from './gallery.js';
import { createHistory } from './history.js';
import { fillInput, readInput } from './inputs.js';
import { createLooks } from './looks.js';
import { fetchFromServer, serverError } from './messages.js';
import { createOpenButton, takePassedDesign } from './open.js';
import { createPanel, typesText } from './panel.js';
import { applyColorPreset, showBackground, showCurrentPreset } from './presets.js';
import { syncTileInputs } from './tiles.js';
import { createResponses } from './responses.js';
import { createVariations } from './variations.js';
import { createVersions, updateSettings } from './versions.js';
import { createViews } from './views.js';
import { zoomImage } from './zoom.js';

// createGeneratorPage runs the settings form and the preview of a
// generator page. When the user changes a setting, it waits briefly,
// posts the options to the generator's API, and shows the SVG that the
// server returns. It also runs the controls that every generator page
// has: the seed, undo and redo, the background, the color preset menu, opening and
// exporting files, and zooming and panning the preview.
//
// The page argument describes the generator page:
//
//   - api is the path of the generator's API, which ends in "/generate". The
//     page opens an SVG with the path that ends in "/open".
//   - filename is the name of the SVG that the page exports. The page adds the seed to it.
//   - presetInputs maps the names of the colors of a preset, such as "base",
//     "accent", and "grid", to the ids of the color inputs that a color preset
//     fills in. A page without one of those colors leaves it out.
//   - syncControls is optional. If the page passes it, it enables or
//     disables the page's own inputs after each change. It receives an
//     object with the functions value, number, and checked, each of which
//     reads the input that has the given id. An input that needs only a checkbox
//     or a number other than 0 does not need it, because the page's markup can say
//     so with a data-needs attribute.
//   - editor is optional. A page whose designs the editor cannot open
//     passes false, and the page then hides the button that opens the editor.
//
// The name of each option input is the name of a field of the
// generator's request, which is the field's name in the generator's
// Options type. createGeneratorPage sends the value of every named input
// in the form, and it adds the Background, Seed, and SeedSet fields from
// the background and seed controls. The page always chooses the seed itself, so the
// seed field shows the seed of the preview.
//
// When the page starts, it fills the named inputs from the generatorDefaults block,
// which holds the default request that the server sends with the page, and applies the
// default color preset, which also chooses the background. It then restores the settings
// from the address of the page, or, if that has none, the last settings that the browser
// saved for the page.
export function createGeneratorPage(page) {
  const form = document.getElementById('optionsForm');
  const preview = document.getElementById('preview');
  const emptyState = document.getElementById('emptyState');
  const status = document.getElementById('status');
  const openInEditorButton = document.getElementById('openInEditorButton');
  const seedSet = document.getElementById('seedSet');
  const seedInput = document.getElementById('seed');
  const backgroundMode = document.getElementById('backgroundMode');
  const backgroundColorField = document.getElementById('backgroundColorField');
  const name = page.api.split('/')[2];
  const storageKey = `hexgrid-page-${name}`;
  const defaults = JSON.parse(document.getElementById('generatorDefaults').textContent);
  let debounceTimer = null;
  let activeController = null;
  let requestNumber = 0;
  let currentSVG = '';
  // shown holds the options of the current image.
  let shown = null;
  // carried holds the settings of an opened SVG that have no input. The command line
  // can set some options that the pages do not show. It leaves out those with their
  // default values, which the server fills in. The same design therefore always has the
  // same settings, whether the user opened, restored, or made it.
  let carried = {};
  // changedInput is the input that the user changed last since the last image.
  let changedInput = null;
  // syncedSettings is what settingsWithoutSeed returned after the last change.
  let syncedSettings = '';
  // usual holds the options that the page starts with. The color preset has changed the
  // colors of the default request.
  let usual = null;

  const fields = {
    value: id => document.getElementById(id).value,
    number: id => Number(document.getElementById(id).value),
    checked: id => document.getElementById(id).checked
  };

  openInEditorButton.hidden = page.editor === false;

  const layers = [document.getElementById('picture'), document.getElementById('leftPicture')];
  const zoomed = zoomImage(document.getElementById('canvas'), layers[0], preview, layers[1]);

  const views = createViews({
    changed: () => {
      clearTimeout(debounceTimer);
      generate();
    },
    cancel: () => {
      requestNumber++;
      activeController.abort();
    },
    retry: () => {
      responses.forget(requestJSON(collectOptions()));
      generate();
    },
    exporting: {
      name: () => `${page.filename.replace('.svg', '')}-${shown.Seed}`,
      svg: () => currentSVG,
      light: signal => request({ ...shown, View: 'light' }, signal),
      screen: (query, signal) => fetchFile(page.api + query, JSON.stringify({ ...shown, View: 'screen' }), 'application/json', signal),
      size: () => [shown?.Width ?? fields.number('width'), shown?.Height ?? fields.number('height')],
      transparent: () => shown?.Background === 'none'
    },
    setStatus
  });

  const canvasSizes = createCanvasSizes({
    width: document.getElementById('width'),
    height: document.getElementById('height'),
    exportSize: views.exports.chosen,
    chosen: (control, exportSize) => {
      if (exportSize) views.exports.choose(exportSize);
      settingsChanged(control);
    }
  });

  const frameMenu = document.getElementById('frame');
  const frameSettings = createFrameSettings({ changed: () => settingsChanged(frameMenu) });

  // A frame needs a design with straight sides.
  function syncFrame() {
    const narrow = id => fields.number(id) > 0 && fields.number(id) < fields.number('width');
    frameMenu.disabled = narrow('topWidth') || narrow('bottomWidth');
    document.getElementById('frameOutlineHint').hidden = !frameMenu.disabled;
    frameSettings.sync();
  }

  const optionInputs = [...form.elements].filter(element => element.name);
  const backgroundColor = document.getElementById('backgroundColor');

  const panel = createPanel({
    form,
    inputs: [...optionInputs, backgroundMode, backgroundColor],
    otherSettings: [{
      group: 'canvas',
      changed: () => frameSettings.labels().length > 0,
      reset: () => frameSettings.setLabels([])
    }],
    page: name
  });

  const looks = createLooks({
    inputs: optionInputs.filter(input => input.name.startsWith('Screen.')),
    chosen: () => {
      changedInput = null;
      // The flat preview would not show the look.
      if (views.current() === 'design') {
        views.set('screen');
        syncControls();
        history.record();
      } else {
        refresh();
      }
    }
  });

  function syncControls() {
    variations.close();
    looks.sync();
    canvasSizes.sync();
    versions.sync();
    backgroundColorField.hidden = backgroundMode.value !== 'custom';
    showCurrentPreset(page.presetInputs);
    panel.sync(() => {
      syncFrame();
      syncTileInputs();
      if (page.syncControls) page.syncControls(fields);
    });
    syncedSettings = settingsWithoutSeed();
  }

  function applyDefaults() {
    for (const input of optionInputs) fillInput(input, defaults);
    frameSettings.setLabels([]);
    applyColorPreset('default', page.presetInputs);
    carried = {};
  }

  // showSettings fills the page with options. If hasScreen is false, they do not have
  // the settings of the screen view, so those stay.
  function showSettings({ View, Background, Seed, SeedSet, FrameLabels, ...options }, hasScreen = true) {
    const inputs = optionInputs.filter(input => hasScreen || !input.name.startsWith('Screen.'));
    for (const input of inputs) fillInput(input, options);
    // An optional color that is empty follows the base color.
    const base = document.getElementById([page.presetInputs.base].flat()[0]);
    for (const input of inputs) if (input.type === 'color' && options[input.name] === '') input.value = base.value;
    const shownNames = new Set(optionInputs.map(input => input.name.split('.')[0]));
    // Settings that the browser saved can have a field that no longer exists.
    carried = {};
    for (const [name, value] of Object.entries(defaults)) {
      if (name in options && !shownNames.has(name) && JSON.stringify(options[name]) !== JSON.stringify(value)) carried[name] = options[name];
    }
    showBackground(Background);
    seedInput.value = Seed;
    frameSettings.setLabels((FrameLabels ?? []).map(label => ({ name: label.name ?? label.Name, text: label.text ?? label.Text })));
  }

  // openDesign shows the design that the metadata of an SVG describes. The server
  // refuses the metadata of another generator.
  async function openDesign(metadata) {
    setStatus('Opening…');
    const { settings, hasScreen, warnings = [] } = await post(page.api.replace(/generate$/, 'open'), metadata);
    history.record();
    showSettings(settings, hasScreen);
    seedSet.checked = true;
    if (views.current() && views.current() !== 'design' && !hasScreen) warnings.push('The SVG does not record any settings for the Screen group, so the page kept your current ones.');
    changedInput = null;
    refresh({ warnings });
  }

  function collectOptions() {
    const options = structuredClone(carried);
    for (const input of optionInputs) readInput(input, options);
    options.Background = backgroundMode.value === 'custom' ? backgroundColor.value : 'none';
    if (frameMenu.disabled) options.Frame = 'none';
    options.FrameLabels = options.Frame === 'none' ? [] : frameSettings.labels();
    options.Seed = seedInput.value.trim();
    options.SeedSet = true;
    return options;
  }

  const history = createHistory({
    read: () => JSON.stringify(collectOptions()),
    write: text => {
      showSettings(JSON.parse(text));
      changedInput = null;
      refresh();
    }
  });

  // save remembers the settings of a design that the server could generate, in the
  // browser and in the address of the page.
  function save(options) {
    try {
      localStorage.setItem(storageKey, JSON.stringify(options));
    } catch (error) {
      // The page works without storage.
    }
    window.history.replaceState(null, '', '#' + settingsAddress(options, usual, optionInputs));
  }

  // savedSettings returns the settings that the page starts with, or null if there are
  // none. The page calls it while it still shows the default settings.
  function savedSettings() {
    const fromAddress = addressSettings(location.hash, usual, optionInputs);
    if (fromAddress) return fromAddress;
    try {
      const saved = JSON.parse(localStorage.getItem(storageKey));
      // The browser can have settings from before the page got its newest ones.
      return saved && updateSettings(saved, collectOptions(), usual);
    } catch (error) {
      return null;
    }
  }

  function setStatus(message, isError = false) {
    status.textContent = message;
    status.classList.toggle('error', isError);
  }

  // settingsWithoutSeed returns every setting except for the seed as text.
  function settingsWithoutSeed() {
    return JSON.stringify({ ...collectOptions(), Seed: '' });
  }

  // settingsChanged runs after the user changes the input. It syncs the controls at
  // once, so that a change to any input enables or disables the inputs that depend on
  // it before the page waits to generate.
  //
  // The browser sends an input event while the user changes an input, and it sends a
  // change event when the user leaves the input or releases a slider. By then, the page
  // already shows the design with the new value, so the design must keep its seed.
  function settingsChanged(input) {
    if (!seedSet.checked && settingsWithoutSeed() !== syncedSettings) seedInput.value = randomSeed();
    changedInput = input;
    syncControls();
    clearTimeout(debounceTimer);
    debounceTimer = setTimeout(() => {
      history.record(input);
      generate();
    }, 300);
  }

  // refresh shows settings that did not come from the user's typing, without waiting.
  function refresh(options) {
    clearTimeout(debounceTimer);
    syncControls();
    history.record();
    generate(options);
  }

  // post sends JSON to the server and returns the response.
  async function post(path, json, signal) {
    const response = await fetchFromServer(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: json,
      signal
    });
    const body = await response.json();
    if (!response.ok) throw new Error(serverError(body, 'The server could not process the request.'));
    return body;
  }

  // requestJSON returns the request for a design in the current view.
  function requestJSON(options) {
    return JSON.stringify(views.current() ? { ...options, View: views.current() } : options);
  }

  // request posts options, or their JSON, to the generator's API and returns the response.
  async function request(options, signal) {
    const body = await post(page.api, typeof options === 'string' ? options : JSON.stringify(options), signal);
    if (typeof body.svg !== 'string') throw new Error('The server did not return SVG text.');
    return body;
  }

  // generate shows the image that the settings describe. The status shows the
  // warnings after the image appears.
  async function generate({ warnings = [] } = {}) {
    const thisRequest = ++requestNumber;
    if (activeController) activeController.abort();
    activeController = new AbortController();
    setStatus('Generating…');
    views.start();
    const options = collectOptions();

    try {
      const body = await responses.get(requestJSON(options), activeController.signal);
      if (thisRequest !== requestNumber) return;
      views.answered();

      await zoomed.show(views.image(body), views.sharpener(body));
      preview.hidden = false;
      emptyState.hidden = true;
      if (thisRequest !== requestNumber) return;
      currentSVG = body.svg;
      shown = options;
      changedInput = null;
      panel.clearError();
      frameSettings.showFields(body.frame);
      openInEditorButton.disabled = false;
      views.finish();
      save(options);
      versions.shown(JSON.stringify(options));
      const notices = [...warnings, ...(body.notices || [])];
      setStatus(views.taskMessage() ?? (notices.length ? `Up to date. ${notices.join(' ')}` : 'Up to date'));
    } catch (error) {
      if (error.name === 'AbortError' || thisRequest !== requestNumber) return;
      views.answered(error.unreachable);
      const message = error.message || 'Generation failed.';
      setStatus(message, true);
      // No setting causes this error.
      if (!error.unreachable) panel.showError(changedInput, message, history.undo);
    }
  }

  // randomSeed returns a new seed. The server accepts larger ones, but a short seed
  // is easier to write down.
  function randomSeed() {
    return String(window.crypto.getRandomValues(new Uint32Array(1))[0]);
  }

  function newDesign() {
    variations.close();
    seedInput.value = randomSeed();
    changedInput = null;
    refresh();
  }

  const variations = createVariations({
    render: (seed, signal) => request({ ...collectOptions(), Seed: seed }, signal),
    randomSeed,
    choose: seed => {
      seedInput.value = seed;
      seedSet.checked = true;
      changedInput = null;
      refresh();
    }
  });

  const responses = createResponses(request);
  const versions = createVersions({
    page: name,
    read: () => JSON.stringify(collectOptions()),
    shape: () => Object.fromEntries(Object.entries(collectOptions()).filter(([name]) => !(name in carried))),
    usual: defaults,
    // The history does not record this. If the user undoes the next change, the page shows
    // the design from before the user looked at the versions.
    show: text => {
      showSettings(JSON.parse(text));
      changedInput = null;
      clearTimeout(debounceTimer);
      syncControls();
      generate();
    },
    request: (text, signal) => responses.get(requestJSON(JSON.parse(text)), signal),
    forget: text => responses.forget(requestJSON(JSON.parse(text))),
    view: () => views.current(),
    views,
    showLeft: (body, sharpen) => zoomed.showLeft(views.image(body), sharpen),
    layout: zoomed.layout,
    layers,
    setStatus
  });

  form.addEventListener('submit', event => event.preventDefault());
  // The color preset can change the inputs only after the change event.
  form.addEventListener('input', event => { if (event.target.id !== 'colorPreset') settingsChanged(event.target); });
  form.addEventListener('change', event => settingsChanged(event.target));
  // The change event reaches the select before it bubbles to the form, so
  // this listener applies the preset before settingsChanged shows or hides
  // the background color field.
  document.getElementById('colorPreset').addEventListener('change', event => applyColorPreset(event.target.value, page.presetInputs));

  // A seed that the user types stays.
  seedInput.addEventListener('input', () => {
    seedSet.checked = true;
    settingsChanged(seedInput);
  });
  document.getElementById('newImageButton').addEventListener('click', newDesign);
  document.addEventListener('keydown', event => {
    if (event.key.toLowerCase() !== 'n' || event.ctrlKey || event.metaKey || event.altKey || typesText(event.target)) return;
    newDesign();
  });

  document.getElementById('startOverButton').addEventListener('click', () => {
    applyDefaults();
    changedInput = null;
    refresh();
  });

  openInEditorButton.addEventListener('click', () => {
    if (!currentSVG) return;
    try {
      openInEditor(currentSVG);
    } catch (error) {
      setStatus(error.message, true);
    }
  });

  createGallery({ generator: name, open: openDesign, setStatus });
  createOpenButton({ open: openDesign, canOpen: generator => generator === name, setStatus });

  // The user can type another address, or go to one from a bookmark, while the page
  // is open.
  window.addEventListener('hashchange', () => {
    const options = addressSettings(location.hash, usual, optionInputs);
    if (!options) return;
    showSettings(options);
    changedInput = null;
    refresh();
  });

  applyDefaults();
  panel.captureDefaults();
  usual = { ...defaults, ...collectOptions() };
  const saved = savedSettings();
  if (saved) showSettings(saved);
  history.record();
  const passed = takePassedDesign();
  if (passed) {
    syncControls();
    openDesign(passed).catch(error => {
      refresh({ warnings: [error.message] });
    });
  } else {
    refresh();
  }
}
