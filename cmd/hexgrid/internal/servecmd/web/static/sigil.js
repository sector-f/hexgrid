import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/sigil/generate',
  filename: 'sigil.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' },
  syncControls: ({ number }) => {
    document.getElementById('accentCenter').disabled = number('centerRadius') === 0;
  }
});
