import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/collision/generate',
  filename: 'collision.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', second: 'secondColor', grid: 'gridColor' }
});
