// colorPresets lists the palettes of the color preset menu. The server
// sends them in the colorPresets block of the page, from the page's presets
// in presets.go.
export const colorPresets = JSON.parse(document.getElementById('colorPresets').textContent);

// applyColorPreset copies the colors of the preset with the given name into
// the page's inputs. The inputs argument maps "base", "accent", and "grid"
// to the ids of the color inputs that receive those colors. Every page has
// backgroundMode and backgroundColor inputs, so applyColorPreset sets the
// background itself. If no preset has the name, it does nothing.
export function applyColorPreset(name, inputs) {
  const preset = colorPresets.find(p => p.name === name);
  if (!preset) return;
  // A preset color fills one input, or each input of a list.
  for (const [color, ids] of Object.entries(inputs)) {
    for (const id of [].concat(ids)) document.getElementById(id).value = preset[color];
  }
  const backgroundMode = document.getElementById('backgroundMode');
  if (preset.background) {
    backgroundMode.value = 'custom';
    document.getElementById('backgroundColor').value = preset.background;
  } else {
    backgroundMode.value = 'none';
  }
}
