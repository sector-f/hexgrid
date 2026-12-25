import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/breakout/generate',
  filename: 'breakout.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});

// Each layout sets the inputs with these IDs.
const layouts = {
  board: {
    reach: 0, ringCount: 0, scatter: 0, filledChips: false, minChips: 2, maxChips: 8, minChipSize: 2, maxChipSize: 6,
    connectorCount: 2, minPadSpacing: 3, maxPadSpacing: 5, partShare: 0.07, accentShare: 0.2
  },
  tree: {
    reach: 0.45, ringCount: 5, scatter: 0.5, filledChips: true, minChips: 1, maxChips: 1, minChipSize: 8, maxChipSize: 11,
    connectorCount: 0, minPadSpacing: 4, maxPadSpacing: 6, partShare: 0, accentShare: 0
  },
  trees: {
    reach: 0.25, ringCount: 5, scatter: 0.5, filledChips: true, minChips: 3, maxChips: 6, minChipSize: 3, maxChipSize: 7,
    connectorCount: 0, minPadSpacing: 4, maxPadSpacing: 6, partShare: 0, accentShare: 0.3
  }
};

// The change event reaches this menu before the form, which then updates the image.
document.getElementById('layoutPreset').addEventListener('change', event => {
  for (const [id, value] of Object.entries(layouts[event.target.value] || {})) {
    const input = document.getElementById(id);
    if (input.type === 'checkbox') input.checked = value;
    else input.value = value;
  }
  // The menu is an action, so it does not claim to describe later changes.
  event.target.value = '';
});
