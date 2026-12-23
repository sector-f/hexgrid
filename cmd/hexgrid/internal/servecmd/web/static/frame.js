// createFrameSettings runs the settings of the frame that the frameFields
// template renders: the frame menu, and one row for each text of the frame. A
// row shows the text that the design gives the frame in gray. Text that the
// user types replaces it, an empty input brings it back, and the row's button
// hides it. The user can also add rows of their own.
//
// The page calls showFields with the fields of each new image, and it reads the
// user's changes with labels. The rows are part of the page's form, so the
// form's input event tells the page about typing. changed tells it about the
// buttons.
export function createFrameSettings({ changed }) {
  const menu = document.getElementById('frame');
  const section = document.getElementById('frameLabelsField');
  const list = document.getElementById('frameLabels');
  const addButton = document.getElementById('addFrameLabel');
  const eye = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z"/><circle cx="12" cy="12" r="2.8"/></svg>';
  const eyeOff = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z"/><path d="M4 20L20 4"/></svg>';

  // fields holds the automatic texts of the last image: { name, automatic }.
  let fields = [];
  // entries holds the user's changes: { name, text, hidden, own }. An entry with
  // own set is a row that the user added.
  let entries = [];

  const sameName = (a, b) => a.trim().toUpperCase() === b.trim().toUpperCase();
  const entryFor = name => entries.find(entry => !entry.own && sameName(entry.name, name));

  // change updates the entry of an automatic field, and it drops the entry if it
  // changes nothing.
  function change(name, update) {
    let entry = entryFor(name);
    if (!entry) {
      entry = { name, text: '', hidden: false, own: false };
      entries.push(entry);
    }
    Object.assign(entry, update);
    if (!entry.hidden && !entry.text.trim()) entries = entries.filter(other => other !== entry);
  }

  function button(label, icon, pressed, action) {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'frame-label-button';
    b.title = label;
    b.setAttribute('aria-label', label);
    if (pressed !== null) b.setAttribute('aria-pressed', String(pressed));
    b.innerHTML = icon;
    b.addEventListener('click', action);
    return b;
  }

  function textInput(label, maxLength, value) {
    const input = document.createElement('input');
    input.type = 'text';
    input.spellcheck = false;
    input.maxLength = maxLength;
    input.value = value;
    input.setAttribute('aria-label', label);
    return input;
  }

  function automaticRow(field) {
    const entry = entryFor(field.name);
    const hidden = !!entry && entry.hidden;
    const row = document.createElement('div');
    row.className = 'frame-label';
    const name = document.createElement('span');
    name.textContent = field.name;
    name.title = field.name;
    const input = textInput(field.name, 60, entry ? entry.text : '');
    input.placeholder = hidden ? 'Hidden' : field.automatic;
    input.disabled = hidden;
    input.addEventListener('input', () => change(field.name, { text: input.value }));
    row.append(name, input, button((hidden ? 'Show ' : 'Hide ') + field.name, hidden ? eyeOff : eye, !hidden, () => {
      change(field.name, { hidden: !hidden });
      draw();
      changed();
    }));
    return row;
  }

  function ownRow(entry) {
    const row = document.createElement('div');
    row.className = 'frame-label';
    const name = textInput('Label name', 24, entry.name);
    name.placeholder = 'NAME';
    name.className = 'frame-label-name';
    name.addEventListener('input', () => { entry.name = name.value; });
    const text = textInput('Label text', 60, entry.text);
    text.placeholder = 'Text';
    text.addEventListener('input', () => { entry.text = text.value; });
    row.append(name, text, button('Remove this label', '×', null, () => {
      entries = entries.filter(other => other !== entry);
      draw();
      changed();
    }));
    return row;
  }

  // draw rebuilds the rows.
  function draw() {
    list.replaceChildren(...fields.map(automaticRow), ...ownEntries().map(ownRow));
  }

  // ownEntries returns the rows that the user added, and the texts that the user
  // typed for a field that the design no longer has.
  function ownEntries() {
    for (const entry of entries) {
      if (!entry.own && !entry.hidden && !fields.some(field => sameName(field.name, entry.name))) entry.own = true;
    }
    return entries.filter(entry => entry.own);
  }

  addButton.addEventListener('click', () => {
    entries.push({ name: '', text: '', hidden: false, own: true });
    draw();
    list.lastElementChild.querySelector('input').focus();
  });

  return {
    // sync shows the rows only while there is a frame.
    sync() { section.hidden = menu.value === 'none' || menu.disabled; },

    // showFields shows the fields of a new image. It keeps the rows that exist if
    // the names are the same, so that the user can go on typing.
    showFields(next) {
      if (!next || !next.length) return;
      const names = list => list.map(field => field.name).join('\n');
      const same = names(next) === names(fields) && list.childElementCount > 0;
      fields = next;
      if (!same) {
        // A field can have the name of a row that the user added.
        for (const entry of entries) if (entry.own && fields.some(field => sameName(field.name, entry.name)) && entry.text) entry.own = false;
        draw();
        return;
      }
      fields.forEach((field, i) => {
        const input = list.children[i].querySelector('input');
        if (!input.disabled) input.placeholder = field.automatic;
      });
    },

    // labels returns the user's changes in the form that the server expects. An
    // empty text hides a field. A row without a name or a text has no effect yet.
    labels() {
      const result = [];
      for (const entry of entries) {
        const name = entry.name.trim().toUpperCase();
        const text = entry.hidden ? '' : entry.text.trim();
        if (!name || (!text && !entry.hidden)) continue;
        if (!result.some(label => label.name === name)) result.push({ name, text });
      }
      return result;
    },

    // setLabels replaces the user's changes with the ones that labels returned.
    setLabels(labels) {
      entries = labels.map(({ name, text }) => ({ name, text, hidden: !text, own: false }));
      fields = [];
      list.replaceChildren();
    }
  };
}
