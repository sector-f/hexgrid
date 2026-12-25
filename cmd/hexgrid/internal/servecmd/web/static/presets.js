import { hexColor } from './inputs.js';

// colorPresets lists the palettes of the color preset menu. The server
// sends them in the colorPresets block of the page, from the page's presets
// in presets.go.
export const colorPresets = JSON.parse(document.getElementById('colorPresets').textContent);

// applyColorPreset copies the colors of the preset with the given name into
// the page's inputs. The inputs argument maps the names of the preset's colors, such
// as "base", "accent", and "grid", to the ids of the color inputs that receive them. Every page has
// backgroundMode and backgroundColor inputs, so applyColorPreset sets the
// background itself. If the page has tile inputs, a preset that has its own
// tiles fills them in. If no preset has the name,
// applyColorPreset does nothing.
export function applyColorPreset(name, inputs) {
  const preset = colorPresets.find(p => p.name === name);
  if (!preset) return;
  // A preset color fills one input, or each input of a list.
  for (const [color, ids] of Object.entries(inputs)) {
    for (const id of [].concat(ids)) document.getElementById(id).value = preset[color];
  }
  showBackground(preset.background);
  applyTiles(preset);
}

// showBackground shows a background in the page's inputs. An empty background is
// transparent.
export function showBackground(background) {
  const transparent = !background || background === 'none' || background === 'transparent';
  document.getElementById('backgroundMode').value = transparent ? 'none' : 'custom';
  if (!transparent) document.getElementById('backgroundColor').value = hexColor(background);
}

// applyTiles sets the tile color and variation if the preset has its own. If
// it does not, applyTiles restores the usual dark tiles, but only if the
// current ones come from another preset, so that it keeps the user's tiles.
function applyTiles(preset) {
  const tileColor = document.getElementById('tileColor');
  const usual = colorPresets.find(p => p.name === 'default');
  if (!tileColor || !usual) return;
  const own = p => p !== usual && p.tileColor;
  const tiles = own(preset) ? preset
    : colorPresets.some(p => own(p) && p.tileColor === tileColor.value) ? usual : null;
  if (!tiles) return;
  tileColor.value = tiles.tileColor;
  document.getElementById('tileVariation').value = tiles.tileVariation;
}

// showCurrentPreset selects the preset whose colors the inputs have in the color
// preset menu, or the option for custom colors if no preset has them.
export function showCurrentPreset(inputs) {
  const value = id => document.getElementById(id).value.toLowerCase();
  const background = value('backgroundMode') === 'custom' ? value('backgroundColor') : '';
  const matches = preset => preset.background === background
    && Object.entries(inputs).every(([color, ids]) => [].concat(ids).every(id => value(id) === preset[color]));
  document.getElementById('colorPreset').value = colorPresets.find(matches)?.name ?? '';
}
