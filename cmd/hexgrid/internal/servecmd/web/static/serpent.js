import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/serpent/generate',
  filename: 'serpent.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
