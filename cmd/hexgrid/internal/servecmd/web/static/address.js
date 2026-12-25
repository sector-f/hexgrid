import { readInput } from './inputs.js';

// The address of a page holds the seed and every setting that differs from its
// default after the # sign, as in "#Seed=7&MinChips=3&Light.Edges=0.5". A setting
// without an input of its own, such as the labels of the frame, is in JSON form.

const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);

// settingsAddress returns the part of the address after the # sign for options.
export function settingsAddress(options, defaults, inputs) {
  const address = new URLSearchParams({ Seed: options.Seed });
  const named = new Set(['Seed', 'SeedSet', 'View']);
  for (const input of inputs) {
    const path = input.name.split('.');
    named.add(path[0]);
    const value = path.reduce((fields, name) => fields?.[name], options);
    const usual = path.reduce((fields, name) => fields?.[name], defaults);
    if (!same(value, usual)) address.set(input.name, value);
  }
  for (const [name, value] of Object.entries(options)) {
    if (!named.has(name) && !same(value, defaults[name])) address.set(name, JSON.stringify(value));
  }
  return address.toString();
}

// addressSettings returns the options that the address describes, or null if it
// describes none. It ignores what defaults does not have, and a value that is not
// valid.
export function addressSettings(text, defaults, inputs) {
  const address = new URLSearchParams(text.replace(/^#/, ''));
  if (!address.has('Seed')) return null;
  const options = structuredClone(defaults);
  options.Seed = address.get('Seed');
  options.SeedSet = true;
  const byName = new Map(inputs.map(input => [input.name, input]));
  for (const [name, text] of address) {
    if (name === 'Seed') continue;
    const input = byName.get(name);
    if (input) {
      // A copy of the input accepts only the values that the input accepts.
      const copy = input.cloneNode(true);
      if (copy.type === 'checkbox') copy.checked = text === 'true';
      else copy.value = text;
      if (copy.type === 'number' && copy.value === '' || copy.tagName === 'SELECT' && copy.selectedIndex < 0) continue;
      readInput(copy, options);
    } else if (name in defaults) {
      try { options[name] = JSON.parse(text); } catch (error) { /* Keep the default value. */ }
    }
  }
  return options;
}
