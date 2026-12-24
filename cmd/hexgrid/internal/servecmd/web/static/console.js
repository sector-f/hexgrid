import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/console/generate',
  filename: 'console.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' },
  // The other tiles give off no light.
  syncControls: ({ value }) => {
    document.getElementById('Light.Panels').disabled = !['shield', 'holo'].includes(value('backgroundTiles'));
  }
});
