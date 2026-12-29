import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/hardware/generate',
  filename: 'hardware.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', second: 'secondColor', third: 'thirdColor', fourth: 'fourthColor', grid: 'gridColor' },
  // The lines of the panels do not follow the lattice, and the editor holds only traces that do.
  editor: false,
  syncControls: ({ value }) => {
    const share = document.getElementById('imageShare');
    share.disabled = value('image') === 'none';
    share.closest('.field').hidden = share.disabled;
  }
});
