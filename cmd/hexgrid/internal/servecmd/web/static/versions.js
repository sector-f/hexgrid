import { typesText } from './panel.js';
import { deleteVersion, loadVersions, saveVersion } from './store.js';

// The page waits this long after it shows an image before it prepares the other versions,
// in milliseconds.
const prepareDelay = 300;
const thumbnailSize = { width: 112, height: 84 };
// Each version shows at most this many settings until the user asks for all of them.
const fewSettings = 10;

// flatten returns the values of the settings of a version, with names such as
// "Screen.Glow".
function flatten(settings, prefix = '') {
  return Object.entries(settings).flatMap(([name, value]) =>
    value && typeof value === 'object' && !Array.isArray(value) ? flatten(value, `${prefix}${name}.`) : [[prefix + name, value]]);
}

// inputOf returns the input of a setting. The editor uses the names of its settings as
// ids.
function inputOf(name) {
  const input = document.querySelector(`[name="${name}"]`) ?? document.getElementById(name);
  return input?.closest('.field') ? input : null;
}

const fieldLabel = field => field.querySelector('label')?.textContent;

// labelOf returns the name that the user sees of a setting, such as "Glow". The title of
// the section comes first if the page has another setting with this name.
function labelOf(name) {
  const input = inputOf(name);
  const words = name.split('.').at(-1).replace(/([a-z])([A-Z])/g, (_, a, b) => `${a} ${b.toLowerCase()}`);
  const label = input?.getAttribute('aria-label') ?? (input && fieldLabel(input.closest('.field'))) ?? words[0].toUpperCase() + words.slice(1);
  const isShared = [...document.querySelectorAll('.field')].filter(field => fieldLabel(field) === label).length > 1;
  const section = isShared && input?.closest('.section')?.querySelector('.section-title')?.firstChild.textContent.trim();
  return (section ? `${section}: ` : '') + label.replace(' (in)', '');
}

// textOf returns what the user sees of the value of a setting, such as "on".
function textOf(name, value) {
  if (value === undefined || value === null || value === '') return 'none';
  if (typeof value === 'boolean') return value ? 'on' : 'off';
  if (Array.isArray(value)) return String(value.length);
  const input = inputOf(name);
  const option = input?.matches('select') && [...input.options].find(option => option.value === String(value));
  return option ? option.textContent.replace(/ \(.*/, '') : String(value);
}

// compare returns the settings that are not the same in all of the designs. designs lists
// the settings of each design as text, and usual holds the values of the settings that
// such a text leaves out. The result has { label, keys, texts } for each setting, where
// texts lists what the user sees of its value in each design. Two values are the same if
// their keys are.
function compare(designs, usual) {
  const defaults = new Map(flatten(usual ?? {}));
  const all = designs.map(design => new Map(flatten(JSON.parse(design))));
  const rows = [];
  for (const name of new Set(all.flatMap(values => [...values.keys()]))) {
    const values = all.map(design => design.has(name) ? design.get(name) : defaults.get(name));
    const keys = values.map(value => JSON.stringify(value));
    if (keys.every(key => key === keys[0])) continue;
    // Different values can look the same, such as two lists with the same length.
    const lookalikes = new Map();
    values.forEach((value, i) => {
      const text = textOf(name, value);
      lookalikes.set(text, (lookalikes.get(text) ?? new Set()).add(keys[i]));
    });
    const texts = values.map((value, i) => {
      const text = textOf(name, value);
      const same = [...lookalikes.get(text)];
      return same.length > 1 ? `${text} (${same.indexOf(keys[i]) + 1})` : text;
    });
    rows.push({ label: labelOf(name), keys, texts });
  }
  return rows;
}

// newest returns the rows of compare that changed last, at most count of them, in their
// old order.
function newest(rows, count) {
  const lastChange = row => row.keys.findLastIndex((key, i) => i > 0 && key !== row.keys[i - 1]);
  const chosen = new Set([...rows].sort((a, b) => lastChange(b) - lastChange(a)).slice(0, count));
  return rows.filter(row => chosen.has(row));
}

const hasFields = value => value !== null && typeof value === 'object' && !Array.isArray(value);

// updateSettings returns settings that an older or newer page stored, with the fields that this
// page has. shape holds these fields in their order. A field that the stored settings lack
// gets its value from usual. A field that is only in usual is a setting without an input.
// Such fields come first, and the page has them only if they differ from usual.
export function updateSettings(stored, shape, usual) {
  const result = {};
  for (const [name, value] of Object.entries(usual ?? {})) {
    if (!(name in shape) && name in stored && JSON.stringify(stored[name]) !== JSON.stringify(value)) result[name] = stored[name];
  }
  for (const [name, value] of Object.entries(shape)) {
    if (!(name in stored)) result[name] = usual?.[name] ?? value;
    else if (hasFields(value) && hasFields(stored[name])) result[name] = updateSettings(stored[name], value, usual?.[name]);
    else result[name] = stored[name];
  }
  return result;
}

// createVersions runs the list beside the preview. The user stages versions of the design
// there, shows them again, and compares two of them with a divider.
//
//   - page is the name of the page. The browser keeps the versions of each page.
//   - read returns the settings of the page as text, and show shows the settings of such a
//     text. The page always shows its settings, so a version is only a text.
//   - shape returns the settings of the page without those that have no input, and usual
//     holds the default settings. The browser can have versions from before the settings of
//     the page changed, and createVersions needs both to bring these up to date.
//   - request returns the promise of the server's response for such a text in the current
//     view. Its second argument is a signal that cancels the request. forget drops the
//     response that the page remembers for a text.
//   - view returns the name of the current view.
//   - views is what createViews returns.
//   - showLeft shows a response on the left of the divider, as the show function of
//     createPicture does. Its second argument gets sharper parts. layout returns a text
//     that changes when the left image must move.
//   - layers lists the two elements that show the pictures, the left one last.
//   - setStatus shows a message.
//
// The page calls sync after each change of the settings, and shown with the settings of
// each image that it shows. Before the page replaces its settings with a design from
// elsewhere, it can call keep to stage them. keep returns the promise of the version, or of
// null if the browser cannot store it.
export function createVersions({ page, read, show, shape, usual, request, forget, view, views, showLeft, layout, layers, setStatus }) {
  const el = id => document.getElementById(id);
  const canvas = el('canvas');
  const panel = el('versions');
  const list = el('versionList');
  const allButton = el('versionSettingsButton');
  const stageButton = el('stageButton');
  const wipeButton = el('wipeButton');
  const leftMenu = el('wipeLeft');
  const slider = el('wipePosition');
  const divider = el('wipe');
  let versions = [];
  // unstaged holds the settings that the user has not staged, or null. They stay in the
  // list while the user looks at versions.
  let unstaged = null;
  // picture is the thumbnail of the unstaged settings that it names, { settings, address }.
  let picture = null;
  let settings = null;
  // shownSettings is what the current image shows.
  let shownSettings = null;
  let stageSoon = false;
  // left is the version on the left of the divider, or null while the divider is off, and
  // leftShown describes the image there.
  let left = null;
  let lastViewed = null;
  // chosen is the version that the user clicked last. Two versions can have the same
  // settings if they differed only in a setting that no longer exists.
  let chosen = null;
  let leftShown = null;
  let leftController = null;
  let prepareTimer = null;
  let preparing = null;
  let part = null;
  let canStore = true;
  let showAll = false;

  const current = () => chosen?.settings === settings ? chosen : versions.find(version => version.settings === settings) ?? null;
  const title = version => version ? `Version ${version.number}` : 'Not staged';

  async function store(work) {
    try {
      await work();
    } catch (error) {
      if (canStore) setStatus('Your browser cannot store the versions, so they disappear when you close the page.');
      canStore = false;
    }
  }

  // ---- The list ----

  // tile returns the box of a version, or of the unstaged settings if version is null. Its
  // place in the list is index, and the place of what the page shows is shownIndex. rows
  // holds the settings that the box lists, and differing is the number of all settings
  // that differ from what the page shows.
  function tile(version, index, shownIndex, rows, differing) {
    const isShown = index === shownIndex;
    const box = document.createElement('div');
    box.className = 'version';
    const button = document.createElement('button');
    button.type = 'button';
    button.setAttribute('aria-pressed', String(isShown));
    const frame = document.createElement('span');
    frame.className = 'version-picture';
    const address = version ? version.thumbnail : picture?.settings === unstaged ? picture.address : '';
    if (address) frame.append(Object.assign(new Image(), { src: address, alt: '' }));
    const text = document.createElement('span');
    text.className = 'version-title';
    const heading = document.createElement('strong');
    heading.textContent = title(version);
    text.append(heading, isShown ? '' : `${differing} ${differing === 1 ? 'setting differs' : 'settings differ'}`);
    button.append(frame, text, ...rows.map(row => {
      const line = document.createElement('span');
      line.className = 'version-setting';
      line.classList.toggle('differs', row.keys[index] !== row.keys[shownIndex]);
      const [label, value] = [document.createElement('span'), document.createElement('span')];
      label.textContent = `${row.label} `;
      label.title = row.label;
      value.textContent = value.title = row.texts[index];
      if (/^#[0-9a-f]{6}$/i.test(row.texts[index])) {
        const chip = document.createElement('i');
        chip.style.background = row.texts[index];
        value.prepend(chip);
      }
      line.append(label, value);
      return line;
    }));
    button.addEventListener('click', () => display(version));
    box.append(button);
    if (version && isShown) {
      const remove = document.createElement('button');
      remove.type = 'button';
      remove.className = 'version-remove';
      remove.textContent = '×';
      remove.title = `Delete version ${version.number}`;
      remove.setAttribute('aria-label', remove.title);
      // After a click, the button of the next version is at the same place. The second click
      // of a double-click must not delete that version too.
      remove.addEventListener('click', event => { if (event.detail < 2) drop(version); });
      box.append(remove);
    }
    return box;
  }

  function draw() {
    const hadFocus = list.contains(document.activeElement);
    const { scrollLeft, scrollTop } = list;
    panel.hidden = !versions.length;
    // Every version lists the same settings, so the user can compare the values.
    const all = versions.length ? entries() : [];
    const shownIndex = all.indexOf(current());
    const rows = compare(all.map(version => version?.settings ?? unstaged), usual);
    const listed = showAll ? rows : newest(rows, fewSettings);
    list.replaceChildren(...all.map((version, i) => tile(version, i, shownIndex, listed, rows.filter(row => row.keys[i] !== row.keys[shownIndex]).length)));
    allButton.hidden = rows.length <= fewSettings;
    allButton.textContent = showAll ? 'Show fewer settings' : `Show all ${rows.length} settings`;
    const pressed = list.querySelector('[aria-pressed="true"]');
    if (pressed && versions.length) {
      // This scrolls only the list, which is a row in a narrow window and a column otherwise.
      const box = pressed.parentElement;
      const reveal = (position, start, end) => Math.min(Math.max(position, Math.min(start, end)), Math.max(start, end));
      list.scrollLeft = reveal(scrollLeft, box.offsetLeft, box.offsetLeft + box.offsetWidth - list.clientWidth);
      list.scrollTop = reveal(scrollTop, box.offsetTop, box.offsetTop + box.offsetHeight - list.clientHeight);
      if (hadFocus) pressed.focus();
    }
    leftMenu.replaceChildren(...versions.map(version => new Option(version.number, version.id)));
    if (left) leftMenu.value = left.id;
    el('wipeLeftField').hidden = slider.hidden = divider.hidden = !left;
    wipeButton.setAttribute('aria-pressed', String(Boolean(left)));
    el('wipeLeftLabel').textContent = left ? title(left) : '';
    el('wipeRightLabel').textContent = title(current());
    arrange();
  }

  function sync() {
    const next = read();
    if (next === settings) return;
    settings = next;
    stageSoon = false;
    clearTimeout(prepareTimer);
    preparing?.abort();
    if (current()) {
      lastViewed = current();
      if (unstaged === settings) unstaged = null;
    } else {
      unstaged = settings;
    }
    draw();
  }

  function display(version) {
    const next = version ? version.settings : unstaged;
    if (next === null) return;
    chosen = version;
    if (next !== settings) {
      show(next);
    } else if (version) {
      lastViewed = version;
      draw();
    }
  }

  // entries lists what the list shows. The unstaged settings are null and come last.
  const entries = () => unstaged === null ? versions : [...versions, null];

  function cycle(step) {
    const all = entries();
    if (all.length < 2) return;
    display(all[(all.indexOf(current()) + step + all.length) % all.length]);
  }

  // thumbnail returns the address of a small picture of a response.
  async function thumbnail(body) {
    const url = URL.createObjectURL(views.image(body));
    try {
      const image = new Image();
      image.src = url;
      await image.decode();
      const scale = Math.min(thumbnailSize.width / image.naturalWidth, thumbnailSize.height / image.naturalHeight);
      const small = document.createElement('canvas');
      small.width = Math.max(Math.round(image.naturalWidth * scale), 1);
      small.height = Math.max(Math.round(image.naturalHeight * scale), 1);
      const context = small.getContext('2d');
      context.fillStyle = '#0b0b12';
      context.fillRect(0, 0, small.width, small.height);
      context.drawImage(image, 0, 0, small.width, small.height);
      return small.toDataURL('image/jpeg', 0.8);
    } finally {
      URL.revokeObjectURL(url);
    }
  }

  async function stage() {
    sync();
    const existing = current();
    if (existing) {
      setStatus(`These settings are already version ${existing.number}.`);
      return;
    }
    // The page stages only a design that the server could draw.
    if (shownSettings !== settings) {
      stageSoon = true;
      return;
    }
    const version = add();
    setStatus(`Staged version ${version.number}`);
    await savePicture(version);
  }

  // keep stages the current settings without waiting for the page to show their image. The
  // browser has stored the version when the promise of keep resolves, and the version gets
  // its picture later.
  async function keep() {
    await loaded;
    sync();
    let version = current();
    if (!version) {
      version = add();
      await store(() => saveVersion(version));
      savePicture(version);
    }
    return canStore ? version : null;
  }

  // add adds the current settings to the versions.
  function add() {
    const version = { id: window.crypto.randomUUID(), page, number: (versions.at(-1)?.number ?? 0) + 1, settings, thumbnail: '' };
    versions.push(version);
    unstaged = null;
    lastViewed = version;
    draw();
    return version;
  }

  // savePicture adds the picture of a version and stores the version.
  async function savePicture(version) {
    try {
      version.thumbnail = await thumbnail(await request(version.settings));
    } catch (error) {
      // The list can show a version without its picture.
    }
    if (!versions.includes(version)) return;
    await store(() => saveVersion(version));
    draw();
  }

  // drop deletes the version that the page shows.
  function drop(version) {
    const position = versions.indexOf(version);
    versions = versions.filter(other => other !== version);
    if (lastViewed === version) lastViewed = versions.at(-1) ?? null;
    if (chosen === version) chosen = null;
    // The page shows what is next in the list, or what is last if nothing follows. If the
    // list is empty, the settings of the deleted version stay on the page.
    const rest = entries();
    if (rest.length) display(rest[position] ?? rest.at(-1));
    else unstaged = settings;
    if (left === version) setLeft(leftChoice());
    else draw();
    setStatus(`Deleted version ${version.number}`);
    store(() => deleteVersion(version));
  }

  // ---- Preparing the other versions ----

  // prepare asks for the images of the other versions, so that they appear at once when the
  // user shows them. If the view is zoomed in, it also asks for their sharp parts. The
  // server does this work while the user looks at the current image.
  function prepare(visiblePart = null) {
    part = visiblePart ?? part;
    clearTimeout(prepareTimer);
    prepareTimer = setTimeout(async () => {
      // Without a sign that the user compares versions, this would be wasted work.
      if (!current() && !left) return;
      const thisPart = part;
      part = null;
      preparing?.abort();
      preparing = new AbortController();
      const { signal } = preparing;
      try {
        for (const version of versions) {
          if (signal.aborted) return;
          const body = await request(version.settings, signal);
          if (thisPart) await views.prepare(body, thisPart, signal);
        }
      } catch (error) {
        // The page asks again when the user shows the version, and then it reports errors.
      }
    }, prepareDelay);
  }
  views.partShown(prepare);

  function shown(imageSettings) {
    shownSettings = imageSettings;
    if (stageSoon && shownSettings === settings) stage();
    updateLeft();
    prepare();
    if (versions.length && unstaged === imageSettings) drawPicture(imageSettings);
  }

  async function drawPicture(imageSettings) {
    try {
      const address = await thumbnail(await request(imageSettings));
      if (unstaged !== imageSettings) return;
      picture = { settings: imageSettings, address };
      draw();
    } catch (error) {
      // The list can show the settings without a picture.
    }
  }

  // ---- The divider ----

  // arrange clips the two pictures at the divider.
  function arrange() {
    const x = canvas.clientWidth * slider.value / slider.max;
    const on = Boolean(left && leftShown);
    slider.style.setProperty('--fill', `${100 * slider.value / slider.max}%`);
    divider.style.left = `${x}px`;
    const [right, leftLayer] = layers;
    leftLayer.hidden = !on;
    right.style.clipPath = on ? `inset(0 0 0 ${Math.max(x - right.offsetLeft, 0)}px)` : '';
    leftLayer.style.clipPath = on ? `inset(0 calc(100% - ${Math.max(x - leftLayer.offsetLeft, 0)}px) 0 0)` : '';
  }

  async function updateLeft() {
    if (!left) return;
    const version = left;
    const next = [version.id, view(), layout()].join('|');
    if (leftShown === next) return;
    leftController?.abort();
    leftController = new AbortController();
    const { signal } = leftController;
    try {
      const body = await request(version.settings, signal);
      if (signal.aborted) return;
      const first = !leftShown;
      leftShown = next;
      // The picture draws only while its layer is visible.
      if (first) arrange();
      await showLeft(body, views.sharpener(body, () => {
        forget(version.settings);
        leftShown = null;
        updateLeft();
      }));
    } catch (error) {
      if (!signal.aborted) setStatus(error.message, true);
    }
  }

  function setLeft(version) {
    left = version;
    if (!left) {
      leftController?.abort();
      leftShown = null;
    }
    draw();
    updateLeft();
    if (left) prepare();
  }

  // leftChoice returns the version that the divider compares with the current settings, or
  // null if there are no versions.
  function leftChoice() {
    const other = versions.filter(version => version !== current());
    return (lastViewed !== current() && lastViewed) || other.at(-1) || versions[0] || null;
  }

  const toggleWipe = () => setLeft(left ? null : leftChoice());

  function moveTo(clientX) {
    const box = canvas.getBoundingClientRect();
    slider.value = slider.max * (clientX - box.left - canvas.clientLeft) / canvas.clientWidth;
    arrange();
  }

  const handle = divider.querySelector('.wipe-handle');
  handle.addEventListener('pointerdown', event => {
    if (event.button !== 0) return;
    event.preventDefault();
    handle.setPointerCapture(event.pointerId);
  });
  handle.addEventListener('pointermove', event => { if (handle.hasPointerCapture(event.pointerId)) moveTo(event.clientX); });
  handle.addEventListener('dblclick', event => event.stopPropagation());
  slider.addEventListener('input', arrange);
  new ResizeObserver(arrange).observe(canvas);

  // ---- Controls ----

  stageButton.addEventListener('click', stage);
  allButton.addEventListener('click', () => {
    showAll = !showAll;
    draw();
  });
  wipeButton.addEventListener('click', toggleWipe);
  leftMenu.addEventListener('change', () => setLeft(versions.find(version => version.id === leftMenu.value)));
  // A click on the preview does not take the focus away from a slider in every browser, and
  // the arrow keys would then move the slider.
  canvas.addEventListener('pointerdown', event => {
    const active = document.activeElement;
    if (active !== event.target && active?.matches('input, select, .rail-tab')) active.blur();
  }, true);
  document.addEventListener('keydown', event => {
    if (event.ctrlKey || event.metaKey || event.altKey || typesText(event.target)) return;
    const key = event.key.toLowerCase();
    if (key === 'k') {
      stage();
    } else if (key === 'w' && versions.length) {
      toggleWipe();
    } else if ((key === 'arrowleft' || key === 'arrowright') && !event.target.matches('input, [role="tab"]')
      || (key === 'arrowup' || key === 'arrowdown') && list.contains(event.target)) {
      if (!versions.length) return;
      event.preventDefault();
      cycle(key === 'arrowleft' || key === 'arrowup' ? -1 : 1);
    }
  });

  const loaded = loadVersions(page).then(stored => {
    const fields = shape();
    for (const version of stored) version.settings = JSON.stringify(updateSettings(JSON.parse(version.settings), fields, usual));
    // The user can stage a version before the browser has loaded the others.
    versions = [...stored, ...versions];
    versions.forEach((version, i) => { if (i && version.number <= versions[i - 1].number) version.number = versions[i - 1].number + 1; });
    lastViewed ??= current();
    if (settings !== null) unstaged = current() ? null : settings;
    draw();
  }).catch(() => { canStore = false; });

  return { sync, shown, keep };
}
