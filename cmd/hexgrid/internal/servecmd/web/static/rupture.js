import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/rupture/generate',
  filename: 'rupture.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', second: 'secondColor', grid: 'gridColor' }
});
