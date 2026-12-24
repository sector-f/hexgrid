// The name of an input is the name of a field of the request. It can have a dot,
// as in "Light.Edges", for a field inside a field.

const context = document.createElement('canvas').getContext('2d');

// hexColor returns a CSS color in the form #rrggbb, which is the only form that a
// color input can show.
export function hexColor(color) {
  context.fillStyle = '#000000';
  context.fillStyle = color;
  return context.fillStyle;
}

// fillInput shows the value that the request has for the input. It leaves the input
// alone if the request has none.
export function fillInput(input, request) {
  const value = input.name.split('.').reduce((fields, name) => fields[name], request);
  if (value === undefined) return;
  if (input.type === 'checkbox') input.checked = value;
  else input.value = input.type === 'color' ? hexColor(value) : value;
}

// readInput copies the value of the input into the request.
export function readInput(input, request) {
  const path = input.name.split('.');
  const name = path.pop();
  const fields = path.reduce((parent, key) => parent[key] ??= {}, request);
  if (input.type === 'checkbox') fields[name] = input.checked;
  // A select whose values are numbers has data-type="number".
  else if (input.type === 'number' || input.dataset.type === 'number') fields[name] = Number(input.value);
  else fields[name] = input.value;
}
