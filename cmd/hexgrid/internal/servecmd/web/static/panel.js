// The panel sorts the settings of a page into groups. The buttons of the rail
// choose the group that it shows.
//
// Each element with the class "field" is one setting, or two that form a range.
// createPanel adds the parts that need a script: the sliders, the hex codes of the
// colors, the buttons that explain a section or reset a setting, and the search.
// None of these has a name, so they are not part of a request.

const slidersOf = new WeakMap();

function element(tag, className, properties = {}) {
  const e = document.createElement(tag);
  e.className = className;
  return Object.assign(e, properties);
}

function button(className, text, label) {
  const b = element('button', className, { type: 'button', textContent: text, title: label });
  b.setAttribute('aria-label', label);
  return b;
}

// isOff reports whether an input is a cleared checkbox or 0.
function isOff(input) {
  return input.type === 'checkbox' ? !input.checked : Number(input.value) === 0;
}

// typesText reports whether the keys that the user presses go into the element.
export function typesText(target) {
  if (target.isContentEditable || target.matches('select, textarea')) return true;
  return target.matches('input') && !['checkbox', 'radio', 'range', 'color', 'button'].includes(target.type);
}

// createPanel runs the panel. form is the element that holds the groups and scrolls.
//
//   - inputs lists the inputs whose values are settings. The panel marks the ones
//     that differ from their defaults.
//   - otherSettings is optional. It holds the settings that are not in one input:
//     { group, changed, reset }, where changed reports whether they differ from
//     their defaults, and reset restores them.
//   - page is the name of the page, under which the panel remembers the group.
//
// The page calls sync after each change of the settings, even its own, and
// captureDefaults while the inputs have their default values.
export function createPanel({ form, inputs, otherSettings = [], page }) {
  const tabs = [...document.querySelectorAll('.rail-tab')];
  const groups = [...form.querySelectorAll('.settings-group')];
  const title = document.getElementById('groupTitle');
  const resetGroupButton = document.getElementById('resetGroupButton');
  const search = document.getElementById('settingSearch');
  const searchEmpty = document.getElementById('searchEmpty');
  const settings = new Set(inputs);
  const storageKey = `hexgrid-group-${page}`;
  const defaults = new Map();
  let current = '';
  let errorFields = [];

  const valueOf = input => input.type === 'checkbox' ? input.checked : input.value;
  const isChanged = input => {
    if (!defaults.has(input)) return false;
    const value = valueOf(input);
    const usual = defaults.get(input);
    return input.type === 'number' ? Number(value) !== Number(usual) : value !== usual;
  };
  const settingsIn = container => [...container.querySelectorAll('input, select')].filter(input => settings.has(input));

  // announce tells the page about a change that the user made with one of the
  // panel's own controls.
  const announce = input => input.dispatchEvent(new Event('change', { bubbles: true }));

  // ---- Sliders ----

  function newSlider(input) {
    const step = Number(input.step);
    const slider = element('input', '', { type: 'range' });
    slider.step = step;
    slider.tabIndex = -1;
    slider.setAttribute('aria-hidden', 'true');
    return slider;
  }

  // follow moves a slider to the value of its input. A page can change the limits of
  // an input at any time.
  function follow(slider, input) {
    // The slider moves in whole steps, even if the minimum is not one.
    slider.min = Math.floor(input.min / slider.step + 1e-9) * slider.step;
    slider.max = input.dataset.sliderMax ?? input.max;
    slider.value = input.value;
    slider.disabled = input.disabled;
  }

  // sliderValue returns the value of a slider without the rounding errors of its
  // steps.
  function sliderValue(slider, input) {
    const digits = (input.step.split('.')[1] || '').length;
    return String(Math.max(Number(Number(slider.value).toFixed(digits)), Number(input.min)));
  }

  // connect makes a slider act for its input: a change of the slider is a change of the
  // input. moved is called in between.
  function connect(slider, input, moved = () => {}) {
    for (const type of ['input', 'change']) {
      slider.addEventListener(type, event => {
        event.stopPropagation();
        if (type === 'input') {
          input.value = sliderValue(slider, input);
          moved();
        }
        input.dispatchEvent(new Event(type, { bubbles: true }));
      });
    }
  }

  function hasSlider(input) {
    if (input.dataset.slider === 'off' || input.min === '') return false;
    if (input.dataset.sliderMax) return true;
    if (input.max === '') return false;
    const span = input.max - input.min;
    return span <= 2 || span / input.step <= 100;
  }

  const position = slider => 100 * (slider.value - slider.min) / (slider.max - slider.min) + '%';

  function addSliders(field) {
    const numbers = [...field.querySelectorAll(':scope > input[type="number"]')];
    if (!numbers.length || !hasSlider(numbers[0])) return;
    const sliders = numbers.map(newSlider);
    if (numbers.length === 1) {
      const [slider] = sliders;
      numbers[0].before(slider);
      connect(slider, numbers[0]);
      slidersOf.set(field, () => {
        follow(slider, numbers[0]);
        slider.style.setProperty('--fill', position(slider));
      });
      return;
    }
    const box = element('div', 'range-slider');
    box.append(...sliders);
    numbers[1].before(box);
    sliders.forEach((slider, i) => connect(slider, numbers[i], () => keepOrder(i)));
    slidersOf.set(field, () => {
      sliders.forEach((slider, i) => follow(slider, numbers[i]));
      // If both thumbs are at the right end, the one that can still move is on top.
      sliders[0].style.zIndex = Number(sliders[0].value) >= Number(sliders[0].max) ? 1 : 0;
      box.style.setProperty('--low', position(sliders[0]));
      box.style.setProperty('--high', position(sliders[1]));
    });
    // keepOrder moves the other end of the range if the user moves one past it.
    function keepOrder(moved) {
      if (Number(numbers[0].value) > Number(numbers[1].value)) numbers[1 - moved].value = numbers[moved].value;
    }
    // While the user types, a number can be too small for a moment, so the order
    // matters only when the user is done.
    numbers.forEach((number, i) => number.addEventListener('change', () => { if (number.value !== '') keepOrder(i); }));
  }

  // ---- Colors ----

  function addHexCode(field) {
    const color = field.querySelector(':scope > input[type="color"]');
    if (!color) return;
    const hex = element('input', 'hex', { type: 'text', maxLength: 7, spellcheck: false });
    hex.setAttribute('aria-label', (field.querySelector('label')?.textContent ?? 'Color') + ', hex code');
    color.before(hex);
    // The page hears of the text only when it is a color.
    hex.addEventListener('input', event => {
      event.stopPropagation();
      const digits = hex.value.trim().replace(/^#/, '');
      if (!/^([0-9a-f]{3}|[0-9a-f]{6})$/i.test(digits)) return;
      color.value = '#' + (digits.length === 3 ? [...digits].map(d => d + d).join('') : digits).toLowerCase();
      announce(color);
    });
    hex.addEventListener('change', event => { event.stopPropagation(); hex.value = color.value; });
    slidersOf.set(field, () => {
      if (document.activeElement !== hex) hex.value = color.value;
      hex.disabled = color.disabled;
    });
  }

  // ---- Explanations ----

  // addHelp hides a hint behind a button that shows it.
  function addHelp(hint, place) {
    if (!hint.textContent.trim()) {
      hint.remove();
      return;
    }
    hint.hidden = true;
    const help = button('help', '?', hint.textContent.trim());
    help.setAttribute('aria-label', 'Explain');
    help.setAttribute('aria-expanded', 'false');
    help.addEventListener('click', event => {
      // The title of the Advanced section also opens the section.
      event.preventDefault();
      hint.hidden = !hint.hidden;
      help.setAttribute('aria-expanded', String(!hint.hidden));
      const section = hint.closest('details');
      if (section && !hint.hidden) section.open = true;
    });
    place(help);
  }

  for (const section of form.querySelectorAll('.section')) {
    const hint = section.querySelector(':scope > .hint');
    const heading = section.querySelector(':scope > .section-title');
    if (!hint || !heading) continue;
    // The explanation sits between the title and the settings.
    heading.after(hint);
    hint.classList.add('section-hint');
    addHelp(hint, help => heading.append(help));
  }
  for (const hint of form.querySelectorAll('.field:not(.stack) > .hint:not([id])')) {
    addHelp(hint, help => hint.parentElement.querySelector('label').after(help));
  }

  // ---- Fields ----

  const fields = [...form.querySelectorAll('.field')].map(field => {
    addSliders(field);
    addHexCode(field);
    const own = settingsIn(field);
    const name = (field.querySelector('label, .field-label')?.textContent ?? '').trim();
    const reset = button('reset-field', '↺', `Reset “${name}”`);
    reset.hidden = true;
    reset.addEventListener('click', () => {
      own.forEach(restore);
      announce(own[0]);
    });
    if (own.length) field.prepend(reset);
    return { field, own, name, reset, group: field.closest('.settings-group') };
  });

  function restore(input) {
    if (!defaults.has(input)) return;
    if (input.type === 'checkbox') input.checked = defaults.get(input);
    else input.value = defaults.get(input);
  }

  for (const group of groups) group.prepend(element('div', 'group-name', { textContent: group.dataset.title }));

  // sync brings the panel up to date with the inputs. applyRules enables or disables
  // the page's own inputs. It runs after the panel follows the data-needs
  // attributes, and before the sliders follow the inputs.
  function sync(applyRules = () => {}) {
    for (const container of form.querySelectorAll('[data-needs]')) {
      const off = [];
      for (let e = container; e && e !== form; e = e.parentElement.closest('[data-needs]')) {
        const id = e.dataset.needs.replace(/^!/, '');
        off.push(isOff(document.getElementById(id)) === (id === e.dataset.needs));
      }
      for (const input of container.querySelectorAll('input, select')) {
        if (input.closest('[data-needs]') === container) input.disabled = off.includes(true);
      }
    }
    applyRules();
    // A menu can be too narrow for the option that it shows.
    for (const menu of form.querySelectorAll('.field > select')) menu.title = menu.selectedOptions[0]?.textContent ?? '';
    const changed = new Map(groups.map(group => [group, 0]));
    for (const { field, own, reset, group } of fields) {
      slidersOf.get(field)?.();
      const differs = own.some(isChanged);
      field.classList.toggle('changed', differs);
      reset.hidden = !differs;
      if (differs) changed.set(group, changed.get(group) + 1);
    }
    for (const other of otherSettings) {
      const group = groups.find(g => g.dataset.group === other.group);
      if (group && other.changed()) changed.set(group, changed.get(group) + 1);
    }
    for (const tab of tabs) {
      const count = changed.get(groups.find(group => group.dataset.group === tab.dataset.group)) ?? 0;
      tab.classList.toggle('changed', count > 0);
      tab.title = count ? `You changed ${count} ${count === 1 ? 'setting' : 'settings'} in this group` : '';
    }
    const count = changed.get(groups.find(group => group.dataset.group === current)) ?? 0;
    resetGroupButton.hidden = count === 0 || form.classList.contains('searching');
    resetGroupButton.textContent = `Reset ${count} ${count === 1 ? 'change' : 'changes'}`;
  }

  resetGroupButton.addEventListener('click', () => {
    const group = groups.find(g => g.dataset.group === current);
    settingsIn(group).forEach(restore);
    for (const other of otherSettings) if (other.group === current) other.reset();
    announce(group);
  });

  // ---- Groups ----

  function show(name) {
    if (!groups.some(group => group.dataset.group === name)) name = groups[0].dataset.group;
    const moved = name !== current;
    current = name;
    for (const group of groups) group.hidden = group.dataset.group !== name;
    for (const tab of tabs) {
      const selected = tab.dataset.group === name;
      tab.setAttribute('aria-selected', String(selected));
      tab.tabIndex = selected ? 0 : -1;
    }
    title.textContent = groups.find(group => group.dataset.group === name).dataset.title;
    if (moved) form.scrollTop = 0;
    try { sessionStorage.setItem(storageKey, name); } catch (error) { /* The page works without storage. */ }
  }

  for (const tab of tabs) {
    tab.addEventListener('click', () => {
      search.value = '';
      filter();
      show(tab.dataset.group);
      sync.latest?.();
    });
    tab.addEventListener('keydown', event => {
      const move = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 }[event.key];
      if (!move) return;
      event.preventDefault();
      const next = tabs[(tabs.indexOf(tab) + move + tabs.length) % tabs.length];
      next.click();
      next.focus();
    });
  }

  // ---- Search ----

  function filter() {
    const words = search.value.toLowerCase().split(/\s+/).filter(Boolean);
    const searching = words.length > 0;
    form.classList.toggle('searching', searching);
    const matches = text => words.every(word => text.toLowerCase().includes(word));
    const found = new Set();
    for (const { field, own, name, group } of fields) {
      const section = field.closest('.section');
      const place = `${section?.querySelector('.section-title')?.firstChild?.textContent ?? ''} ${name}`;
      const hit = !searching || (own.length > 0 && matches(place));
      field.classList.toggle('search-miss', !hit);
      if (hit) for (const e of [section, group]) if (e) found.add(e);
    }
    for (const e of [...form.querySelectorAll('.section'), ...groups]) {
      e.classList.toggle('search-miss', searching && !found.has(e));
      if (e.tagName !== 'DETAILS') continue;
      // The search opens the Advanced section, and closes it again.
      if (searching && !('wasOpen' in e.dataset)) e.dataset.wasOpen = String(e.open);
      if (searching) e.open = true;
      else if ('wasOpen' in e.dataset) {
        e.open = e.dataset.wasOpen === 'true';
        delete e.dataset.wasOpen;
      }
    }
    searchEmpty.hidden = !searching || found.size > 0;
    title.textContent = searching ? 'Search' : groups.find(group => group.dataset.group === current)?.dataset.title ?? '';
  }

  search.addEventListener('input', event => {
    event.stopPropagation();
    filter();
    form.scrollTop = 0;
    sync.latest?.();
  });
  search.addEventListener('keydown', event => {
    if (event.key !== 'Escape') return;
    search.value = '';
    filter();
    sync.latest?.();
    search.blur();
  });
  document.addEventListener('keydown', event => {
    if (event.key !== '/' || event.ctrlKey || event.metaKey || event.altKey || typesText(event.target)) return;
    event.preventDefault();
    if (search.offsetParent === null) document.getElementById('showSidebarButton').click();
    search.focus();
    search.select();
  });

  // ---- Errors ----

  function clearError() {
    for (const field of errorFields) field.classList.remove('has-error');
    errorFields = [];
    form.querySelector('.field-error')?.remove();
    for (const tab of tabs) tab.classList.remove('has-error');
  }

  // showError shows a message below the field of the input that caused it. undo
  // takes the change back.
  function showError(input, message, undo) {
    clearError();
    const field = input?.closest?.('.field');
    if (!field || !form.contains(field)) return;
    const box = element('div', 'field-error', { textContent: message });
    box.setAttribute('role', 'alert');
    const back = button('text-button', 'Undo', 'Undo the change that caused this error');
    back.addEventListener('click', undo);
    box.append(back);
    field.append(box);
    field.classList.add('has-error');
    errorFields = [field];
    tabs.find(tab => tab.dataset.group === field.closest('.settings-group').dataset.group)?.classList.add('has-error');
  }

  let remembered = null;
  try { remembered = sessionStorage.getItem(storageKey); } catch (error) { /* The page works without storage. */ }
  show(remembered ?? tabs[0].dataset.group);

  // The panel repeats the last sync when another group appears.
  const syncAndRemember = rules => {
    sync.latest = () => sync(rules);
    sync(rules);
  };

  return {
    sync: syncAndRemember,
    show,
    showError,
    clearError,
    captureDefaults() { for (const input of settings) defaults.set(input, valueOf(input)); }
  };
}
