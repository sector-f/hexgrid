import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/vault/generate',
  filename: 'vault.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' },
  syncControls: ({ checked }) => {
    document.getElementById('trunkLines').disabled = !checked('trunks');
  }
});
